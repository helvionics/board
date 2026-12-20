package board

import (
	"github.com/helvionics/soc/hal"
	"github.com/helvionics/soc/rp2"
	"github.com/helvionics/soc/rp2/deepsleep"
)

func Flash() hal.BlockDevice      { return rp2.Flash }
func GetRNG() (uint32, error)     { return rp2.GetRNG() }
func ResetReason() hal.ResetCause { return rp2.ResetReason() }
func ResetReasonRaw() uint32      { return rp2.ResetReasonRaw() }
func CPUReset()                   { rp2.CPUReset() }
func Watchdog() hal.Watchdog      { return rp2.HALWatchdog() }
func DeepSleep() hal.DeepSleep    { return deepsleep.HAL() }
func PSRAM() []byte               { return rp2.PSRAM() }
func InitUSB()                    { rp2.InitUSB() }

func DefaultI2C() (hal.I2C, error) {
	if err := rp2.I2C1.Configure(rp2.I2CConfig{SDA: I2C1_SDA_PIN, SCL: I2C1_SCL_PIN}); err != nil {
		return nil, err
	}
	return rp2.I2C1, nil
}
