package internal

import (
	"math"

	"github.com/chewxy/math32"
)

func sqrt(x float32) float32 {
	return math32.Sqrt(x)
}

// acos mirrors the reference implementation's `StdOps::acos`, which performs the
// computation in f64 precision and rounds the result back to f32. This is
// required to stay byte-compatible with the golden data.
func acos(x float32) float32 {
	return float32(math.Acos(float64(x)))
}

func fabs(x float32) float32 {
	return math32.Abs(x)
}

const minPositiveFloat32 float32 = 1.17549435e-38

func notZero(x float32) bool {
	return fabs(x) > minPositiveFloat32
}
