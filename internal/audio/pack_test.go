package audio

import (
	"os"
	"path/filepath"
	"testing"
)

func writePackFile(t *testing.T, root, pack, folder, name string) {
	t.Helper()
	dir := filepath.Join(root, pack, folder)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("testdata/open-hat.wav")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanPacksCountsWithoutDecoding(t *testing.T) {
	root := t.TempDir()
	writePackFile(t, root, "boombap", "kicks", "k1.wav")
	writePackFile(t, root, "boombap", "kicks", "k2.wav")
	writePackFile(t, root, "boombap", "snares", "s1.wav")
	writePackFile(t, root, "lofi", "kicks", "k1.wav")
	// Empty pack and stray files are ignored.
	if err := os.MkdirAll(filepath.Join(root, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "notes.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	packs, err := ScanPacks(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(packs) != 2 || packs[0].Name != "boombap" || packs[1].Name != "lofi" {
		t.Fatalf("packs = %+v", packs)
	}
	if packs[0].Folders != 2 || packs[0].Samples != 3 {
		t.Errorf("boombap = %+v, want 2 folders / 3 samples", packs[0])
	}
}

func TestNewLibraryForPackLoadsOnlyThatPack(t *testing.T) {
	root := t.TempDir()
	writePackFile(t, root, "boombap", "kicks", "k1.wav")
	writePackFile(t, root, "lofi", "kicks", "k1.wav")

	lib, err := NewLibraryForPack(root, "lofi", 44100)
	if err != nil {
		t.Fatal(err)
	}
	if banks := lib.Banks(); len(banks) != 1 || banks[0] != "lofi" {
		t.Fatalf("banks = %v, want [lofi]", banks)
	}
	if lib.Buffer("boombap", "kicks", 0) != nil {
		t.Error("unselected pack should not be loaded")
	}
}
