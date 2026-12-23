package board

import (
	"runtime/interrupt"
	_ "unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/hal/usb"
	"go.helvionics.tech/soc/mcu/nordic/nrf52"
	"go.helvionics.tech/soc/mcu/nordic/nrf52/reg"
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

func InitLED() {
	LED.Configure(nrf52.PinConfig{Mode: nrf52.PinOutput})
	LED.Low()
}

func SetLED(on bool) { LED.Set(on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

// Board peripherals wired on this PCB.
var (
	_UART0      = nrf52.UART{Buffer: nrf52.NewRingBuffer()}
	UART0       = &_UART0
	DefaultUART = UART0
	I2C0        = &nrf52.I2C{Bus: reg.TWIM0, BusT: reg.TWIS0}
	SPI0        = nrf52.NewSPI(reg.SPIM0)

	I2S0 = &nrf52.I2S{Bus: reg.I2S}

	PWM0 = &nrf52.PWM{PWM: reg.PWM0}
	PWM1 = &nrf52.PWM{PWM: reg.PWM1}
	PWM2 = &nrf52.PWM{PWM: reg.PWM2}
	PWM3 = &nrf52.PWM{PWM: reg.PWM3}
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
	nrf52.SetHasLowFrequencyCrystal(true)
	nrf52.InitPlatform0()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	usb.DefaultVendorID = 0x239A
	usb.DefaultProductID = 0x802A
	usb.DefaultManufacturer = "Adafruit Industries LLC"
	usb.DefaultProduct = "Feather nRF52840 Express"
	initConsole()
}

func init() {
	UART0.Interrupt = interrupt.New(reg.IRQ_UART0, _UART0.HandleInterrupt)
}
