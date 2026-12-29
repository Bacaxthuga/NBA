package motor

import "sort"

func ordenarPor[T any](v []T, f func(T) float64) {
	sort.SliceStable(v, func(a, b int) bool { return f(v[a]) < f(v[b]) })
}

func media(v []float64) float64 {
	s := 0.
	for _, x := range v {
		s += x
	}
	return Div(s, float64(len(v)))
}
