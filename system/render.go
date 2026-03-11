package system

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"fmt"
	"log"
	"math"

	"github.com/gogpu/gogpu"
	"github.com/gogpu/gogpu/gmath"
	"github.com/gogpu/gputypes"
	"github.com/gogpu/wgpu/hal"
	"github.com/jdbann/park/resource"
	"github.com/mlange-42/ark/ecs"
)

type RenderSystem struct {
	drawContextRes ecs.Resource[resource.DrawContext]
	clearColorRes  ecs.Resource[resource.ClearColor]

	device        hal.Device
	queue         hal.Queue
	surfaceFormat gputypes.TextureFormat

	shaderModule    hal.ShaderModule
	vertexBuffer    hal.Buffer
	uniformBuffer   hal.Buffer
	bindGroup       hal.BindGroup
	bindGroupLayout hal.BindGroupLayout
	pipelineLayout  hal.PipelineLayout
	renderPipeline  hal.RenderPipeline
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

	eye := gmath.NewVec3(0.0, 10.0, -10.0)
	target := gmath.Zero3()
	viewMatrix := gmath.LookAt(eye, target, gmath.UnitY())

	fovy := float32(math.Pi * 0.5)
	aspect := float32(800 / 600)
	projectionMatrix := gmath.Perspective(fovy, aspect, 1, 2000)

	uniforms := projectionMatrix.Mul(viewMatrix)

	var uniformsBytes bytes.Buffer
	binary.Write(&uniformsBytes, binary.LittleEndian, uniforms)

	s.uniformBuffer, err = s.device.CreateBuffer(&hal.BufferDescriptor{
		Label: "uniforms",
		Size:  64,
		Usage: gputypes.BufferUsageUniform | gputypes.BufferUsageCopyDst,
	})
	if err != nil {
		log.Fatal(fmt.Errorf("writing to uniform buffer: %w", err))
	}

	if err := s.queue.WriteBuffer(s.uniformBuffer, 0, uniformsBytes.Bytes()); err != nil {
		log.Fatal(fmt.Errorf("writing to uniform buffer: %w", err))
	}

	s.bindGroupLayout, err = s.device.CreateBindGroupLayout(&hal.BindGroupLayoutDescriptor{
		Label: "default bind group layout",
		Entries: []gputypes.BindGroupLayoutEntry{
			{
				Binding:    1,
				Visibility: gputypes.ShaderStageVertex,
				Buffer: &gputypes.BufferBindingLayout{
					Type:             gputypes.BufferBindingTypeUniform,
					HasDynamicOffset: false,
					MinBindingSize:   64,
				},
			},
		},
	})
	if err != nil {
		log.Fatal(fmt.Errorf("creating bind group layout: %w", err))
	}

	s.bindGroup, err = s.device.CreateBindGroup(&hal.BindGroupDescriptor{
		Label:  "default bind group",
		Layout: s.bindGroupLayout,
		Entries: []gputypes.BindGroupEntry{
			{
				Binding: 1,
				Resource: gputypes.BufferBinding{
					Buffer: s.uniformBuffer.NativeHandle(),
					Offset: 0,
					Size:   64,
				},
			},
		},
	})
	if err != nil {
		log.Fatal(fmt.Errorf("creating bind group: %w", err))
	}

	s.pipelineLayout, err = s.device.CreatePipelineLayout(&hal.PipelineLayoutDescriptor{
		Label: "default pipeline layout",
		BindGroupLayouts: []hal.BindGroupLayout{
			s.bindGroupLayout,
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

	passEncoder.SetPipeline(s.renderPipeline)
	passEncoder.SetBindGroup(0, s.bindGroup, nil)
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
	s.renderPipeline.Destroy()
	s.pipelineLayout.Destroy()
	s.bindGroupLayout.Destroy()
	s.bindGroup.Destroy()
	s.uniformBuffer.Destroy()
	s.vertexBuffer.Destroy()
	s.renderPipeline.Destroy()
}

//go:embed shader.wgsl
var ShaderWGSL string
