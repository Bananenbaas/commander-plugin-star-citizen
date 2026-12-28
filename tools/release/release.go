package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	pluginID     = "star-citizen"
	minCommander = "v0.3.0-beta.3"

	programFile = "sc-plugin.exe"
	infoFile    = "plugin-release.json"
	sumsFile    = "SHA256SUMS.txt"
)

var versionForm = regexp.MustCompile(`\Av(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-(alpha|beta|rc)\.[1-9][0-9]*)?\z`)

type releaseInfo struct {
	ID           string `json:"id"`
	Version      string `json:"version"`
	MinCommander string `json:"min_commander"`
	Zip          string `json:"zip"`
}

type file struct {
	name    string
	content []byte
}

func makeRelease(version, from, to string) error {
	if !versionForm.MatchString(version) {
		return fmt.Errorf("%q is not a version such as v0.1.0 or v0.1.0-beta.1", version)
	}
	if err := checkBuilt(from); err != nil {
		return err
	}
	if err := requireEmpty(to); err != nil {
		return err
	}
	info, err := infoOf(version)
	if err != nil {
		return err
	}
	if built, err := os.ReadFile(filepath.Join(from, infoFile)); err != nil {
		return err
	} else if !bytes.Equal(built, info) {
		return fmt.Errorf("%s in the built folder isn't the one of %s", infoFile, version)
	}
	zipped, err := zipFolder(from)
	if err != nil {
		return err
	}
	files := []file{{zipNameOf(version), zipped}, {infoFile, info}}
	files = append(files, file{sumsFile, sumsOf(files)})
	if err := os.MkdirAll(to, 0o755); err != nil {
		return err
	}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(to, f.name), f.content, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func zipNameOf(version string) string {
	return pluginID + "-" + strings.TrimPrefix(version, "v") + ".zip"
}

func infoOf(version string) ([]byte, error) {
	info, err := json.MarshalIndent(releaseInfo{pluginID, version, minCommander, zipNameOf(version)}, "", "  ")
	return append(info, '\n'), err
}

func checkBuilt(folder string) error {
	if filepath.Base(folder) != pluginID {
		return fmt.Errorf("the built folder has to be named %s", pluginID)
	}
	for _, needed := range []string{"plugin.toml", programFile, infoFile} {
		if info, err := os.Lstat(filepath.Join(folder, needed)); err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("the built folder holds no %s", needed)
		}
	}
	inData, err := os.ReadDir(filepath.Join(folder, "data"))
	if err != nil {
		return err
	}
	if len(inData) > 0 {
		return errors.New("the data folder isn't empty: it is for the user's own files")
	}
	return nil
}

func requireEmpty(folder string) error {
	found, err := os.ReadDir(folder)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if len(found) > 0 {
		return fmt.Errorf("%s isn't empty", folder)
	}
	return nil
}

func zipFolder(folder string) ([]byte, error) {
	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	built := os.DirFS(folder)
	err := fs.WalkDir(built, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		return addToZip(archive, built, path, entry)
	})
	if err != nil {
		return nil, err
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func addToZip(archive *zip.Writer, built fs.FS, path string, entry fs.DirEntry) error {
	if !entry.IsDir() && !entry.Type().IsRegular() {
		return fmt.Errorf("%s is not a file or a folder", path)
	}
	info, err := entry.Info()
	if err != nil {
		return err
	}
	header := &zip.FileHeader{Name: pluginID + "/", Modified: info.ModTime().UTC()}
	if path != "." {
		header.Name += path
	}
	if entry.IsDir() {
		header.Name = strings.TrimSuffix(header.Name, "/") + "/"
		_, err := archive.CreateHeader(header)
		return err
	}
	header.Method = zip.Deflate
	to, err := archive.CreateHeader(header)
	if err != nil {
		return err
	}
	content, err := built.Open(path)
	if err != nil {
		return err
	}
	defer content.Close()
	_, err = io.Copy(to, content)
	return err
}

func sumsOf(files []file) []byte {
	var sums bytes.Buffer
	for _, f := range files {
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(f.content), f.name)
	}
	return sums.Bytes()
}
