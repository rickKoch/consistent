# Consistent

A fast, efficient, and thread-safe consistent hashing library for Go.

## Overview

Consistent hashing is a distributed hashing scheme that operates independently
of the number of servers or objects in a distributed hash table. It's commonly
used in distributed systems for load balancing, caching, and database sharding.

## Installation

```bash
go get github.com/rickKoch/consistent
```

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/rickKoch/consistent"
)

func main() {
    // Create a new hash ring
    c := consistent.New()
    
    // Add nodes
    c.Add("node1")
    c.Add("node2")
    c.Add("node3")
    
    // Get the node for a key
    node, err := c.Get("my-key")
    if err != nil {
        panic(err)
    }
    
    fmt.Println("Key 'my-key' maps to:", node)
}
```

## Features

### Virtual Nodes

Virtual nodes (replicas) improve key distribution across nodes. Each physical
node is mapped to multiple points on the hash ring. The default is 150 virtual
nodes per physical node.

```go
// Use custom number of virtual nodes
c := consistent.NewWithConfig(consistent.Config{
    VirtualNodes: 200,
})
```

### Custom Hash Function

You can provide a custom hash function:

```go
import "hash/fnv"

customHash := func(data []byte) uint32 {
    h := fnv.New32a()
    h.Write(data)
    return h.Sum32()
}

c := consistent.NewWithConfig(consistent.Config{
    HashFunc: customHash,
})
```

### Multiple Nodes for Replication

Get multiple nodes for a key (useful for data replication):

```go
// Get 3 nodes for replication
nodes, err := c.GetN("my-data", 3)
```

### Thread-Safe Operations

All operations are thread-safe and can be called concurrently:

```go
// Safe to call from multiple goroutines
go c.Add("node4")
go c.Get("key1")
go c.Remove("node2")
```