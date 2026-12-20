package board

import (
	"errors"
	"github.com/helvionics/soc/esp32"
	"github.com/helvionics/soc/esp32/deepsleep"
	"github.com/helvionics/soc/esp32/watchdog"
	"github.com/helvionics/soc/hal"
)

var errNotSupported = errors.New("board: I2C not supported on this target")

func Flash() hal.BlockDevice      { return esp32.HALFlash() }
func GetRNG() (uint32, error)     { return esp32.HALGetRNG() }
func ResetReason() hal.ResetCause { return esp32.ResetReason() }
func ResetReasonRaw() uint32      { return esp32.ResetReasonRaw() }
func CPUReset()                   { esp32.CPUReset() }
func Watchdog() hal.Watchdog      { return watchdog.HAL() }
func DeepSleep() hal.DeepSleep    { return deepsleep.HAL() }
func PSRAM() []byte               { return esp32.PSRAM() }
func InitUSB()                    { esp32.InitUSB() }

func DefaultI2C() (hal.I2C, error) {
	return nil, errNotSupported
}
