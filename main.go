package main

import (
	"database/sql"
	"log"

	"github.com/MaraSystems/timesense/api"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/utils"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	// The main function is intentionally left empty as the focus is on the server and configuration setup.
	config, err := utils.LoadConfig()
	if err != nil {
		log.Fatal("unable to load configuration: " + err.Error())
	}

	conn, err := sql.Open(config.DBDriver, config.DBSource)
	if err != nil {
		log.Fatal("unable to connect to database: " + err.Error())
	}

	store := db.NewStore(conn)
	server, err := api.NewServer(config, store)
	if err != nil {
		log.Fatal("unable to init server: " + err.Error())
	}

	if err := server.Start(); err != nil {
		log.Fatal("unable to start server: " + err.Error())
	}
}
