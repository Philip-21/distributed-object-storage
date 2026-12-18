package quorum

import (
	"context"
	"dobjstore/internal/model"
	"errors"
)

// Config is the quorum policy. Invariant: W+R>N gives read-write overlap.
// N, node = identifier for a machine that stores bytes. "A", "B", "C" are node IDs. Each holds chunks on its own disk.
// W, R, acks = the operation: how many nodes must reply before the operation is considered done.
type Config struct {
	N, W, R int
}

func (c Config) Valid() error {
	if c.N <= 0 || c.W <= 0 || c.R <= 0 {
		return errors.New("quorum: N, W, R must be > 0")
	}
	if c.W > c.N || c.R > c.N {
		//an operation must not exceed a node
		// e.g 4>3 , we cant have 4 write operations higher than the node of 3
		return errors.New("quorum : W and R must be <=N")
	}
	return nil
}

// StrongReads reports whether the config guarantees read-write overlap.
func (c Config) StrongReads() bool { return c.W+c.R > c.N }

type ReplicaClient interface {
	Write(ctx context.Context, nodeID, objID string, v model.VersionChunk) error
	Read(ctx context.Context, nodeID, objID string) (model.VersionChunk, error)
}

type WriteResult struct {
	Acks     int
	Required int
	Ok       bool
	Errs     []error
}

type ReadResults struct {
	Chunk model.VersionChunk
	Acks  int
	Ok    bool
	Errs  []error
}

func ReadFrom(ctx context.Context, cfg Config, nodes []string, rc ReplicaClient, objID string) ReadResults {
	cfg := clamp(cfg, len(nodes))
	type res struct {
		v model.VersionChunk
		err   error
	}
	ch := make(chan res, len(nodes))
}

// WriteTo fans out a write to all nodes and returns once it has either
// W successful acks or all responses are in.
func Write(
	ctx context.Context, cfg Config, nodes []string, rc ReplicaClient,
	objID string, v model.VersionChunk,
) WriteResult {
	cfg = clamp(cfg, len(nodes))

	type res struct{ err error}
	ch := make(chan res, len(nodes))

	var 
}

func drain[T any](ch <-chan T) {
	for range ch {
	}
}



func clamp(cfg Config, n int) Config {
	if cfg.N > n {
		cfg.N = n
	}
	if cfg.W > cfg.N {
		cfg.W = cfg.N
	}
	if cfg.R > cfg.N {
		cfg.R = cfg.N
	}
	return cfg
}
