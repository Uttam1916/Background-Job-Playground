#!/bin/bash

# Stop and remove existing container if it exists
docker rm -f rabbitmq 2>/dev/null

# Run RabbitMQ with management UI
docker run -d \
  --hostname rabbit \
  --name rabbitmq \
  -p 5672:5672 \
  -p 15672:15672 \
  rabbitmq:3-management

echo "RabbitMQ is running 🚀"
echo "AMQP  : localhost:5672"
echo "UI    : http://localhost:15672 (guest / guest)"
