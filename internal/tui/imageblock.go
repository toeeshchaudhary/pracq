package tui

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"
)

// RenderImageBlocks renders a raster image as Unicode half-block art so it can
// be embedded in a TUI without any terminal-specific graphics protocol. Each
// terminal cell holds two stacked pixel rows: foreground = upper pixel,
// background = lower pixel, glyph = ▄ (lower-half block). Uses box-average
// downsampling for cleaner results than nearest-neighbor.
//
// Output is one ANSI-coloured line per cell row, separated by "\n". Caller
// can stack it with other lipgloss content directly. Works in any truecolor
// terminal (including Kitty, Alacritty, WezTerm, modern xterm, etc).
func RenderImageBlocks(path string, cellW, cellH int) (string, error) {
	if cellW < 4 {
		cellW = 4
	}
	if cellH < 2 {
		cellH = 2
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return "", err
	}
	src := img.Bounds()
	srcW, srcH := src.Dx(), src.Dy()
	if srcW == 0 || srcH == 0 {
		return "", fmt.Errorf("image has zero dimensions")
	}

	// Preserve aspect ratio: shrink whichever axis is over-budget.
	// Each cell represents (1 col wide × 2 px tall), so the target pixel
	// dimensions are cellW × (cellH*2).
	targetW := cellW
	targetH := cellH * 2
	srcAspect := float64(srcW) / float64(srcH)
	targetAspect := float64(targetW) / float64(targetH)
	if srcAspect > targetAspect {
		// Source is wider than target: pin width, shrink height.
		targetH = int(float64(targetW) / srcAspect)
		cellH = (targetH + 1) / 2
	} else {
		// Source is taller (or equal): pin height, shrink width.
		targetW = int(float64(targetH) * srcAspect)
		cellW = targetW
	}
	if cellW < 1 || cellH < 1 {
		return "", fmt.Errorf("computed zero output size")
	}

	// Box-average each output pixel from the source rectangle that maps to it.
	out := image.NewRGBA(image.Rect(0, 0, cellW, cellH*2))
	for y := 0; y < cellH*2; y++ {
		ys := src.Min.Y + y*srcH/(cellH*2)
		ye := src.Min.Y + (y+1)*srcH/(cellH*2)
		if ye <= ys {
			ye = ys + 1
		}
		for x := 0; x < cellW; x++ {
			xs := src.Min.X + x*srcW/cellW
			xe := src.Min.X + (x+1)*srcW/cellW
			if xe <= xs {
				xe = xs + 1
			}
			var rs, gs, bs, n uint32
			for yy := ys; yy < ye; yy++ {
				for xx := xs; xx < xe; xx++ {
					r, g, b, _ := img.At(xx, yy).RGBA()
					rs += r
					gs += g
					bs += b
					n++
				}
			}
			if n == 0 {
				n = 1
			}
			r := uint8((rs / n) >> 8)
			g := uint8((gs / n) >> 8)
			b := uint8((bs / n) >> 8)
			out.Pix[(y*cellW+x)*4+0] = r
			out.Pix[(y*cellW+x)*4+1] = g
			out.Pix[(y*cellW+x)*4+2] = b
			out.Pix[(y*cellW+x)*4+3] = 0xff
		}
	}

	// Emit one row per cell using ▄ with fg = top pixel, bg = bottom pixel.
	var sb strings.Builder
	for cy := 0; cy < cellH; cy++ {
		for cx := 0; cx < cellW; cx++ {
			top := out.Pix[(cy*2*cellW+cx)*4:]
			bot := out.Pix[((cy*2+1)*cellW+cx)*4:]
			fmt.Fprintf(&sb,
				"\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm▄",
				top[0], top[1], top[2],
				bot[0], bot[1], bot[2],
			)
		}
		sb.WriteString("\x1b[0m\n")
	}
	return strings.TrimRight(sb.String(), "\n"), nil
}
