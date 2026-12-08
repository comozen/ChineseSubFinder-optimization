package common

import (
	"errors"
	"fmt"
)

var (
	NoMetadataFile      = errors.New("no metadata file, movie.xml or *.nfo")
	CanNotFindIMDBID    = errors.New("can not find IMDB Id")
	VideoFileIsTooSmall = errors.New("video file is too small")
)

var SkipCreateInDB = fmt.Errorf("skip create in db")
