package store

import (
	"archive/tar"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type ImageManifest struct {
	Name    string       `json:"name"`
	Tag     string       `json:"tag"`
	Digest  string       `json:"digest"`
	Created string       `json:"created"`
	Config  Config       `json:"config"`
	Layers  []LayerEntry `json:"layers"`
}

type Config struct {
	Env        []string `json:"Env"`
	Cmd        []string `json:"Cmd"`
	WorkingDir string   `json:"WorkingDir"`
}

type LayerEntry struct {
	Digest    string `json:"digest"`
	Size      int64  `json:"size"`
	CreatedBy string `json:"createdBy"`
}

func GetDir(sub string) string {
	home, _ := os.UserHomeDir()
	d := filepath.Join(home, ".docksmith", sub)
	os.MkdirAll(d, 0755)
	return d
}

func LoadManifest(nameTag string) (*ImageManifest, error) {
	if !strings.Contains(nameTag, ":") {
		nameTag += ":latest"
	}
	nameTagStr := strings.ReplaceAll(nameTag, ":", "_")
	path := filepath.Join(GetDir("images"), nameTagStr+".json")

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m ImageManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

func SaveManifest(m *ImageManifest) error {
	m.Digest = ""
	data, _ := json.Marshal(m)
	m.Digest = fmt.Sprintf("sha256:%x", sha256.Sum256(data))

	dataFinal, _ := json.MarshalIndent(m, "", "  ")
	filename := fmt.Sprintf("%s_%s.json", m.Name, m.Tag)
	return os.WriteFile(filepath.Join(GetDir("images"), filename), dataFinal, 0644)
}

func ListImages() ([]ImageManifest, error) {
	dir := GetDir("images")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var res []ImageManifest
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".json") && e.Name() != "index.json" {
			data, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err == nil {
				var m ImageManifest
				json.Unmarshal(data, &m)
				res = append(res, m)
			}
		}
	}
	return res, nil
}

func DeleteManifest(nameTag string) error {
	if !strings.Contains(nameTag, ":") {
		nameTag += ":latest"
	}
	nameTagStr := strings.ReplaceAll(nameTag, ":", "_")
	return os.Remove(filepath.Join(GetDir("images"), nameTagStr+".json"))
}

func SaveLayer(tarBytes []byte) (string, error) {
	digest := fmt.Sprintf("sha256:%x", sha256.Sum256(tarBytes))
	path := filepath.Join(GetDir("layers"), digest+".tar")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		err = os.WriteFile(path, tarBytes, 0644)
		if err != nil {
			return "", err
		}
	}
	return digest, nil
}

func ExtractLayer(digest, destdir string) error {
	path := filepath.Join(GetDir("layers"), digest+".tar")
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	tr := tar.NewReader(f)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		target := filepath.Join(destdir, hdr.Name)
		switch hdr.Typeflag {
		case tar.TypeDir:
			os.MkdirAll(target, 0755)
		case tar.TypeReg:
			os.MkdirAll(filepath.Dir(target), 0755)
			outFile, err := os.OpenFile(target, os.O_CREATE|os.O_RDWR|os.O_TRUNC, os.FileMode(hdr.Mode))
			if err != nil {
				return err
			}
			io.Copy(outFile, tr)
			outFile.Close()
		case tar.TypeSymlink:
			os.MkdirAll(filepath.Dir(target), 0755)
			os.Symlink(hdr.Linkname, target)
		}
	}
	return nil
}

func DeleteLayer(digest string) {
	os.Remove(filepath.Join(GetDir("layers"), digest+".tar"))
}

func HasLayer(digest string) bool {
	_, err := os.Stat(filepath.Join(GetDir("layers"), digest+".tar"))
	return err == nil
}

func LayerSize(digest string) int64 {
	i, _ := os.Stat(filepath.Join(GetDir("layers"), digest+".tar"))
	if i != nil {
		return i.Size()
	}
	return 0
}
