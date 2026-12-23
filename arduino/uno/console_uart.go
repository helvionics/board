//go:build !serial.none

package board

import (
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/microchip/avr"
)

func initConsole() {
	UART0.Configure(avr.UARTConfig{TX: UART_TX_PIN, RX: UART_RX_PIN})
	console.Set(UART0)
}
