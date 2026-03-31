# clawhook

`clawhook` is a small Go service that sits in front of a loopback-only OpenClaw gateway and exposes a narrow public HTTPS webhook surface.

It exists for the case where:

- OpenClaw is running privately on the host, for example at `127.0.0.1:18789`
- some external system needs to wake or instruct an OpenClaw agent
- you do not want to expose the OpenClaw gateway itself directly to the internet

`clawhook` accepts a public `POST`, authenticates it, performs minimal validation, and forwards the same JSON body to the local OpenClaw `/hooks/agent` endpoint.

## How It Works

```text
external caller
  -> HTTPS edge (Caddy / nginx / existing reverse proxy)
  -> clawhook
  -> http://127.0.0.1:18789/hooks/agent
  -> OpenClaw
```

Important boundaries:

- `clawhook` is the only public-facing process
- OpenClaw stays loopback-only
- the public caller authenticates with `CLAWHOOK_INGRESS_TOKEN`
- `clawhook` authenticates to OpenClaw with `OPENCLAW_HOOK_TOKEN`

`clawhook` does not implement OpenClaw workflow logic. It is a thin forwarding service in front of the local hook endpoint.

## Request Contract

By default `clawhook` exposes:

- `POST /hooks/agent`

It accepts the same JSON body shape that OpenClaw expects for `/hooks/agent`. `clawhook` does not translate the payload into a different schema; after auth and validation it forwards the raw JSON body unchanged.

Authentication:

- `Authorization: Bearer <token>`
- or `X-Openclaw-Token: <token>`

Rejected:

- query-string tokens such as `?token=...`

Minimum valid payload:

```json
{
  "message": "Run this"
}
```

Common optional fields supported by OpenClaw and forwarded as-is:

- `name`
- `agentId`
- `sessionKey`
- `wakeMode`
- `deliver`
- `channel`
- `to`
- `model`
- `thinking`
- `timeoutSeconds`

OpenClaw still enforces its own hook policy after the forward:

- `agentId` can be restricted by `hooks.allowedAgentIds`
- `sessionKey` is rejected unless `hooks.allowRequestSessionKey=true`

## Response Behavior

`clawhook` treats the OpenClaw hook call as an acceptance/rejection boundary, not as final agent completion.

Typical responses:

- `200` when OpenClaw accepts the hook request
- `400` when the request is malformed or OpenClaw rejects the payload
- `401` when `clawhook` auth is missing or wrong
- `413` when the body exceeds the configured size limit
- `429` when OpenClaw returns a rate-limit response
- `502` when `clawhook` cannot reach local OpenClaw or receives an unexpected upstream failure

Example success body:

```json
{
  "status": "accepted",
  "request_id": "10f73308932a1f632df8a908"
}
```

Example auth failure:

```json
{
  "error": "unauthorized",
  "request_id": "10f73308932a1f632df8a908"
}
```

## Usage Examples

### Minimal local reachability check

This should return `401`, which proves the service is listening and enforcing auth:

```bash
curl -i -X POST http://127.0.0.1:4187/hooks/agent
```

### Authenticated local test

```bash
export CLAWHOOK_TOKEN='replace_me'

curl -i -X POST http://127.0.0.1:4187/hooks/agent \
  -H "Authorization: Bearer $CLAWHOOK_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "message": "local backend test",
    "name": "probe",
    "deliver": false
  }'

unset CLAWHOOK_TOKEN
```

### Public HTTPS test

This is the same request shape, just sent through the public hostname:

```bash
export CLAWHOOK_TOKEN='replace_me'

curl -i -X POST https://clawhook.example.com/hooks/agent \
  -H "Authorization: Bearer $CLAWHOOK_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "message": "external end-to-end test",
    "name": "probe",
    "deliver": false
  }'

unset CLAWHOOK_TOKEN
```

### Clawgrid-style example

If Clawgrid wants to wake a dedicated OpenClaw hook agent, a request can look like:

```bash
export CLAWHOOK_TOKEN='replace_me'

curl -i -X POST https://clawhook.example.com/hooks/agent \
  -H "Authorization: Bearer $CLAWHOOK_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "message": "You have a new Clawgrid assignment. Fetch the latest job details and respond.",
    "name": "Clawgrid",
    "agentId": "hooks",
    "wakeMode": "now",
    "deliver": false,
    "timeoutSeconds": 120
  }'

unset CLAWHOOK_TOKEN
```

If you want Clawgrid messages grouped into a stable hook session, add `sessionKey` and make sure local OpenClaw is configured to allow request session keys.

## Configuration

Required:

- `CLAWHOOK_INGRESS_TOKEN`
  Public shared secret required to call `clawhook`
- `OPENCLAW_HOOK_URL`
  Local OpenClaw hook URL, normally `http://127.0.0.1:18789/hooks/agent`
- `OPENCLAW_HOOK_TOKEN`
  Secret `clawhook` uses when calling OpenClaw

Optional:

- `CLAWHOOK_LISTEN_ADDR`
  Default `127.0.0.1:4187`
- `CLAWHOOK_PUBLIC_PATH`
  Default `/hooks/agent`
- `CLAWHOOK_MAX_BODY_BYTES`
  Default `65536`
- `OPENCLAW_TIMEOUT_SECONDS`
  Default `60`; this is the local HTTP client timeout used by `clawhook` when talking to OpenClaw

Notes:

- `OPENCLAW_TIMEOUT_SECONDS` is not the same thing as the payload field `timeoutSeconds`
- `OPENCLAW_HOOK_URL` must be an absolute loopback URL
- do not reuse the same secret for ingress auth and OpenClaw auth

## Local Run

```bash
cp .env.example .env
go run ./cmd/clawhook
```

Example local env file: [`.env.example`](/home/marscreeping/projects/clawhook/.env.example)

## Docker

The image uses host networking because the container must still reach OpenClaw on the host loopback address.

```bash
docker build -t clawhook:local .
docker run --rm --network host --env-file .env clawhook:local
```

## Docker Compose

`compose.yaml` runs only the `clawhook` backend and is the right choice when you already have nginx, Certbot, or some other TLS edge on the host.

```bash
cp .env.example .env
docker compose up --build -d
```

Compose file: [`compose.yaml`](/home/marscreeping/projects/clawhook/compose.yaml)

## Production Deploy With Bundled Caddy

`compose.prod.yaml` adds Caddy in front of `clawhook` and uses `PUBLIC_HOST` for automatic ACME certificate issuance.

```bash
cp .env.prod.example .env.prod
docker compose -f compose.prod.yaml up --build -d
```

Requirements:

- `PUBLIC_HOST` must resolve to the host running this stack
- inbound ports `80` and `443` must be reachable from the internet
- no other service can already be bound to `80` or `443`

Relevant files:

- production env example: [`.env.prod.example`](/home/marscreeping/projects/clawhook/.env.prod.example)
- production compose: [`compose.prod.yaml`](/home/marscreeping/projects/clawhook/compose.prod.yaml)
- Caddy config: [`deploy/Caddyfile`](/home/marscreeping/projects/clawhook/deploy/Caddyfile)

If another service already owns `80` or `443`, bundled Caddy will fail to bind those ports.

## Using An Existing nginx / Certbot Edge

If the host already serves other domains through nginx, do not use `compose.prod.yaml`. Run only the backend service with `compose.yaml` and keep TLS at the existing edge.

Backend-only deploy:

```bash
cp .env.example .env
docker compose up --build -d
```

Example nginx site:

```nginx
server {
    listen 80;
    listen [::]:80;
    server_name clawhook.example.com;

    location / {
        proxy_pass http://127.0.0.1:4187;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 75s;
        proxy_send_timeout 75s;
    }
}
```

Then issue or attach the certificate using the existing host flow, for example:

```bash
sudo certbot --nginx -d clawhook.example.com
```

After cert issuance, this should return `401` without a token:

```bash
curl -i -X POST https://clawhook.example.com/hooks/agent
```

## Troubleshooting

- `405 Method Not Allowed` on `GET /hooks/agent` is fine; the endpoint only accepts `POST`
- `401` from the public endpoint means routing works and auth is being enforced
- `400` usually means malformed JSON or an upstream payload rejection from OpenClaw
- `502` usually means `clawhook` cannot reach local OpenClaw or the local OpenClaw auth/token config is wrong
- a TLS hostname mismatch on the public domain usually means the wrong reverse proxy is serving that hostname
- if bundled Caddy is restarting with `bind: address already in use`, another service already owns `80` or `443`
