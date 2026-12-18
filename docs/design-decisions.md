# Design Decisions

Append-only. One entry per decision. Never delete — supersede.
Each entry: considered / chose / why / when to revisit.

## D1 — Quorum on the data plane, no consensus on the control plane
- Considered: Raft for metadata coordination.
- Chose: quorum (`W+R>N`) for per-object writes/reads; single metadata instance.
- Why: the project's learning target is replication, consistency under failure,
  and quorum behaviour. Consensus is a different problem (ordered log,
  leadership, terms) with a different cost. It's out of scope permanently.
  See README for the data-plane / control-plane split.
- Consequence: metadata is a single point of failure. Accepted and documented.
- If consensus ever needs adding: it's a new entry here, not code that sneaks in.

## D2 — Centralized fan-out (metadata dials nodes)
- Considered: client gets placement map, fans out itself.
- Chose: metadata fans out. CLI never dials nodes.
- Why: quorum logic in one place; testable; one wire format.
- Revisit when: latency shows metadata is the bottleneck (see performance.md).

## D3 — Quorum as a pure library, not a network client
- Considered: quorum package owns node connections.
- Chose: quorum receives a `ReplicaClient` interface; no I/O inside.
- Why: unit-test `W+R>N` without a network; failure tests stay simple.

## D4 — Checksums from the start, not retrofitted
- Considered: defer integrity work.
- Chose: per-chunk checksum in PutChunk/GetChunk from day one.
- Why: a replica that fails checksum must not count toward W/R. Retrofitting
  this later breaks the quorum invariant silently.

## D5 — Homogeneous storage nodes
- Considered: separate coordinator / data / cache tiers.
- Chose: every node is the same binary, same behaviour.
- Why: simpler failure model; quorum math doesn't care which node is which.

## D6 — HTTP+JSON before gRPC
- Considered: gRPC + protobuf from day one.
- Chose: HTTP+JSON until there's a measured reason to switch.
- Why: wire-format churn is a tax; minimize it early.

## D7 — Per-object quorum with a single global N/W/R
- Considered: per-object overrides.
- Chose: one global config, applied per object.
- Why: one config is enough to exercise the invariant across the project.