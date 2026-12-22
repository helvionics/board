//go:build serial.usb && usbotg

package board

import (
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/hal/usb"
	"go.helvionics.tech/soc/mcu/espressif/esp32"
)

func initConsole() {
	esp32.InitUSBOTG()
	console.Set(usb.USBCDC)
}
