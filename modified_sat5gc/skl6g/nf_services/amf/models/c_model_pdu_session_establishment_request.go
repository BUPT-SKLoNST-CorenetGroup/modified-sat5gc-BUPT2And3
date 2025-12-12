package models

type PduSessionEstablishmentRequest struct {
	PduSessionId                       int32          `json:"pduSessionId"`
	PduSessionType                     PduSessionType `json:"pduSessionType"`
	IntegrityProtectionMaximumDataRate int32          `json:"integrityProtectionMaximumDataRate"`
}
