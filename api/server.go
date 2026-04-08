package api

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"buf.build/go/protovalidate"
	"connectrpc.com/connect"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/domains/appointments"
	"github.com/MaraSystems/timesense/domains/calendars"
	"github.com/MaraSystems/timesense/domains/users"
	"github.com/MaraSystems/timesense/interceptors"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/pb/timesense/v1/timesensev1connect"
	"github.com/MaraSystems/timesense/utils"
	"github.com/redis/go-redis/v9"
	"github.com/rs/cors"
)

type Server struct {
	timesensev1connect.UnimplementedTimeSenseServiceHandler
	config             *utils.Config
	store              db.Store
	cache              *redis.Client
	validator          protovalidate.Validator
	userHandler        *users.Handler
	calendarHandler    *calendars.Handler
	appointmentHandler *appointments.Handler
}

func NewServer(config *utils.Config, store db.Store, cache *redis.Client) (*Server, error) {
	v, err := protovalidate.New()
	if err != nil {
		return nil, fmt.Errorf("failed to init validator: %w", err)
	}

	server := &Server{
		config:             config,
		store:              store,
		cache:              cache,
		validator:          v,
		userHandler:        users.NewHandler(config, store, cache),
		calendarHandler:    calendars.NewHandler(config, store, cache),
		appointmentHandler: appointments.NewHandler(config, store, cache),
	}

	return server, nil
}

func TestServer(store db.Store, cache *redis.Client) (*Server, error) {
	config := utils.Config{
		DBDriver:      "pgx",
		DBSource:      "postgresql://root:secret@localhost:5432/timesense?sslmode=disable",
		ServerAddress: "localhost:8080",
	}

	return NewServer(&config, store, cache)
}

func (s *Server) Start() error {
	mux := http.NewServeMux()
	path, handler := timesensev1connect.NewTimeSenseServiceHandler(
		s,
		connect.WithInterceptors(
			interceptors.NewLoggerInterceptor(),
			interceptors.NewValidationInterceptor(s.validator),
		),
	)
	mux.Handle(path, handler)

	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{s.config.ClientOrigin}, // simpler than func
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Origin", "Content-Type", "Authorization"},
		ExposedHeaders:   []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * int(time.Hour),
	}).Handler(mux)

	p := new(http.Protocols)
	p.SetHTTP1(true)

	p.SetUnencryptedHTTP2(true)
	svr := http.Server{
		Addr:      s.config.ServerAddress,
		Handler:   corsHandler,
		Protocols: p,
	}

	log.Printf("starting gRPC server on port %s...", s.config.ServerAddress)
	svr.ListenAndServe()
	return nil
}

func (s *Server) Ping(ctx context.Context, _ *timesensev1.PingRequest) (*timesensev1.PingResponse, error) {
	// The implementation of the Ping method will be added in the next steps.
	return &timesensev1.PingResponse{
		Success: true,
		Message: "Hello!",
	}, nil
}
