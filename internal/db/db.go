package db

import (
	"SkincareChecker/internal/config"
	"database/sql"
	"fmt"
	"log"
)

var DB *sql.DB

func EstablishingDBConnection() {

	connStr := config.InitConfig("DATABASE_URL")
	if connStr == "" {
		log.Fatalf("DATABASE_URL environment variable is not set")
		return
	}

	db, err := sql.Open("pgx", connStr)
	if err != nil {
		log.Fatalf("cannot open postgres database: %v", err)
		return
	}

	var version string
	if err = db.QueryRow("select version()").Scan(&version); err != nil {
		log.Fatalf("cannot define postgresql db version: %v", err)
		return
	}
	fmt.Printf("version=%s\n", version)

	DB = db

}
