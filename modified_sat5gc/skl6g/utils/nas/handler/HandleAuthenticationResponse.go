package handler

/*
#cgo LDFLAGS: -lnas
#include "../nasMessage.h"
*/
import "C"
import (
	"errors"
	"source/skl6g/nf_services/amf/models"
	AMFHandler "source/skl6g/nf_services/amf/namf_communication/handler"
	"strings"
	"unsafe"
)

//TS 24.501 5.4.1
func HandleAuthenticationResponse(ue *models.AMFUe, accessType models.AccessType, procedureCode unsafe.Pointer, plainMsg unsafe.Pointer) error {
	AMFHandler.Logger.Info("[NAS]handle Authentication Response")

	if ue == nil {
		AMFHandler.Logger.Error("[NAS]AmfUe is nil")
		return errors.New("AmfUe is nil")
	}
	if ue.T3560 != nil {
		ue.T3560.Stop()
		ue.T3560 = nil
	}
	ue.T3560RetryTimes = 0
	plainMsg1 := (*C.struct_DecodeStruct)(plainMsg)
	authenticationResponse := (*C.struct_ParamAuthenticationResponse)(plainMsg1.paramAuthenticationResponse)
	//check RES
	var res1 uint64 = uint64(authenticationResponse.RES1)
	ue.RES = res1
	//TODO: send to ausf ti confirm
	//hardcode now
	tmp := strings.Split(ue.Suci, "-")
	var supi = "imsi-" + tmp[2] + tmp[3] + tmp[7]
	ue.Kseaf = "8678bafe46c18a79ec60d7351eb1b5b93cf2b2374d8b054b384df5fbb5080171"
	ue.Supi = supi
	ue.UnauthenticatedSupi = false
	AMFHandler.Logger.Debug("ue.DerivateKamf()" + ue.Kamf)
	//AuthSuccess
	ue.NASFSM.Event("AuthSuccess", ue, ue.NASFSM.Current())
	ue.NASFSM.Event("StartSecurityMode", ue, ue.NASFSM.Current())
	return nil
}
