package board

import (
	_ "unsafe"

	"github.com/helvionics/soc/mcu/raspberrypi/rp2"
)

// Name is the canonical board identifier.
const Name = "seeed/xiao-rp2350"

// LED is the onboard active-low user LED on Seeed XIAO RP2350 (GPIO25).
const LED = rp2.GPIO25

// InitLED configures the onboard user LED (active-low) as an output, initially off.
func InitLED() {
	LED.Configure(rp2.PinConfig{Mode: rp2.PinOutput})
	LED.High()
}

// SetLED drives the onboard user LED (active-low) on (true) or off (false).
func SetLED(on bool) {
	LED.Set(!on)
}

// ToggleLED toggles the onboard user LED.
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
