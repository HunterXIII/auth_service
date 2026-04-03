package main

import (
	"context"
	"database/sql"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	pb "github.com/HunterXIII/auth_service/gen"
	_ "github.com/jackc/pgx/v5/stdlib"
	"google.golang.org/grpc"
)

func main() {

	// Init logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Init DB
	db, err := sql.Open("pgx", "postgres://user:pass@localhost:5436/users")
	if err != nil {
		logger.Error("Failed connect to database", "error", err)
		return
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		logger.Error("Failed ping the database", "error", err)
		return
	}

	logger.Info("Succesful connect to database")

	// Handle
	mux := http.NewServeMux()

	// Start http server
	http_srv := http.Server{
		Addr:        ":8080",
		Handler:     mux,
		ReadTimeout: 5 * time.Second,
	}

	go http_srv.ListenAndServe()
	logger.Info("Http Server is running", "address", "http://localhost:8080")

	// Start gRPC
	lis, err := net.Listen("tcp", ":9091")
	if err != nil {
		slog.Error("Failed to open port", "error", err)
		return
	}

	grpc_srv := grpc.NewServer()
	pb.RegisterAuthServiceServer(grpc_srv, pb.UnimplementedAuthServiceServer{})
	go grpc_srv.Serve(lis)
	logger.Info("gRPC Server is running")

	// Stopping...
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	<-stop
	logger.Info("Service is stopping...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	http_srv.Shutdown(shutdownCtx)
	logger.Info("Service was stopped")
}
