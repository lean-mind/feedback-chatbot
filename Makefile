# Shortcuts for Unix users. Every target runs the npm script of the same name, so the
# behaviour lives in one place (package.json) and Windows users get the same with npm.
# `make` alone prints this list: a target is documented by the `##` comment on its line.
.DEFAULT_GOAL := help
.PHONY: help setup dev check check-race export synthesize

help: ## Show the available commands
	@awk 'BEGIN { FS = ":.*## " } /^[a-z-]+:.*## / { printf "  make %-12s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

setup: ## Install the widget dependencies and choose a fake or real model (once)
	npm run setup

dev: ## Start the server, the widget demo and a fake model (Ctrl+C stops all)
	npm run dev

check: ## Run go vet, go test and the widget format, types and tests
	npm run check

check-race: ## Run go test -race (the race detector)
	npm run check:race

export: ## Write the reports and events CSV files
	npm run export

synthesize: ## Write insights.json and dashboard.html (needs LLM_API_KEY)
	npm run synthesize
