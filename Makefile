.PHONY: all build test lint fmt clean run-ncc run-agent run-dash dev up down

# ─── Build ───────────────────────────────────────────
all: build-ncc build-agent build-dash

build: build-ncc build-agent build-dash

build-ncc:
	cd ncc && go build -o ../bin/ncc ./cmd/ncc

build-agent:
	cd agent && cargo build --release
	cp agent/target/release/narad-agent bin/

build-dash:
	cd dashboard && npm run build

# ─── Test ────────────────────────────────────────────
test: test-ncc test-agent test-dash

test-ncc:
	cd ncc && go test ./... -v -race -cover -count=1

test-ncc-short:
	cd ncc && go test ./... -short -cover -count=1

test-agent:
	cd agent && cargo test

test-dash:
	cd dashboard && npm run test

# ─── Lint ────────────────────────────────────────────
lint: lint-ncc lint-agent lint-dash

lint-ncc:
	cd ncc && golangci-lint run ./...

lint-agent:
	cd agent && cargo clippy -- -D warnings
	cd agent && cargo fmt -- --check

lint-dash:
	cd dashboard && npm run lint

# ─── Format ──────────────────────────────────────────
fmt: fmt-ncc fmt-agent fmt-dash

fmt-ncc:
	cd ncc && gofmt -w .
	cd ncc && goimports -w .

fmt-agent:
	cd agent && cargo fmt

fmt-dash:
	cd dashboard && npm run format

# ─── Run ─────────────────────────────────────────────
run-ncc:
	cd ncc && go run ./cmd/ncc

run-agent:
	cd agent && cargo run

run-dash:
	cd dashboard && npm run dev

# ─── Docker ──────────────────────────────────────────
up:
	docker compose up -d

down:
	docker compose down

dev: up
	$(MAKE) run-ncc &
	$(MAKE) run-dash

# ─── Clean ───────────────────────────────────────────
clean:
	rm -rf bin/
	cd ncc && go clean
	cd agent && cargo clean
	cd dashboard && rm -rf dist/ node_modules/.vite

# ─── Proto ───────────────────────────────────────────
proto:
	cd ncc && buf generate
	cd agent && cargo build -p narad-proto
