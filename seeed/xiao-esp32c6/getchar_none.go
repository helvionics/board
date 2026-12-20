//go:build scheduler.none

package board

import "device/riscv"

func consoleYield() {
	riscv.Asm("wfi")
}
