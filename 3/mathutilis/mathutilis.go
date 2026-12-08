package mathutilis

func Sum(n uint) uint {
	if n == 0 {
		return 1
	}

	return n * Sum(n-1)
}
