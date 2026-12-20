package board

import (
	_ "unsafe"

	"github.com/helvionics/soc/mcu/raspberrypi/rp2"
)

// Name is the canonical board identifier.
const Name = "pimoroni/tiny-2350"

// Onboard active-low RGB LED pins on Pimoroni Tiny 2350.
const (
	LEDRed   = rp2.GPIO18
	LEDGreen = rp2.GPIO19
	LEDBlue  = rp2.GPIO20
	LED      = LEDGreen
)

// InitLED configures the onboard RGB LED pins (active-low) as outputs, initially off.
func InitLED() {
	for _, pin := range [3]rp2.Pin{LEDRed, LEDGreen, LEDBlue} {
		pin.Configure(rp2.PinConfig{Mode: rp2.PinOutput})
		pin.High()
	}
}

// SetLED drives the green user LED (active-low) on (true) or off (false).
func SetLED(on bool) {
	LED.Set(!on)
}

// ToggleLED toggles the green user LED.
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
