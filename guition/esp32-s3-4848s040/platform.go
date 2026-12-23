package board

import (
	"runtime/interrupt"
	_ "unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/espressif/esp32"
	"go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

// Name is the canonical board identifier.
const Name = "guition/esp32-s3-4848s040"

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
