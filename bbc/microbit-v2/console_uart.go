//go:build !serial.none

package board

import (
	"runtime/interrupt"

	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/nordic/nrf52"
	"go.helvionics.tech/soc/mcu/nordic/nrf52/reg"
)

func initConsole() {
	UART0.Interrupt = interrupt.New(reg.IRQ_UART0, _UART0.HandleInterrupt)
	_ = UART0.Configure(nrf52.UARTConfig{TX: UART_TX_PIN, RX: UART_RX_PIN})
	console.Set(UART0)
}
