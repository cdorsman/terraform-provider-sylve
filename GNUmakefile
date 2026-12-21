default: fmt lint install

build:
	go build -v ./...

install: build
	go install -v ./...

lint:
	golangci-lint run

fmt:
	gofmt -s -w -e .

test:
	go test -v -cover -timeout=120s -parallel=10 ./...

testacc:
	TF_ACC=1 go test -v -count=1 -timeout=20m ./tests/acceptance/...

.PHONY: fmt lint test testacc build install
