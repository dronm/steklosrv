package services

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dronm/steklomarket/internal/config"
	"github.com/dronm/steklomarket/internal/models"
)

func TestVehicleGroupPhotoBindingAndSlotValidation(t *testing.T) {
	for _, input := range []models.VehicleGroupPhotoActionRequest{
		{VehicleGroupID: 1, Slot: "certificate", BindingID: -1},
		{VehicleGroupID: 1, Slot: "packaging", BindingID: 2},
		{VehicleGroupID: 1, Slot: "other"},
	} {
		if err := validateVehicleGroupPhotoAction(input); err == nil {
			t.Fatalf("action %+v accepted without a valid slot and binding scope", input)
		}
	}
	if err := validateVehicleGroupPhotoAction(models.VehicleGroupPhotoActionRequest{
		VehicleGroupID: 1, Slot: "certificate", BindingID: 2,
	}); err != nil {
		t.Fatalf("valid certificate action rejected: %v", err)
	}
	if err := validateVehicleGroupPhotoAction(models.VehicleGroupPhotoActionRequest{
		VehicleGroupID: 1, Slot: "certificate",
	}); err != nil {
		t.Fatalf("group certificate fallback rejected: %v", err)
	}
}

func TestVehicleGroupPhotoCertificatePathConfinement(t *testing.T) {
	dir := t.TempDir()
	certDir := filepath.Join(dir, "certificates")
	if err := os.Mkdir(certDir, 0o700); err != nil {
		t.Fatal(err)
	}
	valid := filepath.Join(certDir, "valid.pdf")
	if err := os.WriteFile(valid, []byte("%PDF-1.4\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(dir, "outside.pdf")
	if err := os.WriteFile(outside, []byte("%PDF-1.4\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(certDir, "link.pdf")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	service := VehicleGroupPhotoService{AGCConfig: config.AGC{CertificateDir: certDir}}
	if resolved, err := service.safeCertificateFile(valid); err != nil || resolved != valid {
		t.Fatalf("valid certificate resolved as %q, error %v", resolved, err)
	}
	for _, name := range []string{outside, link, filepath.Join(certDir, "missing.pdf")} {
		if _, err := service.safeCertificateFile(name); err == nil {
			t.Fatalf("certificate path %q escaped validation", name)
		}
	}
	invalid := filepath.Join(certDir, "invalid.pdf")
	if err := os.WriteFile(invalid, []byte("not a PDF"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := service.safeCertificateFile(invalid); err == nil {
		t.Fatal("non-PDF certificate accepted")
	}
}

func TestVehicleGroupPhotoBankPathConfinement(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "media")
	if err := os.MkdirAll(filepath.Join(root, "assets"), 0o700); err != nil {
		t.Fatal(err)
	}
	valid := filepath.Join(root, "assets", "image.png")
	if err := os.WriteFile(valid, []byte("image"), 0o600); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(dir, "outside.png")
	if err := os.WriteFile(outside, []byte("image"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := safeVehiclePhotoFile(root, "assets/image.png"); err != nil {
		t.Fatalf("legitimate photo-bank path rejected: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "assets", "link.png")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"../outside.png", "assets/../../outside.png", "assets/link.png", outside} {
		if _, err := safeVehiclePhotoFile(root, name); err == nil {
			t.Fatalf("photo-bank path %q escaped media root", name)
		}
	}
}
