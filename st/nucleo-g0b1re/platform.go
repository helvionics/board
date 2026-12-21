package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/mcu/st/stm32"
)

// Name is the canonical board identifier.
const Name = "st/nucleo-g0b1re"

const (
	A0 = stm32.PA0
	A1 = stm32.PA1
	A2 = stm32.PA4
	A3 = stm32.PB1
	A4 = stm32.PA11
	A5 = stm32.PA12

	D0  = stm32.PB7
	D1  = stm32.PB6
	D2  = stm32.PA10
	D3  = stm32.PB3
	D4  = stm32.PB5
	D5  = stm32.PB4
	D6  = stm32.PB10
	D7  = stm32.PA8
	D8  = stm32.PA9
	D9  = stm32.PC7
	D10 = stm32.PB0
	D11 = stm32.PA7
	D12 = stm32.PA6
	D13 = stm32.PA5
	D14 = stm32.PB9
	D15 = stm32.PB8

	LED_GREEN   = stm32.PA5
	LED_BUILTIN = LED_GREEN
	LED         = LED_BUILTIN
	BUTTON      = stm32.PC13

	UART_TX_PIN  = stm32.PA2
	UART_RX_PIN  = stm32.PA3
	I2C0_SCL_PIN = stm32.PB8
	I2C0_SDA_PIN = stm32.PB9
	SDA_PIN      = I2C0_SDA_PIN
	SCL_PIN      = I2C0_SCL_PIN

	SPI1_SCK_PIN = stm32.PA5
	SPI1_SDI_PIN = stm32.PA6
	SPI1_SDO_PIN = stm32.PA7
	SPI0_SCK_PIN = SPI1_SCK_PIN
	SPI0_SDI_PIN = SPI1_SDI_PIN
	SPI0_SDO_PIN = SPI1_SDO_PIN

	CAN1_TX_PIN = stm32.PA11
	CAN1_RX_PIN = stm32.PA12
	CAN2_TX_PIN = stm32.PD12
	CAN2_RX_PIN = stm32.PD13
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
