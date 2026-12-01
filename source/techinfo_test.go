package main

import (
	"strings"
	"testing"
)

func TestTechInfoText(t *testing.T) {
	ti := TechInfo{CPU: cleanHW("  Intel(R) Core(TM)   i7\t"), Threads: 8, RAMGB: 15.9, GPU: "NVIDIA GeForce RTX 3060",
		ScreenW: 2560, ScreenH: 1440, ScalePct: 125, Monitors: 2, DiskFreeGB: 120.4, DiskTotalGB: 476.3, Arch: "amd64"}
	want := "CPU: Intel(R) Core(TM) i7 (8 threads)\nRAM: 15.9 GB\nGraphics: NVIDIA GeForce RTX 3060\n" +
		"Screen: 2560 × 1440, 125 % scaling, 2 monitor(s)\nSystem disk: 120 GB free of 476 GB\nArchitecture: amd64"
	if got := ti.Text(); got != want {
		t.Fatalf("%q", got)
	}
	if (TechInfo{}).Text() != "" {
		t.Fatal("tom info skal gi tom tekst")
	}
	if len([]rune(cleanHW(strings.Repeat("x", 300)))) != 120 {
		t.Fatal("for lang tekst kortes ikke ned")
	}
}
