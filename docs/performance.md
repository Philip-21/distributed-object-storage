# Performance

Fill when there's something to measure. Don't pre-fill with guesses.

## Benchmarks

- PUT latency vs W (N=3): W=1 vs W=2 vs W=3.
- GET latency vs R (N=3): R=1 vs R=2 vs R=3.
- Throughput under concurrent clients (fan-out is concurrent — measure it).
- Effect of a slow node: does it stall W? does it stall R?

## Bottleneck log (append-only)

- **First benchmark (date):** bottleneck was ____. Evidence: ____.
- **Fix tried:** ____. **Result:** ____.

## Caching (if added)

Read cache in metadata? Note the staleness risk against the quorum guarantee.
Document if/when added, not before.