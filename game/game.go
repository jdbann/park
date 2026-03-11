package game

import (
	"time"

	"github.com/gogpu/gogpu"
	"github.com/jdbann/park/resource"
	"github.com/jdbann/park/system"
	"github.com/mlange-42/ark-tools/app"
	"github.com/mlange-42/ark/ecs"
)

type Game struct {
	*app.App

	// Resources
	drawContextRes ecs.Resource[resource.DrawContext]
	timerRes       ecs.Resource[resource.Timer]
}

func New() *Game {
	return &Game{
		App: app.New(),
	}
}

func (g *Game) Initialize(deviceProvider gogpu.DeviceProvider) {
	// Setup resources that are populated via calls to *Game
	g.drawContextRes = ecs.NewResource[resource.DrawContext](g.World)
	g.timerRes = ecs.NewResource[resource.Timer](g.World)
	g.timerRes.Add(&resource.Timer{})

	g.AddSystem(&system.FixedTermination{TerminateAfter: 5 * time.Second})

	g.AddUISystem(system.NewRenderSystem(deviceProvider))

	g.App.Initialize()
}

func (g *Game) Tick(f float64) {
	g.timerRes.Get().Tick(time.Duration(f * float64(time.Second)))
}

func (g *Game) Draw(dc *gogpu.Context) {
	g.drawContextRes.Get().DrawContext = dc

	g.UpdateUI()
}
