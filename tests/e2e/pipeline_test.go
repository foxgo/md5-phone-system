package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGeneratorAndSorterPipeline(t *testing.T) {
	root := "/Users/johnny/github/md5-phone-system"
	workDir := filepath.Join(t.TempDir(), "work")
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		t.Fatal(err)
	}
	rawPath := filepath.Join(workDir, "raw.bin")
	sortedPath := filepath.Join(workDir, "sorted.bin")
	chunkDir := filepath.Join(workDir, "chunks")

	cmd := exec.Command("go", "run", "./cmd/generator", "-start-phone", "13800000000", "-count", "20", "-output", rawPath, "-batch-size", "5")
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("generator failed: %v\n%s", err, output)
	}

	cmd = exec.Command("go", "run", "./cmd/sorter", "-input", rawPath, "-temp-dir", chunkDir, "-output", sortedPath, "-records-per-chunk", "4")
	cmd.Dir = root
	output, err = cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("sorter failed: %v\n%s", err, output)
	}

	info, err := os.Stat(sortedPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() != int64(20*24) {
		t.Fatalf("unexpected sorted size: %d", info.Size())
	}
}
