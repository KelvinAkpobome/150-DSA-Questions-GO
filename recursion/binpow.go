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
