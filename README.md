# Yggdrasill Zip

A small, free Windows program to zip and unzip files and folders.
No ads, no sign-in, no subscription, no trial and no nagging.
Everything happens on your own PC.

One file, no installation: `YggdrasillZip.exe`.

<p align="center">
  <img src="screenshots/main-light.png" width="49%" alt="Yggdrasill Zip main window, light mode">
  <img src="screenshots/main-dark.png" width="49%" alt="Yggdrasill Zip main window, dark mode">
</p>

## Features

- **Zip files and folders to zip or 7z**, just by dragging them into the window
- **Extract** zip, 7z, rar, tar, tar.gz, tar.bz2, tar.xz, tar.zst, gz, bz2, xz and zst
- **View contents** of an archive and extract only the files you want
- **Passwords** with strong AES-256 encryption (works with 7-Zip and WinRAR); add, change or remove a password on an existing zip or 7z file
- **Recent files and your own folders**: a panel shows the archives you used recently, or the archives in folders you pick (Downloads is suggested), with big **Extract** and **Show contents** buttons
- **Choose where to extract**: next to the archive, always to a folder you choose, or ask every time
- **Share** archives with Windows' share window (email, Teams, Nearby Sharing …), or copy them to paste anywhere
- **⚙ Settings** for things you rarely change, a **resizable** window and easy-to-read text
- **Split** large files into parts (for example 25 MB for email)
- **7z** with LZMA2 on several CPU cores, usually much smaller than zip
- **Explorer right-click menu**: "Zip with Yggdrasill" and "Extract here" (optional, no admin needed)
- Open PDFs from an archive directly in the sister program [Yggdrasill PDF](https://github.com/yggdrasill-software/yggdrasill-pdf)
- A welcome window the first time: language, appearance, make it your default archive program, Start menu and desktop shortcuts
- **What's new** shows the whole change log, and you can **go back to an earlier version** from the update window if a new one causes problems
- English and Norwegian, light/dark mode

## Download

Get the latest version here:
**[Download Yggdrasill Zip](https://github.com/yggdrasill-software/yggdrasill-zip/releases/latest)**

Download the file **`YggdrasillZip.exe`** under *Assets*.

## How to run

1. Save `YggdrasillZip.exe` anywhere you like (for example your Desktop or Documents folder).
2. Double-click it. There is nothing to install.

The program is not digitally signed, so Windows SmartScreen may say
"Windows protected your PC". Click **More info**, then **Run anyway**. This only happens the first time.

## Languages and appearance

The program is available in **English** and **Norwegian**. It starts in English; pick your
language with the flag button at the top of the window. Choose light, dark or "same as Windows".
Your choices are remembered.

Would you like another language? Tell us with **✉ Feedback** in the program. We read and consider
every language request, and add languages when people ask for them.

## Updates

Click **⟳ Check for updates** at the bottom right. If there is a new version, you see what is new
and can update with one click. The program replaces itself safely and restarts.
The welcome window recommends checking automatically at startup (you can turn it off). The check only asks GitHub whether there is a new version; nothing is downloaded until you press the button, and without internet it is simply skipped.
If a new version causes problems, **Go back to an earlier version…** in the update window installs an earlier release (checked with SHA-256).

## Feedback

Questions, bugs or wishes? Click **✉ Feedback** in the program, write your message and click
**Send**. No email program needed. You can also write to yggdrasillsoftware@gmail.com.

## Privacy

Yggdrasill Zip collects nothing about you: no account, no ads, no tracking and no statistics. This is also explained in the About window.
It only goes online in these cases:

- when you click **Send** in the feedback window (your message, plus program version,
  Windows version and language, shown before you send), and
- when it checks for updates (at startup if you keep that on, or when you click the button). It only asks GitHub whether a new version exists, and sends nothing about you.

Your files never leave your PC.

Technical info about the PC is only included in feedback if you tick the box for it (you can see exactly what is sent first).
If the program crashes, an error report is saved on your PC only, and you are asked next time whether to send it.

## Known issues and limitations

We prefer to be open about what the program can't do (yet):

- **Windows SmartScreen warning.** The program is not digitally signed, so Windows may say
  "Windows protected your PC" the first time. Click **More info → Run anyway**.
- **RAR can be extracted, but not created.** The RAR format is licence-protected, and only WinRAR may create it. This is the same in 7-Zip and other free programs.
- **RAR, tar and split archives (.001) can't get a new password.**
- **Very old RAR files** (RAR 1.x, from before 2000) are not supported.
- **Encrypted zip files don't open in Windows' built-in zip support.** They open in
  Yggdrasill Zip, 7-Zip and WinRAR. Send the file without a password if the receiver only has Windows.
- **Windows 11 right-click menu:** our entries are under "Show more options", because Windows only
  lets large, signed apps into the short menu.
- **Zip files packed with Deflate64, BZip2 or LZMA can't be extracted yet.** You get a message
  saying so; 7-Zip can open them.

Found a bug? Use **✉ Feedback** in the program or open an issue here. Small fixes are released as
patches (for example 1.8.1), and you can update from inside the program.
Security problems: see [SECURITY.md](SECURITY.md).

## Plans

Yggdrasill Zip is made by one independent developer, mainly for everyday use by the developer,
friends and family. We keep the plans modest and don't promise dates:

- Fixing bugs reported by users always comes first.
- Right now we are using the program ourselves for a while, without new features, and then making
  the windows simpler.
- After that, one new thing at a time. First in line: extracting zip files packed with Deflate64.

What actually gets done depends on feedback and on what can be done well while keeping the program
small, simple and private.

## Source code and license

The source code is in the [`source`](source) folder. It is written in Go and talks directly to
the Windows API (no GUI libraries). It uses [bodgit/sevenzip](https://github.com/bodgit/sevenzip),
[nwaples/rardecode](https://github.com/nwaples/rardecode), [ulikunitz/xz](https://github.com/ulikunitz/xz)
and [klauspost/compress](https://github.com/klauspost/compress).
`source/third_party/sevenzip` is a copy of bodgit/sevenzip v1.6.5 with one small safety limit
added (a damaged 7z header can no longer make the program run out of memory).

### Build it yourself, and check that the download is the same

`YggdrasillZip.exe` can be rebuilt **bit for bit** from the source code. Install exactly
[Go 1.27.4](https://go.dev/dl/) and double-click `source\bygg.bat`, or run this in the `source` folder:

```
go test .
go build -trimpath -buildvcs=false -ldflags "-H windowsgui -s -w" -o YggdrasillZip.exe .
certutil -hashfile YggdrasillZip.exe SHA256
```

The SHA-256 is the same as the one in the release notes of that version. That way anyone can
check that the program you download is exactly what the source code says. (A newer Go version
also works, but gives a slightly different file.)

The program texts are written in Norwegian and translated to English with help from AI.
Corrections are welcome.

Yggdrasill Zip is released under the [MIT License](LICENSE).

## Sister program

**[Yggdrasill PDF](https://github.com/yggdrasill-software/yggdrasill-pdf)**: merge, split, compress,
rotate and read PDFs (with table of contents, bookmarks and libraries), and turn images into PDF. Its "Zip file" button sends files straight to Yggdrasill Zip.

## About

Yggdrasill is a small family of simple programs for Windows. No ads, no sign-in, no subscription
and no watermarks. Everything happens on your own PC.

The name comes from Yggdrasill, the world tree in Norse mythology, which stretches its branches over
the whole earth and gives life and health. The Bible has a similar picture: the tree of life, with
leaves "for the healing of the nations", and the tree where the birds of the air make their nests.
That is how I want these programs to be: something useful that everyone can use.

Today a lot of software is about subscriptions, ads and collecting data. I want to offer a cleaner
and less greedy alternative to the tools most people use every day. Most Yggdrasill programs are
free. If a program is ever going to cost something, it will be very affordable: you pay once and
own the program forever, with all updates.

Made by Yggdrasill Software, Norway (independent developer), with help from AI (Claude).
