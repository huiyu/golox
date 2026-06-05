BINARY := golox
BIN_DIR := bin
PKG := ./...

.PHONY: all build run test cover vet fmt tidy clean

all: build

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(BINARY) ./cmd/golox

run: build
	./$(BIN_DIR)/$(BINARY) $(ARGS)

test:
	go test $(PKG)

cover:
	go test -coverprofile=coverage.out $(PKG)
	go tool cover -html=coverage.out

vet:
	go vet $(PKG)

fmt:
	gofmt -s -w .

tidy:
	go mod tidy

clean:
	rm -rf $(BIN_DIR) coverage.out
