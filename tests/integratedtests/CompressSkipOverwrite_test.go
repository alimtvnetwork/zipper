package integratedtests

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"gitlab.com/evatix-go/core/constants"

	"gitlab.com/evatix-go/zipper"
	"gitlab.com/evatix-go/zipper/compressformats"

	"gitlab.com/evatix-go/zipper/internal/strhelper"
	"gitlab.com/evatix-go/zipper/tests/testwrappers/compresstestwrappers"
)

// scenario 4 // only applicable for zip & tar
func Test_Compress_Skip_OverWrite(t *testing.T) {
	var beforeModifyChecksumHashes []string
	var afterModifyChecksumHashes []string
	var uncompressedChecksumHashes []string
	var changedFileHash string
	for _, testCase := range compresstestwrappers.CompressTestCases {
		Convey("Skip If Exist : "+testCase.PackageName+"->"+testCase.MethodName+"->"+testCase.CaseHeader, t, func() {
			for _, compress := range *testCase.InputData {
				if (compress.Options.Format == compressformats.Zip ||
					compress.Options.Format == compressformats.Tar) &&
					compress.Overwrite.IsSkipOnExistFiles {
					Convey("Compress", func() {
						compressErrWrapper := zipper.Compress(compress)
						So(compressErrWrapper.HasError(), ShouldNotEqual, true)
					})

					Convey("CheckSum Of Source", func() {
						results := multipleFilesMd5Array(compress.PathConfig.SourcePaths)

						beforeModifyChecksumHashes = *results.Items()
					})

					Convey("Modify & Store Changed File Hash", func() {
						compress.PathConfig.SourcePaths = append(
							compress.PathConfig.SourcePaths,
							ReadMe,
						)

						result := singleFileMd5(ReadMe)
						So(result.ErrorWrapper.HasError(), ShouldNotEqual, true)
						changedFileHash = result.Value

						results := multipleFilesMd5Array(
							compress.PathConfig.SourcePaths,
						)

						afterModifyChecksumHashes = *results.Items()
					})

					Convey("Uncompressing with defaults", func() {
						uncompress := prepareUncompressWithDefaultsFromCompress(compress)
						uncompressErrWrapper := zipper.UnompressWithDefaults(uncompress)
						So(uncompressErrWrapper.HasError(), ShouldNotEqual, true)
					})

					Convey("Checksum of source files before modification and uncompressed directory", func() {
						md5ForDirectory := directoryMd5Array(
							TempDirectory +
								constants.ForwardSlash +
								compress.Options.Format.String(),
						)

						uncompressedChecksumHashes = *md5ForDirectory.Items()
						So(beforeModifyChecksumHashes, ShouldEqual, uncompressedChecksumHashes)
					})

					Convey("Checking if modified file hash is missing from uncompressed Directory Hashes", func() {
						missingElement := strhelper.MissingElement(afterModifyChecksumHashes, uncompressedChecksumHashes)
						So(missingElement, ShouldEqual, changedFileHash)
					})
				}
			}
		})
	}
}
