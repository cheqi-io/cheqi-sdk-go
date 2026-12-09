ENV ?= $(if $(env),$(env),test)

SPEC_LOCAL_URL := http://localhost:8080/v3/api-docs.yaml
SPEC_TEST_URL := https://test.api.cheqi.io/v3/api-docs.yaml
SPEC_SANDBOX_URL := https://sandbox.api.cheqi.io/v3/api-docs.yaml
SPEC_PROD_URL := https://api.cheqi.io/v3/api-docs.yaml

ifneq (,$(filter local LOCAL,$(ENV)))
SPEC_URL := $(SPEC_LOCAL_URL)
else ifneq (,$(filter test TEST,$(ENV)))
SPEC_URL := $(SPEC_TEST_URL)
else ifneq (,$(filter sandbox SANDBOX,$(ENV)))
SPEC_URL := $(SPEC_SANDBOX_URL)
else ifneq (,$(filter prod PROD,$(ENV)))
SPEC_URL := $(SPEC_PROD_URL)
else
$(error Unsupported ENV '$(ENV)'. Use one of: local, test, sandbox, prod)
endif

.PHONY: fetch-spec generate build test vet spec-check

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

spec-check:
	@curl -fsSL $(SPEC_URL) -o openapi.yaml.tmp
	@if diff -q openapi.yaml openapi.yaml.tmp > /dev/null 2>&1; then \
		echo "Spec is up to date."; \
	else \
		echo "ERROR: Local openapi.yaml differs from $(SPEC_URL)"; \
		echo "Run 'make fetch-spec && make generate' to update."; \
		diff openapi.yaml openapi.yaml.tmp || true; \
		rm openapi.yaml.tmp; \
		exit 1; \
	fi
	@rm -f openapi.yaml.tmp
