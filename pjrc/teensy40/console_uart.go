//go:build serial.uart

package board

import (
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/nxp/imxrt"
)

func initConsole() {
	UART1.Configure(imxrt.UARTConfig{TX: UART_TX_PIN, RX: UART_RX_PIN})
	console.Set(UART1)
}
