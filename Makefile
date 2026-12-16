.PHONY: build run
build:
	go build

run: build
	./lichtjes
	
