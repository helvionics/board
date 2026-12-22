//go:build serial.usb

package board

import (
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/hal/usb"
	"go.helvionics.tech/soc/mcu/nxp/imxrt"
)

func initConsole() {
	imxrt.InitUSB()
	console.Set(usb.USBCDC)
}
