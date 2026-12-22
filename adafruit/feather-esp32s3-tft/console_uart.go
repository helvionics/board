//go:build serial.uart

package board

import (
	"runtime/interrupt"

	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/espressif/esp32"
)

func initConsole() {
	UART0.Interrupt = interrupt.New(esp32.CPUInterruptFromUART0, _UART0.HandleInterrupt)
	_ = UART0.Configure(esp32.UARTConfig{TX: UART0_TX_PIN, RX: UART0_RX_PIN})
	console.Set(UART0)
}
