package internal

type (
	Face       uint32
	Vertex     uint32
	FaceVertex uint32
)

func NewFaceVertex(face Face, vertex Vertex) FaceVertex {
	if vertex >= 4 {
		panic("invalid vertex")
	}
	return FaceVertex(uint32(face<<2) | uint32(vertex&0x3))
}

func (f FaceVertex) Face() Face {
	return Face(f >> 2)
}

func (f FaceVertex) Vertex() Vertex {
	return Vertex(f & 0x3)
}
