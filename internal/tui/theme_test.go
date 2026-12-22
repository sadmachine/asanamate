package tui

import (
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/sadmachine/asanamate/internal/config"
	"github.com/sadmachine/asanamate/internal/state"
)

func TestThemePickerPreviewsAndPersists(t *testing.T) {
	m, st := testModel(t, config.Default())
	m.loading = false
	m.width, m.height = 120, 40
	dir := config.ThemesDir(m.deps.ConfigPath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"day":    "base = \"light\"\n[colors]\naccent = \"#123456\"\n",
		"broken": "base = \"blue\"\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name+".toml"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	m.Update(key("s"))
	m.Update(key("t"))
	if m.modal == nil || m.modal.title != "Theme" || m.modal.cursor != 0 || m.modal.items[0].Hint != "current" {
		t.Fatalf("theme picker did not open on the current theme: %+v", m.modal)
	}
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "Tickets") || !strings.Contains(view, "NORMAL") {
		t.Fatalf("preview missing:\n%s", view)
	}
	m.Update(key("down"))
	m.Update(key("down"))
	m.Update(key("down"))
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "base") || !strings.Contains(view, `"blue"`) {
		t.Fatalf("broken theme should show its error:\n%s", view)
	}
	m.Update(key("down"))
	m.Update(key("enter"))
	if m.modal != nil || m.deps.Config.Theme.Name != "day" || m.palette.Colors.Accent.FG != "#123456" {
		t.Fatalf("theme not applied: modal = %v, theme = %q, accent = %q", m.modal, m.deps.Config.Theme.Name, m.palette.Colors.Accent.FG)
	}
	if got := m.accentStyle.GetForeground(); got != lipStyle(config.Style{FG: "#123456"}).GetForeground() {
		t.Fatalf("accent style = %v", got)
	}
	loaded, err := state.Load(st.Path())
	if err != nil {
		t.Fatal(err)
	}
	if cfg := reloadSettings(t, m); cfg.Theme.Name != "day" || loaded.LegacyDisplay != (state.LegacyDisplay{}) {
		t.Fatalf("saved theme = %q; legacy state = %+v", cfg.Theme.Name, loaded.LegacyDisplay)
	}
}

func TestThemePreviewFitsItsSpace(t *testing.T) {
	p := config.Config{}.Palette(true)
	for _, tc := range []struct {
		width, height int
		full          bool
	}{{30, 13, false}, {79, 30, false}, {80, 21, false}, {80, 22, true}, {106, 40, true}} {
		view := themePreview(p, tc.width, tc.height)
		lines := strings.Split(view, "\n")
		if len(lines) > tc.height {
			t.Errorf("%dx%d: %d lines", tc.width, tc.height, len(lines))
		}
		for _, line := range lines {
			if w := ansi.StringWidth(line); w > tc.width {
				t.Errorf("%dx%d: line %d wide: %q", tc.width, tc.height, w, ansi.Strip(line))
			}
		}
		plain := ansi.Strip(view)
		if full := strings.Contains(plain, "Ticket ") && strings.Contains(plain, "enter act"); full != tc.full {
			t.Errorf("%dx%d: full = %v, want %v:\n%s", tc.width, tc.height, full, tc.full, plain)
		}
		if !strings.Contains(plain, "Tickets") || !strings.Contains(plain, "FILTER") {
			t.Errorf("%dx%d: missing ticket list or pills:\n%s", tc.width, tc.height, plain)
		}
	}
}

func TestThemeBackgroundDrawsAndToggles(t *testing.T) {
	cfg := config.Default()
	cfg.Theme.Name = "day"
	cfg.Themes = map[string]config.ThemeFile{"day": {Base: "light", Colors: config.Colors{Background: "#fafafa", Foreground: "#383a42"}}}
	m, _ := testModel(t, cfg)
	m.loading = false
	m.width, m.height = 120, 40
	if v := m.View(); v.BackgroundColor != lipgloss.Color("#fafafa") || v.ForegroundColor != lipgloss.Color("#383a42") {
		t.Fatalf("canvas = %v on %v", v.ForegroundColor, v.BackgroundColor)
	}
	// The terminal would report the theme's background, not its own.
	if cmd := m.openThemes(); cmd != nil {
		t.Fatal("theme picker asked for the background while drawing its own")
	}
	m.modal = nil
	m.Update(key("s"))
	m.Update(key("b"))
	if v := m.View(); v.BackgroundColor != nil || v.ForegroundColor != nil {
		t.Fatalf("opted-out canvas = %v on %v", v.ForegroundColor, v.BackgroundColor)
	}
	values, err := config.ReadSettings(m.deps.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if theme, _ := values["theme"].(map[string]any); theme["background"] != false {
		t.Fatalf("saved settings = %v", values)
	}
	if cmd := m.openThemes(); cmd == nil {
		t.Fatal("theme picker did not ask for the terminal's background")
	}
}

func TestThemePreviewPaintsEveryCell(t *testing.T) {
	cfg := config.Default()
	cfg.Colors.Background, cfg.Colors.Foreground = "#fafafa", "#383a42"
	for _, size := range [][2]int{{30, 13}, {106, 40}} {
		view := themePreview(cfg.Palette(false), size[0], size[1])
		lines := strings.Split(view, "\n")
		buf := uv.NewScreenBuffer(size[0], len(lines))
		uv.NewStyledString(view).Draw(buf, buf.Bounds())
		for y := range lines {
			for x := range size[0] {
				if c := buf.CellAt(x, y); c != nil && c.Width > 0 && c.Style.Bg == nil {
					t.Fatalf("%v: cell %d,%d %q has no background", size, x, y, c.Content)
				}
			}
		}
	}
}

func TestInactivePanesDrawTheirBackground(t *testing.T) {
	cfg := config.Default()
	cfg.Colors.BackgroundInactive = "#f0f0f0"
	m, _ := testModel(t, cfg)
	m.loading = false
	m.width, m.height = 120, 40
	inactive := lipgloss.Color("#f0f0f0")
	// painted reports whether every cell of view's rect is on the inactive
	// background, or none is.
	painted := func(view string, x0, y0, x1, y1 int) (all, none bool) {
		buf := uv.NewScreenBuffer(m.width, m.height)
		uv.NewStyledString(view).Draw(buf, buf.Bounds())
		all, none = true, true
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				c := buf.CellAt(x, y)
				if c == nil || c.Width == 0 {
					continue
				}
				if c.Style.Bg != nil && sameColor(c.Style.Bg, inactive) {
					none = false
				} else {
					all = false
				}
			}
		}
		return all, none
	}
	for _, height := range []int{2, 6} {
		if all, _ := painted(m.panel("[1] T", "right", "a \x1b[1mbold\x1b[m word", 30, height, false, nil), 0, 0, 30, height); !all {
			t.Errorf("height %d: unfocused panel has cells without the inactive background", height)
		}
		if _, none := painted(m.panel("[1] T", "right", "body", 30, height, true, nil), 0, 0, 30, height); !none {
			t.Errorf("height %d: focused panel has the inactive background", height)
		}
	}
	m.openSettings(0)
	view := m.View().Content
	if all, _ := painted(view, 0, 0, m.width, 1); !all {
		t.Error("panes behind a dialog must draw the inactive background")
	}
	box := m.hits.box
	if _, none := painted(view, box.x, box.y, box.x+box.w, box.y+box.h); !none {
		t.Error("a dialog must keep the active background")
	}
}

func sameColor(a, b color.Color) bool {
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	return ar == br && ag == bg && ab == bb
}
