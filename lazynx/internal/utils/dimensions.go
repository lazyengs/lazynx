package utils

func SafeHalves(n int) (int, int) {
	half := n / 2

	if n%2 == 0 {
		return half, half
	}

	return half, n - half
}

func SafeProportions(n, size1, size2 int) (int, int) {
	if size1 <= 0 && size2 <= 0 {
		return n / 2, n / 2
	}

	total := size1 + size2
	first := (n * size1) / total
	second := n - first
	return first, second
}
