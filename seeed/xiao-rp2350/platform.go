package board

import (
	"runtime/volatile"
	_ "unsafe"

	"github.com/helvionics/soc/rp2"
)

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
