//go:build serial.uart

package board

import (
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/raspberrypi/rp2"
)

func initConsole() {
	_ = UART0.Configure(rp2.UARTConfig{TX: UART0_TX_PIN, RX: UART0_RX_PIN})
	console.Set(UART0)
}
