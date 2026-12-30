#!/usr/bin/env bash
. "$(dirname "$0")/env.sh"
need="${1:-6}"
for t in docker go git jq curl; do command -v "$t" >/dev/null || die "$t is not installed"; done
docker info >/dev/null 2>&1 || die "Docker is not running"
echo "isolation   kubeconfig $KUBECONFIG, context $KUBECTL_CONTEXT"
free="$(docker run --rm busybox awk '/MemAvailable/{printf "%.1f", $2/1048576}' /proc/meminfo)"
echo "docker      ${free} GiB free, ${need} GiB wanted"
if [[ -n "${ANTHROPIC_API_KEY:-}" ]]; then echo "api key     set"; else echo "api key     missing (only the counter and egress demos will work)"; fi
if awk "BEGIN{exit !($free < $need)}"; then
  echo "Raise it in Docker Desktop > Settings > Resources (restarts Docker), or stop other containers."
  [[ "${FORCE:-}" == 1 ]] || die "not enough free Docker memory; FORCE=1 overrides"
fi
