package ngap

/*
#cgo LDFLAGS: -lngap
#include "decode.h"
#include "ngapIE.h"
#include "asn/NGAP-PDU.h"
#include "asn/per_decoder.h"
#include "asn/asn_codecs.h"
#include "asn/asn_application.h"
*/
import "C"
import (
	"net"
	"reflect"
	models2 "source/skl6g/nf_services/amf/models"
	handler2 "source/skl6g/nf_services/amf/namf_communication/handler"
	handler3 "source/skl6g/utils/ngap/handler"
	"unsafe"
)


func Dispatch(conn net.Conn, msg []byte) {   // 接受一个网络连接和一个字节数组msg

	var ran *models2.AMFRan

	// 尝试通过连接conn查找AMFRan实例，如果未找到，则创建一个新的AMFRan实例，并将其添加到AMFContext的Ran映射中
	ran, included := findAMFRanByConn(conn)
	if !included {
		//
		ran := models2.AMFRan{RanID: &models2.GlobalRanNodeId{}, RANUe: make(map[int64]*models2.AMFUe)}
		ran.Conn = conn
		handler2.AMFContext.Ran[conn] = &ran
	}
	ran = handler2.AMFContext.Ran[conn]
	if len(msg) == 0 {
		//结束连接
		return
	}

	data := (*reflect.SliceHeader)(unsafe.Pointer(&msg)).Data
	pdu := C.decode(&C.asn_DEF_NGAP_PDU, (*C.uchar)(unsafe.Pointer(data)), (C.ulong)(len(msg)))

	// 调用C函数getPduPresent获取PDU的类型
	pduPresent := C.getPduPresent(pdu)


	switch pduPresent {
	case 1: // NGAP_PDU_Present_InitiatingMessage
		procedureCode := C.getInitiatingMessageProcedureCode(pdu)
		switch procedureCode {
		case ProcedureCodeNGSetup:
			handler3.HandleNGSetupRequest(ran, (unsafe.Pointer(pdu)))
		case ProcedureCodeInitialUEMessage:
			handler3.HandleInitialUEMessage(ran, (unsafe.Pointer(pdu)))
		case ProcedureCodeUplinkNASTransport:
			handler3.HandleUplinkNASTransport(ran, (unsafe.Pointer(pdu)))
		}
	case 2: //NGAP_PDU_Present_SuccessfulOutcome
		procedureCode := C.getSuccessfulOutcomeProcedureCode(pdu)
		switch procedureCode {
		case ProcedureCodeInitialContextSetup:
			handler3.HandleInitialContextSetupResponse(ran, (unsafe.Pointer(pdu)))
		case ProcedureCodePDUSessionResourceSetup:
			handler3.HandlePDUSessionResourceSetupResponse(ran, (unsafe.Pointer(pdu)))
		}
	}
	C.FreeNGAPPDU(C.asn_DEF_NGAP_PDU, pdu)
}

func findAMFRanByConn(conn net.Conn) (*models2.AMFRan, bool) {
	if result, included := handler2.AMFContext.Ran[conn]; included  {
		return result, true
	}
	return nil, false
}
