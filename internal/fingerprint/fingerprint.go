// Package fingerprint identifies content: equal content, with CRLF and LF
// line endings treated as equal, gives an equal fingerprint.
package fingerprint

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
)

// Of returns "sha256:" and the first 16 hex characters of the SHA-256 of
// content with CRLF turned into LF.
func Of(content []byte) string {
	sum := sha256.Sum256(bytes.ReplaceAll(content, []byte("\r\n"), []byte("\n")))
	return "sha256:" + hex.EncodeToString(sum[:])[:16]
}
