//go:build scheduler.none

package board

import "device"

func consoleYield() {
	device.Asm("waiti 0")
}
