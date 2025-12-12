package models

type PduSessionType string

const (
	Initial_Request                PduSessionType = "Initial_Request"
	Existing_PDU_Session           PduSessionType = "Existing_PDU_Session"
	Emergency_Request              PduSessionType = "Emergency_Request"
	Existing_Emergency_Pdu_Session PduSessionType = "Existing_Emergency_Pdu_Session"
)
