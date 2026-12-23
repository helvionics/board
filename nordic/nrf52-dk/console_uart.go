//go:build !serial.none

package board

import (
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/nordic/nrf52"
)

func initConsole() {
	_ = UART0.Configure(nrf52.UARTConfig{TX: UART_TX_PIN, RX: UART_RX_PIN})
	console.Set(UART0)
}
