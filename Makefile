COMPOSE = docker compose -f deploy/dev/compose.yaml

.PHONY: certs up down migrate check

CERTS = ca.crt broker.crt broker.key ingest.crt ingest.key test-sensor-a.crt test-sensor-a.key

# Any file missing (half-finished run, deleted file) → make them all again.
certs:
	@for f in $(CERTS); do [ -f certs/$$f ] || { scripts/dev-certs.sh; break; }; done
	@chmod 644 certs/broker.key certs/ingest.key  # older checkouts made them 600; containers need to read them

up: certs
	$(COMPOSE) up -d --wait

down:
	$(COMPOSE) --profile app --profile test down -v

migrate: up
	$(COMPOSE) --profile app run --rm --build migrate

check: up
	scripts/check-broker.sh
	$(COMPOSE) --profile test run --rm --build worker-test
	$(COMPOSE) --profile test run --rm --build ingest-test
	$(COMPOSE) --profile app up -d --build --wait ingest
	scripts/check-ingest.sh
	$(COMPOSE) --profile app run --rm --build migrate
	scripts/check-worker.sh
