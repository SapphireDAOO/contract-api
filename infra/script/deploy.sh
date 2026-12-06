#!/usr/bin/env bash
set -euo pipefail

infra_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
repo_dir="$(dirname -- "$infra_dir")"

ssh_user="${SSH_USER:-root}"
sudo=""
[[ "$ssh_user" == root ]] || sudo="sudo -n"
remote_dir="${REMOTE_DIR:-payment-api}"
printf -v remote_dir_q '%q' "$remote_dir"
target="$ssh_user@$(terraform -chdir="$infra_dir" output -raw instance_ip)"
ssh_cmd=(ssh -i "${SSH_KEY:-$HOME/.ssh/test-instance}" -o IdentitiesOnly=yes
  -o PasswordAuthentication=no -o ConnectTimeout=15)

remote() {
  "${ssh_cmd[@]}" "$target" "$@"
}

if ! remote "$sudo docker compose version >/dev/null 2>&1"; then
  echo "Installing Docker on $target..."
  remote "$sudo bash -s" < "$infra_dir/script/install-docker.sh"
fi

for env_file in .env .env.api .env.feereceiver; do
  if ! remote "test -f $remote_dir_q/$env_file"; then
    echo "Missing $remote_dir/$env_file on $target; copy it there once before deploying." >&2
    exit 1
  fi
done

echo "Deploying to $target:$remote_dir..."
rsync -rltz --delete -e "${ssh_cmd[*]}" --rsync-path='umask 077 && rsync' \
  --exclude='node_modules/' \
  --include='/.dockerignore' --include='/Dockerfile' \
  --include='/docker-compose.yml' --include='/config.yaml' \
  --include='/go.mod' --include='/go.sum' \
  --include='/cmd/***' --include='/internal/***' --include='/proto/***' \
  --include='/nginx/***' \
  --include='/services/***' --exclude='*' \
  "$repo_dir/" "$target:$remote_dir/"

remote "cd $remote_dir_q && chmod 600 .env .env.api .env.feereceiver"
remote "cd $remote_dir_q && $sudo bash -s" < "$infra_dir/script/issue-cert.sh"
remote "cd $remote_dir_q && $sudo docker compose -p payment-api --profile prod up -d --build --remove-orphans"

echo "Deployment complete."
