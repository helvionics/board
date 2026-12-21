package board

import (
	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/mcu/microchip/sam"
	"go.helvionics.tech/soc/mcu/microchip/sam/watchdog"
)

func Flash() hal.BlockDevice      { return sam.Flash }
func FlashDataStart() uintptr     { return sam.FlashDataStart() }
func FlashDataEnd() uintptr       { return sam.FlashDataEnd() }
func GetRNG() (uint32, error)     { return sam.HALGetRNG() }
func ResetReason() hal.ResetCause { return sam.ResetReason() }
func ResetReasonRaw() uint32      { return sam.ResetReasonRaw() }
func CPUReset()                   { sam.CPUReset() }
func Watchdog() hal.Watchdog      { return watchdog.HAL() }
func DeepSleep() hal.DeepSleep    { return sam.HALDeepSleep() }
func PSRAM() []byte               { return sam.PSRAM() }
func InitUSB()                    { sam.InitUSB() }

func DefaultI2C() (hal.I2C, error) {
	if err := sam.I2C0.Configure(sam.I2CConfig{SDA: SDA_PIN, SCL: SCL_PIN}); err != nil {
		return nil, err
	}
	return sam.I2C0, nil
}

func Button() hal.InputPin {
	BUTTON.Configure(sam.PinConfig{Mode: sam.PinInputPullup})
	return BUTTON
}
