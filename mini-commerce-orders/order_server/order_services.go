package order_server

import (
	"context"

	"github.com/rs/zerolog/log"
	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-orders/db"
	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-orders/proto/pb"
	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-orders/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type Server struct {
	pb.UnimplementedOrderServiceServer
	store         db.Store
	config        utils.Config
	AuthClient    pb.UserServiceClient
	ProductClient pb.ProductServiceClient
}

func NewServer(config utils.Config, store db.Store) (*Server, error) {
	auth_conn, err := grpc.NewClient(config.AuthGRPCAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Error().Err(err).Msg("Failed to connect to auth service")
		return nil, status.Errorf(codes.Internal, "failed to connect to auth service: %v", err)
	}
	authClient := pb.NewUserServiceClient(auth_conn)

	product_conn, err := grpc.NewClient(config.ProductGRPCAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Error().Err(err).Msg("Failed to connect to product service")
		return nil, status.Errorf(codes.Internal, "failed to connect to product service: %v", err)
	}
	productClient := pb.NewProductServiceClient(product_conn)

	server := &Server{
		config:        config,
		store:         store,
		AuthClient:    authClient,
		ProductClient: productClient,
	}
	log.Info().Msg("Order server created successfully")
	return server, nil
}

func (s *Server) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
	log.Info().Msgf("CreateOrder request received for product ID: %s, quantity: %d", req.ProductId, req.Quantity)

	authReq := &pb.AuthRequest{
		AccessToken: req.AccessToken,
		Role:        "CUSTOMER",
	}
	authResp, err := s.AuthClient.Auth(ctx, authReq)
	if err != nil {
		log.Error().Err(err).Msg("Authentication failed")
		return nil, status.Errorf(codes.Unauthenticated, "authentication failed: %v", err)
	}

	if !authResp.Verified || authResp.User.Role != pb.Role_CUSTOMER {
		log.Error().Msg("Operation denied, customer role required")
		return nil, status.Error(codes.PermissionDenied, "operation denied, customer role required")
	}

	getProdReq := &pb.GetProductRequest{
		ProductId: req.ProductId,
	}
	getProdResp, err := s.ProductClient.GetProducts(ctx, getProdReq)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get product")
		return nil, status.Errorf(codes.Internal, "failed to get product: %v", err)
	}

	if len(getProdResp.Products) == 0 {
		log.Error().Msgf("Product not found: %s", req.ProductId)
		return nil, status.Errorf(codes.NotFound, "product not found: %s", req.ProductId)
	}

	totalCost := int64(getProdResp.Products[0].Price) * int64(req.Quantity)
	if authResp.User.Balance < totalCost {
		log.Error().Msg("Insufficient balance")
		return nil, status.Error(codes.FailedPrecondition, "insufficient balance")
	}

	// Debit customer
	updateUserReq := &pb.UpdateUserRequest{
		Uid:     authResp.User.Uid,
		Balance: -totalCost,
	}
	_, err = s.AuthClient.UpdateUser(ctx, updateUserReq)
	if err != nil {
		log.Error().Err(err).Msg("Failed to debit customer")
		return nil, status.Errorf(codes.Internal, "failed to debit customer: %v", err)
	}

	// Credit merchant
	updateMerchantReq := &pb.UpdateUserRequest{
		Uid:     getProdResp.Products[0].MerchantId,
		Balance: totalCost,
	}
	_, err = s.AuthClient.UpdateUser(ctx, updateMerchantReq)
	if err != nil {
		log.Error().Err(err).Msg("Failed to credit merchant")
		// Rollback customer debit
		rollbackReq := &pb.UpdateUserRequest{
			Uid:     authResp.User.Uid,
			Balance: totalCost,
		}
		_, rollbackErr := s.AuthClient.UpdateUser(ctx, rollbackReq)
		if rollbackErr != nil {
			log.Error().Err(rollbackErr).Msg("Failed to rollback customer debit")
		}
		return nil, status.Errorf(codes.Internal, "failed to credit merchant: %v", err)
	}

	resp, err := s.store.CreateOrder(ctx, req, float32(totalCost), authResp.User.Uid)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create order")
		// Rollback transactions
		return nil, status.Errorf(codes.Internal, "failed to create order: %v", err)
	}

	log.Info().Msgf("Order created successfully: %s", resp.Order.OrderId)
	return resp, nil
}

func (s *Server) GetOrders(ctx context.Context, req *pb.GetOrdersRequest) (*pb.GetOrdersResponse, error) {
	log.Info().Msg("GetOrders request received")

	authReq := &pb.AuthRequest{
		AccessToken: req.AccessToken,
	}
	authResp, err := s.AuthClient.Auth(ctx, authReq)
	if err != nil {
		log.Error().Err(err).Msg("Authentication failed")
		return nil, status.Errorf(codes.Unauthenticated, "authentication failed: %v", err)
	}

	if !authResp.Verified {
		log.Error().Msg("Authentication failed: token not verified")
		return nil, status.Error(codes.Unauthenticated, "authentication failed")
	}

	switch authResp.User.Role {
	case pb.Role_CUSTOMER:
		req.CustomerId = authResp.User.Uid
	case pb.Role_MERCHANT:
		req.MerchantId = authResp.User.Uid
	default:
		log.Error().Msgf("Unauthorized role: %s", authResp.User.Role)
		return nil, status.Error(codes.PermissionDenied, "unauthorized")
	}

	resp, err := s.store.GetOrders(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get orders")
		return nil, status.Errorf(codes.Internal, "failed to get orders: %v", err)
	}

	log.Info().Msg("Orders retrieved successfully")
	return resp, nil
}

func (s *Server) Close(ctx context.Context) error {
	log.Info().Msg("Closing order server resources")
	return s.store.Close(ctx)
}
