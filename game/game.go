package game

import (
	"time"

	"github.com/jdbann/park/resource"
	"github.com/mlange-42/ark-tools/app"
	"github.com/mlange-42/ark/ecs"
)

type Game struct {
	app.App

	// Resources
	timerRes ecs.Resource[resource.Timer]
}

func New() *Game {
	return &Game{
		App: *app.New(),
	}
}

func (g *Game) Initialize() {
	g.timerRes = ecs.NewResource[resource.Timer](g.World)
	g.timerRes.Add(&resource.Timer{})

	g.AddSystem(&FixedTermination{TerminateAfter: 5 * time.Second})

	g.App.Initialize()
}

func (g *Game) Tick(f float64) {
	g.timerRes.Get().Tick(time.Duration(f * float64(time.Second)))
}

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
