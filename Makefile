.PHONY: build test lint coverage coverage-html clean

build:
	go build -o mf .

test:
	go test -race -count=1 ./...

lint:
	golangci-lint run ./...

coverage.out:
	go test -race -coverprofile=coverage.out ./...

coverage: coverage.out
	go tool cover -func=coverage.out

coverage-html: coverage.out
	go tool cover -html=coverage.out -o coverage.html

clean:
	rm -f mf coverage.out coverage.html
