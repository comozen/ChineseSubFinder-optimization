package web_token

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg"
)

const fileName = "web_access_token.json"

// Save 把 Web UI 的访问 token 落盘，服务重启后浏览器里已登录的会话不用重新登录
func Save(token string) error {

	fPath, err := fileFPath()
	if err != nil {
		return err
	}

	return os.WriteFile(fPath, []byte(token), 0o600)
}

// Load 读取上次登录留下的 token，没有文件或读取失败时返回空串
func Load() string {

	fPath, err := fileFPath()
	if err != nil {
		return ""
	}

	content, err := os.ReadFile(fPath)
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(content))
}

func fileFPath() (string, error) {

	folder, err := pkg.GetRootCacheCenterFolder()
	if err != nil {
		return "", err
	}

	return filepath.Join(folder, fileName), nil
}
