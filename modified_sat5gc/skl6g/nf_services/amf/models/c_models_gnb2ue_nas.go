package models

type Gnb2UeNasMessage struct {
	PduSessionId       int32              `json:"pduSessionId"`
	N1MessageContainer N1MessageContainer `json:"n1MessageContainer,omitempty"`
}
