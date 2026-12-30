#!/usr/bin/env bash
. "$(dirname "$0")/env.sh"
for f in "$PG_ROOT"/scripts/*.sh; do bash -n "$f"; done
(cd "$PG_ROOT/lab" && go vet ./... && go test -race ./...)

tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/scripts" "$tmp/.state"; cp "$PG_ROOT/scripts/env.sh" "$tmp/scripts/"
config() { printf 'apiVersion: v1\nkind: Config\nclusters:\n- name: c\n  cluster: {server: "%s"}\ncontexts:\n- name: %s\n  context: {cluster: c, user: u}\n' "$2" "$1" > "$tmp/.state/kubeconfig"; }
try() { KUBECONFIG=/elsewhere KUBECTL_CONTEXT=other-cluster KUBE_CONTEXT=other-cluster bash -c '. "$1"; echo "$KUBECONFIG $KUBECTL_CONTEXT ${KUBE_CONTEXT:-unset}"' _ "$tmp/scripts/env.sh" 2>&1; }
config kind-substrate-lab https://127.0.0.1:6443
[[ "$(try)" == *"/.state/kubeconfig kind-substrate-lab unset" ]] || die "guard: inherited settings leaked through: $(try)"
config other-cluster https://127.0.0.1:6443
[[ "$(try)" == *"foreign context"* ]] || die "guard: accepted a foreign context"
config kind-substrate-lab https://k8s.example.com
[[ "$(try)" == *"non-local API server"* ]] || die "guard: accepted a remote API server"
echo "guard: ok"
