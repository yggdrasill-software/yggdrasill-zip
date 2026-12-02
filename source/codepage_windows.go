//go:build windows

package main

// Finner Windows' «ANSI»-tegnsett, som 7-Zip og andre bruker for zip-passord.

import (
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
)

func init() {
	acp, _, _ := kernel32.NewProc("GetACP").Call()
	ansiEncoding = codePageEncoding(int(acp))
	oem, _, _ := kernel32.NewProc("GetOEMCP").Call()
	oemEncoding = oemCodePageEncoding(int(oem))
}

// oemCodePageEncoding: tegnsettet for gamle zip-filnavn. nil = bruk CP865-reserven.
func oemCodePageEncoding(cp int) encoding.Encoding {
	switch cp {
	case 437:
		return charmap.CodePage437
	case 850:
		return charmap.CodePage850
	case 852:
		return charmap.CodePage852
	case 855:
		return charmap.CodePage855
	case 858:
		return charmap.CodePage858
	case 860:
		return charmap.CodePage860
	case 862:
		return charmap.CodePage862
	case 863:
		return charmap.CodePage863
	case 865:
		return charmap.CodePage865
	case 866:
		return charmap.CodePage866
	case 932, 936, 949, 950, 874, 1258:
		return codePageEncoding(cp)
	}
	return nil
}

func codePageEncoding(cp int) encoding.Encoding {
	switch cp {
	case 1250:
		return charmap.Windows1250
	case 1251:
		return charmap.Windows1251
	case 1252:
		return charmap.Windows1252
	case 1253:
		return charmap.Windows1253
	case 1254:
		return charmap.Windows1254
	case 1255:
		return charmap.Windows1255
	case 1256:
		return charmap.Windows1256
	case 1257:
		return charmap.Windows1257
	case 1258:
		return charmap.Windows1258
	case 874:
		return charmap.Windows874
	case 932:
		return japanese.ShiftJIS
	case 936:
		return simplifiedchinese.GBK
	case 949:
		return korean.EUCKR
	case 950:
		return traditionalchinese.Big5
	}
	return encoding.Nop // f.eks. UTF-8 (65001): da brukes passordet som det er
}
