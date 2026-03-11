package component

import "github.com/gogpu/gogpu/gmath"

type CameraProjection struct {
	fov    float32
	aspect float32
	near   float32
	far    float32
}

func NewCameraProjection(fov, near, far float32) *CameraProjection {
	return &CameraProjection{
		fov:    fov,
		aspect: 800 / 600,
		near:   near,
		far:    far,
	}
}

func (c *CameraProjection) ToMat4() gmath.Mat4 {
	return gmath.Perspective(c.fov, c.aspect, c.near, c.far)
}
