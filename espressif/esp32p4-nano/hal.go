package board

import (
	"github.com/helvionics/soc/hal"
	"github.com/helvionics/soc/mcu/espressif/esp32"
	"github.com/helvionics/soc/mcu/espressif/esp32/deepsleep"
	"github.com/helvionics/soc/mcu/espressif/esp32/watchdog"
)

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
	if err := esp32.I2C0.Configure(esp32.I2CConfig{SDA: esp32.GPIO7, SCL: esp32.GPIO8}); err != nil {
		return nil, err
	}
	return esp32.I2C0, nil
}

func Button() hal.InputPin {
	esp32.GPIO35.Configure(esp32.PinConfig{Mode: esp32.PinInputPullup})
	return esp32.GPIO35
}
