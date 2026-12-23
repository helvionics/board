package board

import (
	"runtime/interrupt"
	_ "unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/nordic/nrf52"
	"go.helvionics.tech/soc/mcu/nordic/nrf52/reg"
)

// Name is the canonical board identifier.
const Name = "bbc/microbit-v2"

const (
	LED         = nrf52.P0_21
	LED_COL_1   = nrf52.P0_28
	BUTTON      = nrf52.P0_14
	UART_TX_PIN = nrf52.P0_06
	UART_RX_PIN = nrf52.P1_08
	SDA_PIN     = nrf52.P0_16
	SCL_PIN     = nrf52.P0_08

	SPI0_SCK_PIN = nrf52.P0_17
	SPI0_SDO_PIN = nrf52.P0_13
	SPI0_SDI_PIN = nrf52.P0_01
)

func InitLED() {
	LED_COL_1.Configure(nrf52.PinConfig{Mode: nrf52.PinOutput})
	LED_COL_1.Low()
	LED.Configure(nrf52.PinConfig{Mode: nrf52.PinOutput})
	LED.Low()
}

func SetLED(on bool) { LED.Set(on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

// Board peripherals wired on this PCB.
var (
	_UART0      = nrf52.UART{Buffer: nrf52.NewRingBuffer()}
	UART0       = &_UART0
	DefaultUART = UART0
	I2C0        = &nrf52.I2C{Bus: reg.TWIM0, BusT: reg.TWIS0}
	SPI0        = nrf52.NewSPI(reg.SPIM0)

	I2S0 = &nrf52.I2S{Bus: reg.I2S}

	PWM0 = &nrf52.PWM{PWM: reg.PWM0}
	PWM1 = &nrf52.PWM{PWM: reg.PWM1}
	PWM2 = &nrf52.PWM{PWM: reg.PWM2}
	PWM3 = &nrf52.PWM{PWM: reg.PWM3}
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
	nrf52.InitPlatform0()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	initConsole()
}

func init() {
	UART0.Interrupt = interrupt.New(reg.IRQ_UART0, _UART0.HandleInterrupt)
}
