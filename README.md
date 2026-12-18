# dobjstore

A small distributed object storage system in Go. Clients PUT/GET/DELETE/LIST
objects; the system stores N replicas across nodes and uses quorum to decide
when an operation succeeds.

The goal is to understand the engineering problems real storage systems solve —
replication, consistency, failure recovery, integrity, performance — by building
a manageable version and documenting the decisions using [quorum technique](https://en.wikipedia.org/wiki/Quorum_(distributed_computing))

## Why quorum, not consensus
Quorum is the minimum number of nodes that must agree on or acknowledge an operation (such as a read, write, or decision) for it to succeed. It balances consistency, availability, and fault tolerance without requiring every node in a cluster to respond.

Distributed coordination splits into two planes:
- **Data plane** — where do the bytes go, and did the write succeed?
- **Control plane** — who is in charge of metadata, and what's the single source of truth?

Real systems (Ceph, MinIO, JuiceFS, SeaweedFS) use **consensus** (Raft/Paxos)
on the *control plane* — for metadata coordination, leader election, cluster
state. They use **quorum** on the *data plane* — for per-object write/read
acknowledgements.

This project builds the **data plane with quorum** (`W + R > N`). It deliberately
skips consensus and runs a **single metadata instance**. That's a scoping choice,
not an oversight: the interesting problems here are replication, consistency
under failure, and quorum behaviour — and consensus is a different problem with
a different cost.

Consensus is documented as a known gap. If the project ever needs it, it's a
new entry in `docs/design-decisions.md`, not code that sneaks in.

### Understanding Quorum
The inequality W + R > N guarantees that any read operation overlaps with the most recent write operation on at least one node.

- W (Write Quorum): The minimum number of nodes that must confirm a write before it counts as a success.
- R (Read Quorum): The minimum number of nodes that must respond to a read before returning data to the user.
- N (Number of Nodes): The total number of nodes holding a copy (replica) of that specific piece of data.

#### Why the Math Works

Imagine a group of N = 5 nodes (Node 1, 2, 3, 4, 5). Suppose you set W = 3 and R = 3, so 3 + 3 > 5 holds true:
-  Write (W = 3): You update a value (say, x = 10 at version 2). To succeed, at least 3 nodes must confirm the write—for example, Node 1, Node 2, and Node 3.
-  Read (R = 3): Later, a client reads x and queries any 3 nodes. Even in the worst case where it picks the two stale nodes first (Node 4 and Node 5), the 3rd node must come from {Node 1, Node 2, Node 3}.
-  Result: Because at least one node in the read set has the latest version, the coordinator compares version numbers and returns x = 10 (often updating the stale nodes in the background via read repair).

#### What Happens When W + R ≤ N?
When `W + R <= N`, an operation is not guaranteed to read from the nodes that
received the latest write. It can still succeed, but it may return stale data.

The basic terms are:

- **N**: the number of storage nodes involved for an object. `"A"`, `"B"`, and `"C"` are node IDs.
- **W**: the number of successful write acknowledgements required.
- **R**: the number of successful read acknowledgements required.
- **Acknowledgement**: one node confirming that it completed an operation successfully.

For an example with `N = 3`:

- `W = 2` means at least 2 nodes must confirm: `"saved it"` before a write succeeds.
- `R = 2` means at least 2 nodes must confirm: `"have it"` before a read succeeds.
- `N = 3` means the operation can involve 3 storage nodes.



If W = 2 and R = 2 on N = 5 (2 + 2 ≤ 5), a write could go to {Node 1, Node 2} and a read could query {Node 3, Node 4}. Because the two sets don't overlap, the read gets stale data (eventual consistency), though operations finish faster and tolerate more offline nodes.

## Scope

- Quorum-based replication, per-object consistency.
- Single metadata instance. Homogeneous storage nodes.
- No consensus, no leader election, no distributed locks, no client-side fan-out.

## Docs

- [`docs/architecture.md`](docs/architecture.md) — components, diagram, data flow.
- [`docs/design-decisions.md`](docs/design-decisions.md) — append-only decision log.
- [`docs/performance.md`](docs/performance.md) — benchmarks and bottlenecks.