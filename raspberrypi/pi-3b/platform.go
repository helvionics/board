package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/mcu/broadcom/bcm"
)

// Name is the canonical board identifier.
const Name = "raspberrypi/pi-3b"

const (
	LED     = LED_ACT
	LED_ACT = bcm.Pin(130)
	LED_PWR = bcm.Pin(135)
	BUTTON  = bcm.Pin(17)
)

func InitLED() {
	LED.Configure(bcm.PinConfig{Mode: bcm.PinOutput})
	LED.Low()
}

func SetLED(on bool) { LED.Set(on) }
func ToggleLED()     { LED.Toggle() }

// Console is the active serial console interface selected by -serial={uart,none}.
type Console = bcm.Console

// Serial returns the active board console.
func Serial() Console {
	return bcm.DefaultSerial()
}

//go:linkname boardInit0 go.helvionics.tech/soc/mcu/broadcom/bcm.boardInit0
//go:noheap
func boardInit0() {}

//go:linkname boardInit1 go.helvionics.tech/soc/mcu/broadcom/bcm.boardInit1
func boardInit1() {
	bcm.InitConsole(bcm.DefaultUART)
}
