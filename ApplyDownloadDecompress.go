package zipper

import (
	"gitlab.com/evatix-go/errorwrapper/errwrappers"
	"gitlab.com/evatix-go/pathhelper/pathinsfmtexec/copyinsexec"
	"gitlab.com/evatix-go/pathhelper/pathinsfmtexec/downloadinsexec"
	"gitlab.com/evatix-go/pathhelper/pathinsfmtexec/pathmodifier"

	"gitlab.com/evatix-go/zipper/zipperinsfmt"
)

func ApplyDownloadDecompress(
	downloadDecompress *zipperinsfmt.DownloadDecompress,
	errCollection *errwrappers.Collection,
) bool {
	stateTracker := errCollection.StateTracker()

	downloadErr := downloadinsexec.Apply(downloadDecompress.Download)
	errCollection.AddWrapperPtr(downloadErr)

	decompressErr := ApplyDecompress(downloadDecompress.Decompress)
	errCollection.AddWrapperPtr(decompressErr)

	copyPathErr := copyinsexec.Apply(&downloadDecompress.CopyPath)
	errCollection.AddWrapperPtr(copyPathErr)

	pathModifierErrCollections := pathmodifier.Apply(
		true,
		downloadDecompress.PathModifiersApply,
	)

	errCollection.AddCollections(pathModifierErrCollections)

	return stateTracker.IsSuccess()
}
