package airspace

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// ID is the service's own identifier for an airspace, the same on every load.
type ID string

func newID(source Source, sourceIdentifier, distinguisher string) ID {
	var key []byte
	for _, part := range []string{string(source), sourceIdentifier, distinguisher} {
		// Its length keeps a part's end from reading as the next one's start.
		key = fmt.Appendf(key, "%d:%s", len(part), part)
	}

	hash := sha256.Sum256(key)
	return ID(hex.EncodeToString(hash[:]))
}
