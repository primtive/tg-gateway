# tg-gateway

Minimal Telegram Bot API reverse proxy in Go. Forwards any `/{token}/{method}` request to `https://api.telegram.org/bot{token}/{method}`.

## Usage

### Docker

```bash
docker compose up --build -d
```

### Examples

```bash
# health check
curl localhost:8080/healthz

# send message
curl -X POST localhost:8080/<BOT_TOKEN>/sendMessage \
  -d chat_id=<CHAT_ID> \
  -d text=hello

# long polling getUpdates
curl "localhost:8080/<BOT_TOKEN>/getUpdates?offset=-1&timeout=30"
```

## How it works

- `/{token}/{method}` — proxies request to Telegram API, returns raw response
- Token is taken from URL path only, not stored on the server
- `timeout` query param controls long polling duration (max 65s)
- `PORT` env var sets listen port (default 8080)

## Build

```bash
docker build -t tg-gateway .
docker run -p 8080:8080 tg-gateway
```
