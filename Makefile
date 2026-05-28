.PHONY: dev dev-backend dev-frontend build build-backend build-frontend test test-backend test-frontend lint fmt tidy clean

dev:
	@echo "Run 'make dev-backend' and 'make dev-frontend' in separate terminals."

dev-backend:
	cd backend && go run ./cmd/server

dev-frontend:
	cd frontend && npm run dev

build: build-backend build-frontend

build-backend:
	cd backend && go build -o bin/server ./cmd/server

build-frontend:
	cd frontend && npm run build

test: test-backend test-frontend

test-backend:
	cd backend && go test ./...

test-frontend:
	cd frontend && npm test --silent

lint:
	cd backend && go vet ./...
	cd frontend && npm run lint --silent

fmt:
	cd backend && gofmt -w .

tidy:
	cd backend && go mod tidy

clean:
	rm -rf backend/bin frontend/dist
