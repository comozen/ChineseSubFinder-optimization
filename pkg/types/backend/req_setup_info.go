package backend

import (
	"github.com/comozen/SubHUB/pkg/settings"
)

type ReqSetupInfo struct {
	Settings settings.Settings `json:"settings" binding:"required"`
}
