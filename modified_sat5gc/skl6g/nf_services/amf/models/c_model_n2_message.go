package models

type N2Message struct {
	N2Parameters        N2Parameters        `json:"n2Parameters"`
	RegistrationRequest RegistrationRequest `json:"registrationRequest"`
}
