# Architecture

## Diagram

Keep the shape. Fill internals. Don't redraw.

┌─────────────┐
│  CLI client │  ← PUT/GET/DELETE/LIST, talks HTTP to metadata
└──────┬──────┘
       │
       ▼
┌──────────────────┐        ┌─────────────────────────┐
│ Metadata service │◄──────►│  Storage nodes A/B/C     │
│  - object table  │        │  each: chunk store +     │
│  - version table │        │  checksum + local index  │
│  - placement map │        └─────────────────────────┘
│  - quorum config │
└──────────────────┘
       ▲
       │  (shared Go library — the "policy" lives here)
┌──────┴────────────────────────────────────────────┐
│ internal/                                         │
│   quorum/   ← W, R, N, ack-counting, read-merge   │
│   placement/← object → [node IDs]                 │
│   chunk/    ← split/join, checksums               │
│   rpc/      ← client ↔ metadata ↔ node contracts  │
└───────────────────────────────────────────────────┘

## Components

- **CLI client** — talks only to metadata. Never dials nodes.
- **Metadata service** — object table, version table, placement map, quorum config.
  Owns fan-out. Single instance.
- **Storage nodes** — chunk store, per-chunk checksum, local index. Homogeneous.
- **internal/quorum** — pure policy. No I/O. Holds the `W+R>N` invariant.
- **internal/placement** — maps objectID → N node IDs.
- **internal/chunk** — split/join, checksums.
- **internal/rpc** — wire contracts.

## Data flow

PUT:  CLI → Metadata → place(objID, N) → write to N nodes, need W acks
      → on success: record version + placement

GET:  CLI → Metadata → lookup placement → read from R nodes → return newest

Arrows between metadata and nodes:
- metadata → nodes:  write / read / delete / stat
- nodes → metadata:  heartbeat (liveness), repair notification

## Boundaries

- Only metadata knows *which* nodes hold an object.
- Only nodes know *how* bytes are stored.
- Only `internal/quorum` knows the W/R/N arithmetic.

## Non-goals (permanent, not deferred)

- No consensus (Raft/Paxos/leader election). Metadata is single-instance.
- No metadata replication.
- No client-side fan-out. Metadata is the only fan-out point.
- No distributed locks. An in-process mutex in metadata is enough.
- No cross-object atomicity, no linearizability claims.

## Sticking to this diagram

The shape is stable because responsibilities are stable. Only internals grow:

| Box | What grows |
|---|---|
| Metadata | in-memory → SQLite → repair loop → heartbeat tracking |
| Node | single chunk → chunked → repair endpoint |
| quorum | timeouts → failure-ack counting |
| placement | `hash % n` → consistent hash (if ever) |
| chunk | sha256 per chunk → per-object manifest |
| rpc | HTTP+JSON → (maybe) gRPC |

Internals change; the diagram doesn't. Put the *why* in design-decisions.md.