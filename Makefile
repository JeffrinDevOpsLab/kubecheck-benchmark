PYTHON ?= python
CLI := ./cmd/kubecheck

.PHONY: build test verify report fixtures
build:
	go build -o bin/ $(CLI)

test:
	go test ./...
	go vet ./...
	$(PYTHON) -B -m unittest discover -s tests

verify: test
	$(PYTHON) -B tests/replay.py

report:
	go run $(CLI) report

fixtures:
	go run $(CLI) fixtures
