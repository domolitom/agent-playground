SHELL := /bin/bash
.DEFAULT_GOAL := help
NAME ?= counter
ARGS ?=

help: ## List the commands
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  make %-16s %s\n", $$1, $$2}'

tools: ## Install pinned tools into .state/bin only
	@scripts/tools.sh
doctor: ## Check memory, tools and cluster isolation
	@scripts/doctor.sh
up: tools ## Create the local cluster and install Substrate
	@scripts/up.sh
shell: ## Open a shell that can only see the playground
	@scripts/shell.sh
demo: ## Deploy an upstream demo, e.g. NAME=counter
	@scripts/demo.sh deploy $(NAME)
demo-rm: ## Remove an upstream demo
	@scripts/demo.sh delete $(NAME)

noir: tools ## Build and deploy the noir agents
	@scripts/noir-deploy.sh
play: ## Lab 1: murder mystery, five minds on two bodies
	@. scripts/env.sh && noir play
immortal: ## Lab 2: destroy the pods, keep the mind
	@. scripts/env.sh && noir immortal
escape: ## Lab 3: an agent with a shell tries to steal its own API key
	@. scripts/env.sh && noir escape
fork: ## Lab 4: split one mind into two timelines
	@. scripts/env.sh && noir fork
board: ## Show who is awake and on which worker
	@. scripts/env.sh && noir board
clean: ## Delete the noir actors
	@. scripts/env.sh && noir clean

course-up: tools ## Install the full platform (kagent, gateway, SSO, tracing)
	@scripts/course.sh up
course-status: ## Show the platform's applications
	@scripts/course.sh status
course-password: ## Print the platform login password
	@scripts/course.sh password
course-kagent: ## Run the kagent CLI, e.g. ARGS="agent list"
	@scripts/course.sh kagent $(ARGS)
course-down: ## Delete the platform cluster
	@scripts/course.sh down

test: ## Run the offline tests
	@scripts/test.sh
down: ## Delete the lab cluster and its registry
	@scripts/down.sh

.PHONY: help tools doctor up shell demo demo-rm noir play immortal escape fork board clean course-up course-status course-password course-kagent course-down test down
