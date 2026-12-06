COMPOSE = docker compose -f deploy/dev/compose.yaml

.PHONY: certs up down check

certs: certs/ca.crt
certs/ca.crt:
	scripts/dev-certs.sh

up: certs
	$(COMPOSE) up -d --wait

down:
	$(COMPOSE) down -v

check: up
	scripts/check-broker.sh
