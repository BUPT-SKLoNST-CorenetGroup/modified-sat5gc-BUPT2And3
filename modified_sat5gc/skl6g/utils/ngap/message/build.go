package message

/*
#cgo LDFLAGS: -lngap
#include "../asn/NGAP-PDU.h"
#include "../ngapIE.h"
#include "../ngapMsg.h"
#include "../asn/OCTET_STRING.h"
#include <stdlib.h>
long ** allocLongArray(int ln) { return (long**) malloc(ln * sizeof(long*)); }
uint8_t ** allocUint8Array(int ln) { return (uint8_t**) malloc(ln * sizeof(uint8_t*)); }

*/
import "C"
import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"source/skl6g/nf_services/amf/models"
	"source/skl6g/nf_services/amf/namf_communication/handler"
	"strconv"
	"strings"
	"unsafe"

	"go.uber.org/zap"
)

var flag int = 0

func BuildNGSetupResponse() ([]byte, error) {
	var amfName string = handler.AMFContext.Name // "AMF" for default
	var plmnidentity1 [1]C.struct_ngap_PLMNIDENTITY
	plmnidentity1[0].MCC = C.CString(handler.AMFContext.ServedGUAMIList[0].PlmnId.Mcc)
	plmnidentity1[0].MCCLen = 3
	plmnidentity1[0].MNCLen = 2
	plmnidentity1[0].MNC = C.CString(handler.AMFContext.ServedGUAMIList[0].PlmnId.Mcc)

	var tempID, _ = strconv.Atoi(handler.AMFContext.AmfId.AmfRegionId)
	var amfRegionID = [1]C.int{C.int(tempID)}
	tempID, _ = strconv.Atoi(handler.AMFContext.AmfId.AmfSetId)
	var amfSetID = [1]C.int{C.int(tempID)}
	tempID, _ = strconv.Atoi(handler.AMFContext.AmfId.AmfRegionId)
	var amfPointerID = [1]C.int{C.int(tempID)}
	var relativeAMFCapacity C.long = C.long(handler.AMFContext.RelativeCapacity)

	var plmnidentity2 [1]C.struct_ngap_PLMNIDENTITY
	plmnidentity2[0].MCC = C.CString(handler.AMFContext.PlmnSupportList[0].PlmnId.Mcc)
	plmnidentity2[0].MCCLen = 3
	plmnidentity2[0].MNCLen = 2
	plmnidentity2[0].MNC = C.CString(handler.AMFContext.PlmnSupportList[0].PlmnId.Mnc)

	//hardcode now
	var plmnSupport_sliceSupportLen = [1]C.int{2}
	var nssai1 C.struct_ngap_NSSAI
	nssai1.SST = C.CString("01")
	nssai1.SSTLen = 2
	nssai1.SD = C.CString("010203")
	nssai1.SDLen = 6

	var nssai2 C.struct_ngap_NSSAI
	nssai2.SST = C.CString("01")
	nssai2.SSTLen = 2
	nssai2.SD = C.CString("112233")
	nssai2.SDLen = 6

	var nssai = [2]C.struct_ngap_NSSAI{nssai1, nssai2}

	pdu := C.go_buildNGSetupResponse(C.CString(amfName), &plmnidentity1[0], &amfRegionID[0], &amfSetID[0], &amfPointerID[0], 1, relativeAMFCapacity, &plmnidentity2[0], 1, &plmnSupport_sliceSupportLen[0], &nssai[0])
	if pdu == nil {
		return nil, errors.New("go_buildNGSetupResponse error")
	}

	var length *C.long = new(C.long)

	buffer := C.EncodeWithLen(C.asn_DEF_NGAP_PDU, unsafe.Pointer(pdu), length)
	if buffer == nil {
		return nil, errors.New("encode error")
	}

	msg := C.GoBytes(unsafe.Pointer(buffer), *(*C.int)(unsafe.Pointer(length)))
	C.free(unsafe.Pointer(buffer))
	return msg, nil
}

func BuildInitialContextSetupRequest(ue *models.AMFUe, accessType models.AccessType, nasMsg []byte) ([]byte, error) {
	var amfUeNgapId C.long = C.long(ue.AmfUeNgapId)
	var ranUeNgapId C.ulong = C.ulong(ue.RanUeNgapId)

	var guami_plmnidentity C.ngap_PLMNIDENTITY
	guami_plmnidentity.MCC = C.CString(handler.AMFContext.ServedGUAMIList[0].PlmnId.Mcc)
	guami_plmnidentity.MCCLen = 3
	guami_plmnidentity.MNC = C.CString(handler.AMFContext.ServedGUAMIList[0].PlmnId.Mnc)
	guami_plmnidentity.MNCLen = 2

	tmpAmfRegionID, _ := strconv.Atoi(handler.AMFContext.AmfId.AmfRegionId)
	tmpAmfSetID, _ := strconv.Atoi(handler.AMFContext.AmfId.AmfSetId)
	tmpAmfPointer, _ := strconv.Atoi(handler.AMFContext.AmfId.AmfPointer)
	var guami_amfRegionID C.int = C.int(tmpAmfRegionID)
	var guami_amfSetID C.int = C.int(tmpAmfSetID)
	var guami_amfPointer C.int = C.int(tmpAmfPointer)

	//todo: get from AMFcontext,but just get the first now
	amfAllowedNssai := handler.AMFContext.AllowedNssai[0]

	var nssai1 C.struct_ngap_NSSAI
	tmpSST := strconv.Itoa(int(amfAllowedNssai.Sst))
	if len(tmpSST) == 1 {
		tmpSST = "0" + tmpSST
	}
	nssai1.SST = C.CString(tmpSST)
	nssai1.SSTLen = 2
	nssai1.SD = C.CString(amfAllowedNssai.Sd)
	nssai1.SDLen = 6
	var allowedNssai = [1]C.struct_ngap_NSSAI{nssai1}
	var allowedNssaiLen C.int = 1

	//hardcode now
	var NEA1 C.int = 0
	var NEA2 C.int = 0
	var NEA3 C.int = 0
	var NIA1 C.int = 0
	var NIA2 C.int = 0
	var NIA3 C.int = 0
	var EEA1 C.int = 0
	var EEA2 C.int = 0
	var EEA3 C.int = 0
	var EIA1 C.int = 0
	var EIA2 C.int = 0
	var EIA3 C.int = 0

	//hardcode now
	var securityKey = [32]C.uint8_t{0xb1, 0xbc, 0x97, 0xf5, 0x7f, 0x6e, 0x5e, 0xb4, 0x0a, 0xef, 0x75, 0x2c, 0xf3, 0x48, 0xd5,
		0x4f, 0x3d, 0xca, 0x4b, 0x35, 0xa1, 0x51, 0xbc, 0xfc, 0x34, 0x1c, 0x05, 0x44, 0xa0, 0xad,
		0x95, 0xc7}

	//hardcode now
	var plmnIdentity C.struct_ngap_PLMNIDENTITY
	if accessType == models.G3PP_ACCESS {
		plmnIdentity.MCC = C.CString("208")
		plmnIdentity.MCCLen = 3
		plmnIdentity.MNC = C.CString("93")
		plmnIdentity.MNCLen = 2
	}

	//masked IMEISV TS 38 413 9.3.1.54; TS 23 003 6.2; TS 23 501 5.9.3
	var maskedIMEISV C.uint64_t
	if ue.Pei != "" && strings.HasPrefix(ue.Pei, "imeisv") {
		imeisv := strings.TrimPrefix(ue.Pei, "imeisv-")
		imeisvHEX, err := hex.DecodeString(imeisv)
		if err != nil {
			handler.Logger.Error("[NGAP]decode IMEISV error")
		}
		buf := bytes.NewBuffer(imeisvHEX)
		var tmp uint64
		_ = binary.Read(buf, binary.BigEndian, &tmp)
		maskedIMEISV = C.uint64_t(tmp)
	}

	//nas pdu
	var nasPdu *C.char = (*C.char)(C.CBytes(nasMsg))

	pdu := C.go_buildInitialContextSetupRequest(amfUeNgapId,
		ranUeNgapId,
		guami_plmnidentity, guami_amfRegionID, guami_amfSetID, guami_amfPointer,
		&allowedNssai[0], allowedNssaiLen,
		NEA1, NEA2, NEA3, NIA1, NIA2, NIA3,
		EEA1, EEA2, EEA3, EIA1, EIA2, EIA3,
		&securityKey[0],
		plmnIdentity,
		maskedIMEISV,
		nasPdu, C.int(len(nasMsg)))
	if pdu == nil {
		return nil, errors.New("go_buildInitialContextSetupRequest error")
	}

	var length *C.long = new(C.long)

	buffer := C.EncodeWithLen(C.asn_DEF_NGAP_PDU, unsafe.Pointer(pdu), length)
	if buffer == nil {
		return nil, errors.New("encode error")
	}

	msg := C.GoBytes(unsafe.Pointer(buffer), *(*C.int)(unsafe.Pointer(length)))
	C.free(unsafe.Pointer(buffer))
	return msg, nil

}

func BuildDownLinkNasTransport(ue *models.AMFUe, nasMsg []byte) ([]byte, error) {
	var amfUeNgapId C.long = C.long(ue.AmfUeNgapId)
	var ranUeNgapId C.ulong = C.ulong(ue.RanUeNgapId)
	//nas pdu
	var nasPdu *C.char = (*C.char)(C.CBytes(nasMsg))
	pdu := C.go_buildDownlinkNASTransport(amfUeNgapId,
		ranUeNgapId,
		nasPdu, C.int(len(nasMsg)))
	if pdu == nil {
		return nil, errors.New("go_buildDownlinkNASTransport error")
	}

	var length *C.long = new(C.long)
	buffer := C.EncodeWithLen(C.asn_DEF_NGAP_PDU, unsafe.Pointer(pdu), length)
	if buffer == nil {
		return nil, errors.New("encode error")
	}
	msg := C.GoBytes(unsafe.Pointer(buffer), *(*C.int)(unsafe.Pointer(length)))
	C.free(unsafe.Pointer(buffer))
	return msg, nil
}

func BuildPDUSessionResourceSetupRequest(ue *models.AMFUe, nasMsg []byte) ([]byte, error) {

	handler.Logger.Info("message/build.go[NGAP]正在BuildPDUSessionResourceSetupRequest,nasMsg is " + hex.EncodeToString(nasMsg))
	//most hardcode now
	// 初始化一个 OCTET_STRING_t 结构
	var result *C.OCTET_STRING_t
	result = (*C.OCTET_STRING_t)(unsafe.Pointer(C.calloc(1, C.sizeof_OCTET_STRING_t)))
	// 硬编码传输层地址和 GTP-TEID
	var transportLayerAddress = [4]C.uint8_t{0x0a, 0xc8, 0xc8, 0x65} //hardcode now 10.200.200.101 UPF地址
	// var transportLayerAddress = [4]C.uint8_t{0x0a, 0x1d, 0xac, 0xe8} // 10.29.172.232
	// var transportLayerAddress = [4]C.uint8_t{0xc0, 0xa8, 0x01, 0xe9} // 10.29.172.232
	// var gtpTEID = [4]C.uint8_t{0, 0, 0, 2}
	var gtpTEID = [4]C.uint8_t{0, 0, 0, 1}

	// 硬编码 PDU 会话类型和 QoS 参数
	var pduSesssionType C.PDUSessionType_t = 0
	var qosFlowIdentifier [1]C.QosFlowIdentifier_t
	qosFlowIdentifier[0] = 0
	var fiveQi [1]C.FiveQI_t
	fiveQi[0] = 9
	var priorityLevelArp [1]C.PriorityLevelARP_t
	priorityLevelArp[0] = 15
	var preEmptionCapability [1]C.Pre_emptionCapability_t
	preEmptionCapability[0] = 0
	var preEmptionVulnerability [1]C.Pre_emptionVulnerability_t
	preEmptionVulnerability[0] = 0
	// 调用 C 函数构建 PDU 会话资源设置请求
	if C.buildPDUSessionResourceSetupRequestTransfer(result, &transportLayerAddress[0], &gtpTEID[0], pduSesssionType,
		&qosFlowIdentifier[0], &fiveQi[0], &priorityLevelArp[0], &preEmptionCapability[0], &preEmptionVulnerability[0], 1) < 0 {
		return nil, errors.New("buildPDUSessionResourceSetupRequestTransfer error")
	}

	// 设置 NGAP 消息头部
	var amfUeNgapId C.long = 1
	var ranUeNgapId C.ulong = 1
	if flag == 0 {
		amfUeNgapId = 1
		ranUeNgapId = 1
		flag = 1
	} else if flag == 1 {
		amfUeNgapId = 2
		ranUeNgapId = 2
	}
	var pduSessionId [1]C.long
	pduSessionId[0] = 1
	pDUSessionNAS_PDU := [1]*C.char{}                  //hardcode now    创建一个长度为1的 *C.char 类型的数组
	pDUSessionNAS_PDU[0] = (*C.char)(C.CBytes(nasMsg)) // 将 Go 语言中的字节切片 nasMsg 转换为 C 语言的字节数组，然后将其指针存储在这个数组中
	var nasLen [1]C.int                                //创建一个长度为1的 C.int 类型的数组
	nasLen[0] = C.int(len(nasMsg))                     //将 Go 语言中的字节切片 nasMsg 的长度转换为 C.int 类型，然后将其存储在这个数组中
	// 初始化并设置 NSSAI 结构
	var nssai1 *C.struct_ngap_NSSAI
	nssai1 = (*C.struct_ngap_NSSAI)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_ngap_NSSAI)))
	nssai1.SST = C.CString("01")
	nssai1.SSTLen = 2
	nssai1.SD = C.CString("010203")
	nssai1.SDLen = 6
	var snssai [1]C.struct_ngap_NSSAI
	snssai[0] = *nssai1 // 数组 snssai 包含一个 C.struct_ngap_NSSAI 元素，nssai1 指向的结构体赋值给 snssai 数组的第一个元素
	// 准备参数数组
	var array_transportLayerAddress = C.allocUint8Array(1)
	*array_transportLayerAddress = &transportLayerAddress[0] // 0x0a

	var array_gtpTEID = C.allocUint8Array(1)
	*array_gtpTEID = &gtpTEID[0]
	var array_pduSessionType [1]C.long
	array_pduSessionType[0] = pduSesssionType // var pduSesssionType C.PDUSessionType_t = 0

	var array_qosFlowIdentifier = C.allocLongArray(1)
	*array_qosFlowIdentifier = &qosFlowIdentifier[0] // qosFlowIdentifier[0] = 0

	var array_fiveQI = C.allocLongArray(1)
	*array_fiveQI = &fiveQi[0] // fiveQi[0] = 9

	var array_priorityLevelArp = C.allocLongArray(1)
	*array_priorityLevelArp = &priorityLevelArp[0] //priorityLevelArp[0] = 15

	var array_preEmptionCapability = C.allocLongArray(1)
	*array_preEmptionCapability = &preEmptionCapability[0] // preEmptionCapability[0] = 0

	var array_preEmptionVulnerability = C.allocLongArray(1)
	*array_preEmptionVulnerability = &preEmptionVulnerability[0] // preEmptionVulnerability[0] = 0
	var qosFlowSetupRequestLen C.int = 1
	var array_qosFlowSetupRequestLen [1]C.int
	array_qosFlowSetupRequestLen[0] = qosFlowSetupRequestLen // var qosFlowSetupRequestLen C.int = 1

	// 调用 Go 包装的 C 函数构建 NGAP PDU
	handler.Logger.Info("message/build.go[NGAP]正在BuildPDUSessionResourceSetupRequest", zap.Int64("amfUeNgapId", int64(amfUeNgapId)))
	handler.Logger.Info("message/build.go[NGAP]正在BuildPDUSessionResourceSetupRequest", zap.Int64("ranUeNgapId", int64(ranUeNgapId)))
	handler.Logger.Info("message/build.go[NGAP]正在BuildPDUSessionResourceSetupRequest", zap.Int64("pduSessionId[0]", int64(C.long(pduSessionId[0]))))
	// handler.Logger.Info("message/build.go[NGAP]正在BuildPDUSessionResourceSetupRequest", zap.String("pDUSessionNAS_PDU", C.GoString(pDUSessionNAS_PDU[0])))
	handler.Logger.Info("message/build.go[NGAP]正在BuildPDUSessionResourceSetupRequest", zap.Int64("nasLen[0]", int64(nasLen[0])))
	// handler.Logger.Info("message/build.go[NGAP]正在BuildPDUSessionResourceSetupRequest", zap.String("snssai", C.GoString(snssai[0])))

	pdu := C.go_buildPDUSessionResourceSetupRequest(amfUeNgapId, ranUeNgapId, &pduSessionId[0], &pDUSessionNAS_PDU[0], &nasLen[0],
		&snssai[0], array_transportLayerAddress, array_gtpTEID,
		&array_pduSessionType[0], array_qosFlowIdentifier, array_fiveQI,
		array_priorityLevelArp, array_preEmptionCapability,
		array_preEmptionVulnerability, &array_qosFlowSetupRequestLen[0], 1)
	if pdu == nil {
		return nil, errors.New("go_buildPDUSessionResourceSetupRequest error")
	}

	var length *C.long = new(C.long)

	buffer := C.EncodeWithLen(C.asn_DEF_NGAP_PDU, unsafe.Pointer(pdu), length)
	if buffer == nil {
		return nil, errors.New("encode error")
	}

	msg := C.GoBytes(unsafe.Pointer(buffer), *(*C.int)(unsafe.Pointer(length)))
	C.free(unsafe.Pointer(buffer))
	return msg, nil

}
