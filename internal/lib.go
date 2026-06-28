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
