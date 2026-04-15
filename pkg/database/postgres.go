package database

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5"
)

func Connect(url string) *pgx.Conn {

	conn, err := pgx.Connect(context.Background(), url)

	if err != nil {
		log.Fatal(err)
	}

	return conn
}