package board

import (
	"runtime/volatile"
	_ "unsafe"

	"github.com/helvionics/soc/rp2"
)

const (
	D4  = rp2.GPIO6
	D5  = rp2.GPIO7
	D6  = rp2.GPIO8
	D9  = rp2.GPIO9
	D10 = rp2.GPIO10
	D11 = rp2.GPIO11
	D12 = rp2.GPIO12
	D13 = rp2.GPIO13
	D24 = rp2.GPIO24
	D25 = rp2.GPIO25

	A0 = rp2.GPIO26
	A1 = rp2.GPIO27
	A2 = rp2.GPIO28
	A3 = rp2.GPIO29

	LED = rp2.GPIO13

	I2C0_SDA_PIN = rp2.GPIO24
	I2C0_SCL_PIN = rp2.GPIO25
	I2C1_SDA_PIN = rp2.GPIO2
	I2C1_SCL_PIN = rp2.GPIO3
	SDA_PIN      = I2C1_SDA_PIN
	SCL_PIN      = I2C1_SCL_PIN

	SPI0_SCK_PIN = rp2.GPIO18
	SPI0_SDO_PIN = rp2.GPIO19
	SPI0_SDI_PIN = rp2.GPIO20
	SPI1_SCK_PIN = rp2.GPIO10
	SPI1_SDO_PIN = rp2.GPIO11
	SPI1_SDI_PIN = rp2.GPIO12

	UART0_TX_PIN = rp2.GPIO0
	UART0_RX_PIN = rp2.GPIO1
	UART1_TX_PIN = rp2.GPIO8
	UART1_RX_PIN = rp2.GPIO9
)

func InitLED() {
	LED.Configure(rp2.PinConfig{Mode: rp2.PinOutput})
	LED.Low()
}

func SetLED(on bool) { LED.Set(on) }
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
