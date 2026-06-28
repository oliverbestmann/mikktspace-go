package internal

import (
	"math"
)

type Key [8]uint32

func WeldVertices(ctx Geometry, vertices []FaceVertex) {
	seen := make(map[Key]FaceVertex, len(vertices))

	for idx, fv := range vertices {
		position := ctx.Position(fv)
		normal := ctx.Normal(fv)
		texCoord := ctx.TexCoord(fv)

		key := Key{
			math.Float32bits(position[0]),
			math.Float32bits(position[1]),
			math.Float32bits(position[2]),
			math.Float32bits(normal[0]),
			math.Float32bits(normal[1]),
			math.Float32bits(normal[2]),
			math.Float32bits(texCoord[0]),
			math.Float32bits(texCoord[1]),
		}

		if existing, ok := seen[key]; ok {
			vertices[idx] = existing
		} else {
			seen[key] = fv
		}
	}
}
