package config

import "os"

type Config struct {
	Env       string
	RESTAddr  string
	GRPCAddr  string
	MongoURI  string
	MongoDB   string
}

func Load() Config {
	return Config{
		Env:      getEnv("APP_ENV", "local"),
		RESTAddr: getEnv("REST_ADDR", ":8080"),
		GRPCAddr: getEnv("GRPC_ADDR", ":50051"),
		MongoURI: getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:  getEnv("MONGO_DB", "appdb"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
