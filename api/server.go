package api

import (
	"context"
	"fmt"
	"log"
	"net"

	"buf.build/go/protovalidate"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/domains/appointments"
	"github.com/MaraSystems/timesense/domains/calendars"
	"github.com/MaraSystems/timesense/domains/users"
	"github.com/MaraSystems/timesense/interceptors"
	"github.com/MaraSystems/timesense/pb"
	"github.com/MaraSystems/timesense/utils"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	pb.UnimplementedTimeSenseServer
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
	// The implementation of the Start method will be added in the next steps.
	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptors.LoggerInterceptor,
			interceptors.ValidationInterceptor(s.validator),
		),
	)
	pb.RegisterTimeSenseServer(server, s)
	reflection.Register(server)

	listener, err := net.Listen("tcp", s.config.ServerAddress)
	if err != nil {
		log.Fatal("unable to create listener: " + err.Error())
		return err
	}

	log.Printf("starting gRPC server on port %s...", listener.Addr().String())
	if err := server.Serve(listener); err != nil {
		log.Fatal("unable to start gRPC server: " + err.Error())
		return err
	}

	return nil
}

func (s *Server) Ping(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	// The implementation of the Ping method will be added in the next steps.
	log.Println("Ping Received")

	return &emptypb.Empty{}, nil
}
