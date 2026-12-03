// متشقلب - macOS menu bar app. Ctrl+\ (or Cmd+\, or Ctrl+Shift+\) fixes the selected text
// (or the whole field) typed on the wrong keyboard layout (Arabic <-> English).
import Cocoa
import Carbon.HIToolbox
import ServiceManagement

// MARK: converter (same map as the Chrome extension and the Windows app)
let arRows: [[String]] = [
    ["=", "-", "0", "9", "8", "7", "6", "5", "4", "3", "2", "1", "ذ"],
    ["د", "ج", "ح", "خ", "ه", "ع", "غ", "ف", "ق", "ث", "ص", "ض"],
    ["\\", "ط", "ك", "م", "ن", "ت", "ا", "ل", "ب", "ي", "س", "ش"],
    ["ظ", "ز", "و", "ة", "ى", "لا", "ر", "ؤ", "ء", "ئ", "\\"],
]
let enRows: [[String]] = [
    ["=", "-", "0", "9", "8", "7", "6", "5", "4", "3", "2", "1", "`"],
    ["]", "[", "p", "o", "i", "u", "y", "t", "r", "e", "w", "q"],
    ["\\", "'", ";", "l", "k", "j", "h", "g", "f", "d", "s", "a"],
    ["/", ".", ",", "m", "n", "b", "v", "c", "x", "z", "\\"],
]
let shiftEn2Ar = ["H": "أ", "Y": "إ", "N": "آ", "B": "لآ", "G": "لأ", "T": "لإ"]
let shiftAr2En = ["أ": "H", "إ": "Y", "آ": "N", "لآ": "B", "لأ": "G", "لإ": "T"]
let ligatures: [Character: String] = ["ﻻ": "b", "ﻼ": "b", "ﻷ": "G", "ﻸ": "G", "ﻹ": "T", "ﻺ": "T", "ﻵ": "B", "ﻶ": "B"]

var en2ar = [String: String]()
var ar2en = [String: String]()
func buildMaps() {
    for (r, row) in arRows.enumerated() {
        for (i, ar) in row.enumerated() {
            let en = enRows[r][i]
            en2ar[en] = ar
            if ar2en[ar] == nil { ar2en[ar] = en }
        }
    }
}

func isArabic(_ u: Unicode.Scalar) -> Bool {
    let v = u.value
    return (0x0600...0x06FF).contains(v) || (0xFB50...0xFDFF).contains(v) || (0xFE70...0xFEFF).contains(v)
}

func convert(_ text: String) -> String {
    var ar = 0, en = 0
    for u in text.unicodeScalars {
        if isArabic(u) { ar += 1 }
        else if (u.value >= 65 && u.value <= 90) || (u.value >= 97 && u.value <= 122) { en += 1 }
    }
    var out = ""
    if ar > en {
        let chars = Array(text)
        var i = 0
        while i < chars.count {
            let ch = chars[i]
            if let v = ligatures[ch] { out += v; i += 1; continue }
            if ch == "ل", i + 1 < chars.count {
                let pair = String(ch) + String(chars[i + 1])
                if let v = shiftAr2En[pair] { out += v; i += 2; continue }
                if pair == "لا" { out += "b"; i += 2; continue }
            }
            let s = String(ch)
            if let v = shiftAr2En[s] { out += v }
            else if let v = ar2en[s] { out += v }
            else { out += s }
            i += 1
        }
    } else {
        for ch in text {
            let s = String(ch)
            if let v = shiftEn2Ar[s] { out += v }
            else if let v = en2ar[s] { out += v }
            else if let v = en2ar[s.lowercased()] { out += v }
            else { out += s }
        }
    }
    return out
}

// MARK: keyboard events
func sendCmd(_ key: CGKeyCode) {
    let src = CGEventSource(stateID: .combinedSessionState)
    let down = CGEvent(keyboardEventSource: src, virtualKey: key, keyDown: true)
    let up = CGEvent(keyboardEventSource: src, virtualKey: key, keyDown: false)
    down?.flags = .maskCommand
    up?.flags = .maskCommand
    down?.post(tap: .cghidEventTap)
    up?.post(tap: .cghidEventTap)
}
let kC: CGKeyCode = 8, kV: CGKeyCode = 9, kA: CGKeyCode = 0

func copySelection() -> String? {
    let pb = NSPasteboard.general
    let before = pb.changeCount
    sendCmd(kC)
    for _ in 0..<25 {
        usleep(20_000)
        if pb.changeCount != before { return pb.string(forType: .string) }
    }
    return nil
}

var busy = false
func fix() {
    if busy { return }
    busy = true
    let pb = NSPasteboard.general
    let saved = pb.string(forType: .string)
    DispatchQueue.global().async {
        usleep(150_000) // let the user release the shortcut keys
        var text = copySelection()
        if text == nil || text!.isEmpty {
            sendCmd(kA)
            usleep(80_000)
            text = copySelection()
        }
        if let t = text, !t.isEmpty {
            DispatchQueue.main.sync {
                pb.clearContents()
                pb.setString(convert(t), forType: .string)
            }
            usleep(50_000)
            sendCmd(kV)
            usleep(350_000)
        }
        DispatchQueue.main.sync {
            if let s = saved { pb.clearContents(); pb.setString(s, forType: .string) }
            busy = false
        }
    }
}

// MARK: hotkeys (Carbon, works without extra permission; sending keys needs Accessibility)
var hotKeyRefs: [EventHotKeyRef?] = []
func registerHotKeys() {
    var spec = EventTypeSpec(eventClass: OSType(kEventClassKeyboard), eventKind: UInt32(kEventHotKeyPressed))
    InstallEventHandler(GetApplicationEventTarget(), { _, _, _ in fix(); return noErr }, 1, &spec, nil, nil)
    let combos: [(UInt32, UInt32)] = [
        (UInt32(controlKey), UInt32(kVK_ANSI_Backslash)),
        (UInt32(cmdKey), UInt32(kVK_ANSI_Backslash)),
        (UInt32(controlKey | shiftKey), UInt32(kVK_ANSI_Backslash)),
        (UInt32(controlKey), UInt32(kVK_ISO_Section)),
    ]
    for (i, c) in combos.enumerated() {
        var ref: EventHotKeyRef?
        let id = EventHotKeyID(signature: OSType(0x4D544B42), id: UInt32(i + 1))
        RegisterEventHotKey(c.1, c.0, id, GetApplicationEventTarget(), 0, &ref)
        hotKeyRefs.append(ref)
    }
}

// MARK: app
class AppDelegate: NSObject, NSApplicationDelegate {
    var item: NSStatusItem!
    func applicationDidFinishLaunching(_ n: Notification) {
        buildMaps()
        registerHotKeys()
        item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
        item.button?.title = "⇄ متشقلب"
        let menu = NSMenu()
        menu.addItem(withTitle: "Fix text now (Ctrl + \\)", action: #selector(fixNow), keyEquivalent: "")
        menu.addItem(NSMenuItem.separator())
        let login = NSMenuItem(title: "Start at login", action: #selector(toggleLogin), keyEquivalent: "")
        menu.addItem(login)
        menu.addItem(withTitle: "Accessibility permission…", action: #selector(askAccess), keyEquivalent: "")
        menu.addItem(NSMenuItem.separator())
        menu.addItem(withTitle: "Quit", action: #selector(NSApplication.terminate(_:)), keyEquivalent: "q")
        item.menu = menu
        if !AXIsProcessTrustedWithOptions([kAXTrustedCheckOptionPrompt.takeUnretainedValue() as String: true] as CFDictionary) {
            // the system prompt asks the user to allow Accessibility (needed to copy and paste for the user)
        }
        if #available(macOS 13.0, *), !UserDefaults.standard.bool(forKey: "init") {
            try? SMAppService.mainApp.register()
            UserDefaults.standard.set(true, forKey: "init")
        }
    }
    @objc func fixNow() { DispatchQueue.main.asyncAfter(deadline: .now() + 0.3) { fix() } }
    @objc func askAccess() {
        _ = AXIsProcessTrustedWithOptions([kAXTrustedCheckOptionPrompt.takeUnretainedValue() as String: true] as CFDictionary)
    }
    @objc func toggleLogin(_ sender: NSMenuItem) {
        if #available(macOS 13.0, *) {
            if SMAppService.mainApp.status == .enabled { try? SMAppService.mainApp.unregister() }
            else { try? SMAppService.mainApp.register() }
        }
    }
    func menuNeedsUpdate(_ menu: NSMenu) {}
}

let app = NSApplication.shared
app.setActivationPolicy(.accessory)
let delegate = AppDelegate()
app.delegate = delegate
app.run()
