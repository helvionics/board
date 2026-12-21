package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/mcu/espressif/esp32"
)

// Name is the canonical board identifier.
const Name = "espressif/esp32s3-generic"

const (
	LED = esp32.GPIO48

	SDA_PIN = esp32.NoPin
	SCL_PIN = esp32.NoPin

	SPI1_SCK_PIN  = esp32.NoPin
	SPI1_MOSI_PIN = esp32.NoPin
	SPI1_MISO_PIN = esp32.NoPin
	SPI1_CS_PIN   = esp32.NoPin
	SPI2_SCK_PIN  = esp32.NoPin
	SPI2_MOSI_PIN = esp32.NoPin
	SPI2_MISO_PIN = esp32.NoPin
	SPI2_CS_PIN   = esp32.NoPin

	UART0_TX_PIN = esp32.GPIO43
	UART0_RX_PIN = esp32.GPIO44
	UART_TX_PIN  = UART0_TX_PIN
	UART_RX_PIN  = UART0_RX_PIN
)

func InitLED() {
	LED.Configure(esp32.PinConfig{Mode: esp32.PinOutput})
	LED.Low()
}

func SetLED(on bool) { LED.Set(on) }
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
	esp32.InitConsole(esp32.GPIO43, esp32.GPIO44)
}
