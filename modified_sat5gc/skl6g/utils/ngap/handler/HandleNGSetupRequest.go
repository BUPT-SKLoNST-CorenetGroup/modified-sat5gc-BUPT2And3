package handler

/*
#cgo LDFLAGS: -lngap
#include "../asn/NGAP-PDU.h"
#include "../ngapIE.h"
#include "../ngapMsg.h"
#include <stdlib.h>
*/
import "C"
import (
	models2 "source/skl6g/nf_services/amf/models"
	"source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/ngap/message"
	"unsafe"
)

func HandleNGSetupRequest(ran *models2.AMFRan, pdu unsafe.Pointer) {
	handler.Logger.Info("HandleNGSetupRequest")
	if ran == nil {
		handler.Logger.Error("[NGAP]ran is nil")
		return
	}
	msg := (*C.NGAP_PDU_t)(pdu)
	if msg == nil {
		handler.Logger.Error("[NGAP]msg is nil")
	}

	globalGNBIDPlmnIdentity := C.getNGSetupRequest_GlobalGNBID_PLMNIdentity(msg)
	if globalGNBIDPlmnIdentity == nil {
		handler.Logger.Error("[NGAP]globalGNB_ID_plmnIdentity is nil")
		return
	}

	globalgGNBIDGnbid := C.getNGSetupRequest_GlobalGNBID_gnbId(msg)
	if globalgGNBIDGnbid == nil {
		handler.Logger.Error("[NGAP]globalGNB_ID_gnbID is nil")
		return
	}

	rANNodeName := C.getNGSetupRequest_RANNodeName_ranNodeName(msg)
	if rANNodeName == nil {
		handler.Logger.Error("[NGAP]ranNodeName is nil")
		return
	}

	defaultPagingDRX := C.getNGSetupRequest_PagingDRX_pagingDRX(msg)
	if defaultPagingDRX == nil {
		handler.Logger.Error("[NGAP]defaultPagingDRX is nil")
		return
	}

	supportedTAList := C.getNGSetupRequest_SupportedTAList(msg)
	if supportedTAList == nil {
		handler.Logger.Error("[NGAP]supportedTAList is nil")
		println("err: supportedTAList is nil")
		return
	}
	if !addSupportTAList2Ran(ran, supportedTAList) {
		handler.Logger.Error("[NGAP]add SupportTAList to ran context failed")
		return
	}

	ran.RanNodeName = C.GoStringN((*C.char)(unsafe.Pointer(rANNodeName.buf)),(C.int)(rANNodeName.size))

	ran.RanID.GNbId.GNBValue = C.GoStringN((*C.char)(unsafe.Pointer(globalgGNBIDGnbid.buf)), (C.int)(globalgGNBIDGnbid.size))
	bitLength := (int32)(globalgGNBIDGnbid.size * 8) - (int32)(globalgGNBIDGnbid.bits_unused)
	ran.RanID.GNbId.BitLength = bitLength


	//todo: TS 38.412 8.7.1.4 Abnormal Conditions
	if true {
		message.SendNGSetupResponse(ran)
	}
}

//todo: add supportTAList
func addSupportTAList2Ran(ran *models2.AMFRan, supportedTAList *C.SupportedTAList_t) bool {
	return true
}



