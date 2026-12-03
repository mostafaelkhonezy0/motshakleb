<div align="center">

<img src="assets/banner.png" alt="Motshakleb" width="100%">

# Motshakleb ⇄ متشقلب

**Typed in the wrong keyboard layout? Press one shortcut and the text fixes itself.**
Arabic ⇄ English. Everything runs on your device.

[![Latest release](https://img.shields.io/github/v/release/mostafaelkhonezy0/motshakleb?style=flat-square&color=35b2f2&label=release)](../../releases/latest)
[![Build](https://img.shields.io/github/actions/workflow/status/mostafaelkhonezy0/motshakleb/build.yml?style=flat-square&label=build)](../../actions)
[![License: MIT](https://img.shields.io/badge/license-MIT-2ea44f?style=flat-square)](LICENSE)

<p align="center"><a href="https://github.com/mostafaelkhonezy0/motshakleb/releases/latest/download/Motshakleb-Windows.exe"><img src="assets/buttons/btn-windows.png" alt="Windows" width="250"></a> <a href="https://github.com/mostafaelkhonezy0/motshakleb/releases/latest/download/Motshakleb-Mac.dmg"><img src="assets/buttons/btn-mac.png" alt="Mac" width="250"></a></p>

<p align="center"><a href="https://github.com/mostafaelkhonezy0/motshakleb/releases/latest/download/motshakleb-chrome-extension.zip"><img src="assets/buttons/btn-chrome.png" alt="Chrome" width="150"></a> <a href="https://github.com/mostafaelkhonezy0/motshakleb/releases/latest/download/motshakleb-chrome-extension.zip"><img src="assets/buttons/btn-edge.png" alt="Edge" width="150"></a> <a href="https://github.com/mostafaelkhonezy0/motshakleb/releases/latest/download/motshakleb-chrome-extension.zip"><img src="assets/buttons/btn-brave.png" alt="Brave" width="150"></a> <a href="https://github.com/mostafaelkhonezy0/motshakleb/releases/latest/download/motshakleb-chrome-extension.zip"><img src="assets/buttons/btn-opera.png" alt="Opera" width="150"></a> <a href="https://github.com/mostafaelkhonezy0/motshakleb/releases/latest/download/motshakleb-chrome-extension.zip"><img src="assets/buttons/btn-vivaldi.png" alt="Vivaldi" width="150"></a></p>

<p align="center"><a href="https://github.com/mostafaelkhonezy0/motshakleb/releases/latest/download/motshakleb-firefox.xpi"><img src="assets/buttons/btn-firefox.png" alt="Firefox" width="150"></a> <a href="https://github.com/mostafaelkhonezy0/motshakleb/releases/latest/download/Motshakleb-Safari.zip"><img src="assets/buttons/btn-safari.png" alt="Safari" width="150"></a></p>

[العربية](README.md) · [All releases](../../releases) · [Report an issue](../../issues)

</div>

<img src="assets/demo.png" alt="Before and after" width="100%">

## Pick your version

<img src="assets/platforms.png" alt="Chrome, Windows and Mac" width="100%">

| Version | Where it works | Download |
|---|---|---|
| **Chromium extension** | Chrome, Edge, Brave, Opera, Vivaldi (Windows, Mac, Linux) | `motshakleb-chrome-extension.zip` |
| **Firefox extension** | Firefox (Windows, Mac, Linux) | `motshakleb-firefox.xpi` |
| **Safari extension** | Safari on Mac (unsigned, see below) | `Motshakleb-Safari.zip` or `Motshakleb-Safari-Xcode-project.zip` |
| **Windows app** | Every Windows program | `Motshakleb-Windows.exe` |
| **Mac app** | Every Mac program | `Motshakleb-Mac.dmg` |

All files are on the [Releases](../../releases) page.

## How to use it

1. Type something in the wrong layout, for example `uvfdm`.
2. Select it, or leave nothing selected to fix the whole field.
3. Press `Ctrl + \` (on a Mac you can also use `Cmd + \`).

Result: `عربية`. If a program reserves `Ctrl + \`, use `Ctrl + Shift + \`.

## Install

### <a name="chrome-extension"></a>Chrome extension (Windows and Mac)
1. Download `motshakleb-chrome-extension.zip` and unzip it.
2. Open `chrome://extensions` and turn on **Developer mode**.
3. Click **Load unpacked** and choose the unzipped folder (the one with `manifest.json`).
4. Refresh any tab that was already open, then type in a field and press `Ctrl + \`.

Extras: right-click selected text and choose "متشقلب: صلّح الكلام", or use `Ctrl/Cmd + Shift + ,`.
It does not work on `chrome://` pages, the Chrome Web Store or Google Docs (canvas editor).

### <a name="windows"></a>Windows app
1. Download `Motshakleb-Windows.exe` and run it. It lives in the system tray.
2. It starts with Windows by default. Right-click the tray icon to turn that off or to quit.
3. Press `Ctrl + \` in any program. The app copies your selection (or selects the whole field), converts it, pastes it back and restores your clipboard.

Windows may show a SmartScreen warning for a new unsigned app: choose **More info**, then **Run anyway**. If a program runs as Administrator, run Motshakleb as Administrator too.

### <a name="mac"></a>Mac app
1. Download `Motshakleb-Mac.dmg`, open it and drag Motshakleb to the Applications folder.
2. The first time, right-click the app and choose **Open**.
3. Allow **Accessibility** when macOS asks (System Settings, Privacy & Security, Accessibility). The app needs it to copy and paste for you.
4. Press `Ctrl + \` or `Cmd + \` in any program. The menu bar icon lets you start it at login.


## Layout map

Same key positions on both layouts (rows are written right-to-left):

```
Arabic:   =-0987654321ذ
          دجحخهعغفقثصض
          \طكمنتالبيسش
          ظزوةىلارؤءئ\

English:  =-0987654321`
          ][poiuytrewq
          \';lkjhgfdsa
          /.,mnbvcxz\
```

- The Arabic `b` key types "لا" (two characters on one key), so it maps back to `b`.
- Known Shift-layer letters: `H` ⇄ أ, `Y` ⇄ إ, `N` ⇄ آ, `B` ⇄ لآ, `G` ⇄ لأ, `T` ⇄ لإ.
- The direction is detected on its own: mostly Arabic letters become English, anything else becomes Arabic.

## Limits

- Typing ل then ا as two separate keys (`g`, `h`) looks the same as the `b` key, so converting back gives `b`, not `gh`.
- Other Shift-layer symbols are not mapped yet.

## Privacy

Everything runs locally. There is no network code, and no text is stored or sent anywhere. The code is open for you to read. Chrome shows the extension as able to "read and change data on all sites" because it has to listen for the shortcut on every page. That is how all-sites extensions work.

## For developers

- `chrome-extension/`: extension source (Manifest V3). `scripts/build-extensions.py` builds the Chromium zip and the Firefox `.xpi` (Manifest V2); CI also converts it for Safari.
- `tests/`: `chromium_test.py` (real Chrome) and `browser_test.py` (real Firefox) type text and press the shortcut.
- `windows/app/`: Windows tray app in Go, with tests for the converter (`go test ./core`).
- `mac/`: Mac menu bar app in Swift.
- `.github/workflows/build.yml`: builds all three. Pushing a version tag attaches them to a release.

## License

[MIT](LICENSE)
