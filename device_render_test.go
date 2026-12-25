package wmf

import (
    "bytes"
    "os"
    "strings"
    "testing"
)

func TestRenderToSVGTestdata(t *testing.T) {
    data, err := os.ReadFile("testdata/image1.wmf")
    if err != nil { t.Fatalf("read fixture: %v", err) }
    svg, err := RenderToSVG(data, 640, 480)
    if err != nil { t.Fatalf("RenderToSVG: %v", err) }
    if !bytes.HasPrefix(svg, []byte("<svg ")) { t.Fatalf("output is not SVG: %.80s", svg) }
    if !bytes.Contains(svg, []byte("</svg>")) { t.Fatal("SVG output is not closed") }
}

func TestSVGDeviceWritesVectorPaths(t *testing.T) {
    d := NewSVGDeviceNoBackdrop()
    d.BeginPage(100, 80, 72)
    d.MoveTo(1, 2)
    d.LineTo(30, 40)
    d.Stroke()
    d.EndPage()
    got, err := d.Bytes("svg")
    if err != nil { t.Fatal(err) }
    if !strings.Contains(string(got), "<path") { t.Fatalf("expected vector path, got %s", got) }
}
