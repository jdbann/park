package main

import (
	"log"
	"sync"
	"time"

	"github.com/gogpu/gogpu"
	"github.com/jdbann/park/resource"
	"github.com/mlange-42/ark-tools/app"
	"github.com/mlange-42/ark/ecs"
)

func main() {
	game := app.New()

	timerRes := ecs.NewResource[resource.Timer](game.World)
	timerRes.Add(&resource.Timer{})

	game.AddSystem(&FixedTermination{TerminateAfter: 5 * time.Second})

	app := gogpu.NewApp(gogpu.DefaultConfig())

	var once sync.Once

	app.OnUpdate(func(f float64) {
		once.Do(game.Initialize)

		timer := timerRes.Get()
		timer.Tick(time.Duration(f * float64(time.Second)))

		if ok := game.Update(); !ok {
			app.Quit()
		}
	})

	app.OnDraw(func(dc *gogpu.Context) {
		game.UpdateUI()
	})

	app.OnClose(func() {
		game.Finalize()
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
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
