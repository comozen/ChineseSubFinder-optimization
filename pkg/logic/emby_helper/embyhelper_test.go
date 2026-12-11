package emby_helper

import (
	"testing"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/media_info_dealers"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/log_helper"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/settings"
)

// TODO 暂不方便在其他环境进行单元测试
func TestEmbyHelper_RefreshEmbySubList(t *testing.T) {
	//config := config.GetConfig()
	//em := NewEmbyHelper(config.EmbyConfig)
	//bok, err := em.refreshEmbySubList()
	//if err != nil {
	//	t.Fatal(err)
	//}
	//println(bok)
}

func defInstance() {

	settings.SetConfigRootPath(pkg.ConfigRootDirFPath())
	pkg.ReadCustomAuthFile(log_helper.GetLogger4Tester())

	settings.Get()

	dealers = media_info_dealers.NewDealers(log_helper.GetLogger4Tester())
}

var (
	dealers *media_info_dealers.Dealers
)

var ec = settings.EmbySettings{
	AddressUrl:            "http://192.168.50.252:8096",
	APIKey:                "xxxxxxx",
	MaxRequestVideoNumber: 100,
	MoviePathsMapping: map[string]string{
		"X:\\电影": "/mnt/share1/电影",
	},
	SeriesPathsMapping: map[string]string{
		"X:\\连续剧": "/mnt/share1/连续剧",
	},
	AutoOrManual: true,
	Threads:      1,
}
