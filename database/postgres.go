package database

import (
	"database/sql"
	// "log"

	_ "github.com/lib/pq"
)

func ConnectDB() *sql.DB {
	connect := "host=localhost port=5432 user=doctor dbname=dev_db sslmode=disable"
	db, err := sql.Open("postgres", connect)
	if err != nil {
		panic(err.Error())
	}
	// log.Default().Print("Connected on DB")
	return db
}
