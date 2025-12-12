package models

type AmfId struct {
	AmfRegionId string `json:"amfRegionId"`
	AmfSetId    string `json:"amfSetId"`
	AmfPointer  string `json:"amfPointer"`
}
