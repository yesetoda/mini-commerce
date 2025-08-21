package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-products/db"
	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-products/product_server"
	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-products/proto/pb"
	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-products/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	config, err := utils.LoadConfig()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load config")
	}

	var store db.Store
	store, err = db.NewMongoStore(config.MongoURI, &config)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to MongoDB")
	}

	defer store.Close(context.Background())

	server, err := product_server.NewServer(config, store)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create gRPC server")
	}

	// gRPC server
	grpcServer := grpc.NewServer()
	pb.RegisterProductServiceServer(grpcServer, server)
	reflection.Register(grpcServer)

	listener, err := net.Listen("tcp", config.GRPCServerAddress)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to listen")
	}
	log.Info().Msgf("auth Service listening on %s", config.GRPCServerAddress)

	go func() {
		if err := grpcServer.Serve(listener); err != nil {
			log.Fatal().Err(err).Msg("gRPC server failed")
		}
	}()

	// Create a client connection to the gRPC server we just started
	// This is where the gRPC-Gateway proxies the requests
	conn, err := grpc.NewClient(
		config.GRPCServerAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to dial server")
	}

	gwmux := runtime.NewServeMux()

	err = pb.RegisterProductServiceHandler(context.Background(), gwmux, conn)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to register gateway")
	}

	gwServer := &http.Server{
		Addr:    config.ProductServerGrpcGatewayAddress,
		Handler: gwmux,
	}

	log.Info().Msg(fmt.Sprintf("Serving products gRPC-Gateway on %s\n", config.ProductServerGrpcGatewayAddress))
	go func() {
		log.Fatal().Err(gwServer.ListenAndServe()).Msg("Gateway server failed")
	}()

	// Graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	log.Info().Msg("Shutting down...")
	grpcServer.GracefulStop()
	store.Close(context.Background())
}
