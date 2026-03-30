# clawhook

`clawhook` is a narrow Go ingress that accepts authenticated external webhook requests and forwards them to a loopback-only OpenClaw `/hooks/agent` endpoint on the same machine.

## What it does

- exposes `POST /hooks/agent` by default
- validates `Authorization: Bearer <secret>` or `X-Openclaw-Token: <secret>`
- rejects query-string tokens
- enforces a request body size limit
- validates the minimum OpenClaw hook payload shape
- forwards the original JSON body to a fixed local OpenClaw hook URL
- returns `200`, `400`, `401`, `413`, `429`, or `502`

The public request body follows the OpenClaw `/hooks/agent` shape. Minimum payload:

```json
{
  "message": "Run this"
}
```

Optional fields supported by OpenClaw, such as `name`, `agentId`, `sessionKey`, `wakeMode`, `deliver`, `channel`, `to`, `model`, `thinking`, and `timeoutSeconds`, are forwarded as-is.

## Environment

Required:

- `CLAWHOOK_INGRESS_TOKEN`
- `OPENCLAW_HOOK_URL`
- `OPENCLAW_HOOK_TOKEN`

Optional:

- `CLAWHOOK_LISTEN_ADDR` default `127.0.0.1:4187`
- `CLAWHOOK_PUBLIC_PATH` default `/hooks/agent`
- `CLAWHOOK_MAX_BODY_BYTES` default `65536`
- `OPENCLAW_TIMEOUT_SECONDS` default `60` for the local upstream HTTP client

`OPENCLAW_HOOK_URL` must be an absolute loopback URL such as `http://127.0.0.1:18789/hooks/agent`.

OpenClaw still enforces its own hook policy after the forward:

- `agentId` can be restricted by `hooks.allowedAgentIds`
- `sessionKey` is rejected unless `hooks.allowRequestSessionKey=true`

## Local run

```bash
cp .env.example .env
go run ./cmd/clawhook
```

## Docker

This image is intended to run with host networking so it can keep calling a loopback-only OpenClaw gateway on the host.

```bash
docker build -t clawhook:local .
docker run --rm --network host --env-file .env clawhook:local
```

## Docker Compose

`compose.yaml` uses `network_mode: host` for the same reason.

```bash
cp .env.example .env
docker compose up --build -d
```

## Production Deploy

`compose.prod.yaml` adds Caddy in front of `clawhook` and uses `PUBLIC_HOST` for automatic ACME certificate issuance.

```bash
cp .env.prod.example .env.prod
docker compose -f compose.prod.yaml up --build -d
```

Requirements:

- `PUBLIC_HOST` must resolve to the host running this stack
- inbound ports `80` and `443` must be reachable from the internet
- no other service can already be bound to `80` or `443`

The production Caddy config is [deploy/Caddyfile](/home/marscreeping/projects/clawhook/deploy/Caddyfile). It proxies the public hostname to the loopback-only `clawhook` listener on `127.0.0.1:4187`.

## HTTPS edge

If the host already has nginx, Certbot, or another TLS terminator serving other domains, do not use `compose.prod.yaml`. Run only the backend service with `compose.yaml` and keep TLS at the existing edge.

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

After cert issuance, the public endpoint should return `401` without a token:

```bash
curl -i -X POST https://clawhook.example.com/hooks/agent
```
