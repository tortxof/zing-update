package updater

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/restic/chunker"
	"github.com/tortxof/z85"
)

type NodeType int

const (
	File NodeType = iota
	Directory
)

type Hash [32]byte

func (h Hash) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(string(z85.Encode(h[:])))
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (h *Hash) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	decoded := z85.Decode([]byte(s))
	if len(decoded) != 32 {
		return fmt.Errorf("invalid hash length: got %d, want 32", len(decoded))
	}
	copy(h[:], decoded)
	return nil
}

type Pol chunker.Pol

func (p Pol) MarshalJSON() ([]byte, error) {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, uint64(p))
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(string(z85.Encode(b)))
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (p *Pol) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	decoded := z85.Decode([]byte(s))
	if len(decoded) != 8 {
		return fmt.Errorf("invalid pol length: got %d, want 8", len(decoded))
	}
	*p = Pol(binary.BigEndian.Uint64(decoded))
	return nil
}

type Chunk struct {
	Offset uint `json:"o"`
	Length uint `json:"l"`
	Hash   Hash `json:"h"`
}

type Node struct {
	Path   string      `json:"path"`
	Type   fs.FileMode `json:"type"`
	Size   int64       `json:"size"`
	Chunks []Chunk     `json:"chunks"`
}

type Manifest struct {
	Version string `json:"version"`
	Pol     Pol    `json:"pol"`
	Nodes   []Node `json:"nodes"`
}

func BuildManifest(path string, version string) (Manifest, error) {
	pol, err := chunker.RandomPolynomial()
	if err != nil {
		return Manifest{}, err
	}
	return BuildManifestWithPol(path, version, Pol(pol))
}

func BuildManifestWithPol(path string, version string, pol Pol) (Manifest, error) {
	cPol := chunker.Pol(pol)
	buf := make([]byte, 8*1024*1024)
	chnker := chunker.New(nil, cPol)
	result := Manifest{Version: version, Pol: Pol(cPol)}

	err := filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		fileMode := d.Type()

		if fileMode == 0 {
			info, err := d.Info()
			if err != nil {
				return err
			}
			file, err := os.Open(p)
			if err != nil {
				return err
			}
			defer file.Close()
			node := Node{Path: p, Type: fileMode, Size: info.Size()}
			chnker.Reset(file, cPol)
			for {
				chunk, err := chnker.Next(buf)
				if err == io.EOF {
					break
				}
				if err != nil {
					return err
				}
				hash := sha256.Sum256(chunk.Data)
				node.Chunks = append(
					node.Chunks,
					Chunk{Offset: chunk.Start, Length: chunk.Length, Hash: hash},
				)
			}
			result.Nodes = append(result.Nodes, node)
		}
		return nil
	})
	if err != nil {
		return Manifest{}, err
	}

	return result, nil
}
