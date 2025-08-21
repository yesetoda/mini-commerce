package utils

import (
	"github.com/spf13/viper"
)

type Config struct {
	MongoURI                        string `mapstructure:"MONGO_URI"`
	AuthGRPCAddress                 string `mapstructure:"AUTH_GRPC_ADDRESS"`
	GRPCServerAddress               string `mapstructure:"GRPC_SERVER_ADDRESS"`
	JWTSecret                       string `mapstructure:"JWT_SECRET"`
	ProductServerGrpcGatewayAddress string `mapstructure:"PRODUCT_SERVER_GRPC_GATEWAY_ADDRESS"`
}

func LoadConfig() (Config, error) {
	viper.SetConfigFile("/app/products.env")
	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil {
		return Config{}, err
	}
	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return Config{}, err
	}
	return config, nil
}
