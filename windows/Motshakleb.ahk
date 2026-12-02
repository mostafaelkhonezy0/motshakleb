#Requires AutoHotkey v2.0
#SingleInstance Force
; ============================================================
;  متشقلب (Motshakleb) — نسخة الكمبيوتر كله (Windows)
;  بيصلّح الكلام المكتوب بلغة الكيبورد الغلط (عربي <-> إنجليزي) في أي برنامج.
;  الاختصار: Ctrl + \   (أو Ctrl + Shift + \ لو برنامج حاجز الأول)
;   - لو فيه تحديد: بيتحوّل المحدد.
;   - لو مفيش تحديد: بيحدد الحقل كله (Ctrl+A) ويتحوّل.
;  محتاج AutoHotkey v2:  https://www.autohotkey.com
; ============================================================

; برامج الاختصار ما يشتغلش فيها (علشان ما يتحولش مرتين لو إضافة كروم متركبة).
; لو عايز الاختصار يشتغل في كروم كمان، خلّيها فاضية: excludedApps := []
excludedApps := ["chrome.exe"]

A_IconTip := "متشقلب — Ctrl + \"

arRows := [
    ["=", "-", "0", "9", "8", "7", "6", "5", "4", "3", "2", "1", "ذ"],
    ["د", "ج", "ح", "خ", "ه", "ع", "غ", "ف", "ق", "ث", "ص", "ض"],
    ["\", "ط", "ك", "م", "ن", "ت", "ا", "ل", "ب", "ي", "س", "ش"],
    ["ظ", "ز", "و", "ة", "ى", "لا", "ر", "ؤ", "ء", "ئ", "\"]
]
enRows := [
    ["=", "-", "0", "9", "8", "7", "6", "5", "4", "3", "2", "1", "``"],
    ["]", "[", "p", "o", "i", "u", "y", "t", "r", "e", "w", "q"],
    ["\", "'", ";", "l", "k", "j", "h", "g", "f", "d", "s", "a"],
    ["/", ".", ",", "m", "n", "b", "v", "c", "x", "z", "\"]
]

en2ar := Map()
ar2en := Map()
for r, row in arRows {
    for i, a in row {
        e := enRows[r][i]
        en2ar[e] := a
        if !ar2en.Has(a)
            ar2en[a] := e
    }
}

; حروف Shift المعروفة في الكيبورد العربي (لو الحرف الإنجليزي كبير)
shiftEn2Ar := Map("H", "أ", "Y", "إ", "N", "آ", "B", "لآ", "G", "لأ", "T", "لإ")
shiftAr2En := Map("أ", "H", "إ", "Y", "آ", "N", "لآ", "B", "لأ", "G", "لإ", "T")
; أشكال "لا" المدمجة
ligs := Map("ﻻ", "b", "ﻼ", "b", "ﻷ", "G", "ﻸ", "G", "ﻹ", "T", "ﻺ", "T", "ﻵ", "B", "ﻶ", "B")

IsExcluded() {
    try {
        exe := WinGetProcessName("A")
    } catch {
        return false
    }
    for app in excludedApps {
        if (exe = app)
            return true
    }
    return false
}

Convert(text) {
    arCount := StrLen(RegExReplace(text, "[^\x{0600}-\x{06FF}\x{FB50}-\x{FDFF}\x{FE70}-\x{FEFF}]"))
    enCount := StrLen(RegExReplace(text, "[^A-Za-z]"))
    out := ""
    len := StrLen(text)
    i := 1
    if (arCount > enCount) {
        ; عربي -> إنجليزي
        while (i <= len) {
            ch := SubStr(text, i, 1)
            if ligs.Has(ch) {
                out .= ligs[ch]
                i += 1
                continue
            }
            if (ch == "ل") {
                pair := ch . SubStr(text, i + 1, 1)
                if shiftAr2En.Has(pair) {
                    out .= shiftAr2En[pair]
                    i += 2
                    continue
                }
                if (pair == "لا") {
                    out .= "b"
                    i += 2
                    continue
                }
            }
            if shiftAr2En.Has(ch)
                out .= shiftAr2En[ch]
            else if ar2en.Has(ch)
                out .= ar2en[ch]
            else
                out .= ch
            i += 1
        }
    } else {
        ; إنجليزي -> عربي
        while (i <= len) {
            ch := SubStr(text, i, 1)
            low := StrLower(ch)
            if shiftEn2Ar.Has(ch)
                out .= shiftEn2Ar[ch]
            else if en2ar.Has(ch)
                out .= en2ar[ch]
            else if en2ar.Has(low)
                out .= en2ar[low]
            else
                out .= ch
            i += 1
        }
    }
    return out
}

Fix() {
    KeyWait "Shift", "T1"   ; علشان Ctrl+Shift+\ ما يبقاش Ctrl+Shift+C
    saved := ClipboardAll()
    A_Clipboard := ""
    Send "^c"
    if !ClipWait(0.4) {
        ; مفيش تحديد: حدّد الحقل كله
        Send "^a"
        Sleep 60
        Send "^c"
        if !ClipWait(0.4) {
            A_Clipboard := saved
            return
        }
    }
    text := A_Clipboard
    A_Clipboard := Convert(text)
    ClipWait(0.5)
    Send "^v"
    Sleep 300
    A_Clipboard := saved
}

; الاختصار على زر \ (بالـ scancode علشان يشتغل في أي لغة كيبورد) — الزر الأساسي والتاني اللي جنب Shift
#HotIf !IsExcluded()
^SC02B::Fix()
^SC056::Fix()
^+SC02B::Fix()   ; Ctrl+Shift+\  (لو برنامج حاجز Ctrl+\)
^+SC056::Fix()
#HotIf
