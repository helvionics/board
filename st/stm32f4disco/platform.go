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

// Board peripherals wired on the STM32F4-Discovery PCB.
var (
	_UART1 = stm32.UART{
		Buffer:            stm32.NewRingBuffer(),
		Bus:               reg.USART2,
		TxAltFuncSelector: stm32.AF7_USART1_2_3,
		RxAltFuncSelector: stm32.AF7_USART1_2_3,
	}
	UART1       = &_UART1
	DefaultUART = UART1

	SPI0 = &stm32.SPI{
		Bus:             reg.SPI1,
		AltFuncSelector: stm32.AF5_SPI1_SPI2,
	}
	SPI1 = SPI0

	I2C0 = &stm32.I2C{
		Bus:             reg.I2C1,
		AltFuncSelector: stm32.AF4_I2C1_2_3,
	}

	// Timers. TIM2 drives the runtime clock; see platformInit0.
	TIM1  = stm32.NewTIM1()
	TIM2  = stm32.NewTIM2()
	TIM3  = stm32.NewTIM3()
	TIM4  = stm32.NewTIM4()
	TIM5  = stm32.NewTIM5()
	TIM6  = stm32.NewTIM6()
	TIM7  = stm32.NewTIM7()
	TIM8  = stm32.NewTIM8()
	TIM9  = stm32.NewTIM9()
	TIM10 = stm32.NewTIM10()
	TIM11 = stm32.NewTIM11()
	TIM12 = stm32.NewTIM12()
	TIM13 = stm32.NewTIM13()
	TIM14 = stm32.NewTIM14()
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
	stm32.SetTickTimer(reg.TIM2)
	stm32.InitPlatform0()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	initConsole()
}

func init() {
	UART1.Interrupt = interrupt.New(reg.IRQ_USART2, _UART1.HandleInterrupt)
}
