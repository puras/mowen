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
	// colSelection is the background of the row that is picked in the
	// tree: a gray, not the green of the accent, so that what is
	// picked does not look like what went well.
	colSelection = s.Hex("#4A5361")
	// colMethodGet is the color of GET. The methods each have their
	// own, and none of them is the green of the accent.
	colMethodGet = s.Hex("#22D3EE")
	// The colors of the pieces of a JSON answer, so that its shape can
	// be read at a glance.
	colJSONKey     = s.Hex("#7DD3FC")
	colJSONString  = s.Hex("#86EFAC")
	colJSONNumber  = s.Hex("#F5A524")
	colJSONLiteral = s.Hex("#C4B5FD")
	colJSONPunct   = s.Hex("#8B9AAB")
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
		// The width of the sidebar is the divider's business: it is
		// the user's to drag.
		s.Height(s.Fill),
		s.Background(colSurface),
		s.BorderWidth(1), s.BorderColor(colBorder),
	)
	styPanel = s.Of(
		s.Height(s.Fill),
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
	// styJSON is the pretty JSON: monospaced, and broken anywhere so
	// that a long line does not run out of the pane.
	styJSON = s.Of(
		s.Font("monospace"), s.FontSize(12),
		s.Width(s.Fill), s.TextColor(colText),
		s.BreakAll(true),
	)
	// styToolbar is the bar at the top of the window. The title bar of
	// the window is hidden, so the traffic lights of macOS sit over it,
	// as they do in MoCo: the bar leaves them the room they take, and
	// its empty parts move the window.
	styToolbar = s.Of(
		s.Width(s.Fill),
		s.Direction(s.Horizontal), s.Gap(8), s.Align(s.Center),
		s.Padding(4, 10),
		s.Background(colSurface),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(colBorder),
	)
	// styWidget is a button of the top bar, as MoCo's: flat, without a
	// border, and a fill when the pointer is on it.
	styWidget = s.Of(
		s.Background(colSurface), s.BorderWidth(0), s.Radius(4),
		s.Padding(3, 8), s.FontSize(13), s.TextColor(colTextMuted),
		s.Hover(s.Background(colSurfaceAlt)),
		s.Pressed(s.Background(colSurfaceAlt)),
	)
	// styBrand is the name of the app in the top bar: bold, in the
	// color of the text, and it fills when the pointer is on it.
	styBrand = s.Of(
		s.Background(colSurface), s.BorderWidth(0), s.Radius(4),
		s.Padding(3, 6), s.FontSize(15), s.FontWeight(s.Semibold),
		s.TextColor(colText),
		s.Hover(s.Background(colSurfaceAlt)),
		s.Pressed(s.Background(colSurfaceAlt)),
	)
	// styField is the drop-down of the environment: dark, bordered,
	// with a hint of the accent when the pointer is on it.
	styField = s.Of(
		s.Width(200),
		s.Background(colBackground), s.BorderWidth(1), s.BorderColor(colBorder),
		s.Radius(6), s.Padding(4, 10),
		s.FontSize(13), s.TextColor(colText),
		s.Hover(s.BorderColor(colAccent)),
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
	// styMenu is the popup list of a suggestion box, and styMenuItem one
	// of its options: the one the arrows or the pointer highlight is
	// filled gray, as the row picked in the tree.
	styMenu = s.Of(
		s.Padding(4), s.Radius(8), s.MinWidth(160), s.MaxHeight(240),
		s.Background(colSurface),
		s.BorderWidth(1), s.BorderColor(colBorder),
		s.Overflow(s.Scroll),
	)
	styMenuItem = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8),
		s.Padding(4, 8), s.MinHeight(24), s.Radius(5),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colSurfaceAlt)),
		s.Checked(s.Background(colSelection)),
	)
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
