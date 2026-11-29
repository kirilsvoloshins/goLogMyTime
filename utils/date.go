package utils

import (
	"time"
)

func TodaysString() string {
	return DateToString(time.Now())
}

func DateToString(date1 time.Time) string {
	return date1.Format("2006-01-02")
}

func GetTimestamp() int64 {
	return time.Now().UnixMilli()
}

const MINUTES_IN_HOUR = 60
const SEC_IN_MINUTE = 60
const MS_IN_SEC = 1000

func HoursToMinutes(hours int) int {
	return hours * MINUTES_IN_HOUR
}

func MsToMinutes(ms int) float32 {
	return float32(ms / MS_IN_SEC / SEC_IN_MINUTE)
}

func MinutesToFullHours(minutes int) int {
	return int(minutes / MINUTES_IN_HOUR)
}

func MinutesToHoursMinutes(minutes int) (int, int) {
	fullHours := MinutesToFullHours(minutes)
	fullMinutes := int(minutes) - HoursToMinutes(fullHours)
	return fullHours, fullMinutes
}
