package main

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/lib/pq"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	db, err := sql.Open("postgres", "postgres://postgres:postgres@localhost:5432/jobsdb?sslmode=disable")
	failOnError(err, "Failed to connect DB")
	defer db.Close()

	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	failOnError(err, "Failed to connect to RabbitMQ")
	defer conn.Close()

	ch, err := conn.Channel()
	failOnError(err, "Failed to open a channel")
	defer ch.Close()

	q, err := ch.QueueDeclare(
		"hello", // name
		false,   // durable
		false,   // delete when unused
		false,   // exclusive
		false,   // no-wait
		nil,     // arguments
	)
	failOnError(err, "Failed to declare a queue")

	//consume from queue
	msgs, err := ch.Consume(
		q.Name, // queue
		"",     // consumer
		false,  // auto-ack
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	failOnError(err, "Failed to register a consumer")

	var forever chan struct{}

	go func() {
		for d := range msgs {
			jobID := string(d.Body)

			log.Println("Job in queue to be processed with id:", jobID)

			// simulate work
			time.Sleep(2 * time.Second)

			//update db
			_, err := db.Exec(
				"UPDATE jobs SET status=$1, updated_at = now() WHERE id=$2",
				"DONE",
				jobID,
			)
			if err != nil {
				log.Println("❌ DB update failed")
				d.Nack(false, true) // retry later
				continue
			}

			log.Printf("done job with ID: %s", jobID)
			d.Ack(false)
		}
	}()

	log.Printf(" [*] Waiting for messages. To exit press CTRL+C")
	<-forever
}

func failOnError(err error, msg string) {
	if err != nil {
		log.Panicf("%s: %s", msg, err)
	}
}
