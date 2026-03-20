SPEC_URL := https://test.api.cheqi.io/v3/api-docs.yaml

.PHONY: fetch-spec build test vet

fetch-spec:
	curl -fsSL $(SPEC_URL) -o openapi.yaml
	@echo "Spec updated. Review changes and update models if needed."

build:
	go build ./...

test:
	go test ./... -v

vet:
	go vet ./...
