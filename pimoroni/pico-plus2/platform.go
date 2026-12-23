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
const Name = "pimoroni/pico-plus2"

const (
	GP0  = rp2.GPIO0
	GP1  = rp2.GPIO1
	GP2  = rp2.GPIO2
	GP3  = rp2.GPIO3
	GP4  = rp2.GPIO4
	GP5  = rp2.GPIO5
	GP6  = rp2.GPIO6
	GP7  = rp2.GPIO7
	GP8  = rp2.GPIO8
	GP9  = rp2.GPIO9
	GP10 = rp2.GPIO10
	GP11 = rp2.GPIO11
	GP12 = rp2.GPIO12
	GP13 = rp2.GPIO13
	GP14 = rp2.GPIO14
	GP15 = rp2.GPIO15
	GP16 = rp2.GPIO16
	GP17 = rp2.GPIO17
	GP18 = rp2.GPIO18
	GP19 = rp2.GPIO19
	GP20 = rp2.GPIO20
	GP21 = rp2.GPIO21
	GP22 = rp2.GPIO22
	GP26 = rp2.GPIO26
	GP27 = rp2.GPIO27
	GP28 = rp2.GPIO28
	GP32 = rp2.GPIO32
	GP33 = rp2.GPIO33
	GP34 = rp2.GPIO34
	GP35 = rp2.GPIO35
	GP36 = rp2.GPIO36

	LED = rp2.GPIO25

	I2C0_SDA_PIN = GP4
	I2C0_SCL_PIN = GP5
	I2C1_SDA_PIN = GP2
	I2C1_SCL_PIN = GP3

	SPI0_SCK_PIN = rp2.GPIO18
	SPI0_SDO_PIN = rp2.GPIO19
	SPI0_SDI_PIN = rp2.GPIO16
	SPI1_SCK_PIN = rp2.GPIO10
	SPI1_SDO_PIN = rp2.GPIO11
	SPI1_SDI_PIN = rp2.GPIO12

	UART0_TX_PIN = rp2.GPIO0
	UART0_RX_PIN = rp2.GPIO1
	UART1_TX_PIN = rp2.GPIO8
	UART1_RX_PIN = rp2.GPIO9
	UART_TX_PIN  = UART0_TX_PIN
	UART_RX_PIN  = UART0_RX_PIN
)

// Board peripherals wired on the Pimoroni Pico Plus 2 PCB.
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

	PWM0  = rp2.NewPWM(0)
	PWM1  = rp2.NewPWM(1)
	PWM2  = rp2.NewPWM(2)
	PWM3  = rp2.NewPWM(3)
	PWM4  = rp2.NewPWM(4)
	PWM5  = rp2.NewPWM(5)
	PWM6  = rp2.NewPWM(6)
	PWM7  = rp2.NewPWM(7)
	PWM8  = rp2.NewPWM(8)
	PWM9  = rp2.NewPWM(9)
	PWM10 = rp2.NewPWM(10)
	PWM11 = rp2.NewPWM(11)
)

func InitLED() {
	LED.Configure(rp2.PinConfig{Mode: rp2.PinOutput})
	LED.Low()
}

func SetLED(on bool) { LED.Set(on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

// Console is the active serial console interface selected by -serial={usb,uart,none}.
type Console = hal.Console

// Serial returns the active board console.
func Serial() Console {
	return console.Get()
}

//go:linkname platformInit0 runtime.platformInit0
//go:noheap
func platformInit0() {
	rp2.SetPSRAMCSPin(rp2.GPIO47)
	rp2.InitPlatform0()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	usb.DefaultVendorID = 0x2E8A
	usb.DefaultProductID = 0x000F
	usb.DefaultManufacturer = "Pimoroni"
	usb.DefaultProduct = "Pico Plus2"
	initConsole()
	rp2.InitPlatform1()
}

func init() {
	UART0.Interrupt = interrupt.New(reg.IRQ_UART0_IRQ, _UART0.HandleInterrupt)
	UART1.Interrupt = interrupt.New(reg.IRQ_UART1_IRQ, _UART1.HandleInterrupt)
}
