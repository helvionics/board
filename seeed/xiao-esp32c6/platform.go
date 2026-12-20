package board

import (
	"runtime/volatile"
	_ "unsafe"

	"github.com/helvionics/soc/esp32"
)

const (
	D0  = esp32.GPIO0
	D1  = esp32.GPIO1
	D2  = esp32.GPIO2
	D3  = esp32.GPIO21
	D4  = esp32.GPIO22
	D5  = esp32.GPIO23
	D6  = esp32.GPIO16
	D7  = esp32.GPIO17
	D8  = esp32.GPIO19
	D9  = esp32.GPIO20
	D10 = esp32.GPIO18

	A0 = esp32.GPIO0
	A1 = esp32.GPIO1
	A2 = esp32.GPIO2

	UART0_TX_PIN = esp32.GPIO16
	UART0_RX_PIN = esp32.GPIO17

	SDA_PIN = esp32.GPIO22
	SCL_PIN = esp32.GPIO23

	SPI_SCK_PIN = esp32.GPIO19
	SPI_SDI_PIN = esp32.GPIO20
	SPI_SDO_PIN = esp32.GPIO18

	LED = esp32.GPIO15
)

// Onboard yellow LED on Seeed XIAO ESP32C6 is active-low.
func InitLED() {
	LED.Configure(esp32.PinConfig{Mode: esp32.PinOutput})
	LED.High()
}

func SetLED(on bool) { LED.Set(!on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

var consoleReady volatile.Register32

//go:linkname boardInit0 github.com/helvionics/soc/esp32.boardInit0
//go:noheap
func boardInit0() {}

//go:linkname boardInit1 github.com/helvionics/soc/esp32.boardInit1
func boardInit1() {
	esp32.UART0.Configure(esp32.UARTConfig{TX: UART0_TX_PIN, RX: UART0_RX_PIN})
	consoleReady.Set(1)
}

//go:linkname putchar runtime.putchar
func putchar(c byte) {
	if consoleReady.Get() == 0 {
		return
	}
	_ = esp32.UART0.WriteByte(c)
}

//go:linkname getchar runtime.getchar
func getchar() byte {
	for {
		if consoleReady.Get() != 0 {
			if b, err := esp32.UART0.ReadByte(); err == nil {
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
	return esp32.UART0.Buffered()
}
