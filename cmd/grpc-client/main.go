package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	userpb "github.com/example/go-hybrid-production/proto/userpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	addr := flag.String("addr", "localhost:50051", "gRPC server address")
	name := flag.String("name", "Bob", "user name")
	email := flag.String("email", "bob@example.com", "user email")
	flag.Parse()

	conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := userpb.NewUserServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.CreateUser(ctx, &userpb.CreateUserRequest{
		Name:  *name,
		Email: *email,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("created user: id=%s name=%s email=%s\n", resp.GetId(), resp.GetName(), resp.GetEmail())
}
