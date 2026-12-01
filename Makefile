.PHONY: build run test clean

BINARY_NAME=lsql
BUILD_DIR=bin

build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/lsql

run: build
	./$(BUILD_DIR)/$(BINARY_NAME)

test:
	CGO_ENABLED=0 go test -v ./...

clean:
	rm -rf $(BUILD_DIR)
