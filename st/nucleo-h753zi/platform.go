package board

import (
	_ "unsafe"

	"github.com/helvionics/soc/mcu/st/stm32"
)

// Name is the canonical board identifier.
const Name = "st/nucleo-h753zi"

const (
	LED         = stm32.PB0
	BUTTON      = stm32.PC13
	UART_TX_PIN = stm32.PD8
	UART_RX_PIN = stm32.PD9
	SDA_PIN     = stm32.PB9
	SCL_PIN     = stm32.PB8
)

func InitLED() {
	LED.Configure(stm32.PinConfig{Mode: stm32.PinOutput})
	LED.Low()
}

func SetLED(on bool) { LED.Set(on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

// Console is the active serial console interface selected by -serial={usb,uart,none}.
type Console = stm32.Console

// Serial returns the active board console.
func Serial() Console {
	return stm32.DefaultSerial()
}

//go:linkname boardInit0 github.com/helvionics/soc/mcu/st/stm32.boardInit0
//go:noheap
func boardInit0() {
	stm32.SetHSEBypass(true)
}

//go:linkname boardInit1 github.com/helvionics/soc/mcu/st/stm32.boardInit1
func boardInit1() {
	stm32.InitConsole(stm32.UART1, UART_TX_PIN, UART_RX_PIN)
}
