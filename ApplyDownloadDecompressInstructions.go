package zipper

import (
	"gitlab.com/evatix-go/errorwrapper/errwrappers"

	"gitlab.com/evatix-go/zipper/zipperinsfmt"
)

func ApplyDownloadDecompressInstructions(
	ins *zipperinsfmt.DownloadDecompressInstructions,
	errCollection *errwrappers.Collection,
) bool {
	if ins == nil {
		return true
	}

	stateTracker := errCollection.StateTracker()
	for _, dd := range ins.Instructions {
		ApplyDownloadDecompress(&dd, errCollection)
	}

	return stateTracker.IsSuccess()
}
