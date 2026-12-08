package backend

import "github.com/emirpasic/gods/maps/treemap"

// NormalScanVideoResult 本地扫描得到的一级目录结果，Key 为媒体库根目录
type NormalScanVideoResult struct {
	MoviesDirMap *treemap.Map
	SeriesDirMap *treemap.Map
}
