GO := /usr/local/go/bin/go
GOCACHE := /tmp/group-subscription-go-cache

.PHONY: test build-prod build-demo run-prod run-demo

test:
	GOCACHE=$(GOCACHE) $(GO) test ./...

build-demo:
	GOCACHE=$(GOCACHE) $(GO) build -o ./app/bot-demo ./cmd/demo

run-demo:
	GOCACHE=$(GOCACHE) $(GO) run ./cmd/demo
