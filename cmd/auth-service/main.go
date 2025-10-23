package main

import (
	"fmt"
	"log"
	"net"
	"os"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"

	"yourorg/yourrepo/internal/auth"
	"yourorg/yourrepo/internal/db"
	"yourorg/yourrepo/internal/proto/authpb"
)

func main() {
	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_HOST"),
		os.Getenv("POSTGRES_PORT"),
		os.Getenv("POSTGRES_DB"),
	)
	conn, err := sqlx.Connect("postgres", dbURL)
	if err != nil {
		log.Fatalf("DB connection failed: %v", err)
	}
	defer conn.Close()

	store := db.NewSQLX(conn)
	svc := auth.NewService(store, os.Getenv("JWT_SECRET"))

	grpcServer := grpc.NewServer()
	authpb.RegisterAuthServiceServer(grpcServer, auth.NewGRPCServer(svc))

	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	log.Println("Auth gRPC service started on :50051")
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
