COMPOSE = docker compose -f deploy/dev/compose.yaml

.PHONY: certs up down check

# The last file the script writes: a half-finished run is redone.
certs: certs/test-sensor-a.crt
certs/test-sensor-a.crt:
	scripts/dev-certs.sh

up: certs
	$(COMPOSE) up -d --wait

down:
	$(COMPOSE) down -v

check: up
	scripts/check-broker.sh
