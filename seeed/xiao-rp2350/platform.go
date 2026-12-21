package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/hal/usb"
	"go.helvionics.tech/soc/mcu/raspberrypi/rp2"
)

// Name is the canonical board identifier.
const Name = "seeed/xiao-rp2350"

const (
	D0  = rp2.GPIO26
	D1  = rp2.GPIO27
	D2  = rp2.GPIO28
	D3  = rp2.GPIO5
	D4  = rp2.GPIO6
	D5  = rp2.GPIO7
	D6  = rp2.GPIO0
	D7  = rp2.GPIO1
	D8  = rp2.GPIO2
	D9  = rp2.GPIO4
	D10 = rp2.GPIO3
	D11 = rp2.GPIO21
	D12 = rp2.GPIO20
	D13 = rp2.GPIO17
	D14 = rp2.GPIO16
	D15 = rp2.GPIO11
	D16 = rp2.GPIO12
	D17 = rp2.GPIO10

	A0 = D0
	A1 = D1
	A2 = D2

	NEOPIXEL       = rp2.GPIO22
	WS2812         = rp2.GPIO22
	NEO_PWR        = rp2.GPIO23
	NEOPIXEL_POWER = rp2.GPIO23

	// LED is the onboard active-low user LED on Seeed XIAO RP2350 (GPIO25).
	LED = rp2.GPIO25

	I2C0_SDA_PIN = D14
	I2C0_SCL_PIN = D13
	I2C1_SDA_PIN = D4
	I2C1_SCL_PIN = D5

	SPI0_SCK_PIN = D8
	SPI0_SDO_PIN = D10
	SPI0_SDI_PIN = D9
	SPI1_SCK_PIN = D17
	SPI1_SDO_PIN = D15
	SPI1_SDI_PIN = D16

	UART0_TX_PIN = rp2.GPIO0
	UART0_RX_PIN = rp2.GPIO1
	UART_TX_PIN  = UART0_TX_PIN
	UART_RX_PIN  = UART0_RX_PIN
)

var DefaultUART = rp2.UART0

// InitLED configures the onboard user LED (active-low) as an output, initially off.
func InitLED() {
	LED.Configure(rp2.PinConfig{Mode: rp2.PinOutput})
	LED.High()
}

// SetLED drives the onboard user LED (active-low) on (true) or off (false).
func SetLED(on bool) {
	LED.Set(!on)
}

// ToggleLED toggles the onboard user LED.
func ToggleLED() {
	LED.Set(!LED.Get())
}

// Console is the active serial console interface selected by -serial={usb,uart,none}.
type Console = rp2.Console

// Serial returns the active board console.
func Serial() Console {
	return rp2.DefaultSerial()
}

//go:linkname boardInit0 go.helvionics.tech/soc/mcu/raspberrypi/rp2.boardInit0
//go:noheap
func boardInit0() {}

//go:linkname boardInit1 go.helvionics.tech/soc/mcu/raspberrypi/rp2.boardInit1
func boardInit1() {
	usb.DefaultVendorID = 0x2E8A
	usb.DefaultProductID = 0x000A
	usb.DefaultManufacturer = "Seeed"
	usb.DefaultProduct = "XIAO RP2350"
	rp2.InitConsole(UART0_TX_PIN, UART0_RX_PIN)
}
