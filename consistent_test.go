package consistent

import (
	"fmt"
	"hash/fnv"
	"math"
	"sync"
	"testing"
)

func TestNew(t *testing.T) {
	c := New()
	if c == nil {
		t.Fatal("New() returned nil")
	}
	if c.virtualNodes != 150 {
		t.Errorf("expected 150 virtual nodes, got %d", c.virtualNodes)
	}
	if c.Len() != 0 {
		t.Errorf("expected empty ring, got %d nodes", c.Len())
	}
}

func TestNewWithConfig(t *testing.T) {
	customHash := func(data []byte) uint32 {
		h := fnv.New32a()
		h.Write(data)
		return h.Sum32()
	}

	c := NewWithConfig(Config{
		VirtualNodes: 200,
		HashFunc:     customHash,
	})

	if c.virtualNodes != 200 {
		t.Errorf("expected 200 virtual nodes, got %d", c.virtualNodes)
	}
}

func TestAdd(t *testing.T) {
	c := New()
	c.Add("node1")

	if c.Len() != 1 {
		t.Errorf("expected 1 node, got %d", c.Len())
	}

	c.Add("node1")
	if c.Len() != 1 {
		t.Errorf("expected 1 node after duplicate add, got %d", c.Len())
	}

	c.Add("node2")
	if c.Len() != 2 {
		t.Errorf("expected 2 nodes, got %d", c.Len())
	}
}

func TestAddMultiple(t *testing.T) {
	c := New()
	nodes := []string{"node1", "node2", "node3"}
	c.AddMultiple(nodes)

	if c.Len() != 3 {
		t.Errorf("expected 3 nodes, got %d", c.Len())
	}
}

func TestRemove(t *testing.T) {
	c := New()
	c.Add("node1")
	c.Add("node2")

	err := c.Remove("node1")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if c.Len() != 1 {
		t.Errorf("expected 1 node after removal, got %d", c.Len())
	}

	err = c.Remove("node3")
	if err != ErrNodeNotFound {
		t.Errorf("expected ErrNodeNotFound, got %v", err)
	}
}

func TestGet(t *testing.T) {
	c := New()

	_, err := c.Get("key1")
	if err != ErrEmptyRing {
		t.Errorf("expected ErrEmptyRing, got %v", err)
	}

	c.Add("node1")
	c.Add("node2")
	c.Add("node3")

	node1, err := c.Get("key1")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	for i := 0; i < 10; i++ {
		node, err := c.Get("key1")
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if node != node1 {
			t.Errorf("expected consistent node %s, got %s", node1, node)
		}
	}
}

func TestGetN(t *testing.T) {
	c := New()
	c.Add("node1")
	c.Add("node2")
	c.Add("node3")

	nodes, err := c.GetN("key1", 2)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if len(nodes) != 2 {
		t.Errorf("expected 2 nodes, got %d", len(nodes))
	}

	seen := make(map[string]bool)
	for _, node := range nodes {
		if seen[node] {
			t.Errorf("duplicate node in result: %s", node)
		}
		seen[node] = true
	}

	nodes, err = c.GetN("key1", 10)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(nodes) != 3 {
		t.Errorf("expected 3 nodes (max available), got %d", len(nodes))
	}
}

func TestNodes(t *testing.T) {
	c := New()
	c.Add("node3")
	c.Add("node1")
	c.Add("node2")

	nodes := c.Nodes()
	if len(nodes) != 3 {
		t.Errorf("expected 3 nodes, got %d", len(nodes))
	}

	expected := []string{"node1", "node2", "node3"}
	for i, node := range nodes {
		if node != expected[i] {
			t.Errorf("expected node %s at position %d, got %s", expected[i], i, node)
		}
	}
}

func TestDistribution(t *testing.T) {
	c := New()
	nodes := []string{"node1", "node2", "node3"}
	c.AddMultiple(nodes)

	distribution := make(map[string]int)
	numKeys := 10000

	for i := 0; i < numKeys; i++ {
		key := fmt.Sprintf("key%d", i)
		node, err := c.Get(key)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		distribution[node]++
	}

	expectedPerNode := numKeys / len(nodes)
	tolerance := 0.2 // 20% tolerance

	for node, count := range distribution {
		ratio := float64(count) / float64(expectedPerNode)
		if math.Abs(ratio-1.0) > tolerance {
			t.Errorf("node %s has poor distribution: got %d keys, expected ~%d (ratio: %.2f)",
				node, count, expectedPerNode, ratio)
		}
	}
}

func TestConsistency(t *testing.T) {
	c := New()
	c.Add("node1")
	c.Add("node2")
	c.Add("node3")

	numKeys := 1000
	initialMapping := make(map[string]string)
	for i := 0; i < numKeys; i++ {
		key := fmt.Sprintf("key%d", i)
		node, err := c.Get(key)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		initialMapping[key] = node
	}

	c.Add("node4")

	changed := 0
	for i := 0; i < numKeys; i++ {
		key := fmt.Sprintf("key%d", i)
		node, err := c.Get(key)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if node != initialMapping[key] {
			changed++
		}
	}

	expectedChange := float64(numKeys) / 4.0
	tolerance := 0.3 // 30% tolerance
	actualRatio := float64(changed) / expectedChange

	if math.Abs(actualRatio-1.0) > tolerance {
		t.Errorf("poor consistency: %d keys changed (%.1f%%), expected ~%.0f (%.1f%%)",
			changed, float64(changed)/float64(numKeys)*100, expectedChange, expectedChange/float64(numKeys)*100)
	}
}

func TestConcurrency(t *testing.T) {
	c := New()
	c.Add("node1")
	c.Add("node2")

	var wg sync.WaitGroup
	numGoroutines := 100
	numOperations := 100

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numOperations; j++ {
				key := fmt.Sprintf("key%d", j)
				_, err := c.Get(key)
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		}(i)
	}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			node := fmt.Sprintf("node%d", id+3)
			c.Add(node)
		}(i)
	}

	wg.Wait()
}

func TestRemoveAndRedistribute(t *testing.T) {
	c := New()
	c.Add("node1")
	c.Add("node2")
	c.Add("node3")

	key := "testkey"
	initialNode, err := c.Get(key)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	for _, node := range []string{"node1", "node2", "node3"} {
		if node != initialNode {
			c.Remove(node)
			break
		}
	}

	newNode, err := c.Get(key)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	nodes := c.Nodes()
	found := false
	for _, node := range nodes {
		if node == newNode {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("mapped to invalid node: %s", newNode)
	}
}

func BenchmarkAdd(b *testing.B) {
	c := New()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Add(fmt.Sprintf("node%d", i))
	}
}

func BenchmarkGet(b *testing.B) {
	c := New()
	for i := 0; i < 100; i++ {
		c.Add(fmt.Sprintf("node%d", i))
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Get(fmt.Sprintf("key%d", i))
	}
}

func BenchmarkGetN(b *testing.B) {
	c := New()
	for i := 0; i < 100; i++ {
		c.Add(fmt.Sprintf("node%d", i))
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.GetN(fmt.Sprintf("key%d", i), 3)
	}
}

func BenchmarkConcurrentGet(b *testing.B) {
	c := New()
	for i := 0; i < 100; i++ {
		c.Add(fmt.Sprintf("node%d", i))
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			c.Get(fmt.Sprintf("key%d", i))
			i++
		}
	})
}
