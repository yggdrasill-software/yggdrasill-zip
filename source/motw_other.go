//go:build !windows

package main

// Merket fra nettet finnes bare på Windows.

func readZoneID(p string) []byte             { return nil }
func writeZoneID(target string, zone []byte) {}
