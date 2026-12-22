//go:build serial.usb && !usbotg

package board

import (
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/mcu/espressif/esp32"
)

func initConsole() {
	_ = esp32.USBCDC.Configure(esp32.UARTConfig{})
	console.Set(esp32.USBCDC)
}
