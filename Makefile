all: install run-client-gui

install:
	go mod download

run-server:
	go run ./src

run-client:
	go run ./cli

run-client-gui:
	go run ./gui

lint:
	gofmt -l
	go vet

clean:
	???
