#!/usr/bin/env bash
. "$(dirname "$0")/env.sh"
cd "$PG_ROOT/substrate"
if kind get clusters 2>/dev/null | grep -qx "$LAB_CLUSTER"; then
  echo "cluster $LAB_CLUSTER already exists, reusing it"
  kind export kubeconfig --name "$LAB_CLUSTER"
else
  "$PG_ROOT/scripts/doctor.sh" 6
  step "Creating local cluster $LAB_CLUSTER"
  hack/create-kind-cluster.sh
fi
guard
step "Installing Agent Substrate $SUBSTRATE_VERSION from prebuilt images"
go run ./cmd/ate-setup deploy ate-system \
  --context "$KUBECTL_CONTEXT" --kubeconfig "$KUBECONFIG" \
  --image-repo ghcr.io/agent-substrate/substrate --image-tag "$SUBSTRATE_VERSION" \
  --rollout-timeout 5m \
  --credential-provider='{"name":"k8s.io"}' \
  --ingress-allowed-spiffe-ids=spiffe://cluster.local/ns/ate-system/sa/atenet-client
