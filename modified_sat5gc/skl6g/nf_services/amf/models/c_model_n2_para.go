package models

type N2Parameters struct {
	PlmnId             PlmnId         `json:"plmnId"`
	EstablishmentCause TransferReason `json:"establishmentCause,omitempty"`
	IABIndication      string         `json:"iABIndication,omitempty"`
	NssaiMappingList   []NssaiMapping `json:"nssaiMappingList,omitempty"`
}
