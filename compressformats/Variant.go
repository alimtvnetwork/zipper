package compressformats

import (
	"gitlab.com/evatix-go/core/coredata/corejson"
)

type Variant byte

const (
	Zip Variant = iota
	Tar
	TarGZ
	TarXZ
	TarBz2
)

var ranges = [...]string{
	Zip:    "Zip",
	Tar:    "Tar",
	TarGZ:  "TarGZ",
	TarXZ:  "TarXZ",
	TarBz2: "TarBz2",
}

var rangesMap = map[string]Variant{
	"Zip":    Zip,
	"Tar":    Tar,
	"TarGZ":  TarGZ,
	"TarXZ":  TarXZ,
	"TarBz2": TarBz2,
}

func (v Variant) Value() byte {
	return byte(v)
}

func (v Variant) String() string {
	return ranges[v]
}

func (v Variant) IsZip() bool {
	return v == Zip
}

func (v Variant) IsTar() bool {
	return v == Tar
}

func (v Variant) IsTarGZ() bool {
	return v == TarGZ
}

func (v Variant) IsTarXZ() bool {
	return v == TarXZ
}

func (v Variant) IsTarBz2() bool {
	return v == TarBz2
}

func Min() Variant {
	return Zip
}

func Max() Variant {
	return TarBz2
}

func Ranges() []string {
	return ranges[:]
}

func (v *Variant) UnmarshalJSON(data []byte) error {
	converted := rangesMap[string(data)]
	*v = converted

	return nil
}

func (v *Variant) MarshalJSON() ([]byte, error) {
	return []byte(v.String()), nil
}

func (v *Variant) AsJsonMarshaller() corejson.JsonMarshaller {
	return v
}
