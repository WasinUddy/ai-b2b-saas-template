export GOTOOLCHAIN := local

SPECTRAL := webui/node_modules/.bin/spectral
SWAG := go tool -modfile=tools/go.mod swag
GOLANGCI := go tool -modfile=tools/go.mod golangci-lint
COVERAGE := go tool -modfile=tools/go.mod go-test-coverage
GOVULNCHECK := go tool -modfile=tools/go.mod govulncheck
GREMLINS := go tool -modfile=tools/go.mod gremlins

.PHONY: generate api-check api-lint api-lint-selftest schema-check schema-check-selftest build-oasdiff lint apilint test hooks-selftest dev-env-selftest check check-fast scaffold hooks webui-check dev migrate seed test-e2e vuln audit test-mutate

generate:
	$(SWAG) init -q -g api/main.go -d cmd,internal --parseInternal --requiredByDefault --outputTypes yaml -o api
	mkdir -p bin
	go build -C tools -o "$(CURDIR)/bin/openapi3" ./cmd/openapi3
	"$(CURDIR)/bin/openapi3" -in "$(CURDIR)/api/swagger.yaml" -out "$(CURDIR)/api/openapi.yaml"
	@if [ ! -d webui/node_modules ]; then pnpm --dir webui install --frozen-lockfile; fi
	pnpm --dir webui exec openapi-typescript ../api/openapi.yaml -o src/types/api.gen.ts

api-check:
	bash scripts/api-check.sh

api-lint:
	@if [ ! -x "$(SPECTRAL)" ]; then pnpm --dir webui install --frozen-lockfile; fi
	$(SPECTRAL) lint api/swagger.yaml --ruleset .spectral.yaml --fail-severity=warn

api-lint-selftest:
	bash scripts/spectral-selftest.sh

schema-check: build-oasdiff
	bash scripts/check-migration-immutability.sh
	bash scripts/check-openapi-breaking.sh

schema-check-selftest: build-oasdiff
	bash scripts/schema-check-selftest.sh

build-oasdiff:
	@mkdir -p bin
	@if [ ! -x "$(CURDIR)/bin/oasdiff" ]; then go build -C tools -o "$(CURDIR)/bin/oasdiff" github.com/oasdiff/oasdiff; fi

lint:
	$(GOLANGCI) run --allow-parallel-runners ./...

apilint:
	mkdir -p bin
	go build -C tools -o "$(CURDIR)/bin/apilint" ./cmd/apilint
	go vet -vettool="$(CURDIR)/bin/apilint" ./...
	go vet -C tools -vettool="$(CURDIR)/bin/apilint" ./...

test:
	go test -race -coverprofile=coverage.out ./...
	$(COVERAGE) --config=.testcoverage.yml
	go test -C tools -race ./...

hooks-selftest:
	bash scripts/ai-hooks/selftest.sh

dev-env-selftest:
	bash scripts/dev-env-selftest.sh

webui-check:
	@if [ ! -d webui/node_modules ]; then pnpm --dir webui install --frozen-lockfile; fi
	@cd webui && \
		status=0; \
		pnpm typecheck & p1=$$!; \
		pnpm lint & p2=$$!; \
		pnpm format:check & p3=$$!; \
		pnpm test & p4=$$!; \
		pnpm exec vite build & p5=$$!; \
		wait $$p1 || status=$$?; \
		wait $$p2 || status=$$?; \
		wait $$p3 || status=$$?; \
		wait $$p4 || status=$$?; \
		wait $$p5 || status=$$?; \
		exit $$status

# Overlap independent targets. The schema checks share build-oasdiff so they do not write that binary together.
check:
	$(MAKE) -j8 --no-print-directory \
		api-check api-lint api-lint-selftest schema-check schema-check-selftest \
		lint apilint test webui-check hooks-selftest dev-env-selftest

check-fast: lint apilint test
	@if [ ! -d webui/node_modules ]; then pnpm --dir webui install --frozen-lockfile; fi
	pnpm --dir webui check

scaffold:
	bash scripts/scaffold-feature.sh $(ARGS)

# govulncheck and pnpm audit need the network, and gremlins re-runs tests per mutant.
# They gate CI. They stay out of `check` so the agent stop hook does not depend on them.
vuln:
	$(GOVULNCHECK) ./...

audit:
	pnpm --dir webui audit

# gremlins v0.6 fails when efficacy is <= 80 (killed / (killed + lived)).
# The path is a directory: v0.6 walks it, including subpackages.
test-mutate:
	$(GREMLINS) unleash --integration --threshold-efficacy 80 ./internal/service

hooks:
	git config core.hooksPath .githooks

migrate:
	go run ./cmd/migrate

seed:
	go run ./cmd/seed

dev:
	bash scripts/dev.sh

# Browser loop against the compiled API. Separate from `check` because it
# downloads Chromium. Artifacts for failed runs land in .cache/e2e/.
test-e2e:
	@if [ ! -d webui/node_modules ]; then pnpm --dir webui install --frozen-lockfile; fi
	pnpm --dir webui build
	mkdir -p .cache/e2e
	go build -o .cache/e2e/api ./cmd/api
	@if [ "$${CI}" = "true" ]; then \
		pnpm --dir webui exec playwright install --with-deps chromium; \
	else \
		pnpm --dir webui exec playwright install chromium; \
	fi
	pnpm --dir webui test:e2e
