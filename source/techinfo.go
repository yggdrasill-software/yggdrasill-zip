package main

// Teknisk info om PC-en som brukeren SELV kan velge å sende med en tilbakemelding
// (anbefales ved feil). Bare maskinvare og Windows: ingen navn, brukernavn,
// filnavn, mappenavn eller serienumre. Samme kode i Yggdrasill Zip og PDF.

import (
	"fmt"
	"strings"
)

type TechInfo struct {
	CPU         string
	Threads     int
	RAMGB       float64
	GPU         string
	ScreenW     int
	ScreenH     int
	ScalePct    int
	Monitors    int
	DiskFreeGB  float64
	DiskTotalGB float64
	Arch        string
}

// Text er det som sendes, på engelsk (det er for utvikleren), én ting per linje.
func (t TechInfo) Text() string {
	var l []string
	if t.CPU != "" {
		l = append(l, fmt.Sprintf("CPU: %s (%d threads)", t.CPU, t.Threads))
	}
	if t.RAMGB > 0 {
		l = append(l, fmt.Sprintf("RAM: %.1f GB", t.RAMGB))
	}
	if t.GPU != "" {
		l = append(l, "Graphics: "+t.GPU)
	}
	if t.ScreenW > 0 {
		l = append(l, fmt.Sprintf("Screen: %d × %d, %d %% scaling, %d monitor(s)", t.ScreenW, t.ScreenH, t.ScalePct, t.Monitors))
	}
	if t.DiskTotalGB > 0 {
		l = append(l, fmt.Sprintf("System disk: %.0f GB free of %.0f GB", t.DiskFreeGB, t.DiskTotalGB))
	}
	if t.Arch != "" {
		l = append(l, "Architecture: "+t.Arch)
	}
	return strings.Join(l, "\n")
}

// cleanHW rydder en tekst fra registeret (fjerner doble mellomrom og rare tegn).
func cleanHW(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < 0x20 {
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 120 {
		s = string(r[:120])
	}
	return s
}
