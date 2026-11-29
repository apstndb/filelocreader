package filelocreader

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"strconv"
)

// Location selects a half-open range on one line using 1-based byte columns.
type Location struct {
	Line, StartCol, EndCol int
}

type FileLocation struct {
	Filename string
	Loc      Location
}

var re = regexp.MustCompile(`^(?P<filename>[^:].*):(?P<line>[0-9]*):(?P<startCol>[0-9]*)-(?P<endCol>[0-9]*)$`)

func ParseFileLocation(s string) (*FileLocation, error) {
	matches := re.FindStringSubmatch(s)
	if matches == nil {
		return nil, fmt.Errorf("invalid file location %q, want filepath:line:begin-end", s)
	}
	filename := matches[re.SubexpIndex("filename")]

	line, err := strconv.Atoi(matches[re.SubexpIndex("line")])
	if err != nil {
		return nil, err
	}

	startCol, err := strconv.Atoi(matches[re.SubexpIndex("startCol")])
	if err != nil {
		return nil, err
	}

	endCol, err := strconv.Atoi(matches[re.SubexpIndex("endCol")])
	if err != nil {
		return nil, err
	}

	loc := Location{Line: line, StartCol: startCol, EndCol: endCol}
	if err := loc.validate(); err != nil {
		return nil, err
	}
	return &FileLocation{Filename: filename, Loc: loc}, nil
}

func (loc Location) validate() error {
	if loc.Line < 1 {
		return fmt.Errorf("invalid line %d, want a positive line number", loc.Line)
	}
	if loc.StartCol < 1 || loc.EndCol < loc.StartCol {
		return fmt.Errorf("invalid column range %d-%d, want 1 <= begin <= end", loc.StartCol, loc.EndCol)
	}
	return nil
}

func ExtractFileLocation(floc *FileLocation) ([]byte, error) {
	if floc == nil {
		return nil, fmt.Errorf("floc is nil")
	}
	b, err := os.ReadFile(floc.Filename)
	if err != nil {
		return nil, err
	}

	return ExtractLocation(b, floc)
}

func ExtractLocation(b []byte, floc *FileLocation) ([]byte, error) {
	if floc == nil {
		return nil, fmt.Errorf("floc is nil")
	}
	loc := floc.Loc
	if err := loc.validate(); err != nil {
		return nil, err
	}
	for line := 1; line < loc.Line; line++ {
		newline := bytes.IndexByte(b, '\n')
		if newline < 0 {
			return nil, fmt.Errorf("line %d out of range", loc.Line)
		}
		b = b[newline+1:]
	}
	if newline := bytes.IndexByte(b, '\n'); newline >= 0 {
		b = bytes.TrimSuffix(b[:newline], []byte{'\r'})
	}
	begin, end := loc.StartCol-1, loc.EndCol-1
	if end > len(b) {
		return nil, fmt.Errorf("column %d out of range on line %d", loc.EndCol, loc.Line)
	}
	return b[begin:end], nil
}
