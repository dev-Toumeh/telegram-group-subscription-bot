GO := /usr/local/go/bin/go
GOCACHE := /tmp/group-subscription-go-cache

.PHONY: test build-prod build-demo run-prod run-demo

test:
	GOCACHE=$(GOCACHE) $(GO) test ./...

build-prod:
	GOCACHE=$(GOCACHE) $(GO) build -o bot ./cmd/bot

build-demo:
	GOCACHE=$(GOCACHE) $(GO) build -o ../demo/bot-demo ./cmd/demo

run-prod:
	GOCACHE=$(GOCACHE) $(GO) run ./cmd/bot

run-demo:
	GOCACHE=$(GOCACHE) $(GO) run ./cmd/demo
