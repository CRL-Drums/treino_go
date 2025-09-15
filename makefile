.PHONY: run test swagger tidy

run:
	go run ./cmd/api

test:
	go test ./...

tidy:
	go mod tidy

# Gera OpenAPI a partir dos comentários nos handlers (anotações @Summary/@Param/@Router etc)
# Antes: instale o binário do swag (uma vez)
# go install github.com/swaggo/swag/cmd/swag@latest
swagger:
	swag init -g cmd/api/main.go -o docs