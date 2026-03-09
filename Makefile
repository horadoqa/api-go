APP_NAME=go-api

run:
	go run ./cmd/api/main.go

build:
	go build -o $(APP_NAME) ./cmd/api/main.go

test:
	go test -v ./...

lint:
	golangci-lint run

docker-build:
	docker build -t $(APP_NAME) .

docker-run:
	docker run -p 8080:8080 $(APP_NAME)