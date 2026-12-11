package emby_api

import (
	"testing"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/settings"
)

var ec = settings.EmbySettings{
	Enable:                true,
	AddressUrl:            "http://192.168.50.252:8096",
	APIKey:                "xxxx",
	MaxRequestVideoNumber: 100,
}

// TODO 暂不方便在其他环境进行单元测试
func TestEmbyHelper_GetRecentlyItems(t *testing.T) {

	//em := NewEmbyApi(ec)
	//items, err := em.GetRecentlyItems()
	//if err != nil {
	//	t.Fatal(err)
	//}
	//
	//for i, item := range items.Items {
	//	println(i, item.Name, item.SeriesName, item.Type)
	//}
}

// TODO 暂不方便在其他环境进行单元测试
func TestEmbyHelper_UpdateVideoSubList(t *testing.T) {
	//em := NewEmbyApi(log_helper.GetLogger4Tester(), &ec)
	//// 95813 -- 命运夜
	//// 96564 -- The Bad Batch - S01E11
	//// 81873 -- R&M - S05E01
	//// 145499 -- R&M - S05E10
	//// 161434 -- 基地 S01E02
	//// 166840 -- 基地 S01E03
	//// 173354 -- 基地 S01E04
	//// 172412 -- Dan Brown's The Lost Symbol S01E01
	//// 194046 -- 窃贼军团
	//// 178071 -- The Night House
	//// 215162 --  Black Lotus - S01E03
	//// 229865 --  黄石 - S04E06
	//// 433745 --  攻壳机动队 1995
	//err := em.UpdateVideoSubList("433745")
	//if err != nil {
	//	t.Fatal(err)
	//}
}

// TODO 暂不方便在其他环境进行单元测试
func TestEmbyHelper_GetUserIdList(t *testing.T) {
	//em := NewEmbyApi(&ec)
	//userIds, err := em.GetUserIdList()
	//if err != nil {
	//	t.Fatal(err)
	//}
	//for i, item := range userIds.Items {
	//	t.Logf("\n\n%d  %s  %s", i, item.Name, item.Id)
	//}
}

// TODO 暂不方便在其他环境进行单元测试
func TestEmbyApi_RefreshRecentlyVideoInfo(t *testing.T) {

	//em := NewEmbyApi(config.GetConfig().EmbyConfig)
	//err := em.RefreshRecentlyVideoInfo()
	//if err != nil {
	//	t.Fatal("RefreshRecentlyVideoInfo() error = " + err.Error())
	//}
}
