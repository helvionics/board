package board

import (
	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/mcu/nxp/imxrt"
)

func Flash() hal.BlockDevice      { return imxrt.HALFlash() }
func FlashDataStart() uintptr     { return imxrt.FlashDataStart() }
func FlashDataEnd() uintptr       { return imxrt.FlashDataEnd() }
func GetRNG() (uint32, error)     { return imxrt.HALGetRNG() }
func ResetReason() hal.ResetCause { return imxrt.ResetReason() }
func ResetReasonRaw() uint32      { return imxrt.ResetReasonRaw() }
func CPUReset()                   { imxrt.CPUReset() }
func Watchdog() hal.Watchdog      { return imxrt.HALWatchdog() }
func DeepSleep() hal.DeepSleep    { return imxrt.HALDeepSleep() }
func PSRAM() []byte               { return imxrt.PSRAM() }
func InitUSB()                    { imxrt.InitUSB() }

func DefaultI2C() (hal.I2C, error) {
	if err := I2C0.Configure(imxrt.I2CConfig{SDA: SDA_PIN, SCL: SCL_PIN}); err != nil {
		return nil, err
	}
	return I2C0, nil
}

func Button() hal.InputPin {
	BUTTON.Configure(imxrt.PinConfig{Mode: imxrt.PinInputPullup})
	return BUTTON
}
