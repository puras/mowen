// Package ui draws the window of MoWen: the collection tree, the request
// builder, the response, the runner, the AI panel and the settings. It is
// written in Go with MyGo's native UI, so the app starts a window of its
// own and needs no web page, no JavaScript and no frontend build.
package ui

import (
	s "github.com/egoist/mygo/style"

	mowenui "github.com/egoist/mygo/ui"
)

// The colors of the app. The window is dark: a deep blue black, a mint
// green for what works and a red for what fails.
var (
	colBackground = s.Hex("#0B1118")
	colSurface    = s.Hex("#121B24")
	colSurfaceAlt = s.Hex("#16212C")
	colBorder     = s.Hex("#22303D")
	colText       = s.Hex("#E6EDF3")
	colTextMuted  = s.Hex("#8B9AAB")
	colAccent     = s.Hex("#2BD9A8")
	colAccentSoft = s.Hex("#1B4A3E")
	colDanger     = s.Hex("#EF4444")
	colWarning    = s.Hex("#F5A524")
	colSuccess    = s.Hex("#2BD9A8")
	colSelection  = s.Hex("#1B3A33")
)

// The theme of the window: the dark one, with the colors of the app.
func theme() *mowenui.Theme {
	t := mowenui.DarkTheme()
	t.Background = colBackground
	t.Surface = colSurface
	t.SurfaceHover = colSurfaceAlt
	t.SurfacePressed = colSurfaceAlt
	t.Border = colBorder
	t.Text = colText
	t.TextMuted = colTextMuted
	t.Accent = colAccent
	t.AccentHover = colAccent
	t.AccentPressed = colAccent
	t.AccentText = colBackground
	t.Danger = colDanger
	t.Warning = colWarning
	t.Success = colSuccess
	t.Selection = colSelection
	t.Focus = colAccent
	t.BorderStrong = s.Hex("#3A4B5C")
	t.Inverse = colText
	t.InverseText = colBackground
	return t
}

// The styles the app uses. They are made once, so every element that takes
// them shares the same values.
var (
	styApp = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(colBackground), s.TextColor(colText),
	)
	stySidebar = s.Of(
		s.Width(268), s.Height(s.Fill),
		s.Background(colSurface),
		s.BorderWidth(1), s.BorderColor(colBorder),
	)
	styPanel = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(colBackground),
	)
	styCard = s.Of(
		s.Width(s.Fill),
		s.Padding(12),
		s.Gap(8),
		s.Background(colSurface),
		s.BorderWidth(1), s.BorderColor(colBorder),
		s.Radius(8),
	)
	styRow       = s.Of(s.Direction(s.Horizontal), s.Gap(8), s.Align(s.Center))
	styLabel     = s.Of(s.FontSize(12), s.TextColor(colTextMuted), s.FontWeight(s.Semibold))
	styMuted     = s.Of(s.FontSize(12), s.TextColor(colTextMuted))
	styTitle     = s.Of(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(colText))
	styMono      = s.Of(s.Font("monospace"), s.FontSize(12))
	styMonoBlock = s.Of(
		s.Font("monospace"), s.FontSize(12),
		s.Width(s.Fill), s.TextColor(colText),
	)
	styToolbar = s.Of(
		s.Width(s.Fill),
		s.Padding(10, 14),
		s.Gap(10),
		s.Background(colSurface),
		s.BorderWidth(1), s.BorderColor(colBorder),
	)
	styInput   = s.Of(s.Width(s.Fill))
	styTreeRow = s.Of(
		s.Width(s.Fill),
		s.Padding(5, 8),
		s.Radius(6),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colSurfaceAlt)),
	)
	stySelectedRow = s.Of(
		s.Width(s.Fill),
		s.Padding(5, 8),
		s.Radius(6),
		s.Background(colSelection),
		s.Cursor(s.CursorPointer),
	)
	styOK     = s.Of(s.TextColor(colSuccess))
	styFail   = s.Of(s.TextColor(colDanger))
	styWarn   = s.Of(s.TextColor(colWarning))
	styScroll = s.Of(s.Height(s.Fill), s.Grow(1))
	// styStatus is the line at the bottom of the window. It is always
	// there, so a message coming and going never shifts the rest.
	styStatus = s.Of(
		s.Width(s.Fill), s.Height(28),
		s.Padding(0, 14),
		s.FontSize(11),
		s.TextColor(colTextMuted),
		s.Background(colSurfaceAlt),
		s.BorderWidth(1), s.BorderColor(colBorder),
	)
)
