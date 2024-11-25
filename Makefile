COVERAGE_FILE ?= coverage.out

TARGET ?= flame

.PHONY: build
build:
	@echo "Выполняется go build для таргета ${TARGET}"
	@mkdir -p .bin
	@go build -o ./bin/${TARGET} ./cmd/${TARGET}

## test: run all tests
.PHONY: test
test:
	@go test -coverpkg='flame/...' --race -count=1 -coverprofile='$(COVERAGE_FILE)' ./...
	@go test -bench=. ./internal/application/generators/tests/benchmark_test.go
	@go tool cover -func='$(COVERAGE_FILE)' | grep ^total | tr -s '\t'
