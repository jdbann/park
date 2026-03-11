package component

import "github.com/gogpu/gogpu/gmath"

type Transform struct {
	matrix gmath.Mat4
}

func TransformLookingAt(eye, target, up gmath.Vec3) *Transform {
	return &Transform{
		matrix: gmath.LookAt(eye, target, up),
	}
}

func (t *Transform) RotateY(radians float32) {
	t.matrix = gmath.RotationZ(radians).Mul(t.matrix)
}

func (c Transform) ToMat4() gmath.Mat4 {
	return c.matrix
}
