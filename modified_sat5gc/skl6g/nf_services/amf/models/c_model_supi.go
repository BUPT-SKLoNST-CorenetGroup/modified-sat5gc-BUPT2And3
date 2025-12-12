package models

//supi = MCC + MNC + MSIN
type Supi struct {
	PlmnId PlmnId `json:"plmnId"`
	Msin   string `json:"msin"` //Mobile Subscriber Identification Number
}
