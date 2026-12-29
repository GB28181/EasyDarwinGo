package record

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/GB28181/EasyDarwin/models"
)

func TestBlockPool(t *testing.T) {
	// NewBlock allocates
	b := NewBlock()
	if b == nil {
		t.Fatal("NewBlock returned nil")
	}
	if b.Data == nil {
		t.Fatal("NewBlock Data is nil")
	}
	if len(b.Data) != BlockSize() {
		t.Errorf("Data size: got %d, want %d", len(b.Data), BlockSize())
	}

	// RecycleBlock returns to pool
	RecycleBlock(b)

	// NewBlock reuses pooled block
	b2 := NewBlock()
	if b2 != b {
		t.Error("expected pooled block reuse")
	}
}

func TestAssignBlockButData(t *testing.T) {
	src := &models.Block{
		ID:        42,
		StartTime: 1000,
		EndTime:   2000,
	}
	dst := NewBlock()
	dataBefore := dst.Data

	AssignBlockButData(dst, src)

	if dst.ID != 42 {
		t.Errorf("ID: got %d, want 42", dst.ID)
	}
	if dst.StartTime != 1000 {
		t.Errorf("StartTime: got %d", dst.StartTime)
	}
	// Data should be preserved (not overwritten by src's nil Data)
	if &dst.Data[0] != &dataBefore[0] {
		t.Error("Data should be preserved, not replaced")
	}
}

func TestDiskUsage(t *testing.T) {
	// Test on temp directory (should always exist)
	tmpDir := os.TempDir()
	stat, err := DiskUsage(tmpDir)
	if err != nil {
		t.Fatalf("DiskUsage(%s): %v", tmpDir, err)
	}
	if stat.All == 0 {
		t.Error("All should be > 0")
	}
	if stat.Free > stat.All {
		t.Error("Free should be <= All")
	}
	if stat.Used > stat.All {
		t.Error("Used should be <= All")
	}
}

func TestHasSpace(t *testing.T) {
	// Set a low threshold — should pass
	oldMin := minFreeBytes
	SetMinFreeBytes(1)
	defer SetMinFreeBytes(oldMin)

	// Set storage path to temp dir
	config.Record.StoragePath = []string{os.TempDir()}

	if !HasSpace() {
		t.Error("HasSpace should return true with low threshold")
	}

	// Set a very high threshold — should fail
	SetMinFreeBytes(^uint64(0))
	if HasSpace() {
		t.Error("HasSpace should return false with impossible threshold")
	}
}

func TestCleanExpired(t *testing.T) {
	// Create a temp directory with old and new files
	tmpDir, err := os.MkdirTemp("", "record-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create an old file (modify time to past)
	oldFile := filepath.Join(tmpDir, "old-block")
	if err := os.WriteFile(oldFile, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	oldTime := time.Now().Add(-48 * time.Hour)
	os.Chtimes(oldFile, oldTime, oldTime)

	// Create a new file
	newFile := filepath.Join(tmpDir, "new-block")
	if err := os.WriteFile(newFile, []byte("new"), 0644); err != nil {
		t.Fatal(err)
	}

	// Cleanup files older than 24h
	cutoff := time.Now().Add(-24 * time.Hour).Unix()
	cleanExpired(tmpDir, cutoff)

	// Old file should be deleted
	if _, err := os.Stat(oldFile); !os.IsNotExist(err) {
		t.Error("old file should be deleted")
	}
	// New file should remain
	if _, err := os.Stat(newFile); err != nil {
		t.Error("new file should remain")
	}
}
