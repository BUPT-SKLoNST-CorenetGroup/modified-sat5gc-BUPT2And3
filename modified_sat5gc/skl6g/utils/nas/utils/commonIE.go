package utils

// TS 24 501 9.11.3.7.1
type RegistrationType uint8
const (
	InitialRegistration          RegistrationType = 0x01
	MobilityRegistrationUpdating RegistrationType = 0x02
	PeriodicRegistrationUpdating RegistrationType = 0x03
	EmergencyRegistration        RegistrationType = 0x04
	RReserved                    RegistrationType = 0x05
)

//TS 24 501 9.11.3.4.1
type MobileIdentity uint8
const (
	NoIdentity MobileIdentity = 0x00
	SUCI       MobileIdentity = 0x01
	G5GUTI     MobileIdentity = 0x02
	IMEI       MobileIdentity = 0x03
	G5STMSI    MobileIdentity = 0x04
	IMEISV     MobileIdentity = 0x05
	MACADDRESS MobileIdentity = 0x06
)

//TS 24 501 9.11.3.4.1
type SupiFormat uint8
const (
	IMSI                      SupiFormat = 0x00
	NetworkSpecificIdentifier SupiFormat = 0x01
	GCI                       SupiFormat = 0x02
	GLI                       SupiFormat = 0x03
)
type ProtectionSchemeIdentifier int
const (
	NullScheme          ProtectionSchemeIdentifier = 0
	ECIESSchemeProfileA ProtectionSchemeIdentifier = 1
	ECIESSchemeProfileB ProtectionSchemeIdentifier = 2
)
type PayloadContainer uint8

const (
	N1SMInformation PayloadContainer = 0x1
	SMS PayloadContainer = 0x2
	LPPMessageContainer PayloadContainer = 0x3
	SORTransparentContainer PayloadContainer = 0x4
	UEPolicyContainer PayloadContainer = 0x5
	UEParametersUpdateTransparentContainer PayloadContainer = 0x6
	LocationServicesMessageContainer PayloadContainer = 0x7
	CIoTUserDataContainer PayloadContainer = 0x8
	MultiplePayloads PayloadContainer = 0x15
)
type RequestType uint8

const(
	InitialRequest RequestType = 0x1
	ExistingPDUSession RequestType = 0x2
	InitialEmergencyRequest RequestType = 0x3
	ExistingEmergencyPDUSession RequestType = 0x4
	ModificationRequest RequestType = 0x5
	MAPDURequest RequestType = 0x6
	Reserved RequestType = 0x7
)