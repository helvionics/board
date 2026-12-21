package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/mcu/microchip/avr"
)

// Name is the canonical board identifier.
const Name = "arduino/uno"

const (
	D0  = avr.PD0
	D1  = avr.PD1
	D2  = avr.PD2
	D3  = avr.PD3
	D4  = avr.PD4
	D5  = avr.PD5
	D6  = avr.PD6
	D7  = avr.PD7
	D8  = avr.PB0
	D9  = avr.PB1
	D10 = avr.PB2
	D11 = avr.PB3
	D12 = avr.PB4
	D13 = avr.PB5

	ADC0 = avr.PC0
	ADC1 = avr.PC1
	ADC2 = avr.PC2
	ADC3 = avr.PC3
	ADC4 = avr.PC4
	ADC5 = avr.PC5

	LED         = D13
	BUTTON      = D2
	UART_TX_PIN = D1
	UART_RX_PIN = D0
	SDA_PIN     = avr.PC4
	SCL_PIN     = avr.PC5
)

func InitLED() {
	LED.Configure(avr.PinConfig{Mode: avr.PinOutput})
	LED.Low()
}

func SetLED(on bool) { LED.Set(on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

// Console is the active serial console interface selected by -serial={uart,none}.
type Console = avr.Console

// Serial returns the active board console.
func Serial() Console {
	return avr.DefaultSerial()
}

//go:linkname boardInit0 go.helvionics.tech/soc/mcu/microchip/avr.boardInit0
//go:noheap
func boardInit0() {}

//go:linkname boardInit1 go.helvionics.tech/soc/mcu/microchip/avr.boardInit1
func boardInit1() {
	avr.InitConsole(UART_TX_PIN, UART_RX_PIN)
}
