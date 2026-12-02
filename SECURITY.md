# Security

## Reporting a problem

If you find a security problem in Yggdrasill Zip, please tell us privately first:

- **Preferred:** use GitHub's private reporting:
  [Report a vulnerability](https://github.com/yggdrasill-software/yggdrasill-zip/security/advisories/new)
- Or email **yggdrasillsoftware@gmail.com** with "Security" in the subject.

Please include the version (shown in the About window), what happens, and if possible an archive
or steps that show it. Don't post the details publicly before a fix is out.

We are one independent developer, so we can't promise a time, but security problems are fixed
before anything else, released as a patch and mentioned in the release notes.

## Supported versions

Only the latest release gets fixes. The program can update itself from **⟳ Check for updates**.

## What the program does to keep you safe

- **Everything stays on your PC.** Files are never uploaded. The program only goes online when you
  send feedback, or to ask GitHub whether there is a new version.
- **Safe updates.** Updates are only downloaded over HTTPS from this repository's releases, and the
  file is checked against the SHA-256 that GitHub publishes for it before it is used.
- **Dangerous archives are stopped.** Paths like `../` or `C:\`, links that point out of the
  folder, and zip bombs are refused. Existing files are never overwritten. Damaged archives give an
  error message instead of a crash.
- **Mark of the Web.** Files extracted from a downloaded archive keep Windows' warning that they
  came from the internet, and you are asked before a program inside an archive is opened.
- **Passwords** use AES-256. When you change the password on a 7z file, the unencrypted copy is
  made in Windows' temporary folder, never next to the archive (where OneDrive or similar could
  sync it), and deleted straight after.
- **Windows system files** are only loaded from the Windows system folder, never from the
  program's own folder.
- **Reproducible build.** The published `YggdrasillZip.exe` can be rebuilt bit for bit from the
  source code (see the README), so anyone can check that it matches.

## Verify a download

In PowerShell, in the folder where you saved the file:

```
certutil -hashfile YggdrasillZip.exe SHA256
```

The result must be the same as the SHA-256 in the release notes for that version.
