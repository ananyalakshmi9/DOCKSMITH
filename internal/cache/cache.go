package cache

import (
	"crypto/sha256"
	"docksmith/internal/store"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

func file() string {
	return filepath.Join(store.GetDir("cache"), "index.json")
}

func Get(key string) string {
	data, err := os.ReadFile(file())
	if err != nil { return "" }
	var m map[string]string
	json.Unmarshal(data, &m)
	return m[key]
}

func Set(key, val string) {
	var m map[string]string
	data, err := os.ReadFile(file())
	if err == nil {
		json.Unmarshal(data, &m)
	}
	if m == nil {
		m = make(map[string]string)
	}
	m[key] = val
	d, _ := json.MarshalIndent(m, "", "  ")
	os.WriteFile(file(), d, 0644)
}

func CalcKey(prevDigest, instruction, workDir string, env map[string]string, copyHash string) string {
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var envStr string
	for _, k := range keys {
		envStr += fmt.Sprintf("%s=%s\n", k, env[k])
	}
	h := sha256.New()
	h.Write([]byte(prevDigest))
	h.Write([]byte(instruction))
	h.Write([]byte(workDir))
	h.Write([]byte(envStr))
	h.Write([]byte(copyHash))
	return fmt.Sprintf("sha256:%x", h.Sum(nil))
}
