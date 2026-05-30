---
name: Big-O & Data Structures
tags: [cs, algorithms]
---

# What is the time complexity of accessing an element in an array by index?
`O(1)` — constant time, computed via base address + (index * element size).

---

# What is the time complexity of searching an unsorted array?
`O(n)` — must scan in the worst case.

---

# What is the time complexity of inserting into the middle of a dynamic array?
`O(n)` — must shift subsequent elements right.

---

# What is the time complexity of appending to a dynamic array (amortized)?
`O(1)` amortized. Occasional `O(n)` resize is averaged across many appends.

---

# What is the time complexity of accessing the k-th element of a singly linked list?
`O(k)` — must traverse from the head. No random access.

---

# What is the time complexity of inserting at the head of a linked list?
`O(1)` — just relink the head pointer.

---

# Q: What is the average-case time complexity of insert, delete, and lookup in a hash table?
- [ ] O(log n)
- [x] O(1)
- [ ] O(n)
- [ ] O(n log n)
> Worst case is O(n) under pathological collisions, but average is O(1).

---

# What is the worst-case lookup time of a hash table?
`O(n)` — when many keys collide into one bucket (degenerate case).

---

# What is the time complexity of search/insert/delete in a balanced BST?
`O(log n)` — height is logarithmic in n.

---

# What is the worst-case time complexity of an unbalanced BST?
`O(n)` — degenerates into a linked list (e.g., inserting sorted data).

---

# What is the time complexity of `insert` and `extract-min` on a binary heap?
Both are `O(log n)` — sift up / sift down along the height.

---

# What is the time complexity of `peek` (find-min) on a heap?
`O(1)` — root is always the min (or max).

---

# What is the time complexity of binary search?
`O(log n)` — halves the search space each step. Requires a **sorted** array.

---

# What is the time complexity of merge sort?
`O(n log n)` time, `O(n)` extra space. Stable and predictable.

---

# What are the average and worst-case time complexities of quicksort?
Average: `O(n log n)`. Worst: `O(n^2)` (bad pivots on already-sorted data).

---

# Q: Which sort is in-place but NOT stable in its standard implementation?
- [ ] Merge sort
- [ ] Insertion sort
- [x] Quicksort
- [ ] Bubble sort
> Standard quicksort partitions in-place but reorders equal elements. Merge sort is stable but not in-place.

---

# What is the time complexity of BFS and DFS on a graph?
`O(V + E)` — visit every vertex and every edge once.

---

# What is the space complexity of recursive DFS?
`O(V)` worst case — call stack depth equals longest path.

---

# When should you use a stack vs. a queue?
**Stack** (LIFO): backtracking, undo, function calls, DFS. **Queue** (FIFO): scheduling, BFS, fair processing order.

---

# What is a deque and when is it useful?
**Double-ended queue** — push/pop from both ends in `O(1)`. Useful for sliding-window problems and work-stealing.

---

# What are the two main hash-collision resolution strategies?
1. **Separate chaining** — each bucket holds a linked list/tree of entries.
2. **Open addressing** — probe other buckets (linear, quadratic, double hashing).

---

# What makes a hash function "good"?
- **Uniform** distribution across buckets
- **Deterministic** (same input → same output)
- **Fast** to compute
- Avalanche: small input change → large output change

---

# Q: What is the main difference between AVL trees and Red-Black trees?
- [ ] AVL is unbalanced, RB is balanced
- [x] AVL is more strictly balanced (faster reads); RB allows more imbalance (faster writes)
- [ ] RB trees are not actually balanced
- [ ] AVL trees support duplicates, RB does not
> AVL: stricter (≤1 height diff) → faster lookups. RB: looser → fewer rotations on insert/delete.

---

# Why do databases and filesystems use B-trees (or B+ trees) instead of BSTs?
B-trees have **high fanout** → shallow height → fewer disk reads. Each node fits a disk block, minimizing I/O.

---

# What is a trie and when is it useful?
Tree where each edge is a character; paths spell strings. Great for **prefix search**, autocomplete, and IP routing. Lookup is `O(k)` where k = key length.

---

# What is a Bloom filter and what is it good for?
A space-efficient probabilistic set. Supports `add` and `contains`. **No false negatives**, but possible **false positives**. Used as a cheap pre-filter (e.g., "is this key maybe in the DB?").

---

# Q: A Bloom filter says a key is present. What can you conclude?
- [ ] The key is definitely present
- [x] The key might be present (could be a false positive)
- [ ] The key is definitely absent
- [ ] The Bloom filter is corrupted
> Bloom filters only guarantee "definitely not present" on a negative answer.

---

# How is an LRU cache typically implemented?
**Hash map + doubly linked list**. Map gives `O(1)` lookup; the list maintains recency order with `O(1)` move-to-front and evict-tail.

---

# What is amortized analysis?
Averaging cost across a sequence of operations. Example: dynamic array `append` is `O(1)` **amortized** even though occasional resizes are `O(n)`.

---

# What is the difference between Big-O, Big-Theta, and Big-Omega?
- `O(f)` — **upper** bound (at most this)
- `Ω(f)` — **lower** bound (at least this)
- `Θ(f)` — **tight** bound (both upper and lower)

---

# What does the Master Theorem solve?
Closed-form solutions to divide-and-conquer recurrences of the form `T(n) = a·T(n/b) + f(n)`, comparing `f(n)` to `n^(log_b a)`.

---

# What does it mean for a sort to be "stable"?
Equal-keyed elements **preserve their relative order** after sorting. Important when sorting by multiple keys.

---

# Q: Which of these sorts is stable?
- [ ] Quicksort (standard)
- [ ] Heapsort
- [x] Merge sort
- [ ] Selection sort (standard)
> Merge sort and insertion sort are the classic stable sorts.

---

# What does it mean for a sort to be "in-place"?
Uses `O(1)` (or `O(log n)`) extra memory beyond the input. Examples: quicksort, heapsort, insertion sort.

---

# What is the space complexity of merge sort?
`O(n)` — needs an auxiliary buffer for merging. Not in-place.

---

# Q: You need to find the top-k largest items from a stream of n elements (k << n). What's the best data structure?
- [ ] Sorted array
- [ ] Hash map
- [x] Min-heap of size k
- [ ] Stack
> Maintain a min-heap of size k; push each item, pop the smallest when size > k. `O(n log k)`.

---

# What is the time complexity of building a heap from an unsorted array?
`O(n)` using bottom-up heapify — not `O(n log n)` as the naive analysis suggests.
