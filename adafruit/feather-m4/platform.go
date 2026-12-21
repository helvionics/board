package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/mcu/microchip/sam"
)

// Name is the canonical board identifier.
const Name = "adafruit/feather-m4"

const (
	LED         = sam.PA23
	BUTTON      = sam.PA16
	UART_TX_PIN = sam.PB16
	UART_RX_PIN = sam.PB17
	SDA_PIN     = sam.PA12
	SCL_PIN     = sam.PA13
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
