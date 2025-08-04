.PHONY: help build start stop logs clean test

help:
	@echo "InfraDoc - Infrastructure Documentation Tool"
	@echo ""
	@echo "Available commands:"
	@echo "  make build     - Build Docker images"
	@echo "  make start     - Start services"
	@echo "  make stop      - Stop services"
	@echo "  make logs      - View logs"
	@echo "  make clean     - Clean up"
	@echo "  make test      - Run tests"

build:
	docker-compose -f docker/docker-compose.yml build

start:
	docker-compose -f docker/docker-compose.yml up -d

stop:
	docker-compose -f docker/docker-compose.yml down

logs:
	docker-compose -f docker/docker-compose.yml logs -f

clean:
	docker-compose -f docker/docker-compose.yml down -v
	rm -rf docs/* diagrams/*

test:
	go test ./...
	python -m pytest python/
