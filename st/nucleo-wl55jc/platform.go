package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/mcu/st/stm32"
)

// Name is the canonical board identifier.
const Name = "st/nucleo-wl55jc"

const (
	LED_BLUE  = stm32.PB15
	LED_GREEN = stm32.PB9
	LED_RED   = stm32.PB11
	LED       = LED_RED

	BTN1   = stm32.PA0
	BTN2   = stm32.PA1
	BTN3   = stm32.PC6
	BUTTON = BTN1

	SPI0_NSS_PIN = stm32.PA4
	SPI0_SCK_PIN = stm32.PA5
	SPI0_SDO_PIN = stm32.PA6
	SPI0_SDI_PIN = stm32.PA7

	UART1_TX_PIN = stm32.PB6
	UART1_RX_PIN = stm32.PB7
	UART2_TX_PIN = stm32.PA2
	UART2_RX_PIN = stm32.PA3
	UART_TX_PIN  = UART2_TX_PIN
	UART_RX_PIN  = UART2_RX_PIN

	I2C1_SCL_PIN = stm32.PA9
	I2C1_SDA_PIN = stm32.PA10
	I2C2_SCL_PIN = stm32.PA12
	I2C2_SDA_PIN = stm32.PA11
	I2C0_SDA_PIN = I2C1_SDA_PIN
	I2C0_SCL_PIN = I2C1_SCL_PIN
	SDA_PIN      = I2C0_SDA_PIN
	SCL_PIN      = I2C0_SCL_PIN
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
	stm32.InitConsole(stm32.UART0, UART_TX_PIN, UART_RX_PIN)
}
