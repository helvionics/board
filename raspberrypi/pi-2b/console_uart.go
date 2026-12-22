//go:build !serial.none

package board

import (
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/broadcom/bcm"
)

func initConsole() {
	_ = UART0.Configure(bcm.UARTConfig{BaudRate: 115200})
	console.Set(bcm.CRLFConsole(UART0))
}
