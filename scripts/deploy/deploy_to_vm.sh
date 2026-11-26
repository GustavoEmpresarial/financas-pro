#!/usr/bin/env bash
# Empacota o repo local, envia para a VM e reconstrói o compose do FinançasPro.
# Uso: ./scripts/deploy/deploy_to_vm.sh
set -euo pipefail

HOST="${DEPLOY_SSH_HOST:-169.58.45.155}"
USER="${DEPLOY_SSH_USER:-root}"
KEY="${DEPLOY_SSH_KEY:-$HOME/.ssh/bitcosats_vm}"
REMOTE_DIR="${DEPLOY_REMOTE_DIR:-/root/financaspro}"
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
TAR="/tmp/financaspro-deploy-$$.tar.gz"

cleanup() { rm -f "$TAR"; }
trap cleanup EXIT

echo "[*] Empacotando $ROOT ..."
tar -C "$ROOT" \
  --exclude='.git' \
  --exclude='node_modules' \
  --exclude='client/node_modules' \
  --exclude='client/android' \
  --exclude='client/dist' \
  --exclude='bin' \
  --exclude='storage' \
  --exclude='.env' \
  -czf "$TAR" .

echo "[*] Enviando para ${USER}@${HOST}:${REMOTE_DIR} ..."
scp -i "$KEY" -o BatchMode=yes -o ConnectTimeout=15 "$TAR" "${USER}@${HOST}:/tmp/financaspro-deploy.tar.gz"

echo "[*] Extraindo e rebuild ..."
ssh -i "$KEY" -o BatchMode=yes -o ConnectTimeout=15 "${USER}@${HOST}" bash -s <<EOF
set -euo pipefail
mkdir -p '$REMOTE_DIR'
cd '$REMOTE_DIR'
# preserva .env da VM
if [[ -f .env ]]; then cp -a .env /tmp/financaspro.env.bak; fi
tar -xzf /tmp/financaspro-deploy.tar.gz
if [[ -f /tmp/financaspro.env.bak ]]; then mv /tmp/financaspro.env.bak .env; fi
if [[ ! -f .env ]]; then
  echo "[X] Sem .env em $REMOTE_DIR — defina JWT_SECRET antes do compose." >&2
  exit 1
fi
docker compose up --build -d
docker compose ps
curl -sfS -o /dev/null -w 'health:%{http_code}\n' http://127.0.0.1:9000/ || true
rm -f /tmp/financaspro-deploy.tar.gz
echo "[+] Deploy ok"
EOF
