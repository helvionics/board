package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/hal/usb"
	"go.helvionics.tech/soc/mcu/nordic/nrf52"
)

// Name is the canonical board identifier.
const Name = "seeed/xiao-nrf52840"

const (
	D0  = nrf52.P0_02
	D1  = nrf52.P0_03
	D2  = nrf52.P0_28
	D3  = nrf52.P0_29
	D4  = nrf52.P0_04
	D5  = nrf52.P0_05
	D6  = nrf52.P1_11
	D7  = nrf52.P1_12
	D8  = nrf52.P1_13
	D9  = nrf52.P1_14
	D10 = nrf52.P1_15

	A0 = nrf52.P0_02
	A1 = nrf52.P0_03
	A2 = nrf52.P0_28
	A3 = nrf52.P0_29
	A4 = nrf52.P0_04
	A5 = nrf52.P0_05

	LED       = LED_CHG
	LED1      = LED_RED
	LED2      = LED_GREEN
	LED3      = LED_BLUE
	LED_CHG   = nrf52.P0_17
	LED_RED   = nrf52.P0_26
	LED_GREEN = nrf52.P0_30
	LED_BLUE  = nrf52.P0_06

	BUTTON = D0

	UART_TX_PIN = nrf52.P1_11
	UART_RX_PIN = nrf52.P1_12

	// Defaults to internal I2C1, matching upstream board_xiao-ble.go.
	SDA_PIN  = SDA1_PIN
	SCL_PIN  = SCL1_PIN
	SDA0_PIN = nrf52.P0_04
	SCL0_PIN = nrf52.P0_05
	SDA1_PIN = nrf52.P0_07
	SCL1_PIN = nrf52.P0_27

	SPI0_SCK_PIN = nrf52.P1_13
	SPI0_SDO_PIN = nrf52.P1_14
	SPI0_SDI_PIN = nrf52.P1_15

	LSM_PWR = nrf52.P1_08
	LSM_INT = nrf52.P0_11

	MIC_PWR = nrf52.P1_10
	MIC_CLK = nrf52.P1_00
	MIC_DIN = nrf52.P0_16
)

var DefaultUART = nrf52.UART0

func InitLED() {
	LED.Configure(nrf52.PinConfig{Mode: nrf52.PinOutput})
	LED.High()
}

func SetLED(on bool) { LED.Set(!on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

// Console is the active serial console interface selected by -serial={usb,uart,none}.
type Console = nrf52.Console

// Serial returns the active board console.
func Serial() Console {
	return nrf52.DefaultSerial()
}

//go:linkname boardInit0 go.helvionics.tech/soc/mcu/nordic/nrf52.boardInit0
//go:noheap
func boardInit0() {
	nrf52.SetHasLowFrequencyCrystal(true)
}

//go:linkname boardInit1 go.helvionics.tech/soc/mcu/nordic/nrf52.boardInit1
func boardInit1() {
	usb.DefaultVendorID = 0x2886
	usb.DefaultProductID = 0x8045
	usb.DefaultManufacturer = "Seeed"
	usb.DefaultProduct = "XIAO nRF52840 Sense"
	nrf52.InitConsole(UART_TX_PIN, UART_RX_PIN)
}
