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
	"source/skl6g/utils/nas"
	"strconv"
	"unsafe"
)
func HandleInitialUEMessage(ran *models2.AMFRan, pdu unsafe.Pointer) {
	handler2.Logger.Info("utils/ngap/handler[amf]HandleInitialUEMessage")
	if ran == nil {
		handler2.Logger.Error("[NGAP]ran is nil")
		return
	}
	msg := (*C.NGAP_PDU_t)(pdu)
	if msg == nil {
		handler2.Logger.Error("[NGAP]msg is nil")
		return
	}

	rANUENGAPID := C.getInitialUEMessage_RAN_UE_NGAP_ID(msg)
	if rANUENGAPID == nil {
		handler2.Logger.Error("[NGAP]RAN_UE_NGAP_ID is nil")
	}
	ranuengapid := int64(*rANUENGAPID)
	handler2.Logger.Info("utils/ngap/handler[amf]ranuengapid is " + strconv.FormatInt(int64(ranuengapid), 10))
	ranUE := handler2.RANUEFindbyRANUENGAPID(ran, ranuengapid)

    //todo: ranUE in ran but not in AMFue, release ranUE and rebuild it.
	
	if ranUE == nil {
		var err error
		ranUE, err = handler2.NewRANUE(ran, ranuengapid)    //ranUE 的类型是 *models.AMFUe
		nas.InitUEFSM(ranUE)
		if err != nil {
			handler2.Logger.Error("[NGAP] newRANUE Error: "+err.Error())
		}
		//todo: deal with other optional values
	}

	handler2.Logger.Info("utils/ngap/handler[amf]ranUE.Suci is " + ranUE.Suci + strconv.FormatInt(int64(ranuengapid), 10))
	handler2.Logger.Info("utils/ngap/handler[amf]ranUE.Supi is " + ranUE.Supi + strconv.FormatInt(int64(ranuengapid), 10))
	handler2.Logger.Info("utils/ngap/handler[amf]ranUE.RanUeNgapId is " + strconv.FormatInt(int64(ranUE.RanUeNgapId), 10))
	//todo: update UserLocationInformation

	rRCEstablishmentCause := C.getInitialUEMessage_RRCEstablishmentCause(msg)
	if rRCEstablishmentCause != nil {
		ranUE.RRCEstalishmentCause = strconv.Itoa(int(*rRCEstablishmentCause))
		handler2.Logger.Info("[NGAP]Initial UE Message: rrc establishment cause is "+ ranUE.RRCEstalishmentCause)
	}

	uEcontextRequest := C.getInitialUEMessage_UEContextRequest(msg)
	if uEcontextRequest != nil {
		handler2.Logger.Info("Trigger initial Context Setup Procedure")
		ranUE.UeContextRequest = true
	} else {
		ranUE.UeContextRequest = false
	}

	//todo: storage intialUEMessage



	nASPDU := C.getInitialUEMessage_NAS_PDU(msg)
	if nASPDU == nil {
		handler2.Logger.Error("[NGAP]Initial UE Message: lack of NAS PDU")
	} else {
		var procedureCode C.int = 15
		nas.HandleNAS(ranUE, unsafe.Pointer(&procedureCode), C.GoBytes(unsafe.Pointer(nASPDU.buf), C.int(nASPDU.size)))
	}
}
