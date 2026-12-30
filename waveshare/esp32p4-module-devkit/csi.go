package board

import (
	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/mcu/espressif/esp32"
)

// CSI is the controller of the MIPI CSI-2 camera connector.
var CSI = &esp32.CSI{}

// InitCSI brings up the MIPI CSI-2 connector and hardware ISP pipeline. The
// D-PHY supply is LDO3 at 2.5 V (shared with DSI), and the ISP runs at 120 MHz.
func InitCSI(lanes uint8, laneMbps uint32, width, height uint16, inFmt, outFmt hal.CameraFormat, bayer hal.BayerOrder) error {
	return CSI.Init(esp32.CSIConfig{
		NumDataLanes:    lanes,
		LaneBitRateMbps: laneMbps,
		Width:           width,
		Height:          height,
		InputFormat:     inFmt,
		OutputFormat:    outFmt,
		BayerOrder:      bayer,
		ISPClockHz:      120_000_000,
		PhyPowerLDO:     esp32.LDO3,
		PhyPowerMV:      2500,
	})
}
