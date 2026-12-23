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

func InitLED() {
	LED.Configure(nrf52.PinConfig{Mode: nrf52.PinOutput})
	LED.High()
}

func SetLED(on bool) { LED.Set(!on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

// Board peripherals wired on this PCB.
var (
	_UART0      = nrf52.UART{Buffer: nrf52.NewRingBuffer()}
	UART0       = &_UART0
	DefaultUART = UART0
	I2C0        = &nrf52.I2C{Bus: reg.TWIM0, BusT: reg.TWIS0}
	I2C1        = &nrf52.I2C{Bus: reg.TWIM1, BusT: reg.TWIS1}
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
	usb.DefaultVendorID = 0x2886
	usb.DefaultProductID = 0x8045
	usb.DefaultManufacturer = "Seeed"
	usb.DefaultProduct = "XIAO nRF52840 Sense"
	initConsole()
}

func init() {
	UART0.Interrupt = interrupt.New(reg.IRQ_UART0, _UART0.HandleInterrupt)
}
