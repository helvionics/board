package board

import (
	"runtime/interrupt"
	_ "unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/hal/usb"
	"go.helvionics.tech/soc/mcu/raspberrypi/rp2"
	"go.helvionics.tech/soc/mcu/raspberrypi/rp2/reg"
)

// Name is the canonical board identifier.
const Name = "seeed/xiao-rp2040"

const (
	D0  = rp2.GPIO26
	D1  = rp2.GPIO27
	D2  = rp2.GPIO28
	D3  = rp2.GPIO29
	D4  = rp2.GPIO6
	D5  = rp2.GPIO7
	D6  = rp2.GPIO0
	D7  = rp2.GPIO1
	D8  = rp2.GPIO2
	D9  = rp2.GPIO4
	D10 = rp2.GPIO3

	A0 = D0
	A1 = D1
	A2 = D2
	A3 = D3

	NEOPIXEL       = rp2.GPIO12
	WS2812         = rp2.GPIO12
	NEO_PWR        = rp2.GPIO11
	NEOPIXEL_POWER = rp2.GPIO11

	LED       = rp2.GPIO17
	LED_RED   = rp2.GPIO17
	LED_GREEN = rp2.GPIO16
	LED_BLUE  = rp2.GPIO25

	I2C0_SDA_PIN = D2
	I2C0_SCL_PIN = D3
	I2C1_SDA_PIN = D4
	I2C1_SCL_PIN = D5

	SPI0_SCK_PIN = D8
	SPI0_SDO_PIN = D10
	SPI0_SDI_PIN = D9
	SPI1_SCK_PIN = rp2.NoPin
	SPI1_SDO_PIN = rp2.NoPin
	SPI1_SDI_PIN = rp2.NoPin

	UART0_TX_PIN = rp2.GPIO0
	UART0_RX_PIN = rp2.GPIO1
	UART_TX_PIN  = UART0_TX_PIN
	UART_RX_PIN  = UART0_RX_PIN
)

// Board peripherals wired on the Seeed XIAO RP2040 PCB.
var (
	_UART0      = rp2.UART{Buffer: rp2.NewRingBuffer(), Bus: reg.UART0}
	UART0       = &_UART0
	DefaultUART = UART0

	I2C1 = &rp2.I2C{Bus: reg.I2C1}

	SPI0 = &rp2.SPI{Bus: reg.SPI0}

	PWM0 = rp2.NewPWM(0)
	PWM1 = rp2.NewPWM(1)
	PWM2 = rp2.NewPWM(2)
	PWM3 = rp2.NewPWM(3)
	PWM4 = rp2.NewPWM(4)
	PWM5 = rp2.NewPWM(5)
	PWM6 = rp2.NewPWM(6)
	PWM7 = rp2.NewPWM(7)

	RTC = rp2.NewRTC()
)

// Onboard RGB LED on Seeed XIAO RP2040 is active-low.
func InitLED() {
	for _, pin := range [3]rp2.Pin{LED_RED, LED_GREEN, LED_BLUE} {
		pin.Configure(rp2.PinConfig{Mode: rp2.PinOutput})
		pin.High()
	}
}

func SetLED(on bool) { LED.Set(!on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

// Console is the active serial console interface selected by -serial={usb,uart,none}.
type Console = hal.Console

// Serial returns the active board console.
func Serial() Console {
	return console.Get()
}

//go:linkname platformInit0 runtime.platformInit0
//go:noheap
func platformInit0() {
	rp2.InitPlatform0()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	usb.DefaultVendorID = 0x2E8A
	usb.DefaultProductID = 0x000A
	usb.DefaultManufacturer = "Seeed"
	usb.DefaultProduct = "XIAO RP2040"
	initConsole()
	rp2.InitPlatform1()
}

func init() {
	UART0.Interrupt = interrupt.New(reg.IRQ_UART0_IRQ, _UART0.HandleInterrupt)
}
