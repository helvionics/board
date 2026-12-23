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
const Name = "seeed/xiao-esp32c3"

const (
	D0  = esp32.GPIO2
	D1  = esp32.GPIO3
	D2  = esp32.GPIO4
	D3  = esp32.GPIO5
	D4  = esp32.GPIO6
	D5  = esp32.GPIO7
	D6  = esp32.GPIO21
	D7  = esp32.GPIO20
	D8  = esp32.GPIO8
	D9  = esp32.GPIO9
	D10 = esp32.GPIO10

	A0 = esp32.GPIO2
	A1 = esp32.GPIO3
	A2 = esp32.GPIO4
	A3 = esp32.GPIO5

	UART0_TX_PIN = esp32.GPIO21
	UART0_RX_PIN = esp32.GPIO20
	UART_TX_PIN  = UART0_TX_PIN
	UART_RX_PIN  = UART0_RX_PIN

	SDA_PIN = esp32.GPIO6
	SCL_PIN = esp32.GPIO7

	SPI_SCK_PIN = esp32.GPIO8
	SPI_SDI_PIN = esp32.GPIO9
	SPI_SDO_PIN = esp32.GPIO10

	LED = D10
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

	SPI2 = &esp32.SPI{Bus: reg.SPI2}
	SPI0 = SPI2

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
	esp32.InitPlatform1()
	initConsole()
}

func init() {
	UART0.Interrupt = interrupt.New(esp32.CPUInterruptFromUART0, _UART0.HandleInterrupt)
}
