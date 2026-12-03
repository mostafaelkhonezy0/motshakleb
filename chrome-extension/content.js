// متشقلب — تصحيح الكلام المكتوب بلغة الكيبورد الغلط (عربي ↔ إنجليزي)
// الاختصار: Ctrl + \   (بيشتغل على أي زر \ في الكيبورد)
(function () {
  'use strict';
  if (window.__motshakleb) return;
  window.__motshakleb = true;

  // ---------- الخريطة (من ترتيب الكيبورد اللي إنت كتبته، السطور مقروءة يمين لشمال) ----------
  const AR_ROWS = [
    ['=', '-', '0', '9', '8', '7', '6', '5', '4', '3', '2', '1', 'ذ'],
    ['د', 'ج', 'ح', 'خ', 'ه', 'ع', 'غ', 'ف', 'ق', 'ث', 'ص', 'ض'],
    ['\\', 'ط', 'ك', 'م', 'ن', 'ت', 'ا', 'ل', 'ب', 'ي', 'س', 'ش'],
    ['ظ', 'ز', 'و', 'ة', 'ى', 'لا', 'ر', 'ؤ', 'ء', 'ئ', '\\']   // زرار "لا" واحد (= b)
  ];
  const EN_ROWS = [
    ['=', '-', '0', '9', '8', '7', '6', '5', '4', '3', '2', '1', '`'],
    [']', '[', 'p', 'o', 'i', 'u', 'y', 't', 'r', 'e', 'w', 'q'],
    ['\\', "'", ';', 'l', 'k', 'j', 'h', 'g', 'f', 'd', 's', 'a'],
    ['/', '.', ',', 'm', 'n', 'b', 'v', 'c', 'x', 'z', '\\']
  ];

  const en2ar = new Map();   // إنجليزي → عربي
  const ar2en = new Map();   // عربي → إنجليزي
  AR_ROWS.forEach((row, r) => row.forEach((ar, i) => {
    const en = EN_ROWS[r][i];
    en2ar.set(en, ar);
    if (!ar2en.has(ar)) ar2en.set(ar, en);   // أول ظهور يكسب (علشان \ المتكررة)
  }));

  // حروف Shift المعروفة في الكيبورد العربي (لو الحرف الإنجليزي كبير)
  const SHIFT_EN2AR = { H: 'أ', Y: 'إ', N: 'آ', B: 'لآ', G: 'لأ', T: 'لإ' };
  const SHIFT_AR2EN = { 'أ': 'H', 'إ': 'Y', 'آ': 'N', 'لآ': 'B', 'لأ': 'G', 'لإ': 'T' };
  // أشكال "لا" المدمجة
  const LIGATURES = { 'ﻻ': 'b', 'ﻼ': 'b', 'ﻷ': 'G', 'ﻸ': 'G', 'ﻹ': 'T', 'ﻺ': 'T', 'ﻵ': 'B', 'ﻶ': 'B' };

  const AR_RE = /[\u0600-\u06FF\uFB50-\uFDFF\uFE70-\uFEFF]/g;
  const LAT_RE = /[A-Za-z]/g;

  function detectDirection(text) {
    const ar = (text.match(AR_RE) || []).length;
    const en = (text.match(LAT_RE) || []).length;
    return ar > en ? 'ar2en' : 'en2ar';
  }

  function convert(text) {
    const dir = detectDirection(text);
    let out = '';
    if (dir === 'en2ar') {
      for (const ch of text) {
        if (SHIFT_EN2AR[ch]) out += SHIFT_EN2AR[ch];
        else if (en2ar.has(ch)) out += en2ar.get(ch);
        else if (en2ar.has(ch.toLowerCase())) out += en2ar.get(ch.toLowerCase());
        else out += ch;
      }
    } else {
      const chars = Array.from(text);
      for (let i = 0; i < chars.length; i++) {
        const ch = chars[i];
        if (LIGATURES[ch]) { out += LIGATURES[ch]; continue; }
        if (ch === 'ل' && i + 1 < chars.length) {
          const pair = ch + chars[i + 1];
          if (SHIFT_AR2EN[pair]) { out += SHIFT_AR2EN[pair]; i++; continue; }
          if (pair === 'لا') { out += 'b'; i++; continue; }
        }
        if (SHIFT_AR2EN[ch]) out += SHIFT_AR2EN[ch];
        else if (ar2en.has(ch)) out += ar2en.get(ch);
        else out += ch;
      }
    }
    return out;
  }
  window.__motshaklebConvert = convert; // للاختبار

  // ---------- مساعدين ----------
  function activeElement() {
    let el = document.activeElement;
    while (el && el.shadowRoot && el.shadowRoot.activeElement) el = el.shadowRoot.activeElement;
    return el;
  }
  function isTextInput(el) {
    if (!el) return false;
    if (el.tagName === 'TEXTAREA') return true;
    if (el.tagName === 'INPUT') {
      return ['text', 'search', 'url', 'tel', 'email', 'password', ''].includes((el.type || '').toLowerCase());
    }
    return false;
  }

  function toast(msg) {
    try {
      const t = document.createElement('div');
      t.textContent = msg;
      t.style.cssText = 'all:initial;position:fixed;z-index:2147483647;bottom:24px;left:50%;transform:translateX(-50%);' +
        'background:#222;color:#fff;font:14px/1.4 system-ui,Tahoma,sans-serif;padding:8px 16px;border-radius:10px;' +
        'box-shadow:0 4px 16px rgba(0,0,0,.35);direction:rtl;';
      (document.body || document.documentElement).appendChild(t);
      setTimeout(() => t.remove(), 1600);
    } catch (e) {}
  }

  function replaceInInput(el) {
    let start = el.selectionStart, end = el.selectionEnd;
    if (start == null) { toast('متشقلب: الحقل ده مش بيدعم التحديد'); return; }
    if (start === end) { start = 0; end = el.value.length; }  // مفيش تحديد = الحقل كله
    const original = el.value.slice(start, end);
    if (!original) return;
    const fixed = convert(original);
    el.focus();
    el.setSelectionRange(start, end);
    let ok = false;
    try { ok = document.execCommand('insertText', false, fixed); } catch (e) {}
    if (!ok) {   // احتياطي: setter الأصلي علشان React وأصحابه
      const proto = el.tagName === 'TEXTAREA' ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
      const setter = Object.getOwnPropertyDescriptor(proto, 'value').set;
      setter.call(el, el.value.slice(0, start) + fixed + el.value.slice(end));
      el.setSelectionRange(start + fixed.length, start + fixed.length);
      el.dispatchEvent(new Event('input', { bubbles: true }));
      el.dispatchEvent(new Event('change', { bubbles: true }));
    }
  }

  function replaceInEditable(el) {
    const sel = window.getSelection();
    if (sel.isCollapsed) {                       // مفيش تحديد = المحتوى كله
      const root = el.isContentEditable ? el : document.body;
      const range = document.createRange();
      range.selectNodeContents(root);
      sel.removeAllRanges();
      sel.addRange(range);
    }
    const original = sel.toString();
    if (!original) return;
    const fixed = convert(original);
    let ok = false;
    try { ok = document.execCommand('insertText', false, fixed); } catch (e) {}
    if (!ok) { sel.deleteFromDocument(); sel.getRangeAt(0).insertNode(document.createTextNode(fixed)); }
  }

  async function copyConverted() {
    const text = String(window.getSelection());
    if (!text) { toast('متشقلب: حدّد نص الأول'); return; }
    const fixed = convert(text);
    try { await navigator.clipboard.writeText(fixed); toast('متشقلب: اتنسخ → ' + fixed); }
    catch (e) { toast('متشقلب: ' + fixed); }
  }

  function run() {
    const el = activeElement();
    if (isTextInput(el)) replaceInInput(el);
    else if (el && el.isContentEditable) replaceInEditable(el);
    else copyConverted();
  }
  try {
    chrome.runtime.onMessage.addListener((msg) => { if (msg && msg.motshakleb === 'fix') run(); });
  } catch (e) {}

  // ---------- الاختصار: Ctrl + \ (أو Cmd + \ على الماك) ----------
  window.addEventListener('keydown', function (e) {
    const isBackslash = e.code === 'Backslash' || e.code === 'IntlBackslash' || e.key === '\\';
    if (!((e.ctrlKey || e.metaKey) && !e.altKey && isBackslash)) return;
    e.preventDefault();
    e.stopPropagation();
    run();
  }, true);
})();
