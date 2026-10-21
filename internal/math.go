// This file is part of a Go port of bevy_mikktspace
// (https://github.com/bevyengine/bevy_mikktspace), which is a Rust
// reimplementation of https://github.com/mmikk/MikkTSpace. It is an altered
// version of the original. The copyright notice below reflects that history,
// and should not be removed.
//
// Copyright (C) 2011 by Morten S. Mikkelsen
//
// This software is provided 'as-is', without any express or implied
// warranty.  In no event will the authors be held liable for any damages
// arising from the use of this software.
//
// Permission is granted to anyone to use this software for any purpose,
// including commercial applications, and to alter it and redistribute it
// freely, subject to the following restrictions:
//
// 1. The origin of this software must not be misrepresented; you must not
//    claim that you wrote the original software. If you use this software
//    in a product, an acknowledgment in the product documentation would be
//    appreciated but is not required.
// 2. Altered source versions must be plainly marked as such, and must not be
//    misrepresented as being the original software.
// 3. This notice may not be removed or altered from any source distribution.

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
