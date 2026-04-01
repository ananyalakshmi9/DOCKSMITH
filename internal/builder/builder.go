package builder

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"docksmith/internal/cache"
	"docksmith/internal/parser"
	"docksmith/internal/runtime"
	"docksmith/internal/store"
)

func Execute(tag, contextDir string, noCache bool) error {
	insts, err := parser.Parse(filepath.Join(contextDir, "Docksmithfile"))
	if err != nil {
		return err
	}

	rootfs, err := os.MkdirTemp("", "docksmith-build-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(rootfs)

	var prevDigest string
	var workDir string
	envMap := make(map[string]string)
	cascadeMiss := noCache

	namePts := strings.Split(tag, ":")
	mName := namePts[0]
	mTag := "latest"
	if len(namePts) > 1 {
		mTag = namePts[1]
	}

	startT := time.Now()
	m := &store.ImageManifest{
		Name:    mName,
		Tag:     mTag,
		Created: startT.Format(time.RFC3339),
	}

	for i, inst := range insts {
		stepID := fmt.Sprintf("Step %d/%d", i+1, len(insts))
		fmt.Printf("%s : %s", stepID, inst.Raw)

		if inst.Op == "FROM" {
			baseImg, err := store.LoadManifest(inst.Args)
			if err != nil {
				return fmt.Errorf("\nbase image %s not found: %v", inst.Args, err)
			}
			for _, l := range baseImg.Layers {
				store.ExtractLayer(l.Digest, rootfs)
				m.Layers = append(m.Layers, l)
				prevDigest = l.Digest
			}
			if prevDigest == "" {
				prevDigest = baseImg.Digest
			}
			workDir = baseImg.Config.WorkingDir
			for _, e := range baseImg.Config.Env {
				pts := strings.SplitN(e, "=", 2)
				envMap[pts[0]] = pts[1]
			}
			fmt.Println()
			continue
		}

		stepStart := time.Now()
		cKey := cache.CalcKey(prevDigest, inst.Raw, workDir, envMap, copyHash(inst, contextDir))

		isLayerProducing := (inst.Op == "RUN" || inst.Op == "COPY")

		// Always apply non-layer state changes regardless of cache status
		switch inst.Op {
		case "WORKDIR":
			if filepath.IsAbs(inst.Args) {
				workDir = inst.Args
			} else {
				if workDir == "" { workDir = "/" }
				workDir = filepath.Join(workDir, inst.Args)
			}
			os.MkdirAll(filepath.Join(rootfs, workDir), 0755)
		case "ENV":
			pts := strings.SplitN(inst.Args, "=", 2)
			if len(pts) == 2 {
				envMap[pts[0]] = pts[1]
			}
		case "CMD":
			m.Config.Cmd = inst.JSONArgs
		}

		if !isLayerProducing {
			// Non-layer instructions: no cache status printed, just a plain newline
			fmt.Println()
			cache.Set(cKey, prevDigest)
			continue
		}

		// Layer-producing instructions (COPY, RUN): check cache and report
		var cachedDigest string
		if !cascadeMiss {
			cachedDigest = cache.Get(cKey)
			if cachedDigest == "" || !store.HasLayer(cachedDigest) {
				cascadeMiss = true
			}
		}

		if !cascadeMiss {
			fmt.Printf(" [CACHE HIT] %.2fs\n", time.Since(stepStart).Seconds())
			store.ExtractLayer(cachedDigest, rootfs)
			prevDigest = cachedDigest
			m.Layers = append(m.Layers, store.LayerEntry{
				Digest:    cachedDigest,
				Size:      store.LayerSize(cachedDigest),
				CreatedBy: inst.Raw,
			})
		} else {
			snap := snapshot(rootfs)
			switch inst.Op {
			case "COPY":
				pts := strings.SplitN(inst.Args, " ", 2)
				dest := pts[1]
				if !filepath.IsAbs(dest) {
					dest = filepath.Join(workDir, dest)
				}
				err := doCopy(contextDir, pts[0], filepath.Join(rootfs, dest))
				if err != nil { return fmt.Errorf("\n%v", err) }
			case "RUN":
				var finalEnv []string
				for k, v := range envMap { finalEnv = append(finalEnv, fmt.Sprintf("%s=%s", k, v)) }
				wd := workDir
				if wd == "" { wd = "/" }
				err = runtime.RunIsolated(rootfs, []string{"/bin/sh", "-c", inst.Args}, finalEnv, wd)
				if err != nil { return fmt.Errorf("\nRUN failed: %v", err) }
			}
			tarBytes := getDeltaTar(rootfs, snap)
			digest, _ := store.SaveLayer(tarBytes)
			cache.Set(cKey, digest)
			prevDigest = digest
			m.Layers = append(m.Layers, store.LayerEntry{
				Digest: digest, Size: int64(len(tarBytes)), CreatedBy: inst.Raw,
			})
			fmt.Printf(" [CACHE MISS] %.2fs\n", time.Since(stepStart).Seconds())
		}
	}

	m.Config.WorkingDir = workDir
	for k, v := range envMap {
		m.Config.Env = append(m.Config.Env, fmt.Sprintf("%s=%s", k, v))
	}
	sort.Strings(m.Config.Env)

	if !cascadeMiss {
		if old, err := store.LoadManifest(tag); err == nil {
			m.Created = old.Created
		}
	}

	store.SaveManifest(m)
	fmt.Printf("Successfully built %s %s:%s (%.2fs)\n", m.Digest[:15], mName, mTag, time.Since(startT).Seconds())
	return nil
}

func copyHash(inst parser.Instruction, ctxDir string) string {
	if inst.Op != "COPY" {
		return ""
	}
	pts := strings.SplitN(inst.Args, " ", 2)
	matches, _ := filepath.Glob(filepath.Join(ctxDir, pts[0]))
	var allFiles []string
	for _, m := range matches {
		filepath.Walk(m, func(p string, i os.FileInfo, err error) error {
			if err == nil && !i.IsDir() {
				rel, _ := filepath.Rel(ctxDir, p)
				allFiles = append(allFiles, filepath.ToSlash(rel))
			}
			return nil
		})
	}
	sort.Strings(allFiles)
	var concat string
	for _, rel := range allFiles {
		full := filepath.Join(ctxDir, rel)
		data, _ := os.ReadFile(full)
		concat += fmt.Sprintf("sha256:%x", sha256.Sum256(data))
	}
	return concat
}

func snapshot(dir string) map[string]int64 {
	snap := make(map[string]int64)
	filepath.Walk(dir, func(p string, i os.FileInfo, err error) error {
		if p != dir && err == nil {
			snap[p] = i.ModTime().UnixNano()
		}
		return nil
	})
	return snap
}

func doCopy(ctxDir, srcPattern, destFull string) error {
	matches, err := filepath.Glob(filepath.Join(ctxDir, srcPattern))
	if err != nil { return err }
	if len(matches) == 0 { return fmt.Errorf("COPY missing source files") }

	isDestDir := strings.HasSuffix(destFull, "/") || os.MkdirAll(destFull, 0755) == nil
	for _, m := range matches {
		info, err := os.Stat(m)
		if err != nil { continue }
		if info.IsDir() {
			dDest := destFull
			if !strings.HasSuffix(dDest, "/") && len(matches) == 1 {
				dDest = destFull
			} else {
				dDest = filepath.Join(destFull, filepath.Base(m))
			}
			filepath.Walk(m, func(p string, i os.FileInfo, err error) error {
				if err != nil { return nil }
				rel, _ := filepath.Rel(m, p)
				target := filepath.Join(dDest, rel)
				if i.IsDir() {
					os.MkdirAll(target, 0755)
				} else {
					cp(p, target, i.Mode())
				}
				return nil
			})
		} else {
			target := destFull
			if isDestDir {
				target = filepath.Join(destFull, filepath.Base(m))
			}
			cp(m, target, info.Mode())
		}
	}
	return nil
}

func cp(src, dest string, mode os.FileMode) {
	os.MkdirAll(filepath.Dir(dest), 0755)
	in, _ := os.Open(src)
	defer in.Close()
	out, _ := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	defer out.Close()
	io.Copy(out, in)
}

func getDeltaTar(dir string, snap map[string]int64) []byte {
	var changed []string
	filepath.Walk(dir, func(p string, i os.FileInfo, err error) error {
		if p == dir || err != nil { return nil }
		if prev, ok := snap[p]; !ok || i.ModTime().UnixNano() != prev {
			changed = append(changed, p)
		}
		return nil
	})

	var rels []string
	for _, p := range changed {
		rel, _ := filepath.Rel(dir, p)
		rels = append(rels, filepath.ToSlash(rel))
	}
	sort.Strings(rels)

	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, rel := range rels {
		full := filepath.Join(dir, rel)
		i, _ := os.Lstat(full)
		var lnk string
		if i.Mode()&os.ModeSymlink != 0 {
			lnk, _ = os.Readlink(full)
		}
		hdr, _ := tar.FileInfoHeader(i, lnk)
		hdr.Name = rel
		hdr.ModTime = time.Unix(0, 0)
		hdr.AccessTime = time.Unix(0, 0)
		hdr.ChangeTime = time.Unix(0, 0)
		hdr.Uid = 0
		hdr.Gid = 0
		hdr.Uname = ""
		hdr.Gname = ""
		tw.WriteHeader(hdr)
		if i.Mode().IsRegular() {
			f, _ := os.Open(full)
			io.Copy(tw, f)
			f.Close()
		}
	}
	tw.Close()
	return buf.Bytes()
}
