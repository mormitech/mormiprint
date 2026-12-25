# Build Directory

The build directory is used to house all the build files and assets for your application. 

The structure is:

* bin - Output directory
* darwin - macOS specific files
* windows - Windows specific files

## Mac

The `darwin` directory holds files specific to Mac builds.
These may be customised and used as part of the build. To return these files to the default state, simply delete them
and
build with `wails build`.

The directory contains the following files:

- `Info.plist` - the main plist file used for Mac builds. It is used when building using `wails build`.
- `Info.dev.plist` - same as the main plist file but used when building using `wails dev`.

## Windows

The `windows` directory contains the manifest and rc files used when building with `wails build`.
These may be customised for your application. To return these files to the default state, simply delete them and
build with `wails build`.

- `icon.ico` - The icon used for the application. This is used when building using `wails build`. If you wish to
  use a different icon, simply replace this file with your own. If it is missing, a new `icon.ico` file
  will be created using the `appicon.png` file in the build directory.
- `installer/*` - The files used to create the Windows installer. These are used when building using `wails build`.
- `info.json` - Application details used for Windows builds. The data here will be used by the Windows installer,
  as well as the application itself (right click the exe -> properties -> details)
- `wails.exe.manifest` - The main application manifest file.
## The icon

`appicon.svg` is the drawing the icon is made from: the open flatbed scanner (drawn for this) with the marmot of
mormiCommander's `build/appicon.svg` at the bottom right, on the same tile as mormiCommander and mormiAmp. The build
does not read it. After a change, make the other two again:

    rsvg-convert build/appicon.svg -w 1024 -h 1024 -o build/appicon.png
    python3 -c "from PIL import Image; Image.open('build/appicon.png').save('build/windows/icon.ico', sizes=[(s, s) for s in (16, 24, 32, 48, 64, 128, 256)])"

`wails build` makes the macOS `iconfile.icns` from `appicon.png`.
