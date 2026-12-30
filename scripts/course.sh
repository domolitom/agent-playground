#!/usr/bin/env bash
. "$(dirname "$0")/env.sh"
export CLUSTER="$COURSE_CLUSTER" INSTALL_DIR="$PG_ROOT/.state/course-bin"
export PATH="$INSTALL_DIR:$PATH"
if [[ ! -d "$PG_ROOT/course/.git" ]]; then
  git clone --quiet https://github.com/dimetron/agent-platform-course.git "$PG_ROOT/course"
  git -C "$PG_ROOT/course" checkout --quiet "$COURSE_COMMIT"
fi
cd "$PG_ROOT/course/course/platform"
case "$1" in
  up)
    "$PG_ROOT/scripts/doctor.sh" 10
    ./bootstrap/install-kubectl-ate.sh; ./bootstrap/install-kagent-cli.sh
    ./bootstrap/bootstrap.sh ;;
  status) command kubectl --context "kind-$CLUSTER" get applications -n argocd ;;
  password) command kubectl --context "kind-$CLUSTER" get secret platform-realm-secrets -n keycloak -o jsonpath='{.data.LEARNER_PASSWORD}' | base64 -d; echo ;;
  kagent) shift; ./bootstrap/kagent-cli.sh "$@" ;;
  down) kind delete cluster --name "$CLUSTER" ;;
  *) die "usage: course.sh up|status|password|kagent|down" ;;
esac
