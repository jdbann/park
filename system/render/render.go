package render

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"fmt"
	"log"

	"github.com/gogpu/gogpu"
	"github.com/gogpu/gputypes"
	"github.com/gogpu/wgpu/hal"
	"github.com/jdbann/park/resource"
	"github.com/mlange-42/ark-tools/app"
	"github.com/mlange-42/ark/ecs"
)

type GPUHandles struct {
	Device        hal.Device
	Queue         hal.Queue
	SurfaceFormat gputypes.TextureFormat
}

type RenderSystem struct {
	// External resources
	drawContextRes ecs.Resource[resource.DrawContext]
	clearColorRes  ecs.Resource[resource.ClearColor]

	// Internal render system resources
	cameraHandlesRes ecs.Resource[CameraHandles]

	device        hal.Device
	queue         hal.Queue
	surfaceFormat gputypes.TextureFormat

	subsystems []app.UISystem

	shaderModule   hal.ShaderModule
	vertexBuffer   hal.Buffer
	pipelineLayout hal.PipelineLayout
	renderPipeline hal.RenderPipeline
}

func NewRenderSystem(dp gogpu.DeviceProvider) *RenderSystem {
	return &RenderSystem{
		device:        dp.Device(),
		queue:         dp.Queue(),
		surfaceFormat: dp.SurfaceFormat(),

		subsystems: []app.UISystem{
			&CameraSystem{},
		},
	}
}

func (s *RenderSystem) InitializeUI(w *ecs.World) {
	gpuHandlesRes := ecs.NewResource[GPUHandles](w)
	gpuHandlesRes.Add(&GPUHandles{
		Device:        s.device,
		Queue:         s.queue,
		SurfaceFormat: s.surfaceFormat,
	})

	for _, s := range s.subsystems {
		s.InitializeUI(w)
	}

	// Setup draw context resource
	s.drawContextRes = s.drawContextRes.New(w)
	if !s.drawContextRes.Has() {
		s.drawContextRes.Add(&resource.DrawContext{})
	}

	// Setup clear color resource
	s.clearColorRes = s.clearColorRes.New(w)
	if !s.clearColorRes.Has() {
		s.clearColorRes.Add(&resource.ClearColor{Color: gputypes.NewColorRGB(0.1, 0.1, 0.1)})
	}

	// Setup internal render system resources
	s.cameraHandlesRes = s.cameraHandlesRes.New(w)

	// Initialize render pipeline
	var err error

	s.shaderModule, err = s.device.CreateShaderModule(&hal.ShaderModuleDescriptor{
		Label: "default shader",
		Source: hal.ShaderSource{
			WGSL: ShaderWGSL,
		},
	})
	if err != nil {
		log.Fatal(fmt.Errorf("creating shader module: %w", err))
	}

	vertices := []float32{
		0.0, 0.6, 0, 1, 1, 0, 0, 1,
		-0.5, -0.6, 0, 1, 0, 1, 0, 1,
		0.5, -0.6, 0, 1, 0, 0, 1, 1,
	}

	var verticesBytes bytes.Buffer
	binary.Write(&verticesBytes, binary.LittleEndian, vertices)

	s.vertexBuffer, err = s.device.CreateBuffer(&hal.BufferDescriptor{
		Label: "vertices",
		Size:  uint64(verticesBytes.Len()),
		Usage: gputypes.BufferUsageVertex | gputypes.BufferUsageCopyDst,
	})
	if err != nil {
		log.Fatal(fmt.Errorf("creating vertex buffer: %w", err))
	}

	if err := s.queue.WriteBuffer(s.vertexBuffer, 0, verticesBytes.Bytes()); err != nil {
		log.Fatal(fmt.Errorf("writing to vertex buffer: %w", err))
	}

	s.pipelineLayout, err = s.device.CreatePipelineLayout(&hal.PipelineLayoutDescriptor{
		Label: "default pipeline layout",
		BindGroupLayouts: []hal.BindGroupLayout{
			s.cameraHandlesRes.Get().BindGroupLayout,
		},
	})
	if err != nil {
		log.Fatal(fmt.Errorf("creating pipeline layout: %w", err))
	}

	layout := gputypes.VertexBufferLayout{
		ArrayStride: 4*4 + 4*4,
		StepMode:    gputypes.VertexStepModeVertex,
		Attributes: []gputypes.VertexAttribute{
			// Position
			{
				Format:         gputypes.VertexFormatFloat32x4,
				Offset:         0,
				ShaderLocation: 0,
			},
			// Color
			{
				Format:         gputypes.VertexFormatFloat32x4,
				Offset:         16,
				ShaderLocation: 1,
			},
		},
	}

	pipelineDescriptor := hal.RenderPipelineDescriptor{
		Label:  "default pipeline",
		Layout: s.pipelineLayout,
		Vertex: hal.VertexState{
			Module:     s.shaderModule,
			EntryPoint: "vertex_main",
			Buffers:    []gputypes.VertexBufferLayout{layout},
		},
		Fragment: &hal.FragmentState{
			Module:     s.shaderModule,
			EntryPoint: "fragment_main",
			Targets: []gputypes.ColorTargetState{{
				Format:    s.surfaceFormat,
				Blend:     nil,
				WriteMask: gputypes.ColorWriteMaskAll,
			}},
		},
		Primitive: gputypes.DefaultPrimitiveState(),
	}

	s.renderPipeline, err = s.device.CreateRenderPipeline(&pipelineDescriptor)
	if err != nil {
		log.Fatal(fmt.Errorf("creating render pipeline: %w", err))
	}
}

func (s *RenderSystem) UpdateUI(w *ecs.World) {
	for _, s := range s.subsystems {
		s.UpdateUI(w)
	}
}

func (s *RenderSystem) PostUpdateUI(w *ecs.World) {
	for _, s := range s.subsystems {
		s.PostUpdateUI(w)
	}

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

	passEncoder.SetPipeline(s.renderPipeline)

	cameraBindGroup := s.cameraHandlesRes.Get().BindGroup
	passEncoder.SetBindGroup(0, cameraBindGroup, nil)

	passEncoder.SetVertexBuffer(0, s.vertexBuffer, 0)
	passEncoder.Draw(3, 1, 0, 0)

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
	for _, s := range s.subsystems {
		s.FinalizeUI(w)
	}

	s.renderPipeline.Destroy()
	s.pipelineLayout.Destroy()
	s.vertexBuffer.Destroy()
	s.renderPipeline.Destroy()
}

//go:embed shader.wgsl
var ShaderWGSL string
