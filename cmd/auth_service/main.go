package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	pb "github.com/HunterXIII/auth_service/gen"
	"github.com/HunterXIII/auth_service/handler"
	"github.com/HunterXIII/auth_service/notification"
	"github.com/HunterXIII/auth_service/repo"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	amqp "github.com/rabbitmq/amqp091-go"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
)

func main() {

	// Load env file
	godotenv.Load()

	// Init logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Connect to DB
	connectString := fmt.Sprintf("postgres://%s:%s@localhost:5436/%s", os.Getenv("POSTGRES_USER"), os.Getenv("POSTGRES_PASSWORD"), os.Getenv("POSTGRES_DB"))
	db, err := sql.Open("pgx", connectString)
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

	// Connect to rabbit
	conn, err := amqp.Dial(fmt.Sprintf("amqp://%s:%s@%s:5672/", os.Getenv("RABBIT_USER"), os.Getenv("RABBIT_PASSWORD"), os.Getenv("RABBIT_HOST")))
	if err != nil {
		logger.Error("Failed connect to rabbit", "error", err)
		return
	}
	defer conn.Close()
	notificationProducer, err := notification.NewNotificationProducer(conn)
	if err != nil {
		logger.Error("Failed connect to rabbit", "error", err)
		return
	}

	// Init
	userRepo := repo.NewUsersRepository(db, logger)
	userHandler := handler.NewUsersHandler(userRepo, logger, notificationProducer)

	// Handle
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(); err != nil {
			logger.Error("Failed ping the database", "error", err)
			handler.WriteJson(http.StatusServiceUnavailable, "Service is not working", w)
			return
		}
		handler.WriteJson(http.StatusOK, "Service is working", w)
	})

	// docs
	// Регистрация эндпоинта для Swagger UI
	mux.Handle("/docs/", httpSwagger.Handler(
		httpSwagger.URL("/api-docs/openapi.yaml"),
	))
	mux.HandleFunc("/api-docs/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./api/openapi.yaml")
	})

	// Endpoints
	mux.Handle("POST /register", userHandler.Register())
	mux.Handle("POST /login", userHandler.Login())
	mux.Handle("GET /users/{id}", userHandler.GetUserById())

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
