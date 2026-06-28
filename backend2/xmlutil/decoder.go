package xmlutil

import (
	"encoding/xml"
	"io"
)

// cp437 maps each CP437 byte to a single ASCII byte.
// This is a 1:1 (lossy) substitution, which preserves byte offsets so that
// positions recorded during scanning remain valid for seeking in the raw file.
// On first read the scanner rewrites bytes 30-35 to "UTF-8" so xml.Decoder
// accepts the stream without needing CharsetReader at all.
var cp437 = []byte("         \t\n  \r                   !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~ CueaaaaceeeiiiAAEaAooouuyOU    faiounN                                                                                                ")

// convertReader wraps an io.Reader, applying the CP437→ASCII table to every
// byte and rewriting the encoding declaration to "UTF-8" on the first read.
type convertReader struct {
	r    io.Reader
	read int
}

func newConvertReader(r io.Reader) *convertReader {
	return &convertReader{r: r}
}

func (c *convertReader) Read(b []byte) (int, error) {
	n, err := c.r.Read(b)
	// Only rewrite the encoding declaration when reading from the start of a
	// file (buffer begins with "<?"). Mid-file seeks land on element tags, not
	// declarations, so the patch must not fire there.
	if c.read == 0 && n > 35 && b[0] == '<' && b[1] == '?' {
		copy(b[30:35], []byte("UTF-8"))
	}
	c.read += n
	for i := 0; i < n; i++ {
		b[i] = cp437[b[i]]
	}
	return n, err
}

// NewDecoder returns an xml.Decoder that transparently converts CP437 bytes.
// Because the substitution is 1:1, InputOffset() values equal raw file offsets,
// so stored offsets are valid for os.File.Seek.
func NewDecoder(r io.Reader) *xml.Decoder {
	return xml.NewDecoder(newConvertReader(r))
}
