package main

func fold[T, A any](xs []T, a A, f func(A, T) A) A {
	switch len(xs) {
	case 0:
		return a
	case 1:
		return f(a, xs[0])
	}
	half := len(xs) / 2
	return fold(xs[half:], fold(xs[:half], a, f), f)
}
