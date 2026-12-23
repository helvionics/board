package board

import (
	"unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/mcu/espressif/esp32"
)

// Display geometry for the onboard 4.0" ST7701S RGB565 panel.
const (
	DisplayWidth  = 480
	DisplayHeight = 480

	TouchI2CAddr = 0x5D
)

// DSI is the board-owned LCD_CAM / GDMA video streamer instance.
var DSI = &esp32.DSI{}

// Two full 480x480 RGB565BE framebuffers (450 KB each) owned by the board in Octal PSRAM.
//
//go:section .psram
var displayFB [2][DisplayWidth * DisplayHeight]uint16

// DisplayFramebuffer returns RGB565BE pixel buffer index (0 or 1) in PSRAM.
func DisplayFramebuffer(index int) []uint16 {
	return displayFB[index&1][:]
}

// DisplayFramebufferBytes returns the raw byte view of framebuffer index (0 or 1).
func DisplayFramebufferBytes(index int) []byte {
	buf := &displayFB[index&1]
	return unsafe.Slice((*byte)(unsafe.Pointer(&buf[0])), len(buf)*2)
}

// InitDisplayVideo configures the ESP32-S3 LCD_CAM / GDMA video peripheral
// with the board's RGB565 lane routing and panel timings.
func InitDisplayVideo() error {
	return DSI.InitVideo(DisplayLaneConfig(), DisplayTimings())
}

// DisplaySPIPins configures the ST7701S 3-wire SPI control and backlight pins
// as outputs and returns them as hal.OutputPin for use with drivers/st7701s.
func DisplaySPIPins() (cs, sck, sda, bl hal.OutputPin) {
	LCD_CS_PIN.Configure(esp32.PinConfig{Mode: esp32.PinOutput})
	LCD_SCK_PIN.Configure(esp32.PinConfig{Mode: esp32.PinOutput})
	LCD_SDA_PIN.Configure(esp32.PinConfig{Mode: esp32.PinOutput})
	LCD_BACKLIGHT.Configure(esp32.PinConfig{Mode: esp32.PinOutput})
	return LCD_CS_PIN, LCD_SCK_PIN, LCD_SDA_PIN, LCD_BACKLIGHT
}

// InitBacklight configures the LCD backlight pin and turns it on.
func InitBacklight() {
	LCD_BACKLIGHT.Configure(esp32.PinConfig{Mode: esp32.PinOutput})
	LCD_BACKLIGHT.High()
}

// SetBacklight turns the LCD backlight on or off.
func SetBacklight(on bool) { LCD_BACKLIGHT.Set(on) }

// DisplayLaneConfig returns the RGB565 parallel pin routing for the ST7701S panel.
func DisplayLaneConfig() esp32.LaneConfig {
	return esp32.LaneConfig{
		PixelFormat: esp32.PixelFormatRGB565,
		Pins: esp32.RGBPinConfig{
			DE:    LCD_DE_PIN,
			VSYNC: LCD_VSYNC_PIN,
			HSYNC: LCD_HSYNC_PIN,
			PCLK:  LCD_PCLK_PIN,
			Data: [24]esp32.Pin{
				esp32.GPIO46, esp32.GPIO9, esp32.GPIO10, esp32.GPIO11,
				esp32.GPIO12, esp32.GPIO13, esp32.GPIO14, esp32.GPIO0,
				esp32.GPIO4, esp32.GPIO5, esp32.GPIO6, esp32.GPIO7,
				esp32.GPIO15, esp32.GPIO8, esp32.GPIO20, esp32.GPIO3,
				esp32.NoPin, esp32.NoPin, esp32.NoPin, esp32.NoPin,
				esp32.NoPin, esp32.NoPin, esp32.NoPin, esp32.NoPin,
			},
		},
	}
}

// DisplayTimings returns the default RGB video timings for the 480x480 ST7701S panel.
func DisplayTimings() esp32.VideoTimings {
	return esp32.VideoTimings{
		PCLK:        10_000_000,
		HActive:     DisplayWidth,
		HFrontPorch: 10,
		HSyncWidth:  8,
		HBackPorch:  50,
		VActive:     DisplayHeight,
		VFrontPorch: 10,
		VSyncWidth:  8,
		VBackPorch:  20,
	}
}
