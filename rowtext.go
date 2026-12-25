package cvt

import (
	uv "github.com/charmbracelet/ultraviolet"
)

// rowText is the text of a screen line, as [uv.Line.Render] gives it, kept
// from one look at it to the next. Most lines are written from the left to the
// right and then stay, so the text grows along with the cells: only a line
// written out of order is ever gone over again.
type rowText struct {
	text     uv.LineRenderer
	end      int       // the text holds the cells before this column
	marks    []rowMark // where the text can go back to, from the left
	rendered string    // the whole line, blanks at its end included, "" once it changes
	unread   int       // how often the text was cut since somebody rendered it
	tail     int       // the cells from this column on are all like the last one
}

// rowMark is a text as it was up to a column.
type rowMark struct {
	text uv.LineRenderer
	end  int
}

const (
	// markEvery is the least number of columns between two marks.
	markEvery = 8
	// maxUnread is the cuts after which a text nobody renders stops growing:
	// that of a program repainting its screen with nobody watching.
	maxUnread = 3
)

// set records that the cells of the line in [x, end) were written.
func (t *rowText) set(line uv.Line, x, end int) {
	if t.reaches(line, x, end) {
		t.text.Write(line[t.end:end])
		t.end = end
	}
}

// setSame is set for cells that are all alike.
func (t *rowText) setSame(line uv.Line, x, end int) {
	if t.reaches(line, x, end) {
		t.text.WriteCell(&line[x], end-t.end)
		t.end = end
	}
}

// setText is set for a run of printable ASCII in one style, which needs no
// look at the cells.
func (t *rowText) setText(line uv.Line, x int, run []byte, style *uv.Style, link *uv.Link) {
	if end := x + len(run); t.reaches(line, x, end) {
		t.text.WriteText(run[t.end-x:], style, link)
		t.end = end
	}
}

// reaches reports whether cells written in [x, end) go on where the text
// ends.
func (t *rowText) reaches(line uv.Line, x, end int) bool {
	if t.unread > maxUnread {
		return false
	}
	if x > t.end && x-t.end < markEvery {
		t.fill(line, x) // what a mark left out
	}
	if x > t.end || end <= t.end {
		return false
	}
	if n := len(t.marks); t.end >= markEvery && (n == 0 || t.end-t.marks[n-1].end >= markEvery) {
		t.marks = append(t.marks, rowMark{t.text, t.end})
	}
	return true
}

// cut records that the cells from column x on may have changed. The text goes
// back to the last mark before them: a line repainted with a change in its
// middle keeps its start.
func (t *rowText) cut(x int) {
	t.rendered = ""
	if x >= t.end {
		return
	}
	t.unread++
	n := len(t.marks)
	for n > 0 && t.marks[n-1].end > x {
		n--
	}
	t.marks = t.marks[:n]
	if n == 0 {
		t.text.Reset()
		t.end = 0
		return
	}
	t.text, t.end = t.marks[n-1].text, t.marks[n-1].end
}

// cutAll records that any cell of a line that wide may have changed.
func (t *rowText) cutAll(width int) {
	t.cut(0)
	t.tail = width
}

// fill makes the text hold every cell of the line before column used, past
// which it is blank.
func (t *rowText) fill(line uv.Line, used int) {
	if t.end < used {
		t.text.Write(line[t.end:used])
		t.end = used
	}
}

// render returns the text of the whole line.
func (t *rowText) render(line uv.Line, used int) string {
	t.unread = 0
	if t.rendered == "" {
		t.fill(line, used)
		t.rendered = t.text.Render(len(line) - t.end)
	}
	return t.rendered
}
