package file_downloader

import (
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/logic/sub_parser/ass"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/logic/sub_parser/srt"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/media_info_dealers"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/sub_parser_hub"
	"github.com/sirupsen/logrus"
)

type FileDownloader struct {
	Log              *logrus.Logger
	SubParserHub     *sub_parser_hub.SubParserHub
	MediaInfoDealers *media_info_dealers.Dealers
}

func NewFileDownloader(log *logrus.Logger) *FileDownloader {
	return &FileDownloader{
		Log:              log,
		SubParserHub:     sub_parser_hub.NewSubParserHub(log, ass.NewParser(log), srt.NewParser(log)),
		MediaInfoDealers: media_info_dealers.NewDealers(log),
	}
}
