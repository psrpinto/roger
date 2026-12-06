package theme

import (
	"image/color"
	"math"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	fynetheme "fyne.io/fyne/v2/theme"
)

// toolColors are the tools' colours.
var toolColors = []fyne.ThemeColorName{ColorNameBlue, ColorNameYellow, ColorNamePurple}

var colorNames = append(slices.Clone(toolColors),
	fynetheme.ColorNameBackground,
	fynetheme.ColorNameButton,
	fynetheme.ColorNameDisabledButton,
	fynetheme.ColorNameDisabled,
	fynetheme.ColorNameError,
	fynetheme.ColorNameFocus,
	fynetheme.ColorNameForeground,
	fynetheme.ColorNameForegroundOnError,
	fynetheme.ColorNameForegroundOnPrimary,
	fynetheme.ColorNameForegroundOnSuccess,
	fynetheme.ColorNameForegroundOnWarning,
	fynetheme.ColorNameHeaderBackground,
	fynetheme.ColorNameHover,
	fynetheme.ColorNameHyperlink,
	fynetheme.ColorNameInnerWindowBorder,
	fynetheme.ColorNameInnerWindowBorderInactive,
	fynetheme.ColorNameInputBackground,
	fynetheme.ColorNameInputBorder,
	fynetheme.ColorNameMenuBackground,
	fynetheme.ColorNameOverlayBackground,
	fynetheme.ColorNamePlaceHolder,
	fynetheme.ColorNamePressed,
	fynetheme.ColorNamePrimary,
	fynetheme.ColorNameScrollBar,
	fynetheme.ColorNameScrollBarBackground,
	fynetheme.ColorNameSelection,
	fynetheme.ColorNameSeparator,
	fynetheme.ColorNameShadow,
	fynetheme.ColorNameSuccess,
	fynetheme.ColorNameWarning,
)

var palettes = map[string]map[fyne.ThemeColorName]color.Color{"dark": dark, "light": light}

func TestPalettesDefineEveryColor(t *testing.T) {
	for variant, palette := range palettes {
		for _, name := range colorNames {
			c, ok := palette[name]
			if !ok {
				t.Errorf("%s: %s is not defined", variant, name)
				continue
			}
			if _, _, _, a := c.RGBA(); a == 0 {
				t.Errorf("%s: %s is transparent", variant, name)
			}
		}
		if len(palette) != len(colorNames) {
			t.Errorf("%s defines %d colours, want %d", variant, len(palette), len(colorNames))
		}
	}
}

// TestTextContrast checks that text reaches 4.5:1 (WCAG AA) wherever the
// app draws it, including the accent on the selection, as in the Settings
// sidebar, and success states on the device cards (input background).
func TestTextContrast(t *testing.T) {
	pairs := []struct{ text, background fyne.ThemeColorName }{
		{fynetheme.ColorNameForeground, fynetheme.ColorNameBackground},
		{fynetheme.ColorNameForeground, fynetheme.ColorNameButton},
		{fynetheme.ColorNameForegroundOnPrimary, fynetheme.ColorNamePrimary},
		{fynetheme.ColorNamePrimary, fynetheme.ColorNameBackground},
		{fynetheme.ColorNamePrimary, fynetheme.ColorNameSelection},
		{fynetheme.ColorNameHyperlink, fynetheme.ColorNameBackground},
		{fynetheme.ColorNameSuccess, fynetheme.ColorNameBackground},
		{fynetheme.ColorNameSuccess, fynetheme.ColorNameInputBackground},
	}
	// A tool's name in the top bar.
	for _, c := range toolColors {
		pairs = append(pairs, struct{ text, background fyne.ThemeColorName }{c, fynetheme.ColorNameBackground})
	}
	for variant, palette := range palettes {
		for _, p := range pairs {
			background := over(palette[fynetheme.ColorNameBackground], palette[p.background])
			if ratio := contrast(palette[p.text], background); ratio < 4.5 {
				t.Errorf("%s: %s on %s has contrast %.2f, want at least 4.5", variant, p.text, p.background, ratio)
			}
		}
	}
}

// TestIconContrast checks that coloured icons reach 3:1 (WCAG AA for
// graphics) on the background, and under the hover highlight, as in the menu.
func TestIconContrast(t *testing.T) {
	for variant, palette := range palettes {
		background := palette[fynetheme.ColorNameBackground]
		for _, b := range []color.Color{background, over(background, palette[fynetheme.ColorNameHover])} {
			for _, c := range toolColors {
				if ratio := contrast(palette[c], b); ratio < 3 {
					t.Errorf("%s: %s has contrast %.2f, want at least 3", variant, c, ratio)
				}
			}
		}
	}
}

func TestColorFollowsVariant(t *testing.T) {
	th := New()
	bg := fynetheme.ColorNameBackground
	if th.Color(bg, fynetheme.VariantDark) != dark[bg] || th.Color(bg, fynetheme.VariantLight) != light[bg] {
		t.Error("Color doesn't use the palette of the variant asked for")
	}
}

// over is c drawn over an opaque background.
func over(background, c color.Color) color.Color {
	br, bg, bb, _ := background.RGBA()
	r, g, b, a := c.RGBA() // premultiplied
	return color.RGBA64{
		R: uint16(r + br*(0xffff-a)/0xffff),
		G: uint16(g + bg*(0xffff-a)/0xffff),
		B: uint16(b + bb*(0xffff-a)/0xffff),
		A: 0xffff,
	}
}

// contrast is the WCAG 2 contrast ratio of two opaque colours.
func contrast(a, b color.Color) float64 {
	la, lb := luminance(a), luminance(b)
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

func luminance(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	linear := func(v uint32) float64 {
		s := float64(v) / 0xffff
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
}
