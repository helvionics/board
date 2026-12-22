//go:build serial.usb

package board

import (
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/hal/usb"
	"go.helvionics.tech/soc/mcu/raspberrypi/rp2"
)

func initConsole() {
	rp2.InitUSB()
	console.Set(usb.USBCDC)
}
