package board

import (
	"runtime/volatile"
	_ "unsafe"

	"github.com/helvionics/soc/esp32"
)

const LED = esp32.GPIO8

// InitLED configures the onboard LED pin as output, initially off.
func InitLED() {
	LED.Configure(esp32.PinConfig{Mode: esp32.PinOutput})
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

var consoleReady volatile.Register32

//go:linkname boardInit0 github.com/helvionics/soc/esp32.boardInit0
//go:noheap
func boardInit0() {}

//go:linkname boardInit1 github.com/helvionics/soc/esp32.boardInit1
func boardInit1() {
	esp32.UART0.Configure(esp32.UARTConfig{
		TX: esp32.GPIO21,
		RX: esp32.GPIO20,
	})
	consoleReady.Set(1)
}

//go:linkname putchar runtime.putchar
func putchar(c byte) {
	if consoleReady.Get() == 0 {
		return
	}
	_ = esp32.UART0.WriteByte(c)
}

//go:linkname getchar runtime.getchar
func getchar() byte {
	for {
		if consoleReady.Get() != 0 {
			if b, err := esp32.UART0.ReadByte(); err == nil {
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
	return esp32.UART0.Buffered()
}
