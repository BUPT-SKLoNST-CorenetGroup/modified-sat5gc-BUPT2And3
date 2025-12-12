package models

import "C"
import (
	"github.com/looplab/fsm"
	"source/skl6g/nf_services/smf/models"
	"time"
)

//UEcontext
type AMFUe struct {
	/*5GMM FSM*/
	NASFSM *fsm.FSM

	/* Ue Identity*/
	PlmnId              PlmnId
	Suci                string
	Supi                string
	UnauthenticatedSupi bool
	Gpsi                string
	Pei                 string
	Tmsi                G5_S_Tmsi // 5G-Tmsi
	Guti                G5_GUTI

	RanUeNgapId int64
	AmfUeNgapId int64

	/* Location Infomation*/
	Location UserLocation

	/* Registration Area */
	RegistrationArea []models.Tai

	UeContextRequest     bool
	RRCEstalishmentCause string

	ServingAmfChanged bool

	/*UE Registration*/
	//RegistrationRequest    C.struct_ParamRegistrationRequest //根据TS 24 501, 需要将Registration Request整个消息存入uecontext中。
	RegistrationType uint8 //5GS注册类型
	NgKsi            NgKsi
	T3512Value       int
	T3502Value       int

	//Security Capability
	SecurityCapability5GEA uint8
	SecurityCapability5GIA uint8
	SecurityCapabilityEEA  uint8
	SecurityCapabilityEIA  uint8

	SubscribedNssai []SubscribedSnssai
	RequestNssai    []Snssai
	AllowedNssai    AllowedNssai

	//5GMMCapability
	FiveGMMCapability FiveGMMCapability

	ContextValid bool

	UeContextTransferReqData *UeContextTransferReqData
	AccessType               map[AccessType]bool

	/* Pdu Sesseion */
	SmContextList map[int32]*SmContext

	AMFRan *AMFRan

	/*Authentication*/
	SeafData                          SeafData
	RES                               uint64
	Kseaf                             string
	Kamf                              string
	AuthFailureCauseSynchFailureTimes int
	//AuthenticationCtx                 *models.UeAuthenticationCtx
	T3560           *time.Timer
	T3560RetryTimes int
	/* Security Context */
	SecurityContextAvailable bool
	MacFailed                bool
	ABBA                     []uint8
	CipheringAlg             uint8
	IntegrityAlg             uint8
}

func (ue *AMFUe) SecurityContextIsValid() bool {
	return ue.SecurityContextAvailable && ue.NgKsi.Ksi != 0x07 && !ue.MacFailed
}
