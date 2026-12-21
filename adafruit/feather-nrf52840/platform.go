package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/mcu/nordic/nrf52"
)

// Name is the canonical board identifier.
const Name = "adafruit/feather-nrf52840"

const (
	LED         = nrf52.P1_15
	BUTTON      = nrf52.P1_02
	UART_TX_PIN = nrf52.P0_25
	UART_RX_PIN = nrf52.P0_24
	SDA_PIN     = nrf52.P0_12
	SCL_PIN     = nrf52.P0_11
)

func InitLED() {
	LED.Configure(nrf52.PinConfig{Mode: nrf52.PinOutput})
	LED.Low()
}

func SetLED(on bool) { LED.Set(on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

// Console is the active serial console interface selected by -serial={usb,uart,none}.
type Console = nrf52.Console

// Serial returns the active board console.
func Serial() Console {
	return nrf52.DefaultSerial()
}

//go:linkname boardInit0 go.helvionics.tech/soc/mcu/nordic/nrf52.boardInit0
//go:noheap
func boardInit0() {
	nrf52.SetHasLowFrequencyCrystal(true)
}

//go:linkname boardInit1 go.helvionics.tech/soc/mcu/nordic/nrf52.boardInit1
func boardInit1() {
	nrf52.InitConsole(UART_TX_PIN, UART_RX_PIN)
}
