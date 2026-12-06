.PHONY: build test

build:
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o ipcard .

test:
	CGO_ENABLED=0 go test ./...
