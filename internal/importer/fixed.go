package importer

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// fixedSource reads text with fields of fixed width: Bounds are the
// character positions where the second, third... column starts.
type fixedSource struct {
	f      *os.File
	sc     *bufio.Scanner
	bounds []int
	cols   []string
	first  []string // the first row of a file without a header
	line   int
	enc    string
}

func checkBounds(b []int) error {
	if len(b) == 0 {
		return nil
	}
	if b[0] <= 0 || !slices.IsSorted(b) || len(slices.Compact(slices.Clone(b))) != len(b) {
		return fmt.Errorf("column bounds %v: %w", b, ErrFormat)
	}
	return nil
}

func openFixed(o FileOptions) (Source, error) {
	if err := checkBounds(o.Bounds); err != nil {
		return nil, err
	}
	enc, err := resolveEncoding(o.Path, o.Encoding)
	if err != nil {
		return nil, err
	}
	r, f, err := textReader(o.Path, enc)
	if err != nil {
		return nil, err
	}
	s := &fixedSource{f: f, sc: lineScanner(r), bounds: o.Bounds, enc: enc}
	first, err := s.nextLine()
	switch {
	case isEOF(err):
		first = nil
	case err != nil:
		_ = f.Close()
		return nil, err
	}
	if o.Header {
		s.cols = cutFixed(first, s.bounds)
		if first == nil {
			s.cols = numbered(len(s.bounds) + 1)
		}
	} else {
		s.cols = numbered(len(s.bounds) + 1)
		s.first = cutFixed(first, s.bounds) // s.line stays at its line
	}
	return s, nil
}

func lineScanner(r io.Reader) *bufio.Scanner {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64<<10), 16<<20)
	return sc
}

// nextLine reads the next line that is not blank, without the line end.
func (s *fixedSource) nextLine() ([]rune, error) {
	for {
		s.line++
		if !s.sc.Scan() {
			if err := s.sc.Err(); err != nil {
				return nil, fmt.Errorf("line %d: %w", s.line, err)
			}
			return nil, io.EOF
		}
		text := strings.TrimSuffix(s.sc.Text(), "\r")
		if strings.TrimSpace(text) != "" {
			return []rune(text), nil
		}
	}
}

// cutFixed splits a line at the bounds and trims the spaces of each
// field; a short line gives empty fields. nil gives nil.
func cutFixed(line []rune, bounds []int) []string {
	if line == nil {
		return nil
	}
	out := make([]string, 0, len(bounds)+1)
	start := 0
	for _, end := range append(slices.Clone(bounds), len(line)) {
		lo, hi := min(start, len(line)), min(max(end, start), len(line))
		out = append(out, strings.TrimSpace(string(line[lo:hi])))
		start = end
	}
	return out
}

func (s *fixedSource) Columns() []string { return s.cols }
func (s *fixedSource) Line() int         { return s.line }
func (s *fixedSource) Encoding() string  { return s.enc }
func (s *fixedSource) Close() error      { return s.f.Close() }

func (s *fixedSource) Next() ([]string, error) {
	if s.first != nil {
		row := s.first
		s.first = nil
		return row, nil
	}
	line, err := s.nextLine()
	if err != nil {
		return nil, err
	}
	return cutFixed(line, s.bounds), nil
}

// GuessBounds proposes column bounds of fixed-width lines: positions where
// a run of spaces present in every line ends.
func GuessBounds(lines []string) []int {
	width := 0
	rows := make([][]rune, 0, len(lines))
	for _, l := range lines {
		r := []rune(strings.TrimRight(l, " \r"))
		if len(r) == 0 {
			continue
		}
		rows = append(rows, r)
		width = max(width, len(r))
	}
	if len(rows) == 0 {
		return []int{}
	}
	blank := make([]bool, width) // a space, or past the end, in every line
	for i := range blank {
		blank[i] = true
		for _, r := range rows {
			if i < len(r) && r[i] != ' ' {
				blank[i] = false
				break
			}
		}
	}
	out := []int{}
	for i := 1; i < width; i++ {
		if blank[i-1] && !blank[i] {
			out = append(out, i)
		}
	}
	return out
}

// readLines reads up to n lines of a text file, decoded, for the preview
// of a fixed-width file.
func readLines(path, enc string, n int) ([]string, error) {
	r, f, err := textReader(path, enc)
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // read only
	sc := lineScanner(r)
	out := []string{}
	for len(out) < n && sc.Scan() {
		out = append(out, strings.TrimSuffix(sc.Text(), "\r"))
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read source: %w", err)
	}
	return out, nil
}
