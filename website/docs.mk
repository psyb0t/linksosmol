DOCS_NODE_IMAGE := node:24.21.0-bookworm-slim@sha256:d6aa754f16b3197301076f047b5def2f02ea1dbbc2ca920407d46d7ec7f87b20
DOCS_RUN := docker run --rm --init --cap-drop ALL --security-opt no-new-privileges:true \
	--user $(UID):$(GID) -e HOME=/tmp -e COREPACK_HOME=/work/website/.corepack \
	-v "$(CURDIR)/website:/work/website" -v "$(CURDIR)/docs:/work/docs:ro" -w /work/website

.PHONY: docs-build docs-lock docs-audit
docs-build: ## Build the Docusaurus site into website/build
	@$(DOCS_RUN) $(DOCS_NODE_IMAGE) corepack pnpm install --frozen-lockfile --ignore-scripts --store-dir .pnpm-store
	@$(DOCS_RUN) --network none $(DOCS_NODE_IMAGE) corepack pnpm run build

docs-lock: ## Refresh the documentation dependency lockfile
	@$(DOCS_RUN) $(DOCS_NODE_IMAGE) corepack pnpm install --lockfile-only --ignore-scripts

docs-audit: ## Check the locked documentation dependencies
	@$(DOCS_RUN) $(DOCS_NODE_IMAGE) corepack pnpm audit
