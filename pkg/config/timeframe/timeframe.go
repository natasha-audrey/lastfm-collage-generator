// Package timeframe defines the listening periods accepted by Last.fm.
package timeframe

import "fmt"

// TimeFrame identifies a listening period. Its String method returns the
// corresponding Last.fm API value, such as "7day". The zero value is Week.
type TimeFrame int

const (
	// Week covers the last seven days.
	Week TimeFrame = iota // 7day
	// Month covers the last month.
	Month // 1month
	// ThreeMonth covers the last three months.
	ThreeMonth // 3month
	// SixMonth covers the last six months.
	SixMonth // 6month
	// Year covers the last twelve months.
	Year // 12month
	// Overall covers all recorded listening history.
	Overall // overall
)

var names = [...]string{Week: "7day", Month: "1month", ThreeMonth: "3month", SixMonth: "6month", Year: "12month", Overall: "overall"}

// String returns the Last.fm API value, or TimeFrame(n) for an unknown value.
func (t TimeFrame) String() string {
	if t < 0 || int(t) >= len(names) {
		return fmt.Sprintf("TimeFrame(%d)", t)
	}
	return names[t]
}

// ParseString parses a case-sensitive Last.fm period: 7day, 1month, 3month,
// 6month, 12month, or overall. It returns an error for any other value.
func ParseString(str string) (TimeFrame, error) {
	for t, name := range names {
		if name == str {
			return TimeFrame(t), nil
		}
	}
	return 0, fmt.Errorf("%s invaild string", str)
}

// Values returns the supported listening periods in declaration order.
func Values() []TimeFrame {
	return []TimeFrame{Week, Month, ThreeMonth, SixMonth, Year, Overall}
}
