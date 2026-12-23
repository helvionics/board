//go:build !serial.none

package board

import (
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/espressif/esp32"
)

func initConsole() {
	_ = UART0.Configure(esp32.UARTConfig{TX: esp32.GPIO1, RX: esp32.GPIO3})
	console.Set(UART0)
}
