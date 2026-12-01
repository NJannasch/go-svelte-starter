IMAGE   := localhost/go-svelte-starter
BIN_DIR := bin
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: check build dev clean

check:
	podman build --target test --build-arg VERSION=$(VERSION) -t $(IMAGE)-test .

build:
	podman build --target runtime --build-arg VERSION=$(VERSION) -t $(IMAGE) .
	mkdir -p $(BIN_DIR)
	cid=$$(podman create $(IMAGE)); \
	podman cp $$cid:/app $(BIN_DIR)/app || { podman rm -f $$cid >/dev/null; exit 1; }; \
	podman rm -f $$cid >/dev/null
	@ls -lh $(BIN_DIR)/app

dev:
	@echo "Terminal 1: go run ./cmd/app --listen 127.0.0.1:8080"
	@echo "Terminal 2: cd frontend && npm run dev"

clean:
	rm -rf $(BIN_DIR)
	-podman rmi $(IMAGE) $(IMAGE)-test 2>/dev/null
