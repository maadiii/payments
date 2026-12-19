# Database migrations. Pick another service with SERVICE=auth, for example.
SERVICE ?= wallet
PORT ?= 5433
DB_URL ?= postgres://payments:payments@localhost:$(PORT)/$(SERVICE)?sslmode=disable
MIGRATE := migrate -path setup/migrations/$(SERVICE)/ -database "$(DB_URL)"

.PHONY: migrate-up migrate-down migrate-version migrate-new

migrate-up:
	@$(MIGRATE) up

migrate-down:
	@$(MIGRATE) down 1

migrate-version:
	@$(MIGRATE) version

migrate-new:
	@test -n "$(name)" || (echo "usage: make migrate-new name=add_something" && exit 1)
	migrate create -ext sql -dir setup/migrations/$(SERVICE) -seq $(name)


.PHONY: generate test

generate:
	@sqlc generate -f setup/$(SERVICE).sqlc.yaml
	# @buf dep update setup
	# @buf lint setup
	# @buf generate setup --template setup/buf.gen.yaml

test:
	@go test -count=1 $(TESTFLAGS) ./...

# Run the wallet service against the local database, stamped with a git version
# Extra flags for a service go in ARGS: make run-wallet ARGS=-migrate
# VERSION ?= $(shell git describe --always --dirty)
SERVICES := gateway wallet auth

.PHONY: build run-all run-gateway run-wallet run-auth

define RUN_SERVICE
run-$(1):
	@go build -ldflags "-X main.version=$(VERSION)" -o bin/$(1) ./cmd/$(1)
	@dotenv -e .env.example ./bin/$(1) $(ARGS)
endef

$(foreach s,$(SERVICES),$(eval $(call RUN_SERVICE,$(s))))

build:
	@for s in $(SERVICES); do \
		go build -ldflags "-X main.version=$(VERSION)" -o bin/$$s ./cmd/$$s || exit 1; \
	done

run-all: build
	@trap 'kill 0' INT TERM EXIT; \
	for s in $(SERVICES); do \
		dotenv -e .env.example ./bin/$$s $(ARGS) & \
	done; \
	wait

# A new Ed25519 key pair for signing access tokens, readable, readabl3 only by you. The
# auth service get private key, every other service the public one.
#
.PHONY: keys
keys:
	@mkdir -p secrets
	@test ! -e secrets/auth_access_rsa_private.pem || (echo "secrets/auth_access_rsa_private.pem exists, keeping it" && exit 1)
	@test ! -e secrets/auth_refresh_rsa_private.pem || (echo "secrets/auth_refresh_rsa_private.pem exists, keeping it" && exit 1)
	@openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out ./secrets/auth_access_rsa_private.pem
	@openssl rsa -pubout -in ./secrets/auth_access_rsa_private.pem -out ./secrets/auth_access_rsa_public.pem
	@chmod 600 ./secrets/auth_access_rsa_private.pem
	@openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out ./secrets/auth_refresh_rsa_private.pem
	@openssl rsa -pubout -in ./secrets/auth_refresh_rsa_private.pem -out ./secrets/auth_refresh_rsa_public.pem
	@chmod 600 ./secrets/auth_refresh_rsa_private.pem
