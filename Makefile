.PHONY: fmt test race vet run migrate web-test web-build
fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')
test:
	go test ./...
race:
	go test -race ./...
vet:
	go vet ./...
run:
	go run ./cmd/server
migrate:
	go run ./cmd/migrate
web-test:
	cd web && npm test -- --run
web-build:
	cd web && npm run build
