package wmf

import (
	"bytes"
	"encoding/binary"
	"os"
	"strings"
	"testing"
)

// buildPlaceableWMF builds a minimal placeable WMF with given records.
func buildPlaceableWMF(records [][]byte) []byte {
	var body bytes.Buffer
	_ = binary.Write(&body, binary.LittleEndian, uint16(DISKMETAFILE))
	_ = binary.Write(&body, binary.LittleEndian, uint16(9))
	_ = binary.Write(&body, binary.LittleEndian, uint16(0x0300))
	sizeWords := uint32(9)
	for _, r := range records {
		sizeWords += uint32(len(r) / 2)
	}
	sizeWords++ // EOF
	_ = binary.Write(&body, binary.LittleEndian, uint16(sizeWords&0xffff))
	_ = binary.Write(&body, binary.LittleEndian, uint16(sizeWords>>16))
	_ = binary.Write(&body, binary.LittleEndian, uint16(16))
	_ = binary.Write(&body, binary.LittleEndian, uint32(100))
	_ = binary.Write(&body, binary.LittleEndian, uint16(0))

	for _, r := range records {
		body.Write(r)
	}
	_ = binary.Write(&body, binary.LittleEndian, uint32(3))
	_ = binary.Write(&body, binary.LittleEndian, uint16(META_EOF))

	var out bytes.Buffer
	_ = binary.Write(&out, binary.LittleEndian, uint32(0x9AC6CDD7))
	_ = binary.Write(&out, binary.LittleEndian, uint16(0))
	_ = binary.Write(&out, binary.LittleEndian, int16(0))
	_ = binary.Write(&out, binary.LittleEndian, int16(0))
	_ = binary.Write(&out, binary.LittleEndian, int16(200))
	_ = binary.Write(&out, binary.LittleEndian, int16(200))
	_ = binary.Write(&out, binary.LittleEndian, uint16(96))
	_ = binary.Write(&out, binary.LittleEndian, uint32(0))
	_ = binary.Write(&out, binary.LittleEndian, uint16(0))
	out.Write(body.Bytes())
	return out.Bytes()
}

func rec(fn uint16, params ...int16) []byte {
	var b bytes.Buffer
	words := uint32(3 + len(params))
	_ = binary.Write(&b, binary.LittleEndian, words)
	_ = binary.Write(&b, binary.LittleEndian, fn)
	for _, p := range params {
		_ = binary.Write(&b, binary.LittleEndian, p)
	}
	return b.Bytes()
}

func recU32(fn uint16, u32 uint32, params ...int16) []byte {
	var b bytes.Buffer
	words := uint32(3 + 2 + len(params))
	_ = binary.Write(&b, binary.LittleEndian, words)
	_ = binary.Write(&b, binary.LittleEndian, fn)
	_ = binary.Write(&b, binary.LittleEndian, u32)
	for _, p := range params {
		_ = binary.Write(&b, binary.LittleEndian, p)
	}
	return b.Bytes()
}

func TestSVGDrawingRecords(t *testing.T) {
	records := [][]byte{
		rec(META_SETWINDOWEXT, 200, 200),
		rec(META_SETWINDOWORG, 0, 0),
	}

	var pen bytes.Buffer
	_ = binary.Write(&pen, binary.LittleEndian, uint32(8))
	_ = binary.Write(&pen, binary.LittleEndian, uint16(META_CREATEPENINDIRECT))
	_ = binary.Write(&pen, binary.LittleEndian, uint16(PS_SOLID))
	_ = binary.Write(&pen, binary.LittleEndian, int16(1))
	_ = binary.Write(&pen, binary.LittleEndian, int16(0))
	_ = binary.Write(&pen, binary.LittleEndian, ColorRef{Red: 0, Green: 0, Blue: 0})
	records = append(records, pen.Bytes())

	var brush bytes.Buffer
	_ = binary.Write(&brush, binary.LittleEndian, uint32(7))
	_ = binary.Write(&brush, binary.LittleEndian, uint16(META_CREATEBRUSHINDIRECT))
	_ = binary.Write(&brush, binary.LittleEndian, uint16(BS_SOLID))
	_ = binary.Write(&brush, binary.LittleEndian, ColorRef{Red: 255, Green: 0, Blue: 0})
	_ = binary.Write(&brush, binary.LittleEndian, uint16(0))
	records = append(records, brush.Bytes())

	records = append(records,
		rec(META_SELECTOBJECT, 0),
		rec(META_SELECTOBJECT, 1),
		rec(META_RECTANGLE, 100, 100, 10, 10),
		rec(META_ROUNDRECT, 20, 20, 180, 180, 120, 120),
		rec(META_ARC, 50, 100, 10, 50, 80, 80, 20, 20),
		rec(META_PIE, 150, 180, 120, 150, 100, 100, 40, 40),
		rec(META_CHORD, 90, 70, 50, 40, 90, 90, 50, 50),
	)

	var pixel bytes.Buffer
	_ = binary.Write(&pixel, binary.LittleEndian, uint32(7))
	_ = binary.Write(&pixel, binary.LittleEndian, uint16(META_SETPIXEL))
	_ = binary.Write(&pixel, binary.LittleEndian, ColorRef{Red: 0, Green: 255, Blue: 0})
	_ = binary.Write(&pixel, binary.LittleEndian, int16(5))
	_ = binary.Write(&pixel, binary.LittleEndian, int16(5))
	records = append(records, pixel.Bytes())

	records = append(records, recU32(META_PATBLT, ropPATCOPY, 30, 30, 5, 5))

	var textout bytes.Buffer
	msg := []byte("Hi")
	padded := len(msg)
	if padded%2 != 0 {
		padded++
	}
	_ = binary.Write(&textout, binary.LittleEndian, uint32(3+1+uint32(padded/2)+1+1))
	_ = binary.Write(&textout, binary.LittleEndian, uint16(META_TEXTOUT))
	_ = binary.Write(&textout, binary.LittleEndian, int16(len(msg)))
	textout.Write(msg)
	if len(msg)%2 != 0 {
		textout.WriteByte(0)
	}
	_ = binary.Write(&textout, binary.LittleEndian, int16(60))
	_ = binary.Write(&textout, binary.LittleEndian, int16(60))
	records = append(records, textout.Bytes())

	data := buildPlaceableWMF(records)

	svg, err := RenderToSVG(data, 400, 400)
	if err != nil {
		t.Fatalf("RenderToSVG: %v", err)
	}
	out := string(svg)
	for _, want := range []string{"<svg", "<path ", "<text "} {
		if !strings.Contains(out, want) {
			t.Errorf("SVG missing %q; got:\n%s", want, out)
		}
	}
	if strings.Contains(out, "setrgbcolor") {
		t.Error("SVG still contains PostScript hatch leftovers")
	}

	// NewSvg writer API still works via render backend.
	var buf bytes.Buffer
	dev := NewSvg(&buf, WithMaxWidth(400), WithMaxHeight(400))
	if _, err := NewWMF(data, WithDevice(dev)); err != nil {
		t.Fatalf("NewSvg path: %v", err)
	}
	if !strings.Contains(buf.String(), "<svg") {
		t.Fatalf("NewSvg wrote no svg")
	}
}

func TestPluginsWMFToSVG(t *testing.T) {
	files := []string{
		"testdata/image1.wmf",
		"testdata/image4.wmf",
		"testdata/2doorvan.wmf",
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Logf("skip %s: %v", f, err)
			continue
		}
		svg, err := RenderToSVG(data, 720, 720)
		if err != nil {
			t.Errorf("%s: %v", f, err)
			continue
		}
		if !strings.Contains(string(svg), "<svg") {
			t.Errorf("%s: no svg root", f)
		}
	}
}
