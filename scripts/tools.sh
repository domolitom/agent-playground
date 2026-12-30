#!/usr/bin/env bash
. "$(dirname "$0")/env.sh"
BIN="$PG_ROOT/.state/bin"
os="$(uname -s | tr '[:upper:]' '[:lower:]')"
arch="$(uname -m)"; [[ "$arch" == x86_64 ]] && arch=amd64; [[ "$arch" == aarch64 ]] && arch=arm64

fetch() {
  local name=$1 url=$2 sum=$3 tmp
  [[ -x "$BIN/$name" && "$(shasum -a 256 "$BIN/$name" | cut -d' ' -f1)" == "$sum" ]] && { echo "$name: ok"; return; }
  tmp="$(mktemp)"
  curl -fsSL --retry 3 --connect-timeout 15 -o "$tmp" "$url"
  [[ "$(shasum -a 256 "$tmp" | cut -d' ' -f1)" == "$sum" ]] || { rm -f "$tmp"; die "$name: checksum mismatch"; }
  install -m 0755 "$tmp" "$BIN/$name"; rm -f "$tmp"; echo "$name: installed"
}

[[ -d "$PG_ROOT/substrate/.git" ]] ||
  git clone --quiet --depth 1 --branch "$SUBSTRATE_VERSION" https://github.com/agent-substrate/substrate.git "$PG_ROOT/substrate"

K8S=https://dl.k8s.io/release/v1.37.0/bin/$os/$arch/kubectl
ATE=https://github.com/agent-substrate/substrate/releases/download/$SUBSTRATE_VERSION/kubectl-ate-$os-$arch
pids=()
fetch kubectl "$K8S" "$(curl -fsSL "$K8S.sha256")" & pids+=($!)
fetch kubectl-ate "$ATE" "$(curl -fsSL "$ATE.sha256" | cut -d' ' -f1)" & pids+=($!)
{ GOBIN="$BIN" go install sigs.k8s.io/kind@v0.33.0 && echo "kind: ok"; } & pids+=($!)
{ cd "$PG_ROOT/lab" && go build -o "$BIN/noir" ./cmd/noir && echo "noir: ok"; } & pids+=($!)
for p in "${pids[@]}"; do wait "$p"; done
