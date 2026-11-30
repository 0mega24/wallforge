package palette

import (
	"slices"
	"testing"

	"github.com/0mega24/golor/v2"
)

func mustPalette(t *testing.T, hexes ...string) Palette {
	t.Helper()
	cols := make([]golor.Color, len(hexes))
	for i, h := range hexes {
		c, err := ParseHex(h)
		if err != nil {
			t.Fatal(err)
		}
		cols[i] = c
	}
	return New(cols)
}

// Expected values come from the Python wallgen, so the OKLab mixes are the same.
func TestPaletteMatchesPython(t *testing.T) {
	dusk := mustPalette(t, "141b3c", "3a2a6b", "7b3f8c", "c9507f", "f2865e", "f8c773")
	if got, want := dusk.Spread(4), []string{"#141b3c", "#653881", "#d76377", "#f8c773"}; !slices.Equal(got, want) {
		t.Errorf("spread(4) = %v, want %v", got, want)
	}
	if got := dusk.Sample(0.37, 0.05, 0); got != "#804b97" {
		t.Errorf("sample(0.37, 0.05) = %s, want #804b97", got)
	}
	if got := dusk.Sample(0.5, 0, 1); got != "#c9507f" {
		t.Errorf("sample(0.5, lo=1) = %s, want #c9507f", got)
	}
	one := mustPalette(t, "89b4fa")
	want := []string{"#5a82c4", "#719bdf", "#89b4fa", "#a2ceff", "#bbe8ff"}
	if got := one.Spread(5); !slices.Equal(got, want) {
		t.Errorf("one colour spread(5) = %v, want %v", got, want)
	}
}

func TestParseHex(t *testing.T) {
	for _, s := range []string{"abc", "#abc", "1e1e2e", "#1E1E2E"} {
		if _, err := ParseHex(s); err != nil {
			t.Errorf("ParseHex(%q) = %v, want nil", s, err)
		}
	}
	for _, s := range []string{"", "#ab", "abcd", "1e1e2e80", "xyz"} {
		if _, err := ParseHex(s); err == nil {
			t.Errorf("ParseHex(%q) = nil, want error", s)
		}
	}
}

func TestFind(t *testing.T) {
	got := Find("a #1e1e2e, abc\nfacade 12 #zzz")
	if want := []string{"1e1e2e", "abc", "facade"}; !slices.Equal(got, want) {
		t.Errorf("Find = %v, want %v", got, want)
	}
}
