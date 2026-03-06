.PHONY: build run-test clean

build:
	go build -o hotreload main.go

run-test: build
	./hotreload --root ./testserver --build "go build -o ./testserver/server ./testserver/main.go" --exec "./testserver/server"

clean:
	rm -f hotreload
	rm -f testserver/server
