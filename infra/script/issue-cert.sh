#!/usr/bin/env bash
set -euo pipefail

compose=(docker compose -p payment-api --profile prod)
run=("${compose[@]}" run --rm --no-deps)

if ! "${run[@]}" --entrypoint sh certbot -c 'test -n "$DOMAIN" && test -n "$LETSENCRYPT_EMAIL"'; then
  echo "Set DOMAIN and LETSENCRYPT_EMAIL in .env before deploying." >&2
  exit 1
fi

if "${run[@]}" --entrypoint sh certbot -c 'test -f "/etc/letsencrypt/live/$DOMAIN/fullchain.pem"'; then
  exit 0
fi

echo "Issuing the TLS certificate..."
"${compose[@]}" stop nginx >/dev/null 2>&1 || true
"${run[@]}" -p 80:80 --entrypoint sh certbot -c \
  'certbot certonly --standalone --non-interactive --agree-tos -m "$LETSENCRYPT_EMAIL" -d "$DOMAIN"'
