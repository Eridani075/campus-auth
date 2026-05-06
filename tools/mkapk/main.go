package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
)

// mkapk creates a valid APK v2 unsigned package.
//
// APK v2 format: 3 concatenated gzip streams:
//  1. empty signature (unsigned)
//  2. control tar segment (no null tail, with datahash in .PKGINFO)
//  3. data tarball (with null tail)

func main() {
	output := flag.String("o", "", "output .apk path")
	dataDir := flag.String("C", "", "data files directory")
	flag.Parse()

	if *output == "" || *dataDir == "" || flag.NArg() == 0 {
		fmt.Fprintf(os.Stderr, "Usage: mkapk -o out.apk -C data_dir .PKGINFO .post-install ...\n")
		os.Exit(1)
	}

	if err := buildAPK(*output, *dataDir, flag.Args()); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("APK created:", *output)
}

func buildAPK(output, dataDir string, controlFiles []string) error {
	// Step 1: Build data tar in memory
	dataTar, err := buildDataTar(dataDir)
	if err != nil {
		return fmt.Errorf("data: %w", err)
	}

	// Step 2: Compress data tar (system gzip) — needed for datahash
	dataCompressed, err := gzipCompress(dataTar)
	if err != nil {
		return fmt.Errorf("compress data: %w", err)
	}

	// Step 3: datahash = SHA256 of the COMPRESSED data section
	dataHash := fmt.Sprintf("%x", sha256.Sum256(dataCompressed))

	// Step 4: Inject datahash into .PKGINFO and build control tar
	ctrlRaw, err := buildControlTar(dataHash, controlFiles)
	if err != nil {
		return fmt.Errorf("control: %w", err)
	}

	// Step 5: Write the APK file
	f, err := os.Create(output)
	if err != nil {
		return fmt.Errorf("create output: %w", err)
	}
	defer f.Close()

	// Stream 1: empty signature gzip (Go gzip, OS=0xff)
	gzEmpty := gzip.NewWriter(f)
	gzEmpty.Close()

	// Stream 2: control tar.gz (system gzip)
	if err := writeSystemGzip(f, ctrlRaw); err != nil {
		return fmt.Errorf("write control: %w", err)
	}

	// Stream 3: data tar.gz (pre-compressed)
	if _, err := f.Write(dataCompressed); err != nil {
		return fmt.Errorf("write data: %w", err)
	}

	return nil
}

// gzipCompress compresses data with system gzip and returns the compressed bytes.
func gzipCompress(data []byte) ([]byte, error) {
	cmd := exec.Command("gzip", "-cn")
	cmd.Stdin = bytes.NewReader(data)
	cmd.Stderr = os.Stderr
	return cmd.Output()
}

// writeSystemGzip compresses data with the system gzip command and appends to w.
func writeSystemGzip(w io.Writer, data []byte) error {
	compressed, err := gzipCompress(data)
	if err != nil {
		return err
	}
	_, err = w.Write(compressed)
	return err
}

// buildDataTar creates the data section tar (uncompressed).
// Regular files get a PAX header with APK-TOOLS.checksum.SHA1 for per-file integrity.
func buildDataTar(dataDir string) ([]byte, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)

	err := filepath.WalkDir(dataDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(dataDir, path)
		if err != nil {
			return fmt.Errorf("rel %s: %w", path, err)
		}
		if relPath == "." {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return fmt.Errorf("info %s: %w", path, err)
		}

		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return fmt.Errorf("tar header %s: %w", path, err)
		}
		hdr.Name = relPath

		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err != nil {
				return fmt.Errorf("readlink %s: %w", path, err)
			}
			hdr.Linkname = target
			hdr.Typeflag = tar.TypeSymlink
			hdr.Size = 0
		}

		// Pre-read regular file content and add per-file checksum
		var fileData []byte
		if info.Mode().IsRegular() {
			fileData, err = os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("read %s: %w", path, err)
			}
			// apk-tools currently only parses APK-TOOLS.checksum.SHA1
			fileSum := sha1.Sum(fileData)
			if hdr.PAXRecords == nil {
				hdr.PAXRecords = make(map[string]string)
			}
			hdr.PAXRecords["APK-TOOLS.checksum.SHA1"] = hex.EncodeToString(fileSum[:])
		}

		if err := tw.WriteHeader(hdr); err != nil {
			return fmt.Errorf("tar write header %s: %w", path, err)
		}

		if len(fileData) > 0 {
			if _, err := tw.Write(fileData); err != nil {
				return fmt.Errorf("write %s: %w", path, err)
			}
		}

		return nil
	})

	if err != nil {
		tw.Close()
		return nil, err
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// buildControlTar creates the control section tar (uncompressed, without trailing null blocks).
// It injects a "datahash" line into .PKGINFO.
func buildControlTar(dataHash string, controlFiles []string) ([]byte, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)

	for _, filePath := range controlFiles {
		info, err := os.Lstat(filePath)
		if err != nil {
			tw.Close()
			return nil, fmt.Errorf("stat %s: %w", filePath, err)
		}

		data, err := os.ReadFile(filePath)
		if err != nil {
			tw.Close()
			return nil, fmt.Errorf("read %s: %w", filePath, err)
		}

		baseName := filepath.Base(filePath)
		if baseName == ".PKGINFO" {
			data = injectDataHash(data, dataHash)
		}

		hdr := &tar.Header{
			Name:     baseName,
			Size:     int64(len(data)),
			Mode:     int64(info.Mode().Perm()),
			ModTime:  info.ModTime(),
			Typeflag: tar.TypeReg,
		}

		if err := tw.WriteHeader(hdr); err != nil {
			tw.Close()
			return nil, fmt.Errorf("tar header %s: %w", filePath, err)
		}
		if _, err := tw.Write(data); err != nil {
			tw.Close()
			return nil, fmt.Errorf("tar write %s: %w", filePath, err)
		}
	}

	if err := tw.Close(); err != nil {
		return nil, err
	}

	// Strip trailing 1024 bytes (two 512-byte zero blocks)
	raw := buf.Bytes()
	if len(raw) > 1024 {
		raw = raw[:len(raw)-1024]
	}

	return raw, nil
}

// injectDataHash adds or replaces the "datahash" line in .PKGINFO content.
func injectDataHash(content []byte, dataHash string) []byte {
	line := []byte("datahash = " + dataHash + "\n")

	// Remove any existing datahash line
	var lines [][]byte
	for _, l := range bytes.Split(content, []byte("\n")) {
		if len(l) == 0 {
			continue
		}
		if bytes.HasPrefix(l, []byte("datahash")) {
			continue
		}
		lines = append(lines, l)
	}

	// Rebuild: all original lines + datahash at the end
	var out []byte
	for _, l := range lines {
		out = append(out, l...)
		out = append(out, '\n')
	}
	out = append(out, line...)

	return out
}


