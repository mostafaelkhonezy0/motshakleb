<div align="center">

<img src="assets/banner.png" alt="Motshakleb" width="100%">

# Motshakleb ⇄ متشقلب

**Fix text typed with the wrong keyboard layout (Arabic ⇄ English) with one shortcut.**

[![Chrome](https://img.shields.io/badge/Chrome-extension-4285F4?style=flat-square&logo=googlechrome&logoColor=white)](#chrome-extension)
[![Windows](https://img.shields.io/badge/Windows-AutoHotkey_v2-0078D4?style=flat-square&logo=windows&logoColor=white)](#windows)
[![License: MIT](https://img.shields.io/badge/license-MIT-2ea44f?style=flat-square)](LICENSE)

[![Download Chrome extension](https://img.shields.io/badge/⬇_Chrome_extension-ff5e4d?style=for-the-badge)](../../releases/latest/download/motshakleb-chrome-extension.zip)
[![Download Windows script](https://img.shields.io/badge/⬇_Windows_script-5b4bdb?style=for-the-badge)](../../releases/latest/download/Motshakleb.ahk)
[![Download Windows app](https://img.shields.io/badge/⬇_Windows_app_(.exe)-5b4bdb?style=for-the-badge)](../../releases/latest/download/Motshakleb-Windows.exe)
[![Download Mac app](https://img.shields.io/badge/⬇_Mac_app-111111?style=for-the-badge)](../../releases/latest/download/Motshakleb-Mac.zip)

[العربية](README.md) · [All releases](../../releases) · [Report an issue](../../issues)

</div>

<img src="assets/demo.png" alt="Before / after" width="100%">

## Versions

| Version | Works in | Path |
|---|---|---|
| **Chrome extension** | Chrome / Chromium browsers | [`chrome-extension/`](chrome-extension) |
| **Windows (system-wide)** | Any Windows app | [`windows/Motshakleb.ahk`](windows/Motshakleb.ahk) |

## Download

Use the buttons above, grab the files from the [Releases](../../releases) page, or use **Code → Download ZIP** for the whole repo.

## Install

### <a name="chrome-extension"></a>Chrome extension
1. Unzip `motshakleb-chrome-extension.zip` (or use the `chrome-extension` folder).
2. Open `chrome://extensions` and enable **Developer mode**.
3. Click **Load unpacked** and select the folder containing `manifest.json`.
4. Type in any field and press `Ctrl + \`.

With a selection, only the selection is converted. With no selection, the whole field is converted. On non-editable text, select it and press the shortcut: the fixed text is copied to the clipboard.

Not supported: Google Docs (canvas-based editor), `chrome://` pages, the Chrome Web Store.

### <a name="windows"></a>Windows
1. Install [AutoHotkey **v2**](https://www.autohotkey.com).
2. Double-click `Motshakleb.ahk` (it appears in the system tray).
3. Press `Ctrl + \` in any app. It copies the selection (or selects the whole field), converts it, pastes it back and restores your previous clipboard.

Run at startup: press `Win + R`, type `shell:startup`, and put a shortcut to `Motshakleb.ahk` there. To build a standalone `.exe`, use **Ahk2Exe** (installed with AutoHotkey).

## Shortcuts

- `Ctrl + \`: main shortcut
- `Ctrl + Shift + \`: alternative when an app reserves `Ctrl + \`

Both work on either backslash key (main one and the extra key next to left Shift).

By default the Windows script ignores `chrome.exe` so text is not converted twice when the extension is installed. Set `excludedApps := []` at the top of the script to change that.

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
- Direction is auto-detected: mostly Arabic letters → English, otherwise → Arabic.

## Limitations

- Typing ل then ا as two separate keys (`g`, `h`) looks identical to the `b` key, so converting back yields `b`, not `gh`.
- Other Shift-layer symbols are not mapped yet.
- Windows: if an app runs as Administrator, run the script as Administrator too.

## Privacy

Everything runs locally: no network access, and no text is stored or sent anywhere. The code is open for you to review.

Note: the Chrome extension has to run on every site to listen for the shortcut and edit the text you choose, so Chrome shows it as able to "read and change data on all sites". That is how all-sites content scripts work; the extension itself contains no network code.

## License

[MIT](LICENSE)


## Standalone apps (no AutoHotkey needed)

- **Windows:** download `Motshakleb-Windows.exe` and run it. It sits in the tray, starts with Windows by default (right-click the tray icon to turn that off or quit), and works in any program with `Ctrl + \` (or `Ctrl + Shift + \`).
- **Mac:** download `Motshakleb-Mac.zip`, unzip, move `Motshakleb.app` to Applications. The first time, right-click it and choose Open. Allow **Accessibility** when macOS asks (System Settings > Privacy & Security > Accessibility), so the app can copy and paste for you. Shortcut: `Ctrl + \` or `Cmd + \`.
- **Mac browser extension:** the same `chrome-extension` folder works in Chrome, Edge and Brave on Mac (`Cmd + \` or `Ctrl + \`). In Chrome there is also a right-click item "متشقلب: صلّح الكلام".
- Chrome extension: if it seems to do nothing, refresh the tab (tabs opened before you installed it need one refresh), and note it does not work on `chrome://` pages or the Chrome Web Store.
