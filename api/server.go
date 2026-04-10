package api

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"buf.build/go/protovalidate"
	"connectrpc.com/connect"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/interceptors"
	"github.com/MaraSystems/timesense/internal/appointments"
	"github.com/MaraSystems/timesense/internal/calendars"
	"github.com/MaraSystems/timesense/internal/users"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/pb/timesense/v1/timesensev1connect"
	"github.com/MaraSystems/timesense/utils"
	"github.com/redis/go-redis/v9"
	"github.com/rs/cors"
)

// publicRoutes defines RPC endpoints that don't require authentication.
var publicRoutes = map[string]bool{
	"/timesense.v1.TimeSenseService/Ping":       true,
	"/timesense.v1.TimeSenseService/CreateUser": true,
	"/timesense.v1.TimeSenseService/Login":      true,
}

// Server implements the TimeSenseService gRPC service with all RPC handlers.
type Server struct {
	timesensev1connect.UnimplementedTimeSenseServiceHandler
	config             *utils.Config
	store              db.Store
	cache              *redis.Client
	tokenMaker         *utils.TokenMaker
	validator          protovalidate.Validator
	userHandler        *users.Handler
	calendarHandler    *calendars.Handler
	appointmentHandler *appointments.Handler
}

// NewServer creates a new Server instance with all dependencies initialized.
// It sets up the validator, token maker, and all domain handlers.
func NewServer(config *utils.Config, store db.Store, cache *redis.Client) (*Server, error) {
	v, err := protovalidate.New()
	if err != nil {
		return nil, fmt.Errorf("failed to init validator: %w", err)
	}

	tokenMaker, err := utils.NewTokenMaker(config.AccessSecretKey)
	if err != nil {
		return nil, fmt.Errorf("failed to init token maker: %w", err)
	}

	server := &Server{
		config:             config,
		store:              store,
		cache:              cache,
		validator:          v,
		tokenMaker:         tokenMaker,
		userHandler:        users.NewHandler(config, store, cache, tokenMaker),
		calendarHandler:    calendars.NewHandler(config, store, cache),
		appointmentHandler: appointments.NewHandler(config, store, cache),
	}

	return server, nil
}

// TestServer creates a Server instance with test configuration.
func TestServer(store db.Store, cache *redis.Client) (*Server, error) {
	config := utils.Config{
		DBDriver:        "pgx",
		DBSource:        "postgresql://root:secret@localhost:5432/timesense?sslmode=disable",
		ServerAddress:   "localhost:8080",
		AccessSecretKey: "12345678901234567890123456789012",
	}

	return NewServer(&config, store, cache)
}

// Start initializes and starts the HTTP server with gRPC handlers and CORS support.
func (s *Server) Start() error {
	mux := http.NewServeMux()
	path, handler := timesensev1connect.NewTimeSenseServiceHandler(
		s,
		connect.WithInterceptors(
			interceptors.NewAuthInterceptor(s.tokenMaker, s.store, s.cache, publicRoutes),
			interceptors.NewLoggerInterceptor(),
			interceptors.NewValidationInterceptor(s.validator),
			interceptors.NewRecoverInterceptor(),
		),
	)
	mux.Handle(path, handler)

	corsHandler := cors.New(cors.Options{
		AllowedOrigins: []string{s.config.ClientOrigin}, // simpler than func
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{
			"Origin",
			"Content-Type",
			"Authorization",
			"Connect-Protocol-Version",
			"Connect-Timeout-Ms",
			"X-User-Agent",
			"X-Grpc-Web",
			"Grpc-Timeout",
		},
		ExposedHeaders: []string{
			"Content-Length",
			"Content-Type",
			"Grpc-Status",
			"Grpc-Message",
			"Grpc-Status-Details-Bin",
			"Connect-Status",
		},
		AllowCredentials: true,
		MaxAge:           12 * 3600,
	}).Handler(mux)

	p := new(http.Protocols)
	p.SetHTTP1(true)

	p.SetUnencryptedHTTP2(true)
	svr := http.Server{
		Addr:      s.config.ServerAddress,
		Handler:   corsHandler,
		Protocols: p,
	}

	err := svr.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed to start: %v", err)
	}

	log.Printf("starting gRPC server on port %s...", s.config.ServerAddress)
	return nil
}

// Ping handles the Ping RPC request for health checking.
func (s *Server) Ping(ctx context.Context, _ *timesensev1.PingRequest) (*timesensev1.PingResponse, error) {
	// The implementation of the Ping method will be added in the next steps.
	return &timesensev1.PingResponse{
		Success: true,
		Message: "Hello!",
	}, nil
}
