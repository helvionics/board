package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/mcu/espressif/esp32"
)

// Name is the canonical board identifier.
const Name = "seeed/xiao-esp32s3"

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
	UART_TX_PIN  = UART0_TX_PIN
	UART_RX_PIN  = UART0_RX_PIN

	SDA_PIN = esp32.GPIO5
	SCL_PIN = esp32.GPIO6

	SPI1_SCK_PIN  = esp32.GPIO7
	SPI1_MISO_PIN = esp32.GPIO8
	SPI1_MOSI_PIN = esp32.GPIO9
	SPI1_CS_PIN   = esp32.NoPin
	SPI2_SCK_PIN  = esp32.NoPin
	SPI2_MOSI_PIN = esp32.NoPin
	SPI2_MISO_PIN = esp32.NoPin
	SPI2_CS_PIN   = esp32.NoPin

	LED = esp32.GPIO21
)

// Onboard user LED on Seeed XIAO ESP32S3 is active-low.
func InitLED() {
	LED.Configure(esp32.PinConfig{Mode: esp32.PinOutput})
	LED.High()
}

func SetLED(on bool) { LED.Set(!on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

// Console is the active serial console interface selected by -serial={usb,uart,none}.
type Console = esp32.Console

// Serial returns the active board console.
func Serial() Console {
	return esp32.DefaultSerial()
}

//go:linkname boardInit0 go.helvionics.tech/soc/mcu/espressif/esp32.boardInit0
//go:noheap
func boardInit0() {}

//go:linkname boardInit1 go.helvionics.tech/soc/mcu/espressif/esp32.boardInit1
func boardInit1() {
	esp32.InitConsole(UART0_TX_PIN, UART0_RX_PIN)
}
