package render

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"

	"github.com/gogpu/gputypes"
	"github.com/gogpu/wgpu/hal"
	"github.com/jdbann/park/component"
	"github.com/mlange-42/ark/ecs"
)

type CameraHandles struct {
	UniformBuffer   hal.Buffer
	BindGroup       hal.BindGroup
	BindGroupLayout hal.BindGroupLayout
}

type CameraSystem struct {
	gpuHandlesRes ecs.Resource[GPUHandles]
	handlesRes    ecs.Resource[CameraHandles]

	filter *ecs.Filter2[component.CameraProjection, component.Transform]
}

func (s *CameraSystem) InitializeUI(w *ecs.World) {
	s.gpuHandlesRes = s.gpuHandlesRes.New(w)
	s.handlesRes = s.handlesRes.New(w)

	s.filter = s.filter.New(w)

	device := s.gpuHandlesRes.Get().Device

	uniformBuffer, err := device.CreateBuffer(&hal.BufferDescriptor{
		Label: "uniforms",
		Size:  64,
		Usage: gputypes.BufferUsageUniform | gputypes.BufferUsageCopyDst,
	})
	if err != nil {
		log.Fatal(fmt.Errorf("writing to uniform buffer: %w", err))
	}

	bindGroupLayout, err := device.CreateBindGroupLayout(&hal.BindGroupLayoutDescriptor{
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

	bindGroup, err := device.CreateBindGroup(&hal.BindGroupDescriptor{
		Label:  "default bind group",
		Layout: bindGroupLayout,
		Entries: []gputypes.BindGroupEntry{
			{
				Binding: 1,
				Resource: gputypes.BufferBinding{
					Buffer: uniformBuffer.NativeHandle(),
					Offset: 0,
					Size:   64,
				},
			},
		},
	})
	if err != nil {
		log.Fatal(fmt.Errorf("creating bind group: %w", err))
	}

	s.handlesRes.Add(&CameraHandles{
		UniformBuffer:   uniformBuffer,
		BindGroup:       bindGroup,
		BindGroupLayout: bindGroupLayout,
	})
}

func (s *CameraSystem) UpdateUI(w *ecs.World) {}

func (s *CameraSystem) PostUpdateUI(w *ecs.World) {
	queue := s.gpuHandlesRes.Get().Queue
	uniformBuffer := s.handlesRes.Get().UniformBuffer

	query := s.filter.Query()

	if !query.Next() {
		log.Fatal("no camera entity")
	}
	projection, transform := query.Get()
	query.Close()

	uniforms := projection.ToMat4().Mul(transform.ToMat4())

	var uniformsBytes bytes.Buffer
	binary.Write(&uniformsBytes, binary.LittleEndian, uniforms)

	if err := queue.WriteBuffer(uniformBuffer, 0, uniformsBytes.Bytes()); err != nil {
		log.Fatal(fmt.Errorf("writing to uniform buffer: %w", err))
	}
}

func (s *CameraSystem) FinalizeUI(w *ecs.World) {
	handles := s.handlesRes.Get()

	handles.BindGroup.Destroy()
	handles.BindGroupLayout.Destroy()
	handles.UniformBuffer.Destroy()
}
