//go:build serial.usb

package board

import (
	"go.helvionics.tech/soc/hal/console"
	"go.helvionics.tech/soc/hal/usb"
	"go.helvionics.tech/soc/mcu/microchip/sam"
)

func initConsole() {
	sam.InitUSB()
	console.Set(usb.USBCDC)
}
