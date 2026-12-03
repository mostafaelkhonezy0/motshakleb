<div align="center">

<img src="assets/banner.png" alt="متشقلب" width="100%">

# متشقلب ⇄ Motshakleb

**كتبت بلغة الكيبورد الغلط؟ اضغط اختصار واحد والكلام يتصلّح لوحده.**
عربي ⇄ إنجليزي. كل حاجة بتشتغل على جهازك.

[![Latest release](https://img.shields.io/github/v/release/mostafaelkhonezy0/motshakleb?style=flat-square&color=35b2f2&label=release)](../../releases/latest)
[![Build](https://img.shields.io/github/actions/workflow/status/mostafaelkhonezy0/motshakleb/build.yml?style=flat-square&label=build)](../../actions)
[![License: MIT](https://img.shields.io/badge/license-MIT-2ea44f?style=flat-square)](LICENSE)

<p align="center"><a href="https://github.com/mostafaelkhonezy0/motshakleb/releases/latest/download/Motshakleb-Windows.exe"><img src="assets/buttons/btn-windows.png" alt="Windows" width="250"></a> <a href="https://github.com/mostafaelkhonezy0/motshakleb/releases/latest/download/Motshakleb-Mac.dmg"><img src="assets/buttons/btn-mac.png" alt="Mac" width="250"></a></p>

<p align="center"><a href="https://github.com/mostafaelkhonezy0/motshakleb/releases/latest/download/motshakleb-chrome-extension.zip"><img src="assets/buttons/btn-chrome.png" alt="Chrome" width="150"></a> <a href="https://github.com/mostafaelkhonezy0/motshakleb/releases/latest/download/motshakleb-chrome-extension.zip"><img src="assets/buttons/btn-edge.png" alt="Edge" width="150"></a> <a href="https://github.com/mostafaelkhonezy0/motshakleb/releases/latest/download/motshakleb-chrome-extension.zip"><img src="assets/buttons/btn-brave.png" alt="Brave" width="150"></a> <a href="https://github.com/mostafaelkhonezy0/motshakleb/releases/latest/download/motshakleb-chrome-extension.zip"><img src="assets/buttons/btn-opera.png" alt="Opera" width="150"></a> <a href="https://github.com/mostafaelkhonezy0/motshakleb/releases/latest/download/motshakleb-chrome-extension.zip"><img src="assets/buttons/btn-vivaldi.png" alt="Vivaldi" width="150"></a></p>

<p align="center"><a href="https://github.com/mostafaelkhonezy0/motshakleb/releases/latest/download/motshakleb-firefox.xpi"><img src="assets/buttons/btn-firefox.png" alt="Firefox" width="150"></a> <a href="https://github.com/mostafaelkhonezy0/motshakleb/releases/latest/download/Motshakleb-Safari.zip"><img src="assets/buttons/btn-safari.png" alt="Safari" width="150"></a></p>

[English](README.en.md) · [كل الإصدارات](../../releases) · [بلّغ عن مشكلة](../../issues)

</div>

<img src="assets/demo.png" alt="قبل وبعد" width="100%">

## اختار نسختك

<img src="assets/platforms.png" alt="كروم وويندوز وماك" width="100%">

| النسخة | بتشتغل فين | ملف التحميل |
|---|---|---|
| **إضافة Chromium** | Chrome وEdge وBrave وOpera وVivaldi | `motshakleb-chrome-extension.zip` |
| **إضافة Firefox** | Firefox | `motshakleb-firefox.xpi` |
| **إضافة Safari** | Safari على الماك (غير موقّعة، التفاصيل تحت) | `Motshakleb-Safari.zip` أو `Motshakleb-Safari-Xcode-project.zip` |
| **برنامج ويندوز** | كل برامج ويندوز | `Motshakleb-Windows.exe` |
| **برنامج ماك** | كل برامج الماك | `Motshakleb-Mac.dmg` |

كل الملفات في صفحة [الإصدارات](../../releases).

## طريقة الاستخدام

1. اكتب كلام باللغة الغلط، مثلاً `uvfdm`.
2. حدده، أو سيب الحقل من غير تحديد وهيتصلح كله.
3. اضغط `Ctrl + \` (وعلى الماك ممكن `Cmd + \`).

النتيجة: `عربية`. لو برنامج حاجز `Ctrl + \` استخدم `Ctrl + Shift + \`.

## التثبيت

### <a name="chrome-extension"></a>إضافة كروم (ويندوز وماك)
1. نزّل `motshakleb-chrome-extension.zip` وفك الضغط.
2. افتح `chrome://extensions` وشغّل **Developer mode**.
3. اضغط **Load unpacked** واختار الفولدر اللي فيه `manifest.json`.
4. اعمل Refresh لأي صفحة كانت مفتوحة قبل التثبيت، واكتب في أي حقل واضغط `Ctrl + \`.

زيادات: كليك يمين على الكلام المحدد واختار "متشقلب: صلّح الكلام"، أو `Ctrl/Cmd + Shift + ,`.
مش بتشتغل في صفحات `chrome://` ولا متجر كروم ولا Google Docs.

### <a name="windows"></a>برنامج ويندوز
1. نزّل `Motshakleb-Windows.exe` وشغّله. هتلاقيه في الـ tray.
2. بيشتغل مع الويندوز تلقائي. كليك يمين على الأيقونة للإيقاف أو الخروج.
3. اضغط `Ctrl + \` في أي برنامج. البرنامج بينسخ المحدد (أو بيحدد الحقل كله)، بيحوّله، بيلصقه ويرجّع الكليب بورد زي ما كان.

ممكن ويندوز يطلّع تحذير SmartScreen لأن البرنامج جديد وغير موقّع: اضغط **More info** وبعدين **Run anyway**. لو برنامج شغال Administrator شغّل متشقلب Administrator كمان.

### <a name="mac"></a>برنامج ماك
1. نزّل `Motshakleb-Mac.dmg` وافتحه واسحب `Motshakleb` على فولدر Applications.
2. أول مرة: كليك يمين على البرنامج واختار **Open**.
3. اسمح بصلاحية **Accessibility** لما الماك يطلبها (System Settings ثم Privacy & Security ثم Accessibility). البرنامج محتاجها عشان ينسخ ويلصق.
4. اضغط `Ctrl + \` أو `Cmd + \` في أي برنامج. وفي أيقونة الشريط تقدر تخليه يشتغل مع تسجيل الدخول.


## خريطة الحروف

نفس أماكن الأزرار على الكيبوردين (السطور مكتوبة من اليمين لليسار):

```
عربي:     =-0987654321ذ
          دجحخهعغفقثصض
          \طكمنتالبيسش
          ظزوةىلارؤءئ\

إنجليزي:  =-0987654321`
          ][poiuytrewq
          \';lkjhgfdsa
          /.,mnbvcxz\
```

- زرار `b` في العربي بيكتب "لا" (حرفين على زرار واحد)، فبيرجع `b`.
- حروف Shift المعروفة: `H` ⇄ أ، `Y` ⇄ إ، `N` ⇄ آ، `B` ⇄ لآ، `G` ⇄ لأ، `T` ⇄ لإ.
- الاتجاه بيتحدد لوحده: لو أغلب الحروف عربي بيتحول لإنجليزي، غير كده بيتحول لعربي.

## حدود معروفة

- كتابة ل وبعدها ا كزرارين (`g` و`h`) شكلها زي زرار `b`، فالرجوع بيدّي `b` مش `gh`.
- رموز Shift التانية لسه مش متضافة.

## الخصوصية

كل حاجة بتشتغل على جهازك. مفيش أي كود اتصال بالإنترنت، ومفيش كلام بيتخزن أو بيتبعت. الكود مفتوح تقراه. كروم بيقول إن الإضافة "تقرأ وتعدل البيانات في كل المواقع" لأنها لازم تسمع الاختصار في كل صفحة، وده شغل أي إضافة كده.

## للمطورين

- `chrome-extension/`: كود الإضافة (Manifest V3). `scripts/build-extensions.py` بيبني zip لمتصفحات Chromium وملف Firefox `.xpi` (Manifest V2)، وCI بيحوّلها لـ Safari.
- `tests/`: `chromium_test.py` (Chrome حقيقي) و`browser_test.py` (Firefox حقيقي) بيكتبوا الكلام ويضغطوا الاختصار.
- `windows/app/`: برنامج ويندوز بلغة Go مع اختبارات للمحوّل (`go test ./core`).
- `mac/`: برنامج ماك بلغة Swift.
- `.github/workflows/build.yml`: بيبني التلاتة، ولما تعمل tag لإصدار بيرفعهم في الـ Release.

## الرخصة

[MIT](LICENSE)
