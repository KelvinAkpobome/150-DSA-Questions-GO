# DSA-Prep-GO 🚀

Welcome to my journey of mastering Data Structures and Algorithms (DSA) using the Go programming language! This repository serves as a personal log, study guide, and reference for solving 150 essential coding interview problems with clean, idiomatic Go.

---

## 🎯 Goals

* **Master Core Patterns:** Build strong intuition around common algorithmic patterns (Sliding Window, Two Pointers, Backtracking, Dynamic Programming, etc.).
* **Write Idiomatic Go:** Leverage Go's standard library, slices, maps, structs, and pointers effectively without unnecessary overhead.
* **Test-Driven Practice:** Verify every solution using Go's built-in `testing` package and table-driven tests.
* **Track Complexity:** Document time and space complexity (Big O) for every problem solved.

---

## 📂 Repository Structure

Each topic has its own package directory containing the solution files and corresponding unit tests:

```text
DSA-Prep-GO/
├── arrays-and-hashing/
│   ├── two_sum.go
│   └── two_sum_test.go
├── two-pointers/
├── sliding-window/
├── stack/
├── binary-search/
├── linked-list/
├── trees/
├── tries/
├── heaps/
├── backtracking/
├── graphs/
├── dynamic-programming/
├── greedy/
├── intervals/
├── bit-manipulation/
├── go.mod
└── README.md
```

---

## 📊 Progress Tracker

**Total Solved:** `0 / 150`

| Category | Progress | Status |
| :--- | :---: | :---: |
| Arrays & Hashing | 0 / 9 | 🚧 In Progress |
| Two Pointers | 0 / 5 | ⏳ Pending |
| Sliding Window | 0 / 6 | ⏳ Pending |
| Stack | 0 / 7 | ⏳ Pending |
| Binary Search | 0 / 7 | ⏳ Pending |
| Linked List | 0 / 11 | ⏳ Pending |
| Trees | 0 / 15 | ⏳ Pending |
| Tries | 0 / 3 | ⏳ Pending |
| Heap / Priority Queue | 0 / 7 | ⏳ Pending |
| Backtracking | 0 / 9 | ⏳ Pending |
| Graphs | 0 / 13 | ⏳ Pending |
| Dynamic Programming (1D & 2D) | 0 / 23 | ⏳ Pending |
| Greedy | 0 / 8 | ⏳ Pending |
| Intervals | 0 / 6 | ⏳ Pending |
| Bit Manipulation & Math | 0 / 15 | ⏳ Pending |

---

## 🛠️ Getting Started

### Prerequisites
* [Go](https://go.dev) (version 1.21 or higher recommended)

### Running the Tests
Clone the repository and run the test suite to verify solutions:

```bash
# Clone the repo
git clone https://github.com
cd DSA-Prep-GO

# Run all tests
go test ./tests

# Run tests for a specific topic with verbose output
go test -v ./tests/arrays-and-hashing/...
```

---

## 📝 Solution Template

Every problem follows a consistent format for readability and quick revision:

```go
package arrays

// Problem: Two Sum (LeetCode #1)
// Approach: Use a hash map to store visited numbers and their indices.
// Time Complexity: O(n)
// Space Complexity: O(n)
func TwoSum(nums []int, target int) []int {
	seen := make(map[int]int)
	for i, num := range nums {
		if idx, found := seen[target-num]; found {
			return []int{idx, i}
		}
		seen[num] = i
	}
	return nil
}
```

---

## 🤝 Contributions & Feedback

While this is primarily a personal learning repository, feedback on optimizing Go performance, memory allocations, or alternative algorithmic approaches is always welcome! Feel free to open an issue or submit a pull request.
