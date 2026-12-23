package ssd1306

// DisplayBuffer represents the display buffer intermediate memory.
type DisplayBuffer struct {
	width    byte
	height   byte
	pageSize byte
	buffer   []byte
}

// NewDisplayBuffer creates a new DisplayBuffer.
func NewDisplayBuffer(width, height, pageSize byte) *DisplayBuffer {
	d := &DisplayBuffer{
		width:    width,
		height:   height,
		pageSize: pageSize,
	}
	d.buffer = make([]byte, d.Size())
	return d
}

func (d *DisplayBuffer) Width() byte {
	return d.width
}

func (d *DisplayBuffer) Height() byte {
	return d.height
}

// Size returns the memory size of the display buffer.
func (d *DisplayBuffer) Size() int {
	return int(d.width) * int(d.height) / int(d.pageSize)
}

// Clear the contents of the display buffer.
func (d *DisplayBuffer) Clear() {
	d.buffer = make([]byte, d.Size())
}

// SetPixel sets the x, y pixel with c color.
func (d *DisplayBuffer) SetPixel(x, y, c int) {
	idx := x + (y/int(d.pageSize))*int(d.width)
	bit := uint(y) % uint(d.pageSize) //nolint:gosec // TODO: fix later
	if c == 0 {
		d.buffer[idx] &= ^(1 << bit)
	} else {
		d.buffer[idx] |= (1 << bit)
	}
}

// Set sets the display buffer with the given buffer.
func (d *DisplayBuffer) Set(buf []byte) {
	d.buffer = buf
}

// Buffer gets the display buffer.
func (d *DisplayBuffer) Buffer() []byte {
	return d.buffer
}
