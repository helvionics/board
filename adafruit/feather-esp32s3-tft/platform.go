package board

import (
	"runtime/volatile"
	_ "unsafe"

	"github.com/helvionics/soc/esp32"
)

const (
	D5  = esp32.GPIO5
	D6  = esp32.GPIO6
	D9  = esp32.GPIO9
	D10 = esp32.GPIO10
	D11 = esp32.GPIO11
	D12 = esp32.GPIO12
	D13 = esp32.GPIO13

	A0 = esp32.GPIO18
	A1 = esp32.GPIO17
	A2 = esp32.GPIO16
	A3 = esp32.GPIO15
	A4 = esp32.GPIO14
	A5 = esp32.GPIO8

	BUTTON = esp32.GPIO0
	LED    = D13

	SCL_PIN = esp32.GPIO41
	SDA_PIN = esp32.GPIO42

	SPI1_SCK_PIN  = esp32.GPIO36
	SPI1_MOSI_PIN = esp32.GPIO35
	SPI1_MISO_PIN = esp32.GPIO37

	TFT_I2C_POWER = esp32.GPIO21
	TFT_CS        = esp32.GPIO7
	TFT_DC        = esp32.GPIO39
	TFT_RESET     = esp32.GPIO40
	TFT_BACKLIGHT = esp32.GPIO45

	NEOPIXEL       = esp32.GPIO33
	NEOPIXEL_POWER = esp32.GPIO34

	UART0_TX_PIN = esp32.GPIO1
	UART0_RX_PIN = esp32.GPIO2
)

func InitLED() {
	LED.Configure(esp32.PinConfig{Mode: esp32.PinOutput})
	LED.Low()
}

func SetLED(on bool) { LED.Set(on) }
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
