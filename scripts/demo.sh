#!/usr/bin/env bash
. "$(dirname "$0")/env.sh"
action="$1" name="$2"
[[ -d "$PG_ROOT/substrate/demos/$name" ]] || die "unknown demo '$name': $(ls "$PG_ROOT/substrate/demos" | xargs)"
cd "$PG_ROOT/substrate"
go run ./cmd/ate-setup "$action" demo "$name" --context "$KUBECTL_CONTEXT" --kubeconfig "$KUBECONFIG" --rollout-timeout 5m
[[ "$action" == delete ]] || echo "Walkthrough: substrate/demos/$name/README.md (run its commands inside 'make shell')"
