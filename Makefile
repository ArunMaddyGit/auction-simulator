.PHONY: run run-limited test build clean

run:
	go run .

run-limited:
	go run . -vcpus=2 -memory=256

test:
	go test ./... -v -race

build:
	go build -o auction-simulator .

clean:
	rm -rf results/ auction-simulator auction-simulator.exe
