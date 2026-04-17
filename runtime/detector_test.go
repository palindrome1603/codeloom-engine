package runtime

import (
	"os"
	"path/filepath"
	"testing"
)

func setupTestDir(t *testing.T) (string, func()) {
	tmpDir, err := os.MkdirTemp("", "runtime-test-*")
	if err != nil {
		t.Fatal(err)
	}

	cleanup := func() {
		os.RemoveAll(tmpDir)
	}

	return tmpDir, cleanup
}

func createFile(t *testing.T, dir, filename string) {
	path := filepath.Join(dir, filename)
	if err := os.WriteFile(path, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestDetectNodeJS(t *testing.T) {
	dir, cleanup := setupTestDir(t)
	defer cleanup()

	createFile(t, dir, "package.json")
	
	detector := NewDetector(dir)
	runtime, err := detector.Detect()
	if err != nil {
		t.Fatalf("Detection failed: %v", err)
	}

	if runtime.Name != "nodejs" {
		t.Errorf("Expected nodejs, got %s", runtime.Name)
	}
	if runtime.PackageManager != "npm" {
		t.Errorf("Expected npm, got %s", runtime.PackageManager)
	}
}

func TestDetectNodeJSWithYarn(t *testing.T) {
	dir, cleanup := setupTestDir(t)
	defer cleanup()

	createFile(t, dir, "package.json")
	createFile(t, dir, "yarn.lock")
	
	detector := NewDetector(dir)
	runtime, err := detector.Detect()
	if err != nil {
		t.Fatal(err)
	}

	if runtime.PackageManager != "yarn" {
		t.Errorf("Expected yarn, got %s", runtime.PackageManager)
	}
}

func TestDetectPython(t *testing.T) {
	dir, cleanup := setupTestDir(t)
	defer cleanup()

	createFile(t, dir, "requirements.txt")
	
	detector := NewDetector(dir)
	runtime, err := detector.Detect()
	if err != nil {
		t.Fatal(err)
	}

	if runtime.Name != "python" {
		t.Errorf("Expected python, got %s", runtime.Name)
	}
	if runtime.PackageManager != "pip" {
		t.Errorf("Expected pip, got %s", runtime.PackageManager)
	}
}

func TestDetectGo(t *testing.T) {
	dir, cleanup := setupTestDir(t)
	defer cleanup()

	createFile(t, dir, "go.mod")
	
	detector := NewDetector(dir)
	runtime, err := detector.Detect()
	if err != nil {
		t.Fatal(err)
	}

	if runtime.Name != "go" {
		t.Errorf("Expected go, got %s", runtime.Name)
	}
}

func TestDetectRust(t *testing.T) {
	dir, cleanup := setupTestDir(t)
	defer cleanup()

	createFile(t, dir, "Cargo.toml")
	
	detector := NewDetector(dir)
	runtime, err := detector.Detect()
	if err != nil {
		t.Fatal(err)
	}

	if runtime.Name != "rust" {
		t.Errorf("Expected rust, got %s", runtime.Name)
	}
	if runtime.PackageManager != "cargo" {
		t.Errorf("Expected cargo, got %s", runtime.PackageManager)
	}
}

func TestDetectJavaMaven(t *testing.T) {
	dir, cleanup := setupTestDir(t)
	defer cleanup()

	createFile(t, dir, "pom.xml")
	
	detector := NewDetector(dir)
	runtime, err := detector.Detect()
	if err != nil {
		t.Fatal(err)
	}

	if runtime.Name != "java" {
		t.Errorf("Expected java, got %s", runtime.Name)
	}
	if runtime.PackageManager != "maven" {
		t.Errorf("Expected maven, got %s", runtime.PackageManager)
	}
}

func TestDetectNoRuntime(t *testing.T) {
	dir, cleanup := setupTestDir(t)
	defer cleanup()

	detector := NewDetector(dir)
	_, err := detector.Detect()
	if err == nil {
		t.Error("Expected error when no runtime detected")
	}
}
