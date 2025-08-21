package db

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-products/proto/pb"
	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-products/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Store interface {
	CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.CreateProductResponse, error)
	GetProducts(ctx context.Context, req *pb.GetProductRequest) (*pb.GetProductResponse, error)
	UpdateProduct(ctx context.Context, req *pb.UpdateProductRequest) (*pb.UpdateProductResponse, error)
	DeleteProduct(ctx context.Context, req *pb.DeleteProductRequest) (*pb.DeleteProductResponse, error)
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
	coll := client.Database("mini_commerce").Collection("products")
	_, err = coll.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "name", Value: 1}}, Options: options.Index().SetUnique(true)},
	)
	if err != nil {
		return nil, err
	}
	return &MongoStore{client: client, coll: coll, conf: cfg}, nil
}

func (s *MongoStore) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.CreateProductResponse, error) {
	_, err := s.coll.InsertOne(ctx, req)
	resp := pb.CreateProductResponse{}
	if err != nil {
		resp.Response = err.Error()
	} else {
		resp.Response = "product created successfully"
		var product pb.Product
		product.Name = req.Name
		product.Description = req.Description
		product.Price = float64(req.Price)
		product.MerchantId = req.MerchantId
		resp.Product = &product

	}

	return &resp, err

}
func (s *MongoStore) GetProducts(ctx context.Context, req *pb.GetProductRequest) (*pb.GetProductResponse, error) {
	pageNumber := req.PageNumber
	if pageNumber <= 0 {
		pageNumber = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	// Build MongoDB filter dynamically
	filter := bson.M{}

	if req.ProductId != "" {
		pid, err := primitive.ObjectIDFromHex(req.ProductId)
		if err == nil {
			filter["_id"] = pid
		}
	}
	if req.Name != "" {
		filter["name"] = bson.M{"$regex": req.Name, "$options": "i"}
	}
	if req.MerchantId != "" {
		filter["merchantid"] = req.MerchantId
	}
	if req.MinPrice > 0 {
		filter["price"] = bson.M{"$gte": req.MinPrice}
	}
	if req.MaxPrice > 0 {
		if _, ok := filter["price"]; ok {
			filter["price"].(bson.M)["$lte"] = req.MaxPrice
		} else {
			filter["price"] = bson.M{"$lte": req.MaxPrice}
		}
	}

	log.Printf("Mongo Filter: %+v\n", filter)

	// Pagination
	findOptions := options.Find()
	findOptions.SetSkip(int64((pageNumber - 1) * pageSize))
	findOptions.SetLimit(int64(pageSize))

	cursor, err := s.coll.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, fmt.Errorf("db find error: %w", err)
	}
	defer cursor.Close(ctx)

	var products []*pb.Product
	for cursor.Next(ctx) {
		var p struct {
			ProductId   string  `bson:"_id"`
			Name        string  `bson:"name"`
			MerchantID  string  `bson:"merchantid"`
			Price       float64 `bson:"price"`
			Description string  `bson:"description"`
		}
		if err := cursor.Decode(&p); err != nil {
			log.Println("decode error:", err)
			continue
		}

		products = append(products, &pb.Product{
			ProductId:   p.ProductId,
			Name:        p.Name,
			MerchantId:  p.MerchantID,
			Price:       float64(p.Price),
			Description: p.Description,
		})
	}

	return &pb.GetProductResponse{Products: products}, nil
}

func (s *MongoStore) UpdateProduct(ctx context.Context, req *pb.UpdateProductRequest) (*pb.UpdateProductResponse, error) {
	if req.ProductId == "" {
		return nil, errors.New("product_id is required")
	}

	objID, err := primitive.ObjectIDFromHex(req.ProductId)
	if err != nil {
		return nil, errors.New("invalid product_id")
	}

	updateFields := bson.M{}
	if req.Name != "" {
		updateFields["name"] = req.Name
	}
	if req.Description != "" {
		updateFields["description"] = req.Description
	}
	if req.Price != 0 {
		updateFields["price"] = float64(req.Price)
	}

	if len(updateFields) == 0 {
		return nil, errors.New("no fields provided to update")
	}

	updateFields["updated_at"] = time.Now()

	filter := bson.M{"_id": objID}
	update := bson.M{"$set": updateFields}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var updatedProduct bson.M
	err = s.coll.FindOneAndUpdate(ctx, filter, update, opts).Decode(&updatedProduct)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("product not found")
		}
		return nil, err
	}

	// Build response
	return &pb.UpdateProductResponse{
		Product: &pb.Product{
			Name:        updatedProduct["name"].(string),
			Description: updatedProduct["description"].(string),
			Price:       updatedProduct["price"].(float64),
		},
	}, nil
}

func (s *MongoStore) DeleteProduct(ctx context.Context, req *pb.DeleteProductRequest) (*pb.DeleteProductResponse, error) {
	if req.ProductId == "" {
		return nil, errors.New("product_id is required")
	}

	objID, err := primitive.ObjectIDFromHex(req.ProductId)
	if err != nil {
		return nil, errors.New("invalid product_id")
	}

	filter := bson.M{"_id": objID}
	res, err := s.coll.DeleteOne(ctx, filter)
	if err != nil {
		return nil, err
	}
	if res.DeletedCount == 0 {
		return nil, errors.New("product not found")
	}

	return &pb.DeleteProductResponse{
		Response: "product deleted successfully",
	}, nil
}
func (s *MongoStore) Close(ctx context.Context) error {
	return s.client.Disconnect(ctx)
}
