# Shortcuts for Unix users. Every target runs the npm script of the same name, so the
# behaviour lives in one place (package.json) and Windows users get the same with npm.
#
# `make` alone prints this list. It documents itself:
#   `##@ Title`        starts a group in the list
#   `target: ## text`  describes a command (its name is lowercase letters and dashes)
# Extra options go in ARGS: make seed ARGS="-data .data/demo". Same as `npm run seed -- -data ...`.
# Colours are only used on a terminal, and never when NO_COLOR is set.
.DEFAULT_GOAL := help
.PHONY: help setup dev server check check-race seed export dashboard synthesize

##@ 🚀 Start here
setup: ## Install the widget and choose a fake or a real model (run it once)
	npm run setup

dev: ## Start server + widget demo (fake model unless there is a key). Ctrl+C stops all
	npm run dev

server: ## Start only the server and the widget bundle, to try the chatbot from another web (any origin allowed)
	npm run server

##@ 🧪 Quality
check: ## go vet, go test, and the widget format, types and tests
	npm run check

check-race: ## go test -race, the race detector
	npm run check:race

##@ 📊 Sample data and dashboard
seed: ## Fill server/.data with made-up feedback of 3 courses (refreshes old samples, never real data)
	npm run seed -- $(ARGS)

export: ## Export the data: asks where (CSV, JSON Lines, Notion) and what
	npm run export -- $(ARGS)

dashboard: ## Synthesize the feedback and publish it: dashboard.html or Notion (needs a real model)
	npm run dashboard -- $(ARGS)

# Older name of `dashboard`, kept so existing habits keep working (not listed in the help).
synthesize: dashboard

##@ 💡 Help
help: ## Show this list
	@b=''; c=''; d=''; r=''; \
	if [ -t 1 ] && [ -z "$$NO_COLOR" ]; then \
		b=$$(printf '\033[1m'); c=$$(printf '\033[36m'); d=$$(printf '\033[2m'); r=$$(printf '\033[0m'); \
	fi; \
	printf '\n%sFeedback Chatbot%s  %smake <command>%s\n' "$$b" "$$r" "$$d" "$$r"; \
	awk -v b="$$b" -v c="$$c" -v r="$$r" 'BEGIN { FS = ":.*## " } \
		/^##@ / { printf "\n%s%s%s\n", b, substr($$0, 5), r } \
		/^[a-z-]+:.*## / { printf "  %s%-12s%s %s\n", c, $$1, r, $$2 }' $(MAKEFILE_LIST); \
	printf '\n%sNo make (Windows too)? Run the same with: npm run <command>%s\n\n' "$$d" "$$r"
