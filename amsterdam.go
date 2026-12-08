package jumbo

import (
	"strconv"
	"strings"
	"time"
)

const (
	secondsPerDay       = 86400
	secondsPerHour      = 3600
	secondsPerMinute    = 60
	winterOffsetSeconds = 3600
	summerOffsetSeconds = 7200
	daysPerWeek         = 7
	unixEpochWeekday    = 3
	switchHourUTC       = 1
	lastDayOfMarch      = 31
	marchMonth          = 3
	octoberMonth        = 10
	monthDigits         = 2
	yearDigits          = 4
)

// The Europe/Amsterdam arithmetic works without a time zone database: UTC+1, and UTC+2 from 01:00 UTC on
// the last Sunday of March until 01:00 UTC on the last Sunday of October (the EU rule). It is plain integer
// calendar arithmetic, so every port computes exactly the same.

// amsterdamOffsetAt returns the offset from UTC in seconds at a unix instant.
func amsterdamOffsetAt(unix int64) int64 {
	year := civilFromDays(floorDiv(unix, secondsPerDay)).year
	start := unixOf(year, marchMonth, lastSunday(year, marchMonth), switchHourUTC, 0)
	end := unixOf(year, octoberMonth, lastSunday(year, octoberMonth), switchHourUTC, 0)

	if unix >= start && unix < end {
		return summerOffsetSeconds
	}

	return winterOffsetSeconds
}

// amsterdamDateAt returns the calendar date (YYYY-MM-DD) in Amsterdam at an instant.
func amsterdamDateAt(instant time.Time) string {
	unix := instant.Unix()
	return civilFromDays(floorDiv(unix+amsterdamOffsetAt(unix), secondsPerDay)).String()
}

// nextWeekday returns the first date on or after date (YYYY-MM-DD) that falls on an ISO weekday, 1 =
// Monday to 7 = Sunday.
func nextWeekday(date string, isoWeekdayWanted int) string {
	days := parseDate(date).days()
	days += int64(((isoWeekdayWanted-isoWeekday(days))%daysPerWeek + daysPerWeek) % daysPerWeek)

	return civilFromDays(days).String()
}

// amsterdamLocalHourMinute returns the Amsterdam "HH:MM" for a UTC "HH:MM" on a date (YYYY-MM-DD). The
// offset is evaluated at that instant, so a time after midnight wraps around and carries no date.
func amsterdamLocalHourMinute(date, utcHourMinute string) string {
	parsed := parseDate(date)
	hourText, minuteText, _ := strings.Cut(utcHourMinute, ":")
	hour, _ := strconv.Atoi(hourText)
	minute, _ := strconv.Atoi(minuteText)
	unix := unixOf(parsed.year, parsed.month, parsed.day, hour, minute)
	local := floorMod(unix+amsterdamOffsetAt(unix), secondsPerDay)

	return twoDigits(int(local/secondsPerHour)) + ":" + twoDigits(int(local%secondsPerHour/secondsPerMinute))
}

func unixOf(year, month, day, hour, minute int) int64 {
	return daysFromCivil(year, month, day)*secondsPerDay + int64(hour*secondsPerHour+minute*secondsPerMinute)
}

// lastSunday returns the day of the month of the last Sunday of March or October (both have 31 days).
func lastSunday(year, month int) int {
	return lastDayOfMarch - isoWeekday(daysFromCivil(year, month, lastDayOfMarch))%daysPerWeek
}

// isoWeekday returns 1 = Monday to 7 = Sunday for a number of days since 1970-01-01, a Thursday.
func isoWeekday(days int64) int {
	return int(floorMod(days+unixEpochWeekday, daysPerWeek)) + 1
}

// daysFromCivil returns the days since 1970-01-01 of a proleptic Gregorian date. It only uses UTC, so no
// time zone database is involved.
func daysFromCivil(year, month, day int) int64 {
	return floorDiv(time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC).Unix(), secondsPerDay)
}

// civilFromDays is the inverse of daysFromCivil.
func civilFromDays(days int64) civilDate {
	year, month, day := time.Unix(days*secondsPerDay, 0).UTC().Date()

	return civilDate{year: year, month: int(month), day: day}
}

// civilDate is a calendar date.
type civilDate struct {
	year, month, day int
}

func (d civilDate) String() string {
	return fourDigits(d.year) + "-" + twoDigits(d.month) + "-" + twoDigits(d.day)
}

func floorDiv(value, divisor int64) int64 {
	quotient := value / divisor
	if value%divisor != 0 && (value < 0) != (divisor < 0) {
		quotient--
	}

	return quotient
}

func floorMod(value, divisor int64) int64 {
	return value - floorDiv(value, divisor)*divisor
}

func parseDate(date string) civilDate {
	yearText, rest, _ := strings.Cut(date, "-")
	monthText, dayText, _ := strings.Cut(rest, "-")
	year, _ := strconv.Atoi(yearText)
	month, _ := strconv.Atoi(monthText)
	day, _ := strconv.Atoi(dayText)

	return civilDate{year: year, month: month, day: day}
}

func (d civilDate) days() int64 {
	return daysFromCivil(d.year, d.month, d.day)
}

func twoDigits(value int) string {
	return zeroPad(value, monthDigits)
}

func fourDigits(value int) string {
	return zeroPad(value, yearDigits)
}

func zeroPad(value, width int) string {
	text := strconv.Itoa(value)

	return strings.Repeat("0", max(0, width-len(text))) + text
}
