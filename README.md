# Agent playground

Learn [Agent Substrate](https://github.com/agent-substrate/substrate) by running a murder mystery on it, then install a full agent platform.

## Setup

1. Give Docker Desktop at least 12 GiB (Settings > Resources), 16 if you want the full platform.
2. `cp .env.example .env` and set `ANTHROPIC_API_KEY`.
3. `make doctor`, then `make up`, then `make noir`.

`make` lists every command.

## Isolation

Everything uses `.state/kubeconfig`, never `~/.kube/config`. `scripts/env.sh` and the `noir` client refuse any context other than the two local clusters, and any API server that is not on 127.0.0.1. `make test` checks this. Use `make shell` when you want to run `kubectl` by hand.

## Labs

| Command | What happens | What it teaches |
|---|---|---|
| `make play` | Interrogate five suspects, a new killer each case | Five actors on two workers, state held only in RAM |
| `make immortal` | An agent learns a code, then every worker pod is destroyed | Durable memory snapshots |
| `make escape` | An agent with a shell probes its own sandbox | gVisor, default-deny egress, credential injection |
| `make fork` | One mind is split and given two futures | Tags and snapshot branching |
| `make board` | Who is awake, and where | Scheduling |

In `make play`, `/fork vera` lets you bluff a copy of Vera. The original never knows. `.state/case.json` holds the solution.

Upstream demos: `make demo NAME=counter` needs no API key and is the best first run. Then try `egress` and `parking`.

## Experiments

- Set `replicas: 1` in `manifests/noir.yaml`, rerun `make noir`, and see what `make play` does.
- Change `preferredFidelity` to `SNAPSHOT_FIDELITY_ROOTFS`. Who still remembers you?
- Add an `https` rule for `example.com` to `manifests/egress-policy.yaml` and ask a new Houdini to reach it.
- Every agent reports a `processId` made at startup. Compare it across agents and explain the result.

## Full platform

`make course-up` installs kagent, agentgateway, Keycloak, ArgoCD and tracing from [agent-platform-course](https://github.com/dimetron/agent-platform-course) in a second local cluster. Follow `course/course/Day1`. Run `make down` first unless Docker has memory for both.

## Layout

- `lab/`: the agent (`cmd/agent`), the game client (`cmd/noir`) and the case generator
- `manifests/`: worker pool, actor template, egress and credential policies
- `scripts/`: what the Makefile runs
- `substrate/`, `course/`: pinned upstream clones, not committed
