# Changelog

## v1.2.1
- New light blue and navy look: new logo, new page images (IBM Plex Sans Arabic), new icons for the browser extensions (Chrome, Firefox, Safari), the Windows .exe and the Mac app.
- Removed the old AutoHotkey script. Use the Windows app instead.

## v1.2.0
- Extension for Firefox (`motshakleb-firefox.xpi`) and Safari (unsigned app plus Xcode project), plus install steps for Edge, Brave, Opera and Vivaldi (same Chromium zip).
- `scripts/build-extensions.py` builds the packages. CI now tests the extension in real Chrome and Firefox.

## v1.1.0
- Chrome extension: works with Cmd + \\ on Mac, new right-click item and backup shortcut (Ctrl/Cmd + Shift + ,), works on tabs opened before install.
- New standalone Windows app (tray, starts with Windows) and Mac menu bar app.
- Fixed the release download names used by the README buttons.

## v1.0.0
- Chrome extension (Manifest V3): Ctrl + \ and Ctrl + Shift + \ convert the selection or the whole field.
- Windows app: works system-wide, restores the clipboard after pasting.
- Arabic ⇄ English auto-detected, with the "لا" key and the known Shift-layer letters.
