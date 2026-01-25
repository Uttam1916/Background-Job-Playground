package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	_ "github.com/lib/pq"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	//connect to sql database
	db, err := sql.Open("postgres", "postgres://postgres:postgres@localhost:5432/jobsdb?sslmode=disable")
	failOnError(err, "Failed to connect DB")
	defer db.Close()

	//create a connection
	conn, err := amqp.Dial("amqp://localhost:5672/")
	failOnError(err, "Failed to connect to RabbitMQ")
	defer conn.Close()

	//create a channel on the connection
	ch, err := conn.Channel()
	failOnError(err, "Failed to create channel")
	defer ch.Close()

	failOnError(err, "Failed to declare a queue")

	//create an exchange
	err = ch.ExchangeDeclare(
		"jobs.exchange",
		"direct",
		true,
		false,
		false,
		false,
		nil,
	)
	failOnError(err, "exchange declare failed")

	//define all queues
	//main jobs queue -> contains all messages and sends unacknowleged messages back to exchange
	_, err = ch.QueueDeclare(
		"jobs.queue",
		true,
		false,
		false,
		false,
		amqp.Table{
			"x-dead-letter-exchange":    "jobs.exchange",
			"x-dead-letter-routing-key": "jobs.retry",
		},
	)
	failOnError(err, "jobs.queue failed")
	//retry queue -> handles messages that were'nt acknowleged
	_, err = ch.QueueDeclare(
		"jobs.queue.retry",
		true,
		false,
		false,
		false,
		amqp.Table{
			"x-message-ttl":             int32(5000),
			"x-dead-letter-exchange":    "jobs.exchange",
			"x-dead-letter-routing-key": "jobs.process",
		},
	)
	failOnError(err, "jobs.queue.retry failed")
	//dead letter queue -> graveyard for messages
	_, err = ch.QueueDeclare(
		"jobs.queue.dlq",
		true,
		false,
		false,
		false,
		nil,
	)
	failOnError(err, "jobs.queue.dlq failed")

	//bind the queues
	ch.QueueBind("jobs.queue", "jobs.process", "jobs.exchange", false, nil)
	ch.QueueBind("jobs.queue.retry", "jobs.retry", "jobs.exchange", false, nil)
	ch.QueueBind("jobs.queue.dlq", "jobs.dlq", "jobs.exchange", false, nil)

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

		//insert a row for the job
		var jobID int

		err = db.QueryRow(
			"INSERT INTO jobs (payload, status) VALUES ($1, $2) RETURNING id",
			"job from HTTP",
			"PENDING",
		).Scan(&jobID)

		if err != nil {
			log.Println("DB insert failed:", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		body := fmt.Sprintf("%d", jobID)

		err = ch.PublishWithContext(
			ctx,
			"jobs.exchange",
			"jobs.process",
			false,
			false,
			amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte(body),
			},
		)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(fmt.Sprintf("job %d queued\n", jobID)))
	})

	//start server
	http.ListenAndServe(":8080", nil)
	log.Println("server running")
}

func failOnError(err error, msg string) {
	if err != nil {
		log.Panicf("%s: %s", msg, err)
	}
}
