package main

import (
	"testing"
	"time"
)

// Template functions like dateInZone take a zone by name. Windows has no
// zone database a Go program can read, and sprig falls back to UTC without
// an error, so main embeds time/tzdata.
func TestNamedTimeZones(t *testing.T) {
	for _, name := range []string{"Etc/GMT-12", "Etc/GMT+11", "Pacific/Kiritimati", "Europe/Berlin", "America/New_York"} {
		if _, err := time.LoadLocation(name); err != nil {
			t.Errorf("load zone %q: %v", name, err)
		}
	}
}
