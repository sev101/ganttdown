package renderer

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestTodayMarkerCalendarDay(t *testing.T) {
	start := time.Date(2026, 3, 25, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 1)
	for _, offset := range []int{-7, 0, 9} {
		for day := 24; day <= 27; day++ {
			r := SVGRenderer{
				LeftMargin:   100,
				PixelsPerDay: 20,
				Now:          time.Date(2026, 3, day, 12, 0, 0, 0, time.FixedZone("local", offset*3600)),
			}
			var buf bytes.Buffer
			r.drawTodayMarker(&buf, start, end, 80)
			if day < 25 || day > 26 {
				if buf.Len() != 0 {
					t.Errorf("day %d, offset %d: unexpected marker", day, offset)
				}
				continue
			}
			want := fmt.Sprintf(`<line x1="%d"`, 110+(day-25)*20)
			if !strings.Contains(buf.String(), want) {
				t.Errorf("day %d, offset %d: expected %s, got %s", day, offset, want, buf.String())
			}
		}
	}
}
