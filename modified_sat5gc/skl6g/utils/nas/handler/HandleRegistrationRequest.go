package handler

/*
#cgo LDFLAGS: -lnas
#include "../nasMessage.h"
*/
import "C"
import (
	"encoding/hex"
	"errors"
	"fmt"
	"source/skl6g/nf_services/amf/models"
	AMFHandler "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas/utils"
	"strconv"
	"strings"
	"unsafe"
)

var flag int = 0

// Handle cleartext IEs of Registration Request in TS 24.501 4.4.6
func HandleRegistrationRequest(ue *models.AMFUe, accessType models.AccessType, procedureCode unsafe.Pointer, plainMsg unsafe.Pointer) error {
	AMFHandler.Logger.Info("HandleRegistrationRequest[NAS]handle Registration Request")

	if ue == nil {
		AMFHandler.Logger.Error("[NAS]UE context is nil")
		return errors.New("UE context is nil")
	}
	plainMsg1 := (*C.struct_DecodeStruct)(plainMsg)
	registrationRequest := (*C.struct_ParamRegistrationRequest)(unsafe.Pointer(plainMsg1.paramRegistrationRequest))

	//TODO:  decode NAS container IE if needed TS 24 501 8.2.6.21，TS 24 501 4.4.6
	//TODO: storage RegistrationRequest message and handle Request NSSAI

	//get NgKsi TS 24 501 9.11.3.32
	NgKsi := uint8(registrationRequest.ngKSI)
	tsc := NgKsi >> 3
	switch tsc {
	case 0x00:
		ue.NgKsi.Tsc = models.NATIVE
	case 0x01:
		ue.NgKsi.Tsc = models.MAPPED
	}
	ue.NgKsi.Ksi = int32(NgKsi & 0x07)
	//TSC does not apply for NAS key set identifier value "111" TS 24 501 9.11.3.32
	if ue.NgKsi.Ksi == 7 {
		ue.NgKsi.Tsc = models.NATIVE
	}

	//get 5GS mobile identity TS 24 501 9.11.3.4
	//TODO other mobile id
	MobileIdentityType := utils.MobileIdentity(registrationRequest.identityType)
	switch MobileIdentityType {
	case utils.NoIdentity:
		AMFHandler.Logger.Error("[NAS]5GSMobileIdentityType is NoIdentity")
		return errors.New("Not Supported 5GSMobileIdentityType")
	case utils.SUCI:
		// TS 24.501 9.11.3.4
		// suci(imsi) = "suci-0-${mcc}-${mnc}-${routingIndentifier}-${protectionScheme}-${homeNetworkPublicKeyIdentifier}-${schemeOutput}"
		// suci(nai) = "nai-${naiString}"
		var supiFormat = utils.SupiFormat(uint8(registrationRequest.supiFormat))
		if supiFormat == utils.NetworkSpecificIdentifier || supiFormat == utils.GCI || supiFormat == utils.GLI {
			//TODO other supiFormat
			AMFHandler.Logger.Error("[NAS]supiFormat is unsupported")
			return errors.New("Not Supported supiFormat")
		} else {
			//supi format is IMSI
			// var SchemeOutput = []byte{0x00, 0x00, 0x00, 0x00, 0x05} //hardcode now
			var SchemeOutput = []byte{} //hardcode now
			if ue.AmfUeNgapId == 1 && ue.NASFSM.Current() == "Deregistered" {
				SchemeOutput = []byte{0x10, 0x04, 0x20, 0x41, 0x63}
				AMFHandler.Logger.Info("ue1 has 0x05 first")
			} else if ue.AmfUeNgapId == 2 && ue.NASFSM.Current() == "Deregistered" {
				SchemeOutput = []byte{0x00, 0x00, 0x00, 0x00, 0x06}
				AMFHandler.Logger.Info("ue2 has 0x06 first")
			} else if ue.AmfUeNgapId == 1 && ue.NASFSM.Current() == "CommonProcedureInitiated" {
				SchemeOutput = []byte{0x10, 0x04, 0x20, 0x41, 0x63}
				AMFHandler.Logger.Info("ue1 has 0x05 second")
			} else if ue.AmfUeNgapId == 2 && ue.NASFSM.Current() == "CommonProcedureInitiated" {
				SchemeOutput = []byte{0x00, 0x00, 0x00, 0x00, 0x06}
				AMFHandler.Logger.Info("ue2 has 0x06 second")
			}

			//Plmn(MCC + MNC), MCC string, MNC string
			var mcc = uint(registrationRequest.mcc)
			var mnc = uint(registrationRequest.mnc)
			ue.PlmnId.Mcc = strconv.FormatUint(uint64(mcc), 10)
			ue.PlmnId.Mnc = strconv.FormatUint(uint64(mnc), 10)

			//Routing Indicator
			var routingIndicator = strconv.FormatUint(uint64(registrationRequest.routingIndicator), 10)

			//Protection Scheme Id
			var protectionSchemeId = strconv.FormatUint(uint64(registrationRequest.protectionSchemeId), 10)

			//Home Network Public Key Identifier
			var homeNetworkPKI = strconv.FormatUint(uint64(registrationRequest.homeNetworkPKI), 10)

			//Scheme Output
			var schemeOutput string
			if protectionSchemeId == strconv.Itoa(int(utils.NullScheme)) {
				//获取MSIN
				schemeOutput = hex.EncodeToString(SchemeOutput)
			} else {
				schemeOutput = hex.EncodeToString(SchemeOutput) //TODO other PSIs has different ways to handle
			}
			//Suci
			ue.Suci = strings.Join([]string{"suci", "0", ue.PlmnId.Mcc, ue.PlmnId.Mnc, routingIndicator, protectionSchemeId, homeNetworkPKI, schemeOutput}, "-")
		}
		AMFHandler.Logger.Debug("[NAS]SUCI = " + ue.Suci) //[NAS]SUCI = suci-0-208-93-0-0-0-0000000005
		AMFHandler.Logger.Info(fmt.Sprintf("flag = %d", flag))
	case utils.G5GUTI:
		AMFHandler.Logger.Error("[NAS]5GSMobileIdentityType is 5G GUTI")
		return errors.New("Not Supported 5GSMobileIdentityType")
	case utils.IMEI:
		AMFHandler.Logger.Error("[NAS]5GSMobileIdentityType is IMEI")
		return errors.New("Not Supported 5GSMobileIdentityType")
	case utils.IMEISV:
		AMFHandler.Logger.Error("[NAS]5GSMobileIdentityType is IMEISV")
		return errors.New("Not Supported 5GSMobileIdentityType")
	case utils.MACADDRESS:
		AMFHandler.Logger.Error("[NAS]5GSMobileIdentityType is MAC address")
		return errors.New("Not Supported 5GSMobileIdentityType")
	default:
		AMFHandler.Logger.Error("[NAS]5GSMobileIdentityType is UNKNOWN")
		return errors.New("Not Supported 5GSMobileIdentityType")
	}

	//TODO check if UE's TAI in AMF's supportTaiList

	//UE security capability
	ue.SecurityCapability5GEA = uint8(registrationRequest.ueSecurityCapabilitySet1)
	ue.SecurityCapability5GIA = uint8(registrationRequest.ueSecurityCapabilitySet2)
	ue.SecurityCapabilityEEA = uint8(registrationRequest.ueSecurityCapabilitySet3)
	ue.SecurityCapabilityEIA = uint8(registrationRequest.ueSecurityCapabilitySet4)

	//TODO Served AMF changed TS 23 502 4.2.2.2 step 4

	//TS 23 501 4.2.2.2.2 step 1:
	if ue.NASFSM.Current() == "Deregistered" {
		AMFHandler.Logger.Debug("[NAS]ue.NASFSM.Current() == Deregistered, SUCI = " + ue.Suci)
		AMFHandler.Logger.Info("[NAS]ue.NASFSM.Current() == Deregistered and start auth")
		AMFHandler.Logger.Info(fmt.Sprintf("flag = %d", flag))
		err := ue.NASFSM.Event("StartAuth", ue, ue.NASFSM.Current())
		if err != nil {
			AMFHandler.Logger.Error("[NAS]FSM error: " + err.Error())
			return err
		}
		return nil
	}

	ue.RegistrationType = uint8(registrationRequest.fiveGSRegistrationType) & 0x07
	switch utils.RegistrationType(ue.RegistrationType) {
	case utils.InitialRegistration:
		AMFHandler.Logger.Debug("[NAS]Registration Type = InitialRegistration")
		if err := handleInitialRegistration(ue, accessType, procedureCode, plainMsg); err != nil {
			return err
		}
	case utils.MobilityRegistrationUpdating:
		AMFHandler.Logger.Debug("[NAS]Registration Type = MobilityRegistrationUpdating")
		return errors.New("unsupported Registration Type")
	case utils.PeriodicRegistrationUpdating:
		AMFHandler.Logger.Debug("[NAS]Registration Type = PeriodicRegistrationUpdating")
		return errors.New("unsupported Registration Type")
	case utils.EmergencyRegistration:
		AMFHandler.Logger.Debug("[NAS]Registration Type = EmergencyRegistration")
		return errors.New("unsupported Registration Type")
	case utils.RReserved:
		AMFHandler.Logger.Debug("[NAS]Registration Type = Reserved")
		return errors.New("unsupported Registration Type")
	default:
		AMFHandler.Logger.Debug("[NAS]Registration Type = others, changed it to InitialRegistration ")
		ue.RegistrationType = uint8(utils.InitialRegistration)
	}

	return nil
}

func handleInitialRegistration(ue *models.AMFUe, accessType models.AccessType, procedureCode unsafe.Pointer, plainMsg unsafe.Pointer) error {
	AMFHandler.Logger.Info("[NAS]handle InitialRegistration")

	//TS 23 502 4.2.2.2.2 step 1:

	if len(ue.SubscribedNssai) == 0 {
		getSubScribedNssai(ue)
	}

	if len(ue.RequestNssai) == 0 {
		//choose SubscribedNssai default as AllowedNssai
		if ue.AllowedNssai.AccessType == accessType {
			if len(ue.AllowedNssai.AllowedSnssaiList) == 0 {
				for _, subscribedSnssai := range ue.SubscribedNssai {
					if subscribedSnssai.DefaultIndication {
						allowedSNssai := models.AllowedSnssai{
							AllowedSnssai: *subscribedSnssai.SubscribedSnssai,
						}
						ue.AllowedNssai.AllowedSnssaiList = append(ue.AllowedNssai.AllowedSnssaiList, allowedSNssai)
					}
				}
			}
		}
	} else {
		//TODO get data from NSSF
		AMFHandler.Logger.Error("[NAS]Unsupported RequestNssai IE")
	}

	//TODO TS 23 502 step 10 ue.ServingAmfChanged and step 11 ue.Pei is null.
	if ue.ServingAmfChanged || (ue.NASFSM.Current() == "Registered" && ue.AccessType[models.NON_3_GPP_ACCESS] == true) || !ue.ContextValid {
		if err1 := getAMSubscriptionData(ue); err1 != nil {
			AMFHandler.Logger.Error("[NAS]getAMSubscriptionData Failed")
			return errors.New("getAMSubscriptionData Failed")
		}
		if err2 := getSMFSubscriptionData(ue); err2 != nil {
			AMFHandler.Logger.Error("[NAS]getSMFSubscriptionData Failed")
			return errors.New("getSMFSubscriptionData Failed")
		}
		if err3 := getUEContextInSMFData(ue); err3 != nil {
			AMFHandler.Logger.Error("[NAS]UEContextInSMFData Failed")
			return errors.New("getUEContextInSMFData Failed")
		}
		if err4 := getLCSMobileOriginatedData(ue); err4 != nil {
			AMFHandler.Logger.Error("[NAS]getLCSMobileOriginatedData Failed")
			return errors.New("getLCSMobileOriginatedData Failed")
		}

		//TODO TS 23 502 step 14a, 14c
	}

	//TS 23 502 step 15-16: AMF get AM policy from PCF
	//TS 23 502 step 18: [Conditional] If the new AMF and the old AMF are in the same PLMN,
	//the new AMF sends a UE Context Modification Request to N3IWF/TNGF/W-AGF as specified in TS 29.413 [64].
	//TS 23 502 step 20: old amf send Nudm_SDM_unsubscribe to UDM

	//TODO set timers

	err := ue.NASFSM.Event("InitRegistrationSuccess", ue, ue.NASFSM.Current())
	if err != nil {
		fmt.Printf(err.Error())
		return err
	}
	return nil
}

func getLCSMobileOriginatedData(ue *models.AMFUe) error {
	//TODO Use Nudm_SDM_Get.
	return nil
}

func getUEContextInSMFData(ue *models.AMFUe) error {
	//TODO Use Nudm_SDM_Get.
	return nil
}

func getSMFSubscriptionData(ue *models.AMFUe) error {
	//TODO Use Nudm_SDM_Get.
	return nil
}

func getAMSubscriptionData(ue *models.AMFUe) error {
	//TODO Use Nudm_SDM_Get.
	return nil
}

func getSubScribedNssai(ue *models.AMFUe) {
	//hardcode now, should ask NSSF
	defaultSnssai1 := models.Snssai{Sst: 0x01, Sd: "010203"}
	subscribedSnssai1 := models.SubscribedSnssai{
		SubscribedSnssai: &models.Snssai{
			Sst: defaultSnssai1.Sst,
			Sd:  defaultSnssai1.Sd,
		},
		DefaultIndication: true,
	}
	defaultSnssai2 := models.Snssai{Sst: 0x01, Sd: "112233"}
	subscribedSnssai2 := models.SubscribedSnssai{
		SubscribedSnssai: &models.Snssai{
			Sst: defaultSnssai2.Sst,
			Sd:  defaultSnssai2.Sd,
		},
		DefaultIndication: true,
	}
	defaultSnssai3 := models.Snssai{Sst: 0x01, Sd: "111111"}
	subscribedSnssai3 := models.SubscribedSnssai{
		SubscribedSnssai: &models.Snssai{
			Sst: defaultSnssai3.Sst,
			Sd:  defaultSnssai3.Sd,
		},
		DefaultIndication: true,
	}
	ue.SubscribedNssai = append(ue.SubscribedNssai, subscribedSnssai1)
	ue.SubscribedNssai = append(ue.SubscribedNssai, subscribedSnssai2)
	ue.SubscribedNssai = append(ue.SubscribedNssai, subscribedSnssai3)
	ue.SubscribedNssai = append(ue.SubscribedNssai, subscribedSnssai1)
	ue.SubscribedNssai = append(ue.SubscribedNssai, subscribedSnssai2)
	ue.SubscribedNssai = append(ue.SubscribedNssai, subscribedSnssai3)
}
