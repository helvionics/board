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
const Name = "espressif/esp32s3-n16r8-devkit"

// Header pins. GPIO35-GPIO37 connect to the octal PSRAM in the N16R8 module.
const (
	IO0  = esp32.GPIO0
	IO1  = esp32.GPIO1
	IO2  = esp32.GPIO2
	IO3  = esp32.GPIO3
	IO4  = esp32.GPIO4
	IO5  = esp32.GPIO5
	IO6  = esp32.GPIO6
	IO7  = esp32.GPIO7
	IO8  = esp32.GPIO8
	IO9  = esp32.GPIO9
	IO10 = esp32.GPIO10
	IO11 = esp32.GPIO11
	IO12 = esp32.GPIO12
	IO13 = esp32.GPIO13
	IO14 = esp32.GPIO14
	IO15 = esp32.GPIO15
	IO16 = esp32.GPIO16
	IO17 = esp32.GPIO17
	IO18 = esp32.GPIO18
	IO19 = esp32.GPIO19
	IO20 = esp32.GPIO20
	IO21 = esp32.GPIO21
	IO38 = esp32.GPIO38
	IO39 = esp32.GPIO39
	IO40 = esp32.GPIO40
	IO41 = esp32.GPIO41
	IO42 = esp32.GPIO42
	IO43 = esp32.GPIO43
	IO44 = esp32.GPIO44
	IO45 = esp32.GPIO45
	IO46 = esp32.GPIO46
	IO47 = esp32.GPIO47
	IO48 = esp32.GPIO48

	BUTTON = esp32.GPIO0
	WS2812 = esp32.GPIO48
	LED    = esp32.GPIO48

	SDA_PIN = esp32.NoPin
	SCL_PIN = esp32.NoPin

	SPI1_SCK_PIN  = esp32.NoPin
	SPI1_MOSI_PIN = esp32.NoPin
	SPI1_MISO_PIN = esp32.NoPin
	SPI1_CS_PIN   = esp32.NoPin
	SPI2_SCK_PIN  = esp32.NoPin
	SPI2_MOSI_PIN = esp32.NoPin
	SPI2_MISO_PIN = esp32.NoPin
	SPI2_CS_PIN   = esp32.NoPin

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
