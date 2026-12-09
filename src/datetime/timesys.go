package datetime

import (
	"encoding/json"
	"fmt"
	"strings"
)

type TimeSys uint8

const (
	TimeSysNone     TimeSys = iota // used when Time represents a time interval rather than an epoch
	TimeSysTAI                     // international atomic time
	TimeSysTT                      // terrestrial time
	TimeSysUTC                     // coordinate universal time
	TimeSysGPST                    // GPS time, QZSS time
	TimeSysGLONASST                // GLONASS time
	TimeSysBDT                     // BDS time
	TimeSysGST                     // Galileo time, NavIC time
)

func TimeSys2Str(s TimeSys) string {
	switch s {
	case TimeSysNone:
		return "NONE"
	case TimeSysTAI:
		return "TAI"
	case TimeSysTT:
		return "TT"
	case TimeSysUTC:
		return "UTC"
	case TimeSysGPST:
		return "GPST"
	case TimeSysGLONASST:
		return "GLONASST"
	case TimeSysBDT:
		return "BDT"
	case TimeSysGST:
		return "GST"
	default:
		return ""
	}
}

func Str2TimeSys(s string) (TimeSys, bool) {
	switch s {
	case "NONE":
		return TimeSysNone, true
	case "TAI":
		return TimeSysTAI, true
	case "TT":
		return TimeSysTT, true
	case "UTC":
		return TimeSysUTC, true
	case "GPST", "GPS", "QZS":
		return TimeSysGPST, true
	case "GLONASST", "GLO":
		return TimeSysGLONASST, true
	case "BDT", "BDS":
		return TimeSysBDT, true
	case "GST", "GAL", "IRN":
		return TimeSysGST, true
	default:
		return TimeSysNone, false
	}
}

func (s *TimeSys) UnmarshalJSON(data []byte) error {
	var str string

	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}

	sys, ok := Str2TimeSys(strings.ToUpper(str))

	if !ok {
		return fmt.Errorf("invalid time system %#q", str)
	}

	*s = sys
	return nil
}
