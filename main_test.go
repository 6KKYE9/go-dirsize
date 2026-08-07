package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirSizes(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	os.Mkdir(sub, 0755)
	os.WriteFile(filepath.Join(dir, "a.txt"), make([]byte, 100), 0644)
	os.WriteFile(filepath.Join(sub, "b.txt"), make([]byte, 250), 0644)

	sizes, total, err := dirSizes(dir)
	if err != nil {
		t.Fatal(err)
	}
	if total != 350 {
		t.Errorf("总计期望 350, 得到 %d", total)
	}
	if sizes[sub] != 250 {
		t.Errorf("sub 应占 250, 得到 %d", sizes[sub])
	}
}

func TestHumanSize(t *testing.T) {
	if humanSize(512) != "512 B" {
		t.Errorf("小尺寸不对: %s", humanSize(512))
	}
	if humanSize(2048) != "2.0 KiB" {
		t.Errorf("KiB 不对: %s", humanSize(2048))
	}
}
