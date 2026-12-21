package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/mcu/microchip/sam"
)

// Name is the canonical board identifier.
const Name = "adafruit/feather-m0"

const (
	LED         = sam.PA17
	BUTTON      = sam.PA15
	UART_TX_PIN = sam.PA10
	UART_RX_PIN = sam.PA11
	SDA_PIN     = sam.PA22
	SCL_PIN     = sam.PA23
)

func InitLED() {
	LED.Configure(sam.PinConfig{Mode: sam.PinOutput})
	LED.Low()
}

func SetLED(on bool) { LED.Set(on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

// Console is the active serial console interface selected by -serial={usb,uart,none}.
type Console = sam.Console

// Serial returns the active board console.
func Serial() Console {
	return sam.DefaultSerial()
}

//go:linkname boardInit0 go.helvionics.tech/soc/mcu/microchip/sam.boardInit0
//go:noheap
func boardInit0() {}

//go:linkname boardInit1 go.helvionics.tech/soc/mcu/microchip/sam.boardInit1
func boardInit1() {
	sam.InitConsole(sam.UART0, UART_TX_PIN, UART_RX_PIN)
}
