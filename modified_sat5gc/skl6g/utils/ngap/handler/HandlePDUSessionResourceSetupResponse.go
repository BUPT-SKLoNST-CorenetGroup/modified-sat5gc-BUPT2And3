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
	models3 "source/skl6g/nf_services/amf/models"
	handler2 "source/skl6g/nf_services/amf/namf_communication/handler"
	models2 "source/skl6g/nf_services/smf/models"
	"strconv"
	"unsafe"
)

func HandlePDUSessionResourceSetupResponse(ran *models3.AMFRan, pdu unsafe.Pointer) {
	handler2.Logger.Info("[NGAP]HandlePDUSessionResourceSetupResponse")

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
		handler2.Logger.Error("[NGAP]AMFUENGAPID is nil")
		return
	}

	//todo: check if AMFUENGAPID in amfran

	rANUENGAPID := C.getInitialContextResponse_RAN_UE_NGAP_ID(msg)
	if rANUENGAPID == nil {
		handler2.Logger.Error("[NGAP]RANUENGAPID is nil")
		return
	}
	ranUE := handler2.RANUEFindbyRANUENGAPID(ran, int64(*rANUENGAPID))
	if ranUE == nil {
		handler2.Logger.Error("[NGAP]PDUSessionResourceSetupResponse : Can not find the RAN UE")
	}

	if ranUE != nil {
		handler2.Logger.Debug("[NGAP]PDUSessionResourceSetupResponse: RAN UE NGAP ID = " + strconv.Itoa(int(ranUE.RanUeNgapId)))
		pDuSessionResourceSetupListSUResCount := int(C.getPDUSessionResourceSetupResponse_PDUSessionResourceSetupListSURes_count(msg))
		if pDuSessionResourceSetupListSUResCount != 0 {
			handler2.Logger.Info("[NGAP]Send PDUSessionResourceSetupResponseTransfer to SMF")
			for i:=0; i< pDuSessionResourceSetupListSUResCount; i++ {
				pDUSessionResourceSetupResponseTransfer := C.getPDUSessionResourceSetupResponse_pDUSessionResourceSetupResponseTransfer(msg, C.int(i))
				pDUSessionID := C.getPDUSessionResourceSetupResponse_PDUSessionID(msg, C.int(i))

				PDUSessionResourceSetupResponseTransfer := C.GoStringN((*C.char)(unsafe.Pointer(pDUSessionResourceSetupResponseTransfer.buf)),(C.int)(pDUSessionResourceSetupResponseTransfer.size))
				PDUSessionID := int32(*pDUSessionID)
				err := handler2.HandleUpdateSMContext(*ranUE, models2.PDU_RES_SETUP_RSP, PDUSessionResourceSetupResponseTransfer, PDUSessionID)
				if err != nil {
					handler2.Logger.Error("[NGAP]HandleUpdateSMContext error : " + err.Error())
					return
				}
			}

		}
	}
	return
}
