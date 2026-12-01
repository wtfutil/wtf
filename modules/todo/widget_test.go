package todo

import (
	"testing"
	"time"
)

func Test_getTextAndDate_NextWeekday(t *testing.T) {
	widget := &Widget{}
	days := []time.Weekday{time.Sunday, time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday, time.Saturday}

	for _, day := range days {
		name := day.String()
		t.Run(name, func(t *testing.T) {
			before := time.Now()
			text, date := widget.getTextAndDate("next " + name + " buy milk")

			if text != " buy milk" {
				t.Errorf("expected text %q, got %q", " buy milk", text)
			}
			if date == nil {
				t.Fatal("expected a date, got nil")
			}
			if date.Weekday() != day {
				t.Errorf("expected a %s, got a %s (%s)", day, date.Weekday(), date.Format("2006-01-02"))
			}
			if diff := date.Sub(before); diff <= 0 || diff > 7*24*time.Hour+time.Minute {
				t.Errorf("expected date within the next 7 days, got %s", date.Format("2006-01-02"))
			}
		})
	}
}
