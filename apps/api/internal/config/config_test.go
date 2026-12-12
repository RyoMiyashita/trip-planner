package config

import "testing"

func TestGetEnvInt(t *testing.T) {
	tests := []struct {
		name  string
		value string
		set   bool
		want  int
	}{
		{name: "unset uses the default", want: 50},
		{name: "empty uses the default", value: "", set: true, want: 50},
		{name: "a number is used", value: "5", set: true, want: 5},
		{name: "zero is allowed and turns the feature off", value: "0", set: true, want: 0},
		{name: "a negative number uses the default", value: "-1", set: true, want: 50},
		{name: "text uses the default", value: "many", set: true, want: 50},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.set {
				t.Setenv("TRIP_PLANNER_TEST_INT", tt.value)
			}
			if got := getEnvInt("TRIP_PLANNER_TEST_INT", 50); got != tt.want {
				t.Errorf("getEnvInt = %d, want %d", got, tt.want)
			}
		})
	}
}
