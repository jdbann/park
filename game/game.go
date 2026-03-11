package game

import (
	"math"
	"sync"
	"time"

	"github.com/gogpu/gogpu"
	"github.com/gogpu/gogpu/gmath"
	"github.com/jdbann/park/component"
	"github.com/jdbann/park/resource"
	"github.com/jdbann/park/system"
	"github.com/jdbann/park/system/render"
	"github.com/mlange-42/ark-tools/app"
	"github.com/mlange-42/ark/ecs"
)

type Game struct {
	*app.App

	gpuapp *gogpu.App

	once        sync.Once
	initialized bool

	// Resources
	drawContextRes ecs.Resource[resource.DrawContext]
	timerRes       ecs.Resource[resource.Timer]
}

func New(gpuapp *gogpu.App) *Game {
	return &Game{
		App: app.New(),

		gpuapp: gpuapp,
	}
}

func (g *Game) Tick(f float64) {
	if !g.initialize() {
		return
	}

	g.timerRes.Get().Tick(time.Duration(f * float64(time.Second)))

	if stillRunning := g.Update(); !stillRunning {
		g.gpuapp.Quit()
	}
}

func (g *Game) Draw(dc *gogpu.Context) {
	if !g.initialize() {
		return
	}

	g.drawContextRes.Get().DrawContext = dc

	g.UpdateUI()
}

func (g *Game) initialize() bool {
	if g.initialized {
		return true
	}

	if g.gpuapp.DeviceProvider() == nil || g.gpuapp.DeviceProvider().Device() == nil {
		return false
	}

	g.once.Do(func() {
		g.setupWorld()
		g.App.Initialize()
		g.initialized = true
	})

	return g.initialized
}

func (g *Game) setupWorld() {
	// Setup resources that are populated via calls to *Game
	g.drawContextRes = ecs.NewResource[resource.DrawContext](g.World)
	g.timerRes = ecs.NewResource[resource.Timer](g.World)
	g.timerRes.Add(&resource.Timer{})

	cameraMapper := ecs.NewMap2[component.CameraProjection, component.Transform](g.World)
	cameraMapper.NewEntity(
		component.NewCameraProjection(math.Pi/2, 1, 1000),
		component.TransformLookingAt(gmath.NewVec3(0.0, 10.0, -10.0), gmath.Zero3(), gmath.UnitY()),
	)

	// Add systems
	g.AddSystem(&system.FixedTermination{TerminateAfter: 5 * time.Second})
	g.AddSystem(&system.CameraSystem{})

	// Add UI systems
	g.AddUISystem(render.NewRenderSystem(g.gpuapp.DeviceProvider()))
}
