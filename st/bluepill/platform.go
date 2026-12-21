package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/mcu/st/stm32"
)

// Name is the canonical board identifier.
const Name = "st/bluepill"

const (
	C13 = stm32.PC13
	C14 = stm32.PC14
	C15 = stm32.PC15
	A0  = stm32.PA0
	A1  = stm32.PA1
	A2  = stm32.PA2
	A3  = stm32.PA3
	A4  = stm32.PA4
	A5  = stm32.PA5
	A6  = stm32.PA6
	A7  = stm32.PA7
	B0  = stm32.PB0
	B1  = stm32.PB1
	B10 = stm32.PB10
	B11 = stm32.PB11
	B12 = stm32.PB12
	B13 = stm32.PB13
	B14 = stm32.PB14
	B15 = stm32.PB15
	A8  = stm32.PA8
	A9  = stm32.PA9
	A10 = stm32.PA10
	A11 = stm32.PA11
	A12 = stm32.PA12
	A13 = stm32.PA13
	A14 = stm32.PA14
	A15 = stm32.PA15
	B3  = stm32.PB3
	B4  = stm32.PB4
	B5  = stm32.PB5
	B6  = stm32.PB6
	B7  = stm32.PB7
	B8  = stm32.PB8
	B9  = stm32.PB9

	ADC0 = stm32.PA0
	ADC1 = stm32.PA1
	ADC2 = stm32.PA2
	ADC3 = stm32.PA3
	ADC4 = stm32.PA4
	ADC5 = stm32.PA5
	ADC6 = stm32.PA6
	ADC7 = stm32.PA7
	ADC8 = stm32.PB0
	ADC9 = stm32.PB1

	LED             = stm32.PC13
	BUTTON          = stm32.PA0
	UART_TX_PIN     = stm32.PA9
	UART_RX_PIN     = stm32.PA10
	UART_ALT_TX_PIN = stm32.PB6
	UART_ALT_RX_PIN = stm32.PB7
	SPI0_SCK_PIN    = stm32.PA5
	SPI0_SDO_PIN    = stm32.PA7
	SPI0_SDI_PIN    = stm32.PA6
	I2C0_SDA_PIN    = stm32.PB7
	I2C0_SCL_PIN    = stm32.PB6
	SDA_PIN         = I2C0_SDA_PIN
	SCL_PIN         = I2C0_SCL_PIN
)

func InitLED() {
	LED.Configure(stm32.PinConfig{Mode: stm32.PinOutput})
	LED.High()
}

func SetLED(on bool) { LED.Set(!on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

// Console is the active serial console interface selected by -serial={usb,uart,none}.
type Console = stm32.Console

// Serial returns the active board console.
func Serial() Console {
	return stm32.DefaultSerial()
}

//go:linkname boardInit0 go.helvionics.tech/soc/mcu/st/stm32.boardInit0
//go:noheap
func boardInit0() {
}

//go:linkname boardInit1 go.helvionics.tech/soc/mcu/st/stm32.boardInit1
func boardInit1() {
	stm32.InitConsole(stm32.UART1, UART_TX_PIN, UART_RX_PIN)
}
