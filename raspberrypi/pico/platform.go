package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/hal/usb"
	"go.helvionics.tech/soc/mcu/raspberrypi/rp2"
)

// Name is the canonical board identifier.
const Name = "raspberrypi/pico"

const (
	GP0  = rp2.GPIO0
	GP1  = rp2.GPIO1
	GP2  = rp2.GPIO2
	GP3  = rp2.GPIO3
	GP4  = rp2.GPIO4
	GP5  = rp2.GPIO5
	GP6  = rp2.GPIO6
	GP7  = rp2.GPIO7
	GP8  = rp2.GPIO8
	GP9  = rp2.GPIO9
	GP10 = rp2.GPIO10
	GP11 = rp2.GPIO11
	GP12 = rp2.GPIO12
	GP13 = rp2.GPIO13
	GP14 = rp2.GPIO14
	GP15 = rp2.GPIO15
	GP16 = rp2.GPIO16
	GP17 = rp2.GPIO17
	GP18 = rp2.GPIO18
	GP19 = rp2.GPIO19
	GP20 = rp2.GPIO20
	GP21 = rp2.GPIO21
	GP22 = rp2.GPIO22
	GP26 = rp2.GPIO26
	GP27 = rp2.GPIO27
	GP28 = rp2.GPIO28

	LED = rp2.GPIO25

	I2C0_SDA_PIN = GP4
	I2C0_SCL_PIN = GP5
	I2C1_SDA_PIN = GP2
	I2C1_SCL_PIN = GP3

	SPI0_SCK_PIN = rp2.GPIO18
	SPI0_SDO_PIN = rp2.GPIO19
	SPI0_SDI_PIN = rp2.GPIO16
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

var DefaultUART = rp2.UART0

// InitLED configures the onboard LED pin as output, initially off.
func InitLED() {
	LED.Configure(rp2.PinConfig{Mode: rp2.PinOutput})
	LED.Low()
}

// SetLED drives the onboard LED on (true) or off (false).
func SetLED(on bool) {
	LED.Set(on)
}

// ToggleLED toggles the onboard LED.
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
	usb.DefaultManufacturer = "Raspberry Pi"
	usb.DefaultProduct = "Pico"
	rp2.InitConsole(UART0_TX_PIN, UART0_RX_PIN)
}
