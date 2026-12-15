all: install run-client-gui

install:
	go mod download

run-server:
	go run ./src

run-client:
	go run ./cli $(ADDR)

run-client-gui:
	go run ./gui $(ADDR)

lint:
	gofmt -l
	go vet

clean:
	???
