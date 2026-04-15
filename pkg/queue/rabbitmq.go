package queue

import (
	"log"

	"github.com/streadway/amqp"
)

func Connect(url string) *amqp.Connection {

	conn, err := amqp.Dial(url)

	if err != nil {
		log.Fatal(err)
	}

	return conn
}