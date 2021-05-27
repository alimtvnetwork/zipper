package integratedtests

import (
	"github.com/codingsince1985/checksum"
	"gitlab.com/evatix-go/core/constants"
	"gitlab.com/evatix-go/errorwrapper/errdata/errstr"
	"gitlab.com/evatix-go/errorwrapper/errnew"
)

func singleFileMd5(file string) *errstr.Result {
	md5, err := checksum.MD5sum(file)
	if err != nil {
		return &errstr.Result{
			Value: constants.EmptyString,
			ErrorWrapper: errnew.ErrPtr(err).
				ConcatNewMessage(
					"singleFileMd5 -> failed to generate hash for " + file,
				),
		}
	}

	return &errstr.Result{
		Value:        md5,
		ErrorWrapper: errnew.EmptyPtr,
	}
}
