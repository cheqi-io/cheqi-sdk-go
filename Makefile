SPEC_URL := https://test.api.cheqi.io/v3/api-docs.yaml

.PHONY: fetch-spec generate build test vet

fetch-spec:
	curl -fsSL $(SPEC_URL) -o openapi.yaml
	@echo "Spec updated. Run 'make generate' to regenerate models."

generate:
	go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen --config oapi-codegen.yaml openapi.yaml

build:
	go build ./...

test:
	go test ./... -v

vet:
	go vet ./...
