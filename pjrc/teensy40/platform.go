package board

import (
	"runtime/interrupt"
	_ "unsafe"

	"go.helvionics.tech/soc/mcu/nxp/imxrt"
	nxp "go.helvionics.tech/soc/mcu/nxp/imxrt/reg"
)

// Name is the canonical board identifier.
const Name = "pjrc/teensy40"

const (
	D0  = imxrt.PA3
	D1  = imxrt.PA2
	D13 = imxrt.PB3
	D18 = imxrt.PA17
	D19 = imxrt.PA16

	LED         = D13
	BUTTON      = D0
	UART_RX_PIN = D0
	UART_TX_PIN = D1
	SDA_PIN     = D18
	SCL_PIN     = D19
)

var (
	UART1 = imxrt.NewUART(
		nxp.LPUART6,
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPUART6_RX_SELECT_INPUT_DAISY_GPIO_AD_B0_03_ALT2, Sel: &nxp.IOMUXC.LPUART6_RX_SELECT_INPUT},
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPUART6_TX_SELECT_INPUT_DAISY_GPIO_AD_B0_02_ALT2, Sel: &nxp.IOMUXC.LPUART6_TX_SELECT_INPUT},
	)
	I2C0 = imxrt.NewI2C(
		nxp.LPI2C1,
		SDA_PIN,
		SCL_PIN,
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPI2C1_SDA_SELECT_INPUT_DAISY_GPIO_AD_B1_01_ALT3, Sel: &nxp.IOMUXC.LPI2C1_SDA_SELECT_INPUT},
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPI2C1_SCL_SELECT_INPUT_DAISY_GPIO_AD_B1_00_ALT3, Sel: &nxp.IOMUXC.LPI2C1_SCL_SELECT_INPUT},
	)
)

func InitLED() {
	LED.Configure(imxrt.PinConfig{Mode: imxrt.PinOutput})
	LED.Low()
}

func SetLED(on bool) { LED.Set(on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

// Console is the active serial console interface selected by -serial={usb,uart,none}.
type Console = imxrt.Console

// Serial returns the active board console.
func Serial() Console {
	return imxrt.DefaultSerial()
}

//go:linkname boardInit0 go.helvionics.tech/soc/mcu/nxp/imxrt.boardInit0
//go:noheap
func boardInit0() {}

func handleUART1(intr interrupt.Interrupt) { UART1.HandleInterrupt(intr) }

//go:linkname boardInit1 go.helvionics.tech/soc/mcu/nxp/imxrt.boardInit1
func boardInit1() {
	UART1.Interrupt = interrupt.New(nxp.IRQ_LPUART6, handleUART1)
	imxrt.InitConsole(UART1, UART_TX_PIN, UART_RX_PIN)
}
