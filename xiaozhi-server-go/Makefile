# Makefile for building the Go project

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
BINARY_NAME=xiaozhi-server
BINARY_PATH=./src/main.go

all: build frontend-build

build:
	$(GOBUILD) -o $(BINARY_NAME) -v $(BINARY_PATH)

frontend-install:
	cd frontend && npm install

frontend-build: frontend-install
	cd frontend && npm run build

frontend-clean:
	cd frontend && rm -rf node_modules dist

clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	$(MAKE) frontend-clean

run:
	$(GOBUILD) -o $(BINARY_NAME) -v $(BINARY_PATH)
	./$(BINARY_NAME)
