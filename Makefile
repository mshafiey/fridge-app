COMPOSE = docker compose -f deploy/dev/compose.yaml

.PHONY: certs up down check

CERTS = ca.crt broker.crt broker.key ingest.crt ingest.key test-sensor-a.crt test-sensor-a.key

# Any file missing (half-finished run, deleted file) → make them all again.
certs:
	@for f in $(CERTS); do [ -f certs/$$f ] || { scripts/dev-certs.sh; break; }; done

up: certs
	$(COMPOSE) up -d --wait

down:
	$(COMPOSE) down -v

check: up
	scripts/check-broker.sh
