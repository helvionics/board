package board

import (
	"github.com/helvionics/soc/hal"
	"github.com/helvionics/soc/mcu/st/stm32"
	"github.com/helvionics/soc/mcu/st/stm32/deepsleep"
	"github.com/helvionics/soc/mcu/st/stm32/watchdog"
)

func Flash() hal.BlockDevice      { return stm32.HALFlash() }
func FlashDataStart() uintptr     { return stm32.FlashDataStart() }
func FlashDataEnd() uintptr       { return stm32.FlashDataEnd() }
func GetRNG() (uint32, error)     { return stm32.HALGetRNG() }
func ResetReason() hal.ResetCause { return stm32.ResetReason() }
func ResetReasonRaw() uint32      { return stm32.ResetReasonRaw() }
func CPUReset()                   { stm32.CPUReset() }
func Watchdog() hal.Watchdog      { return watchdog.HAL() }
func DeepSleep() hal.DeepSleep    { return deepsleep.HAL(stm32.PC13) }
func PSRAM() []byte               { return stm32.PSRAM() }
func InitUSB()                    { stm32.InitUSB() }

func DefaultI2C() (hal.I2C, error) {
	if err := stm32.I2C0.Configure(stm32.I2CConfig{SDA: SDA_PIN, SCL: SCL_PIN}); err != nil {
		return nil, err
	}
	return stm32.I2C0, nil
}

func Button() hal.InputPin {
	BUTTON.Configure(stm32.PinConfig{Mode: stm32.PinInputPullup})
	return BUTTON
}
