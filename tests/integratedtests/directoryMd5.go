package integratedtests

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/codingsince1985/checksum"
	"gitlab.com/evatix-go/core/constants"
	"gitlab.com/evatix-go/errorwrapper/errdata/errstr"
	"gitlab.com/evatix-go/errorwrapper/errnew"
)

func directoryMd5(directory string) *errstr.Result {
	md5Arr := make([]string, constants.Zero, constants.ArbitraryCapacity6)

	err := filepath.Walk(
		directory,
		func(path string, info os.FileInfo, err error) error {
			if path != directory {
				result := singleFileMd5(path)
				if result.ErrorWrapper.HasError() {
					return result.ErrorWrapper.Error()
				}

				md5Arr = append(md5Arr, result.Value)
			}

			return nil
		},
	)

	if err != nil {
		return &errstr.Result{
			Value: constants.EmptyString,
			ErrorWrapper: errnew.ErrPtr(err).
				ConcatNewMessage(
					"directoryMd5 -> failed to generate hash for directory",
				),
		}
	}

	hashStrings := ""
	for _, str := range md5Arr {
		hashStrings += str
	}

	md5Hash, err2 := checksum.MD5sumReader(strings.NewReader(hashStrings))
	if err2 != nil {
		return &errstr.Result{
			Value: constants.EmptyString,
			ErrorWrapper: errnew.ErrPtr(err2).
				ConcatNewMessage(
					"directoryMd5 -> failed to generate hash for directory",
				),
		}
	}

	return &errstr.Result{
		Value:        md5Hash,
		ErrorWrapper: errnew.EmptyPtr,
	}
}
