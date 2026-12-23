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

// Board peripherals wired on the Nucleo-WL55JC PCB.
var (
	_UART0 = stm32.UART{
		Buffer:            stm32.NewRingBuffer(),
		Bus:               reg.USART2,
		TxAltFuncSelector: 7,
		RxAltFuncSelector: 7,
	}
	UART0  = &_UART0
	_UART1 = stm32.UART{
		Buffer:            stm32.NewRingBuffer(),
		Bus:               reg.USART1,
		TxAltFuncSelector: 7,
		RxAltFuncSelector: 7,
	}
	UART1       = &_UART1
	DefaultUART = UART0

	I2C1 = &stm32.I2C{
		Bus:             reg.I2C1,
		AltFuncSelector: 4,
	}
	I2C2 = &stm32.I2C{
		Bus:             reg.I2C2,
		AltFuncSelector: 4,
	}
	I2C0 = I2C1

	SPI3 = &stm32.SPI{
		Bus: reg.SPI3,
	}

	// Timers. TIM1 drives the runtime clock; see platformInit0.
	TIM1  = stm32.NewTIM1()
	TIM2  = stm32.NewTIM2()
	TIM16 = stm32.NewTIM16()
	TIM17 = stm32.NewTIM17()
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
	stm32.SetTickTimer(reg.TIM1)
	stm32.InitPlatform0()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	initConsole()
}

func init() {
	UART0.Interrupt = interrupt.New(reg.IRQ_USART2, _UART0.HandleInterrupt)
	UART1.Interrupt = interrupt.New(reg.IRQ_USART1, _UART1.HandleInterrupt)
}
