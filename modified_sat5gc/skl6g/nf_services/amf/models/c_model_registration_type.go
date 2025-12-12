package models

type RegistrationType string

const (
	UE_INIT_REG RegistrationType = "UE_INIT_REG" //初始注册
	UE_MOBI_REG RegistrationType = "UE_MOBI_REG" //移动性注册
	UE_PERI_REG RegistrationType = "UE_PERI_REG" //周期注册
	UE_Emer_REG RegistrationType = "UE_Emer_REG" //紧急注册
)
