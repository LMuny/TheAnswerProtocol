all: install run-client-gui

install:
	go mod download

run-server:
	go run ./src

run-client:

run-client-gui:

lint:
	gofmt -l
	go vet

clean:
