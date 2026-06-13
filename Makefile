MIGRATIONS_PATH := ./services/db/migrations

migrationup:
	@echo "Applying migrations from $(MIGRATIONS_PATH)..."
	migrate -path $(MIGRATIONS_PATH) -database "postgres://$(user):$(password)@$(host):$(port)/ravenV2?sslmode=disable" -verbose up
