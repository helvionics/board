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
const Name = "seeed/xiao-esp32c6"

const (
	D0  = esp32.GPIO0
	D1  = esp32.GPIO1
	D2  = esp32.GPIO2
	D3  = esp32.GPIO21
	D4  = esp32.GPIO22
	D5  = esp32.GPIO23
	D6  = esp32.GPIO16
	D7  = esp32.GPIO17
	D8  = esp32.GPIO19
	D9  = esp32.GPIO20
	D10 = esp32.GPIO18

	A0 = esp32.GPIO0
	A1 = esp32.GPIO1
	A2 = esp32.GPIO2

	UART0_TX_PIN = esp32.GPIO16
	UART0_RX_PIN = esp32.GPIO17
	UART_TX_PIN  = UART0_TX_PIN
	UART_RX_PIN  = UART0_RX_PIN

	SDA_PIN = esp32.GPIO22
	SCL_PIN = esp32.GPIO23

	SPI_SCK_PIN = esp32.GPIO19
	SPI_SDI_PIN = esp32.GPIO20
	SPI_SDO_PIN = esp32.GPIO18

	LED = esp32.GPIO15
)

// Onboard yellow LED on Seeed XIAO ESP32C6 is active-low.
func InitLED() {
	LED.Configure(esp32.PinConfig{Mode: esp32.PinOutput})
	LED.High()
}

func SetLED(on bool) { LED.Set(!on) }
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
