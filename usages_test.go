package main

import "testing"

func TestParseMode(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want commandMode
	}{
		{nil, modeScan},
		{[]string{"d"}, modeDetails},
		{[]string{"detail"}, modeDetails},
		{[]string{"details"}, modeDetails},
		{[]string{"p"}, modePull},
		{[]string{"pull"}, modePull},
	} {
		got, err := parseMode(tc.args)
		if err != nil || got != tc.want {
			t.Errorf("parseMode(%q) = (%v, %v), want (%v, nil)", tc.args, got, err, tc.want)
		}
	}
}

func TestParseModeRejectsInvalidArguments(t *testing.T) {
	for _, args := range [][]string{
		{"help"}, {"update"}, {"pullx"}, {"pd"}, {"diff"}, {""}, {"pull", "extra"},
	} {
		if _, err := parseMode(args); err == nil {
			t.Errorf("parseMode(%q) accepted invalid arguments", args)
		}
	}
}
