// The bases short share links are compressed against, and the Go side of the short link format. The site's side is
// ui/sim/state/sim_links.ts, and README.md says what a base is and why none is ever deleted.
package linkbases

import (
	"bytes"
	"compress/zlib"
	"embed"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"hash/adler32"
	"io"
	"strings"
)

// What a short link's hash opens with. A long link's hash is base64 of a zlib stream, which opens with "e".
const ShortMarker = "~"

// How far back deflate can copy from, so the most a base can hold.
const MaxBaseSize = 32768

//go:embed *.bin
var files embed.FS

// A base's id, which is also its file name: the Adler-32 a zlib stream names its preset dictionary by.
func ID(base []byte) string { return fmt.Sprintf("%08x", adler32.Checksum(base)) }

// The base with this id.
func Base(id string) ([]byte, error) { return files.ReadFile(id + ".bin") }

// The hash of a short link to settings, compressed against base.
func Encode(settings, base []byte) (string, error) {
	var out bytes.Buffer
	w, err := zlib.NewWriterLevelDict(&out, zlib.BestCompression, base)
	if err != nil {
		return "", err
	}
	if _, err := w.Write(settings); err != nil {
		return "", err
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	return ShortMarker + base64.RawURLEncoding.EncodeToString(out.Bytes()), nil
}

// The settings bytes of a short link's hash, read against the base its stream names.
func Decode(hash string) ([]byte, error) {
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(hash, ShortMarker))
	if err != nil {
		return nil, fmt.Errorf("cannot decode the short link: %w", err)
	}
	// CMF, FLG, then the dictionary id when FLG has the FDICT bit.
	if len(raw) < 6 || raw[1]&0x20 == 0 {
		return nil, fmt.Errorf("the short link names no base")
	}
	id := fmt.Sprintf("%08x", binary.BigEndian.Uint32(raw[2:6]))
	base, err := Base(id)
	if err != nil {
		return nil, fmt.Errorf("the short link was made against base %s, which this build does not hold", id)
	}
	r, err := zlib.NewReaderDict(bytes.NewReader(raw), base)
	if err != nil {
		return nil, fmt.Errorf("cannot read the short link: %w", err)
	}
	defer r.Close()
	return io.ReadAll(r)
}
