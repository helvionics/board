//go:build scheduler.none

package board

import "device/arm"

func consoleYield() {
	arm.Asm("wfe")
}
