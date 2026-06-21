#!/bin/sh
set -eu

mkdir -p /etc/nginx/certs
if [ ! -s /etc/nginx/certs/fullchain.pem ] || [ ! -s /etc/nginx/certs/privkey.pem ]; then
  echo "Generating a temporary self-signed certificate for ${PUBLIC_HOST:-localhost}"
  openssl req -x509 -nodes -newkey rsa:2048 -days 30 \
    -keyout /etc/nginx/certs/privkey.pem \
    -out /etc/nginx/certs/fullchain.pem \
    -subj "/CN=${PUBLIC_HOST:-localhost}" \
    -addext "subjectAltName=DNS:${PUBLIC_HOST:-localhost},DNS:localhost,IP:127.0.0.1"
fi
