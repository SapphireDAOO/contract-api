#!/usr/bin/env bash
set -euo pipefail

infra_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
repo_dir="$(dirname -- "$infra_dir")"
env_dir="${ENV_DIR:-$repo_dir}"
env_files=(.env .env.api)

ssh_user="${SSH_USER:-root}"
sudo=""
[[ "$ssh_user" == root ]] || sudo="sudo -n"
remote_dir="${REMOTE_DIR:-payment-api}"
printf -v remote_dir_q '%q' "$remote_dir"
instance_ip="$(terraform -chdir="$infra_dir" output -raw instance_ip)"
target="$ssh_user@$instance_ip"
ssh_cmd=(ssh -i "${SSH_KEY:-$HOME/.ssh/test-instance}" -o IdentitiesOnly=yes
  -o PasswordAuthentication=no -o ConnectTimeout=15)
compose="$sudo docker compose -p payment-api --profile prod"

remote() {
  "${ssh_cmd[@]}" "$target" "$@"
}

fail() {
  echo "$*" >&2
  exit 1
}

env_value() {
  local key=$1 file
  shift
  local files=("$@")
  ((${#files[@]} > 0)) || files=("${env_files[@]}")
  for file in "${files[@]}"; do
    grep -E "^$key=" "$env_dir/$file" || true
  done | tail -n 1 | cut -d= -f2- | sed -E "s/^\"(.*)\"\$/\1/; s/^'(.*)'\$/\1/"
}

check_env() {
  local file key problems=()

  for file in "${env_files[@]}"; do
    [[ -f "$env_dir/$file" ]] || problems+=("$env_dir/$file does not exist")
  done
  ((${#problems[@]} == 0)) || fail "$(printf '%s\n' "${problems[@]}")"

  for file in .env.api; do
    while IFS= read -r key; do
      problems+=("$file sets $key to an empty value, which overrides .env; fill it in or delete the line")
    done < <(grep -oE '^[A-Za-z_][A-Za-z0-9_]*=$' "$env_dir/$file" | tr -d '=')
  done

  for key in NETWORK DOMAIN LETSENCRYPT_EMAIL FEE_RECEIVER_TOKEN; do
    [[ -n "$(env_value "$key")" ]] || problems+=("$key is not set in any env file")
  done
  for key in SPONSOR SPENDING VIEWING RECEIVER_SEED META_STEALTH_ADDRESS; do
    [[ -n "$(env_value "$key" .env)" ]] || problems+=("$key is not set in .env")
  done

  ((${#problems[@]} == 0)) || fail "$(printf '%s\n' "${problems[@]}")"
}

check_dns() {
  local domain resolved
  domain="$(env_value DOMAIN)"
  command -v dig >/dev/null || return 0
  resolved="$(dig +short "$domain" A | tail -n 1)"
  [[ "$resolved" == "$instance_ip" ]] ||
    fail "$domain resolves to '${resolved:-nothing}', not $instance_ip; update its DNS A record first"
}

wait_healthy() {
  local attempt status
  for attempt in $(seq 1 30); do
    status="$(remote "$sudo docker inspect -f '{{.State.Health.Status}}' myapp" || true)"
    [[ "$status" == healthy ]] && return 0
    sleep 5
  done
  remote "cd $remote_dir_q && $compose logs --tail 50 myapp" || true
  fail "myapp is ${status:-unknown} after the deploy"
}

check_env
check_dns

if ! remote "$sudo docker compose version >/dev/null 2>&1"; then
  echo "Installing Docker on $target..."
  remote "$sudo bash -s" < "$infra_dir/script/install-docker.sh"
fi

echo "Deploying to $target:$remote_dir..."
rsync -rltz --delete -e "${ssh_cmd[*]}" --rsync-path='umask 077 && rsync' \
  --exclude='node_modules/' \
  --include='/.dockerignore' --include='/Dockerfile' \
  --include='/docker-compose.yml' --include='/config.yaml' \
  --include='/go.mod' --include='/go.sum' \
  --include='/cmd/***' --include='/internal/***' --include='/proto/***' \
  --include='/caddy/***' \
  --include='/services/***' --exclude='*' \
  "$repo_dir/" "$target:$remote_dir/"

echo "Uploading env files..."
for env_file in "${env_files[@]}"; do
  remote "umask 077 && cat > $remote_dir_q/$env_file && chmod 600 $remote_dir_q/$env_file" \
    < "$env_dir/$env_file"
done
remote "rm -f $remote_dir_q/.env.feereceiver"

remote "cd $remote_dir_q && $compose up -d --build --remove-orphans"

echo "Waiting for myapp to become healthy..."
wait_healthy
remote "$sudo docker image prune -f >/dev/null"

echo "Deployment complete: https://$(env_value DOMAIN)"
