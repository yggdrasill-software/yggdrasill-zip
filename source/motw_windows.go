//go:build windows

package main

// «Merket fra nettet» (Mark of the Web): Windows husker at en fil er lastet ned
// fra Internett i en skjult strøm som heter Zone.Identifier. Når et slikt arkiv
// pakkes ut, gir vi merket videre til filene inni, slik Utforsker gjør. Da advarer
// Windows (SmartScreen, Office sin beskyttede visning) før et nedlastet program
// eller dokument fra arkivet åpnes.

import (
	"os"
	"strings"
)

const zoneStream = ":Zone.Identifier"

// readZoneID leser merket fra arkivet (første del for oppdelte arkiver).
// Svarer nil hvis arkivet ikke er merket.
func readZoneID(p string) []byte {
	if m := partRe.FindStringIndex(strings.ToLower(p)); m != nil {
		p = p[:m[0]] + ".001"
	}
	b, err := os.ReadFile(p + zoneStream)
	if err != nil || len(b) == 0 || len(b) > 64*1024 || !strings.Contains(string(b), "ZoneId=") {
		return nil
	}
	return b
}

// writeZoneID merker en utpakket fil. Feil ignoreres (f.eks. på FAT32-minnepinner).
func writeZoneID(target string, zone []byte) {
	if zone != nil {
		os.WriteFile(target+zoneStream, zone, 0o644)
	}
}
