package converter

import (
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func TimeToTimestamp(t time.Time) timestamppb.Timestamp {
	if t.IsZero() {
		return timestamppb.Timestamp{}
	}
	return *timestamppb.New(t)
}

func TimePtrToTimestampPtr(t *time.Time) *timestamppb.Timestamp {
	if t == nil || t.IsZero() {
		return nil
	}
	return timestamppb.New(*t)
}

func TimestampToTime(ts *timestamppb.Timestamp) time.Time {
	if ts == nil {
		return time.Time{}
	}
	return ts.AsTime()
}

func TimestampToTimePtr(ts *timestamppb.Timestamp) *time.Time {
	if ts == nil {
		return nil
	}
	t := ts.AsTime()
	return &t
}

func TimeToString(t time.Time) string {
	return t.Format(time.RFC3339)
}

var formats = []string{
	time.RFC3339,
	time.DateOnly,
	time.TimeOnly,
}

func StringToTime(s string) time.Time {
	for _, format := range formats {
		t, err := time.Parse(format, s)
		if err == nil {
			return t
		}
	}
	return time.Time{}
}

func TimeToTime(t time.Time) time.Time {
	return t
}
