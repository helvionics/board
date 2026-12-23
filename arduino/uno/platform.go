package board

import (
	"runtime/interrupt"
	_ "unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/microchip/avr"
	"go.helvionics.tech/soc/mcu/microchip/avr/reg"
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

// Board peripherals wired on the Arduino Uno PCB.
var (
	_UART0      = avr.NewUART0()
	UART0       = &_UART0
	DefaultUART = UART0
	I2C0        = avr.NewI2C0()
	SPI0        = avr.NewSPI0()

	Timer0 = avr.NewPWM(0) // 8 bit timer for D5 and D6, also drives the runtime clock
	Timer1 = avr.NewPWM(1) // 16 bit timer for D9 and D10
	Timer2 = avr.NewPWM(2) // 8 bit timer for D11 and D3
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
	avr.SetCPUFrequency(16_000_000)
	avr.InitPlatform0()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	initConsole()
}

func init() {
	UART0.Interrupt = interrupt.New(reg.IRQ_USART_RX, _UART0.HandleInterrupt)
}
