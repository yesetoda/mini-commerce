package db

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-orders/proto/pb"
	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-orders/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Store interface {
	CreateOrder(ctx context.Context, req *pb.CreateOrderRequest, price float32, customerId string) (*pb.CreateOrderResponse, error)
	GetOrders(ctx context.Context, req *pb.GetOrdersRequest) (*pb.GetOrdersResponse, error)
	Close(ctx context.Context) error
}

// MongoDB implementation
type MongoStore struct {
	client *mongo.Client
	coll   *mongo.Collection
	conf   *utils.Config
}

func NewMongoStore(uri string, cfg *utils.Config) (*MongoStore, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	if err = client.Ping(ctx, nil); err != nil {
		return nil, err
	}
	coll := client.Database("mini_commerce").Collection("orders")
	return &MongoStore{client: client, coll: coll, conf: cfg}, nil
}

func (s *MongoStore) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest, price float32, customerId string) (*pb.CreateOrderResponse, error) {
	newOrder := bson.M{
		"product_id":  req.ProductId,
		"quantity":    req.Quantity,
		"customer_id": customerId,
		"total_price": price,
		"status":      pb.OrderStatus_PENDING.String(),
		"created_at":  time.Now(),
		"updated_at":  time.Now(),
	}

	result, err := s.coll.InsertOne(ctx, newOrder)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	insertedID := result.InsertedID.(primitive.ObjectID).Hex()

	order := &pb.Order{
		OrderId:    insertedID,
		ProductId:  req.ProductId,
		CustomerId: customerId,
		Quantity:   req.Quantity,
		TotalPrice: price,
		Status:     pb.OrderStatus_PENDING,
	}

	return &pb.CreateOrderResponse{Order: order}, nil
}

func (s *MongoStore) GetOrders(ctx context.Context, req *pb.GetOrdersRequest) (*pb.GetOrdersResponse, error) {
	filter := bson.M{}
	fmt.Println("this si the get order req", req)
	if req.CustomerId != "" {
		filter["customer_id"] = req.CustomerId
	} else if req.MerchantId != "" {
		// This would require a join or a second query to the products service to get merchant's products
		// For now, we'll just filter by what's in the order.
		// A better approach would be to store merchant_id in the order.
		// Let's assume for now we can't filter by merchant_id directly.
	}

	fmt.Println("this is the filter", filter)
	cursor, err := s.coll.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("db find error: %w", err)
	}
	defer cursor.Close(ctx)

	var orders []*pb.Order
	for cursor.Next(ctx) {
		var Order struct {
			OrderId    string  `bson:"_id"`
			ProductId  string  `bson:"product_id"`
			MerchantID string  `bson:"merchant_id"`
			TotalPrice float64 `bson:"total_price"`
			CustomerId string  `bson:"customer_id"`
		}
		if err := cursor.Decode(&Order); err != nil {
			log.Println("decode error:", err)
			continue
		}

		orders = append(orders, &pb.Order{
			ProductId:  Order.ProductId,
			OrderId:    Order.OrderId,
			MerchantId: Order.MerchantID,
			TotalPrice: float32(Order.TotalPrice),
			CustomerId: Order.CustomerId,
		})
	}

	return &pb.GetOrdersResponse{Orders: orders}, nil
}

func (s *MongoStore) Close(ctx context.Context) error {
	return s.client.Disconnect(ctx)
}
