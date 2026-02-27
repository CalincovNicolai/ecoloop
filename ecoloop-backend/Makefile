.PHONY: run docs test

run:
	go run ./cmd/server

docs:
	@test -f api/openapi/openapi.yaml || (echo "missing api/openapi/openapi.yaml" && exit 1)
	@echo "OpenAPI spec: api/openapi/openapi.yaml"
	@echo "Swagger UI: http://localhost:8080/swagger/index.html"

test:
	go test ./...
