package idgen

import (
	"fmt"
	"sync"
	"time"
)

const epochMillis int64 = 1767225600000 // 2026-01-01 UTC

// Generator requires a unique node ID for every concurrently running instance.
type Generator struct {
	mu       sync.Mutex
	node     int64
	last     int64
	sequence int64
	now      func() int64
}

func New(node int64) (*Generator, error) {
	if node < 0 || node > 1023 {
		return nil, fmt.Errorf("node_id must be between 0 and 1023")
	}
	return &Generator{node: node, last: -1, now: func() int64 { return time.Now().UnixMilli() }}, nil
}

func (g *Generator) Next() (int64, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now() - epochMillis
	if now < 0 || now >= 1<<41 {
		return 0, fmt.Errorf("clock outside ID epoch range")
	}
	if now < g.last {
		return 0, fmt.Errorf("clock moved backwards")
	}
	if now == g.last {
		if g.sequence == 4095 {
			return 0, fmt.Errorf("ID sequence exhausted; retry next millisecond")
		}
		g.sequence++
	} else {
		g.sequence = 0
	}
	g.last = now
	id := now<<22 | g.node<<12 | g.sequence
	if id == 0 {
		return 0, fmt.Errorf("clock at ID epoch origin")
	}
	return id, nil
}
