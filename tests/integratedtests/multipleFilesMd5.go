package integratedtests

import (
	"strings"

	"github.com/codingsince1985/checksum"
	"gitlab.com/evatix-go/core/constants"
	"gitlab.com/evatix-go/errorwrapper/errdata/errstr"
	"gitlab.com/evatix-go/errorwrapper/errnew"
)

func multipleFilesMd5(files []string) *errstr.Result {
	md5Arr := make([]string, constants.Zero, constants.ArbitraryCapacity6)
	for _, file := range files {
		result := singleFileMd5(file)
		if result.ErrorWrapper.HasError() {
			return &errstr.Result{
				Value:        constants.EmptyString,
				ErrorWrapper: result.ErrorWrapper,
			}
		}

		md5Arr = append(md5Arr, result.Value)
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
					"multipleFilesMd5 -> failed to generate hash for multiple files",
				),
		}
	}

	return &errstr.Result{
		Value:        md5Hash,
		ErrorWrapper: errnew.EmptyPtr,
	}
}
