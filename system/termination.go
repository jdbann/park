package system

import (
	"time"

	"github.com/jdbann/park/resource"
	"github.com/mlange-42/ark/ecs"
)

type FixedTermination struct {
	TerminateAfter time.Duration

	timerRes ecs.Resource[resource.Timer]
	termRes  ecs.Resource[resource.Termination]
}

func (s *FixedTermination) Initialize(w *ecs.World) {
	s.timerRes = ecs.NewResource[resource.Timer](w)
	s.termRes = ecs.NewResource[resource.Termination](w)
}

func (s *FixedTermination) Update(_ *ecs.World) {
	timer := s.timerRes.Get()

	if timer.Elapsed >= s.TerminateAfter {
		term := s.termRes.Get()
		term.Terminate = true
	}
}

func (s *FixedTermination) Finalize(_ *ecs.World) {}
