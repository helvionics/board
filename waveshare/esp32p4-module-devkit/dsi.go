package board

import (
	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/mcu/espressif/esp32"
)

// DSI is the controller of the MIPI DSI connector.
var DSI = &esp32.DSI{}

// InitDSI brings up the MIPI DSI connector for a panel. The PHY supply is LDO3
// at 2.5 V. The clock lane stays in high-speed mode, which panel bridges such
// as the TC358762 need.
func InitDSI(lanes uint8, laneMbps uint32, format hal.PixelFormat, timings hal.VideoTimings) error {
	return DSI.Init(esp32.DSIConfig{
		NumDataLanes:       lanes,
		LaneBitRateMbps:    laneMbps,
		PixelFormat:        format,
		PhyPowerLDO:        esp32.LDO3,
		PhyPowerMV:         2500,
		UseContinuousClock: true,
	}, timings)
}
