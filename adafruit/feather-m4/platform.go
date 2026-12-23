package board

import (
	"runtime/interrupt"
	_ "unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/hal/usb"
	"go.helvionics.tech/soc/mcu/microchip/sam"
	"go.helvionics.tech/soc/mcu/microchip/sam/reg"
)

// Name is the canonical board identifier.
const Name = "adafruit/feather-m4"

const (
	D0  = sam.PB17
	D1  = sam.PB16
	D4  = sam.PA14
	D5  = sam.PA16
	D6  = sam.PA18
	D8  = sam.PB03
	D9  = sam.PA19
	D10 = sam.PA20
	D11 = sam.PA21
	D12 = sam.PA22
	D13 = sam.PA23
	D21 = sam.PA13
	D22 = sam.PA12
	D23 = sam.PB22
	D24 = sam.PB23
	D25 = sam.PA17

	A0 = sam.PA02
	A1 = sam.PA05
	A2 = sam.PB08
	A3 = sam.PB09
	A4 = sam.PA04
	A5 = sam.PA06

	LED    = D13
	WS2812 = D8
	BUTTON = D5

	USBCDC_DM_PIN = sam.PA24
	USBCDC_DP_PIN = sam.PA25

	UART_TX_PIN  = D1
	UART_RX_PIN  = D0
	UART2_TX_PIN = A4
	UART2_RX_PIN = A5

	SDA_PIN = D22
	SCL_PIN = D21

	SPI0_SCK_PIN = D25
	SPI0_SDO_PIN = D24
	SPI0_SDI_PIN = D23
)

// Board peripherals wired on the Adafruit Feather M4 PCB.
var (
	_UART1      = sam.UART{Buffer: sam.NewRingBuffer(), Bus: reg.SERCOM5_USART_INT, SERCOM: 5}
	UART1       = &_UART1
	_UART2      = sam.UART{Buffer: sam.NewRingBuffer(), Bus: reg.SERCOM0_USART_INT, SERCOM: 0}
	UART2       = &_UART2
	DefaultUART = UART1
	I2C0        = &sam.I2C{Bus: reg.SERCOM2_I2CM, SERCOM: 2}
	SPI0        = &sam.SPI{Bus: reg.SERCOM1_SPIM, SERCOM: 1}

	DAC0 = sam.DAC{Channel: 0}
	DAC1 = sam.DAC{Channel: 1}

	TCC0 = (*sam.TCC)(reg.TCC0)
	TCC1 = (*sam.TCC)(reg.TCC1)
	TCC2 = (*sam.TCC)(reg.TCC2)
	TCC3 = (*sam.TCC)(reg.TCC3)
	TCC4 = (*sam.TCC)(reg.TCC4)
)

func InitLED() {
	LED.Configure(sam.PinConfig{Mode: sam.PinOutput})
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
	sam.InitPlatform0()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	usb.DefaultVendorID = 0x239A
	usb.DefaultProductID = 0x8022
	usb.DefaultManufacturer = "Adafruit"
	usb.DefaultProduct = "Adafruit Feather M4"
	initConsole()
}

func init() {
	UART1.Interrupt = interrupt.New(reg.IRQ_SERCOM5_2, _UART1.HandleInterrupt)
	UART2.Interrupt = interrupt.New(reg.IRQ_SERCOM0_2, _UART2.HandleInterrupt)
}
