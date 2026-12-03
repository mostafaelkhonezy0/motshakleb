<div align="center">

<img src="assets/banner.png" alt="متشقلب — Motshakleb" width="100%">

# متشقلب ⇄ Motshakleb

**بيصلّح الكلام اللي اتكتب بلغة الكيبورد الغلط (عربي ⇄ إنجليزي) بضغطة واحدة.**

[![Chrome](https://img.shields.io/badge/Chrome-extension-4285F4?style=flat-square&logo=googlechrome&logoColor=white)](#-إضافة-كروم)
[![Windows](https://img.shields.io/badge/Windows-AutoHotkey_v2-0078D4?style=flat-square&logo=windows&logoColor=white)](#-نسخة-الكمبيوتر-windows)
[![License: MIT](https://img.shields.io/badge/license-MIT-2ea44f?style=flat-square)](LICENSE)

[![تنزيل إضافة كروم](https://img.shields.io/badge/⬇_Chrome_extension-ff5e4d?style=for-the-badge)](../../releases/latest/download/motshakleb-chrome-extension.zip)
[![تنزيل نسخة ويندوز](https://img.shields.io/badge/⬇_Windows_script-5b4bdb?style=for-the-badge)](../../releases/latest/download/Motshakleb.ahk)
[![تنزيل برنامج ويندوز](https://img.shields.io/badge/⬇_Windows_app_(.exe)-5b4bdb?style=for-the-badge)](../../releases/latest/download/Motshakleb-Windows.exe)
[![تنزيل برنامج ماك](https://img.shields.io/badge/⬇_Mac_app-111111?style=for-the-badge)](../../releases/latest/download/Motshakleb-Mac.zip)

[English](README.en.md) · [كل الإصدارات](../../releases) · [بلّغ عن مشكلة](../../issues)

</div>

<div dir="rtl">

## إزاي بيشتغل؟

اكتب عادي، ولو لقيت الكلام طالع بلغة غلط، حدّده (أو سيب الحقل كله) واضغط **`Ctrl + \`**.

<img src="assets/demo.png" alt="قبل وبعد" width="100%">

| اللي اتكتب | بعد التصحيح |
|---|---|
| `uvfdm` | عربية |
| `ثىلمهسا` | english |
| `عربية` | uvfdm |
| `english` | ثىلمهسا |

الاتجاه بيتحدد لوحده: لو أغلب الحروف عربي بيتحوّل لإنجليزي، والعكس.

## النسخ المتاحة

| النسخة | بتشتغل فين | تنزيل |
|---|---|---|
| 🌐 **إضافة كروم** | Chrome وأي متصفح مبني على Chromium (Edge, Brave ...) | [`motshakleb-chrome-extension.zip`](../../releases/latest/download/motshakleb-chrome-extension.zip) |
| 🖥️ **نسخة الكمبيوتر** | كل برامج Windows (وورد، تيليجرام، VS Code ...) | [`Motshakleb.ahk`](../../releases/latest/download/Motshakleb.ahk) |

> لو الروابط ما اشتغلتش، اتأكد إن فيه إصدار منشور في صفحة [Releases](../../releases)، أو اضغط **Code ← Download ZIP** ونزّل المشروع كله.

## 🌐 إضافة كروم

1. نزّل `motshakleb-chrome-extension.zip` وفك ضغطه.
2. افتح `chrome://extensions` وشغّل **Developer mode** (وضع المطور) من فوق.
3. اضغط **Load unpacked** واختار الفولدر اللي فيه ملف `manifest.json`.
4. اكتب في أي حقل واضغط `Ctrl + \`.

<details>
<summary>تفاصيل الاستخدام</summary>

- لو فيه نص محدد: بيتحوّل المحدد بس.
- لو مفيش تحديد: بيتحوّل الحقل كله.
- لو النص مش في حقل كتابة: حدّده واضغط الاختصار، وهيتنسخ النص المصلّح في الكليببورد.
- **مش بتشتغل في:** Google Docs (الكتابة فيه على canvas)، وصفحات `chrome://`، ومتجر كروم.

</details>

## 🖥️ نسخة الكمبيوتر (Windows)

1. نزّل وثبّت [AutoHotkey **v2**](https://www.autohotkey.com).
2. نزّل `Motshakleb.ahk` ودبل كليك عليه. هتلاقي أيقونته في الـ tray وكده اشتغل.
3. اكتب في أي برنامج واضغط `Ctrl + \`.

<details>
<summary>تشغيل مع الويندوز / عمل ملف exe</summary>

**تشغيل مع الويندوز:** اضغط `Win + R` واكتب `shell:startup`، وحط اختصار (Shortcut) لـ `Motshakleb.ahk` في الفولدر ده.

**ملف exe:** افتح **Ahk2Exe** من قايمة Start (جوه فولدر AutoHotkey)، اختار `Motshakleb.ahk` كـ Source، وبعدين Convert.

**السلوك:** بينسخ المحدد (أو بيحدد الحقل كله لو مفيش تحديد)، يحوّله، يلصقه، ويرجّع الكليببورد القديم.

</details>

## ⌨️ الاختصارات

| الاختصار | الاستخدام |
|---|---|
| `Ctrl + \` | الاختصار الأساسي |
| `Ctrl + Shift + \` | بديل لو برنامج حاجز `Ctrl + \` |

بيشتغلوا على الزرين `\` (الأساسي، والتاني اللي جنب Shift في بعض الكيبوردات).

## ⚙️ إعدادات نسخة Windows

في أول ملف `Motshakleb.ahk`:

- `excludedApps := ["chrome.exe"]`: برامج الاختصار ما يشتغلش فيها. كروم مستثنى مبدئيًا علشان لو الإضافة متركبة ما يتحولش النص مرتين. لو عايز النسخة دي تشتغل في كروم كمان (مثلًا في Google Docs)، خلّيها `[]` وشيل الإضافة.

## 🗺️ خريطة الكيبورد

نفس ترتيب المفاتيح والصفوف في الكيبوردين (السطور مكتوبة من اليمين لليسار):

```
عربي:       =-0987654321ذ
            دجحخهعغفقثصض
            \طكمنتالبيسش
            ظزوةىلارؤءئ\

إنجليزي:    =-0987654321`
            ][poiuytrewq
            \';lkjhgfdsa
            /.,mnbvcxz\
```

- زرار `b` في الكيبورد العربي بيكتب **"لا"** (حرفين في زرار واحد)، فبيتحوّل لـ `b`.
- حروف Shift المعروفة: `H` ⇄ أ، `Y` ⇄ إ، `N` ⇄ آ، `B` ⇄ لآ، `G` ⇄ لأ، `T` ⇄ لإ.

## ⚠️ ملاحظات ومحدوديات

- لو كتبت `ل` ثم `ا` منفصلين (زرارين `g` و`h`) شكلهم زي زرار `b`، فعند التحويل لإنجليزي هيرجعوا `b` مش `gh`.
- رموز Shift التانية (غير اللي فوق) مش مضافة لسه.
- نسخة Windows: لو البرنامج شغّال كـ Administrator لازم تشغّل السكربت كـ Administrator كمان.
- بعض البرامج بتستخدم `Ctrl + \` لحاجة تانية (زي VS Code). استخدم `Ctrl + Shift + \` أو غيّر الاختصار في الكود.

## 🔒 الخصوصية

الإضافة والسكربت شغالين على جهازك بس: مفيش أي اتصال بالإنترنت ولا تخزين لأي نص، والكود كله مفتوح تقدر تراجعه.

ملاحظة: إضافة كروم محتاجة تشتغل على كل المواقع علشان تسمع الاختصار وتعدّل النص اللي بتختاره، فكروم هيعرض إنها "بتقرأ وتعدّل البيانات على كل المواقع". ده شرط تقني للإضافات اللي بتشتغل في كل الصفحات، والإضافة نفسها ما فيهاش أي كود شبكة.

## 🤝 المساهمة

أي تعديل أو اقتراح أهلًا بيه: افتح [Issue](../../issues) أو Pull Request.

## 📄 الرخصة

[MIT](LICENSE)

</div>


## برامج مستقلة (من غير AutoHotkey)

- **ويندوز:** نزّل `Motshakleb-Windows.exe` وشغّله. بيقعد في الـ tray وبيشتغل مع الويندوز تلقائي (كليك يمين على الأيقونة للإيقاف أو الخروج)، والاختصار `Ctrl + \` في أي برنامج.
- **ماك:** نزّل `Motshakleb-Mac.zip` وفك الضغط وحط `Motshakleb.app` في Applications. أول مرة كليك يمين وOpen. اسمح بصلاحية **Accessibility** لما الماك يطلبها. الاختصار `Ctrl + \` أو `Cmd + \`.
- **إضافة المتصفح للماك:** نفس فولدر `chrome-extension` بيشتغل على Chrome وEdge وBrave على الماك (`Cmd + \` أو `Ctrl + \`)، وفيه كمان "متشقلب: صلّح الكلام" في قايمة كليك يمين.
- لو إضافة كروم "مش بتعمل حاجة": اعمل Refresh للصفحة بعد التثبيت، وهي مش بتشتغل في صفحات `chrome://` ولا متجر كروم.
