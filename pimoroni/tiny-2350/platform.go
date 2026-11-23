package board

import (
	"runtime/volatile"
	_ "unsafe"

	"github.com/helvionics/soc/rp2"
)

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

var consoleReady volatile.Register32

//go:linkname boardInit0 github.com/helvionics/soc/rp2.boardInit0
//go:noheap
func boardInit0() {}

//go:linkname boardInit1 github.com/helvionics/soc/rp2.boardInit1
func boardInit1() {
	rp2.UART0.Configure(rp2.UARTConfig{
		TX: rp2.GPIO0,
		RX: rp2.GPIO1,
	})
	consoleReady.Set(1)
}

//go:linkname putchar runtime.putchar
func putchar(c byte) {
	if consoleReady.Get() == 0 {
		return
	}
	_ = rp2.UART0.WriteByte(c)
}

//go:linkname getchar runtime.getchar
func getchar() byte {
	for {
		if consoleReady.Get() != 0 {
			if b, err := rp2.UART0.ReadByte(); err == nil {
				return b
			}
		}
		consoleYield()
	}
}

//go:linkname buffered runtime.buffered
func buffered() int {
	if consoleReady.Get() == 0 {
		return 0
	}
	return rp2.UART0.Buffered()
}
