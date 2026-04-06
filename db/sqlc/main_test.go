package db

import (
	"database/sql"
	"log"
	"os"
	"testing"

	"github.com/MaraSystems/timesense/utils"
)

var testDb *sql.DB
var testQueries *Queries

func TestMain(m *testing.M) {
	// Setup code before running tests (e.g., connect to the database)
	config, err := utils.LoadConfig("../..")
	if err != nil {
		log.Fatal("unable to load config: ", err)
	}

	testDb, err = sql.Open(config.DBDriver, config.DBSource)
	if err != nil {
		log.Fatal("unable to open database: ", err)
	}

	testQueries = New(testDb)

	// Run the tests
	exitCode := m.Run()

	// Cleanup code after tests (e.g., close database connection)

	os.Exit(exitCode)
}
