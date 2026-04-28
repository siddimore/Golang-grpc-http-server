package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	grpcapi "github.com/example/go-hybrid-production/internal/api/grpcapi"
	"github.com/example/go-hybrid-production/internal/api/rest"
	"github.com/example/go-hybrid-production/internal/config"
	"github.com/example/go-hybrid-production/internal/repository"
	"github.com/example/go-hybrid-production/internal/service"
	userpb "github.com/example/go-hybrid-production/proto/userpb"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"google.golang.org/grpc"
)

func main() {
	cfg := config.Load()

	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mongoClient, err := connectMongo(rootCtx, cfg.MongoURI)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		_ = mongoClient.Disconnect(context.Background())
	}()

	db := mongoClient.Database(cfg.MongoDB)
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)

	grpcServer, grpcLis := buildGRPCServer(cfg.GRPCAddr, userService)
	httpServer := buildRESTServer(cfg.RESTAddr, userService)

	go func() {
		log.Printf("gRPC server listening on %s", cfg.GRPCAddr)
		if err := grpcServer.Serve(grpcLis); err != nil {
			log.Printf("gRPC server stopped: %v", err)
		}
	}()

	go func() {
		log.Printf("REST server listening on %s", cfg.RESTAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("REST server stopped: %v", err)
		}
	}()

	<-rootCtx.Done()
	log.Println("shutdown started")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("REST shutdown error: %v", err)
	}

	grpcServer.GracefulStop()
	log.Println("shutdown complete")
}

func connectMongo(ctx context.Context, uri string) (*mongo.Client, error) {
	connectCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(connectCtx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}

	pingCtx, pingCancel := context.WithTimeout(ctx, 5*time.Second)
	defer pingCancel()

	if err := client.Ping(pingCtx, nil); err != nil {
		return nil, err
	}

	return client, nil
}

func buildRESTServer(addr string, userService *service.UserService) *http.Server {
	router := gin.Default()

	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	userHandler := rest.NewUserHandler(userService)
	userHandler.RegisterRoutes(router)

	return &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
}

func buildGRPCServer(addr string, userService *service.UserService) (*grpc.Server, net.Listener) {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer()
	userpb.RegisterUserServiceServer(server, grpcapi.NewUserServer(userService))

	return server, lis
}
