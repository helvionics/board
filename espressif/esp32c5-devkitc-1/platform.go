package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/mcu/espressif/esp32"
)

// Name is the canonical board identifier.
const Name = "espressif/esp32c5-devkitc-1"

const (
	A0 = esp32.GPIO1
	A1 = esp32.GPIO2
	A2 = esp32.GPIO3
	A3 = esp32.GPIO4
	A4 = esp32.GPIO5
	A5 = esp32.GPIO6

	BUTTON   = esp32.GPIO28
	WS2812   = esp32.GPIO27
	NEOPIXEL = WS2812
	LED      = WS2812

	SDA_PIN = esp32.GPIO0
	SCL_PIN = esp32.GPIO1

	SPI_CS_PIN  = esp32.GPIO6
	SPI_SDO_PIN = esp32.GPIO8
	SPI_SDI_PIN = esp32.GPIO9
	SPI_SCK_PIN = esp32.GPIO10

	UART0_TX_PIN = esp32.GPIO11
	UART0_RX_PIN = esp32.GPIO12
	UART_TX_PIN  = UART0_TX_PIN
	UART_RX_PIN  = UART0_RX_PIN
)

func InitLED() {
	LED.Configure(esp32.PinConfig{Mode: esp32.PinOutput})
	LED.Low()
}

func SetLED(on bool) { LED.Set(on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

// Console is the active serial console interface selected by -serial={usb,uart,none}.
type Console = esp32.Console

// Serial returns the active board console.
func Serial() Console {
	return esp32.DefaultSerial()
}

//go:linkname boardInit0 go.helvionics.tech/soc/mcu/espressif/esp32.boardInit0
//go:noheap
func boardInit0() {}

//go:linkname boardInit1 go.helvionics.tech/soc/mcu/espressif/esp32.boardInit1
func boardInit1() {
	esp32.InitConsole(esp32.GPIO11, esp32.GPIO12)
}
