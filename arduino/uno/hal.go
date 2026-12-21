package board

import (
	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/mcu/microchip/avr"
)

func Flash() hal.BlockDevice      { return avr.HALFlash() }
func FlashDataStart() uintptr     { return avr.FlashDataStart() }
func FlashDataEnd() uintptr       { return avr.FlashDataEnd() }
func GetRNG() (uint32, error)     { return avr.HALGetRNG() }
func ResetReason() hal.ResetCause { return avr.ResetReason() }
func ResetReasonRaw() uint32      { return avr.ResetReasonRaw() }
func CPUReset()                   { avr.CPUReset() }
func Watchdog() hal.Watchdog      { return avr.HALWatchdog() }
func DeepSleep() hal.DeepSleep    { return avr.HALDeepSleep() }
func PSRAM() []byte               { return avr.PSRAM() }
func InitUSB()                    { avr.InitUSB() }

func DefaultI2C() (hal.I2C, error) {
	if err := avr.I2C0.Configure(avr.I2CConfig{}); err != nil {
		return nil, err
	}
	return avr.I2C0, nil
}

func Button() hal.InputPin {
	BUTTON.Configure(avr.PinConfig{Mode: avr.PinInputPullup})
	return BUTTON
}
