GO ?= $(shell command -v go 2>/dev/null || echo $(HOME)/sdk/go/bin/go)
COMPOSE ?= docker compose
TEST_MYSQL ?= root:lexicon-root@tcp(127.0.0.1:3306)/

.PHONY: build test test-integration up down logs datasets load fixtures-check docker-trim

build:
	$(GO) build -o bin/ ./cmd/...

test:
	$(GO) vet ./...
	$(GO) test ./...

# Needs the compose MySQL (make up).
test-integration:
	LEXICON_TEST_MYSQL='$(TEST_MYSQL)' $(GO) test -tags integration -count=1 ./...

up:
	$(COMPOSE) up -d --build

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f api worker

datasets:
	python3 datasets/acquire.py

# Import every KeePassXC release through the API.
load: build
	./bin/lexicon load -manifest datasets/manifests/keepassxc.json

fixtures-check: build
	./bin/lexicon roundtrip fixtures/ts/*.ts fixtures/xliff/*.xliff
	./bin/lexicon validate fixtures/ts/demo_de.ts fixtures/xliff/demo_de.xliff

# Drop build cache and unused images, then return freed blocks of the Colima
# VM disk to macOS.
docker-trim:
	docker builder prune -af
	docker image prune -f
	-colima ssh -- sudo fstrim -a
