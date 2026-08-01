# tg-gateway

Minimal HTTP proxy to Telegram Bot API. Forwards all requests to `https://api.telegram.org` unchanged.

## Usage

### Docker

```bash
docker compose up --build -d
```

### Examples

```bash
curl localhost:8080/bot<TOKEN>/getMe
curl -X POST localhost:8080/bot<TOKEN>/sendMessage -d chat_id=123 -d text=hello
curl "localhost:8080/bot<TOKEN>/getUpdates?offset=-1&timeout=30"
```

## How it works

- Pure reverse proxy via `httputil.ReverseProxy` — 20 lines of code
- Request path forwarded as-is, no rewriting
- `PORT` env var sets listen port (default 8080)
