// Package card renders a year in git as a shareable SVG image: something
// to drop into a GitHub profile README or post online.
package card

import (
	"fmt"
	"html"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/godzika/git-wrapped/internal/stats"
)

// The card is 1200×630, the size social networks use for link previews.
const (
	width  = 1200
	height = 630
	pad    = 56
	inner  = width - 2*pad
)

const (
	textColor  = "#F4F2FF"
	mutedColor = "#A29DC4"
)

var (
	heatColors = [5]string{"#FFFFFF", "#4C2A85", "#7E3FBF", "#C44FC0", "#FF6EC7"}
	palette    = []string{"#FF5FAF", "#AF87FF", "#5FD7FF", "#5FFF87", "#FFD75F", "#FFAF5F"}
)

const defs = `<defs>
<linearGradient id="bg" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#110E22"/><stop offset="1" stop-color="#1E1240"/></linearGradient>
<linearGradient id="brand" x1="0" y1="0" x2="1" y2="0"><stop offset="0" stop-color="#FF5FAF"/><stop offset="0.5" stop-color="#AF87FF"/><stop offset="1" stop-color="#5FD7FF"/></linearGradient>
<radialGradient id="glow-pink"><stop offset="0" stop-color="#FF5FAF" stop-opacity="0.30"/><stop offset="1" stop-color="#FF5FAF" stop-opacity="0"/></radialGradient>
<radialGradient id="glow-cyan"><stop offset="0" stop-color="#5FD7FF" stop-opacity="0.20"/><stop offset="1" stop-color="#5FD7FF" stop-opacity="0"/></radialGradient>
<clipPath id="card"><rect width="1200" height="630" rx="28"/></clipPath>
<clipPath id="langs"><rect x="56" y="500" width="1088" height="12" rx="6"/></clipPath>
</defs>
<style>text{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Helvetica,Arial,sans-serif;font-variant-numeric:tabular-nums}</style>
`

// SVG renders s as a standalone SVG document.
func SVG(s *stats.Stats) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-labelledby="title desc">`+"\n",
		width, height, width, height)
	fmt.Fprintf(&b, "<title id=\"title\">git wrapped %d</title>\n<desc id=\"desc\">%s</desc>\n", s.Year, esc(summary(s)))
	b.WriteString(defs)

	// Background: a deep purple gradient with two soft glows.
	b.WriteString(`<g clip-path="url(#card)"><rect width="1200" height="630" fill="url(#bg)"/>` +
		`<circle cx="1090" cy="30" r="420" fill="url(#glow-pink)"/><circle cx="90" cy="650" r="460" fill="url(#glow-cyan)"/></g>` + "\n")
	b.WriteString(`<rect x="0.5" y="0.5" width="1199" height="629" rx="27.5" fill="none" stroke="#FFFFFF" stroke-opacity="0.08"/>` + "\n")

	fmt.Fprintf(&b, `<g fill="%s">`+"\n", textColor)
	header(&b, s)
	tiles(&b, s)
	heatmap(&b, s)
	languages(&b, s)
	footer(&b, s)
	b.WriteString("</g>\n</svg>\n")
	return b.String()
}

func header(b *strings.Builder, s *stats.Stats) {
	fmt.Fprintf(b, `<text x="%d" y="80" font-size="18" font-weight="700" letter-spacing="6" fill="url(#brand)">GIT WRAPPED</text>`+"\n", pad)
	fmt.Fprintf(b, `<text x="%d" y="164" font-size="92" font-weight="800" letter-spacing="-2" fill="url(#brand)">%d</text>`+"\n", pad-4, s.Year)

	right := width - pad
	fmt.Fprintf(b, `<text x="%d" y="82" text-anchor="end" font-size="28" font-weight="700">%s</text>`+"\n", right, esc(truncate(s.Who, 32)))
	fmt.Fprintf(b, `<text x="%d" y="120" text-anchor="end" font-size="14" letter-spacing="3" fill="%s">CODING PERSONA</text>`+"\n", right, mutedColor)
	fmt.Fprintf(b, `<text x="%d" y="162" text-anchor="end" font-size="36" font-weight="800"><tspan>%s </tspan><tspan fill="url(#brand)">%s</tspan></text>`+"\n",
		right, esc(s.Persona.Emoji), esc(s.Persona.Title))
}

func tiles(b *strings.Builder, s *stats.Stats) {
	items := []struct{ value, label, color string }{
		{compact(s.Commits), "commits", palette[0]},
		{compact(s.ActiveDays), "active days", palette[1]},
		{compact(s.Streak.Days), "day streak", palette[4]},
		{"+" + compact(s.Added), "lines added", palette[3]},
		{"−" + compact(s.Deleted), "lines deleted", palette[5]},
	}
	step := float64(inner) / float64(len(items))
	for i, it := range items {
		x := float64(pad) + float64(i)*step
		fmt.Fprintf(b, `<text x="%.1f" y="250" font-size="46" font-weight="800" fill="%s">%s</text>`+"\n", x, it.color, esc(it.value))
		fmt.Fprintf(b, `<text x="%.1f" y="278" font-size="16" fill="%s">%s</text>`+"\n", x, mutedColor, it.label)
	}
}

// heatmap draws the year as GitHub-style squares, one column per week.
func heatmap(b *strings.Builder, s *stats.Stats) {
	const top = 336.0
	jan1 := time.Date(s.Year, time.January, 1, 0, 0, 0, 0, time.UTC)
	offset := (int(jan1.Weekday()) + 6) % 7 // Monday = 0
	weeks := (offset + len(s.Daily) + 6) / 7
	step := float64(inner) / float64(weeks)
	cell := step - 4

	nextFree := -1.0
	for m := time.January; m <= time.December; m++ {
		day := time.Date(s.Year, m, 1, 0, 0, 0, 0, time.UTC).YearDay() - 1
		x := float64(pad) + float64((offset+day)/7)*step
		if x < nextFree {
			continue
		}
		fmt.Fprintf(b, `<text x="%.1f" y="%.0f" font-size="13" fill="%s">%s</text>`+"\n", x, top-12, mutedColor, m.String()[:3])
		nextFree = x + 3*step
	}

	levels := stats.HeatLevels(s.Daily)
	b.WriteString("<g>")
	for i, lvl := range levels {
		x := float64(pad) + float64((offset+i)/7)*step
		y := top + float64((offset+i)%7)*step
		opacity := ""
		if lvl == 0 {
			opacity = ` fill-opacity="0.07"`
		}
		fmt.Fprintf(b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="3" fill="%s"%s/>`, x, y, cell, cell, heatColors[lvl], opacity)
	}
	b.WriteString("</g>\n")
}

// languages draws a stacked bar of the top languages with a legend.
func languages(b *strings.Builder, s *stats.Stats) {
	if len(s.Languages) == 0 {
		return
	}
	top := s.Languages[:min(5, len(s.Languages))]
	other := 100.0
	for _, l := range top {
		other -= l.Percent
	}

	b.WriteString(`<g clip-path="url(#langs)">`)
	x := float64(pad)
	segment := func(pct float64, color string) {
		w := float64(inner) * pct / 100
		fmt.Fprintf(b, `<rect x="%.1f" y="500" width="%.1f" height="12" fill="%s"/>`, x, max(w-2, 0), color)
		x += w
	}
	for i, l := range top {
		segment(l.Percent, palette[i%len(palette)])
	}
	if other > 0.05 {
		segment(other, mutedColor)
	}
	b.WriteString("</g>\n")

	lx := float64(pad)
	for i, l := range top {
		label := l.Name
		pct := fmt.Sprintf(" %.0f%%", l.Percent)
		fmt.Fprintf(b, `<circle cx="%.1f" cy="537" r="6" fill="%s"/>`, lx+6, palette[i%len(palette)])
		fmt.Fprintf(b, `<text x="%.1f" y="542" font-size="15">%s<tspan fill="%s">%s</tspan></text>`+"\n", lx+18, esc(label), mutedColor, pct)
		lx += 18 + textWidth(label+pct, 15) + 28
		if lx > width-pad-120 {
			break
		}
	}
}

func footer(b *strings.Builder, s *stats.Stats) {
	weekdays := [7]string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
	strong := func(v string) string {
		return fmt.Sprintf(`<tspan fill="%s" font-weight="700">%s</tspan>`, textColor, esc(v))
	}
	sep := "&#160;&#160;&#160;·&#160;&#160;&#160;" // non-breaking spaces don't collapse
	fmt.Fprintf(b, `<text x="%d" y="592" font-size="15" fill="%s">Peak hour %s%sFavorite day %s%sBusiest day %s</text>`+"\n",
		pad, mutedColor,
		strong(fmt.Sprintf("%02d:00", s.PeakHour())), sep,
		strong(weekdays[s.PeakWeekday()]), sep,
		strong(s.Busiest.Date.Format("Jan 2")))
	fmt.Fprintf(b, `<text x="%d" y="592" text-anchor="end" font-size="15" fill="%s">github.com/godzika/git-wrapped</text>`+"\n", width-pad, mutedColor)
}

func summary(s *stats.Stats) string {
	return fmt.Sprintf("%s's %d in git: %s commits on %s days, a %d-day streak, +%s / -%s lines. Coding persona: %s.",
		s.Who, s.Year, num(s.Commits), num(s.ActiveDays), s.Streak.Days, num(s.Added), num(s.Deleted), s.Persona.Title)
}

func esc(s string) string { return html.EscapeString(s) }

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func num(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0 && s[i-1] != '-'; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// compact keeps big numbers short enough for a tile: 39,075 → 39.1k.
func compact(n int) string {
	trim := func(s string) string { return strings.TrimSuffix(s, ".0") }
	switch {
	case n < 10_000:
		return num(n)
	case n < 100_000:
		return trim(fmt.Sprintf("%.1f", float64(n)/1e3)) + "k"
	case n < 1_000_000:
		return fmt.Sprintf("%.0fk", float64(n)/1e3)
	default:
		return trim(fmt.Sprintf("%.1f", float64(n)/1e6)) + "M"
	}
}

// textWidth roughly estimates how wide s renders in a sans-serif font.
// The card can't measure text, so this only spaces out the legend.
func textWidth(s string, size float64) float64 {
	w := 0.0
	for _, r := range s {
		switch {
		case strings.ContainsRune("iljtfI.,:;!|' ", r):
			w += 0.32
		case unicode.IsUpper(r), r == 'm', r == 'w', r == '%':
			w += 0.7
		case r > 0x2E80:
			w += 1.0
		default:
			w += 0.56
		}
	}
	return w * size
}
