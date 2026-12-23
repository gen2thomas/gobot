package ssd1306

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDisplayBuffer(t *testing.T) {
	const (
		width  = 128
		height = 64
		size   = 1024 // (width*height) / 8
	)

	display := NewDisplayBuffer(width, height, 8)

	require.Equal(t, size, display.Size())
	require.Len(t, display.buffer, size)

	assert.Equal(t, byte(0), display.buffer[0])
	assert.Equal(t, byte(0), display.buffer[1])

	display.SetPixel(0, 0, 1)
	display.SetPixel(1, 0, 1)
	display.SetPixel(2, 0, 1)
	display.SetPixel(0, 1, 1)
	assert.Equal(t, byte(3), display.buffer[0])
	assert.Equal(t, byte(1), display.buffer[1])

	display.SetPixel(0, 1, 0)
	assert.Equal(t, byte(1), display.buffer[0])
	assert.Equal(t, byte(1), display.buffer[1])
}
