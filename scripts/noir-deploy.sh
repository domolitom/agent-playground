#!/usr/bin/env bash
. "$(dirname "$0")/env.sh"
[[ -n "${ANTHROPIC_API_KEY:-}" ]] || die "set ANTHROPIC_API_KEY in $PG_ROOT/.env"
k get namespace ate-system >/dev/null || die "Substrate is not installed; run 'make up'"
IMAGE=localhost:5001/noir-agent
arch="$(docker version --format '{{.Server.Arch}}')"

step "Building the agent image"
mkdir -p "$PG_ROOT/.state/image"
(cd "$PG_ROOT/lab" && CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -ldflags='-s -w' -o "$PG_ROOT/.state/image/agent" ./cmd/agent)
docker build -q -t "$IMAGE:dev" -f "$PG_ROOT/lab/Dockerfile" "$PG_ROOT/.state/image"
docker push -q "$IMAGE:dev"
digest="$(docker image inspect "$IMAGE:dev" --format '{{range .RepoDigests}}{{println .}}{{end}}' | grep "^$IMAGE@" | head -n1)"
[[ -n "$digest" ]] || die "no digest for $IMAGE"

step "Worker pool, credential and namespace policy"
k apply -f "$PG_ROOT/manifests/noir.yaml"
printf %s "$ANTHROPIC_API_KEY" | k -n noir-secrets create secret generic anthropic --from-file=api-key=/dev/stdin --dry-run=client -o yaml | k apply -f - >/dev/null
k apply --server-side --force-conflicts -f "$PG_ROOT/manifests/credential-policy.yaml"

step "Actor template"
ate get atespace noir >/dev/null 2>&1 || ate create atespace noir
name="noir-$(printf '%s' "$digest|${AGENT_MODEL:-claude-opus-5-6}|${AGENT_EFFORT:-low}" | shasum -a 256 | cut -c1-10)"
if ! ate get actor-template "$name" -a noir >/dev/null 2>&1; then
  sed -e "s|__NAME__|$name|" -e "s|__IMAGE__|$digest|" \
    -e "s|__MODEL__|${AGENT_MODEL:-claude-opus-5-6}|" -e "s|__EFFORT__|${AGENT_EFFORT:-low}|" \
    "$PG_ROOT/manifests/actor-template.yaml" | ate create actor-template -f -
fi
for _ in $(seq 1 90); do
  status="$(ate get actor-template "$name" -a noir -o json)"
  if grep -q '"goldenTag"' <<<"$status"; then echo "$name" > "$PG_ROOT/.state/template"; echo "ready: $name"; exit 0; fi
  sleep 2
done
echo "$status" >&2
die "golden snapshot was not ready after 3 minutes"
