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

## build/api build the cmd/api application
.PHONY: build/api
build/api:
#	cmd /C SET "GOOS=windows" && SET "CGO_ENABLED=1" && go build -ldflags="-s" -o ./bin/api.exe ./cmd/api
#	cmd /C SET "GOOS=linux" && SET "CGO_ENABLED=0" && go build -ldflags="-s" -o ./bin/linux_amd64/api ./cmd/api
	env GOOS="linux" CGO_ENABLED=0 go build -ldflags="-s" -o ./bin/linux_amd64/api ./cmd/api
	env GOOS="windows" CGO_ENABLED=1 go build -ldflags="-s" -o ./bin/api.exe ./cmd/api

## run/api: run the cmd/api application
.PHONY: run/api
run/api: build/api
	./bin/api.exe

## run/api: run the cmd/api application with limited disabled
.PHONY: run/api/metrics
run/api/metrics: build/api
	./bin/api.exe -limiter-enabled=false -port=4000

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
