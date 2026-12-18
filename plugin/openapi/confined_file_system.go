package openapi

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/pb33f/libopenapi/index"
	"gopkg.in/yaml.v3"
)

// confinedFileSystem provides on-demand access to files beneath a canonical
// root directory. It implements index.RolodexFS without preloading files.
type confinedFileSystem struct {
	root string
}

func newConfinedFileSystem(root string) (*confinedFileSystem, error) {
	if root == "" {
		return nil, fmt.Errorf("file reference root is empty")
	}

	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("cannot resolve file reference root: %w", err)
	}
	canonicalRoot, err := filepath.EvalSymlinks(absoluteRoot)
	if err != nil {
		return nil, fmt.Errorf("cannot resolve file reference root: %w", err)
	}
	info, err := os.Stat(canonicalRoot)
	if err != nil {
		return nil, fmt.Errorf("cannot stat file reference root: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("file reference root is not a directory: %s", root)
	}

	return &confinedFileSystem{root: canonicalRoot}, nil
}

// GetFiles returns no preloaded files so references are read only on demand.
func (f *confinedFileSystem) GetFiles() map[string]index.RolodexFile {
	return map[string]index.RolodexFile{}
}

// Open opens a file after checking its lexical and canonical paths.
func (f *confinedFileSystem) Open(name string) (fs.File, error) {
	canonicalPath, err := f.canonicalPath(name)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(canonicalPath)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return os.Open(canonicalPath)
	}

	contents, err := os.ReadFile(canonicalPath)
	if err != nil {
		return nil, err
	}
	if err := f.validateDocument(contents, canonicalPath); err != nil {
		return nil, err
	}
	return &confinedFile{
		Reader: bytes.NewReader(contents),
		info:   info,
	}, nil
}

// Stat returns file metadata without reading the file contents.
func (f *confinedFileSystem) Stat(name string) (fs.FileInfo, error) {
	canonicalPath, err := f.canonicalPath(name)
	if err != nil {
		return nil, err
	}
	return os.Stat(canonicalPath)
}

func (f *confinedFileSystem) canonicalPath(name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("file reference path is empty")
	}
	if isAbsoluteFilePath(name) {
		return "", fmt.Errorf("absolute file reference is not allowed: %s", name)
	}

	cleanedPath := filepath.Clean(filepath.FromSlash(name))
	if cleanedPath == ".." || strings.HasPrefix(cleanedPath, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("file reference escapes the approved root: %s", name)
	}
	candidatePath := filepath.Join(f.root, cleanedPath)
	if !pathWithinRoot(f.root, candidatePath) {
		return "", fmt.Errorf("file reference escapes the approved root: %s", name)
	}

	canonicalPath, err := filepath.EvalSymlinks(candidatePath)
	if err != nil {
		return "", fmt.Errorf("cannot resolve file reference %s: %w", name, err)
	}
	if !pathWithinRoot(f.root, canonicalPath) {
		return "", fmt.Errorf("file reference escapes the approved root: %s", name)
	}
	return canonicalPath, nil
}

// validateDocument rejects local references that are absolute or resolve
// outside the approved root. YAML parsing also covers JSON documents.
func (f *confinedFileSystem) validateDocument(contents []byte, documentPath string) error {
	var document yaml.Node
	if err := yaml.Unmarshal(contents, &document); err != nil {
		return fmt.Errorf("cannot parse referenced document %s: %w", documentPath, err)
	}
	return f.validateReferencesInNode(&document, documentPath)
}

func (f *confinedFileSystem) validateReferencesInNode(node *yaml.Node, documentPath string) error {
	if node.Kind == yaml.MappingNode {
		for childIndex := 0; childIndex+1 < len(node.Content); childIndex += 2 {
			key := node.Content[childIndex]
			value := node.Content[childIndex+1]
			if key.Value == "$ref" && value.Kind == yaml.ScalarNode {
				if err := f.validateReference(value.Value, documentPath); err != nil {
					return err
				}
			}
		}
	}

	for _, child := range node.Content {
		if err := f.validateReferencesInNode(child, documentPath); err != nil {
			return err
		}
	}
	return nil
}

func (f *confinedFileSystem) validateReference(reference string, documentPath string) error {
	reference = strings.TrimSpace(reference)
	if reference == "" || strings.HasPrefix(reference, "#") || isURL(reference) {
		return nil
	}

	referencePath := strings.SplitN(reference, "#", 2)[0]
	if referencePath == "" {
		return nil
	}
	if isAbsoluteFilePath(referencePath) || strings.HasPrefix(strings.ToLower(referencePath), "file:") {
		return fmt.Errorf("absolute file reference is not allowed: %s", referencePath)
	}

	if !filepath.IsAbs(documentPath) {
		documentPath = filepath.Join(f.root, documentPath)
	}
	canonicalDocumentDir, err := filepath.EvalSymlinks(filepath.Dir(documentPath))
	if err != nil {
		return fmt.Errorf("cannot resolve referencing document directory: %w", err)
	}
	if !pathWithinRoot(f.root, canonicalDocumentDir) {
		return fmt.Errorf("referencing document escapes the approved root: %s", documentPath)
	}
	candidatePath := filepath.Join(canonicalDocumentDir, filepath.FromSlash(referencePath))
	if !pathWithinRoot(f.root, candidatePath) {
		return fmt.Errorf("file reference escapes the approved root: %s", referencePath)
	}
	canonicalPath, err := filepath.EvalSymlinks(candidatePath)
	if err != nil {
		return fmt.Errorf("cannot resolve file reference %s: %w", referencePath, err)
	}
	if !pathWithinRoot(f.root, canonicalPath) {
		return fmt.Errorf("file reference escapes the approved root: %s", referencePath)
	}
	return nil
}

func isAbsoluteFilePath(name string) bool {
	if filepath.IsAbs(filepath.FromSlash(name)) || filepath.VolumeName(name) != "" {
		return true
	}
	if strings.HasPrefix(name, "/") || strings.HasPrefix(name, `\`) {
		return true
	}
	// Reject Windows drive paths on every platform, including drive-relative
	// paths which filepath.IsAbs does not classify as absolute on Unix.
	return len(name) >= 2 && name[1] == ':'
}

func pathWithinRoot(root string, candidate string) bool {
	relativePath, err := filepath.Rel(root, candidate)
	if err != nil {
		return false
	}
	return relativePath != ".." && !strings.HasPrefix(relativePath, ".."+string(os.PathSeparator))
}

type confinedFile struct {
	*bytes.Reader
	info fs.FileInfo
}

func (f *confinedFile) Close() error {
	return nil
}

func (f *confinedFile) Stat() (fs.FileInfo, error) {
	return f.info, nil
}
