package translate_eval

import "strings"

// subHubMarker 写进生成字幕文件的标记，用来识别文件是否被外部替换过
const subHubMarker = "Powered by SubHUB"

// HasSubHubMarker 判断内容是否带本程序的生成标记
func HasSubHubMarker(content string) bool {
	return strings.Contains(content, subHubMarker)
}
