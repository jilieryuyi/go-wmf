package wmf

import (
    "image"
    "image/color"
)

// RenderDevice is the small drawing contract required by WMF playback.
// Existing drawing engines (including penpilot/render.Device) can satisfy it
// without this module importing or depending on their package.
type RenderDevice interface {
    BeginPage(width, height, dpi float64)
    EndPage()
    Concat(a, b, c, d, e, f float64)
    SetFillRGB(r, g, b float64)
    SetStrokeRGB(r, g, b float64)
    SetLineWidth(w float64)
    SetLineCap(style int)
    SetLineJoin(style int)
    SetDash(dash []float64, phase float64)
    MoveTo(x, y float64)
    LineTo(x, y float64)
    CurveTo(x1, y1, x2, y2, x3, y3 float64)
    ClosePath()
    Rect(x, y, w, h float64)
    Stroke()
    Fill(evenOdd bool)
    FillStroke(evenOdd bool)
    EndPath()
    DrawImage(img image.Image, a, b, c, d, e, f float64)
    DrawText(s string, size float64, fill color.RGBA, a, b, c, d, e, f float64)
    Bytes(format string) ([]byte, error)
}

// StyledTextDevice is an optional extension for renderers with font styling.
type StyledTextDevice interface {
    DrawTextStyled(s string, size float64, fill color.RGBA, font string, bold, italic bool, a, b, c, d, e, f float64)
}
