#!/usr/bin/env bash
. "$(dirname "$0")/env.sh"
cd "$PG_ROOT/substrate" && hack/delete-kind-cluster.sh
rm -f "$PG_ROOT/.state/template" "$PG_ROOT/.state/case.json"
