package board

import (
	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/mcu/broadcom/bcm"
)

func Flash() hal.BlockDevice       { return bcm.HALFlash() }
func FlashDataStart() uintptr      { return bcm.FlashDataStart() }
func FlashDataEnd() uintptr        { return bcm.FlashDataEnd() }
func GetRNG() (uint32, error)      { return bcm.HALGetRNG() }
func ResetReason() hal.ResetCause  { return bcm.ResetReason() }
func ResetReasonRaw() uint32       { return bcm.ResetReasonRaw() }
func CPUReset()                    { bcm.CPUReset() }
func Watchdog() hal.Watchdog       { return bcm.HALWatchdog() }
func DeepSleep() hal.DeepSleep     { return bcm.HALDeepSleep() }
func PSRAM() []byte                { return bcm.PSRAM() }
func InitUSB()                     { bcm.InitUSB() }
func DefaultI2C() (hal.I2C, error) { return bcm.HALDefaultI2C() }

func Button() hal.InputPin {
	BUTTON.Configure(bcm.PinConfig{Mode: bcm.PinInput})
	return BUTTON
}
