package oscal

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

// DeriveUUID returns a stable v4-format UUID derived from the parts. It is the
// single identity scheme for everything this toolchain authors: the same parts
// always give the same bytes, and the seed is an identity (system id, control
// id, service name) rather than display text, so a wording edit cannot move an
// identifier a finding or a reference is already attached to.
func DeriveUUID(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
	b := sum[:16]
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // RFC 4122 variant
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
