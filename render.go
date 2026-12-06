package main

import (
	"bytes"
	"image/color"
	"image/png"
	"strings"
	"sync"

	"github.com/fogleman/gg"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"

	_ "embed"
)

//go:embed fonts/NotoSansSC-Regular.otf
var fontSans []byte

//go:embed fonts/JetBrainsMono-Regular.ttf
var fontMono []byte

const (
	cardW = 800
	padX  = 36.0
)

var (
	colIP     = color.RGBA{247, 248, 250, 255}
	colValue  = color.RGBA{232, 237, 244, 255}
	colLabel  = color.RGBA{186, 196, 208, 255}
	colDim    = color.RGBA{140, 152, 166, 255}
	colAmber  = color.RGBA{226, 177, 90, 255}
	colBlue   = color.RGBA{110, 182, 255, 255}
	colRule   = color.RGBA{46, 58, 74, 255}
	colBorder = color.RGBA{72, 86, 104, 255}
	colFooter = color.RGBA{168, 178, 190, 255}
	colChipV4 = color.RGBA{92, 64, 18, 255}
	colChipV6 = color.RGBA{18, 58, 96, 255}

	faceTitle font.Face
	faceLabel font.Face
	faceValue font.Face
	faceIP    font.Face
	faceFoot  font.Face
	faceChip  font.Face

	fontsOnce sync.Once
	fontsErr  error
	drawMu    sync.Mutex
	scratch   *gg.Context
)

func loadFonts() error {
	fontsOnce.Do(func() {
		faceTitle, fontsErr = makeFace(fontSans, 32)
		if fontsErr != nil {
			return
		}
		faceLabel, fontsErr = makeFace(fontSans, 20)
		if fontsErr != nil {
			return
		}
		faceValue, fontsErr = makeFace(fontSans, 22)
		if fontsErr != nil {
			return
		}
		faceFoot, fontsErr = makeFace(fontSans, 18)
		if fontsErr != nil {
			return
		}
		faceChip, fontsErr = makeFace(fontSans, 18)
		if fontsErr != nil {
			return
		}
		faceIP, fontsErr = makeFace(fontMono, 28)
		if fontsErr != nil {
			return
		}
		scratch = gg.NewContext(8, 8)
	})
	return fontsErr
}

func makeFace(data []byte, size float64) (font.Face, error) {
	f, err := opentype.Parse(data)
	if err != nil {
		return nil, err
	}
	return opentype.NewFace(f, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
}

type block struct {
	title   string
	accent  color.Color
	ip      string
	missing bool
	rows    [][2]string
}

func infoBlock(title string, accent color.Color, info *Info, lg lang) block {
	b := block{title: title, accent: accent}
	unk := tr(lg, "unknown")
	if info == nil || info.IP == "" {
		b.missing = true
		return b
	}
	b.ip = info.IP
	if info.Private {
		b.rows = [][2]string{
			{tr(lg, "usage"), tr(lg, "private")},
			{tr(lg, "registered"), tr(lg, "noreg")},
		}
		return b
	}
	usage := info.Usage
	if usage == "" {
		usage = unk
	}
	reg := info.Registered
	if reg == "" {
		reg = unk
	}
	as := info.AS
	if as == "" {
		as = info.asText()
	}
	if as == "" {
		as = unk
	}
	org := info.Org
	if org == "" {
		org = unk
	}
	b.rows = [][2]string{
		{tr(lg, "usage"), usage},
		{tr(lg, "registered"), reg},
		{"ASN", as},
		{tr(lg, "org"), org},
	}
	if loc := info.locLine(); loc != "" {
		b.rows = append(b.rows, [2]string{tr(lg, "coords"), loc})
	}
	return b
}

type kind int

const (
	kTitle kind = iota
	kHead
	kIP
	kRow
	kMiss
	kGap
	kRule
	kFoot
)

type item struct {
	k     kind
	a, b  string
	lines []string
	col   color.Color
	h     float64
}

func labelsWidth(lg lang) float64 {
	scratch.SetFontFace(faceLabel)
	w := 0.0
	for _, key := range []string{"usage", "registered", "org", "coords"} {
		tw, _ := scratch.MeasureString(tr(lg, key))
		if tw > w {
			w = tw
		}
	}
	tw, _ := scratch.MeasureString("ASN")
	if tw > w {
		w = tw
	}
	return w + 22
}

func buildItems(blocks []block, chips []string, lg lang, labelW float64) []item {
	items := []item{{k: kTitle, a: tr(lg, "title"), lines: chips, h: 78}}
	items = append(items, item{k: kRule, h: 18})
	ipW := float64(cardW) - padX*2
	for i, b := range blocks {
		if i > 0 {
			items = append(items, item{k: kGap, h: 18})
		}
		items = append(items, item{k: kHead, a: b.title, col: b.accent, h: 36})
		if b.missing {
			items = append(items, item{k: kMiss, a: tr(lg, "missing"), h: 48})
			continue
		}
		for _, line := range wrapText(faceIP, b.ip, ipW) {
			items = append(items, item{k: kIP, a: line, h: 36})
		}
		for _, row := range b.rows {
			lines := wrapText(faceValue, row[1], ipW-labelW)
			if len(lines) == 0 {
				lines = []string{""}
			}
			for n, line := range lines {
				label := ""
				if n == 0 {
					label = row[0]
				}
				items = append(items, item{k: kRow, a: label, b: line, h: 32})
			}
		}
	}
	items = append(items, item{k: kRule, h: 22})
	items = append(items, item{k: kFoot, a: tr(lg, "footer"), h: 36})
	return items
}

func renderCard(v4, v6 *Info, lg lang) ([]byte, error) {
	if err := loadFonts(); err != nil {
		return nil, err
	}
	drawMu.Lock()
	defer drawMu.Unlock()

	blocks := []block{
		infoBlock("IPv4", colAmber, v4, lg),
		infoBlock("IPv6", colBlue, v6, lg),
	}
	lw := labelsWidth(lg)
	items := buildItems(blocks, stackChips(v4, v6), lg, lw)

	h := 28.0
	for _, it := range items {
		h += it.h
	}
	h += 20
	if h < 280 {
		h = 280
	}
	dc := gg.NewContext(cardW, int(h))
	dc.SetRGBA(0, 0, 0, 0)
	dc.Clear()

	grad := gg.NewLinearGradient(0, 0, 0, h)
	grad.AddColorStop(0, color.RGBA{28, 36, 48, 255})
	grad.AddColorStop(1, color.RGBA{14, 18, 24, 255})
	dc.DrawRoundedRectangle(1.5, 1.5, float64(cardW)-3, h-3, 22)
	dc.SetFillStyle(grad)
	dc.FillPreserve()
	dc.SetColor(colBorder)
	dc.SetLineWidth(1.6)
	dc.Stroke()

	y := 28.0
	for _, it := range items {
		switch it.k {
		case kTitle:
			dc.SetFontFace(faceTitle)
			dc.SetColor(colIP)
			dc.DrawStringAnchored(it.a, padX, y+it.h*0.55, 0, 0.5)
			drawChipStack(dc, it.lines, y, it.h)
		case kHead:
			dc.SetFontFace(faceChip)
			dc.SetColor(it.col)
			dc.DrawStringAnchored(it.a, padX, y+it.h*0.55, 0, 0.5)
		case kIP:
			dc.SetFontFace(faceIP)
			dc.SetColor(colIP)
			dc.DrawStringAnchored(it.a, padX, y+it.h*0.62, 0, 0.5)
		case kRow:
			base := y + it.h*0.62
			if it.a != "" {
				dc.SetFontFace(faceLabel)
				dc.SetColor(colLabel)
				dc.DrawStringAnchored(it.a, padX, base, 0, 0.5)
			}
			dc.SetFontFace(faceValue)
			dc.SetColor(colValue)
			dc.DrawStringAnchored(it.b, padX+lw, base, 0, 0.5)
		case kMiss:
			dc.SetFontFace(faceValue)
			dc.SetColor(colDim)
			dc.DrawStringAnchored(it.a, padX, y+it.h*0.55, 0, 0.5)
		case kRule:
			dc.SetColor(colRule)
			yy := y + it.h*0.5
			dc.DrawLine(padX, yy, float64(cardW)-padX, yy)
			dc.SetLineWidth(1)
			dc.Stroke()
		case kFoot:
			dc.SetFontFace(faceFoot)
			dc.SetColor(colFooter)
			dc.DrawStringAnchored(it.a, padX, y+it.h*0.45, 0, 0.5)
		}
		y += it.h
	}

	var buf bytes.Buffer
	buf.Grow(64 << 10)
	err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&buf, dc.Image())
	return buf.Bytes(), err
}

func stackChips(v4, v6 *Info) []string {
	var out []string
	if v4 != nil && v4.IP != "" {
		out = append(out, "IPv4")
	}
	if v6 != nil && v6.IP != "" {
		out = append(out, "IPv6")
	}
	return out
}

func drawChipStack(dc *gg.Context, labels []string, y, h float64) {
	if len(labels) == 0 {
		return
	}
	dc.SetFontFace(faceChip)
	gap := 8.0
	chipH := 32.0
	total := float64(len(labels))*chipH + float64(len(labels)-1)*gap
	top := y + (h-total)/2
	if top < y {
		top = y
	}
	for _, label := range labels {
		tw, _ := dc.MeasureString(label)
		cw := tw + 28
		x := float64(cardW) - padX - cw
		drawChip(dc, label, x, top, cw, chipH)
		top += chipH + gap
	}
}

func drawChip(dc *gg.Context, label string, x, y, w, h float64) {
	fill, border, text := chipColors(label)
	dc.DrawRoundedRectangle(x, y, w, h, h/2)
	dc.SetColor(fill)
	dc.FillPreserve()
	dc.SetColor(border)
	dc.SetLineWidth(1.8)
	dc.Stroke()
	dc.SetFontFace(faceChip)
	dc.SetColor(text)
	dc.DrawStringAnchored(label, x+w/2, y+h/2, 0.5, 0.5)
}

func chipColors(label string) (fill, border, text color.RGBA) {
	switch label {
	case "IPv4":
		return colChipV4, colAmber, color.RGBA{255, 236, 196, 255}
	case "IPv6":
		return colChipV6, colBlue, color.RGBA{214, 236, 255, 255}
	default:
		return color.RGBA{40, 48, 58, 255}, colBorder, colValue
	}
}

func wrapText(face font.Face, text string, maxW float64) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	scratch.SetFontFace(face)
	if w, _ := scratch.MeasureString(text); w <= maxW {
		return []string{text}
	}
	if strings.Contains(text, " ") {
		words := strings.Fields(text)
		var lines []string
		cur := ""
		for _, word := range words {
			next := word
			if cur != "" {
				next = cur + " " + word
			}
			if w, _ := scratch.MeasureString(next); w <= maxW {
				cur = next
				continue
			}
			if cur != "" {
				lines = append(lines, cur)
			}
			cur = word
		}
		if cur != "" {
			lines = append(lines, cur)
		}
		return lines
	}
	var lines []string
	runes := []rune(text)
	start := 0
	for start < len(runes) {
		end := start + 1
		last := start + 1
		for end <= len(runes) {
			w, _ := scratch.MeasureString(string(runes[start:end]))
			if w > maxW {
				break
			}
			last = end
			end++
		}
		if last == start {
			last = start + 1
		}
		lines = append(lines, string(runes[start:last]))
		start = last
	}
	return lines
}
