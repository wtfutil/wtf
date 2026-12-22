package todo

import (
	"testing"
	"time"
)

func TestGetTextAndDateNextWeekday(t *testing.T) {
	widget := &Widget{}
	days := []string{"sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday"}

	for i, day := range days {
		t.Run(day, func(t *testing.T) {
			today := getNowDate()
			text, date := widget.getTextAndDate("next " + day + " call mom")

			if text != " call mom" {
				t.Errorf("expected remaining text %q, got %q", " call mom", text)
			}
			if date == nil {
				t.Fatal("expected a date, got nil")
			}
			if date.Weekday() != time.Weekday(i) {
				t.Errorf("expected a %s, got %s (%s)", time.Weekday(i), date.Weekday(), date.Format("2006-01-02"))
			}

			target := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, today.Location())
			diff := int(target.Sub(today).Hours()/24 + 0.5)
			if diff < 1 || diff > 7 {
				t.Errorf("expected the date to be 1 to 7 days ahead, got %d days (%s)", diff, date.Format("2006-01-02"))
			}
		})
	}
}
