# Stop and remove existing container if it exists
docker rm -f rabbitmq 2>/dev/null
docker rm -f postgres 2>/dev/null