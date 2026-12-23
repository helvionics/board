//go:build serial.uart

package board

import (
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/espressif/esp32"
)

func initConsole() {
	_ = UART0.Configure(esp32.UARTConfig{TX: esp32.GPIO21, RX: esp32.GPIO20})
	console.Set(UART0)
}
