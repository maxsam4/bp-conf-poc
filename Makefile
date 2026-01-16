.PHONY: proto build test test-integration clean docker-up docker-down

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/bpconf/v1/sidecar.proto

build: proto
	go build -o bin/gateway ./cmd/gateway
	go build -o bin/sidecar ./cmd/sidecar
	go build -o bin/bench ./cmd/bench

test:
	go test -v ./internal/...

test-integration:
	go test -v -tags=integration ./tests/...

clean:
	rm -rf bin/

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down -v

bench:
	docker compose --profile bench up --build bench
