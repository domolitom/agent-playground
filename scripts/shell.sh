#!/usr/bin/env bash
. "$(dirname "$0")/env.sh"
echo "Playground shell: kubectl and 'kubectl ate' only see the local lab. Type exit to leave."
cd "$PG_ROOT/substrate" && PS1='(playground) \W \$ ' exec bash --norc -i
