# Priority Queue Implementation

A Go snippet demonstrating two approaches to implementing a priority queue:

1. **Hand-rolled Implementation** - A custom priority queue built from scratch
2. **heap.Interface Implementation** - A priority queue using Go's standard library `container/heap` package

## Overview

This project showcases different strategies for managing prioritized elements in Go.

## Features

- **Custom Priority Queue** - Learn how a priority queue works under the hood with a hand-implemented version
- **Standard Library Integration** - See how to implement Go's `heap.Interface` for seamless compatibility with the standard library
- **Comparison Examples** - Understand the trade-offs between custom and library-based implementations

## Usage

Both implementations provide similar interfaces for:
- Inserting elements with priorities
- Extracting the highest (or lowest) priority element
- Checking queue size and status

## Getting Started

```bash
go get github.com/OJOMB/prioqueue
```

Explore the source code to see the implementations and usage examples.
