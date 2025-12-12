package models

type G5_S_Tmsi struct {
	AmfSetId   string `json:"amfSetId"`
	AmfPointer string `json:"amfPointer"`
	Tmsi       string `json:"tmsi"`
}
