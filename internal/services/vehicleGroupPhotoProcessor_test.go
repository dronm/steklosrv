package services

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestComposeVehicleGroupCertificate(t *testing.T) {
	magickPath, err := exec.LookPath("convert")
	if err != nil {
		t.Skip("ImageMagick convert is unavailable")
	}
	if _, err := exec.LookPath("pdftoppm"); err != nil {
		t.Skip("Poppler pdftoppm is unavailable")
	}

	dir := t.TempDir()
	backgroundPath := filepath.Join(dir, "background.png")
	background, err := os.Create(backgroundPath)
	if err != nil {
		t.Fatal(err)
	}
	backgroundImage := image.NewRGBA(image.Rect(0, 0, 400, 600))
	for y := 0; y < 600; y++ {
		for x := 0; x < 400; x++ {
			backgroundImage.Set(x, y, color.RGBA{R: 220, G: 20, B: 20, A: 255})
		}
	}
	if err := png.Encode(background, backgroundImage); err != nil {
		background.Close()
		t.Fatal(err)
	}
	if err := background.Close(); err != nil {
		t.Fatal(err)
	}
	pdfPath := filepath.Join(dir, "certificate.pdf")
	if err := os.WriteFile(pdfPath, vehicleGroupTestPDF(), 0o600); err != nil {
		t.Fatal(err)
	}

	output, err := composeVehicleGroupCertificate(context.Background(), magickPath, backgroundPath, pdfPath)
	if err != nil {
		t.Fatalf("composeVehicleGroupCertificate: %v", err)
	}
	composed, err := png.Decode(bytes.NewReader(output))
	if err != nil {
		t.Fatalf("decode output PNG: %v", err)
	}
	if bounds := composed.Bounds(); bounds.Dx() != 1200 || bounds.Dy() != 1600 {
		t.Fatalf("composed image bounds = %v, want 1200x1600", bounds)
	}
	borderR, _, borderB, _ := composed.At(20, 20).RGBA()
	centerR, _, centerB, _ := composed.At(600, 800).RGBA()
	if borderR < 40000 || borderB > 10000 || centerB < 40000 || centerR > 10000 {
		t.Fatalf("background or certificate missing: edge red/blue=%d/%d, center red/blue=%d/%d", borderR, borderB, centerR, centerB)
	}
}

func TestComposeVehicleGroupCertificateRejectsNonPDF(t *testing.T) {
	dir := t.TempDir()
	background := filepath.Join(dir, "background.png")
	pdf := filepath.Join(dir, "certificate.pdf")
	if err := os.WriteFile(background, []byte("background"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pdf, []byte("not a PDF"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := composeVehicleGroupCertificate(context.Background(), "convert", background, pdf)
	if err == nil || !strings.Contains(err.Error(), "not a PDF") {
		t.Fatalf("error = %v, want invalid PDF rejection", err)
	}
}

func vehicleGroupTestPDF() []byte {
	// A single-page, self-contained PDF filled in blue. The valid xref table
	// makes this usable by Poppler without bringing a PDF library into tests.
	stream := "0 0 1 rg\n0 0 200 300 re f\n"
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 300] /Contents 4 0 R >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(stream), stream),
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := []int{0}
	for i, object := range objects {
		offsets = append(offsets, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, object)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, offset := range offsets[1:] {
		fmt.Fprintf(&b, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&b, "trailer\n<< /Root 1 0 R /Size %d >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), xref)
	return b.Bytes()
}
