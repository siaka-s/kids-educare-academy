#!/bin/sh
# Deploys one version of Kids Educare Academy on the VPS (/opt/kea/deploy.sh).
#
# Run by GitHub Actions through a forced command in ~/.ssh/authorized_keys:
#   command="/opt/kea/deploy.sh",restrict ssh-ed25519 AAAA... github-actions-kea
# The deploy key can run nothing else: the requested version arrives in
# SSH_ORIGINAL_COMMAND. By hand (e.g. roll back): /opt/kea/deploy.sh <commit-sha>
set -eu

TAG="${SSH_ORIGINAL_COMMAND:-${1:-}}"
# Only a full commit SHA is accepted (never a command or a path).
if ! printf '%s' "$TAG" | grep -Eq '^[0-9a-f]{40}$'; then
	echo "usage: deploy.sh <40-character commit sha>" >&2
	exit 2
fi

cd /opt/kea

# compose.yaml of that exact commit (public repository): server and Git
# stay in step, nothing is copied by hand.
curl -fsS -o compose.yaml.new \
	"https://raw.githubusercontent.com/siaka-s/kids-educare-academy/$TAG/deploy/compose.yaml"
mv compose.yaml.new compose.yaml

# Remember the version, so a plain "docker compose up -d" keeps it.
if grep -q '^IMAGE_TAG=' .env; then
	sed -i "s/^IMAGE_TAG=.*/IMAGE_TAG=$TAG/" .env
else
	printf 'IMAGE_TAG=%s\n' "$TAG" >> .env
fi

docker compose pull --quiet
# Migrations run first (migrate service), then the API and the site restart.
docker compose up -d --remove-orphans

echo "deployed $TAG"
docker compose ps --format '{{.Service}}: {{.Status}}'
