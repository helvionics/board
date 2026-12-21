package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/mcu/st/stm32"
)

// Name is the canonical board identifier.
const Name = "st/stm32f4disco"

const (
	LED1        = LED_GREEN
	LED2        = LED_ORANGE
	LED3        = LED_RED
	LED4        = LED_BLUE
	LED_GREEN   = stm32.PD12
	LED_ORANGE  = stm32.PD13
	LED_RED     = stm32.PD14
	LED_BLUE    = stm32.PD15
	LED_BUILTIN = LED_GREEN
	LED         = LED_BUILTIN

	BUTTON = stm32.PA0

	ADC0  = stm32.PA0
	ADC1  = stm32.PA1
	ADC2  = stm32.PA2
	ADC3  = stm32.PA3
	ADC4  = stm32.PA4
	ADC5  = stm32.PA5
	ADC6  = stm32.PA6
	ADC7  = stm32.PA7
	ADC8  = stm32.PB0
	ADC9  = stm32.PB1
	ADC10 = stm32.PC0
	ADC11 = stm32.PC1
	ADC12 = stm32.PC2
	ADC13 = stm32.PC3
	ADC14 = stm32.PC4
	ADC15 = stm32.PC5

	UART_TX_PIN = stm32.PA2
	UART_RX_PIN = stm32.PA3

	SPI1_SCK_PIN = stm32.PA5
	SPI1_SDI_PIN = stm32.PA6
	SPI1_SDO_PIN = stm32.PA7
	SPI0_SCK_PIN = SPI1_SCK_PIN
	SPI0_SDI_PIN = SPI1_SDI_PIN
	SPI0_SDO_PIN = SPI1_SDO_PIN

	MEMS_ACCEL_CS   = stm32.PE3
	MEMS_ACCEL_INT1 = stm32.PE0
	MEMS_ACCEL_INT2 = stm32.PE1

	I2C0_SCL_PIN = stm32.PB6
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
}

//go:linkname boardInit1 go.helvionics.tech/soc/mcu/st/stm32.boardInit1
func boardInit1() {
	stm32.InitConsole(stm32.UART1, UART_TX_PIN, UART_RX_PIN)
}
