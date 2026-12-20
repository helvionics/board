package board

import (
	_ "unsafe"

	"github.com/helvionics/soc/mcu/raspberrypi/rp2"
)

// Name is the canonical board identifier.
const Name = "raspberrypi/pico"

// Onboard green LED on Raspberry Pi Pico (active-high).
const LED = rp2.GPIO25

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

//go:linkname boardInit0 github.com/helvionics/soc/mcu/raspberrypi/rp2.boardInit0
//go:noheap
func boardInit0() {}

//go:linkname boardInit1 github.com/helvionics/soc/mcu/raspberrypi/rp2.boardInit1
func boardInit1() {
	rp2.InitConsole(rp2.GPIO0, rp2.GPIO1)
}
