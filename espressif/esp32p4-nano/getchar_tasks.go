//go:build !scheduler.none

package board

import "runtime"

func consoleYield() {
	runtime.Gosched()
}
