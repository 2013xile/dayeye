package main

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"strings"
	"testing"
)

func TestPaths(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, n := range []string{"../escape", "Foo", "-abc", "a/b", "/tmp/out", "a.b", ""} {
		if command(context.Background(), []string{"new", n}) == nil {
			t.Fatal(n)
		}
	}
	for _, n := range []string{"../escape", "/absolute", "a\\b", "link"} {
		var buf bytes.Buffer
		z := zip.NewWriter(&buf)
		f := &zip.FileHeader{Name: n}
		if n == "link" {
			f.SetMode(os.ModeSymlink | 0777)
		}
		w, _ := z.CreateHeader(f)
		w.Write([]byte("../escape"))
		z.Close()
		if e := unpack("test", Project{}, buf.Bytes(), nil); e == nil || !strings.Contains(e.Error(), "invalid entry") {
			t.Fatal(n, e)
		}
	}
	for _, n := range []string{"2013xile", "0abc", "my-app"} {
		if !validName.MatchString(n) {
			t.Fatal(n)
		}
	}
	if files, _ := os.ReadDir("."); len(files) != 0 {
		t.Fatal(files)
	}
}
func TestAssets(t *testing.T) {
	t.Chdir(t.TempDir())
	os.MkdirAll("web/dist", 0755)
	os.WriteFile("web/dist/index.html", []byte("<script src=\"/assets/app.js\"></script>"), 0644)
	if checkWeb() == nil {
		t.Fatal("invalid assets")
	}
}
