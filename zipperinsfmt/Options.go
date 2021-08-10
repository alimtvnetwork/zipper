package zipperinsfmt

import (
	"gitlab.com/evatix-go/zipper/compressformats"
	"gitlab.com/evatix-go/zipper/compresslevels"
)

type Options struct {
	CompressionLevel compresslevels.Variant  `json:"CompressionLevel,omitempty"`
	Format           compressformats.Variant `json:"Format,omitempty"`
}
