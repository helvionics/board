//go:build !serial.none

package board

import (
	"runtime/interrupt"

	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/microchip/avr"
	"go.helvionics.tech/soc/mcu/microchip/avr/reg"
)

func initConsole() {
	UART0.Interrupt = interrupt.New(reg.IRQ_USART_RX, _UART0.HandleInterrupt)
	UART0.Configure(avr.UARTConfig{TX: UART_TX_PIN, RX: UART_RX_PIN})
	console.Set(UART0)
}
