package mikktspace

import "github.com/oliverbestmann/mikktspace-go/internal"

type Face = internal.Face
type Vertex = internal.Vertex
type FaceVertex = internal.FaceVertex

type Vec2 = internal.Vec2
type Vec3 = internal.Vec3
type Vec4 = internal.Vec4

type TangentSpace = internal.TangentSpace

type Geometry = internal.Geometry

// GenerateTangents generates tangent spaces for the provided geometry with the
// grouping threshold disabled.
func GenerateTangents(ctx Geometry) {
	internal.GenerateTangents(ctx)
}

// GenerateTangentsWithThreshold generates tangent spaces for the provided
// geometry using a linear threshold for vertex grouping.
func GenerateTangentsWithThreshold(ctx Geometry, threshold float32) {
	internal.GenerateTangentsWithThreshold(ctx, threshold)
}
