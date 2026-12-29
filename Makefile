GO ?= $(shell command -v go 2>/dev/null || echo $(HOME)/sdk/go/bin/go)
COMPOSE ?= docker compose
TEST_MYSQL ?= root:lexicon-root@tcp(127.0.0.1:3306)/
API ?= http://127.0.0.1:8080

.PHONY: build test test-integration up demo down logs datasets load fixtures-check docker-trim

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

# Import two releases of the demo app into the running stack. Release 1.1
# changes a few strings; only those are sent to the worker.
demo:
	curl -fsS -o /dev/null -X POST $(API)/api/projects -d '{"slug":"demo","name":"Demo"}'
	curl -fsS -o /dev/null -X POST $(API)/api/projects/demo/releases -d '{"name":"1.0"}'
	curl -fsS -o /dev/null -X POST "$(API)/api/projects/demo/releases/1.0/files?resource=demo.ts&locale=en" --data-binary @fixtures/ts/demo_en.ts
	curl -fsS -o /dev/null -X POST "$(API)/api/projects/demo/releases/1.0/files?resource=demo.ts&locale=de" --data-binary @fixtures/ts/demo_de.ts
	curl -fsS -o /dev/null -X POST $(API)/api/projects/demo/releases -d '{"name":"1.1"}'
	curl -fsS -o /dev/null -X POST "$(API)/api/projects/demo/releases/1.1/files?resource=demo.ts&locale=en" --data-binary @fixtures/ts/demo_en_v2.ts
	@echo "Review: $(API)/review?project=demo&release=1.1&locale=de"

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
