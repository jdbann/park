package render

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"fmt"
	"math"

	"github.com/gogpu/gogpu/gmath"
	"github.com/gogpu/gputypes"
	"github.com/gogpu/wgpu/hal"
)

type Pipeline struct {
	shaderModule    hal.ShaderModule
	vertexBuffer    hal.Buffer
	uniformBuffer   hal.Buffer
	bindGroup       hal.BindGroup
	bindGroupLayout hal.BindGroupLayout
	pipelineLayout  hal.PipelineLayout
	renderPipeline  hal.RenderPipeline
}

func NewPipeline(device hal.Device, queue hal.Queue, surfaceFormat gputypes.TextureFormat) (*Pipeline, error) {
	p := &Pipeline{}

	var err error

	p.shaderModule, err = device.CreateShaderModule(&hal.ShaderModuleDescriptor{
		Label: "default shader",
		Source: hal.ShaderSource{
			WGSL: ShaderWGSL,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("creating shader module: %w", err)
	}

	vertices := []float32{
		0.0, 0.6, 0, 1, 1, 0, 0, 1,
		-0.5, -0.6, 0, 1, 0, 1, 0, 1,
		0.5, -0.6, 0, 1, 0, 0, 1, 1,
	}

	var verticesBytes bytes.Buffer
	binary.Write(&verticesBytes, binary.LittleEndian, vertices)

	p.vertexBuffer, err = device.CreateBuffer(&hal.BufferDescriptor{
		Label: "vertices",
		Size:  uint64(verticesBytes.Len()),
		Usage: gputypes.BufferUsageVertex | gputypes.BufferUsageCopyDst,
	})
	if err != nil {
		return nil, fmt.Errorf("creating vertex buffer: %w", err)
	}

	if err := queue.WriteBuffer(p.vertexBuffer, 0, verticesBytes.Bytes()); err != nil {
		return nil, fmt.Errorf("writing to vertex buffer: %w", err)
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

	p.uniformBuffer, err = device.CreateBuffer(&hal.BufferDescriptor{
		Label: "uniforms",
		Size:  64,
		Usage: gputypes.BufferUsageUniform | gputypes.BufferUsageCopyDst,
	})
	if err != nil {
		return nil, fmt.Errorf("writing to uniform buffer: %w", err)
	}

	if err := queue.WriteBuffer(p.uniformBuffer, 0, uniformsBytes.Bytes()); err != nil {
		return nil, fmt.Errorf("writing to uniform buffer: %w", err)
	}

	p.bindGroupLayout, err = device.CreateBindGroupLayout(&hal.BindGroupLayoutDescriptor{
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
		return nil, fmt.Errorf("creating bind group layout: %w", err)
	}

	p.bindGroup, err = device.CreateBindGroup(&hal.BindGroupDescriptor{
		Label:  "default bind group",
		Layout: p.bindGroupLayout,
		Entries: []gputypes.BindGroupEntry{
			{
				Binding: 1,
				Resource: gputypes.BufferBinding{
					Buffer: p.uniformBuffer.NativeHandle(),
					Offset: 0,
					Size:   64,
				},
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("creating bind group: %w", err)
	}

	p.pipelineLayout, err = device.CreatePipelineLayout(&hal.PipelineLayoutDescriptor{
		Label: "default pipeline layout",
		BindGroupLayouts: []hal.BindGroupLayout{
			p.bindGroupLayout,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("creating pipeline layout: %w", err)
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
		Layout: p.pipelineLayout,
		Vertex: hal.VertexState{
			Module:     p.shaderModule,
			EntryPoint: "vertex_main",
			Buffers:    []gputypes.VertexBufferLayout{layout},
		},
		Fragment: &hal.FragmentState{
			Module:     p.shaderModule,
			EntryPoint: "fragment_main",
			Targets: []gputypes.ColorTargetState{{
				Format:    surfaceFormat,
				Blend:     nil,
				WriteMask: gputypes.ColorWriteMaskAll,
			}},
		},
		Primitive: gputypes.DefaultPrimitiveState(),
	}

	p.renderPipeline, err = device.CreateRenderPipeline(&pipelineDescriptor)
	if err != nil {
		return nil, fmt.Errorf("creating render pipeline: %w", err)
	}

	return p, nil
}

func (p *Pipeline) Render(passEncoder hal.RenderPassEncoder) {
	passEncoder.SetPipeline(p.renderPipeline)
	passEncoder.SetBindGroup(0, p.bindGroup, nil)
	passEncoder.SetVertexBuffer(0, p.vertexBuffer, 0)
	passEncoder.Draw(3, 1, 0, 0)
}

func (p *Pipeline) Close() {
	p.renderPipeline.Destroy()
	p.pipelineLayout.Destroy()
	p.bindGroupLayout.Destroy()
	p.bindGroup.Destroy()
	p.uniformBuffer.Destroy()
	p.vertexBuffer.Destroy()
	p.renderPipeline.Destroy()
}

//go:embed shader.wgsl
var ShaderWGSL string
