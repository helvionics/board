//go:build !serial.none

package board

import (
	"runtime/interrupt"

	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/st/stm32"
	"go.helvionics.tech/soc/mcu/st/stm32/reg"
)

func initConsole() {
	UART1.Interrupt = interrupt.New(reg.IRQ_USART2_LPUART2, _UART1.HandleInterrupt)
	UART1.Configure(stm32.UARTConfig{TX: UART_TX_PIN, RX: UART_RX_PIN})
	console.Set(UART1)
}
