package runtime

import (
	"fmt"
	"os"
	"path/filepath"
)

// Runtime represents a detected programming language runtime
type Runtime struct {
	Name           string
	Version        string
	PackageManager string
	PackageFiles   []string
	BuildCommand   string
	RunCommand     string
	TestCommand    string
}

// Detector detects project runtimes
type Detector struct {
	rootDir string
}

// NewDetector creates a new runtime detector
func NewDetector(rootDir string) *Detector {
	return &Detector{rootDir: rootDir}
}

// Detect detects the runtime for a project
func (d *Detector) Detect() (*Runtime, error) {
	// Check for Node.js
	if d.fileExists("package.json") {
		return d.detectNodeJS(), nil
	}

	// Check for Python
	if d.fileExists("requirements.txt") || d.fileExists("pyproject.toml") || d.fileExists("setup.py") {
		return d.detectPython(), nil
	}

	// Check for Go
	if d.fileExists("go.mod") {
		return d.detectGo(), nil
	}

	// Check for Rust
	if d.fileExists("Cargo.toml") {
		return d.detectRust(), nil
	}

	// Check for Java
	if d.fileExists("pom.xml") || d.fileExists("build.gradle") {
		return d.detectJava(), nil
	}

	// Check for Ruby
	if d.fileExists("Gemfile") {
		return d.detectRuby(), nil
	}

	return nil, fmt.Errorf("no supported runtime detected")
}

func (d *Detector) detectNodeJS() *Runtime {
	packageManager := "npm"
	
	if d.fileExists("yarn.lock") {
		packageManager = "yarn"
	} else if d.fileExists("pnpm-lock.yaml") {
		packageManager = "pnpm"
	} else if d.fileExists("bun.lockb") {
		packageManager = "bun"
	}

	return &Runtime{
		Name:           "nodejs",
		PackageManager: packageManager,
		PackageFiles:   []string{"package.json", "package-lock.json"},
		BuildCommand:   packageManager + " run build",
		RunCommand:     packageManager + " start",
		TestCommand:    packageManager + " test",
	}
}

func (d *Detector) detectPython() *Runtime {
	packageManager := "pip"
	packageFiles := []string{"requirements.txt"}

	if d.fileExists("pyproject.toml") {
		if d.fileExists("poetry.lock") {
			packageManager = "poetry"
			packageFiles = []string{"pyproject.toml", "poetry.lock"}
		} else {
			packageFiles = []string{"pyproject.toml"}
		}
	}

	return &Runtime{
		Name:           "python",
		PackageManager: packageManager,
		PackageFiles:   packageFiles,
		BuildCommand:   "",
		RunCommand:     "python",
		TestCommand:    "pytest",
	}
}

func (d *Detector) detectGo() *Runtime {
	return &Runtime{
		Name:           "go",
		PackageManager: "go mod",
		PackageFiles:   []string{"go.mod", "go.sum"},
		BuildCommand:   "go build",
		RunCommand:     "go run",
		TestCommand:    "go test ./...",
	}
}

func (d *Detector) detectRust() *Runtime {
	return &Runtime{
		Name:           "rust",
		PackageManager: "cargo",
		PackageFiles:   []string{"Cargo.toml", "Cargo.lock"},
		BuildCommand:   "cargo build",
		RunCommand:     "cargo run",
		TestCommand:    "cargo test",
	}
}

func (d *Detector) detectJava() *Runtime {
	packageManager := "maven"
	packageFiles := []string{"pom.xml"}
	buildCmd := "mvn package"
	testCmd := "mvn test"

	if d.fileExists("build.gradle") {
		packageManager = "gradle"
		packageFiles = []string{"build.gradle"}
		buildCmd = "gradle build"
		testCmd = "gradle test"
	}

	return &Runtime{
		Name:           "java",
		PackageManager: packageManager,
		PackageFiles:   packageFiles,
		BuildCommand:   buildCmd,
		RunCommand:     "java",
		TestCommand:    testCmd,
	}
}

func (d *Detector) detectRuby() *Runtime {
	return &Runtime{
		Name:           "ruby",
		PackageManager: "bundler",
		PackageFiles:   []string{"Gemfile", "Gemfile.lock"},
		BuildCommand:   "",
		RunCommand:     "ruby",
		TestCommand:    "rspec",
	}
}

func (d *Detector) fileExists(filename string) bool {
	path := filepath.Join(d.rootDir, filename)
	_, err := os.Stat(path)
	return err == nil
}
