package spi

import (
	"fmt"
	"image"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/common/ssd1306"
	"gobot.io/x/gobot/v2/drivers/gpio"
)

const (
	// default values
	ssd1306DcPin        = "16" // for raspberry pi
	ssd1306RstPin       = "18" // for raspberry pi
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
	// scrolling commands, refer to table 9-1.2 of the data sheet
	ssd1306DeactivateScroll = 0x2E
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

// SSD1306Driver is a Gobot Driver for a SSD1306 Display
type SSD1306Driver struct {
	*Driver
	*ssd1306.SSD1306Common

	dcDriver      *gpio.DirectPinDriver
	rstDriver     *gpio.DirectPinDriver
	dcPin         string
	rstPin        string
	displayWidth  byte
	displayHeight byte
	pageSize      byte
	externalVCC   bool
	buffer        *ssd1306.DisplayBuffer
}

// NewSSD1306Driver creates a new SSD1306Driver.
//
// Params:
//
//	conn Connector - the Adaptor to use with this Driver
//
// Optional params:
//
//	spi.WithBusNumber(int):  bus to use with this driver
//	spi.WithChipNumber(int): chip to use with this driver
//	spi.WithMode(int):    	 mode to use with this driver
//	spi.WithBitCount(int):   number of bits to use with this driver
//	spi.WithSpeed(int64):    speed in Hz to use with this driver
//	spi.WithDisplayWidth(int): 	width of display (defaults to 128)
//	spi.WithDisplayHeight(int): height of display (defaults to 64)
//	spi.WithDCPin(string): 		gpio pin number connected to dc pin on display (defaults to "16")
//	spi.WithRstPin(string): 	gpio pin number connected to rst pin on display (defaults to "18")
//	spi.WithExternalVCC(bool): 	set to true if using external vcc (defaults to false)
func NewSSD1306Driver(a gobot.Adaptor, options ...func(Config)) *SSD1306Driver {
	// cast adaptor to spi connector since we also need the adaptor for gpio
	b, ok := a.(Connector)
	if !ok {
		panic("unable to get gobot connector for ssd1306")
	}
	d := &SSD1306Driver{
		Driver:        NewDriver(b, "SSD1306"),
		dcPin:         ssd1306DcPin,
		rstPin:        ssd1306RstPin,
		displayWidth:  ssd1306Width,
		displayHeight: ssd1306Height,
		externalVCC:   ssd1306ExternalVCC,
	}
	d.SSD1306Common = ssd1306.NewSSD1306Common(d.sendCommand)
	d.afterStart = d.initialize
	d.beforeHalt = d.shutdown

	// set options
	for _, option := range options {
		option(d)
	}

	d.dcDriver = gpio.NewDirectPinDriver(a, d.dcPin)
	d.rstDriver = gpio.NewDirectPinDriver(a, d.rstPin)
	// set page size after options are applied
	d.pageSize = d.displayHeight / 8
	// set display buffer
	d.buffer = ssd1306.NewDisplayBuffer(d.displayWidth, d.displayHeight, d.pageSize)
	// add commands
	d.AddCommand("Display", func(_ map[string]any) any {
		err := d.Display()
		return map[string]any{"err": err}
	})
	d.AddCommand("On", func(_ map[string]any) any {
		err := d.On()
		return map[string]any{"err": err}
	})
	d.AddCommand("Off", func(_ map[string]any) any {
		err := d.Off()
		return map[string]any{"err": err}
	})
	d.AddCommand("Clear", func(_ map[string]any) any {
		d.Clear()
		return map[string]any{}
	})
	//nolint:forcetypeassert // ok here
	d.AddCommand("SetContrast", func(params map[string]any) any {
		contrast := params["contrast"].(byte)
		err := d.SetContrast(contrast)
		return map[string]any{"err": err}
	})
	//nolint:forcetypeassert // ok here
	d.AddCommand("Set", func(params map[string]any) any {
		x := params["x"].(int)
		y := params["y"].(int)
		c := params["c"].(int)
		d.Set(x, y, c)
		return nil
	})
	return d
}

// WithSSD1306DCPin option sets the SSD1306Driver DC Pin option.
func WithSSD1306DCPin(val string) func(Config) {
	return func(c Config) {
		d, ok := c.(*SSD1306Driver)
		if ok {
			d.dcPin = val
		} else {
			panic("unable to set dc pin for ssd1306")
		}
	}
}

// WithSSD1306RstPin option sets the SSD1306Driver RST pin option.
func WithSSD1306RstPin(val string) func(Config) {
	return func(c Config) {
		d, ok := c.(*SSD1306Driver)
		if ok {
			d.rstPin = val
		} else {
			panic("unable to set rst pin for ssd1306")
		}
	}
}

// WithSSD1306DisplayWidth option sets the SSD1306Driver DisplayWidth option.
func WithSSD1306DisplayWidth(val int) func(Config) {
	return func(c Config) {
		d, ok := c.(*SSD1306Driver)
		if ok {
			d.displayWidth = gobot.IntToByte(val)
		} else {
			panic("unable to set display width for ssd1306")
		}
	}
}

// WithSSD1306DisplayHeight option sets the SSD1306Driver DisplayHeight option.
func WithSSD1306DisplayHeight(val int) func(Config) {
	return func(c Config) {
		d, ok := c.(*SSD1306Driver)
		if ok {
			d.displayHeight = gobot.IntToByte(val)
		} else {
			panic("unable to set display height for ssd1306")
		}
	}
}

// WithSSD1306ExternalVCC option sets the SSD1306Driver external vcc option.
func WithSSD1306ExternalVCC(val bool) func(Config) {
	return func(c Config) {
		d, ok := c.(*SSD1306Driver)
		if ok {
			d.externalVCC = val
		} else {
			panic("unable to set rst pin for ssd1306")
		}
	}
}

// Reset re-initializes the device to a clean state.
func (d *SSD1306Driver) Reset() error {
	if err := d.rstDriver.DigitalWrite(1); err != nil {
		return err
	}
	time.Sleep(10 * time.Millisecond)
	if err := d.rstDriver.DigitalWrite(0); err != nil {
		return err
	}
	time.Sleep(10 * time.Millisecond)
	if err := d.rstDriver.DigitalWrite(1); err != nil {
		return err
	}
	return nil
}

// SetBufferAndDisplay sets the display buffer with the given buffer and displays the image.
func (d *SSD1306Driver) SetBufferAndDisplay(buf []byte) error {
	d.buffer.Set(buf)
	return d.Display()
}

// SetContrast sets the display contrast (0-255).
func (d *SSD1306Driver) SetContrast(contrast byte) error {
	return d.sendCommands([]byte{ssd1306SetContrast, contrast})
}

// Display sends the memory buffer to the display.
func (d *SSD1306Driver) Display() error {
	commands := []byte{
		ssd1306ColumnAddr,
		0,
		d.displayWidth - 1,
		ssd1306PageAddr,
		0,
		d.pageSize - 1,
	}
	if err := d.sendCommands(commands); err != nil {
		return err
	}
	if err := d.dcDriver.DigitalWrite(1); err != nil {
		return err
	}
	return d.writeBlockData(0x40, d.buffer.Buffer())
}

// ShowImage takes a standard Go image and shows it on the display in monochrome.
func (d *SSD1306Driver) ShowImage(img image.Image) error {
	if img.Bounds().Dx() != int(d.displayWidth) || img.Bounds().Dy() != int(d.displayHeight) {
		return fmt.Errorf("image must match display width and height: %dx%d", d.displayWidth, d.displayHeight)
	}
	d.Clear()
	for y, w, h := 0, img.Bounds().Dx(), img.Bounds().Dy(); y < h; y++ {
		for x := range w {
			c := img.At(x, y)
			if r, g, b, _ := c.RGBA(); r > 0 || g > 0 || b > 0 {
				d.Set(x, y, 1)
			}
		}
	}
	return d.Display()
}

// sendCommands sends a command sequence to the ssd1306
func (d *SSD1306Driver) sendCommands(commands []byte) error {
	for _, c := range commands {
		if err := d.sendCommand(c); err != nil {
			return err
		}
	}

	return nil
}

// sendCommand sends a unique command
func (d *SSD1306Driver) sendCommand(b byte) error {
	if err := d.dcDriver.DigitalWrite(0); err != nil {
		return err
	}
	return d.writeByte(b)
}

// initialize configures the ssd1306 based on the options passed in when the driver was created
func (d *SSD1306Driver) initialize() error {
	if err := d.sendCommand(ssd1306SetDisplayOff); err != nil {
		return err
	}
	if err := d.sendCommand(ssd1306SetDisplayClock); err != nil {
		return err
	}
	if d.displayHeight == 16 {
		if err := d.sendCommand(0x60); err != nil {
			return err
		}
	} else {
		if err := d.sendCommand(0x80); err != nil {
			return err
		}
	}
	if err := d.sendCommand(ssd1306SetMultiplexRatio); err != nil {
		return err
	}
	if err := d.sendCommand(d.displayHeight - 1); err != nil {
		return err
	}
	if err := d.sendCommand(ssd1306SetDisplayOffset); err != nil {
		return err
	}
	if err := d.sendCommand(0x0); err != nil {
		return err
	}
	if err := d.sendCommand(ssd1306SetStartLine); err != nil {
		return err
	}
	if err := d.sendCommand(0x0); err != nil {
		return err
	}
	if err := d.sendCommand(ssd1306ChargePumpSetting); err != nil {
		return err
	}
	if d.externalVCC {
		if err := d.sendCommand(0x10); err != nil {
			return err
		}
	} else {
		if err := d.sendCommand(0x14); err != nil {
			return err
		}
	}
	if err := d.sendCommand(ssd1306SetMemoryAddressingMode); err != nil {
		return err
	}
	if err := d.sendCommand(0x00); err != nil {
		return err
	}
	if err := d.sendCommand(ssd1306SetSegmentRemap0); err != nil {
		return err
	}
	if err := d.sendCommand(0x01); err != nil {
		return err
	}
	if err := d.sendCommand(ssd1306ComScanInc); err != nil {
		return err
	}
	if err := d.sendCommand(ssd1306SetComPins); err != nil {
		return err
	}
	if d.displayHeight == 64 {
		if err := d.sendCommand(0x12); err != nil {
			return err
		}
	} else {
		if err := d.sendCommand(0x02); err != nil {
			return err
		}
	}
	if err := d.sendCommand(ssd1306SetContrast); err != nil {
		return err
	}
	if d.displayHeight == 64 {
		if d.externalVCC {
			if err := d.sendCommand(0x9F); err != nil {
				return err
			}
		} else {
			if err := d.sendCommand(0xCF); err != nil {
				return err
			}
		}
	} else {
		if err := d.sendCommand(0x8F); err != nil {
			return err
		}
	}
	if err := d.sendCommand(ssd1306SetPrechargePeriod); err != nil {
		return err
	}
	if d.externalVCC {
		if err := d.sendCommand(0x22); err != nil {
			return err
		}
	} else {
		if err := d.sendCommand(0xF1); err != nil {
			return err
		}
	}
	if err := d.sendCommand(ssd1306SetVComDeselectLevel); err != nil {
		return err
	}
	if err := d.sendCommand(0x40); err != nil {
		return err
	}
	if err := d.sendCommand(ssd1306DisplayOnResumeToRAM); err != nil {
		return err
	}
	if err := d.sendCommand(ssd1306SetDisplayNormal); err != nil {
		return err
	}
	if err := d.sendCommand(ssd1306DeactivateScroll); err != nil {
		return err
	}
	return d.sendCommand(ssd1306SetDisplayOn)
}

func (d *SSD1306Driver) shutdown() error {
	if d.connection == nil {
		// not started yet
		return nil
	}

	if err := d.Reset(); err != nil {
		return err
	}
	return d.Off()
}
