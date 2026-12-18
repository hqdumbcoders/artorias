# Artorias

Artorias is a Go service for platform notifications. The local Docker Compose stack runs Artorias, PostgreSQL, and RabbitMQ.

## Prerequisites

- Git.
- A running Docker Engine and Docker Compose.
- `curl` to check the HTTP response.

## Clone the repository

```bash
git clone https://github.com/hqdumbcoders/artorias.git
cd artorias
git status --short --branch
```

Run the remaining commands from the repository root.

## Configure the local stack

On a fresh checkout, copy the template to `.env`.

```bash
cp .env.example .env
```

Compose reads `ARTORIAS_POSTGRES_PASSWORD` and `ARTORIAS_RABBITMQ_PASSWORD` from `.env`. The template provides shared passwords for local development. Git ignores `.env`, and Docker excludes it from the build context.

Artorias listens on `:8080` by default. `ARTORIAS_HTTP_ADDR` controls the listener when set in the Artorias process environment. The Compose configuration publishes the default listener at `127.0.0.1:8080`.

## Start the stack

```bash
docker compose up --build --wait
docker compose ps
```

Compose starts PostgreSQL and RabbitMQ and waits for their health checks before starting Artorias. Expect all three services to show `healthy`.

## Check readiness

```bash
curl -i http://127.0.0.1:8080/readyz
```

Expect `HTTP/1.1 200 OK` with an empty body when PostgreSQL responds and the AMQP client reports an open RabbitMQ connection. If either check fails, Artorias returns `503 Service Unavailable`.

## Restart Artorias

```bash
docker compose restart artorias
docker compose up --wait artorias
curl -i http://127.0.0.1:8080/readyz
```

Artorias opens new PostgreSQL and RabbitMQ connections on startup. If RabbitMQ was stopped while Artorias was running, wait for the broker to become healthy before restarting Artorias.

## Stop the stack

```bash
docker compose down
```

Compose stops Artorias before its dependencies and removes the containers and project network. During a clean shutdown, Artorias gives active HTTP requests up to five seconds to finish and closes the RabbitMQ connection and PostgreSQL pool.
