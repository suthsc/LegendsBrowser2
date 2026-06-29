package model

import (
	"encoding/xml"
	"io"
	"os"
	"strings"

	"github.com/robertjanetzko/LegendsBrowser2/backend2/xmlutil"
)

// decodeAt seeks to offset in file and decodes one XML element into dst.
func decodeAt(file string, offset int64, dst any) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()

	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return err
	}

	d := xmlutil.NewDecoder(f)
	return d.Decode(dst)
}

func DecodeHf(file string, offset int64) (*HistoricalFigure, error) {
	var v HistoricalFigure
	if err := decodeAt(file, offset, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

func DecodeSite(file string, offset int64) (*Site, error) {
	var v Site
	if err := decodeAt(file, offset, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

func DecodeEntity(file string, offset int64) (*Entity, error) {
	var v Entity
	if err := decodeAt(file, offset, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

func DecodeArtifact(file string, offset int64) (*Artifact, error) {
	var v Artifact
	if err := decodeAt(file, offset, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

func DecodeWrittenContent(file string, offset int64) (*WrittenContent, error) {
	var v WrittenContent
	if err := decodeAt(file, offset, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

func DecodeRegion(file string, offset int64) (*Region, error) {
	var v Region
	if err := decodeAt(file, offset, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// DecodeEventNodes decodes the event at offset into a flat map of element name
// → value (shallow, text-content children only). This lets templates render
// event fields without needing a Go struct per event type.
func DecodeEventNodes(file string, offset int64) (map[string]string, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return nil, err
	}

	d := xmlutil.NewDecoder(f)
	nodes := make(map[string]string)
	depth := 0
	var current string

	for {
		tok, err := d.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			current = t.Name.Local
		case xml.CharData:
			if depth == 2 && current != "" {
				text := strings.TrimSpace(string(t))
				if existing, ok := nodes[current]; ok {
					nodes[current] = existing + "," + text
				} else {
					nodes[current] = text
				}
			}
		case xml.EndElement:
			depth--
			if depth == 0 {
				return nodes, nil
			}
			current = ""
		}
	}
	return nodes, nil
}
