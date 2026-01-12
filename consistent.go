package consistent

import (
	"errors"
	"hash/crc32"
	"sort"
	"sync"
)

var (
	ErrEmptyRing    = errors.New("empty ring")
	ErrNodeNotFound = errors.New("node not found")
)

// HashFunc defines the hash function signature
type HashFunc func([]byte) uint32

// Consistent holds the hash ring configuration and state
type Consistent struct {
	ring         map[uint32]string
	sortedKeys   []uint32
	nodes        map[string]bool
	virtualNodes int
	hashFunc     HashFunc
	mu           sync.RWMutex
}

// Config holds configuration for creating a new Consistent hash ring
type Config struct {
	// VirtualNodes is the number of virtual nodes per physical node.
	// Higher values provide better distribution but use more memory.
	// Default is 150.
	VirtualNodes int
	// HashFunc is the hash function to use. If nil, CRC32 is used.
	HashFunc HashFunc
}

// New creates a new Consistent hash ring with default configuration
func New() *Consistent {
	return NewWithConfig(Config{})
}

// NewWithConfig creates a new Consistent hash ring with the provided configuration
func NewWithConfig(cfg Config) *Consistent {
	if cfg.VirtualNodes == 0 {
		cfg.VirtualNodes = 150
	}
	if cfg.HashFunc == nil {
		cfg.HashFunc = func(data []byte) uint32 {
			return crc32.ChecksumIEEE(data)
		}
	}

	return &Consistent{
		ring:         make(map[uint32]string),
		nodes:        make(map[string]bool),
		sortedKeys:   make([]uint32, 0),
		virtualNodes: cfg.VirtualNodes,
		hashFunc:     cfg.HashFunc,
	}
}

// Add adds a node to the hash ring
func (c *Consistent) Add(node string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.nodes[node] {
		return
	}

	c.nodes[node] = true

	for i := 0; i < c.virtualNodes; i++ {
		hash := c.hashFunc(c.virtualNodeKey(node, i))
		c.ring[hash] = node
		c.sortedKeys = append(c.sortedKeys, hash)
	}

	sort.Slice(c.sortedKeys, func(i, j int) bool {
		return c.sortedKeys[i] < c.sortedKeys[j]
	})
}

// AddMultiple adds multiple nodes to the hash ring
func (c *Consistent) AddMultiple(nodes []string) {
	for _, node := range nodes {
		c.Add(node)
	}
}

// Remove removes a node from the hash ring
func (c *Consistent) Remove(node string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.nodes[node] {
		return ErrNodeNotFound
	}

	delete(c.nodes, node)

	// Remove virtual nodes
	for i := 0; i < c.virtualNodes; i++ {
		hash := c.hashFunc(c.virtualNodeKey(node, i))
		delete(c.ring, hash)
	}

	// Rebuild sorted keys
	c.sortedKeys = c.sortedKeys[:0]
	for k := range c.ring {
		c.sortedKeys = append(c.sortedKeys, k)
	}
	sort.Slice(c.sortedKeys, func(i, j int) bool {
		return c.sortedKeys[i] < c.sortedKeys[j]
	})

	return nil
}

// Get returns the node responsible for the given key
func (c *Consistent) Get(key string) (string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if len(c.ring) == 0 {
		return "", ErrEmptyRing
	}

	hash := c.hashFunc([]byte(key))
	idx := c.search(hash)
	return c.ring[c.sortedKeys[idx]], nil
}

// GetN returns N nodes responsible for the given key
// It returns unique nodes in order of preference
func (c *Consistent) GetN(key string, n int) ([]string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if len(c.ring) == 0 {
		return nil, ErrEmptyRing
	}

	if n > len(c.nodes) {
		n = len(c.nodes)
	}

	hash := c.hashFunc([]byte(key))
	idx := c.search(hash)

	result := make([]string, 0, n)
	seen := make(map[string]bool)

	for i := 0; i < len(c.sortedKeys) && len(result) < n; i++ {
		pos := (idx + i) % len(c.sortedKeys)
		node := c.ring[c.sortedKeys[pos]]
		if !seen[node] {
			seen[node] = true
			result = append(result, node)
		}
	}

	return result, nil
}

// Nodes returns all nodes in the ring
func (c *Consistent) Nodes() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	nodes := make([]string, 0, len(c.nodes))
	for node := range c.nodes {
		nodes = append(nodes, node)
	}
	sort.Strings(nodes)
	return nodes
}

// Len returns the number of nodes in the ring
func (c *Consistent) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.nodes)
}

func (c *Consistent) search(hash uint32) int {
	idx := sort.Search(len(c.sortedKeys), func(i int) bool {
		return c.sortedKeys[i] >= hash
	})

	if idx >= len(c.sortedKeys) {
		idx = 0
	}

	return idx
}

func (c *Consistent) virtualNodeKey(node string, idx int) []byte {
	// Use a simple format: node#idx
	return []byte(node + "#" + itoa(idx))
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}

	var buf [20]byte
	pos := len(buf) - 1
	negative := i < 0
	if negative {
		i = -i
	}

	for i > 0 {
		buf[pos] = byte('0' + i%10)
		pos--
		i /= 10
	}

	if negative {
		buf[pos] = '-'
		pos--
	}

	return string(buf[pos+1:])
}
