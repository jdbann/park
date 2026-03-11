package system

import (
	"log"

	"github.com/gogpu/gogpu"
	"github.com/gogpu/gputypes"
	"github.com/gogpu/wgpu/hal"
	"github.com/jdbann/park/render"
	"github.com/jdbann/park/resource"
	"github.com/mlange-42/ark/ecs"
)

type RenderSystem struct {
	drawContextRes ecs.Resource[resource.DrawContext]
	clearColorRes  ecs.Resource[resource.ClearColor]

	device        hal.Device
	queue         hal.Queue
	surfaceFormat gputypes.TextureFormat

	pipeline *render.Pipeline
}

func NewRenderSystem(dp gogpu.DeviceProvider) *RenderSystem {
	return &RenderSystem{
		device:        dp.Device(),
		queue:         dp.Queue(),
		surfaceFormat: dp.SurfaceFormat(),
	}
}

func (s *RenderSystem) InitializeUI(w *ecs.World) {
	// Setup draw context resource
	s.drawContextRes = ecs.NewResource[resource.DrawContext](w)
	if !s.drawContextRes.Has() {
		s.drawContextRes.Add(&resource.DrawContext{})
	}

	// Setup clear color resource
	s.clearColorRes = ecs.NewResource[resource.ClearColor](w)
	if !s.clearColorRes.Has() {
		s.clearColorRes.Add(&resource.ClearColor{Color: gputypes.NewColorRGB(0.1, 0.1, 0.1)})
	}

	// Initialize render pipeline
	var err error
	s.pipeline, err = render.NewPipeline(s.device, s.queue, s.surfaceFormat)
	if err != nil {
		log.Fatal(err)
	}
}

func (s *RenderSystem) UpdateUI(w *ecs.World) {
}

func (s *RenderSystem) PostUpdateUI(w *ecs.World) {
	dc := s.drawContextRes.Get()
	clearColor := s.clearColorRes.Get()

	commandEncoder, err := s.device.CreateCommandEncoder(nil)
	if err != nil {
		log.Fatal(err)
	}

	if err := commandEncoder.BeginEncoding("render scene"); err != nil {
		log.Fatal(err)
	}

	passEncoder := commandEncoder.BeginRenderPass(&hal.RenderPassDescriptor{
		ColorAttachments: []hal.RenderPassColorAttachment{
			{
				View:       dc.DrawContext.SurfaceView().(hal.TextureView),
				LoadOp:     gputypes.LoadOpClear,
				StoreOp:    gputypes.StoreOpStore,
				ClearValue: clearColor.Color,
			},
		},
	})

	s.pipeline.Render(passEncoder)

	passEncoder.End()

	commandBuffer, err := commandEncoder.EndEncoding()
	if err != nil {
		log.Fatal(err)
	}

	if err := s.queue.Submit([]hal.CommandBuffer{commandBuffer}, nil, 0); err != nil {
		log.Fatal(err)
	}
}

func (s *RenderSystem) FinalizeUI(w *ecs.World) {
	s.pipeline.Close()
}
