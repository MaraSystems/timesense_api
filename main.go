package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/MaraSystems/timesense/api"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/utils"
	"github.com/redis/go-redis/v9"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	// The main function is intentionally left empty as the focus is on the server and configuration setup.
	config, err := utils.LoadConfig(".")
	if err != nil {
		log.Fatal("unable to load configuration: " + err.Error())
	}

	conn, err := sql.Open(config.DBDriver, config.DBSource)
	if err != nil {
		log.Fatal("unable to connect to database: " + err.Error())
	}

	cache := redis.NewClient(&redis.Options{
		Addr:     config.CacheSource,
		Password: "",
		DB:       0,
	})
	_, err = cache.Ping(context.Background()).Result()
	if err != nil {
		log.Fatal("failed to init cache: " + err.Error())
	}

	store := db.NewStore(conn)
	server, err := api.NewServer(config, store, cache)
	if err != nil {
		log.Fatal("unable to init server: " + err.Error())
	}

	if err := server.Start(); err != nil {
		log.Fatal("unable to start server: " + err.Error())
	}

	fmt.Println("Up and Running")
}
