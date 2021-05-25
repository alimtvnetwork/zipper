package zipperformats

type RawConfig struct {
	IsContinueOnError        bool `json:"IsContinueOnError"`
	IsSelectiveCompression   bool `json:"IsSelectiveCompression "`
	IsMkdirAll               bool `json:"IsMkdirAll"`
	IsImplicitTopLevelFolder bool `json:"IsImplicitTopLevelFolder"`
	StripComponents          int  `json:"StripComponents"`
	IsSingleThreadedCompress bool `json:"IsSingleThreadedCompress"`
}
