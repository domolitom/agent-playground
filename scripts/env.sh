set -euo pipefail
PG_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
if [[ -f "$PG_ROOT/.env" ]]; then set -a; . "$PG_ROOT/.env"; set +a; fi

LAB_CLUSTER=substrate-lab
COURSE_CLUSTER=platform-course
SUBSTRATE_VERSION=v1.1.0
COURSE_COMMIT=6c9fcce34a33f3c48b99564a7b5f67502e64349c

# Set after .env so nothing can redirect the playground to another cluster
unset KUBE_CONTEXT ATE_CONFIG PLATFORM_REPO_URL
export KUBECONFIG="$PG_ROOT/.state/kubeconfig"
export KIND_CLUSTER_NAME="$LAB_CLUSTER"
export KUBECTL_CONTEXT="kind-$LAB_CLUSTER"
export ATE_INSTALL_KIND=true NO_DEV_ENV=1
export PATH="$PG_ROOT/.state/bin:$PATH"
mkdir -p "$PG_ROOT/.state/bin"

die() { echo "error: $*" >&2; exit 1; }
step() { printf '\n==> %s\n' "$*"; }
k() { command kubectl --kubeconfig "$KUBECONFIG" --context "$KUBECTL_CONTEXT" "$@"; }
ate() { kubectl-ate --kubeconfig "$KUBECONFIG" --context "$KUBECTL_CONTEXT" "$@"; }

guard() {
  [[ "$KUBECONFIG" == "$PG_ROOT/.state/kubeconfig" ]] || die "refusing: KUBECONFIG is not the playground's"
  [[ "$KUBECTL_CONTEXT" == "kind-$LAB_CLUSTER" ]] || die "refusing: unexpected context $KUBECTL_CONTEXT"
  [[ -s "$KUBECONFIG" ]] || return 0
  local name server
  while read -r name; do
    [[ -z "$name" || "$name" == "kind-$LAB_CLUSTER" || "$name" == "kind-$COURSE_CLUSTER" ]] ||
      die "refusing: foreign context '$name' in the playground kubeconfig"
  done < <(command kubectl config get-contexts -o name)
  while read -r server; do
    [[ -z "$server" || "$server" =~ ^https://127\.0\.0\.1:[0-9]+$ ]] ||
      die "refusing: non-local API server $server"
  done < <(command kubectl config view -o jsonpath='{range .clusters[*]}{.cluster.server}{"\n"}{end}')
}
guard
