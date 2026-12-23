package board

import (
	"runtime/interrupt"
	_ "unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/espressif/esp32"
	"go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

// Name is the canonical board identifier.
const Name = "waveshare/esp32p4-module-devkit"

// Pin assignments for the Waveshare ESP32-P4-Module-DEV-KIT (SKU 30560).
// https://www.waveshare.com/wiki/ESP32-P4-Module-DEV-KIT
const (
	// No dedicated user LED on the PCB; GPIO2 is a free 3.3V pin on the 40-pin header.
	LED = esp32.GPIO2

	// Onboard BOOT button (active-low, also shared with RMII TXD1).
	BUTTON = esp32.GPIO35

	// Primary shared I2C bus (40-pin header pins 3 & 5, ES8311 codec, touch/camera).
	SDA_PIN = esp32.GPIO7
	SCL_PIN = esp32.GPIO8

	// Default UART0 console routed to the onboard CH343P USB-to-UART bridge.
	UART0_TX_PIN = esp32.GPIO37
	UART0_RX_PIN = esp32.GPIO38
	UART_TX_PIN  = UART0_TX_PIN
	UART_RX_PIN  = UART0_RX_PIN
)

func InitLED() {
	LED.Configure(esp32.PinConfig{Mode: esp32.PinOutput})
	LED.Low()
}

func SetLED(on bool) { LED.Set(on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

// Board peripherals wired on this PCB.
var (
	_UART0      = esp32.UART{Buffer: esp32.NewRingBuffer(), Bus: reg.UART0}
	UART0       = &_UART0
	DefaultUART = UART0
	I2C0        = &esp32.I2C{Bus: reg.I2C0}
	I2C1        = &esp32.I2C{Bus: reg.I2C1}

	SPI2 = &esp32.SPI{Bus: reg.SPI2}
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
	esp32.InitPlatform0()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	esp32.InitPlatform1()
	initConsole()
	esp32.CheckPSRAM()
}

func init() {
	UART0.Interrupt = interrupt.New(esp32.CPUInterruptFromUART0, _UART0.HandleInterrupt)
}
