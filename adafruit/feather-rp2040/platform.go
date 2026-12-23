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
const Name = "adafruit/feather-rp2040"

const (
	D4  = rp2.GPIO6
	D5  = rp2.GPIO7
	D6  = rp2.GPIO8
	D9  = rp2.GPIO9
	D10 = rp2.GPIO10
	D11 = rp2.GPIO11
	D12 = rp2.GPIO12
	D13 = rp2.GPIO13
	D24 = rp2.GPIO24
	D25 = rp2.GPIO25

	A0 = rp2.GPIO26
	A1 = rp2.GPIO27
	A2 = rp2.GPIO28
	A3 = rp2.GPIO29

	LED = rp2.GPIO13

	I2C0_SDA_PIN = rp2.GPIO24
	I2C0_SCL_PIN = rp2.GPIO25
	I2C1_SDA_PIN = rp2.GPIO2
	I2C1_SCL_PIN = rp2.GPIO3
	SDA_PIN      = I2C1_SDA_PIN
	SCL_PIN      = I2C1_SCL_PIN

	SPI0_SCK_PIN = rp2.GPIO18
	SPI0_SDO_PIN = rp2.GPIO19
	SPI0_SDI_PIN = rp2.GPIO20
	SPI1_SCK_PIN = rp2.GPIO10
	SPI1_SDO_PIN = rp2.GPIO11
	SPI1_SDI_PIN = rp2.GPIO12

	UART0_TX_PIN = rp2.GPIO0
	UART0_RX_PIN = rp2.GPIO1
	UART1_TX_PIN = rp2.GPIO8
	UART1_RX_PIN = rp2.GPIO9
	UART_TX_PIN  = UART0_TX_PIN
	UART_RX_PIN  = UART0_RX_PIN
)

// Board peripherals wired on the Adafruit Feather RP2040 PCB.
var (
	_UART0      = rp2.UART{Buffer: rp2.NewRingBuffer(), Bus: reg.UART0}
	UART0       = &_UART0
	_UART1      = rp2.UART{Buffer: rp2.NewRingBuffer(), Bus: reg.UART1}
	UART1       = &_UART1
	DefaultUART = UART0

	I2C0 = &rp2.I2C{Bus: reg.I2C0}
	I2C1 = &rp2.I2C{Bus: reg.I2C1}

	SPI0 = &rp2.SPI{Bus: reg.SPI0}
	SPI1 = &rp2.SPI{Bus: reg.SPI1}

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

func InitLED() {
	LED.Configure(rp2.PinConfig{Mode: rp2.PinOutput})
	LED.Low()
}

func SetLED(on bool) { LED.Set(on) }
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
	usb.DefaultVendorID = 0x239A
	usb.DefaultProductID = 0x80F1
	usb.DefaultManufacturer = "Adafruit"
	usb.DefaultProduct = "Feather RP2040"
	initConsole()
	rp2.InitPlatform1()
}

func init() {
	UART0.Interrupt = interrupt.New(reg.IRQ_UART0_IRQ, _UART0.HandleInterrupt)
	UART1.Interrupt = interrupt.New(reg.IRQ_UART1_IRQ, _UART1.HandleInterrupt)
}
