package importer

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Anki imports an Anki text export (TSV: front\tback) and writes a single .md deck
// named after the source file's stem.
func Anki(srcPath, outDir string) (string, error) {
	f, err := os.Open(srcPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	name := strings.TrimSuffix(filepath.Base(srcPath), filepath.Ext(srcPath))
	var b strings.Builder
	fmt.Fprintf(&b, "---\nname: %s\n---\n\n", name)

	first := true
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) < 2 {
			continue
		}
		front := unescapeAnki(parts[0])
		back := unescapeAnki(parts[1])
		if !first {
			b.WriteString("\n---\n\n")
		}
		first = false
		fmt.Fprintf(&b, "# %s\n%s\n", strings.TrimSpace(front), strings.TrimSpace(back))
	}
	if err := sc.Err(); err != nil {
		return "", err
	}

	path := filepath.Join(outDir, safeFilename(name)+".md")
	return path, os.WriteFile(path, []byte(b.String()), 0o644)
}

// Anki uses <br>, <br/>, and HTML entities in exports; we keep it simple — just collapse
// the common BR variants into real newlines and decode &nbsp;/&amp;/&lt;/&gt;.
func unescapeAnki(s string) string {
	s = strings.NewReplacer(
		"<br>", "\n",
		"<br/>", "\n",
		"<br />", "\n",
		"&nbsp;", " ",
		"&amp;", "&",
		"&lt;", "<",
		"&gt;", ">",
		"&quot;", "\"",
	).Replace(s)
	return s
}
