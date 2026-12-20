package board

import (
	"github.com/helvionics/soc/hal"
	"github.com/helvionics/soc/mcu/nordic/nrf52"
	"github.com/helvionics/soc/mcu/nordic/nrf52/deepsleep"
	"github.com/helvionics/soc/mcu/nordic/nrf52/watchdog"
)

func Flash() hal.BlockDevice      { return nrf52.Flash }
func FlashDataStart() uintptr     { return nrf52.FlashDataStart() }
func FlashDataEnd() uintptr       { return nrf52.FlashDataEnd() }
func GetRNG() (uint32, error)     { return nrf52.GetRNG() }
func ResetReason() hal.ResetCause { return nrf52.ResetReason() }
func ResetReasonRaw() uint32      { return nrf52.ResetReasonRaw() }
func CPUReset()                   { nrf52.CPUReset() }
func Watchdog() hal.Watchdog      { return watchdog.HAL() }
func DeepSleep() hal.DeepSleep    { return deepsleep.HAL(nrf52.Pin(13)) }
func PSRAM() []byte               { return nrf52.PSRAM() }
func InitUSB()                    { nrf52.InitUSB() }

func DefaultI2C() (hal.I2C, error) {
	if err := nrf52.I2C0.Configure(nrf52.I2CConfig{SDA: SDA_PIN, SCL: SCL_PIN}); err != nil {
		return nil, err
	}
	return nrf52.I2C0, nil
}

func Button() hal.InputPin {
	BUTTON.Configure(nrf52.PinConfig{Mode: nrf52.PinInputPullup})
	return BUTTON
}
