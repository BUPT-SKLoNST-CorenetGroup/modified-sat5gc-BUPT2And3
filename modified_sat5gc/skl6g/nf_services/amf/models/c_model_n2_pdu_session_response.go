package models

type N2PDUSessionResponse struct {
	PduSessionId    int32           `json:"pduSessionId"`
	Cause           string          `json:"cause,omitempty"`
	N2SmInformation N2SmInformation `json:"n2SmInformation"`
}
