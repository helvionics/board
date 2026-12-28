// Package board supports the LilyGO T3 V1.6.1 LoRa32 board with an
// ESP32-PICO-D4, 4 MB flash and an SX1276 or SX1278. Pins are from
// https://github.com/Xinyuan-LilyGO/LilyGo-LoRa-Series/blob/master/schematic/T3_V1.6.1.pdf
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
const Name = "lilygo/t3-v1.6.1"

// Header pins. IO34, IO35, IO36 and IO39 are input only. IO19, IO23, IO26, IO32
// and IO33 also go to the LoRa radio. Do not drive IO19, IO26, IO32 or IO33.
const (
	IO0  = esp32.GPIO0
	IO2  = esp32.GPIO2
	IO4  = esp32.GPIO4
	IO12 = esp32.GPIO12
	IO13 = esp32.GPIO13
	IO14 = esp32.GPIO14
	IO15 = esp32.GPIO15
	IO19 = esp32.GPIO19
	IO21 = esp32.GPIO21
	IO22 = esp32.GPIO22
	IO23 = esp32.GPIO23
	IO25 = esp32.GPIO25
	IO26 = esp32.GPIO26
	IO32 = esp32.GPIO32
	IO33 = esp32.GPIO33
	IO34 = esp32.GPIO34
	IO35 = esp32.GPIO35
	IO36 = esp32.GPIO36
	IO39 = esp32.GPIO39
)

// LED is the green LED, high is on.
const LED = esp32.GPIO25

// VBAT_SENSE is the battery voltage through a 100k/100k divider (R42/R43).
const VBAT_SENSE = esp32.GPIO35

// UART0 is wired to the USB bridge and the header. UART2 has no fixed pins:
// GPIO16 and GPIO17 are used by the ESP32-PICO-D4 flash (datasheet table 3).
// GPIO4 is also DAT1 of the microSD slot, unused in SPI mode.
const (
	UART0_TX_PIN = esp32.GPIO1
	UART0_RX_PIN = esp32.GPIO3
	UART2_TX_PIN = esp32.GPIO4
	UART2_RX_PIN = esp32.GPIO34
	UART_TX_PIN  = UART0_TX_PIN
	UART_RX_PIN  = UART0_RX_PIN
)

// I2C pins, shared with the SSD1306 OLED.
const (
	SDA_PIN = esp32.GPIO21
	SCL_PIN = esp32.GPIO22
)

// SPI pins, wired to the LoRa radio.
const (
	SPI_SCK_PIN = esp32.GPIO5
	SPI_SDO_PIN = esp32.GPIO27
	SPI_SDI_PIN = esp32.GPIO19
)

// LoRa radio pins.
const (
	LORA_SCK_PIN  = SPI_SCK_PIN
	LORA_SDO_PIN  = SPI_SDO_PIN
	LORA_SDI_PIN  = SPI_SDI_PIN
	LORA_CS_PIN   = esp32.GPIO18
	LORA_RST_PIN  = esp32.GPIO23
	LORA_DIO0_PIN = esp32.GPIO26
	LORA_DIO1_PIN = esp32.GPIO33
	LORA_DIO2_PIN = esp32.GPIO32
)

// MicroSD pins in SPI mode.
const (
	SDCARD_SCK_PIN = esp32.GPIO14
	SDCARD_SDO_PIN = esp32.GPIO15
	SDCARD_SDI_PIN = esp32.GPIO2
	SDCARD_CS_PIN  = esp32.GPIO13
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
	SPI3 = &esp32.SPI{Bus: reg.SPI3}

	PWM0 = esp32.NewLEDCPWM(0)
	PWM1 = esp32.NewLEDCPWM(1)
	PWM2 = esp32.NewLEDCPWM(2)
	PWM3 = esp32.NewLEDCPWM(3)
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
	initConsole()
	esp32.InitPlatform1()
}

func init() {
	UART0.Interrupt = interrupt.New(esp32.CPUInterruptFromUART0, _UART0.HandleInterrupt)
}
