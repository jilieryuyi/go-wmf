package wmf

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewWMFTestdata(t *testing.T) {
	for _, name := range []string{"2doorvan.wmf", "image1.wmf", "image4.wmf"} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("testdata", name))
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			doc, err := NewWMF(data)
			if err != nil {
				t.Fatalf("parse WMF: %v", err)
			}
			if doc == nil {
				t.Fatal("NewWMF returned a nil document")
			}
		})
	}
	runP1SafetySuite(t)
	runP2CoreSuite(t)
	runP3Suite(t)
	runP4Suite(t)
}

func TestNewWMFRejectsInvalidInput(t *testing.T) {
	if _, err := NewWMF([]byte("not a WMF file")); err == nil {
		t.Fatal("expected an error for invalid WMF data")
	}
}
