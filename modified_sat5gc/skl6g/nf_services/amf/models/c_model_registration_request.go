package models

type RegistrationRequest struct {
	//must
	RegistrationType   RegistrationType `json:"registrationType"`
	G5_GUTI            G5_GUTI          `json:"g5_GUTI"`
	SecurityParameters string           `json:"securityParameters,omitempty"`
	Pei                string           `json:"pei,omitempty"`
	//optional
	NssaiMappingList []NssaiMapping `json:"nssaiMappingList,omitempty"`
	Supi             Supi           `json:"supi,omitempty"`
	// customized
	UseG5_GUTI bool       `json:"useG5_GUTI"`
	AccessType AccessType `json:"accessType"`
}
