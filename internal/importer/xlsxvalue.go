package importer

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// The row iterator of excelize gives cells as text and says nothing of their
// type or format. So the formats of the workbook in memory are replaced: a
// number comes as it is stored, and one with a date format comes as its
// serial number after a mark, which cannot occur in XML text.
const (
	markDate    = "\x01"
	markElapsed = "\x02" // [h]:mm, a duration

	fmtPlain   = -1 // no such format: excelize gives the value itself
	fmtDate    = 1_000_001
	fmtElapsed = 1_000_002
)

// rawFormats replaces the cell formats of an open workbook.
func rawFormats(f *excelize.File) error {
	if _, err := f.GetStyle(0); f.Styles == nil {
		return fmt.Errorf("read styles: %w", err)
	}
	st := f.Styles
	if st.CellXfs == nil {
		return nil
	}
	codes := map[int]string{}
	if st.NumFmts != nil {
		for _, n := range st.NumFmts.NumFmt {
			codes[n.NumFmtID] = n.FormatCode
		}
	}
	ids := map[int]int{}
	for i, mark := range map[int]string{fmtDate: markDate, fmtElapsed: markElapsed} {
		code := `"` + mark + `"0.0000000000;"` + mark + `-"0.0000000000`
		style, err := f.NewStyle(&excelize.Style{CustomNumFmt: &code})
		if err != nil {
			return fmt.Errorf("replace formats: %w", err)
		}
		ids[i] = *st.CellXfs.Xf[style].NumFmtID
	}
	ids[fmtPlain] = fmtPlain
	for i := range st.CellXfs.Xf {
		id := 0
		if p := st.CellXfs.Xf[i].NumFmtID; p != nil {
			id = *p
		}
		if id == ids[fmtDate] || id == ids[fmtElapsed] {
			continue
		}
		to := ids[formatKind(id, codes)]
		st.CellXfs.Xf[i].NumFmtID = &to
	}
	return nil
}

// formatKind tells dates and durations from other number formats.
func formatKind(id int, codes map[int]string) int {
	if code, ok := codes[id]; ok {
		return codeKind(code)
	}
	switch {
	case id == 46:
		return fmtElapsed
	case id >= 14 && id <= 22, id == 45, id == 47, id >= 27 && id <= 36, id >= 50 && id <= 58:
		return fmtDate // the last two ranges are East Asian dates
	default:
		return fmtPlain
	}
}

// codeKind reads the first section of a format code past literals: "text",
// \x, _x, *x and [Red] or [$-419].
func codeKind(code string) int {
	kind := fmtPlain
	for i := 0; i < len(code); i++ {
		switch c := code[i]; c {
		case ';':
			return kind
		case '\\', '_', '*':
			i++
		case '"', '[':
			end := strings.IndexByte(code[i+1:], map[byte]byte{'"': '"', '[': ']'}[c])
			if end < 0 {
				return kind
			}
			in := strings.ToLower(code[i+1 : i+1+end])
			if c == '[' && in != "" && strings.Trim(in, in[:1]) == "" && strings.ContainsAny(in, "hms") {
				return fmtElapsed
			}
			i += end + 1
		case 'y', 'Y', 'm', 'M', 'd', 'D', 'h', 'H', 's', 'S':
			kind = fmtDate
		}
	}
	return kind
}

// cutNumber is how excelize writes a number of more than 15 digits.
var cutNumber = regexp.MustCompile(`^-?\d\.\d{8,}E[+-]\d+$`)

// longNumber gives the digits of a number that excelize cut: all those of a
// whole one, 15 of a fraction, as Excel keeps.
func longNumber(shown, stored string) string {
	if _, whole := new(big.Int).SetString(stored, 10); whole {
		return stored
	}
	v, err := strconv.ParseFloat(shown, 64)
	if err != nil {
		return stored
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// cellText turns a marked serial number into a date, a time or both, the
// rest is returned as it is.
func cellText(s string, date1904 bool) string {
	elapsed := strings.HasPrefix(s, markElapsed)
	num, isDate := strings.CutPrefix(s, markDate)
	if !isDate && !elapsed {
		return s
	}
	num = strings.TrimPrefix(num, markElapsed)
	serial, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return num // text in a cell with a date format
	}
	const day = 24 * time.Hour
	if serial < 0 || serial > 2958466 { // Excel shows no date either
		return strconv.FormatFloat(serial, 'f', -1, 64)
	}
	whole := math.Floor(serial)
	clock := time.Duration(math.Round((serial-whole)*float64(day/time.Millisecond))) * time.Millisecond
	if elapsed {
		d := time.Duration(whole)*day + clock
		return fmt.Sprintf("%02d:", int(d.Hours())) + time.Time{}.Add(d%time.Hour).Format("04:05.999")
	}
	if whole == 0 && clock > 0 && clock < day {
		return time.Time{}.Add(clock).Format("15:04:05.999")
	}
	start := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
	switch {
	case date1904:
		start = time.Date(1904, 1, 1, 0, 0, 0, 0, time.UTC)
	case whole < 60: // Excel counts February 29 of 1900
		start = start.AddDate(0, 0, 1)
	}
	t := start.AddDate(0, 0, int(whole)).Add(clock)
	if t.Equal(t.Truncate(day)) {
		return t.Format(time.DateOnly)
	}
	return t.Format("2006-01-02 15:04:05.999")
}
