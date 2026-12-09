package datetime

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

/*
Time representation.
Like the Date class, the Time class measures time using ordinal. One slight
difference is that the ordinal consists of an integer part and a decimal
part. The ordinal is the continuous and uniform count of days, considering
01-Jan-1601 as day 1. One ordinal is strictly equal to 86400 seconds.
*/
type Time struct {
	sys    TimeSys // time system
	ordInt int32   // integer part of ordinal
	ordDec float64 // decimal part of ordinal
}

func (t *Time) judgeOrd() {
	var tmp int32 = int32(math.Floor(t.ordDec))
	t.ordInt += tmp
	t.ordDec -= float64(tmp)

	if math.Abs(t.ordDec)*float64(Day2Second) < TimeEpsilon {
		t.ordDec = 0
	}

	if math.Abs(t.ordDec-1)*float64(Day2Second) < TimeEpsilon {
		t.ordInt += 1
		t.ordDec = 0
	}
}

// Construct using ordinal.
func NewTime(sys TimeSys, ordInt int32, ordDec float64) Time {
	t := Time{sys, ordInt, ordDec}
	t.judgeOrd()
	return t
}

func DateTime2Time(sys TimeSys, year int32, month, day, hour, minute uint8, second float64) (Time, error) {
	if hour > 23 {
		return Time{}, fmt.Errorf("hour must be in 0..23")
	}

	if minute > 59 {
		return Time{}, fmt.Errorf("minute must be in 0..59")
	}

	ordInt, err := ymd2ord(year, month, day)

	if err != nil {
		return Time{}, err
	}

	mjd := ordInt + ord0MJD
	var leapVal int8 = 0
	var leapTot int16 = 0

	switch sys {
	case TimeSysUTC:
		leapVal, leapTot = getLeapSec(mjd)

		if hour != 23 || minute != 59 {
			leapVal = 0
		}
	case TimeSysGLONASST:
		if hour >= 3 {
			leapVal, leapTot = getLeapSec(mjd)
		} else {
			leapVal, leapTot = getLeapSec(mjd - 1)
		}

		if hour != 2 || minute != 59 {
			leapVal = 0
		}
	}

	var maxSec int8 = int8(Minute2Second) + leapVal

	if second < 0 || second >= float64(maxSec) {
		return Time{}, fmt.Errorf("second must be in [0, %d)", maxSec)
	}

	ordDec := float64(hour)*Hour2Day + float64(minute)*Minute2Day + (second+float64(leapTot))*Second2Day
	return NewTime(sys, ordInt, ordDec), nil
}

func YearDoySod2Time(sys TimeSys, year int32, doy uint16, sod float64) (Time, error) {
	var maxDoy uint16 = 365

	if isLeapYear(year) {
		maxDoy++
	}

	if doy < 1 || doy > maxDoy {
		return Time{}, fmt.Errorf("day of year must be in 1..%d", maxDoy)
	}

	ordInt, _ := ymd2ord(year, 1, 1)
	ordInt += int32(doy) - 1
	mjd := ordInt + ord0MJD
	var leapVal int8 = 0
	var leapTot int16 = 0

	switch sys {
	case TimeSysUTC:
		leapVal, leapTot = getLeapSec(mjd)
	case TimeSysGLONASST:
		leapVal, leapTot = getLeapSec(mjd - 1)
	}

	maxSod := int32(Day2Second) + int32(leapVal)

	if sod < 0 || sod >= float64(maxSod) {
		return Time{}, fmt.Errorf("sod must be in [0, %d)", maxSod)
	}

	ordDec := (sod + float64(leapTot)) * Second2Day
	return NewTime(sys, ordInt, ordDec), nil
}

func WeekSow2Time(sys TimeSys, week int32, sow float64) (Time, error) {
	if sow < 0.0 || sow >= float64(Week2Second) {
		return Time{}, fmt.Errorf("sow must be in [0, %d)", Week2Second)
	}

	dt := NewTime(sys, week*int32(Week2Day), sow*Second2Day)

	switch sys {
	case TimeSysGPST:
		return TimeGPST0.Add(dt), nil
	case TimeSysBDT:
		return TimeBDT0.Add(dt), nil
	case TimeSysGST:
		return TimeGST0.Add(dt), nil
	default:
		return dt, nil
	}
}

func Now2Time(sys TimeSys) (Time, error) {
	tNow := time.Now().UTC()
	year := int32(tNow.Year())
	month := uint8(tNow.Month())
	day := uint8(tNow.Day())
	hour := uint8(tNow.Hour())
	minute := uint8(tNow.Minute())
	second := float64(tNow.Second())
	second += float64(tNow.Nanosecond()) * 1.0e-9
	return DateTime2Time(sys, year, month, day, hour, minute, second)
}

func Mjd2Time(sys TimeSys, mjd float64) Time {
	mjdInt := int32(math.Floor(mjd))
	ordInt := mjdInt - ord0MJD
	var leapVal int8 = 0
	var leapTot int16 = 0

	switch sys {
	case TimeSysUTC:
		leapVal, leapTot = getLeapSec(mjdInt)
	case TimeSysGLONASST:
		leapVal, leapTot = getLeapSec(mjdInt - 1)
	}

	maxSod := int32(Day2Second) + int32(leapVal)
	ordDec := ((mjd-float64(mjdInt))*float64(maxSod) + float64(leapTot)) * Second2Day
	return NewTime(sys, ordInt, ordDec)
}

func Seconds2Time(seconds float64) Time {
	tmp := seconds * Second2Day
	ordInt := int32(math.Floor(tmp))
	return NewTime(TimeSysNone, ordInt, tmp-float64(ordInt))
}

func Str2Time(str string) (Time, error) {
	subs := strings.Fields(str)

	if len(subs) == 0 {
		return Time{}, errors.New("invalid time format")
	}

	sys, ok := Str2TimeSys(strings.ToUpper(subs[0]))

	if !ok {
		return Time{}, errors.New("invalid time system")
	}

	var err error
	var t Time

	switch len(subs) {
	case 7:
		var year int64
		var month, day, hour, minute uint64
		var second float64

		year, err = strconv.ParseInt(subs[1], 10, 32)

		if err != nil {
			return Time{}, errors.New("invalid year")
		}

		month, err = strconv.ParseUint(subs[2], 10, 8)

		if err != nil {
			return Time{}, errors.New("invalid month")
		}

		day, err = strconv.ParseUint(subs[3], 10, 8)

		if err != nil {
			return Time{}, errors.New("invalid day")
		}

		hour, err = strconv.ParseUint(subs[4], 10, 8)

		if err != nil {
			return Time{}, errors.New("invalid hour")
		}

		minute, err = strconv.ParseUint(subs[5], 10, 8)

		if err != nil {
			return Time{}, errors.New("invalid minute")
		}

		second, err = strconv.ParseFloat(subs[6], 64)

		if err != nil {
			return Time{}, errors.New("invalid second")
		}

		t, err = DateTime2Time(sys, int32(year), uint8(month), uint8(day), uint8(hour), uint8(minute), second)
	case 4:
		var year int64
		var doy uint64
		var sod float64

		year, err = strconv.ParseInt(subs[1], 10, 32)

		if err != nil {
			return Time{}, errors.New("invalid year")
		}

		doy, err = strconv.ParseUint(subs[2], 10, 32)

		if err != nil {
			return Time{}, errors.New("invalid day of year")
		}

		sod, err = strconv.ParseFloat(subs[3], 64)

		if err != nil {
			return Time{}, errors.New("invalid second of day")
		}

		t, err = YearDoySod2Time(sys, int32(year), uint16(doy), sod)
	case 3:
		var week int64
		var sow float64

		week, err = strconv.ParseInt(subs[1], 10, 32)

		if err != nil {
			return Time{}, errors.New("invalid week")
		}

		sow, err = strconv.ParseFloat(subs[2], 64)

		if err != nil {
			return Time{}, errors.New("invalid second of week")
		}

		t, err = WeekSow2Time(sys, int32(week), sow)
	default:
		return Time{}, errors.New("invalid time format")
	}

	if err != nil {
		return Time{}, err
	}

	return t, nil
}

func (t *Time) UnmarshalJSON(data []byte) error {
	var str string

	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}

	parsed, err := Str2Time(str)

	if err != nil {
		return err
	}

	*t = parsed
	return nil
}

func (t *Time) Convert(sys TimeSys) {
	if sys == t.sys {
		return
	}

	if t.sys == TimeSysNone || sys == TimeSysNone ||
		(t.sys == TimeSysGPST && sys == TimeSysGST) ||
		(t.sys == TimeSysGST && sys == TimeSysGPST) {
		t.sys = sys
		return
	}

	// Convert to TAI first.
	switch t.sys {
	case TimeSysTT:
		t.AddEq(Seconds2Time(DeltaTAITT))
	case TimeSysUTC:
		t.AddEq(Seconds2Time(DeltaTAIUTC))
	case TimeSysGPST:
		t.AddEq(Seconds2Time(DeltaTAIGPST))
	case TimeSysGLONASST:
		t.AddEq(Seconds2Time(DeltaTAIUTC - DeltaGLOTUTC))
	case TimeSysBDT:
		t.AddEq(Seconds2Time(DeltaTAIBDT))
	case TimeSysGST:
		t.AddEq(Seconds2Time(DeltaTAIGST))
	}

	t.sys = TimeSysTAI

	// Convert from TAI to the target system.
	switch sys {
	case TimeSysTT:
		t.SubEq(Seconds2Time(DeltaTAITT))
	case TimeSysUTC:
		t.SubEq(Seconds2Time(DeltaTAIUTC))
	case TimeSysGPST:
		t.SubEq(Seconds2Time(DeltaTAIGPST))
	case TimeSysGLONASST:
		t.SubEq(Seconds2Time(DeltaTAIUTC - DeltaGLOTUTC))
	case TimeSysBDT:
		t.SubEq(Seconds2Time(DeltaTAIBDT))
	case TimeSysGST:
		t.SubEq(Seconds2Time(DeltaTAIGST))
	}

	t.sys = sys
}

func (t Time) Converted(sys TimeSys) Time {
	t.Convert(sys)
	return t
}

func Positive(t Time) Time {
	return t
}

func Negative(t Time) Time {
	return NewTime(t.sys, -t.ordInt, -t.ordDec)
}

func (t *Time) AddEq(other Time) {
	t.ordDec += other.ordDec
	t.ordInt += other.ordInt
	t.judgeOrd()
}

func (t *Time) SubEq(other Time) {
	t.ordDec -= other.ordDec
	t.ordInt -= other.ordInt
	t.judgeOrd()
}

func (t *Time) MulEq(c float64) {
	tmp := float64(t.ordInt) * c
	t.ordInt = int32(math.Floor(tmp))
	tmp -= float64(t.ordInt)

	t.ordDec *= c
	t.ordDec += tmp
	t.judgeOrd()
}

func (t *Time) DivEq(c float64) {
	tmp := float64(t.ordInt) / c
	t.ordInt = int32(math.Floor(tmp))
	tmp -= float64(t.ordInt)

	t.ordDec /= c
	t.ordDec += tmp
	t.judgeOrd()
}

func (t Time) Add(other Time) Time {
	t.AddEq(other)
	return t
}

func (t Time) Sub(other Time) Time {
	if other.sys == TimeSysNone {
		t.SubEq(other)
		return t
	} else {
		t.Convert(other.sys)
		t.SubEq(other)
		t.sys = TimeSysNone
		return t
	}
}

func (t Time) Mul(c float64) Time {
	t.MulEq(c)
	return t
}

func (t Time) Div(c float64) Time {
	t.DivEq(c)
	return t
}

func (t Time) Gt(other Time) bool {
	t.Convert(other.sys)
	return float64(t.ordInt-other.ordInt)+(t.ordDec-other.ordDec) > TimeEpsilon/float64(Day2Second)
}

func (t Time) Lt(other Time) bool {
	t.Convert(other.sys)
	return float64(t.ordInt-other.ordInt)+(t.ordDec-other.ordDec) < -TimeEpsilon/float64(Day2Second)
}

func (t Time) Eq(other Time) bool {
	return !t.Gt(other) && !t.Lt(other)
}

func (t Time) Ne(other Time) bool {
	return !t.Eq(other)
}

func (t Time) Ge(other Time) bool {
	return !t.Lt(other)
}

func (t Time) Le(other Time) bool {
	return !t.Gt(other)
}

func (t Time) Sys() TimeSys {
	return t.sys
}

func (t Time) OrdParts() (int32, float64) {
	return t.ordInt, t.ordDec
}

func (t Time) OrdInt() int32 {
	return t.ordInt
}

func (t Time) OrdDec() float64 {
	return t.ordDec
}

func (t Time) Ord() float64 {
	return float64(t.ordInt) + t.ordDec
}

func (t Time) DateTime() (year int32, month, day, hour, minute uint8, second float64) {
	mjd := t.ordInt + ord0MJD
	var leapVal int8 = 0
	var leapTot int16 = 0
	ordInt := t.ordInt
	ordDec := t.ordDec
	var sod float64
	var maxSod int32

	for {
		switch t.sys {
		case TimeSysUTC:
			leapVal, leapTot = getLeapSec(mjd)
		case TimeSysGLONASST:
			leapVal, leapTot = getLeapSec(mjd - 1)
		}

		maxSod = int32(Day2Second) + int32(leapVal)
		sod = ordDec*float64(Day2Second) - float64(leapTot)

		if sod < -TimeEpsilon {
			mjd--
			ordInt--
			ordDec += 1
		} else if sod > float64(maxSod)-TimeEpsilon {
			mjd++
			ordInt++
			ordDec -= 1
		} else {
			break
		}
	}

	year, month, day = ord2ymd(ordInt)
	hour = 0

	for i := uint8(0); i < Day2Hour; i++ {
		leapTot = 0

		if t.sys == TimeSysUTC && i == 23 {
			leapTot = int16(leapVal)
		} else if t.sys == TimeSysGLONASST && i == 2 {
			leapTot = int16(leapVal)
		}

		hour = i

		if sod-float64(Hour2Second)-float64(leapTot) < -TimeEpsilon {
			break
		}

		sod -= float64(Hour2Second) + float64(leapTot)
	}

	minute = 0

	for i := uint8(0); i < Hour2Minute; i++ {
		leapTot = 0

		if t.sys == TimeSysUTC && hour == 23 && i == 59 {
			leapTot = int16(leapVal)
		} else if t.sys == TimeSysGLONASST && hour == 2 && i == 59 {
			leapTot = int16(leapVal)
		}

		minute = i

		if sod-float64(Minute2Second)-float64(leapTot) < -TimeEpsilon {
			break
		}

		sod -= float64(Minute2Second) + float64(leapTot)
	}

	second = sod

	if math.Abs(second) < TimeEpsilon {
		second = 0.0
	}

	return
}

func (t Time) Date() (year int32, month, day uint8) {
	year, month, day, _, _, _ = t.DateTime()
	return
}

func (t Time) Time() (hour, minute uint8, second float64) {
	_, _, _, hour, minute, second = t.DateTime()
	return
}

func (t Time) Year() (year int32) {
	year, _, _, _, _, _ = t.DateTime()
	return year
}

func (t Time) Month() (month uint8) {
	_, month, _, _, _, _ = t.DateTime()
	return
}

func (t Time) Day() (day uint8) {
	_, _, day, _, _, _ = t.DateTime()
	return
}

func (t Time) Hour() (hour uint8) {
	_, _, _, hour, _, _ = t.DateTime()
	return
}

func (t Time) Minute() (minute uint8) {
	_, _, _, _, minute, _ = t.DateTime()
	return
}

func (t Time) Second() (second float64) {
	_, _, _, _, _, second = t.DateTime()
	return
}

func (t Time) YearDoySod() (year int32, doy uint16, sod float64) {
	mjd := t.ordInt + ord0MJD
	var leapVal int8 = 0
	var leapTot int16 = 0
	ordInt := t.ordInt
	ordDec := t.ordDec
	var maxSod int32

	for {
		switch t.sys {
		case TimeSysUTC:
			leapVal, leapTot = getLeapSec(mjd)
		case TimeSysGLONASST:
			leapVal, leapTot = getLeapSec(mjd - 1)
		}

		maxSod = int32(Day2Second) + int32(leapVal)
		sod = ordDec*float64(Day2Second) - float64(leapTot)

		if sod < -TimeEpsilon {
			mjd--
			ordInt--
			ordDec += 1
		} else if sod > float64(maxSod)-TimeEpsilon {
			mjd++
			ordInt++
			ordDec -= 1
		} else {
			break
		}
	}

	year, _, _ = ord2ymd(ordInt)
	ordInt0, _ := ymd2ord(year, 1, 1)
	doy = uint16(ordInt - ordInt0 + 1)

	if math.Abs(sod) < TimeEpsilon {
		sod = 0.0
	}

	return
}

func (t Time) DayOfYear() (doy uint16) {
	_, doy, _ = t.YearDoySod()
	return
}

func (t Time) SecondOfDay() (sod float64) {
	_, _, sod = t.YearDoySod()
	return
}

func (t Time) WeekSow() (week int32, sow float64) {
	var dt Time

	switch t.sys {
	case TimeSysGPST:
		dt = t.Sub(TimeGPST0)
	case TimeSysBDT:
		dt = t.Sub(TimeBDT0)
	case TimeSysGST:
		dt = t.Sub(TimeGST0)
	default:
		dt = t
	}

	week = dt.ordInt / int32(Week2Day)
	sow = float64(dt.ordInt%int32(Week2Day))*float64(Day2Second) + dt.ordDec*float64(Day2Second)

	if sow < -TimeEpsilon {
		sow += float64(Week2Second)
		week -= 1
	}

	if math.Abs(sow) < TimeEpsilon {
		sow = 0.0
	}

	return
}

func (t Time) Week() (week int32) {
	week, _ = t.WeekSow()
	return
}

func (t Time) DayOfWeek() (dow uint8) {
	_, sow := t.WeekSow()
	dow = uint8(sow * float64(Second2Day))
	return
}

func (t Time) SecondOfWeek() (sow float64) {
	_, sow = t.WeekSow()
	return
}

func (t Time) MjdParts() (mjdInt int32, mjdDec float64) {
	var leapVal int8 = 0
	var leapTot int16 = 0
	ordDec := t.ordDec
	var maxSod int32
	var sod float64

	mjdInt = t.ordInt + ord0MJD

	for {
		switch t.sys {
		case TimeSysUTC:
			leapVal, leapTot = getLeapSec(mjdInt)
		case TimeSysGLONASST:
			leapVal, leapTot = getLeapSec(mjdInt - 1)
		}

		sod = ordDec*float64(Day2Second) - float64(leapTot)
		maxSod = int32(Day2Second) + int32(leapVal)

		if sod < -TimeEpsilon {
			mjdInt--
			ordDec += 1
		} else if sod > float64(maxSod)-TimeEpsilon {
			mjdInt++
			ordDec -= 1
		} else {
			break
		}
	}

	if math.Abs(sod) < TimeEpsilon {
		sod = 0.0
	}

	mjdDec = sod / float64(maxSod)
	return
}

func (t Time) MjdInt() (mjdInt int32) {
	mjdInt, _ = t.MjdParts()
	return
}

func (t Time) MjdDec() (mjdDec float64) {
	_, mjdDec = t.MjdParts()
	return
}

func (t Time) Mjd() (mjd float64) {
	mjdInt, mjdDec := t.MjdParts()
	mjd = float64(mjdInt) + mjdDec
	return
}

func (t Time) Format(format string) (string, error) {
	var (
		flag                   string
		width                  int
		precision              int
		typer                  byte
		fmtStr, resStr, result string
	)

	re := regexp.MustCompile(`\{([\+\- 0]*)(\d*)\.?(\d*)([YymdHhMSDTOoWws])\}`)
	result = format

	for _, matched := range re.FindAllStringSubmatch(format, -1) {
		flag = ""
		width = -1
		precision = -1

		if len(matched[1]) != 0 {
			flag = matched[1]
		}

		if len(matched[2]) != 0 {
			width, _ = strconv.Atoi(matched[2])
		}

		if len(matched[3]) != 0 {
			precision, _ = strconv.Atoi(matched[3])
		}

		typer = matched[4][0]
		fmtStr = "%"

		if flag != "" {
			fmtStr += flag
		}

		if width >= 0 {
			fmtStr += fmt.Sprintf("%d", width)
		}

		if precision >= 0 {
			fmtStr += fmt.Sprintf(".%d", precision)
		}

		switch typer {
		case 'Y': // 2-digit year
			if flag == "" && width < 0 && precision < 0 { // default format
				fmtStr += "02d"
			} else {
				fmtStr += "d"
			}

			resStr = fmt.Sprintf(fmtStr, t.Year()%100)
		case 'y': // 4-digit year
			if flag == "" && width < 0 && precision < 0 { // default format
				fmtStr += "04d"
			} else {
				fmtStr += "d"
			}

			resStr = fmt.Sprintf(fmtStr, t.Year())
		case 'm': // month
			if flag == "" && width < 0 && precision < 0 { // default format
				fmtStr += "02d"
			} else {
				fmtStr += "d"
			}

			resStr = fmt.Sprintf(fmtStr, t.Month())
		case 'd': // day
			if flag == "" && width < 0 && precision < 0 { // default format
				fmtStr += "02d"
			} else {
				fmtStr += "d"
			}

			resStr = fmt.Sprintf(fmtStr, t.Day())
		case 'H': // hour
			if flag == "" && width < 0 && precision < 0 { // default format
				fmtStr += "02d"
			} else {
				fmtStr += "d"
			}

			resStr = fmt.Sprintf(fmtStr, t.Hour())
		case 'h': // hour represented with letters, e.g. 'a' or 'A' for 0 hour, 'b' or 'B' or 1 hour
			hour := t.Hour()
			hourByte := 'a' + hour
			fmtStr = strings.ReplaceAll(fmtStr, "+", "")
			fmtStr = strings.ReplaceAll(fmtStr, "-", "")
			fmtStr += "c"

			if strings.IndexByte(flag, '+') >= 0 { // uppercase
				hourByte = 'A' + hour
			}
			resStr = fmt.Sprintf(fmtStr, hourByte)
		case 'M': // minute
			if flag == "" && width < 0 && precision < 0 { // default format
				fmtStr += "02d"
			} else {
				fmtStr += "d"
			}

			resStr = fmt.Sprintf(fmtStr, t.Minute())
		case 'S': // second
			if flag == "" && width < 0 && precision < 0 { // default format
				fmtStr += "02.0f"
			} else {
				fmtStr += "f"
			}

			resStr = fmt.Sprintf(fmtStr, t.Second())
		case 'D':
			year, month, day := t.Date()
			resStr = fmt.Sprintf("%04d-%02d-%02d", year, month, day)
		case 'T':
			hour, minute, second := t.Time()
			resStr = fmt.Sprintf("%02d:%02d:%02.0f", hour, minute, second)
		case 'O': // day of year
			if flag == "" && width < 0 && precision < 0 { // default format
				fmtStr += "03d"
			} else {
				fmtStr += "d"
			}

			resStr = fmt.Sprintf(fmtStr, t.DayOfYear())
		case 'o': // second of day
			if flag == "" && width < 0 && precision < 0 { // default format
				fmtStr += "05.0f"
			} else {
				fmtStr += "f"
			}

			resStr = fmt.Sprintf(fmtStr, t.SecondOfDay())
		case 'W': // week
			if flag == "" && width < 0 && precision < 0 { // default format
				fmtStr += "04d"
			} else {
				fmtStr += "d"
			}

			resStr = fmt.Sprintf(fmtStr, t.Week())
		case 'w': // day of week
			if flag == "" && width < 0 && precision < 0 { // default format
				fmtStr += "1d"
			} else {
				fmtStr += "d"
			}

			resStr = fmt.Sprintf(fmtStr, t.DayOfWeek())
		case 's': // second of week
			if flag == "" && width < 0 && precision < 0 { // default format
				fmtStr += "06.0f"
			} else {
				fmtStr += "f"
			}

			resStr = fmt.Sprintf(fmtStr, t.SecondOfWeek())
		default:
			return "", fmt.Errorf("unknown formater '%s'", flag)
		}

		result = strings.ReplaceAll(result, matched[0], resStr)
	}

	return result, nil
}
