package wmf

import (
	"bytes"
	"fmt"
	"io"

	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/transform"
)

func Int32ToHexColor(color ColorRef) string {
	blue := color.Blue & 0xFF
	green := color.Green & 0xFF
	red := color.Red & 0xFF
	return fmt.Sprintf("#%06X", (uint32(red)<<16)|(uint32(green)<<8)|uint32(blue))
}

func getCharset(charset uint8) string {
	switch charset {
	case 0:
		return "CP1252"
	case 2:
		return "CP1252"
	case 77:
		return "MacRoman"
	case 128:
		return "CP932"
	case 129:
		return "CP949"
	case 130:
		return "Johab"
	case 134:
		return "CP936"
	case 136:
		return "big5"
	case 161:
		return "CP1253"
	case 162:
		return "CP1254"
	case 163:
		return "CP1258"
	case 177:
		return "CP1255"
	case 178:
		return "CP1256"
	case 186:
		return "CP1257"
	case 204:
		return "CP1251"
	case 222:
		return "CP874"
	case 238:
		return "CP1250"
	case 255:
		return "CP1252"
	default:
		return "CP1252"
	}
}

func DecodeAnsi(s []byte) ([]byte, error) {
	I := bytes.NewReader(s)
	O := transform.NewReader(I, traditionalchinese.Big5.NewDecoder())
	d, e := io.ReadAll(O)
	if e != nil {
		return nil, e
	}
	return d, nil
}

func htmlEncode(s string) string {
	if s == "\"" {
		return "&quot;"
	}

	if s == "&" {
		return "&amp;"
	}

	if s == "<" {
		return "&lt;"
	}

	if s == ">" {
		return "&gt;"
	}

	return s
}
