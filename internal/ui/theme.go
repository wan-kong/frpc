package ui

import (
	"sync"

	u "github.com/egoist/mygo/ui"
)

// The app uses a restrained cool-slate native palette with a cobalt accent.
// Adjacent surfaces step in lightness (canvas vs tonal sidebar/chrome) so
// hierarchy reads cleanly without heavy borders. Semantic colors stay reserved
// for live connection and tunnel telemetry.
var (
	themeOnce       sync.Once
	themeLight      *u.Theme
	themeDark       *u.Theme
	tableThemeLight *u.Theme
	tableThemeDark  *u.Theme
)

var slateLightPalette = u.Theme{
	Background:     u.Hex("#ffffff"),
	Surface:        u.Hex("#f3f5f8"),
	SurfaceHover:   u.Hex("#e8ecf2"),
	SurfacePressed: u.Hex("#dde3ec"),
	Border:         u.Hex("#e2e6ee"),
	Text:           u.Hex("#111827"),
	TextMuted:      u.Hex("#64748b"),
	Accent:         u.Hex("#2563eb"),
	AccentHover:    u.Hex("#1d4ed8"),
	AccentPressed:  u.Hex("#1e40af"),
	AccentText:     u.Hex("#ffffff"),
	Danger:         u.Hex("#dc2626"),
	Warning:        u.Hex("#b45309"),
	Success:        u.Hex("#15803d"),
	Selection:      u.RGBA(37, 99, 235, 0.16),
	Focus:          u.RGBA(37, 99, 235, 0.50),
	Scrollbar:      u.RGBA(17, 24, 39, 0.22),
	Radius:         6,
	Spacing:        4,
}

var slateDarkPalette = u.Theme{
	Dark:           true,
	Background:     u.Hex("#111317"),
	Surface:        u.Hex("#181b21"),
	SurfaceHover:   u.Hex("#22262f"),
	SurfacePressed: u.Hex("#2b303b"),
	Border:         u.Hex("#282d37"),
	Text:           u.Hex("#edf1f7"),
	TextMuted:      u.Hex("#8b95a5"),
	Accent:         u.Hex("#3b82f6"),
	AccentHover:    u.Hex("#60a5fa"),
	AccentPressed:  u.Hex("#2563eb"),
	AccentText:     u.Hex("#ffffff"),
	Danger:         u.Hex("#f87171"),
	Warning:        u.Hex("#fbbf24"),
	Success:        u.Hex("#34d399"),
	Selection:      u.RGBA(59, 130, 246, 0.28),
	Focus:          u.RGBA(96, 165, 250, 0.55),
	Scrollbar:      u.RGBA(237, 241, 247, 0.24),
	Radius:         6,
	Spacing:        4,
}

// appTheme returns a stable theme pointer so a frame that reapplies it does
// not repaint on every build.
func appTheme(dark bool) *u.Theme {
	themeOnce.Do(func() {
		light, darkTheme := u.LightTheme(), u.DarkTheme()
		lightPalette := slateLightPalette
		lightPalette.FontSize, lightPalette.Font = light.FontSize, light.Font
		themeLight = &lightPalette
		darkPalette := slateDarkPalette
		darkPalette.FontSize, darkPalette.Font = darkTheme.FontSize, darkTheme.Font
		themeDark = &darkPalette

		// Table rows use Accent as their selection fill.
		lightTable := lightPalette
		lightTable.Accent = u.Hex("#eff6ff")
		lightTable.AccentText = lightPalette.Text
		tableThemeLight = &lightTable
		darkTable := darkPalette
		darkTable.Accent = u.Hex("#1c2a42")
		darkTable.AccentText = darkPalette.Text
		tableThemeDark = &darkTable
	})
	if dark {
		return themeDark
	}
	return themeLight
}

func tableTheme(dark bool) *u.Theme {
	appTheme(dark)
	if dark {
		return tableThemeDark
	}
	return tableThemeLight
}

func navActiveBg(dark bool) u.Color {
	if dark {
		return u.RGBA(59, 130, 246, 0.18)
	}
	return u.RGBA(37, 99, 235, 0.10)
}

func navActiveText(dark bool) u.Color {
	if dark {
		return u.Hex("#93c5fd")
	}
	return u.Hex("#1d4ed8")
}

func badgeBg(dark bool) u.Color {
	if dark {
		return u.RGBA(255, 255, 255, 0.06)
	}
	return u.RGBA(15, 23, 42, 0.055)
}

func statusSoftBg(dark bool, status string, hasError bool) u.Color {
	switch status {
	case "已注册", "已连接", "运行中":
		if dark {
			return u.RGBA(52, 211, 153, 0.14)
		}
		return u.RGBA(21, 128, 61, 0.10)
	case "待应用", "应用中", "注册中", "连接中", "正在连接", "正在停止", "重连中", "确认超时":
		if dark {
			return u.RGBA(251, 191, 36, 0.14)
		}
		return u.RGBA(180, 83, 9, 0.10)
	case "认证失败", "注册失败", "已断开", "连接失败":
		if dark {
			return u.RGBA(248, 113, 113, 0.15)
		}
		return u.RGBA(220, 38, 38, 0.10)
	default:
		if hasError {
			if dark {
				return u.RGBA(248, 113, 113, 0.15)
			}
			return u.RGBA(220, 38, 38, 0.10)
		}
		return badgeBg(dark)
	}
}

func dangerSoftBg(dark bool) u.Color {
	if dark {
		return u.RGBA(248, 113, 113, 0.12)
	}
	return u.RGBA(220, 38, 38, 0.07)
}

func dangerSoftBorder(dark bool) u.Color {
	if dark {
		return u.RGBA(248, 113, 113, 0.30)
	}
	return u.RGBA(220, 38, 38, 0.22)
}

func warningSoftBg(dark bool) u.Color {
	if dark {
		return u.RGBA(251, 191, 36, 0.12)
	}
	return u.RGBA(180, 83, 9, 0.07)
}

func warningSoftBorder(dark bool) u.Color {
	if dark {
		return u.RGBA(251, 191, 36, 0.30)
	}
	return u.RGBA(180, 83, 9, 0.22)
}
