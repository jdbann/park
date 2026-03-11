package system

import (
	"math"

	"github.com/gogpu/gogpu/gmath"
	"github.com/jdbann/park/component"
	"github.com/jdbann/park/resource"
	"github.com/mlange-42/ark/ecs"
)

type CameraSystem struct {
	timerRes ecs.Resource[resource.Timer]

	cameraFilter *ecs.Filter1[component.Transform]
}

func (s *CameraSystem) Initialize(w *ecs.World) {
	s.timerRes = ecs.NewResource[resource.Timer](w)

	s.cameraFilter = s.cameraFilter.New(w).With(ecs.C[component.CameraProjection]())
}

func (s *CameraSystem) Update(w *ecs.World) {
	timer := s.timerRes.Get()

	query := s.cameraFilter.Query()

	for query.Next() {
		transform := query.Get()

		pos := gmath.RotationY(float32(math.Pi * timer.Elapsed.Seconds())).MulVec3(gmath.NewVec3(0.0, 2.0, -2.0))
		newTransform := component.TransformLookingAt(pos, gmath.Zero3(), gmath.UnitY())
		*transform = *newTransform
	}
}

func (s *CameraSystem) Finalize(w *ecs.World) {}
