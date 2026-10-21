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

type Geometry interface {
	NumFaces() uint32
	NumVerticesOfFace(face Face) uint32
	Position(fv FaceVertex) Vec3
	Normal(fv FaceVertex) Vec3
	TexCoord(fv FaceVertex) Vec2

	SetTangent(fv FaceVertex, tangentSpace TangentSpace, ok bool)
}

type TangentSpace struct {
	Tangent   Vec3
	BiTangent Vec3
	MagS      float32
	MagT      float32

	IsOrientationPreserving bool
}

func (t *TangentSpace) EncodedTangent() Vec4 {
	var sign float32 = 1
	if !t.IsOrientationPreserving {
		sign = -1
	}

	return Vec4{t.Tangent[0], t.Tangent[1], t.Tangent[2], sign}
}

func defaultTangentSpace() TangentSpace {
	return TangentSpace{
		Tangent:   Vec3{1, 0, 0},
		BiTangent: Vec3{0, 1, 0},
		MagS:      1,
		MagT:      1,
	}
}
