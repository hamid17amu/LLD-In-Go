package utils

import "time"

func DateTimeParser(dateTime string) (time.Time, error) {
	layout := "2 Jan 3:04 PM 2006"

	return time.Parse(layout, dateTime)
}
