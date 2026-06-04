BINARY := bin/id-manager
WEB := web

.PHONY: all web build run dev test vet fmt clean docker

all: build

## web: build the React SPA into web/dist (embedded by the Go build)
web:
	cd $(WEB) && npm ci && npm run build

## build: build the web UI then the Go binary with the UI embedded
build: web
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BINARY) ./cmd/id-manager

## run: build everything and run locally (embedded SQLite)
run: build
	./$(BINARY)

## dev: run Go API and Vite dev server with hot reload (two terminals recommended)
dev:
	@echo "API:  go run ./cmd/id-manager"
	@echo "UI:   cd web && npm run dev   (proxies /api to :7070)"

## test: run Go tests
test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

## docker: build the all-in-one container image
docker:
	docker build -t id-manager:latest .

clean:
	rm -rf $(BINARY) data $(WEB)/dist $(WEB)/node_modules
