package handler

/*
#cgo LDFLAGS: -lngap
#include "../asn/NGAP-PDU.h"
#include "../ngapIE.h"
#include "../decode.h"
#include "../encode.h"
#include "../ngapMsg.h"
*/
import "C"
import (
	models2 "source/skl6g/nf_services/amf/models"
	handler2 "source/skl6g/nf_services/amf/namf_communication/handler"
	"unsafe"
)

//just check amfuenagpid and ranuengapid
func HandleInitialContextSetupResponse(ran *models2.AMFRan, pdu unsafe.Pointer) {
	handler2.Logger.Info("utils/ngap/handler[NGAP]HandleInitialContextSetupResponse")
	if ran == nil {
		handler2.Logger.Error("[NGAP]ran is nil")
		return
	}
	msg := (*C.NGAP_PDU_t)(pdu)
	if msg == nil {
		handler2.Logger.Error("[NGAP]msg is nil")
		return
	}

	aMFUENGAPID := C.getInitialContextResponse_AMF_UE_NGAP_ID(msg)
	if aMFUENGAPID == nil {
		return
	}

	//todo: check AMFUENGAPID is in the list of AMFRAN

	rANUENGAPID := C.getInitialContextResponse_RAN_UE_NGAP_ID(msg)
	if rANUENGAPID == nil {
		return
	}
	ranUE := handler2.RANUEFindbyRANUENGAPID(ran, int64(*rANUENGAPID))
	if ranUE == nil {
		handler2.Logger.Error("[NGAP]InitialContextSetupResponse : Can not find the RAN UE")
		return
	}

	//todo: TS 38413 8.3.1.2 9.2.2.2 need deal with more values

	return
}
