# Fridge App

Refrigerator temperature management service. Kubernetes-friendly (container image, health/readiness endpoints, config via env).

> Status: building spec 001 (sensor readings). See `specs/`.

## Run locally
Needs Docker and `make`.

```sh
make up      # dev certs + broker, queue, database
make check   # tests
make down    # stop and delete dev data
```

Architecture: [docs/dev/architecture.md](docs/dev/architecture.md).
