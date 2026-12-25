package wmf

import (
	"bytes"
	"fmt"
	"os"
	"testing"
)

func TestNewWMF(t *testing.T) {
	// 26 字母颜色不对
	// 55 不对
	// 49\50 颜色不对
	for i := 1; i <= 99; i++ {
		f := fmt.Sprintf("tests/%d.wmf", i)
		fmt.Println(f)
		data, err := os.ReadFile(f)
		if err != nil {
			fmt.Println(f, err)
			continue
		}

		var buf bytes.Buffer
		var svg = NewSvg(&buf, WithMaxWidth(720), WithMaxHeight(720))

		wmf, err := NewWMF(data, WithDevice(svg))
		if err != nil {
			t.Error(err)
			continue
		}

		texts := wmf.Text()

		os.WriteFile(f+".svg", buf.Bytes(), 0777)
		fmt.Println(texts)
	}
}
