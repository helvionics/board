package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/hal/console"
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

// Board peripherals wired on this PCB.
var (
	UART0       = bcm.NewUART()
	DefaultUART = UART0
)

// Console is the active serial console interface selected by -serial={uart,none}.
type Console = hal.Console

// Serial returns the active board console.
func Serial() Console {
	return console.Get()
}

//go:linkname platformInit0 runtime.platformInit0
//go:noheap
func platformInit0() {
	bcm.InitPlatform0()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	initConsole()
}
