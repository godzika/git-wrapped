package card

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"github.com/godzika/git-wrapped/internal/demo"
	"github.com/godzika/git-wrapped/internal/stats"
)

// wellFormed fails the test if svg is not valid XML.
func wellFormed(t *testing.T, svg string) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(svg))
	for {
		_, err := dec.Token()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("card is not well-formed XML: %v", err)
		}
	}
}

func TestSVG(t *testing.T) {
	s := stats.Compute(demo.Commits(2026), 2026, false)
	svg := SVG(s)
	wellFormed(t, svg)

	for _, want := range []string{
		`viewBox="0 0 1200 630"`,
		">2026<",
		">" + compact(s.Commits) + "<",
		s.Persona.Title,
		s.Languages[0].Name,
		"github.com/godzika/git-wrapped",
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("card is missing %q", want)
		}
	}
	if got := strings.Count(svg, `rx="3"`); got != len(s.Daily) {
		t.Errorf("heatmap has %d squares, want one per day (%d)", got, len(s.Daily))
	}
}

func TestSVGEscapesText(t *testing.T) {
	s := stats.Compute(demo.Commits(2026), 2026, false)
	s.Who = `<script>alert("hi")</script> & co`
	s.Languages[0].Name = "C<++>"
	svg := SVG(s)
	wellFormed(t, svg)
	if strings.Contains(svg, "<script>") {
		t.Error("author name was not escaped")
	}
}

func TestSVGWithoutLanguages(t *testing.T) {
	s := stats.Compute(demo.Commits(2026), 2026, false)
	s.Languages = nil
	wellFormed(t, SVG(s))
}

func TestCompact(t *testing.T) {
	tests := map[int]string{
		7: "7", 9999: "9,999", 10_000: "10k", 39_075: "39.1k", 365_829: "366k", 1_260_000: "1.3M", 2_000_000: "2M",
	}
	for in, want := range tests {
		if got := compact(in); got != want {
			t.Errorf("compact(%d) = %q, want %q", in, got, want)
		}
	}
}
