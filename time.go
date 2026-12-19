package cwa

import (
	"fmt"
	"time"
)

// Taipei is the Asia/Taipei time zone (UTC+8) used by CWA timestamps. It is a fixed
// zone, so it does not depend on the system's time zone database. Taiwan has not
// observed daylight saving time since 1979.
var Taipei = time.FixedZone("Asia/Taipei", 8*60*60)

// timeLayoutsLocal are the CWA timestamp layouts without a UTC offset.
// They are interpreted in Taipei.
var timeLayoutsLocal = []string{
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04",
	"2006-01-02",
}

// ParseTime parses a CWA timestamp and returns it in Taipei. It accepts RFC 3339
// timestamps with an offset (such as "2024-01-02T15:04:05+08:00") and the offset-less
// forms "2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02 15:04" and
// "2006-01-02", which are read as Taipei local time.
func ParseTime(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.In(Taipei), nil
	}
	for _, layout := range timeLayoutsLocal {
		if t, err := time.ParseInLocation(layout, s, Taipei); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("cwa: cannot parse time %q", s)
}
