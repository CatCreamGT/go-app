// Location: internal/native/app_prefs.go
package native

import (
	"os"
	"path/filepath"
	"rolive/internal/native/kit"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func themeFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "rolive-native-theme")
}

func loadDark() bool {
	raw, err := os.ReadFile(themeFile())
	return err != nil || string(raw) != "light"
}

func (d *dashboard) setDark(dark bool) {
	kit.IsDark.Set(dark)
	theme := ui.LightTheme()
	if dark {
		theme = ui.DarkTheme()
	}
	p := kit.PaletteFor(dark, kit.AccentID.Peek())
	theme.Background, theme.Surface, theme.Border = p.BG, p.Line, p.Line
	theme.SurfaceHover, theme.SurfacePressed = p.AccentBG, p.AccentBG
	theme.Text, theme.TextMuted, theme.Accent = p.Text, p.Muted, p.Accent
	d.ctx.SetTheme(theme)
	source := mygo.ThemeLight
	if dark {
		source = mygo.ThemeDark
	}
	go mygo.Theme.SetSource(source)
	value := themeName(dark)
	if file := themeFile(); file != "" {
		_ = os.WriteFile(file, []byte(value), 0o600)
	}
}

func themeName(dark bool) string {
	if dark {
		return "dark"
	}
	return "light"
}
