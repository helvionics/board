//go:build !serial.none

package board

import (
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/espressif/esp32"
)

func initConsole() {
	_ = UART0.Configure(esp32.UARTConfig{TX: UART0_TX_PIN, RX: UART0_RX_PIN})
	console.Set(UART0)
}
