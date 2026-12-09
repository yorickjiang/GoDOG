package datetime

import (
	"fmt"
)

/*
Date representation.
The Date class imitates python's datetime.date class, and represents
a date in the Gregorian calender indefinitely extended in both directions.
Of cource this assumption is not always true, because the Julian calender
was used until 1582. However, the classes implemented here mainly focus on
time representaton and conversion in GNSS field, and such ancient time is
not relevant. So, just let the suttle difference between the two calenders
goes to the hell!
*/
type Date struct {
	ord int32
}

// The default constructor.
func NewDate(ord int32) Date {
	return Date{ord}
}

// Date representation from date.
func Ymd2Date(year int32, month, day uint8) (Date, error) {
	ord, err := ymd2ord(year, month, day)

	if err != nil {
		return Date{}, err
	}

	return Date{ord}, nil
}

func YearDoy2Date(year int32, doy uint16) (Date, error) {
	var maxDoy uint16 = 365

	if isLeapYear(year) {
		maxDoy++
	}

	if doy < 1 || doy > maxDoy {
		return Date{}, fmt.Errorf("day of year must be in 1..%d", maxDoy)
	}

	ord, _ := ymd2ord(year, 1, 1)
	ord += int32(doy) - 1
	return Date{ord}, nil
}

func Mjd2Date(mjd int32) Date {
	return Date{mjd - ord0MJD}
}

func (d *Date) AddEq(days int32) {
	d.ord += days
}

func (d *Date) SubEq(days int32) {
	d.ord -= days
}

func (d Date) Add(days int32) Date {
	return Date{d.ord + days}
}

func (d Date) Sub(days int32) Date {
	return Date{d.ord - days}
}

func (d Date) SubDate(other Date) int32 {
	return d.ord - other.ord
}

func (d Date) Gt(other Date) bool {
	return d.ord > other.ord
}

func (d Date) Lt(other Date) bool {
	return d.ord < other.ord
}

func (d Date) Eq(other Date) bool {
	return d.ord == other.ord
}

func (d Date) Ne(other Date) bool {
	return d.ord != other.ord
}

func (d Date) Ge(other Date) bool {
	return d.ord >= other.ord
}

func (d Date) Le(other Date) bool {
	return d.ord <= other.ord
}

func (d Date) Ord() int32 {
	return d.ord
}

func (d Date) Date() (year int32, month, day uint8) {
	year, month, day = ord2ymd(d.ord)
	return
}

func (d Date) Year() (year int32) {
	year, _, _ = ord2ymd(d.ord)
	return
}

func (d Date) Month() (month uint8) {
	_, month, _ = ord2ymd(d.ord)
	return
}

func (d Date) Day() (day uint8) {
	_, _, day = ord2ymd(d.ord)
	return
}

func (d Date) YearDoy() (year int32, doy uint16) {
	var month, day uint8
	year, month, day = ord2ymd(d.ord)
	doy = daysBeforeMonth[month-1] + uint16(day)

	if isLeapYear(year) && month > 2 {
		doy++
	}

	return
}

func (d Date) DayOfYear() (doy uint16) {
	var year int32
	var month, day uint8
	year, month, day = ord2ymd(d.ord)
	doy = daysBeforeMonth[month-1] + uint16(day)

	if isLeapYear(year) && month > 2 {
		doy++
	}

	return
}

func (d Date) Mjd() int32 {
	return d.ord + ord0MJD
}
