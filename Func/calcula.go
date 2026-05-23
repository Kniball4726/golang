package borrarpantalla

import "math"

func Add(a, b float32) float32 {
	return a + b
}

func Resta(a, b float32) float32 {
	return a - b
}

func Raiz(a float32) float32 {
	return float32(math.Sqrt(float64(a)))
}
