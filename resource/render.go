package resource

import (
	"github.com/gogpu/gogpu"
	"github.com/gogpu/gputypes"
)

type ClearColor struct {
	Color gputypes.Color
}

type DrawContext struct {
	DrawContext *gogpu.Context
}
