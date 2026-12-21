package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/mcu/st/stm32"
)

// Name is the canonical board identifier.
const Name = "st/nucleo-h753zi"

const (
	A0 = stm32.PA3
	A1 = stm32.PC0
	A2 = stm32.PC3
	A3 = stm32.PB1
	A4 = stm32.PC2
	A5 = stm32.PF10

	D0  = stm32.PG9
	D1  = stm32.PG14
	D2  = stm32.PF15
	D3  = stm32.PE13
	D4  = stm32.PF14
	D5  = stm32.PE11
	D6  = stm32.PE9
	D7  = stm32.PF13
	D8  = stm32.PF12
	D9  = stm32.PD15
	D10 = stm32.PD14
	D11 = stm32.PA7
	D12 = stm32.PA6
	D13 = stm32.PA5
	D14 = stm32.PB9
	D15 = stm32.PB8

	LED_GREEN   = stm32.PB0
	LED_YELLOW  = stm32.PE1
	LED_RED     = stm32.PB14
	LED_BUILTIN = LED_GREEN
	LED         = LED_BUILTIN

	BUTTON_USER = stm32.PC13
	BUTTON      = BUTTON_USER

	UART_TX_PIN  = stm32.PD8
	UART_RX_PIN  = stm32.PD9
	SPI0_SCK_PIN = stm32.PA5
	SPI0_SDI_PIN = stm32.PA6
	SPI0_SDO_PIN = stm32.PA7
	I2C0_SCL_PIN = stm32.PB8
	I2C0_SDA_PIN = stm32.PB9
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
	stm32.SetHSEBypass(true)
}

//go:linkname boardInit1 go.helvionics.tech/soc/mcu/st/stm32.boardInit1
func boardInit1() {
	stm32.InitConsole(stm32.UART1, UART_TX_PIN, UART_RX_PIN)
}
