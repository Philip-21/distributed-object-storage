package model

import "time"

// VersionedChunk is one chunk of an object at a specific version.
type VersionChunk struct {
	Version  uint64
	Bytes    []byte
	Checksum []byte // sha256(Bytes)
}

// ObjectMeta is what the metadata service records about an object.
type ObjectMeta struct {
	ObjectID       string
	CurrentVersion uint64
	Placement      []string // node IDs holding CurrentVersion
	Checksum       []byte   // sha256 of the full object (concatenated chunks)
	CreatedAt      time.Time
}


