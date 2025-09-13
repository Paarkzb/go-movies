include .env

# ==================================================================================== #
# HELPERS
# ==================================================================================== #

## help: print this help message
.PHONY: help
help:
	@echo 'Usage:'
	@sed -n 's/^##/p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'

# linux
.PHONY: confirm
confirm:
	@echo -n 'Are you sure? [y/N] ' && read ans && [ $${ans:-N} = y ]

# ==================================================================================== #
# DEVELOPMENT
# ==================================================================================== #

## build/api build the cmd/ application
.PHONY: build
build:
	go build -ldflags="-s" -o ./bin/s3.exe ./cmd

## run: run the cmd/ application
.PHONY: run
run: build
	./bin/s3.exe

## run: run the cmd/ application with limited disabled
.PHONY: run/metrics
run/metrics: build
	./bin/s3.exe -limiter-enabled=false -port=4000

## db/migrations/new name=$1: create a new database migration
.PHONY: db/migrations/new
db/migrations/new:
	@echo 'Creating migration file for ${name}'
	migrate create -seq -ext .sql -dir ./migrations ${name}

## db/migrations/up: apply all up database migrations
.PHONY: db/migrations/up
db/migrations/up:
	@echo 'Running up migrations'
	migrate -path ./migrations -database ${MOVIES_DB_DSN} up

## db/migrations/up: apply one down database migration
.PHONY: db/migrations/down
db/migrations/down:
	migrate -path ./migrations -database ${MOVIES_DB_DSN} down 1

## protoc/gen: generate files from proto file
.PHONY: protoc/gen
protoc/gen:
	protoc --go_out=./protos/gen/s3client --go_opt=paths=source_relative --go-grpc_out=./protos/gen/s3client --go-grpc_opt=paths=source_relative .\protos\s3client.proto

# ==================================================================================== #
# QUALITY CONTROL
# ==================================================================================== #

## tidy: tidy module dependencies and format all .go files
.PHONY: tidy
tidy:
	@echo 'Tidying module dependencies'
	go mod tidy
	@echo 'Verifying and vendoring module dependencies'
	go mod verify
	go mod vendor
	@echo 'Formatting .go files'
	go fmt ./...

## audit: run quality control checks
.PHONY: audit
audit:
	@echo 'Checking module dependencies'
	go mod tidy -diff
	go mod verify
	@echo 'Vetting code'
	go vet ./...
	go tool staticcheck ./...
	@echo 'Running tests'
	go test -vet=off ./...
