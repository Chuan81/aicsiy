package i18n

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var fmtVerbRe = regexp.MustCompile(`%(?:\[?\d+\]?|[+\-# 0])*(?:\d+|\*)?(?:\.(?:\d+|\*))?[vTtbcdoOqxXUeEfFgGsp%]`)

func extractFmtVerbs(s string) []string {
	matches := fmtVerbRe.FindAllString(s, -1)
	// Ignore Go prose like "100% q" only when preceded by a digit and followed by lowercase letter with space:
	// e.g. "% quality", "% fine-tune".
	out := make([]string, 0, len(matches))
	for _, loc := range fmtVerbRe.FindAllStringIndex(s, -1) {
		tok := s[loc[0]:loc[1]]
		if strings.Contains(tok, " ") {
			continue
		}
		out = append(out, tok)
	}
	return out
}

func TestLocaleDetectionAndCatalogs(t *testing.T) {
	all := AllLangs()
	if len(all) != 4 || all[0] != LangZH || all[1] != LangZHTW || all[2] != LangEN || all[3] != LangJA {
		t.Fatalf("unexpected AllLangs(): %v", all)
	}

	detectCases := []struct {
		tags []string
		want Lang
	}{
		{nil, LangZH},
		{[]string{}, LangZH},
		{[]string{"zh-Hant", "en-US"}, LangZHTW},
		{[]string{"zh-TW", "zh-CN"}, LangZHTW},
		{[]string{"zh-HK"}, LangZHTW},
		{[]string{"zh-MO"}, LangZHTW},
		{[]string{"zh-Hans-CN", "en-US"}, LangZH},
		{[]string{"zh-SG"}, LangZH},
		{[]string{"zh-CN"}, LangZH},
		{[]string{"zh-Hans-HK"}, LangZH},
		{[]string{"ja-JP", "en-US"}, LangJA},
		{[]string{"ja"}, LangJA},
		{[]string{"en-US", "zh-CN"}, LangEN},
		{[]string{"de-DE", "fr-FR"}, LangEN},
		{[]string{"de-DE", "ja-JP"}, LangJA},
	}
	for _, tc := range detectCases {
		if got := DetectFromTags(tc.tags); got != tc.want {
			t.Errorf("DetectFromTags(%v) = %v, want %v", tc.tags, got, tc.want)
		}
	}

	parseCases := []struct {
		raw    string
		want   Lang
		wantOK bool
	}{
		{"zh", LangZH, true},
		{"zh-CN", LangZH, true},
		{"zh_CN.UTF-8", LangZH, true},
		{"zh-SG", LangZH, true},
		{"zh-Hans", LangZH, true},
		{"zh-TW", LangZHTW, true},
		{"zh_TW.UTF-8@mod", LangZHTW, true},
		{"zh-HK", LangZHTW, true},
		{"zh-MO", LangZHTW, true},
		{"zh-Hant", LangZHTW, true},
		{"zh-Hant-HK", LangZHTW, true},
		{"en", LangEN, true},
		{"en-US", LangEN, true},
		{"en_GB.UTF-8", LangEN, true},
		{"ja", LangJA, true},
		{"ja-JP", LangJA, true},
		{"ja_JP.UTF-8", LangJA, true},
		{"de-DE", LangEN, false},
		{"C.UTF-8", LangEN, false},
		{"", LangZH, false},
	}
	for _, tc := range parseCases {
		got, ok := ParseLangCode(tc.raw)
		if ok != tc.wantOK || (ok && got != tc.want) {
			t.Errorf("ParseLangCode(%q) = (%v, %v), want (%v, %v)", tc.raw, got, ok, tc.want, tc.wantOK)
		}
	}

	if LangZH.Code() != "zh-Hans" || LangZHTW.Code() != "zh-Hant" || LangEN.Code() != "en" || LangJA.Code() != "ja" {
		t.Fatalf("unexpected Code() values")
	}
	if LangZH.DisplayName() != "简体中文" || LangZHTW.DisplayName() != "繁體中文" || LangEN.DisplayName() != "English" || LangJA.DisplayName() != "日本語" {
		t.Fatalf("unexpected DisplayName() values")
	}
	if LangZH.Next() != LangZHTW || LangZHTW.Next() != LangEN || LangEN.Next() != LangJA || LangJA.Next() != LangZH {
		t.Fatalf("Lang.Next 4-language cycle broken")
	}

	zhVal := reflect.ValueOf(*Get(LangZH))
	zhTWVal := reflect.ValueOf(*Get(LangZHTW))
	enVal := reflect.ValueOf(*Get(LangEN))
	jaVal := reflect.ValueOf(*Get(LangJA))
	typ := zhVal.Type()

	sameTWZH, sameTWEN, sameJAEN, totalStr := 0, 0, 0, 0
	for i := 0; i < typ.NumField(); i++ {
		ft := typ.Field(i)
		if ft.Type.Kind() != reflect.String {
			continue
		}
		totalStr++
		name := ft.Name
		zhS := zhVal.Field(i).String()
		twS := zhTWVal.Field(i).String()
		enS := enVal.Field(i).String()
		jaS := jaVal.Field(i).String()
		for label, val := range map[string]string{"zh": zhS, "zhTW": twS, "en": enS, "ja": jaS} {
			if val == "" {
				t.Errorf("%sStrings.%s is empty", label, name)
			}
		}
		zhVerbs := extractFmtVerbs(zhS)
		enVerbs := extractFmtVerbs(enS)
		twVerbs := extractFmtVerbs(twS)
		jaVerbs := extractFmtVerbs(jaS)
		if !slices.Equal(zhVerbs, enVerbs) {
			t.Errorf("fmt verb mismatch zh vs en on %s: zh=%v (%q) en=%v (%q)", name, zhVerbs, zhS, enVerbs, enS)
		}
		if !slices.Equal(twVerbs, enVerbs) {
			t.Errorf("fmt verb mismatch zhTW vs en on %s: zhTW=%v (%q) en=%v (%q)", name, twVerbs, twS, enVerbs, enS)
		}
		if !slices.Equal(jaVerbs, enVerbs) {
			t.Errorf("fmt verb mismatch ja vs en on %s: ja=%v (%q) en=%v (%q)", name, jaVerbs, jaS, enVerbs, enS)
		}
		if twS == zhS {
			sameTWZH++
		}
		if twS == enS {
			sameTWEN++
		}
		if jaS == enS {
			sameJAEN++
		}
	}
	if totalStr < 1000 {
		t.Fatalf("unexpectedly few string fields: %d", totalStr)
	}
	if sameTWZH > totalStr/5 || sameTWEN > totalStr/10 || sameJAEN > totalStr/10 {
		t.Fatalf("translations look incomplete/placeholder: total=%d sameTWZH=%d sameTWEN=%d sameJAEN=%d", totalStr, sameTWZH, sameTWEN, sameJAEN)
	}

	for _, lang := range all {
		val := Get(lang).AboutCodecsVal
		if strings.Contains(val, "等") || strings.Contains(strings.ToLower(val), "including") || strings.Contains(val, "...") {
			t.Errorf("lang=%v AboutCodecsVal must not abbreviate formats: %q", lang, val)
		}
		if got := len(strings.Split(val, ", ")); got != 37 {
			t.Errorf("lang=%v AboutCodecsVal has %d comma-separated entries, want 37: %q", lang, got, val)
		}
	}
}

func TestOSAwareStringsParity(t *testing.T) {
	// Windows strings remain exact & unchanged across all 4 languages.
	winZH := GetForOS(LangZH, "windows")
	winTW := GetForOS(LangZHTW, "windows")
	winEN := GetForOS(LangEN, "windows")
	winJA := GetForOS(LangJA, "windows")
	if !strings.Contains(winZH.MenuShowInFolder, "资源管理器") || !strings.Contains(winTW.MenuShowInFolder, "檔案總管") ||
		!strings.Contains(winEN.MenuShowInFolder, "Explorer") || !strings.Contains(winJA.MenuShowInFolder, "エクスプローラー") {
		t.Fatalf("Windows Reveal copy unexpected: zh=%q tw=%q en=%q ja=%q", winZH.MenuShowInFolder, winTW.MenuShowInFolder, winEN.MenuShowInFolder, winJA.MenuShowInFolder)
	}
	if !strings.Contains(winZH.MenuMoveToTrash, "回收站") || !strings.Contains(winTW.MenuMoveToTrash, "資源回收筒") ||
		!strings.Contains(winEN.ConfirmDeleteTitle, "Recycle Bin") || !strings.Contains(winJA.MenuMoveToTrash, "ごみ箱") {
		t.Fatalf("Windows Trash copy unexpected: zh=%q tw=%q en=%q ja=%q", winZH.MenuMoveToTrash, winTW.MenuMoveToTrash, winEN.ConfirmDeleteTitle, winJA.MenuMoveToTrash)
	}

	banned := []string{
		"Explorer", "资源管理器", "檔案總管", "エクスプローラー",
		"Recycle Bin", "資源回收筒",
		"Windows 原生", "Windows ネイティブ", "Windows Native",
		"Windows Open With", "Windows「打开方式」", "Windows「開啟方式」", "Windows「プログラムから開く」",
	}

	// macOS & Linux strings must be non-empty, keep 37 codecs, and avoid stale Windows-only terms.
	for _, goos := range []string{"darwin", "linux"} {
		for _, lang := range AllLangs() {
			s := GetForOS(lang, goos)
			v := reflect.ValueOf(*s)
			typ := v.Type()
			for i := 0; i < typ.NumField(); i++ {
				if typ.Field(i).Type.Kind() != reflect.String {
					continue
				}
				name := typ.Field(i).Name
				val := v.Field(i).String()
				if val == "" {
					t.Errorf("goos=%s lang=%v %s is empty", goos, lang, name)
				}
				for _, b := range banned {
					if strings.Contains(val, b) {
						t.Errorf("goos=%s lang=%v %s contains Windows-only text %q: %q", goos, lang, name, b, val)
					}
				}
			}
			if got := len(strings.Split(s.AboutCodecsVal, ", ")); got != 37 {
				t.Errorf("goos=%s lang=%v AboutCodecsVal has %d entries, want 37", goos, lang, got)
			}
		}
	}

	if got := GetForOS(LangZH, "darwin").MenuShowInFolder; !strings.Contains(got, "访达") {
		t.Fatalf("darwin ZH MenuShowInFolder expected 访达, got %q", got)
	}
	if got := GetForOS(LangZHTW, "darwin").MenuShowInFolder; !strings.Contains(got, "Finder") {
		t.Fatalf("darwin ZHTW MenuShowInFolder expected Finder, got %q", got)
	}
	if got := GetForOS(LangEN, "darwin").MenuShowInFolder; !strings.Contains(got, "Finder") {
		t.Fatalf("darwin EN MenuShowInFolder expected Finder, got %q", got)
	}
	if got := GetForOS(LangJA, "darwin").MenuShowInFolder; !strings.Contains(got, "Finder") {
		t.Fatalf("darwin JA MenuShowInFolder expected Finder, got %q", got)
	}
	if got := GetForOS(LangZH, "darwin").MenuMoveToTrash; !strings.Contains(got, "废纸篓") {
		t.Fatalf("darwin ZH MenuMoveToTrash expected 废纸篓, got %q", got)
	}
	if got := GetForOS(LangZHTW, "darwin").MenuMoveToTrash; !strings.Contains(got, "垃圾桶") {
		t.Fatalf("darwin ZHTW MenuMoveToTrash expected 垃圾桶, got %q", got)
	}
	if got := GetForOS(LangJA, "darwin").MenuMoveToTrash; !strings.Contains(got, "ゴミ箱") {
		t.Fatalf("darwin JA MenuMoveToTrash expected ゴミ箱, got %q", got)
	}
	if got := GetForOS(LangEN, "linux").MenuShowInFolder; !strings.Contains(got, "File Manager") {
		t.Fatalf("linux EN MenuShowInFolder expected File Manager, got %q", got)
	}
	if got := GetForOS(LangZHTW, "linux").MenuShowInFolder; !strings.Contains(got, "檔案管理員") {
		t.Fatalf("linux ZHTW MenuShowInFolder expected 檔案管理員, got %q", got)
	}
	if got := GetForOS(LangJA, "linux").MenuShowInFolder; !strings.Contains(got, "ファイルマネージャー") {
		t.Fatalf("linux JA MenuShowInFolder expected ファイルマネージャー, got %q", got)
	}
	if got := GetForOS(LangZH, "linux").CmdOCR; !strings.Contains(got, "Tesseract") {
		t.Fatalf("linux ZH CmdOCR expected Tesseract, got %q", got)
	}
	if got := GetForOS(LangZHTW, "linux").CmdOCR; !strings.Contains(got, "Tesseract") {
		t.Fatalf("linux ZHTW CmdOCR expected Tesseract, got %q", got)
	}
	if got := GetForOS(LangJA, "linux").CmdOCR; !strings.Contains(got, "Tesseract") {
		t.Fatalf("linux JA CmdOCR expected Tesseract, got %q", got)
	}
}
