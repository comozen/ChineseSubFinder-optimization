package settings

// ExperimentalFunction 实验性功能
type ExperimentalFunction struct {
	AutoChangeSubEncode AutoChangeSubEncode `json:"auto_change_sub_encode"`
	ChsChtChanger       ChsChtChanger       `json:"chs_cht_changer"`
	ApiKeySettings      ApiKeySettings      `json:"api_key_settings"`
	ExtendLog           ExtendLog           `json:"extend_log"`
}

func NewExperimentalFunction() *ExperimentalFunction {
	return &ExperimentalFunction{}
}
