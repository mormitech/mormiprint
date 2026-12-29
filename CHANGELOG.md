# Changelog

All notable changes to mormiPrint are listed here, newest first. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and the versions are the [releases](https://github.com/mormitech/mormiprint/releases).

## 1.0.1 – 2026-12-29

### Fixed
- The macOS Dock and Finder show the app's name as mormiPrint instead of mormiprint.

## 1.0.0 – 2026-12-26

### Fixed
- Check for Updates shows what is new in a version as clean text, without the formatting marks.

## 0.9.0 – 2026-12-25

### Added
- **Check for Updates** (in the mormiPrint menu on macOS, in Help on Windows and Linux). It asks GitHub for the latest release only
  when you choose it. A newer version can be downloaded and installed from the app, which then restarts: the .app on macOS, the
  installed copy on Windows (through the setup program), the program file on Linux. Every download is checked against the
  release's `SHA256SUMS.txt`; a copy that cannot update itself (for one, a Windows copy from the zip) gets the releases page.
- Releases carry a `SHA256SUMS.txt` with the checksums of their files.

### Changed
- A new icon: an open flatbed scanner, with the marmot at the bottom right, as in mormiCommander and mormiAmp.

## 0.8.2 – 2026-10-28

### Changed
- The name in the header and the About box is shown in two colours, **mormi** and **Print**, as in mormiDiskFree.
- The window title no longer shows the version; once a scanner is selected it shows its name, as in "mormiPrint – Brother MFC-L2710DN series".

## 0.8.1 – 2026-10-28

### Changed
- mcPrint is now **mormiPrint**. The app, the window titles, the installer, the downloads (`mormiprint-<version>-...`) and the
  repository (github.com/mormitech/mormiprint) carry the new name. The saved session and settings of an older install are kept in a
  folder of the old name and are not picked up.

### Fixed
- The windows fit the screen. With a high scaling setting in Windows the main window was bigger than the desktop and its title bar could not
  be reached; every window, the details, additional info and About windows too, is now cut down to 90% of the screen at start and centred.

## 0.8.0 – 2026-10-24

### Added
- The picture a scanner offers of itself is shown in the scanner list. A scanner that offers none looks as before.
- **Additional info** button in the scanner's details window. It opens a window with everything else the scanner will tell: links to its web
  pages, what it announced on the network, the jobs it remembers, and usage counters, consumables and error history where the scanner has
  them (read from Brother's and HP's well-known pages). A scanner that has none of it says so.
- Double-click a scanner in the list to open its details, like the **i** button.
- Demo mode (`--mock`): two of the made-up scanners offer a picture, one does not.

### Changed
- The details window lists only how many jobs the scanner keeps; the jobs themselves are in the additional info.
- The field for adding a scanner by address is at the bottom of the scanner list.

### Removed
- The **remove** button on a scanner in the list.
- The **Clear queue** button. Scanners keep their finished jobs as history and answer 404 when asked to delete one (a Brother does), so
  the button could not clear anything, and it reported jobs as cleared when it had not.

## 0.7.1 – 2026-10-24

### Fixed
- Dragging a page no longer flickers. The drop place is found from the row under the pointer and the pointer's position in it, not from
  the card nearest to the pointer, and a page that is still over its own place stays put.

## 0.7.0 – 2026-10-24

### Added
- A **+** between pages sets where the next scan goes; the dashed marker turns into the scanned page.
- Black & white on scanners that refuse it as JPEG (a Brother answers 409): the page is scanned in grey and made black and white here.
- The scanner's job queue is listed in its details, with a Clear queue button.
- Viewer: view-only rotation (**R** / **Shift+R**), nicer previous and next buttons.

### Changed
- A big **Scan** button below the settings. The success message goes away after a minute.
- A gap between the cards in the scanner list.
- A running scan can no longer be cancelled.
