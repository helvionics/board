//go:build serial.usb

package board

import (
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/hal/usb"
	"go.helvionics.tech/soc/mcu/nordic/nrf52"
)

func initConsole() {
	nrf52.InitUSB()
	console.Set(usb.USBCDC)
}
