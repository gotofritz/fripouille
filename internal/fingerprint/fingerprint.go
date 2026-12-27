// Package fingerprint identifies content: equal content, with CRLF and LF
// line endings treated as equal, gives an equal fingerprint.
package fingerprint

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"sort"
)

// Of returns "sha256:" and the first 16 hex characters of the SHA-256 of
// content with CRLF turned into LF.
func Of(content []byte) string {
	sum := digest(content)
	return "sha256:" + hex.EncodeToString(sum[:])[:16]
}

// OfFiles is the fingerprint of a set of files, keyed by path: it changes
// when a file is added, removed, renamed or changed.
func OfFiles(files map[string][]byte) string {
	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var list bytes.Buffer
	for _, p := range paths {
		sum := digest(files[p])
		list.WriteString(p + "\x00" + hex.EncodeToString(sum[:]) + "\n")
	}
	return Of(list.Bytes())
}

func digest(content []byte) [sha256.Size]byte {
	return sha256.Sum256(bytes.ReplaceAll(content, []byte("\r\n"), []byte("\n")))
}
