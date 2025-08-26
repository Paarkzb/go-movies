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

## docker/run build name=$1 build the name application
.PHONY: docker/run
docker/run:
	docker compose up --build -d ${name}


# ==================================================================================== #
# PRODUCTION
# ==================================================================================== #

production_host_ip = '172.26.117.81'

## production/connect: connect to the production server
.PHONY: production/connect
production/connect:
	ssh movies@${production_host_ip}

## production/deploy/api pass=$1: deploy the api to production
#rsync -P ./bin/linux_amd64/api movies@${production_host_ip}:~
#rsync -rP --delete ./migrations movies@${production_host_ip}:~
.PHONY: production/deploy/api
production/deploy/api:
	pscp -pw '${pass}' ./ movies@${production_host_ip}:"/home/movies"
	ssh -t movies@${production_host_ip} '\
		&& sudo docker compose up --build -d \
		'