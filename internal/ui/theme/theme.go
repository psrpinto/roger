// Package theme is the app's look: graphite surfaces with a single red
// accent, in a dark and a light variant that follow the OS.
package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	fynetheme "fyne.io/fyne/v2/theme"
)

// Theme is the app's fyne.Theme. It uses Fyne's fonts and icons.
type Theme struct{}

var _ fyne.Theme = (*Theme)(nil)

// New returns the app's theme.
func New() fyne.Theme {
	return &Theme{}
}

// The accent is the red of the app icon (#D6474F), lightened on dark and
// darkened on light so text in it reaches 4.5:1, on the background and on the
// selection. Each variant uses its one red everywhere.
var (
	darkAccent  = rgb(0xf2, 0x63, 0x6b)
	lightAccent = rgb(0xc0, 0x2b, 0x33)
)

// ColorNameBlue is a tool's colour: its icon in the menu and its name in the
// top bar are drawn in it, as the MPC gives its modes colours of their own.
// As text, it reaches 4.5:1 on the background, and as an icon, 3:1 under the
// hover highlight.
const ColorNameBlue fyne.ThemeColorName = "blue"

// ColorNameYellow is a tool's colour, like ColorNameBlue: an amber, the
// colour folders are usually drawn in.
const ColorNameYellow fyne.ThemeColorName = "yellow"

// ColorNamePurple is a tool's colour, like ColorNameBlue.
const ColorNamePurple fyne.ThemeColorName = "purple"

// dark follows the shades of JetBrains IDEs' High Contrast theme: a black
// background, white text and bluish-grey surfaces.
var dark = map[fyne.ThemeColorName]color.Color{
	fynetheme.ColorNameBackground:                rgb(0x00, 0x00, 0x00),
	ColorNameBlue:                                rgb(0x5a, 0xb4, 0xf0),
	ColorNameYellow:                              rgb(0xf2, 0xb9, 0x4b),
	ColorNamePurple:                              rgb(0xb3, 0x8d, 0xf5),
	fynetheme.ColorNameButton:                    rgb(0x1e, 0x1e, 0x24),
	fynetheme.ColorNameDisabledButton:            rgb(0x12, 0x12, 0x16),
	fynetheme.ColorNameDisabled:                  rgb(0x6e, 0x6e, 0x78),
	fynetheme.ColorNameError:                     rgb(0xe5, 0x53, 0x4b),
	fynetheme.ColorNameFocus:                     alpha(darkAccent, 0x55),
	fynetheme.ColorNameForeground:                rgb(0xff, 0xff, 0xff),
	fynetheme.ColorNameForegroundOnError:         rgb(0x00, 0x00, 0x00),
	fynetheme.ColorNameForegroundOnPrimary:       rgb(0x00, 0x00, 0x00),
	fynetheme.ColorNameForegroundOnSuccess:       rgb(0x00, 0x00, 0x00),
	fynetheme.ColorNameForegroundOnWarning:       rgb(0x00, 0x00, 0x00),
	fynetheme.ColorNameHeaderBackground:          rgb(0x0e, 0x0e, 0x11),
	fynetheme.ColorNameHover:                     color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x1a},
	fynetheme.ColorNameHyperlink:                 darkAccent,
	fynetheme.ColorNameInnerWindowBorder:         rgb(0x42, 0x42, 0x4f),
	fynetheme.ColorNameInnerWindowBorderInactive: rgb(0x26, 0x26, 0x2e),
	fynetheme.ColorNameInputBackground:           rgb(0x0e, 0x0e, 0x11),
	fynetheme.ColorNameInputBorder:               rgb(0x4b, 0x4b, 0x57),
	fynetheme.ColorNameMenuBackground:            rgb(0x18, 0x18, 0x1d),
	fynetheme.ColorNameOverlayBackground:         rgb(0x18, 0x18, 0x1d),
	fynetheme.ColorNamePlaceHolder:               rgb(0x9a, 0x9a, 0xa5),
	fynetheme.ColorNamePressed:                   color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x33},
	fynetheme.ColorNamePrimary:                   darkAccent,
	fynetheme.ColorNameScrollBar:                 color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x66},
	fynetheme.ColorNameScrollBarBackground:       rgb(0x00, 0x00, 0x00),
	// IDEA's selection is #42424F; this is darker so the accent on it, as in
	// the Settings sidebar, still reaches 4.5:1.
	fynetheme.ColorNameSelection: rgb(0x26, 0x26, 0x2e),
	fynetheme.ColorNameSeparator: rgb(0x2c, 0x2c, 0x34),
	fynetheme.ColorNameShadow:    color.NRGBA{A: 0xaa},
	fynetheme.ColorNameSuccess:   rgb(0x4c, 0xb7, 0x82),
	fynetheme.ColorNameWarning:   rgb(0xe0, 0xa3, 0x45),
}

var light = map[fyne.ThemeColorName]color.Color{
	fynetheme.ColorNameBackground:                rgb(0xf6, 0xf6, 0xf7),
	ColorNameBlue:                                rgb(0x1f, 0x6c, 0xb0),
	ColorNameYellow:                              rgb(0x8f, 0x5d, 0x00),
	ColorNamePurple:                              rgb(0x7b, 0x45, 0xc4),
	fynetheme.ColorNameButton:                    rgb(0xe9, 0xea, 0xec),
	fynetheme.ColorNameDisabledButton:            rgb(0xee, 0xef, 0xf0),
	fynetheme.ColorNameDisabled:                  rgb(0xa9, 0xab, 0xb0),
	fynetheme.ColorNameError:                     rgb(0xc9, 0x3b, 0x2f),
	fynetheme.ColorNameFocus:                     alpha(lightAccent, 0x44),
	fynetheme.ColorNameForeground:                rgb(0x1f, 0x20, 0x23),
	fynetheme.ColorNameForegroundOnError:         rgb(0xff, 0xff, 0xff),
	fynetheme.ColorNameForegroundOnPrimary:       rgb(0xff, 0xff, 0xff),
	fynetheme.ColorNameForegroundOnSuccess:       rgb(0xff, 0xff, 0xff),
	fynetheme.ColorNameForegroundOnWarning:       rgb(0xff, 0xff, 0xff),
	fynetheme.ColorNameHeaderBackground:          rgb(0xee, 0xef, 0xf0),
	fynetheme.ColorNameHover:                     color.NRGBA{A: 0x0d},
	fynetheme.ColorNameHyperlink:                 lightAccent,
	fynetheme.ColorNameInnerWindowBorder:         rgb(0xd4, 0xd6, 0xda),
	fynetheme.ColorNameInnerWindowBorderInactive: rgb(0xe1, 0xe2, 0xe5),
	fynetheme.ColorNameInputBackground:           rgb(0xff, 0xff, 0xff),
	fynetheme.ColorNameInputBorder:               rgb(0xd4, 0xd6, 0xda),
	fynetheme.ColorNameMenuBackground:            rgb(0xff, 0xff, 0xff),
	fynetheme.ColorNameOverlayBackground:         rgb(0xff, 0xff, 0xff),
	fynetheme.ColorNamePlaceHolder:               rgb(0x7c, 0x7f, 0x86),
	fynetheme.ColorNamePressed:                   color.NRGBA{A: 0x19},
	fynetheme.ColorNamePrimary:                   lightAccent,
	fynetheme.ColorNameScrollBar:                 color.NRGBA{A: 0x55},
	fynetheme.ColorNameScrollBarBackground:       rgb(0xe9, 0xea, 0xec),
	fynetheme.ColorNameSelection:                 color.NRGBA{A: 0x12},
	fynetheme.ColorNameSeparator:                 rgb(0xe1, 0xe2, 0xe5),
	fynetheme.ColorNameShadow:                    color.NRGBA{A: 0x33},
	fynetheme.ColorNameSuccess:                   rgb(0x1f, 0x7a, 0x48),
	fynetheme.ColorNameWarning:                   rgb(0xa8, 0x67, 0x0a),
}

// Color returns the named colour of the variant the OS asks for.
func (*Theme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	palette := dark
	if variant == fynetheme.VariantLight {
		palette = light
	}
	if c, ok := palette[name]; ok {
		return c
	}
	return fynetheme.DefaultTheme().Color(name, variant)
}

// Font returns Fyne's font for style.
func (*Theme) Font(style fyne.TextStyle) fyne.Resource {
	return fynetheme.DefaultTheme().Font(style)
}

// Icon returns Fyne's icon for name.
func (*Theme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return fynetheme.DefaultTheme().Icon(name)
}

// Size returns the named size.
func (*Theme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case fynetheme.SizeNameText:
		return 14
	case fynetheme.SizeNameCaptionText:
		return 11
	case fynetheme.SizeNameSubHeadingText:
		return 17
	case fynetheme.SizeNameHeadingText:
		return 22
	case fynetheme.SizeNamePadding:
		return 4
	case fynetheme.SizeNameInnerPadding:
		return 8
	case fynetheme.SizeNameInlineIcon:
		return 18
	case fynetheme.SizeNameScrollBar:
		return 8
	case fynetheme.SizeNameScrollBarSmall:
		return 3
	case fynetheme.SizeNameButtonRadius, fynetheme.SizeNameInputRadius,
		fynetheme.SizeNameSelectionRadius, fynetheme.SizeNameMenuRadius:
		return 6
	case fynetheme.SizeNameCardRadius, fynetheme.SizeNamePopupRadius:
		return 8
	case fynetheme.SizeNameDialogRadius:
		return 12
	}
	return fynetheme.DefaultTheme().Size(name)
}

func rgb(r, g, b uint8) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: 0xff}
}

func alpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}
