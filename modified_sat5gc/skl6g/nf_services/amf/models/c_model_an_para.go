package models

type AnParameters struct {
	G5_S_Tmsi          G5_S_Tmsi      `json:"g5_S_Tmsi"`
	PlmnId             PlmnId         `json:"plmnId"`
	Snssai             Snssai         `json:"snssai"`
	EstablishmentCause TransferReason `json:"establishmentCause,omitempty"`
	IABIndication      string         `json:"iABIndication,omitempty"`
}
