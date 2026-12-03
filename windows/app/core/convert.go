// Package core converts text typed on the wrong keyboard layout (Arabic <-> English).
package core

import "strings"

var arRows = [][]string{
	{"=", "-", "0", "9", "8", "7", "6", "5", "4", "3", "2", "1", "ذ"},
	{"د", "ج", "ح", "خ", "ه", "ع", "غ", "ف", "ق", "ث", "ص", "ض"},
	{"\\", "ط", "ك", "م", "ن", "ت", "ا", "ل", "ب", "ي", "س", "ش"},
	{"ظ", "ز", "و", "ة", "ى", "لا", "ر", "ؤ", "ء", "ئ", "\\"},
}
var enRows = [][]string{
	{"=", "-", "0", "9", "8", "7", "6", "5", "4", "3", "2", "1", "`"},
	{"]", "[", "p", "o", "i", "u", "y", "t", "r", "e", "w", "q"},
	{"\\", "'", ";", "l", "k", "j", "h", "g", "f", "d", "s", "a"},
	{"/", ".", ",", "m", "n", "b", "v", "c", "x", "z", "\\"},
}

var shiftEn2Ar = map[string]string{"H": "أ", "Y": "إ", "N": "آ", "B": "لآ", "G": "لأ", "T": "لإ"}
var shiftAr2En = map[string]string{"أ": "H", "إ": "Y", "آ": "N", "لآ": "B", "لأ": "G", "لإ": "T"}
var ligatures = map[string]string{"ﻻ": "b", "ﻼ": "b", "ﻷ": "G", "ﻸ": "G", "ﻹ": "T", "ﻺ": "T", "ﻵ": "B", "ﻶ": "B"}

var en2ar = map[string]string{}
var ar2en = map[string]string{}

func init() {
	for r, row := range arRows {
		for i, ar := range row {
			en := enRows[r][i]
			en2ar[en] = ar
			if _, ok := ar2en[ar]; !ok {
				ar2en[ar] = en
			}
		}
	}
}

func isArabic(r rune) bool {
	return (r >= 0x0600 && r <= 0x06FF) || (r >= 0xFB50 && r <= 0xFDFF) || (r >= 0xFE70 && r <= 0xFEFF)
}

// Convert detects the direction by majority and converts.
func Convert(text string) string {
	ar, en := 0, 0
	for _, r := range text {
		if isArabic(r) {
			ar++
		} else if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			en++
		}
	}
	var out strings.Builder
	if ar > en {
		chars := []rune(text)
		for i := 0; i < len(chars); i++ {
			ch := string(chars[i])
			if v, ok := ligatures[ch]; ok {
				out.WriteString(v)
				continue
			}
			if ch == "ل" && i+1 < len(chars) {
				pair := ch + string(chars[i+1])
				if v, ok := shiftAr2En[pair]; ok {
					out.WriteString(v)
					i++
					continue
				}
				if pair == "لا" {
					out.WriteString("b")
					i++
					continue
				}
			}
			if v, ok := shiftAr2En[ch]; ok {
				out.WriteString(v)
			} else if v, ok := ar2en[ch]; ok {
				out.WriteString(v)
			} else {
				out.WriteString(ch)
			}
		}
		return out.String()
	}
	for _, r := range text {
		ch := string(r)
		if v, ok := shiftEn2Ar[ch]; ok {
			out.WriteString(v)
		} else if v, ok := en2ar[ch]; ok {
			out.WriteString(v)
		} else if v, ok := en2ar[strings.ToLower(ch)]; ok {
			out.WriteString(v)
		} else {
			out.WriteString(ch)
		}
	}
	return out.String()
}
