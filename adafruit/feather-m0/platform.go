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
const Name = "adafruit/feather-m0"

const (
	D0  = sam.PA11
	D1  = sam.PA10
	D2  = sam.NoPin
	D3  = sam.PA09
	D4  = sam.PA08
	D5  = sam.PA15
	D6  = sam.PA20
	D7  = sam.NoPin
	D8  = sam.PA06
	D9  = sam.PA07
	D10 = sam.PA18
	D11 = sam.PA16
	D12 = sam.PA19
	D13 = sam.PA17

	A0 = sam.PA02
	A1 = sam.PB08
	A2 = sam.PB09
	A3 = sam.PA04
	A4 = sam.PA05
	A5 = sam.PB02

	LED    = D13
	BUTTON = D5

	USBCDC_DM_PIN = sam.PA24
	USBCDC_DP_PIN = sam.PA25

	UART0_TX_PIN = D1
	UART0_RX_PIN = D0
	UART_TX_PIN  = D10
	UART_RX_PIN  = D11

	SDA_PIN = sam.PA22
	SCL_PIN = sam.PA23

	SPI0_SCK_PIN = sam.PB11
	SPI0_SDO_PIN = sam.PB10
	SPI0_SDI_PIN = sam.PA12

	I2S_SCK_PIN = sam.PA10
	I2S_SDO_PIN = sam.PA08
	I2S_SDI_PIN = sam.NoPin
	I2S_WS_PIN  = sam.NoPin
)

// Board peripherals wired on the Adafruit Feather M0 PCB.
var (
	_UART0      = sam.UART{Buffer: sam.NewRingBuffer(), Bus: reg.SERCOM0_USART, SERCOM: 0}
	UART0       = &_UART0
	_UART1      = sam.UART{Buffer: sam.NewRingBuffer(), Bus: reg.SERCOM1_USART, SERCOM: 1}
	UART1       = &_UART1
	DefaultUART = UART1
	I2C0        = &sam.I2C{Bus: reg.SERCOM3_I2CM, SERCOM: 3}
	SPI0        = &sam.SPI{Bus: reg.SERCOM4_SPI, SERCOM: 4}

	I2S0 = &sam.I2S{Bus: reg.I2S}
	DAC0 = sam.DAC{}

	TCC0 = (*sam.TCC)(reg.TCC0)
	TCC1 = (*sam.TCC)(reg.TCC1)
	TCC2 = (*sam.TCC)(reg.TCC2)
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
	usb.DefaultProductID = 0x801B
	usb.DefaultManufacturer = "Adafruit"
	usb.DefaultProduct = "Adafruit Feather M0 Express"
	initConsole()
}

func init() {
	UART1.Interrupt = interrupt.New(reg.IRQ_SERCOM1, _UART1.HandleInterrupt)
	UART0.Interrupt = interrupt.New(reg.IRQ_SERCOM0, _UART0.HandleInterrupt)
}
