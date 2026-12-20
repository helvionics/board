package board

import (
	"github.com/helvionics/soc/hal"
	"github.com/helvionics/soc/mcu/raspberrypi/rp2"
	"github.com/helvionics/soc/mcu/raspberrypi/rp2/deepsleep"
	"github.com/helvionics/soc/mcu/raspberrypi/rp2/watchdog"
)

func Flash() hal.BlockDevice      { return rp2.Flash }
func FlashDataStart() uintptr     { return rp2.FlashDataStart() }
func FlashDataEnd() uintptr       { return rp2.FlashDataEnd() }
func GetRNG() (uint32, error)     { return rp2.GetRNG() }
func ResetReason() hal.ResetCause { return rp2.ResetReason() }
func ResetReasonRaw() uint32      { return rp2.ResetReasonRaw() }
func CPUReset()                   { rp2.CPUReset() }
func Watchdog() hal.Watchdog      { return watchdog.HAL() }
func DeepSleep() hal.DeepSleep    { return deepsleep.HAL(rp2.GPIO15) }
func PSRAM() []byte               { return rp2.PSRAM() }
func InitUSB()                    { rp2.InitUSB() }

func DefaultI2C() (hal.I2C, error) {
	if err := rp2.I2C1.Configure(rp2.I2CConfig{SDA: I2C1_SDA_PIN, SCL: I2C1_SCL_PIN}); err != nil {
		return nil, err
	}
	return rp2.I2C1, nil
}

func Button() hal.InputPin {
	rp2.GPIO0.Configure(rp2.PinConfig{Mode: rp2.PinInputPullup})
	return rp2.GPIO0
}
