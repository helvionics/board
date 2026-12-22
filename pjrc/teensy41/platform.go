package board

import (
	"runtime/interrupt"
	_ "unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/hal/usb"
	"go.helvionics.tech/soc/mcu/nxp/imxrt"
	nxp "go.helvionics.tech/soc/mcu/nxp/imxrt/reg"
)

// Name is the canonical board identifier.
const Name = "pjrc/teensy41"

// Digital pins
const (
	D0  = imxrt.PA3
	D1  = imxrt.PA2
	D2  = imxrt.PD4
	D3  = imxrt.PD5
	D4  = imxrt.PD6
	D5  = imxrt.PD8
	D6  = imxrt.PB10
	D7  = imxrt.PB17
	D8  = imxrt.PB16
	D9  = imxrt.PB11
	D10 = imxrt.PB0
	D11 = imxrt.PB2
	D12 = imxrt.PB1
	D13 = imxrt.PB3
	D14 = imxrt.PA18
	D15 = imxrt.PA19
	D16 = imxrt.PA23
	D17 = imxrt.PA22
	D18 = imxrt.PA17
	D19 = imxrt.PA16
	D20 = imxrt.PA26
	D21 = imxrt.PA27
	D22 = imxrt.PA24
	D23 = imxrt.PA25
	D24 = imxrt.PA12
	D25 = imxrt.PA13
	D26 = imxrt.PA30
	D27 = imxrt.PA31
	D28 = imxrt.PC18
	D29 = imxrt.PD31
	D30 = imxrt.PC23
	D31 = imxrt.PC22
	D32 = imxrt.PB12
	D33 = imxrt.PD7
	D34 = imxrt.PB29
	D35 = imxrt.PB28
	D36 = imxrt.PB18
	D37 = imxrt.PB19
	D38 = imxrt.PA28
	D39 = imxrt.PA29
	D40 = imxrt.PA20
	D41 = imxrt.PA21
	D42 = imxrt.PC15
	D43 = imxrt.PC14
	D44 = imxrt.PC13
	D45 = imxrt.PC12
	D46 = imxrt.PC17
	D47 = imxrt.PC16
	D48 = imxrt.PD24
	D49 = imxrt.PD27
	D50 = imxrt.PD28
	D51 = imxrt.PD22
	D52 = imxrt.PD26
	D53 = imxrt.PD25
	D54 = imxrt.PD29
)

// Analog pins
const (
	A0  = imxrt.PA18
	A1  = imxrt.PA19
	A2  = imxrt.PA23
	A3  = imxrt.PA22
	A4  = imxrt.PA17
	A5  = imxrt.PA16
	A6  = imxrt.PA26
	A7  = imxrt.PA27
	A8  = imxrt.PA24
	A9  = imxrt.PA25
	A10 = imxrt.PA12
	A11 = imxrt.PA13
	A12 = imxrt.PA30
	A13 = imxrt.PA31
	A14 = imxrt.PA28
	A15 = imxrt.PA29
	A16 = imxrt.PA20
	A17 = imxrt.PA21
)

// Default peripheral pins
const (
	LED    = D13
	BUTTON = D0

	UART1_RX_PIN = D0
	UART1_TX_PIN = D1
	UART2_RX_PIN = D7
	UART2_TX_PIN = D8
	UART3_RX_PIN = D15
	UART3_TX_PIN = D14
	UART4_RX_PIN = D16
	UART4_TX_PIN = D17
	UART5_RX_PIN = D21
	UART5_TX_PIN = D20
	UART6_RX_PIN = D25
	UART6_TX_PIN = D24
	UART7_RX_PIN = D28
	UART7_TX_PIN = D29
	UART8_RX_PIN = D34
	UART8_TX_PIN = D35

	UART_RX_PIN = UART1_RX_PIN
	UART_TX_PIN = UART1_TX_PIN

	SPI1_SDI_PIN = D12
	SPI1_SDO_PIN = D11
	SPI1_SCK_PIN = D13
	SPI1_CS_PIN  = D10
	SPI2_SDI_PIN = D1
	SPI2_SDO_PIN = D26
	SPI2_SCK_PIN = D27
	SPI2_CS_PIN  = D0
	SPI3_SDI_PIN = D42
	SPI3_SDO_PIN = D43
	SPI3_SCK_PIN = D45
	SPI3_CS_PIN  = D44

	SPI_SDI_PIN = SPI1_SDI_PIN
	SPI_SDO_PIN = SPI1_SDO_PIN
	SPI_SCK_PIN = SPI1_SCK_PIN
	SPI_CS_PIN  = SPI1_CS_PIN

	I2C1_SDA_PIN = D18
	I2C1_SCL_PIN = D19
	I2C2_SDA_PIN = D17
	I2C2_SCL_PIN = D16
	I2C3_SDA_PIN = D25
	I2C3_SCL_PIN = D24

	I2C_SDA_PIN = I2C1_SDA_PIN
	I2C_SCL_PIN = I2C1_SCL_PIN
	SDA_PIN     = I2C1_SDA_PIN
	SCL_PIN     = I2C1_SCL_PIN
)

var (
	DefaultUART = UART1

	UART1 = imxrt.NewUART(
		nxp.LPUART6,
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPUART6_RX_SELECT_INPUT_DAISY_GPIO_AD_B0_03_ALT2, Sel: &nxp.IOMUXC.LPUART6_RX_SELECT_INPUT},
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPUART6_TX_SELECT_INPUT_DAISY_GPIO_AD_B0_02_ALT2, Sel: &nxp.IOMUXC.LPUART6_TX_SELECT_INPUT},
	)
	UART2 = imxrt.NewUART(
		nxp.LPUART4,
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPUART4_RX_SELECT_INPUT_DAISY_GPIO_B1_01_ALT2, Sel: &nxp.IOMUXC.LPUART4_RX_SELECT_INPUT},
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPUART4_TX_SELECT_INPUT_DAISY_GPIO_B1_00_ALT2, Sel: &nxp.IOMUXC.LPUART4_TX_SELECT_INPUT},
	)
	UART3 = imxrt.NewUART(
		nxp.LPUART2,
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPUART2_RX_SELECT_INPUT_DAISY_GPIO_AD_B1_03_ALT2, Sel: &nxp.IOMUXC.LPUART2_RX_SELECT_INPUT},
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPUART2_TX_SELECT_INPUT_DAISY_GPIO_AD_B1_02_ALT2, Sel: &nxp.IOMUXC.LPUART2_TX_SELECT_INPUT},
	)
	UART4 = imxrt.NewUART(
		nxp.LPUART3,
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPUART3_RX_SELECT_INPUT_DAISY_GPIO_AD_B1_07_ALT2, Sel: &nxp.IOMUXC.LPUART3_RX_SELECT_INPUT},
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPUART3_TX_SELECT_INPUT_DAISY_GPIO_AD_B1_06_ALT2, Sel: &nxp.IOMUXC.LPUART3_TX_SELECT_INPUT},
	)
	UART5 = imxrt.NewUART(
		nxp.LPUART8,
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPUART8_RX_SELECT_INPUT_DAISY_GPIO_AD_B1_11_ALT2, Sel: &nxp.IOMUXC.LPUART8_RX_SELECT_INPUT},
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPUART8_TX_SELECT_INPUT_DAISY_GPIO_AD_B1_10_ALT2, Sel: &nxp.IOMUXC.LPUART8_TX_SELECT_INPUT},
	)
	UART6 = imxrt.NewUART(nxp.LPUART1, imxrt.MuxSelect{}, imxrt.MuxSelect{})
	UART7 = imxrt.NewUART(
		nxp.LPUART7,
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPUART7_RX_SELECT_INPUT_DAISY_GPIO_EMC_32_ALT2, Sel: &nxp.IOMUXC.LPUART7_RX_SELECT_INPUT},
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPUART7_TX_SELECT_INPUT_DAISY_GPIO_EMC_31_ALT2, Sel: &nxp.IOMUXC.LPUART7_TX_SELECT_INPUT},
	)
	UART8 = imxrt.NewUART(
		nxp.LPUART5,
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPUART5_RX_SELECT_INPUT_DAISY_GPIO_B1_13_ALT1, Sel: &nxp.IOMUXC.LPUART5_RX_SELECT_INPUT},
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPUART5_TX_SELECT_INPUT_DAISY_GPIO_B1_12_ALT1, Sel: &nxp.IOMUXC.LPUART5_TX_SELECT_INPUT},
	)

	SPI0 = SPI1
	SPI1 = imxrt.NewSPI(
		nxp.LPSPI4,
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPSPI4_SDI_SELECT_INPUT_DAISY_GPIO_B0_01_ALT3, Sel: &nxp.IOMUXC.LPSPI4_SDI_SELECT_INPUT},
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPSPI4_SDO_SELECT_INPUT_DAISY_GPIO_B0_02_ALT3, Sel: &nxp.IOMUXC.LPSPI4_SDO_SELECT_INPUT},
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPSPI4_SCK_SELECT_INPUT_DAISY_GPIO_B0_03_ALT3, Sel: &nxp.IOMUXC.LPSPI4_SCK_SELECT_INPUT},
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPSPI4_PCS0_SELECT_INPUT_DAISY_GPIO_B0_00_ALT3, Sel: &nxp.IOMUXC.LPSPI4_PCS0_SELECT_INPUT},
	)
	SPI2 = imxrt.NewSPI(
		nxp.LPSPI3,
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPSPI3_SDI_SELECT_INPUT_DAISY_GPIO_AD_B0_02_ALT7, Sel: &nxp.IOMUXC.LPSPI3_SDI_SELECT_INPUT},
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPSPI3_SDO_SELECT_INPUT_DAISY_GPIO_AD_B1_14_ALT2, Sel: &nxp.IOMUXC.LPSPI3_SDO_SELECT_INPUT},
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPSPI3_SCK_SELECT_INPUT_DAISY_GPIO_AD_B1_15, Sel: &nxp.IOMUXC.LPSPI3_SCK_SELECT_INPUT},
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPSPI3_PCS0_SELECT_INPUT_DAISY_GPIO_AD_B0_03_ALT7, Sel: &nxp.IOMUXC.LPSPI3_PCS0_SELECT_INPUT},
	)

	I2C0 = I2C1
	I2C1 = imxrt.NewI2C(
		nxp.LPI2C1,
		I2C1_SDA_PIN,
		I2C1_SCL_PIN,
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPI2C1_SDA_SELECT_INPUT_DAISY_GPIO_AD_B1_01_ALT3, Sel: &nxp.IOMUXC.LPI2C1_SDA_SELECT_INPUT},
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPI2C1_SCL_SELECT_INPUT_DAISY_GPIO_AD_B1_00_ALT3, Sel: &nxp.IOMUXC.LPI2C1_SCL_SELECT_INPUT},
	)
	I2C2 = imxrt.NewI2C(
		nxp.LPI2C3,
		I2C2_SDA_PIN,
		I2C2_SCL_PIN,
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPI2C3_SDA_SELECT_INPUT_DAISY_GPIO_AD_B1_06_ALT1, Sel: &nxp.IOMUXC.LPI2C3_SDA_SELECT_INPUT},
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPI2C3_SCL_SELECT_INPUT_DAISY_GPIO_AD_B1_07_ALT1, Sel: &nxp.IOMUXC.LPI2C3_SCL_SELECT_INPUT},
	)
	I2C3 = imxrt.NewI2C(
		nxp.LPI2C4,
		I2C3_SDA_PIN,
		I2C3_SCL_PIN,
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPI2C4_SDA_SELECT_INPUT_DAISY_GPIO_AD_B0_13_ALT0, Sel: &nxp.IOMUXC.LPI2C4_SDA_SELECT_INPUT},
		imxrt.MuxSelect{Mux: nxp.IOMUXC_LPI2C4_SCL_SELECT_INPUT_DAISY_GPIO_AD_B0_12_ALT0, Sel: &nxp.IOMUXC.LPI2C4_SCL_SELECT_INPUT},
	)
)

func InitLED() {
	LED.Configure(imxrt.PinConfig{Mode: imxrt.PinOutput})
	LED.Low()
}

func SetLED(on bool) { LED.Set(on) }
func ToggleLED()     { LED.Set(!LED.Get()) }

// Console is the active serial console interface selected by -serial={usb,uart,none}.
type Console = hal.Console

// Serial returns the active board console.
func Serial() Console {
	return console.Get()
}

func handleUART1(intr interrupt.Interrupt) { UART1.HandleInterrupt(intr) }
func handleUART2(intr interrupt.Interrupt) { UART2.HandleInterrupt(intr) }
func handleUART3(intr interrupt.Interrupt) { UART3.HandleInterrupt(intr) }
func handleUART4(intr interrupt.Interrupt) { UART4.HandleInterrupt(intr) }
func handleUART5(intr interrupt.Interrupt) { UART5.HandleInterrupt(intr) }
func handleUART6(intr interrupt.Interrupt) { UART6.HandleInterrupt(intr) }
func handleUART7(intr interrupt.Interrupt) { UART7.HandleInterrupt(intr) }
func handleUART8(intr interrupt.Interrupt) { UART8.HandleInterrupt(intr) }

//go:linkname platformInit0 runtime.platformInit0
//go:noheap
func platformInit0() {
	imxrt.InitPlatform0()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	usb.DefaultVendorID = 0x16C0
	usb.DefaultProductID = 0x0483
	usb.DefaultManufacturer = "PJRC"
	usb.DefaultProduct = "Teensy 4.1"

	UART1.Interrupt = interrupt.New(nxp.IRQ_LPUART6, handleUART1)
	UART2.Interrupt = interrupt.New(nxp.IRQ_LPUART4, handleUART2)
	UART3.Interrupt = interrupt.New(nxp.IRQ_LPUART2, handleUART3)
	UART4.Interrupt = interrupt.New(nxp.IRQ_LPUART3, handleUART4)
	UART5.Interrupt = interrupt.New(nxp.IRQ_LPUART8, handleUART5)
	UART6.Interrupt = interrupt.New(nxp.IRQ_LPUART1, handleUART6)
	UART7.Interrupt = interrupt.New(nxp.IRQ_LPUART7, handleUART7)
	UART8.Interrupt = interrupt.New(nxp.IRQ_LPUART5, handleUART8)
	initConsole()
}
