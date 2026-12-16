# Flameshot 15.0.0: live reproduction

Two official builds from the v15.0.0 GitHub release, both checksums matched the release digests:

- `Flameshot-15.0.0.x86_64.AppImage` (from `…-artifact-appimage-x86_64.zip`), run in an x86_64 Ubuntu 24.04 container on a virtual X display;
- `flameshot-15.0.0-1.debian-13.arm64.deb` (from `…-artifact-debian-13-arm64.zip`), installed in a Debian 13 arm64 container.

Language is set with `uiLanguage` in `~/.config/flameshot/flameshot.ini` (the value Configuration → Interface → UI language writes), then Flameshot is restarted. Screenshots are the Capture Launcher window only (`flameshot launcher`).

## The AppImage never loads Flameshot's own translations

1. `uiLanguage=ta`, start the AppImage and open the Capture Launcher.
2. The launcher is in English, and Flameshot prints `"No Flameshot translation found for ta"` (`01-appimage-ta-launcher-english.png`).
3. The same setting with the Debian package gives a Tamil launcher ("பிடிப்பு துவக்கி") (`02-debian-package-ta-launcher-tamil.png`).
4. In the AppImage, Configuration → Interface → UI language offers only "auto", because the list is built from the same search paths (`03-appimage-ui-language-only-auto.png`). A user can't pick a language, and "auto" finds nothing either.

Cause: `PathInfo::translationsPaths()` (src/utils/pathinfo.cpp) searches `APP_PREFIX/share/flameshot/translations`, `<binary dir>/translations`, `/usr/share/flameshot/translations` and `/usr/local/share/flameshot/translations`. The AppImage is built with `-DCMAKE_INSTALL_PREFIX=/usr` (Linux-pack.yml), so `APP_PREFIX` is the host's `/usr`. Its 43 `.qm` files are inside the image at `usr/share/flameshot/translations`, next to `usr/bin`, which none of those paths reach. Unchanged on master (974770a71).

## Not reproduced live

The 23 strings with broken placeholders (Tamil 12, Greek 6, …) are error messages about the settings file, update notices, multi-monitor labels and colour-palette names. Under a single virtual screen, with update checks off and a clean settings file, none of them came up. They are verified only by compiling the shipped `.ts` files with lrelease and looking them up with QTranslator.
