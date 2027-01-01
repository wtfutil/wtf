package digitalclock

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_to12Hour(t *testing.T) {
	tests := []struct {
		hour         int
		expectedHour int
		expectedAMPM string
	}{
		{0, 12, AM},
		{1, 1, AM},
		{11, 11, AM},
		{12, 12, PM},
		{13, 1, PM},
		{23, 11, PM},
	}

	for _, tt := range tests {
		hour, ampm := to12Hour(tt.hour)

		assert.Equal(t, tt.expectedHour, hour, "hour %d", tt.hour)
		assert.Equal(t, tt.expectedAMPM, ampm, "hour %d", tt.hour)
	}
}
