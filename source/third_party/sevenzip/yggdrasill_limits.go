package sevenzip

// Endringer gjort av Yggdrasill Software i denne kopien av
// github.com/bodgit/sevenzip v1.6.5 (BSD-3-lisens, se LICENSE):
//
//   - readFilesInfo avviser hoder som påstår flere enn maxFilesInHeader filer.
//     Uten grensen kan en 7z-fil på 41 byte få programmet til å stoppe med
//     «out of memory» (funn Z1 i gjennomgangen 2026-12-02).
//
// Kopien kan fjernes når feilen er rettet i biblioteket selv.

import "errors"

const maxFilesInHeader = 1_000_000

var errTooManyFiles = errors.New("sevenzip: header claims too many files")
