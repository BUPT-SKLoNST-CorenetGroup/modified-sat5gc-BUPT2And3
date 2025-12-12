package models

type RegistrationAccept struct {
	G5_GUTI            G5_GUTI `json:"g5_GUTI"`
	RegistrtionArea    []Tai   `json:"registrtionArea"`
	G5_GUTINil         bool    `json:"g5_GUTINil"`         //G5_GUTI是否为空
	RegistrtionAreaNil bool    `json:"registrtionAreaNil"` //RegistrtionArea是否为空
}
