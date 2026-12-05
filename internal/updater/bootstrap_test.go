package updater

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func writeTestZip(t *testing.T, path string, files map[string]string) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create %s: %v", path, err)
	}
	defer file.Close()
	writer := zip.NewWriter(file)
	for name, body := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatalf("create entry %s: %v", name, err)
		}
		if _, err := entry.Write([]byte(body)); err != nil {
			t.Fatalf("write entry %s: %v", name, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
}

func TestExtractADBTools(t *testing.T) {
	root := t.TempDir()
	archive := filepath.Join(root, "platform-tools.zip")
	writeTestZip(t, archive, map[string]string{
		"platform-tools/adb.exe":          "adb",
		"platform-tools/AdbWinApi.dll":    "api",
		"platform-tools/AdbWinUsbApi.dll": "usb",
		"platform-tools/other.txt":        "ignored",
		"platform-tools/fastboot.exe":     "ignored",
	})

	target := filepath.Join(root, "adb")
	if err := extractADBTools(archive, target); err != nil {
		t.Fatalf("extractADBTools: %v", err)
	}
	for _, name := range []string{"adb.exe", "AdbWinApi.dll", "AdbWinUsbApi.dll"} {
		if _, err := os.Stat(filepath.Join(target, name)); err != nil {
			t.Fatalf("%s was not extracted: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(target, "fastboot.exe")); err == nil {
		t.Fatal("extractADBTools copied an unrelated tool")
	}
}

func TestExtractADBToolsRejectsIncompleteArchive(t *testing.T) {
	root := t.TempDir()
	archive := filepath.Join(root, "partial.zip")
	writeTestZip(t, archive, map[string]string{"platform-tools/adb.exe": "adb"})

	if err := extractADBTools(archive, filepath.Join(root, "adb")); err == nil {
		t.Fatal("expected an error for an archive without the helper DLLs")
	}
}

func TestVerifyPE(t *testing.T) {
	root := t.TempDir()
	good := filepath.Join(root, "good.dll")
	if err := os.WriteFile(good, []byte("MZpayload"), 0o644); err != nil {
		t.Fatalf("write good: %v", err)
	}
	if err := verifyPE(good); err != nil {
		t.Fatalf("verifyPE rejected a PE file: %v", err)
	}

	bad := filepath.Join(root, "bad.dll")
	if err := os.WriteFile(bad, []byte("<html>404</html>"), 0o644); err != nil {
		t.Fatalf("write bad: %v", err)
	}
	if err := verifyPE(bad); err == nil {
		t.Fatal("verifyPE accepted a non-PE file")
	}
}

func TestCoreInstalled(t *testing.T) {
	dir := t.TempDir()
	if coreInstalled(dir) {
		t.Fatal("an empty directory must not count as an installed core")
	}
	if err := os.WriteFile(filepath.Join(dir, "MaaCore.dll"), []byte("MZ"), 0o644); err != nil {
		t.Fatalf("write MaaCore.dll: %v", err)
	}
	if !coreInstalled(dir) {
		t.Fatal("MaaCore.dll should mark the core as installed")
	}
}
