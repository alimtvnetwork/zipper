package zipperinsfmt

import (
	"gitlab.com/evatix-go/pathhelper/pathinsfmt"
)

type DownloadDecompress struct {
	pathinsfmt.BasePathModifiersApply
	pathinsfmt.BaseIsRename
	Decompress        *Decompress          `json:"Decompress,omitempty"`
	Download          *pathinsfmt.Download `json:"Download,omitempty"`
	Rename            string               `json:"Rename,omitempty"`
	IsApplyPathsChmod bool                 `json:"IsApplyPathsChmod"`
	CopyPath          pathinsfmt.CopyPath  `json:"CopyPath,omitempty"`
}
