package auth_server

import (
	"context"

	"github.com/rs/zerolog/log"
	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-auth/db"
	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-auth/proto/pb"
	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-auth/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type Server struct {
	pb.UnimplementedUserServiceServer
	store      db.Store
	config     utils.Config
	UserClient pb.UserServiceClient
}

func NewServer(config utils.Config, store db.Store) (*Server, error) {
	conn, err := grpc.NewClient(config.HostingGRPCAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Error().Err(err).Msg("Failed to connect to hosting service")
		return nil, status.Errorf(codes.Internal, "failed to connect to hosting service: %v", err)
	}
	userClient := pb.NewUserServiceClient(conn)

	server := &Server{
		config:     config,
		store:      store,
		UserClient: userClient,
	}
	log.Info().Msg("Auth server created successfully")
	return server, nil
}

func (s *Server) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	log.Info().Msgf("Register request received for email: %s, role: %s", req.Email, req.Role)
	if req.Email == "" || req.Password == "" || req.Role == -1 {
		log.Error().Msg("Missing required fields for registration")
		return nil, status.Error(codes.InvalidArgument, "missing required fields")
	}

	resp, err := s.store.Register(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("Failed to register user")
		return nil, status.Errorf(codes.Internal, "failed to register user: %v", err)
	}

	log.Info().Msgf("User registered successfully: %s", resp.User.Uid)
	return resp, nil
}

func (s *Server) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	log.Info().Msgf("Login request received for email: %s", req.Email)
	if req.Email == "" || req.Password == "" {
		log.Error().Msg("Missing required fields for login")
		return nil, status.Error(codes.InvalidArgument, "missing required fields")
	}

	resp, err := s.store.Login(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("Failed to login user")
		return nil, status.Errorf(codes.Internal, "failed to login user: %v", err)
	}

	log.Info().Msgf("User logged in successfully: %s", resp.User.Uid)
	return resp, nil
}

func (s *Server) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserResponse, error) {
	log.Info().Msgf("UpdateUser request received for user ID: %s", req.Uid)
	if req.Uid == "" {
		log.Error().Msg("Missing user ID for update")
		return nil, status.Error(codes.InvalidArgument, "missing user ID")
	}

	resp, err := s.store.UpdateUser(ctx, req)
	if err != nil {
		log.Error().Err(err).Msgf("Failed to update user: %s", req.Uid)
		return nil, status.Errorf(codes.Internal, "failed to update user: %v", err)
	}

	log.Info().Msgf("User updated successfully: %s", resp.User.Uid)
	return resp, nil
}

func (s *Server) Auth(ctx context.Context, req *pb.AuthRequest) (*pb.AuthResponse, error) {
	log.Info().Msg("Auth request received")
	if req.AccessToken == "" {
		log.Error().Msg("Missing access token for authentication")
		return nil, status.Error(codes.InvalidArgument, "missing access token")
	}

	claims, err := utils.ExtractClaimsFromToken(req.AccessToken, s.config.JWTSecret)
	if err != nil {
		log.Error().Err(err).Msg("Failed to extract claims from token")
		return nil, status.Errorf(codes.Unauthenticated, "invalid token: %v", err)
	}

	uid, ok := claims["uid"].(string)
	if !ok {
		log.Error().Msg("Invalid token claims: missing uid")
		return nil, status.Error(codes.Unauthenticated, "invalid token claims: missing uid")
	}
	eml, ok := claims["eml"].(string)
	if !ok {
		log.Error().Msg("Invalid token claims: missing eml")
		return nil, status.Error(codes.Unauthenticated, "invalid token claims: missing eml")
	}
	rol, ok := claims["rol"].(string)
	if !ok {
		log.Error().Msg("Invalid token claims: missing rol")
		return nil, status.Error(codes.Unauthenticated, "invalid token claims: missing rol")
	}

	user, err := s.store.GetUser(ctx, uid, eml, rol)
	if err != nil {
		log.Error().Err(err).Msgf("Failed to get user: %s", uid)
		return nil, status.Errorf(codes.Internal, "failed to get user: %v", err)
	}

	if user.Role.String() != req.Role {
		log.Error().Msgf("Role mismatch for user: %s. Required: %s, Actual: %s", uid, req.Role, user.Role.String())
		return nil, status.Errorf(codes.PermissionDenied, "role mismatch, access allowed for %s but your %s", req.Role, user.Role.String())
	}

	log.Info().Msgf("User authenticated successfully: %s", user.Uid)
	return &pb.AuthResponse{
		Verified: true,
		User:     user,
	}, nil
}

func (s *Server) Close(ctx context.Context) error {
	log.Info().Msg("Closing auth server resources")
	return s.store.Close(ctx)
}
