package migration

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"strings"
)

func fingerprint(src fs.FS, s *step) error {
	h := sha256.New()
	for _, p := range []string{s.up, s.down} {
		data, err := fs.ReadFile(src, p)
		if err != nil {
			return err
		}
		sql := strings.ReplaceAll(string(data), "\r\n", "\n")
		nonempty := false
		for _, line := range strings.Split(sql, "\n") {
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasPrefix(line, "--") {
				nonempty = true
				break
			}
		}
		if !nonempty {
			return fmt.Errorf("empty migration: %s (finish SQL before applying)", p)
		}
		fmt.Fprintf(h, "%s\x00%s\x00", p, sql)
	}
	s.checksum = fmt.Sprintf("%x", h.Sum(nil))
	return nil
}
