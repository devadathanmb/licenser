BINARY := licenser
MODULE := github.com/devadathanmb/licenser-cli

.PHONY: build test fmt lint vet clean

build:
	go build -o $(BINARY) .

test:
	go test -race ./...

fmt:
	@files="$$(find . -type f -name '*.go' -not -path './vendor/*')"; \
	if [ -z "$$files" ]; then \
		exit 0; \
	fi; \
	unformatted="$$(gofmt -s -l $$files)"; \
	if [ -n "$$unformatted" ]; then \
		echo "The following files are not gofmt -s formatted:"; \
		echo "$$unformatted"; \
		echo "Run: gofmt -s -w <files>"; \
		exit 1; \
	fi

vet:
	go vet ./...

lint: fmt vet
	@command -v golangci-lint >/dev/null 2>&1 && golangci-lint run || echo "golangci-lint not installed, skipping"

clean:
	rm -f $(BINARY)
