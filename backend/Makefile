export GOPROXY := https://proxy.golang.org
export GOCACHE ?= $(CURDIR)/.local/go-build
export GOMODCACHE ?= $(CURDIR)/.local/go-mod

SERVICES := identity catalog ordering payment gateway
COMMANDS := healthprobe

.PHONY: build web-build generate test vet setup dev stop smoke compose-up compose-down
build:
	@mkdir -p bin
	@set -e; for service in $(SERVICES); do go build -trimpath -o bin/$$service ./$$service; done
	@set -e; for command in $(COMMANDS); do go build -trimpath -o bin/$$command ./cmd/$$command; done
	@go build -trimpath -o bin/devcert ./tools/devcert

generate:
	go run ./tools/protogen

test:
	go test -race ./...
	PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts -p 'test_*.py'

vet:
	go vet ./...

setup: build
	python3 scripts/setup.py

web-build:
	npm --prefix ../frontend ci --no-audit --no-fund
	npm --prefix ../frontend run build

dev: build web-build
	python3 scripts/dev.py up

stop:
	python3 scripts/dev.py down

smoke:
	python3 scripts/smoke.py

compose-up: setup
	docker compose --env-file .env -f compose.yaml up --build -d --wait

compose-down:
	docker compose --env-file .env -f compose.yaml down
