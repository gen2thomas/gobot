package ssd1306

// register addresses for the ssd1306
//
//nolint:unused // TODO
const (
	// default values
	ssd1306Width        = 128
	ssd1306Height       = 64
	ssd1306ExternalVCC  = false
	ssd1306SetStartLine = 0x40
	// fundamental commands, refer to table 9-1.1 of the data sheet
	ssd1306SetContrast          = 0x81
	ssd1306DisplayOnResumeToRAM = 0xA4
	ssd1306SetDisplayNormal     = 0xA6
	ssd1306SetDisplayInverse    = 0xA7
	ssd1306SetDisplayOff        = 0xAE
	ssd1306SetDisplayOn         = 0xAF
	// scrolling commands, refer to table 9-1.2 of the data sheet, not used yet
	// addressing settings commands, refer to table 9-1.3 of the data sheet
	ssd1306SetMemoryAddressingMode = 0x20
	ssd1306ColumnAddr              = 0x21
	ssd1306PageAddr                = 0x22
	// hardware configuration commands, refer to table 9-1.4 of the data sheet
	ssd1306SetSegmentRemap0  = 0xA0
	ssd1306SetMultiplexRatio = 0xA8
	ssd1306ComScanInc        = 0xC0
	ssd1306SetDisplayOffset  = 0xD3
	ssd1306SetComPins        = 0xDA
	// timing and driving scheme commands, refer to table 9-1.5 of the data sheet
	ssd1306SetDisplayClock      = 0xD5
	ssd1306SetPrechargePeriod   = 0xD9
	ssd1306SetVComDeselectLevel = 0xDB
	// charge pump command
	ssd1306ChargePumpSetting = 0x8D
)

// SSD1306Common is a Gobot Driver for a SSD1306 Display
//
//nolint:unused // TODO
type SSD1306Common struct {
	displayWidth  byte
	displayHeight byte
	pageSize      byte
	externalVCC   bool
	buffer        *DisplayBuffer
	sendCommand   func(byte) error
}

func NewSSD1306Common(sendCommand func(byte) error) *SSD1306Common {
	return &SSD1306Common{sendCommand: sendCommand}
}

// On turns on the display.
func (d *SSD1306Common) On() error {
	return d.sendCommand(ssd1306SetDisplayOn)
}

// Off turns off the display.
func (d *SSD1306Common) Off() error {
	return d.sendCommand(ssd1306SetDisplayOff)
}

// Clear clears the display buffer.
func (d *SSD1306Common) Clear() {
	d.buffer.Clear()
}

// Set sets a pixel in the display buffer.
func (d *SSD1306Common) Set(x, y, c int) {
	d.buffer.SetPixel(x, y, c)
}
