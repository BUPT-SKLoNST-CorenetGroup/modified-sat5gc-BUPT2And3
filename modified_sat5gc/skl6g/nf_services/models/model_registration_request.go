package models
type RegistrationRequest struct {
	RegistrationType RegistrationType `json:"registrationType"`
	G5_GUTI G5_GUTI `json:"g5_GUTI"`
	SecurityParameters string `json:"securityParameters,omitempty"`
	Pei string `json:"pei",omitempty`
}