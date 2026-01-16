.PHONY: proto build test clean

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/bpconf/v1/sidecar.proto

build: proto
	go build -o bin/gateway ./cmd/gateway
	go build -o bin/sidecar ./cmd/sidecar

test:
	go test -v ./...

clean:
	rm -rf bin/ gen/
