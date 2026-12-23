package board

import (
	"runtime/interrupt"
	"time"
	_ "unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/espressif/esp32"
	"go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

// Name is the canonical board identifier.
const Name = "guition/esp32-s3-4848s040"

// Display geometry for the onboard 4.0" ST7701S RGB565 panel.
const (
	DisplayWidth  = 480
	DisplayHeight = 480

	TouchI2CAddr = 0x5D
)

// Pin assignments for the Guition ESP32-S3-4848S040 Smart Display.
// https://devices.esphome.io/devices/guition-esp32-s3-4848s040
const (
	// Backlight control (active-high, also used as the board LED).
	LCD_BACKLIGHT = esp32.GPIO38
	LED           = LCD_BACKLIGHT

	// Onboard relays (present on 1/3-relay variants).
	RELAY1 = esp32.GPIO40
	RELAY2 = esp32.GPIO2
	RELAY3 = esp32.GPIO1

	// Boot button (shared with LCD red data line R4).
	BUTTON = esp32.GPIO0

	// Capacitive touch (GT911) I2C bus.
	SDA_PIN = esp32.GPIO19
	SCL_PIN = esp32.GPIO45

	// ST7701S 3-wire 9-bit SPI initialization bus.
	LCD_CS_PIN  = esp32.GPIO39
	LCD_SCK_PIN = esp32.GPIO48
	LCD_SDA_PIN = esp32.GPIO47

	// ST7701S 16-bit RGB565 parallel display control signals.
	LCD_DE_PIN    = esp32.GPIO18
	LCD_VSYNC_PIN = esp32.GPIO17
	LCD_HSYNC_PIN = esp32.GPIO16
	LCD_PCLK_PIN  = esp32.GPIO21

	// UART0 console routed to the onboard CH340 USB-to-UART bridge.
	UART0_TX_PIN = esp32.GPIO43
	UART0_RX_PIN = esp32.GPIO44
	UART_TX_PIN  = UART0_TX_PIN
	UART_RX_PIN  = UART0_RX_PIN
)

func InitLED() {
	LED.Configure(esp32.PinConfig{Mode: esp32.PinOutput})
	LED.Low()
}

func SetLED(on bool) { LED.Set(on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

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

const st7701sDelayFlag = 0xFF

var st7701sInitSeq = [...]byte{
	0x01, 0x00,
	0x78, st7701sDelayFlag,
	0xFF, 0x05, 0x77, 0x01, 0x00, 0x00, 0x10,
	0xC0, 0x02, 0x3B, 0x00,
	0xC1, 0x02, 0x0D, 0x02,
	0xC2, 0x02, 0x31, 0x05,
	0xCD, 0x01, 0x00,
	0xB0, 0x10, 0x00, 0x11, 0x18, 0x0E, 0x11, 0x06, 0x07, 0x08, 0x07, 0x22, 0x04, 0x12, 0x0F, 0xAA, 0x31, 0x18,
	0xB1, 0x10, 0x00, 0x11, 0x19, 0x0E, 0x12, 0x07, 0x08, 0x08, 0x08, 0x22, 0x04, 0x11, 0x11, 0xA9, 0x32, 0x18,
	0xFF, 0x05, 0x77, 0x01, 0x00, 0x00, 0x11,
	0xB0, 0x01, 0x60,
	0xB1, 0x01, 0x32,
	0xB2, 0x01, 0x07,
	0xB3, 0x01, 0x80,
	0xB5, 0x01, 0x49,
	0xB7, 0x01, 0x85,
	0xB8, 0x01, 0x21,
	0xC1, 0x01, 0x78,
	0xC2, 0x01, 0x78,
	0xE0, 0x03, 0x00, 0x1B, 0x02,
	0xE1, 0x0B, 0x08, 0xA0, 0x00, 0x00, 0x07, 0xA0, 0x00, 0x00, 0x00, 0x44, 0x44,
	0xE2, 0x0C, 0x11, 0x11, 0x44, 0x44, 0xED, 0xA0, 0x00, 0x00, 0xEC, 0xA0, 0x00, 0x00,
	0xE3, 0x04, 0x00, 0x00, 0x11, 0x11,
	0xE4, 0x02, 0x44, 0x44,
	0xE5, 0x10, 0x0A, 0xE9, 0xD8, 0xA0, 0x0C, 0xEB, 0xD8, 0xA0, 0x0E, 0xED, 0xD8, 0xA0, 0x10, 0xEF, 0xD8, 0xA0,
	0xE6, 0x04, 0x00, 0x00, 0x11, 0x11,
	0xE7, 0x02, 0x44, 0x44,
	0xE8, 0x10, 0x09, 0xE8, 0xD8, 0xA0, 0x0B, 0xEA, 0xD8, 0xA0, 0x0D, 0xEC, 0xD8, 0xA0, 0x0F, 0xEE, 0xD8, 0xA0,
	0xEB, 0x07, 0x02, 0x00, 0xE4, 0xE4, 0x88, 0x00, 0x40,
	0xEC, 0x02, 0x3C, 0x00,
	0xED, 0x10, 0xAB, 0x89, 0x76, 0x54, 0x02, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x20, 0x45, 0x67, 0x98, 0xBA,
	0xFF, 0x05, 0x77, 0x01, 0x00, 0x00, 0x13,
	0xE5, 0x01, 0xE4,
	0xFF, 0x05, 0x77, 0x01, 0x00, 0x00, 0x00,
	0x3A, 0x01, 0x60,
	0x0A, st7701sDelayFlag,
	0x11, 0x00,
	0x78, st7701sDelayFlag,
	0x29, 0x00,
}

func lcdSPIClock9Bit(data uint16) {
	for i := 8; i >= 0; i-- {
		LCD_SDA_PIN.Set((data>>i)&1 != 0)
		time.Sleep(time.Microsecond)
		LCD_SCK_PIN.High()
		time.Sleep(time.Microsecond)
		LCD_SCK_PIN.Low()
	}
}

// InitDisplayPanel initializes the ST7701S controller over its 3-wire 9-bit SPI bus.
func InitDisplayPanel() {
	LCD_CS_PIN.Configure(esp32.PinConfig{Mode: esp32.PinOutput})
	LCD_SCK_PIN.Configure(esp32.PinConfig{Mode: esp32.PinOutput})
	LCD_SDA_PIN.Configure(esp32.PinConfig{Mode: esp32.PinOutput})
	LCD_CS_PIN.High()
	LCD_SCK_PIN.Low()

	LCD_CS_PIN.Low()
	time.Sleep(10 * time.Microsecond)
	for i := 0; i+1 < len(st7701sInitSeq); {
		cmd := st7701sInitSeq[i]
		length := st7701sInitSeq[i+1]
		i += 2
		if length == st7701sDelayFlag {
			LCD_CS_PIN.High()
			time.Sleep(time.Duration(cmd) * time.Millisecond)
			LCD_CS_PIN.Low()
			time.Sleep(10 * time.Microsecond)
			continue
		}
		lcdSPIClock9Bit(uint16(cmd))
		for k := byte(0); k < length; k++ {
			lcdSPIClock9Bit(0x100 | uint16(st7701sInitSeq[i+int(k)]))
		}
		i += int(length)
	}
	time.Sleep(10 * time.Microsecond)
	LCD_CS_PIN.High()
}

// Board peripherals wired on this PCB.
var (
	_UART0      = esp32.UART{Buffer: esp32.NewRingBuffer(), Bus: reg.UART0}
	UART0       = &_UART0
	DefaultUART = UART0
	I2C0        = &esp32.I2C{Bus: reg.I2C0}
	I2C1        = &esp32.I2C{Bus: reg.I2C1}

	SPI0 = &esp32.SPI{Bus: reg.SPI2}
	SPI1 = &esp32.SPI{Bus: reg.SPI3}

	I2S0 = &esp32.I2S{Bus: reg.I2S0}

	PWM0 = esp32.NewLEDCPWM(0)
	PWM1 = esp32.NewLEDCPWM(1)
	PWM2 = esp32.NewLEDCPWM(2)
	PWM3 = esp32.NewLEDCPWM(3)
)

// Console is the active serial console interface selected by -serial={usb,uart,none}.
type Console = hal.Console

// Serial returns the active board console.
func Serial() Console {
	return console.Get()
}

//go:linkname platformInit0 runtime.platformInit0
//go:noheap
func platformInit0() {
	esp32.InitPlatform0()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	initConsole()
	esp32.InitPlatform1()
}

func init() {
	UART0.Interrupt = interrupt.New(esp32.CPUInterruptFromUART0, _UART0.HandleInterrupt)
}
