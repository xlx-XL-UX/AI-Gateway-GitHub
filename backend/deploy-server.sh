#!/usr/bin/env bash
set -Eeuo pipefail

DEPLOY_DIR=/opt/ai-gateway
ARCHIVE="$DEPLOY_DIR/ai-gateway.zip"
COMPOSE_FILE="$DEPLOY_DIR/docker-compose.yml"
ENV_FILE="$DEPLOY_DIR/.env.production"
PUBLIC_URL="${SERVER_ADDRESS:-http://your-server-address}"

log() { printf '\n[%s] %s\n' "$(date '+%H:%M:%S')" "$*"; }
fail() { printf '\nDEPLOYMENT FAILED: %s\n' "$*" >&2; exit 1; }

trap 'printf "\nDeployment stopped at line %s. Review the error above.\n" "$LINENO" >&2' ERR

cd "$DEPLOY_DIR"

log "Checking deployment archive"
[[ -f "$ARCHIVE" ]] || fail "Missing $ARCHIVE"

log "Extracting source"
if command -v unzip >/dev/null 2>&1; then
  set +e
  unzip -o "$ARCHIVE" -d "$DEPLOY_DIR"
  unzip_status=$?
  set -e
  # unzip uses exit code 1 for recoverable warnings. The required-file checks
  # below remain the source-of-truth for whether extraction succeeded.
  (( unzip_status <= 1 )) || fail "Archive extraction failed with exit code $unzip_status"
else
  python3 -m zipfile -e "$ARCHIVE" "$DEPLOY_DIR"
fi

[[ -f "$DEPLOY_DIR/main.go" ]] || fail "Missing main.go after extraction"
[[ -f "$DEPLOY_DIR/go.mod" ]] || fail "Missing go.mod after extraction"
[[ -f "$DEPLOY_DIR/Dockerfile" ]] || fail "Missing Dockerfile after extraction"
[[ -f "$COMPOSE_FILE" ]] || fail "Missing docker-compose.yml after extraction"

random_hex() {
  if command -v openssl >/dev/null 2>&1; then
    openssl rand -hex "$1"
  else
    od -An -N"$1" -tx1 /dev/urandom | tr -d ' \n'
  fi
}

valid_environment=false
if [[ -f "$ENV_FILE" ]] \
  && grep -q '^SESSION_SECRET=[[:xdigit:]]\{64,\}$' "$ENV_FILE" \
  && grep -q '^CRYPTO_SECRET=[[:xdigit:]]\{64,\}$' "$ENV_FILE" \
  && grep -q '^POSTGRES_PASSWORD=[[:xdigit:]]\{32,\}$' "$ENV_FILE" \
  && grep -q '^REDIS_PASSWORD=[[:xdigit:]]\{32,\}$' "$ENV_FILE"; then
  valid_environment=true
fi

if [[ "$valid_environment" != true ]]; then
  log "Generating production environment"
  [[ ! -f "$ENV_FILE" ]] || cp "$ENV_FILE" "$ENV_FILE.invalid.$(date +%Y%m%d-%H%M%S)"
  umask 077
  postgres_password="$(random_hex 32)"
  redis_password="$(random_hex 32)"
  session_secret="$(random_hex 48)"
  crypto_secret="$(random_hex 48)"
  cat > "$ENV_FILE" <<EOF
APP_ENV=production
PORT=3000
SERVER_ADDRESS=$PUBLIC_URL
INTERNAL_TEST_MODE=true
REGISTER_ENABLED=false
PAYMENT_ENABLED=false
INVITATION_ENABLED=false
CROSS_BORDER_DEFAULT=false
REQUEST_LOGGING_ENABLED=true
ADMIN_AUDIT_ENABLED=true
POSTGRES_DB=new_api
POSTGRES_USER=new_api
POSTGRES_PASSWORD=$postgres_password
REDIS_PASSWORD=$redis_password
SESSION_SECRET=$session_secret
CRYPTO_SECRET=$crypto_secret
SQL_DSN=postgresql://new_api:$postgres_password@postgres:5432/new_api
REDIS_CONN_STRING=redis://:$redis_password@redis:6379/0
INTERNAL_TEST_SENSITIVE_WORDS=暴力违法内容,未成年人色情内容,毒品交易,武器交易,自杀教唆,test_sensitive
EOF
  unset postgres_password redis_password session_secret crypto_secret
else
  log "Keeping existing valid .env.production"
fi
chmod 600 "$ENV_FILE"

log "Checking swap"
if [[ "$(swapon --show --noheadings | wc -l)" -eq 0 ]]; then
  available_kb="$(df --output=avail -k / | tail -1 | tr -d ' ')"
  (( available_kb > 5242880 )) || fail "At least 5 GB free disk space is required to create 4 GB swap"
  sudo fallocate -l 4G /swapfile
  sudo chmod 600 /swapfile
  sudo mkswap /swapfile
  sudo swapon /swapfile
  grep -q '^/swapfile ' /etc/fstab || echo '/swapfile none swap sw 0 0' | sudo tee -a /etc/fstab >/dev/null
  echo 'vm.swappiness=20' | sudo tee /etc/sysctl.d/99-ai-gateway.conf >/dev/null
  sudo sysctl -p /etc/sysctl.d/99-ai-gateway.conf >/dev/null
fi
free -h

command -v docker >/dev/null 2>&1 || fail "Docker is not installed"
sudo docker compose version >/dev/null || fail "Docker Compose is not installed"

log "Validating Docker Compose"
sudo docker compose --env-file "$ENV_FILE" -f "$COMPOSE_FILE" config --quiet
sudo docker compose --env-file "$ENV_FILE" -f "$COMPOSE_FILE" down --remove-orphans

log "Pulling PostgreSQL and Redis through mirror"
sudo docker compose --env-file "$ENV_FILE" -f "$COMPOSE_FILE" pull postgres redis

log "Building New API with low-memory settings"
export COMPOSE_PARALLEL_LIMIT=1
export BUILDKIT_STEP_LOG_MAX_SIZE=1048576
if ! timeout 45m sudo --preserve-env=COMPOSE_PARALLEL_LIMIT,BUILDKIT_STEP_LOG_MAX_SIZE \
  docker compose --env-file "$ENV_FILE" -f "$COMPOSE_FILE" build --progress plain new-api; then
  fail "New API image build failed or exceeded 45 minutes"
fi

log "Starting services"
sudo docker compose --env-file "$ENV_FILE" -f "$COMPOSE_FILE" up -d
sudo docker compose --env-file "$ENV_FILE" -f "$COMPOSE_FILE" ps

log "Waiting for backend status"
backend_ready=false
for _ in $(seq 1 60); do
  if curl -fsS http://127.0.0.1:3000/api/status > /tmp/ai-gateway-status.json; then
    backend_ready=true
    break
  fi
  sleep 2
done
if [[ "$backend_ready" != true ]]; then
  sudo docker compose --env-file "$ENV_FILE" -f "$COMPOSE_FILE" logs --tail=100
  fail "Backend did not become ready on 127.0.0.1:3000"
fi
python3 -m json.tool /tmp/ai-gateway-status.json | grep -E 'success|internal_test_mode|register_enabled|payment_enabled|invitation_enabled|cross_border_enabled' || true

log "Configuring system Nginx"
sudo rm -f /etc/nginx/sites-enabled/default
sudo tee /etc/nginx/sites-available/ai-gateway >/dev/null <<'NGINX'
server {
    listen 80 default_server;
    listen [::]:80 default_server;
    server_name _;

    client_max_body_size 64m;

    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_buffering off;
        proxy_cache off;
        chunked_transfer_encoding on;
        proxy_read_timeout 600s;
        proxy_send_timeout 600s;
    }
}
NGINX
sudo ln -sfn /etc/nginx/sites-available/ai-gateway /etc/nginx/sites-enabled/ai-gateway
sudo nginx -t
sudo systemctl reload nginx

log "Checking listening ports"
sudo ss -ltnp | grep -E ':(80|3000|5432|6379)\b' || true
if sudo ss -ltn | grep -Eq '0\.0\.0\.0:(3000|5432|6379)|\[::\]:(3000|5432|6379)'; then
  fail "A private service is exposed on a public interface"
fi

log "Final local and public checks"
curl -fsS http://127.0.0.1/api/status >/dev/null
curl -fsS "$PUBLIC_URL/api/status" >/dev/null
sudo docker compose --env-file "$ENV_FILE" -f "$COMPOSE_FILE" logs --tail=100

printf '\nDEPLOYMENT SUCCEEDED\n%s\n' "$PUBLIC_URL"
