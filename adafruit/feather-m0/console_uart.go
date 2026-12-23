//go:build serial.uart

package board

import (
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/microchip/sam"
)

func initConsole() {
	_ = UART1.Configure(sam.UARTConfig{TX: UART_TX_PIN, RX: UART_RX_PIN})
	console.Set(UART1)
}
