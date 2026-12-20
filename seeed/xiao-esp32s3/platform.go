package board

import (
	"runtime/volatile"
	_ "unsafe"

	"github.com/helvionics/soc/esp32"
)

const (
	D0  = esp32.GPIO1
	D1  = esp32.GPIO2
	D2  = esp32.GPIO3
	D3  = esp32.GPIO4
	D4  = esp32.GPIO5
	D5  = esp32.GPIO6
	D6  = esp32.GPIO43
	D7  = esp32.GPIO44
	D8  = esp32.GPIO7
	D9  = esp32.GPIO8
	D10 = esp32.GPIO9

	A0 = esp32.GPIO1
	A1 = esp32.GPIO2
	A2 = esp32.GPIO3
	A3 = esp32.GPIO4

	UART0_TX_PIN = esp32.GPIO43
	UART0_RX_PIN = esp32.GPIO44

	SDA_PIN = esp32.GPIO5
	SCL_PIN = esp32.GPIO6

	SPI1_SCK_PIN  = esp32.GPIO7
	SPI1_MISO_PIN = esp32.GPIO8
	SPI1_MOSI_PIN = esp32.GPIO9

	LED = esp32.GPIO21
)

// Onboard user LED on Seeed XIAO ESP32S3 is active-low.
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
