### Flameshot Version

15.0.0 (official AppImage from the v15.0.0 release); the path code is unchanged on master (974770a71)

### Installation Type

AppImage

### Operating System type and version

Linux (Ubuntu 24.04 x86_64)

### Description

The AppImage never finds Flameshot's own `.qm` files, so the interface stays in English whatever language is set. With `uiLanguage=ta` it prints `"No Flameshot translation found for ta"` and the Capture Launcher is in English. The Debian 13 package from the same release, with the same setting, shows the launcher in Tamil.

`PathInfo::translationsPaths()` searches `APP_PREFIX/share/flameshot/translations`, `<binary dir>/translations`, `/usr/share/flameshot/translations` and `/usr/local/share/flameshot/translations`. Linux-pack.yml builds the AppImage with `-DCMAKE_INSTALL_PREFIX=/usr`, so `APP_PREFIX` points at the host's `/usr`, while the AppImage's 43 `.qm` files sit at `usr/share/flameshot/translations` inside the image, next to `usr/bin`. Adding `<binary dir>/../share/flameshot/translations` to the list would cover it.

### Steps to reproduce

1. In `~/.config/flameshot/flameshot.ini` set `uiLanguage=ta`.
2. Start the AppImage and run `flameshot launcher` (or open the launcher from the tray).
3. The launcher is in English, and the terminal shows `No Flameshot translation found for ta`.
4. Install `flameshot-15.0.0-1.debian-13.*.deb` from the same release with the same setting: the launcher is in Tamil.
5. In the AppImage, Configuration → Interface → UI language offers only "auto", since the list is built from the same search paths, so there is no way to pick a language.

### Screenshots or screen recordings

The Capture Launcher from the AppImage and from the Debian package with the same setting, and the AppImage's UI language list (attached).

Found while bug hunting translation files with lexicon, a tool I built.
