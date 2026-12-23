package board

import (
	"runtime/interrupt"
	_ "unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/st/stm32"
	"go.helvionics.tech/soc/mcu/st/stm32/reg"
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

// Board peripherals wired on the Nucleo-L432KC PCB.
var (
	_UART1 = stm32.UART{
		Buffer:            stm32.NewRingBuffer(),
		Bus:               reg.USART2,
		TxAltFuncSelector: 7,
		RxAltFuncSelector: 3,
	}
	UART1       = &_UART1
	DefaultUART = UART1

	I2C1 = &stm32.I2C{
		Bus:             reg.I2C1,
		AltFuncSelector: 4,
	}
	I2C0 = I2C1

	SPI1 = &stm32.SPI{
		Bus:             reg.SPI1,
		AltFuncSelector: 5,
	}
	SPI0 = SPI1

	// Timers. TIM15 drives the runtime clock; see platformInit0.
	TIM1  = stm32.NewTIM1()
	TIM2  = stm32.NewTIM2()
	TIM6  = stm32.NewTIM6()
	TIM7  = stm32.NewTIM7()
	TIM15 = stm32.NewTIM15()
	TIM16 = stm32.NewTIM16()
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
	stm32.SetTickTimer(reg.TIM15)
	stm32.InitPlatform0()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	initConsole()
}

func init() {
	UART1.Interrupt = interrupt.New(reg.IRQ_USART2, _UART1.HandleInterrupt)
}
