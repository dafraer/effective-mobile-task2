default: run
run:
	go run cmd/main.go
migrate:
	migrate create -ext sql -dir db/migrations -seq create_subscriptions_table
test:
	go test ./...
swag:
	swag init -g ./cmd/main.go
docker-amd:
	#Pass version using command line variable
	sudo docker build --no-cache  --platform linux/amd64 -t  dafraer/effective-mobile-task2:$(VERSION)-amd64 .
	docker push dafraer/effective-mobile-task2:$(VERSION)-amd64
docker-arm:
	#Pass version using command line variable
	sudo docker build --no-cache  --platform linux/arm64 -t dafraer/effective-mobile-task2:$(VERSION)-arm64 .
	docker push dafraer/effective-mobile-task2:$(VERSION)-arm64


