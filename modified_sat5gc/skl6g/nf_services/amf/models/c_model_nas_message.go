package models

type NasMessage struct {
	Snssai                         []Snssai                       `json:"snssai"`
	Dnn                            string                         `json:"dnn"`
	PduSessionId                   int32                          `json:"pduSessionId"`
	OldPduSessionId                int32                          `json:"oldPduSessionId,omitempty"`
	PduSessionType                 PduSessionType                 `json:"pduSessionType"`
	PduSessionEstablishmentRequest PduSessionEstablishmentRequest `json:"pduSessionEstablishmentRequest"`

	//customized
	AccessType AccessType `json:"accessType"`
}
