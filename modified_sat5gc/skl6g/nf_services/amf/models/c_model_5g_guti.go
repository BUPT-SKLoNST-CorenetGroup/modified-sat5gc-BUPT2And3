package models

//5G-GUTI
type G5_GUTI struct {
	PlmnId PlmnId `json:"plmnId"`
	AmfId  AmfId  `json:"amfId"`
	Tmsi   string `json:"tmsi"`
}
