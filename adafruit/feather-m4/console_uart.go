//go:build serial.uart

package board

import (
	"runtime/interrupt"

	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/microchip/sam"
	"go.helvionics.tech/soc/mcu/microchip/sam/reg"
)

func initConsole() {
	UART1.Interrupt = interrupt.New(reg.IRQ_SERCOM5_2, _UART1.HandleInterrupt)
	_ = UART1.Configure(sam.UARTConfig{TX: UART_TX_PIN, RX: UART_RX_PIN})
	console.Set(UART1)
}
