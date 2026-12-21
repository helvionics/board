package board

import (
	_ "unsafe"

	"go.helvionics.tech/soc/hal/usb"
	"go.helvionics.tech/soc/mcu/nordic/nrf52"
)

// Name is the canonical board identifier.
const Name = "adafruit/feather-nrf52840"

const (
	D0  = nrf52.P0_25
	D1  = nrf52.P0_24
	D2  = nrf52.P0_10
	D3  = nrf52.P1_15
	D4  = nrf52.P1_10
	D5  = nrf52.P1_08
	D6  = nrf52.P0_07
	D7  = nrf52.P1_02
	D8  = nrf52.P0_16
	D9  = nrf52.P0_26
	D10 = nrf52.P0_27
	D11 = nrf52.P0_06
	D12 = nrf52.P0_08
	D13 = nrf52.P1_09
	D14 = nrf52.P0_04
	D15 = nrf52.P0_05
	D16 = nrf52.P0_30
	D17 = nrf52.P0_28
	D18 = nrf52.P0_02
	D19 = nrf52.P0_03
	D20 = nrf52.P0_29
	D21 = nrf52.P0_31
	D22 = nrf52.P0_12
	D23 = nrf52.P0_11
	D24 = nrf52.P0_15
	D25 = nrf52.P0_13
	D26 = nrf52.P0_14
	D27 = nrf52.P0_19
	D28 = nrf52.P0_20
	D29 = nrf52.P0_17
	D30 = nrf52.P0_22
	D31 = nrf52.P0_23
	D32 = nrf52.P0_21
	D33 = nrf52.P0_09

	A0 = D14
	A1 = D15
	A2 = D16
	A3 = D17
	A4 = D18
	A5 = D19
	A6 = D20
	A7 = D21

	LED      = D3
	LED1     = LED
	LED2     = D4
	NEOPIXEL = D8
	WS2812   = D8
	BUTTON   = D7

	QSPI_SCK   = D27
	QSPI_CS    = D28
	QSPI_DATA0 = D29
	QSPI_DATA1 = D30
	QSPI_DATA2 = D31
	QSPI_DATA3 = D32

	UART_TX_PIN = D0
	UART_RX_PIN = D1

	SDA_PIN = D22
	SCL_PIN = D23

	SPI0_SCK_PIN = D26
	SPI0_SDO_PIN = D25
	SPI0_SDI_PIN = D24
)

var DefaultUART = nrf52.UART0

func InitLED() {
	LED.Configure(nrf52.PinConfig{Mode: nrf52.PinOutput})
	LED.Low()
}

func SetLED(on bool) { LED.Set(on) }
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
	usb.DefaultVendorID = 0x239A
	usb.DefaultProductID = 0x802A
	usb.DefaultManufacturer = "Adafruit Industries LLC"
	usb.DefaultProduct = "Feather nRF52840 Express"
	nrf52.InitConsole(UART_TX_PIN, UART_RX_PIN)
}
