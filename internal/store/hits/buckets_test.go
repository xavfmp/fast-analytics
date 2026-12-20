package hits

import (
	"testing"
	"time"
)

func TestBucketStartsEveryFifteenMinutesFromTheFlooredStart(t *testing.T) {
	from := time.Date(2026, 12, 20, 12, 7, 0, 0, time.UTC)
	to := time.Date(2026, 12, 20, 13, 1, 0, 0, time.UTC)
	got := bucketStarts(from, to, "15min", time.UTC)
	want := []time.Time{
		time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC), time.Date(2026, 12, 20, 12, 15, 0, 0, time.UTC),
		time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC), time.Date(2026, 12, 20, 12, 45, 0, 0, time.UTC),
		time.Date(2026, 12, 20, 13, 0, 0, 0, time.UTC),
	}
	if len(got) != len(want) {
		t.Fatalf("%v", got)
	}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Fatalf("bucket %d: %v want %v", i, got[i], want[i])
		}
	}
}

func TestBucketStartsFifteenMinutesInAHalfHourTimezone(t *testing.T) {
	tz := time.FixedZone("IST", 5*3600+1800)
	from := time.Date(2026, 12, 20, 6, 40, 0, 0, time.UTC) // 12:10 local
	got := bucketStarts(from, from.Add(20*time.Minute), "15min", tz)
	if len(got) != 2 || got[0].Format(labelLayout) != "2026-12-20 12:00:00" || got[1].Format(labelLayout) != "2026-12-20 12:15:00" {
		t.Fatalf("%v", got)
	}
}

func TestBucketExprFifteenMinutes(t *testing.T) {
	e, err := bucketExpr("15min", "ts", "Europe/Paris")
	if err != nil || e != "formatDateTime(toStartOfFifteenMinutes(toTimeZone(ts, 'Europe/Paris')), '%Y-%m-%d %H:%i:%S')" {
		t.Fatalf("%q %v", e, err)
	}
}
