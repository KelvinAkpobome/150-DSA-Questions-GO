# Head Recursion vs. Tail Recursion

## 1. The Core Intuition: The Two Zones

Most recursive function is split into two zones by the recursive call itself:

```go
func example() {
	// Runs while descending (Going down the stairs)

	recurse(...) // <--- THE DIVIDING LINE --->

	// Runs while ascending  (Coming back up the stairs)
}
```

Depending on **which side of that line** your real work happens on, you get one of two patterns:

### Head Recursion (Work runs while ascending)
* **The Analogy — Asking Down a Dark Queue:**
  You are at the front of a line and want to know how many people are behind you. You tap the person behind you and ask, *"How many people are behind you?"* They tap the next person, until the last person says **"0"**. Now the answer travels back up: each person adds **+1** for themselves until it reaches you.
* **The Key Statement:**
  > *"You cannot combine a result you don't have yet—so you must dive down to fetch the smaller answer first, and do your math on the way back up."*

### Tail Recursion (Work runs while descending)
* **The Analogy — Passing a Tally Sheet Down the Line:**
  Instead of waiting for an answer to come back, you write **"1"** on a piece of paper and hand it to the person behind you. They cross it out, write **"2"**, and pass it back. By the time the paper reaches the last person, the final count is already written on it.
* **The Key Statement:**
  > *"You already carry a running total with you—so you do your math **before** calling the function again, and simply pass the updated answer down until you hit the bottom."*

---

## 2. Side-by-Side Comparison

| Feature | Head Recursion | Tail Recursion |
| :--- | :--- | :--- |
| **Real-Life Analogy** | Asking down a queue, counting on the way back | Passing a running tally sheet down the queue |
| **Where Work Runs** | **While ascending** (below `recurse()`) | **While descending** (above `recurse()`) |
| **Base Case Returns** | A starter value (`1`, `0`, or `""`) | The **final finished answer** (`tally`) |
| **Extra Parameter?** | No (`fn(n)`) | Yes, needs a "tally sheet" (`fn(n, tally)`) |

---

## 3. Three Relatable Code Demos (Head vs. Tail)

### Demo A: Factorial (`5!`) — Multiplying Numbers

```go
// HEAD: Wait for the smaller factorial, then multiply on the way up
func factorialHead(n int) int {
	if n == 1 {
		return 1 // Starter value
	}
	// Runs while descending: (just shrinking n)

	res := factorialHead(n - 1)

	// Runs while ascending:
	return n * res
}

// TAIL: Multiply into the tally sheet on the way down
func factorialTail(n int, tally int) int {
	if n == 1 {
		return tally // Tally sheet is finished!
	}
	// Runs while descending:
	newTally := tally * n

	return factorialTail(n-1, newTally)
	// Runs while ascending: (nothing left to do)
}
// Usage: factorialHead(5) vs. factorialTail(5, 1)
```

---

### Demo B: Reversing a String (`"cat"` → `"tac"`)

```go
// HEAD: Peel off the first letter, wait for the rest to reverse, glue it to the back
func reverseHead(s string) string {
	if len(s) == 0 {
		return "" // Starter empty string
	}
	// Runs while descending: (peeling off s[0])

	res := reverseHead(s[1:])

	// Runs while ascending: ("ta" + "c" -> "tac")
	return res + string(s[0])
}

// TAIL: Prepend each letter onto the tally string on the way down
func reverseTail(s string, tally string) string {
	if len(s) == 0 {
		return tally // Reversed word is ready!
	}
	// Runs while descending: ("c" + "" -> "a" + "c" -> "t" + "ac")
	newTally := string(s[0]) + tally

	return reverseTail(s[1:], newTally)
	// Runs while ascending: (nothing left to do)
}
// Usage: reverseHead("cat") vs. reverseTail("cat", "")
```

---

### Demo C: Summing a Shopping Cart (`[10, 20, 30]`)

```go
// HEAD: Ask for the sum of the remaining items, then add your item on the way up
func sumHead(prices []int) int {
	if len(prices) == 0 {
		return 0 // Empty cart is 0
	}
	// Runs while descending: (passing the rest of the cart)

	res := sumHead(prices[1:])

	// Runs while ascending:
	return prices[0] + res
}

// TAIL: Add each price to the receipt total on the way down
func sumTail(prices []int, receipt int) int {
	if len(prices) == 0 {
		return receipt // Final receipt total!
	}
	// Runs while descending:
	newReceipt := receipt + prices[0]

	return sumTail(prices[1:], newReceipt)
	// Runs while ascending: (nothing left to do)
}
// Usage: sumHead([]int{10, 20, 30}) vs. sumTail([]int{10, 20, 30}, 0)
```

---

## 4. Cheat Sheet: Identifying Head Recursion at a Glance

| Problem | What You Have Now | Missing Piece (Descending) | Base Case (Bottom) | Work (Ascending) |
| :--- | :--- | :--- | :--- | :--- |
| **`binpow(3, 13)`** | Base `3` & odd/even check | `res = binpow(3, 6)` | `b == 0` returns `1` | `res * res` (or `* 3`) |
| **`factorial(5)`** | Current number `5` | `res = factorial(4)` | `n == 1` returns `1` | `5 * res` |
| **`reverse("cat")`** | First letter `'c'` | `res = reverse("at")` | `""` returns `""` | `res + "c"` |
| **`sum([10, 20, 30])`** | First price `10` | `res = sum([20, 30])` | `[]` returns `0` | `10 + res` |
| **`maxDepth(Root)`** | Current folder (`1`) | `res = maxDepth(Sub)` | `nil` returns `0` | `1 + res` |

---

## 5. Deep Dive: Binary Exponentiation in Go (`O(log b)`)

**The Intuition:** Instead of multiplying `3` thirteen times one-by-one, ask: *"If I already know what 3⁶ is, why calculate it twice? I'll find 3⁶ once and just square it."*

```go
package recursion

func Binpow(b, e int64) int64 {
	if e == 0 {
		return 1
	}

	// <--- THE DIVIDING LINE --->
	res := Binpow(b, e/2) // Phase 1 happens here (going down)

	// <--- EVERYTHING BELOW THIS IS PHASE 2 (coming back up) --->
	if e%2 != 0 {
		return res * res * b
	}
	return res * res
}

```

### Two-Phase Trace: `Binpow(3, 13)`
1. **While Descending (Delegating & Waiting):** Zero multiplication happens. Each call pauses at `res := Binpow(...)` and halves `e` (`13 → 6 → 3 → 1 → 0`) until hitting the base case (`e == 0` returns `1`).
2. **While Ascending (Squaring & Combining):** Paused calls wake up in reverse order and finish their math:
   * `e = 1` (odd): `1 * 1 * 3 = 3`
   * `e = 3` (odd): `3 * 3 * 3 = 27`
   * `e = 6` (even): `27 * 27 = 729`
   * `e = 13` (odd): `729 * 729 * 3 = 1,594,323`
