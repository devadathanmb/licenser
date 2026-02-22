BINARY := licenser
MODULE := github.com/devadathanmb/licenser-cli

.PHONY: build test test-unit test-integration fmt lint vet clean

build:
	go build -o $(BINARY) .

test: test-unit test-integration

test-unit:
	go test -race $(shell go list ./... | grep -v '^$(MODULE)$$')

test-integration:
	go test -race -count=1 -v ./.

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
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed, skipping"; \
	fi

clean:
	rm -f $(BINARY)
