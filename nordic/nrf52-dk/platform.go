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
const Name = "nordic/nrf52-dk"

const (
	LED         = nrf52.Pin(17)
	BUTTON      = nrf52.Pin(13)
	UART_TX_PIN = nrf52.Pin(6)
	UART_RX_PIN = nrf52.Pin(8)
	SDA_PIN     = nrf52.Pin(26)
	SCL_PIN     = nrf52.Pin(27)

	SPI0_SCK_PIN = nrf52.Pin(25)
	SPI0_SDO_PIN = nrf52.Pin(23)
	SPI0_SDI_PIN = nrf52.Pin(24)
)

func InitLED() {
	LED.Configure(nrf52.PinConfig{Mode: nrf52.PinOutput})
	LED.High()
}

func SetLED(on bool) { LED.Set(!on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

// Board peripherals wired on this PCB.
var (
	_UART0      = nrf52.UART{Buffer: nrf52.NewRingBuffer()}
	UART0       = &_UART0
	DefaultUART = UART0
	I2C0        = &nrf52.I2C{Bus: reg.TWI0}
	SPI0        = nrf52.NewSPI(reg.SPIM0)

	I2S0 = &nrf52.I2S{Bus: reg.I2S}

	PWM0 = &nrf52.PWM{PWM: reg.PWM0}
	PWM1 = &nrf52.PWM{PWM: reg.PWM1}
	PWM2 = &nrf52.PWM{PWM: reg.PWM2}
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
	nrf52.SetHasLowFrequencyCrystal(true)
	nrf52.InitPlatform0()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	initConsole()
}

func init() {
	UART0.Interrupt = interrupt.New(reg.IRQ_UART0, _UART0.HandleInterrupt)
}
