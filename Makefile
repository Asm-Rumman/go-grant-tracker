# Convenience targets. Plain `go build` / `go test ./...` work just as well.
BIN := bin/granttracker

.PHONY: build test vet demo clean

build:
	go build -o $(BIN) ./cmd/granttracker

test:
	go test ./...

vet:
	go vet ./...

# Runs the report against the bundled sample data (read-only).
demo: build
	$(BIN) --data examples/sample-data.json report --grant G-2026-01 --as-of 2026-07-01

clean:
	rm -rf bin
