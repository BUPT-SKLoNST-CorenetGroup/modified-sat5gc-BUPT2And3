package models

type PlmnSupportItem struct {
	PlmnId     PlmnId   `json:"plmnId"`
	SNssaiList []Snssai `json:"snssaiList,omitempty"`
}
