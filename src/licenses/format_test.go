// Formatter tests check readable wrapping without changing license wording.
package licenses

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestFormat(t *testing.T) {
	longURL := "https://example.com/" + strings.Repeat("x", 90)
	cases := []struct{ name, input, want string }{
		{"empty", " \r\n\t", ""},
		{"paragraph", "Permission is hereby granted, free of charge,\nto any person obtaining a copy of this software and associated documentation files.", "Permission is hereby granted, free of charge, to any person obtaining a copy\nof this software and associated documentation files.\n"},
		{"hanging list wrap", "1. " + strings.Repeat("word ", 20), "1. " + strings.TrimSpace(strings.Repeat("word ", 15)) + "\n   " + strings.TrimSpace(strings.Repeat("word ", 5)) + "\n"},
		{"metadata", "MIT License\nCopyright (c) 2026 Example\n\nSome prose\ncontinued here.", "MIT License\nCopyright (c) 2026 Example\n\nSome prose continued here.\n"},
		{"apache title", "Apache License\nVersion 2.0, January 2004\nhttp://www.apache.org/licenses/\n\nTERMS AND CONDITIONS", "Apache License\nVersion 2.0, January 2004\nhttp://www.apache.org/licenses/\n\nTERMS AND CONDITIONS\n"},
		{"lists", "1. First condition\n   continued here.\n2. Another condition.\n(a) Letter condition\n    continued here.\n* Bullet condition\n  continued here.", "1. First condition continued here.\n2. Another condition.\n(a) Letter condition continued here.\n* Bullet condition continued here.\n"},
		{"indent", "  Indented prose\n  continues here.\n    Nested prose\n    continues here.", "  Indented prose continues here.\n    Nested prose continues here.\n"},
		{"tabs and CRLF", "\tIndented prose\r\n\tcontinues here.\r\n\r\nNext paragraph.", "        Indented prose continues here.\n\nNext paragraph.\n"},
		{"unicode", strings.Repeat("я ", 40), strings.TrimSpace(strings.Repeat("я ", 39)) + "\nя\n"},
		{"long URL", "See " + longURL + " for details.", "See\n" + longURL + "\nfor details.\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Format(tc.input)
			if got != tc.want {
				t.Errorf("got %q\nwant %q", got, tc.want)
			}
			if twice := Format(got); twice != got {
				t.Errorf("not idempotent: %q", twice)
			}
			if strings.Join(strings.Fields(got), " ") != strings.Join(strings.Fields(tc.input), " ") {
				t.Error("word sequence changed")
			}
		})
	}
}

func TestFormatInlineMarkersAndBoxes(t *testing.T) {
	cases := []string{
		strings.Repeat("prose ", 11) + "will not (i) exercise remaining rights or (ii) assert associated claims.",
		"  This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy was not distributed, obtain one online.",
		"Copyright (c) " + strings.Repeat("Example Corporation ", 10),
		"************************************************************************\n*                                                                      *\n*  Warranty disclaimer                                                 *\n************************************************************************\n",
	}
	for _, source := range cases {
		got := Format(source)
		if twice := Format(got); twice != got {
			t.Errorf("not idempotent for %q: first %q second %q", source, got, twice)
		}
		if strings.Join(strings.Fields(got), " ") != strings.Join(strings.Fields(source), " ") {
			t.Error("word sequence changed")
		}
	}
	box := cases[len(cases)-1]
	if got := Format(box); got != box {
		t.Errorf("ASCII box changed: %q", got)
	}
}

func TestFormatTemplates(t *testing.T) {
	files, err := templates.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		t.Run(file.Name(), func(t *testing.T) {
			source, err := templates.ReadFile(file.Name())
			if err != nil {
				t.Fatal(err)
			}
			text := Format(string(source))
			if text != string(source) {
				for i := 0; i < len(source) && i < len(text); i++ {
					if source[i] != text[i] {
						t.Logf("first differs at %d: before %q after %q", i, string(source[max(0, i-100):min(len(source), i+150)]), text[max(0, i-100):min(len(text), i+150)])
						break
					}
				}
				t.Error("embedded template is not formatted; run go generate ./src/licenses")
			}
			if strings.Join(strings.Fields(text), " ") != strings.Join(strings.Fields(string(source)), " ") {
				t.Fatal("license wording changed")
			}
			if twice := Format(text); twice != text {
				for i := 0; i < len(text) && i < len(twice); i++ {
					if text[i] != twice[i] {
						t.Fatalf("formatting differs at %d: before %q after %q", i, text[max(0, i-100):min(len(text), i+150)], twice[max(0, i-100):min(len(twice), i+150)])
					}
				}
				t.Fatal("formatting is not idempotent")
			}
			for _, line := range strings.Split(text, "\n") {
				if utf8.RuneCountInString(line) > LineWidth {
					longWord := false
					for _, word := range strings.Fields(line) {
						if utf8.RuneCountInString(word) > LineWidth {
							longWord = true
						}
					}
					if !longWord {
						t.Errorf("line exceeds width: %q", line)
					}
				}
			}
		})
	}
}
