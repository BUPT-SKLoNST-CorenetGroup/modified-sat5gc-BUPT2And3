package models

type EstablishmentCause string
const (
	INIT_REG EstablishmentCause = "INIT_REG"
	MOBI_REG EstablishmentCause = "MOBI_REG"
	MOBI_REG_UE_VALIDATED EstablishmentCause = "MOBI_REG_UE_VALIDATED"
)