.PHONY: templ
templ:
	templ generate

.PHONY: dev
dev: templ
	go run cmd/staticpub/main.go

.PHONY: test
test:
	go test ./... -v
