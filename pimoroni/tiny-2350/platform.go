package board

import (
	"runtime/interrupt"
	_ "unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/hal/usb"
	"go.helvionics.tech/soc/mcu/raspberrypi/rp2"
	"go.helvionics.tech/soc/mcu/raspberrypi/rp2/reg"
)

// Name is the canonical board identifier.
const Name = "pimoroni/tiny-2350"

const (
	GP0  = rp2.GPIO0
	GP1  = rp2.GPIO1
	GP2  = rp2.GPIO2
	GP3  = rp2.GPIO3
	GP4  = rp2.GPIO4
	GP5  = rp2.GPIO5
	GP6  = rp2.GPIO6
	GP7  = rp2.GPIO7
	GP12 = rp2.GPIO12
	GP13 = rp2.GPIO13
	GP18 = rp2.GPIO18
	GP19 = rp2.GPIO19
	GP20 = rp2.GPIO20
	GP26 = rp2.GPIO26
	GP27 = rp2.GPIO27
	GP28 = rp2.GPIO28
	GP29 = rp2.GPIO29

	// Onboard active-low RGB LED pins on Pimoroni Tiny 2350.
	LED_RED   = rp2.GPIO18
	LED_GREEN = rp2.GPIO19
	LED_BLUE  = rp2.GPIO20
	LED       = LED_RED

	I2C0_SDA_PIN = GP12
	I2C0_SCL_PIN = GP13
	I2C1_SDA_PIN = GP2
	I2C1_SCL_PIN = GP3

	SPI0_SCK_PIN = rp2.GPIO6
	SPI0_SDO_PIN = rp2.GPIO7
	SPI0_SDI_PIN = rp2.GPIO4
	SPI1_SCK_PIN = rp2.GPIO26
	SPI1_SDO_PIN = rp2.GPIO27
	SPI1_SDI_PIN = rp2.GPIO28

	UART0_TX_PIN = rp2.GPIO0
	UART0_RX_PIN = rp2.GPIO1
	UART1_TX_PIN = rp2.GPIO4
	UART1_RX_PIN = rp2.GPIO5
	UART_TX_PIN  = UART0_TX_PIN
	UART_RX_PIN  = UART0_RX_PIN
)

// Board peripherals wired on the Pimoroni Tiny 2350 PCB.
var (
	_UART0      = rp2.UART{Buffer: rp2.NewRingBuffer(), Bus: reg.UART0}
	UART0       = &_UART0
	_UART1      = rp2.UART{Buffer: rp2.NewRingBuffer(), Bus: reg.UART1}
	UART1       = &_UART1
	DefaultUART = UART0

	I2C0 = &rp2.I2C{Bus: reg.I2C0}
	I2C1 = &rp2.I2C{Bus: reg.I2C1}

	SPI0 = &rp2.SPI{Bus: reg.SPI0}
	SPI1 = &rp2.SPI{Bus: reg.SPI1}

	PWM0 = rp2.NewPWM(0)
	PWM1 = rp2.NewPWM(1)
	PWM2 = rp2.NewPWM(2)
	PWM3 = rp2.NewPWM(3)
	PWM4 = rp2.NewPWM(4)
	PWM5 = rp2.NewPWM(5)
	PWM6 = rp2.NewPWM(6)
	PWM7 = rp2.NewPWM(7)
)

// InitLED configures the onboard RGB LED pins (active-low) as outputs, initially off.
func InitLED() {
	for _, pin := range [3]rp2.Pin{LED_RED, LED_GREEN, LED_BLUE} {
		pin.Configure(rp2.PinConfig{Mode: rp2.PinOutput})
		pin.High()
	}
}

// SetLED drives the onboard user LED (active-low) on (true) or off (false).
func SetLED(on bool) {
	LED.Set(!on)
}

// ToggleLED toggles the onboard user LED.
func ToggleLED() {
	LED.Set(!LED.Get())
}

// Console is the active serial console interface selected by -serial={usb,uart,none}.
type Console = hal.Console

// Serial returns the active board console.
func Serial() Console {
	return console.Get()
}

//go:linkname platformInit0 runtime.platformInit0
//go:noheap
func platformInit0() {
	rp2.InitPlatform0()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	usb.DefaultVendorID = 0x2E8A
	usb.DefaultProductID = 0x000F
	usb.DefaultManufacturer = "Pimoroni"
	usb.DefaultProduct = "Tiny2350"
	initConsole()
	rp2.InitPlatform1()
}

func init() {
	UART0.Interrupt = interrupt.New(reg.IRQ_UART0_IRQ, _UART0.HandleInterrupt)
	UART1.Interrupt = interrupt.New(reg.IRQ_UART1_IRQ, _UART1.HandleInterrupt)
}
