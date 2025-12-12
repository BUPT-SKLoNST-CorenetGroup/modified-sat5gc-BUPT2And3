package models

type N2PduSessionRequest struct {
	N2SmInformation    N2SmInformation    `json:"n2SmInformation,omitempty"`
	PduSessionId       int32              `json:"pduSessionId"`
	N1MessageContainer N1MessageContainer `json:"n1MessageContainer,omitempty"`
}
