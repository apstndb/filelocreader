package filelocreader

import "testing"

func TestParseFileLocation(t *testing.T) {
	for _, input := range []string{
		"not-a-location",
		"sample.go:1:2",
		"sample.go:0:1-2",
		"sample.go:1:0-2",
		"sample.go:1:3-2",
		"sample.go:999999999999999999999999999999:1-2",
	} {
		t.Run(input, func(t *testing.T) {
			if got, err := ParseFileLocation(input); err == nil {
				t.Errorf("ParseFileLocation(%q) = %+v, want an error", input, got)
			}
		})
	}

	got, err := ParseFileLocation(`C:\src\sample.go:5:6-10`)
	want := FileLocation{Filename: `C:\src\sample.go`, Loc: Location{Line: 5, StartCol: 6, EndCol: 10}}
	if err != nil || got == nil || *got != want {
		t.Errorf("ParseFileLocation(valid) = %+v, %v, want %+v", got, err, want)
	}
}

func TestExtractLocation(t *testing.T) {
	for _, tt := range []struct {
		name  string
		body  string
		loc   Location
		want  string
		valid bool
	}{
		{"first byte", "first\nsecond\n", Location{1, 1, 2}, "f", true},
		{"second line", "first\nsecond\n", Location{2, 1, 7}, "second", true},
		{"empty first line", "\ntext", Location{2, 1, 5}, "text", true},
		{"UTF-8 byte columns", "aéz", Location{1, 2, 4}, "é", true},
		{"CRLF", "a\r\nb\r\n", Location{1, 1, 2}, "a", true},
		{"empty range at end", "abc", Location{1, 4, 4}, "", true},
		{"trailing empty line", "abc\n", Location{2, 1, 1}, "", true},
		{"empty file", "", Location{1, 1, 1}, "", true},
		{"no such line", "abc", Location{2, 1, 1}, "", false},
		{"invalid line", "abc", Location{0, 1, 1}, "", false},
		{"invalid column", "abc", Location{1, -1, 2}, "", false},
		{"range reversed", "abc", Location{1, 3, 2}, "", false},
		{"range crosses line", "abc\ndef", Location{1, 2, 5}, "", false},
		{"range past EOF", "abc", Location{1, 1, 100}, "", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ExtractLocation([]byte(tt.body), &FileLocation{Loc: tt.loc})
			if tt.valid {
				if err != nil || string(got) != tt.want {
					t.Errorf("ExtractLocation() = %q, %v, want %q", got, err, tt.want)
				}
			} else if err == nil {
				t.Errorf("ExtractLocation() = %q, want an error", got)
			}
		})
	}

	if _, err := ExtractLocation(nil, nil); err == nil {
		t.Error("ExtractLocation(nil, nil) succeeded")
	}
}
