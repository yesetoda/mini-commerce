package product_server

import (
	"context"

	"github.com/rs/zerolog/log"
	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-products/db"
	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-products/proto/pb"
	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-products/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type Server struct {
	pb.UnimplementedProductServiceServer
	store      db.Store
	config     utils.Config
	UserClient pb.UserServiceClient
}

func NewServer(config utils.Config, store db.Store) (*Server, error) {
	conn, err := grpc.NewClient(config.AuthGRPCAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Error().Err(err).Msg("Failed to connect to auth service")
		return nil, status.Errorf(codes.Internal, "failed to connect to auth service: %v", err)
	}
	userClient := pb.NewUserServiceClient(conn)

	server := &Server{
		config:     config,
		store:      store,
		UserClient: userClient,
	}
	log.Info().Msg("Product server created successfully")
	return server, nil
}

func (s *Server) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.CreateProductResponse, error) {
	log.Info().Msgf("CreateProduct request received for product: %s", req.Name)

	authReq := &pb.AuthRequest{
		AccessToken: req.AccessToken,
		Role:        "MERCHANT",
	}
	authResp, err := s.UserClient.Auth(ctx, authReq)
	if err != nil {
		log.Error().Err(err).Msg("Authentication failed")
		return nil, status.Errorf(codes.Unauthenticated, "authentication failed: %v", err)
	}

	if !authResp.Verified || authResp.User.Role != pb.Role_MERCHANT {
		log.Error().Msg("Operation denied, merchant role required")
		return nil, status.Error(codes.PermissionDenied, "operation denied, merchant role required")
	}

	req.MerchantId = authResp.User.Uid
	resp, err := s.store.CreateProduct(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create product")
		return nil, status.Errorf(codes.Internal, "failed to create product: %v", err)
	}

	log.Info().Msgf("Product created successfully: %s", resp.Product.ProductId)
	return resp, nil
}

func (s *Server) GetProducts(ctx context.Context, req *pb.GetProductRequest) (*pb.GetProductResponse, error) {
	log.Info().Msg("GetProducts request received")
	resp, err := s.store.GetProducts(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get products")
		return nil, status.Errorf(codes.Internal, "failed to get products: %v", err)
	}

	log.Info().Msg("Products retrieved successfully")
	return resp, nil
}

func (s *Server) UpdateProduct(ctx context.Context, req *pb.UpdateProductRequest) (*pb.UpdateProductResponse, error) {
	log.Info().Msgf("UpdateProduct request received for product ID: %s", req.ProductId)

	authReq := &pb.AuthRequest{
		AccessToken: req.AccessToken,
		Role:        "MERCHANT",
	}
	authResp, err := s.UserClient.Auth(ctx, authReq)
	if err != nil {
		log.Error().Err(err).Msg("Authentication failed")
		return nil, status.Errorf(codes.Unauthenticated, "authentication failed: %v", err)
	}

	if !authResp.Verified || authResp.User.Role != pb.Role_MERCHANT {
		log.Error().Msg("Operation denied, merchant role required")
		return nil, status.Error(codes.PermissionDenied, "operation denied, merchant role required")
	}

	// Check if the product belongs to this merchant
	product, err := s.store.GetProducts(ctx, &pb.GetProductRequest{ProductId: req.ProductId})
	if err != nil {
		log.Error().Err(err).Msg("Failed to get product")
		return nil, status.Errorf(codes.Internal, "failed to get product: %v", err)
	}
	if len(product.Products) == 0 {
		log.Error().Msgf("Product not found: %s", req.ProductId)
		return nil, status.Errorf(codes.NotFound, "product not found: %s", req.ProductId)
	}
	if product.Products[0].MerchantId != authResp.User.Uid {
		log.Error().Msg("Permission denied: product does not belong to this merchant")
		return nil, status.Error(codes.PermissionDenied, "permission denied: product does not belong to this merchant")
	}

	resp, err := s.store.UpdateProduct(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("Failed to update product")
		return nil, status.Errorf(codes.Internal, "failed to update product: %v", err)
	}

	log.Info().Msgf("Product updated successfully: %s", resp.Product.ProductId)
	return resp, nil
}

func (s *Server) DeleteProduct(ctx context.Context, req *pb.DeleteProductRequest) (*pb.DeleteProductResponse, error) {
	log.Info().Msgf("DeleteProduct request received for product ID: %s", req.ProductId)

	authReq := &pb.AuthRequest{
		AccessToken: req.AccessToken,
		Role:        "MERCHANT",
	}
	authResp, err := s.UserClient.Auth(ctx, authReq)
	if err != nil {
		log.Error().Err(err).Msg("Authentication failed")
		return nil, status.Errorf(codes.Unauthenticated, "authentication failed: %v", err)
	}

	if !authResp.Verified || authResp.User.Role != pb.Role_MERCHANT {
		log.Error().Msg("Operation denied, merchant role required")
		return nil, status.Error(codes.PermissionDenied, "operation denied, merchant role required")
	}

	// Check if the product belongs to this merchant
	product, err := s.store.GetProducts(ctx, &pb.GetProductRequest{ProductId: req.ProductId})
	if err != nil {
		log.Error().Err(err).Msg("Failed to get product")
		return nil, status.Errorf(codes.Internal, "failed to get product: %v", err)
	}
	if len(product.Products) == 0 {
		log.Error().Msgf("Product not found: %s", req.ProductId)
		return nil, status.Errorf(codes.NotFound, "product not found: %s", req.ProductId)
	}
	if product.Products[0].MerchantId != authResp.User.Uid {
		log.Error().Msg("Permission denied: product does not belong to this merchant")
		return nil, status.Error(codes.PermissionDenied, "permission denied: product does not belong to this merchant")
	}

	resp, err := s.store.DeleteProduct(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("Failed to delete product")
		return nil, status.Errorf(codes.Internal, "failed to delete product: %v", err)
	}

	log.Info().Msgf("Product deleted successfully: %s", req.ProductId)
	return resp, nil
}

func (s *Server) Close(ctx context.Context) error {
	log.Info().Msg("Closing product server resources")
	return s.store.Close(ctx)
}
