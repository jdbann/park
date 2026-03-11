package render

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/gogpu/gputypes"
	"github.com/gogpu/wgpu/hal"
)

type Pipeline struct {
	shaderModule   hal.ShaderModule
	vertexBuffer   hal.Buffer
	renderPipeline hal.RenderPipeline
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
		Label: "default pipeline",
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
	passEncoder.SetVertexBuffer(0, p.vertexBuffer, 0)
	passEncoder.Draw(3, 1, 0, 0)
}

func (p *Pipeline) Close() {
	p.renderPipeline.Destroy()
	p.vertexBuffer.Destroy()
	p.renderPipeline.Destroy()
}

const ShaderWGSL = `struct VertexOut {
  @builtin(position) position : vec4f,
  @location(0) color : vec4f
}

@vertex
fn vertex_main(@location(0) position: vec4f,
               @location(1) color: vec4f) -> VertexOut
{
  var output : VertexOut;
  output.position = position;
  output.color = color;
  return output;
}

@fragment
fn fragment_main(fragData: VertexOut) -> @location(0) vec4f
{
  return fragData.color;
}
`
