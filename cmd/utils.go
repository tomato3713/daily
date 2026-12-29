package cmd

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"unicode"
)

func runCmd(command string, r io.Reader, w io.Writer, args ...string) error {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", append([]string{"/c", command}, args...)...)
	} else {
		cmd = exec.Command("sh", append([]string{"-c", command}, args...)...)
	}
	cmd.Stderr = os.Stderr
	cmd.Stdout = w
	cmd.Stdin = r
	return cmd.Run()
}

func fileExists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil
}

func sortByDate(files []string) []string {
	sort.Sort(sort.Reverse(sort.StringSlice(files)))
	return files
}

// reportAbstract reads only the beginning of a regular Markdown report.
// A missing or unreadable report still gets a list entry without a preview.
func reportAbstract(path string) string {
	if !strings.EqualFold(filepath.Ext(path), ".md") {
		return ""
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(io.LimitReader(f, 8192))
	var preview string
	inAbstract := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || line == "---" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			if inAbstract {
				break
			}
			if strings.EqualFold(line, "## abstract") {
				inAbstract = true
				preview = ""
			}
			continue
		}
		if inAbstract || preview == "" {
			preview = line
			if inAbstract {
				break
			}
		}
	}
	if scanner.Err() != nil {
		return ""
	}
	preview = strings.Join(strings.FieldsFunc(preview, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}), " ")
	if chars := []rune(preview); len(chars) > 120 {
		return string(chars[:120]) + "…"
	}
	return preview
}
