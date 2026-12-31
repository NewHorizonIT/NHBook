.PHONY: build run clean lint tidy air migrations-collect migrate-up migrate-down migrate-status migrate-create sqlc-gen create-admin seed seed-build swagger-gen help

# VARIABLES APP
OUTPUT_DIR := ./bin
APP_NAME := nhbook-api

# VARIABLES GO
GO := go
GO_BUILD := $(GO) build
GO_RUN := $(GO) run
GO_TIDY := $(GO) mod tidy
GO_LINT := golangci-lint run

# VARIABLES AIR
AIR := air

# VARIABLES GOOSE
GOOSE := goose
MIGRATIONS_DIR := $(OUTPUT_DIR)/migrations
-include .env
export

# TARGETS
help:
	@echo "Makefile commands:"
	@echo "  build      - Build the application"
	@echo "  run        - Run the application"
	@echo "  clean      - Clean the build artifacts"
	@echo "  lint       - Run code linting"
	@echo "  tidy       - Tidy up Go modules"
	@echo "  air        - Run the application with Air for live reloading"
	@echo "  create-admin - Create an ADMIN user: make create-admin email=<email> username=<username>"
	@echo "  seed       - Add sample books (safe to run again)"
	@echo "  swagger-gen - Generate Swagger docs into ./docs"

build:
	@echo "Building the application..."
	$(GO_BUILD) -o $(OUTPUT_DIR)/$(APP_NAME) ./cmd/api/main.go

run:
	@echo "Running the application..."
	$(GO_RUN) ./cmd/api/main.go

clean:
	@echo "Cleaning build artifacts..."
	rm -rf $(OUTPUT_DIR)

air: 
	@echo "Running the application with Air..."
	$(AIR) -c .air.toml

# Migration commands
# Gom migration của mọi module vào một thư mục để goose chạy theo thứ tự timestamp chung.
# Module mới chỉ cần có internal/modules/<module>/migrations/*.sql, không phải sửa Makefile.
migrations-collect:
	@rm -rf $(MIGRATIONS_DIR) && mkdir -p $(MIGRATIONS_DIR)
	@cp ./internal/modules/*/migrations/*.sql $(MIGRATIONS_DIR)/

# migrate-down lùi đúng 1 migration mới nhất mỗi lần chạy
migrate-up migrate-down migrate-status: migrations-collect
	@echo "Running goose $(@:migrate-%=%)..."
	@$(GOOSE) -dir $(MIGRATIONS_DIR) $(@:migrate-%=%)

migrate-create:
	@echo "Creating a new migration..."
ifndef name
	$(error Migration name is required. Usage: make migrate-create name=<migration_name>)
endif
ifndef module
	$(error Module name is required. Usage: make migrate-create module=<module_name>)
endif
	@echo "Creating migration '$(name)' for module '$(module)'..."
	goose create $(name) sql -dir ./internal/modules/$(module)/migrations

# SQLC generation
sqlc-gen:
ifndef module
	$(error Module name is required. Usage: make sqlc-gen module=<module_name>)
endif
	@echo "Generating SQLC code..."
	sqlc generate -f ./internal/modules/$(module)/sqlc.yaml

# Tạo tài khoản ADMIN; mật khẩu được hỏi khi chạy để không nằm trong lịch sử shell
create-admin:
ifndef email
	$(error Email is required. Usage: make create-admin email=<email> username=<username>)
endif
ifndef username
	$(error Username is required. Usage: make create-admin email=<email> username=<username>)
endif
	@$(GO_RUN) ./cmd/create-admin -email "$(email)" -username "$(username)"

# Database seeding
seed:
	@echo "🌱 Seeding database..."
	$(GO_RUN) ./cmd/seeding

seed-build:
	@echo "Building seeding binary..."
	$(GO_BUILD) -o $(OUTPUT_DIR)/seed ./cmd/seeding

# Swagger generation
swagger-gen:
	@echo "Generating Swagger documentation..."
	swag init -g ./cmd/api/main.go -o ./docs --parseDependency --parseInternal