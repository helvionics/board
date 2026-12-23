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

// Board peripherals wired on the Nucleo-H753ZI PCB.
var (
	_UART1 = stm32.UART{
		Buffer:            stm32.NewRingBuffer(),
		Bus:               reg.USART3,
		TxAltFuncSelector: 7,
		RxAltFuncSelector: 7,
	}
	UART1       = &_UART1
	DefaultUART = UART1

	SPI1 = &stm32.SPI{
		Bus:             reg.SPI1,
		AltFuncSelector: stm32.AF5_SPI1_2_3_4_5_6_I2S,
	}
	SPI0 = SPI1

	I2C1 = &stm32.I2C{
		Bus:             reg.I2C1,
		AltFuncSelector: stm32.AF4_I2C1_2_3_4_USART1,
	}
	I2C0 = I2C1

	// Timers. TIM3 drives the runtime clock; see platformInit0.
	TIM1 = stm32.NewTIM1()
	TIM2 = stm32.NewTIM2()
	TIM3 = stm32.NewTIM3()
	TIM4 = stm32.NewTIM4()
	TIM5 = stm32.NewTIM5()
	TIM8 = stm32.NewTIM8()

	WindowWatchdog = stm32.NewWindowWatchdog()
)

// Console is the active serial console interface selected by -serial={usb,uart,none}.
type Console = hal.Console

// Serial returns the active board console.
func Serial() Console {
	return console.Get()
}

//go:linkname platformInit0 runtime.platformInit0
//go:noheap
func platformInit0() {
	stm32.SetXtalHz(8_000_000)
	stm32.SetHSEBypass(true)
	stm32.SetTickTimer(reg.TIM3)
	stm32.InitPlatform0()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	initConsole()
}

func init() {
	UART1.Interrupt = interrupt.New(reg.IRQ_USART3, _UART1.HandleInterrupt)
}
