include Makefile.servicepack
include website/docs.mk

.PHONY: check generate-repos run up config-check
check: lint test-unit ## Lint and run race-enabled tests

generate-repos: dev-image ## Regenerate the typed link repository
	@$(DEV_RUN) go generate ./internal/pkg/db/repositories

run: build ## Run the local SQLite service
	@./build/linksosmol run

up: config-check ## Build and start the local SQLite stack
	@mkdir -p data
	@docker compose up -d --build --wait

config-check: ## Validate the SQLite Compose stack
	@docker compose config -q
