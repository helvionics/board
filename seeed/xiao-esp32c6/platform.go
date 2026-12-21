package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/mcu/espressif/esp32"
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
