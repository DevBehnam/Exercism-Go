package clock

import (
	"fmt"
)

type Clock struct {
	Hour   int
	Minute int
}

func New(h, m int) Clock {
	clock := Clock{Hour: h}
	clock.addMinute(m)
	return clock
}

func (c Clock) Add(m int) Clock {
	c.addMinute(m)
	return c
}

func (c Clock) Subtract(m int) Clock {
	c.addMinute(-m)
	return c
}

func (c Clock) String() string {
	return fmt.Sprintf("%02d:%02d", c.Hour, c.Minute)
}

func (clock *Clock) addMinute(min int) {
	clock.Minute += min

	if clock.Minute > 59 {
		hour := clock.Minute / 60
		clock.Minute = clock.Minute % 60
		clock.Hour += hour
	}
	if clock.Hour > 23 {
		clock.Hour = clock.Hour % 24
	}

	if clock.Minute < 0 {
		diff := clock.Minute * -1
		min := diff % 60
		hour := diff / 60
		if min != 0 {
			min = 60 - min
			hour += 1
		}
		clock.Minute = min
		clock.Hour -= hour
	}
	if clock.Hour < 0 {
		diff := clock.Hour * -1
		hour := diff % 24
		if hour != 0 {
			hour = 24 - hour
		}
		clock.Hour = hour
	}
}
