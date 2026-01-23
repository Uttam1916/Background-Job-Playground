package main

import (
	"context"
	"log"
	"net/http"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	//create a connection
	conn, err := amqp.Dial("amqp://localhost:5672/")
	failOnError(err, "Failed to connect to RabbitMQ")
	defer conn.Close()

	//create a channel on the connection
	ch, err := conn.Channel()
	failOnError(err, "Failed to create channel")
	defer ch.Close()

	failOnError(err, "Failed to declare a queue")

	//postreq handler
	http.HandleFunc("/jobs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		ch, err := conn.Channel()
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		defer ch.Close()

		//create queue
		q, err := ch.QueueDeclare(
			"hello",
			false,
			false,
			false,
			false,
			nil,
		)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		err = ch.PublishWithContext(
			ctx,
			"",
			q.Name,
			false,
			false,
			amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte("hello world"),
			},
		)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte("job queued"))
	})

	//start server
	http.ListenAndServe(":8080", nil)
}

func failOnError(err error, msg string) {
	if err != nil {
		log.Panicf("%s: %s", msg, err)
	}
}
