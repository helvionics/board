package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/mcu/espressif/esp32"
)

// Name is the canonical board identifier.
const Name = "espressif/esp32p4-nano"

const (
	LED = esp32.GPIO2

	SDA_PIN = esp32.GPIO7
	SCL_PIN = esp32.GPIO8

	UART0_TX_PIN = esp32.GPIO37
	UART0_RX_PIN = esp32.GPIO38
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
	esp32.InitConsole(esp32.GPIO37, esp32.GPIO38)
}
