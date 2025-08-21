package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-auth/proto/pb"
	"github.com/yesetoda/mini-commerce/github.com/yesetoda/mini-commerce/mini-commerce-auth/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

type Store interface {
	Register(ctx context.Context, regsiterReq *pb.RegisterRequest) (*pb.RegisterResponse, error)
	Login(ctx context.Context, loginReq *pb.LoginRequest) (*pb.LoginResponse, error)
	GetUser(ctx context.Context, userId, email, role string) (*pb.User, error)
	UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserResponse, error)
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
	coll := client.Database("mini_commerce").Collection("users")
	_, err = coll.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)},
	)
	if err != nil {
		return nil, err
	}
	return &MongoStore{client: client, coll: coll, conf: cfg}, nil
}

func (s *MongoStore) Register(ctx context.Context, regsiterReq *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	hashedPass, err := bcrypt.GenerateFromPassword([]byte(regsiterReq.Password), bcrypt.DefaultCost)
	if err != nil {
		return &pb.RegisterResponse{}, err
	}
	regsiterReq.Password = string(hashedPass)
	res, err := s.coll.InsertOne(ctx, regsiterReq)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return &pb.RegisterResponse{}, err
		}
		return &pb.RegisterResponse{}, err
	}

	insertedID := res.InsertedID.(primitive.ObjectID)

	user := pb.User{
		Uid:     insertedID.Hex(),
		Email:   regsiterReq.Email,
		Role:    regsiterReq.Role,
		Balance: regsiterReq.Balance,
	}
	resp := pb.RegisterResponse{
		User:            &user,
		RegisterMessage: "user registered successfully",
	}
	return &resp, err
}

func (s *MongoStore) GetUser(ctx context.Context, userId, email, role string) (*pb.User, error) {
	filter := bson.M{}
	if userId == "" {
		return nil, fmt.Errorf("user id is empty")
	}
	uid, err := primitive.ObjectIDFromHex(userId)
	if err != nil {
		return nil, err
	}
	filter["_id"] = uid
	if email != "" {
		filter["email"] = email
	}
	roleMap := map[string]int{"MERCHANT": 1, "CONSUMER": 1}
	val, ok := roleMap[role]
	if ok {
		filter["role"] = val
	}
	type mongoUser struct {
		ID       primitive.ObjectID `bson:"_id"`
		Email    string             `bson:"email"`
		Password string             `bson:"password"`
		Role     pb.Role            `bson:"role"`
		Balance  int64              `bson:"balance"`
	}
	var user mongoUser

	err = s.coll.FindOne(ctx, filter).Decode(&user)

	if err != nil {
		return nil, err
	}

	pbUser := &pb.User{
		Uid:      user.ID.Hex(),
		Email:    user.Email,
		Role:     user.Role,
		Balance:  user.Balance,
		Password: "",
	}

	return pbUser, nil
}
func (s *MongoStore) Login(ctx context.Context, LoginReq *pb.LoginRequest) (*pb.LoginResponse, error) {
	type mongoUser struct {
		ID       primitive.ObjectID `bson:"_id"`
		Email    string             `bson:"email"`
		Password string             `bson:"password"`
		Role     pb.Role            `bson:"role"`
		Balance  int64              `bson:"balance"`
	}
	var user mongoUser

	err := s.coll.FindOne(ctx, bson.M{
		"email": LoginReq.Email,
	}).Decode(&user)

	if err != nil {
		return &pb.LoginResponse{
			LoginMesage: err.Error(),
		}, err
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(LoginReq.Password))
	if err != nil {
		return &pb.LoginResponse{
			LoginMesage: err.Error(),
		}, err
	}
	accessToken, err := utils.GenerateAccessToken(user.ID.Hex(), user.Email, user.Role.String(), s.conf.JWTSecret)
	if err != nil {
		return &pb.LoginResponse{
			LoginMesage: err.Error(),
		}, err
	}

	pbUser := &pb.User{
		Uid:      user.ID.Hex(),
		Email:    user.Email,
		Role:     user.Role,
		Balance:  user.Balance,
		Password: strings.Repeat("*", len(user.Password)),
	}

	return &pb.LoginResponse{
		LoginMesage: "successful login",
		Token:       accessToken,
		User:        pbUser,
	}, nil
}
func (s *MongoStore) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserResponse, error) {
	updateFields := bson.M{}
	incrementFields := bson.M{}

	if req.Email != "" {
		updateFields["email"] = req.Email
	}
	if req.Role != -1 {
		updateFields["role"] = req.Role
	}
	if req.Balance != 0 {
		incrementFields["balance"] = float64(req.Balance)
	}
	if req.Password != "" {
		hashed_password, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		updateFields["password"] = hashed_password
	}

	if len(updateFields) == 0 && len(incrementFields) == 0 {
		return nil, errors.New("no fields provided to update")
	}

	// Add updated_at to the updateFields
	updateFields["updated_at"] = time.Now()

	uid, err := primitive.ObjectIDFromHex(req.Uid)
	if err != nil {
		return nil, err
	}
	filter := bson.M{"_id": uid}

	// Constructing update with $set and $inc
	update := bson.M{}
	if len(updateFields) > 0 {
		update["$set"] = updateFields
	}
	if len(incrementFields) > 0 {
		update["$inc"] = incrementFields
	}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var updatedUser pb.User
	err = s.coll.FindOneAndUpdate(ctx, filter, update, opts).Decode(&updatedUser)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &pb.UpdateUserResponse{
		Response: "user updated successfully",
		User:     &updatedUser,
	}, nil
}
func (s *MongoStore) Close(ctx context.Context) error {
	return s.client.Disconnect(ctx)
}
