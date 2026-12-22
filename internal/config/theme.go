package config

import (
	"cmp"
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
)

// ThemeAuto picks Theme.Auto.Dark or Theme.Auto.Light from the terminal background.
const ThemeAuto = "auto"

// Theme selects a built-in, a file in ThemesDir, or ThemeAuto.
type Theme struct {
	Name string `toml:"name"`
	// Background draws the theme's Colors.Background, Foreground, and
	// BackgroundInactive; false keeps the terminal's own.
	Background bool       `toml:"background"`
	Auto       AutoThemes `toml:"auto"`
}

// AutoThemes selects themes for dark and light terminal backgrounds.
type AutoThemes struct {
	Dark  string `toml:"dark"`
	Light string `toml:"light"`
}

// Colors holds a style per themed role. Theme files and config.toml share it;
// in config.toml every role overrides the active theme.
type Colors struct {
	// Background and Foreground replace the terminal's default colors while
	// asanamate runs. Unset keeps the terminal's.
	Background HexColor `toml:"background"`
	Foreground HexColor `toml:"foreground"`
	// BackgroundInactive fills panes without focus. Unset draws them like the
	// focused one.
	BackgroundInactive HexColor `toml:"background_inactive"`

	Accent    Style          `toml:"accent"`
	Border    Style          `toml:"border"`
	Muted     Style          `toml:"muted"`
	Highlight Style          `toml:"highlight"`
	OK        Style          `toml:"ok"`
	Warn      Style          `toml:"warn"`
	Error     Style          `toml:"error"`
	Working   Style          `toml:"working"`
	Header    Style          `toml:"header"`
	Selection Style          `toml:"selection"`
	Pinned    Style          `toml:"pinned"`
	Viewing   Style          `toml:"viewing"`
	Reacted   Style          `toml:"reacted"` // comment reactions the user made
	New       Style          `toml:"new"`     // NEW badge on My Tasks tickets changed since last viewed
	More      Style          `toml:"more"`    // +N more badge on Activity events in a row on one ticket
	Branch    Style          `toml:"branch"`  // git branch names
	Authors   []Style        `toml:"authors"`
	TitleTags []Style        `toml:"title_tags"` // a ticket title's leading [TAG], picked by tag
	Mode      ModeColors     `toml:"mode"`
	Asana     AsanaColors    `toml:"asana"`
	Markdown  MarkdownColors `toml:"markdown"`
}

// AsanaColors draw the colors Asana gives projects and enum options, one
// style per hue family.
type AsanaColors struct {
	Red    Style `toml:"red"`
	Orange Style `toml:"orange"` // also Asana's brown
	Yellow Style `toml:"yellow"` // also yellow-orange
	Green  Style `toml:"green"`  // also yellow-green
	Teal   Style `toml:"teal"`   // also blue-green and aqua
	Blue   Style `toml:"blue"`   // also indigo
	Purple Style `toml:"purple"`
	Pink   Style `toml:"pink"` // also magenta and hot-pink
	Gray   Style `toml:"gray"` // cool and warm gray
}

// ModeColors styles the statusline mode pills. A pill without a background
// is drawn reversed, so its foreground fills it.
type ModeColors struct {
	Normal Style `toml:"normal"`
	Filter Style `toml:"filter"`
	Read   Style `toml:"read"`
	Edit   Style `toml:"edit"`
}

// MarkdownColors override parts of the reading pane's glamour style.
type MarkdownColors struct {
	Text      Style `toml:"text"`
	Heading   Style `toml:"heading"`
	H1        Style `toml:"h1"`
	Link      Style `toml:"link"`
	Code      Style `toml:"code"`
	CodeBlock Style `toml:"code_block"`
	Quote     Style `toml:"quote"`
	Rule      Style `toml:"rule"`
}

// ThemeFile is a theme: the dark or light base it starts from and its colors.
// Only the built-in ansi-dark and ansi-light themes omit Base.
type ThemeFile struct {
	Base   string `toml:"base"`
	Colors Colors `toml:"colors"`
}

// Palette is the active theme with config.toml's overrides and the fallback
// roles applied.
type Palette struct {
	// Base is "dark" or "light": the glamour style Markdown starts from.
	Base   string
	Colors Colors
}

//go:embed themes/ansi-dark.toml themes/ansi-light.toml
var builtinThemeFiles embed.FS

// builtinThemes are the embedded themes, by name.
var builtinThemes = mustBuiltinThemes()

var themeName = regexp.MustCompile(`^[a-z0-9_-]+$`)

func mustBuiltinThemes() map[string]ThemeFile {
	themes := map[string]ThemeFile{}
	for _, name := range []string{"ansi-dark", "ansi-light"} {
		path := "themes/" + name + ".toml"
		data, err := builtinThemeFiles.ReadFile(path)
		if err != nil {
			panic(err)
		}
		t, err := parseTheme(path, data)
		if err != nil {
			panic(err)
		}
		t.Base = strings.TrimPrefix(name, "ansi-")
		themes[name] = t
	}
	return themes
}

// parseTheme decodes and validates a theme file's contents.
func parseTheme(path string, data []byte) (ThemeFile, error) {
	var t ThemeFile
	md, err := toml.Decode(string(data), &t)
	if err != nil {
		return t, fmt.Errorf("%s: %w", path, err)
	}
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		return t, fmt.Errorf("%s: unknown keys: %v", path, undecoded)
	}
	if err := t.Colors.validate("colors"); err != nil {
		return t, fmt.Errorf("%s: %w", path, err)
	}
	return t, nil
}

// ThemesDir returns the directory of theme files next to the config file.
func ThemesDir(configPath string) string {
	return filepath.Join(filepath.Dir(configPath), "themes")
}

// loadThemes reads every theme file t names from dir, layered over its base.
// It also refuses files that would shadow a built-in theme.
func loadThemes(dir string, t Theme) (map[string]ThemeFile, error) {
	for _, reserved := range []string{"dark", "light", "ansi-dark", "ansi-light", ThemeAuto} {
		path := filepath.Join(dir, reserved+".toml")
		if _, err := os.Stat(path); err == nil {
			return nil, fmt.Errorf("%s: %q is a built-in theme; rename the file", path, reserved)
		}
	}
	// nil when only built-ins are used, so Load's result equals Default's.
	var themes map[string]ThemeFile
	for _, ref := range []struct{ key, name string }{{"theme.name", t.Name}, {"theme.auto.dark", t.Auto.Dark}, {"theme.auto.light", t.Auto.Light}} {
		switch {
		case ref.name == "dark", ref.name == "light":
			return nil, fmt.Errorf("%s: %q is now %q", ref.key, ref.name, "ansi-"+ref.name)
		case ref.name == "ansi-dark", ref.name == "ansi-light", ref.name == ThemeAuto && ref.key == "theme.name":
			continue
		case ref.name == ThemeAuto:
			return nil, fmt.Errorf("%s can't be %q", ref.key, ThemeAuto)
		case !themeName.MatchString(ref.name):
			return nil, fmt.Errorf("%s must be a theme name of lowercase letters, digits, - and _, got %q", ref.key, ref.name)
		}
		if _, ok := themes[ref.name]; ok {
			continue
		}
		path := filepath.Join(dir, ref.name+".toml")
		data, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%s: no theme %q in %s", ref.key, ref.name, dir)
		}
		if err != nil {
			return nil, err
		}
		file, err := parseTheme(path, data)
		if err != nil {
			return nil, err
		}
		if err := oneOf("base", file.Base, "dark", "light"); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		file.Colors = file.Colors.Over(builtinThemes["ansi-"+file.Base].Colors)
		if themes == nil {
			themes = map[string]ThemeFile{}
		}
		themes[ref.name] = file
	}
	return themes, nil
}

// ThemeNames lists ThemeAuto, the built-in themes, then the theme files in
// dir by name. A missing dir lists no files.
func ThemeNames(dir string) ([]string, error) {
	names := []string{ThemeAuto, "ansi-dark", "ansi-light"}
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".toml")
		if ok && !e.IsDir() && themeName.MatchString(name) && name != "dark" && name != "light" && name != "ansi-dark" && name != "ansi-light" && name != ThemeAuto {
			names = append(names, name)
		}
	}
	return names, nil
}

// WithTheme returns c with Theme.Name set to name and its theme file read
// from dir, to switch themes without reloading the config.
func (c Config) WithTheme(dir, name string) (Config, error) {
	t := c.Theme
	t.Name = name
	themes, err := loadThemes(dir, t)
	if err != nil {
		return c, err
	}
	c.Theme, c.Themes = t, themes
	return c, nil
}

// Palette resolves the active theme. darkBackground picks Theme.Auto.Dark or
// Theme.Auto.Light when the theme is ThemeAuto. Names Load has not read fall back
// to the built-in dark theme, so a zero Config still has colors.
func (c Config) Palette(darkBackground bool) Palette {
	name := cmp.Or(c.Theme.Name, ThemeAuto)
	if name == ThemeAuto {
		name = cmp.Or(c.Theme.Auto.Light, "ansi-light")
		if darkBackground {
			name = cmp.Or(c.Theme.Auto.Dark, "ansi-dark")
		}
	}
	t, ok := c.Themes[name]
	if !ok {
		t, ok = builtinThemes[name]
	}
	if !ok {
		t = builtinThemes["ansi-dark"]
	}
	colors := c.Colors.Over(t.Colors)
	if !c.Theme.Background {
		colors.Background, colors.Foreground, colors.BackgroundInactive = "", "", ""
	}
	colors.Header = colors.Header.Over(colors.Accent)
	colors.Selection = colors.Selection.Over(colors.Accent)
	colors.Mode.Normal = colors.Mode.Normal.Over(colors.Accent)
	colors.Mode.Filter = colors.Mode.Filter.Over(colors.Warn)
	colors.Branch = colors.Branch.Over(hue(colors.Viewing))
	if colors.TitleTags == nil {
		colors.TitleTags = colors.Authors
	}
	a := &colors.Asana
	for _, f := range []struct {
		dst  *Style
		role Style
	}{
		{&a.Red, colors.Error}, {&a.Orange, colors.Pinned}, {&a.Yellow, colors.Warn},
		{&a.Green, colors.OK}, {&a.Teal, colors.Working}, {&a.Blue, colors.Accent},
		{&a.Purple, colors.Viewing}, {&a.Pink, colors.Viewing}, {&a.Gray, colors.Muted},
	} {
		*f.dst = f.dst.Over(hue(f.role))
	}
	return Palette{Base: t.Base, Colors: colors}
}

// hue is the color of a role without its emphasis, for roles that fall back
// to another role's color.
func hue(s Style) Style { return Style{FG: s.FG, Faint: s.Faint} }

// Over returns c with every unset role, or unset field of a role, taken from
// base. A set Authors list replaces base's whole list.
func (c Colors) Over(base Colors) Colors {
	overFields(reflect.ValueOf(&c).Elem(), reflect.ValueOf(base))
	return c
}

func overFields(dst, base reflect.Value) {
	for i := range dst.NumField() {
		switch field := dst.Field(i).Addr().Interface().(type) {
		case *HexColor:
			*field = cmp.Or(*field, base.Field(i).Interface().(HexColor))
		case *Style:
			*field = field.Over(base.Field(i).Interface().(Style))
		case *[]Style:
			if *field == nil {
				*field = base.Field(i).Interface().([]Style)
			}
		default:
			overFields(dst.Field(i), base.Field(i))
		}
	}
}

// validate checks every role's colors, naming the dotted key under prefix.
func (c Colors) validate(prefix string) error {
	return validateFields(reflect.ValueOf(c), prefix)
}

func validateFields(v reflect.Value, prefix string) error {
	for i := range v.NumField() {
		key := prefix + "." + v.Type().Field(i).Tag.Get("toml")
		switch field := v.Field(i).Interface().(type) {
		case HexColor:
			if err := field.validate(key); err != nil {
				return err
			}
		case Style:
			if err := field.validate(key); err != nil {
				return err
			}
		case []Style:
			for j, s := range field {
				if err := s.validate(fmt.Sprintf("%s[%d]", key, j)); err != nil {
					return err
				}
			}
		default:
			if err := validateFields(v.Field(i), key); err != nil {
				return err
			}
		}
	}
	return nil
}
