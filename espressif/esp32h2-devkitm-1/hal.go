package board

import (
	"errors"
	"github.com/helvionics/soc/hal"
	"github.com/helvionics/soc/mcu/espressif/esp32"
	"github.com/helvionics/soc/mcu/espressif/esp32/deepsleep"
	"github.com/helvionics/soc/mcu/espressif/esp32/watchdog"
)

var errNotSupported = errors.New("board: I2C not supported on this target")

func Flash() hal.BlockDevice      { return esp32.HALFlash() }
func FlashDataStart() uintptr     { return esp32.FlashDataStart() }
func FlashDataEnd() uintptr       { return esp32.FlashDataEnd() }
func GetRNG() (uint32, error)     { return esp32.HALGetRNG() }
func ResetReason() hal.ResetCause { return esp32.ResetReason() }
func ResetReasonRaw() uint32      { return esp32.ResetReasonRaw() }
func CPUReset()                   { esp32.CPUReset() }
func Watchdog() hal.Watchdog      { return watchdog.HAL() }
func DeepSleep() hal.DeepSleep    { return deepsleep.HAL(esp32.GPIO0) }
func PSRAM() []byte               { return esp32.PSRAM() }
func InitUSB()                    { esp32.InitUSB() }

func DefaultI2C() (hal.I2C, error) {
	return nil, errNotSupported
}

func Button() hal.InputPin {
	esp32.GPIO9.Configure(esp32.PinConfig{Mode: esp32.PinInputPullup})
	return esp32.GPIO9
}
