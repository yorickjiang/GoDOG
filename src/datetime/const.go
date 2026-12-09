package datetime

const (
	Day2Hour      uint8   = 24
	Hour2Day      float64 = 1.0 / float64(Day2Hour)
	Hour2Minute   uint8   = 60
	Minute2Hour   float64 = 1.0 / float64(Hour2Minute)
	Minute2Second uint8   = 60
	Second2Minute float64 = 1.0 / float64(Minute2Second)
	Day2Minute    uint16  = uint16(Day2Hour) * uint16(Hour2Minute)
	Minute2Day    float64 = 1.0 / float64(Day2Minute)
	Day2Second    uint32  = uint32(Day2Hour) * uint32(Hour2Minute) * uint32(Minute2Second)
	Second2Day    float64 = 1.0 / float64(Day2Second)
	Hour2Second   uint16  = uint16(Hour2Minute) * uint16(Minute2Second)
	Second2Hour   float64 = 1.0 / float64(Hour2Second)
	Week2Day      uint8   = 7
	Day2Week      float64 = 1.0 / float64(Week2Day)
	Week2Second   uint32  = uint32(Week2Day) * uint32(Day2Second)
	Second2Week   float64 = 1.0 / float64(Week2Second)
)

const (
	TimeEpsilon  float64 = 1e-9
	MJDJ2000     float64 = 51544.5
	JDMJD0       float64 = 2400000.5
	DeltaTAITT   float64 = -32.184
	DeltaTAIGPST float64 = 19.0
	DeltaTAIBDT  float64 = 33.0
	DeltaTAIGST  float64 = 19.0
	DeltaTAIUTC  float64 = 10.0
	DeltaGLOTUTC float64 = 3 * float64(Hour2Second)
)

type LeapSecond struct {
	Value int8
	Total int16
	Mjd   int32
}

// leap seconds table of UTC (value, total value, mjd).
var UTCLeapSec = []LeapSecond{
	{1, 27, 57754}, // 2017-01-01
	{1, 26, 57204}, // 2015-07-01
	{1, 25, 56109}, // 2012-07-01
	{1, 24, 54832}, // 2009-01-01
	{1, 23, 53736}, // 2006-01-01
	{1, 22, 51179}, // 1999-01-01
	{1, 21, 50630}, // 1997-07-01
	{1, 20, 50083}, // 1996-01-01
	{1, 19, 49534}, // 1994-07-01
	{1, 18, 49169}, // 1993-07-01
	{1, 17, 48804}, // 1992-07-01
	{1, 16, 48257}, // 1991-01-01
	{1, 15, 47892}, // 1990-01-01
	{1, 14, 47161}, // 1988-01-01
	{1, 13, 46247}, // 1985-07-01
	{1, 12, 45516}, // 1983-07-01
	{1, 11, 45151}, // 1982-07-01
	{1, 10, 44786}, // 1981-07-01
	{1, 9, 44239},  // 1980-01-01
	{1, 8, 43874},  // 1979-01-01
	{1, 7, 43509},  // 1978-01-01
	{1, 6, 43144},  // 1977-01-01
	{1, 5, 42778},  // 1976-01-01
	{1, 4, 42413},  // 1975-01-01
	{1, 3, 42048},  // 1974-01-01
	{1, 2, 41683},  // 1973-01-01
	{1, 1, 41499},  // 1972-07-01
}

var (
	daysInMonth     = [12]uint8{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	daysBeforeMonth = [12]uint16{0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334}
)

const (
	ord0MJD   int32 = 0 // mjd of ordinal 0
	ord0Year  int32 = 1858
	ord0Month uint8 = 11
	ord0Day   uint8 = 17
)

var (
	TimeGPST0 = NewTime(TimeSysGPST, 44244-ord0MJD, 0)
	TimeBDT0  = NewTime(TimeSysBDT, 53736-ord0MJD, 0)
	TimeGST0  = NewTime(TimeSysGST, 51412-ord0MJD, 0)
)
