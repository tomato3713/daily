package cmd

import (
	"bytes"
	"html/template"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestListShowsFirstAbstractLine(t *testing.T) {
	dir, err := ioutil.TempDir("", "daily-reports")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	oldDir := config.ReportDir
	config.ReportDir = dir
	defer func() { config.ReportDir = oldDir }()

	files := map[string]string{
		"03.md":  "# Today\r\n---\r\n## abstract\r\n\r\n  今日の報告  \r\nsecond line\r\n## body\r\nbody",
		"02.md":  "## abstract\n\n## body\nprivate",
		"01.md":  "# Title\n" + strings.Repeat("字", 121),
		"00.txt": "not a report",
	}
	for name, body := range files {
		if err := ioutil.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&out)
	List(cmd, nil)
	want := filepath.Join(dir, "03.md") + "\t今日の報告\n" +
		filepath.Join(dir, "02.md") + "\n" +
		filepath.Join(dir, "01.md") + "\t" + strings.Repeat("字", 120) + "…\n" +
		filepath.Join(dir, "00.txt") + "\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestIndexEscapesAbstract(t *testing.T) {
	tmpl, err := template.ParseFiles("../index.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := tmpl.Execute(&out, []entry{{Name: "01.md", Abstract: "<sample>"}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "&lt;sample&gt;") {
		t.Errorf("expected escaped report abstract in %q", out.String())
	}
}
