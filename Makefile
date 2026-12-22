.PHONY: tools clean generate generate-openapi generate-proto generate-sqlc build fmt test vet

default: build

tools:
	@echo "  >  Installing sqlc"
	@go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	@echo "  >  Installing oapi-codegen"
	@go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.2
	@echo "  >  Installing grpc"
	@go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

clean:
	@echo "  >  Cleaning build cache"
	@go clean ./...
	@rm -rf bin
	@rm -rf generated

generate-openapi:
	@echo "  > Generate openapi source files"
	@mkdir -p ./generated/openapi
	oapi-codegen -config ./openapi/captcha-service-oapi-cfg.yaml ./openapi/captcha-service.yaml

generate-proto:
	@echo "  > Generate proto source files"
	@mkdir -p generated/proto
	protoc -I=proto \
		--go_out=generated/proto \
		--go_opt=paths=source_relative \
		--go_opt=Mcaptcha/captcha.proto=github.com/janobono/captcha-service/generated/proto/captcha \
		--go-grpc_out=generated/proto \
		--go-grpc_opt=paths=source_relative \
		--go-grpc_opt=Mcaptcha/captcha.proto=github.com/janobono/captcha-service/generated/proto/captcha \
		captcha/captcha.proto

generate-sqlc:
	@echo "  >  Generate sqlc files"
	sqlc generate -f db/sqlc.yaml

generate: generate-openapi generate-proto generate-sqlc

build: generate
	go build -o bin/captcha-service ./cmd/main.go

fmt:
	@echo "  >  Formatting code"
	@go fmt ./...

test:
	@echo "  >  Executing unit tests"
	@go test -v ./...

vet:
	@echo "  >  Checking code with vet"
	@go vet ./...
