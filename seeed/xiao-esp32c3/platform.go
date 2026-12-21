package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/mcu/espressif/esp32"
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
	esp32.InitConsole(UART0_TX_PIN, UART0_RX_PIN)
}
