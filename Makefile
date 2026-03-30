.PHONY: run-backend run-frontend db-up db-down db-init help

# Variables
DB_CONTAINER=company-visit-planner-db
DB_USER=planner_user
DB_NAME=planner_db

help: ## Show this help
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  db-up           Start the PostgreSQL database via Docker"
	@echo "  db-down         Stop and remove the PostgreSQL database container"
	@echo "  db-init         Initialize the database with the schema (requires db-up first)"
	@echo "  run-backend     Run the Go backend server (port 8080 by default)"
	@echo "  run-frontend    Run the React frontend development server"
	@echo "  run-all         Run both backend and frontend concurrently"

db-up:  ## Start the database
	docker-compose up -d
	@echo "Database is starting..."

db-down: ## Stop the database
	docker-compose down

db-init: ## Initialize database schema
	@echo "Waiting for database to be ready before initializing..."
	docker exec -i $(DB_CONTAINER) psql -U $(DB_USER) -d $(DB_NAME) < db/schema.sql
	@echo "Schema applied successfully!"

run-backend: ## Run Go server
	cd backend && go run main.go

run-frontend: ## Run React dev server
	# Using Node 22 via NVM and starting the dev server
	bash -c "source ~/.nvm/nvm.sh && nvm use 22.14.0 && cd frontend && npm run dev"

run-all: db-up ## Run both servers simultaneously (Press Ctrl+C to stop both)
	# NOTE: It's usually better to run these in separate terminal tabs
	# to view logs clearly. We're using make's job control here.
	make -j 2 run-backend run-frontend
