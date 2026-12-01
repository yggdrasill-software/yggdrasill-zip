package main

// Kobling til søsterprogrammet Yggdrasill PDF: PDF-filer i et arkiv kan åpnes
// rett i det. Zip virker helt likt uten; da åpnes PDF-er med Windows' vanlige program.
// Leter samme steder som Yggdrasill PDF leter etter Zip.

import (
	"os"
	"path/filepath"
	"strings"
)

const PDFExeName = "YggdrasillPDF.exe"

// FindPDFExe leter etter YggdrasillPDF.exe ved siden av Zip, i undermappen
// «Yggdrasill PDF» og i søstermappen «..\Yggdrasill PDF». Tom hvis den ikke finnes.
func FindPDFExe(exeDir string) string {
	for _, c := range []string{
		filepath.Join(exeDir, PDFExeName),
		filepath.Join(exeDir, "Yggdrasill PDF", PDFExeName),
		filepath.Join(filepath.Dir(exeDir), "Yggdrasill PDF", PDFExeName),
	} {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ""
}

func IsPDFName(name string) bool {
	return strings.EqualFold(filepath.Ext(strings.TrimSuffix(name, "/")), ".pdf")
}
