package consistent_test

import (
	"fmt"

	"github.com/rickKoch/consistent"
)

func Example_basic() {
	c := consistent.New()

	c.Add("node1")
	c.Add("node2")
	c.Add("node3")

	node, _ := c.Get("my-key")
	fmt.Println(node)

	node2, _ := c.Get("my-key")
	fmt.Println(node == node2)

	// Output:
	// node2
	// true
}

func Example_multipleNodes() {
	c := consistent.New()

	for i := 1; i <= 5; i++ {
		c.Add(fmt.Sprintf("node%d", i))
	}

	nodes, _ := c.GetN("my-data", 3)
	fmt.Printf("Replicate to %d nodes\n", len(nodes))

	// Output:
	// Replicate to 3 nodes
}

func Example_dynamicNodes() {
	c := consistent.New()

	c.AddMultiple([]string{"node1", "node2", "node3"})
	fmt.Printf("Nodes: %d\n", c.Len())

	// Add a new node
	c.Add("node4")
	fmt.Printf("After adding: %d\n", c.Len())

	// Remove a node
	c.Remove("node2")
	fmt.Printf("After removing: %d\n", c.Len())

	// Output:
	// Nodes: 3
	// After adding: 4
	// After removing: 3
}

func Example_customConfig() {
	c := consistent.NewWithConfig(consistent.Config{
		VirtualNodes: 200, // More virtual nodes = better distribution
	})

	c.AddMultiple([]string{"cache1", "cache2", "cache3"})

	node, _ := c.Get("user:12345")
	fmt.Println(node)

	// Output:
	// cache1
}
