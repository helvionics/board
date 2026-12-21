package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/mcu/st/stm32"
)

// Name is the canonical board identifier.
const Name = "st/nucleo-l432kc"

const (
	A0 = stm32.PA0
	A1 = stm32.PA1
	A2 = stm32.PA3
	A3 = stm32.PA4
	A4 = stm32.PA5
	A5 = stm32.PA6
	A6 = stm32.PA7
	A7 = stm32.PA2

	D0  = stm32.PA10
	D1  = stm32.PA9
	D2  = stm32.PA12
	D3  = stm32.PB0
	D4  = stm32.PB7
	D5  = stm32.PB6
	D6  = stm32.PB1
	D7  = stm32.PC14
	D8  = stm32.PC15
	D9  = stm32.PA8
	D10 = stm32.PA11
	D11 = stm32.PB5
	D12 = stm32.PB4
	D13 = stm32.PB3

	LED_GREEN   = stm32.PB3
	LED_BUILTIN = LED_GREEN
	LED         = LED_BUILTIN
	BUTTON      = stm32.PA0

	UART_TX_PIN  = stm32.PA2
	UART_RX_PIN  = stm32.PA15
	I2C0_SCL_PIN = stm32.PB6
	I2C0_SDA_PIN = stm32.PB7
	SDA_PIN      = I2C0_SDA_PIN
	SCL_PIN      = I2C0_SCL_PIN

	SPI1_SCK_PIN = stm32.PB3
	SPI1_SDI_PIN = stm32.PB5
	SPI1_SDO_PIN = stm32.PB4
	SPI0_SCK_PIN = SPI1_SCK_PIN
	SPI0_SDI_PIN = SPI1_SDI_PIN
	SPI0_SDO_PIN = SPI1_SDO_PIN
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

//go:linkname boardInit0 go.helvionics.tech/soc/mcu/st/stm32.boardInit0
//go:noheap
func boardInit0() {
}

//go:linkname boardInit1 go.helvionics.tech/soc/mcu/st/stm32.boardInit1
func boardInit1() {
	stm32.InitConsole(stm32.UART1, UART_TX_PIN, UART_RX_PIN)
}
