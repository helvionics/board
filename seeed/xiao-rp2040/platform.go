package board

import (
	"runtime/volatile"
	_ "unsafe"

	"github.com/helvionics/soc/rp2"
)

const (
	D0  = rp2.GPIO26
	D1  = rp2.GPIO27
	D2  = rp2.GPIO28
	D3  = rp2.GPIO29
	D4  = rp2.GPIO6
	D5  = rp2.GPIO7
	D6  = rp2.GPIO0
	D7  = rp2.GPIO1
	D8  = rp2.GPIO2
	D9  = rp2.GPIO4
	D10 = rp2.GPIO3

	A0 = D0
	A1 = D1
	A2 = D2
	A3 = D3

	NEOPIXEL       = rp2.GPIO12
	NEOPIXEL_POWER = rp2.GPIO11

	LED       = rp2.GPIO17
	LED_RED   = rp2.GPIO17
	LED_GREEN = rp2.GPIO16
	LED_BLUE  = rp2.GPIO25

	I2C0_SDA_PIN = D2
	I2C0_SCL_PIN = D3
	I2C1_SDA_PIN = D4
	I2C1_SCL_PIN = D5

	SPI0_SCK_PIN = D8
	SPI0_SDO_PIN = D10
	SPI0_SDI_PIN = D9

	UART0_TX_PIN = rp2.GPIO0
	UART0_RX_PIN = rp2.GPIO1
)

// Onboard RGB LED on Seeed XIAO RP2040 is active-low.
func InitLED() {
	for _, pin := range [3]rp2.Pin{LED_RED, LED_GREEN, LED_BLUE} {
		pin.Configure(rp2.PinConfig{Mode: rp2.PinOutput})
		pin.High()
	}
}

func SetLED(on bool) { LED.Set(!on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

var consoleReady volatile.Register32

//go:linkname boardInit0 github.com/helvionics/soc/rp2.boardInit0
//go:noheap
func boardInit0() {}

//go:linkname boardInit1 github.com/helvionics/soc/rp2.boardInit1
func boardInit1() {
	rp2.UART0.Configure(rp2.UARTConfig{TX: UART0_TX_PIN, RX: UART0_RX_PIN})
	consoleReady.Set(1)
}

//go:linkname putchar runtime.putchar
func putchar(c byte) {
	if consoleReady.Get() == 0 {
		return
	}
	_ = rp2.UART0.WriteByte(c)
}

//go:linkname getchar runtime.getchar
func getchar() byte {
	for {
		if consoleReady.Get() != 0 {
			if b, err := rp2.UART0.ReadByte(); err == nil {
				return b
			}
		}
		consoleYield()
	}
}

//go:linkname buffered runtime.buffered
func buffered() int {
	if consoleReady.Get() == 0 {
		return 0
	}
	return rp2.UART0.Buffered()
}
