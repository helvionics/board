//go:build serial.uart

package board

import (
	"runtime/interrupt"

	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/raspberrypi/rp2"
	"go.helvionics.tech/soc/mcu/raspberrypi/rp2/reg"
)

func initConsole() {
	UART0.Interrupt = interrupt.New(reg.IRQ_UART0_IRQ, _UART0.HandleInterrupt)
	_ = UART0.Configure(rp2.UARTConfig{TX: UART0_TX_PIN, RX: UART0_RX_PIN})
	console.Set(UART0)
}
