package message

/*
#cgo LDFLAGS: -lnas
#include "../nasMessage.h"
#include "../nasEncode.h"
*/
import "C"
import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"source/skl6g/nf_services/amf/models"
	AMFHandler "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas/milenage"
	"source/skl6g/utils/nas/utils"
	"unsafe"
)

func BuildRegistrationAccept(ue *models.AMFUe, accessType models.AccessType) ([]byte, int, error) {
	var registrationAccept *C.struct_MessageRegistrationAccept
	registrationAccept = (*C.struct_MessageRegistrationAccept)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_MessageRegistrationAccept)))
	registrationAccept.extendedProtocolDiscriminator = C.MOBILITY_MANAGEMENT_MESSAGES
	registrationAccept.securityHeaderType = C.NOT_PROTECTED
	registrationAccept.messageType = C.REGISTRATION_ACCEPT

	//设置registrationResult
	var registrationResult *C.struct_FiveGSRegistrationResult
	registrationResult = (*C.struct_FiveGSRegistrationResult)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_FiveGSRegistrationResult)))
	registrationResult.ieId = 0x00 //不应该有这个值啊？！
	registrationResult.length = (*C.uint8_t)(unsafe.Pointer(C.calloc(1, C.sizeof_uint8_t)))
	*registrationResult.length = 0x01
	registrationResult.smsstatus = C.SMS_NOT_ALLOWED //todo SMS相关的目前都是not Supported
	if accessType == models.G3PP_ACCESS {
		registrationResult.resultVal = 0x01
	} else if accessType == models.NON_3_GPP_ACCESS {
		registrationResult.resultVal = 0x02
	}
	registrationAccept.fiveGSRegistrationResult = registrationResult

	//设置5GS mobile identity
	var mobileIdentity *C.struct_FiveGSMobileIdentity
	mobileIdentity = (*C.struct_FiveGSMobileIdentity)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_FiveGSMobileIdentity)))
	mobileIdentity.ieId = C.FIVEGS_MOBILE_IDENTITY
	mobileIdentity.supiFormat = C.IMSI //todo 其实是需要判断的
	if ue.Guti.Tmsi != "" {            //if guti is not null
		mobileIdentity.typeIdentity = C.FIVEG_GUTI
		mobileIdentity.mcc = C.uint16_t(utils.SetMCC(ue.Guti.PlmnId.Mcc, ue.Guti.PlmnId.Mnc))                        //类型转换 uint16
		mobileIdentity.mnc = C.uint16_t(utils.SetMNC(ue.Guti.PlmnId.Mcc, ue.Guti.PlmnId.Mnc))                        //类型转换 uint16
		mobileIdentity.amfRegionID = C.uint8_t(utils.SetAMFRegionId(ue.Guti.AmfId.AmfRegionId))                      //类型转换
		mobileIdentity.amfSetID = C.uint16_t(utils.SetAMFSetId(ue.Guti.AmfId.AmfSetId, ue.Guti.AmfId.AmfPointer))    //类型转换
		mobileIdentity.amfPointer = C.uint8_t(utils.SetAMFPointer(ue.Guti.AmfId.AmfPointer, ue.Guti.AmfId.AmfSetId)) //类型转换
		mobileIdentity.fivegTMSI = C.uint32_t(utils.SetTmsi(ue.Guti.Tmsi))                                           //类型转换
	} else {
		AMFHandler.Logger.Error("[NAS]Unsupported build type")
	}
	mobileIdentity.length = (*C.uint8_t)(unsafe.Pointer(C.calloc(1, C.sizeof_uint8_t)))
	*mobileIdentity.length = 0x0b
	registrationAccept.fiveG_GUTI = mobileIdentity

	//TAI List
	if len(ue.RegistrationArea) >= 0 { //todo 判断逻辑应该是>0, 使用ngap中gnb传送的loacation地址作为Registration Area
		//todo 暂时是写死的，需要修改
		var taiList *C.struct_FiveGSTrackingAreaIdentityList
		taiList = (*C.struct_FiveGSTrackingAreaIdentityList)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_FiveGSTrackingAreaIdentityList)))
		taiList.ieId = C.FIVEGS_TRACKING_AREA_IDENTITY_LIST
		taiList.listElementType = C.NON_CONSECUTIVE_TAC_LIST_FOR_ONE_PLMN_OR_SNPN
		taiList.elementNum = 0x00
		taiList.mcc = C.uint32_t(utils.SetMCC(ue.Guti.PlmnId.Mcc, ue.Guti.PlmnId.Mnc)) //类型转换 uint32
		taiList.mnc = C.uint32_t(utils.SetMNC(ue.Guti.PlmnId.Mcc, ue.Guti.PlmnId.Mnc)) //类型转换 uint32
		taiList.tai = 0x0051
		taiList.length = (*C.uint8_t)(unsafe.Pointer(C.calloc(1, C.sizeof_uint8_t)))
		*taiList.length = 0x05
		registrationAccept.TAIlist = taiList
	}

	//Allowed Nssai
	if len(ue.AllowedNssai.AllowedSnssaiList) > 0 { //todo 目前是写死的
		var allowedNssai *C.struct_NSSAI
		allowedNssai = (*C.struct_NSSAI)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_NSSAI)))
		allowedNssai.ieId = C.ALLOWED_NSSAI
		allowedNssai.SSNASI = 0x01010203
		allowedNssai.S_length = 0x04
		allowedNssai.length = (*C.uint8_t)(unsafe.Pointer(C.calloc(1, C.sizeof_uint8_t)))
		*allowedNssai.length = 0x01
		registrationAccept.selecedNSSAI = allowedNssai
	}

	//GPRS Timer 3 - T3512 value
	if accessType == models.G3PP_ACCESS && ue.T3512Value != 0 {
		//todo 目前是写死的
		var GPRST3512Value *C.struct_GPRSTimer2
		GPRST3512Value = (*C.struct_GPRSTimer2)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_GPRSTimer2)))
		GPRST3512Value.ieId = 0x5e
		GPRST3512Value.val = 0x06 //十分钟为单位
		GPRST3512Value.length = (*C.uint8_t)(unsafe.Pointer(C.calloc(1, C.sizeof_uint8_t)))
		*GPRST3512Value.length = 0x01
		registrationAccept.T3512 = GPRST3512Value
	}

	//GPRS Timer 2 - T3502 value
	if ue.T3502Value != 0 {
		//todo 目前是写死的
		var GPRST3502Value *C.struct_GPRSTimer2
		GPRST3502Value = (*C.struct_GPRSTimer2)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_GPRSTimer2)))
		GPRST3502Value.ieId = 0x16
		GPRST3502Value.val = 0x2c //1秒为单位
		GPRST3502Value.length = (*C.uint8_t)(unsafe.Pointer(C.calloc(1, C.sizeof_uint8_t)))
		*GPRST3502Value.length = 0x01
		registrationAccept.T3502 = GPRST3502Value
	}

	var encodeBuf *C.struct_EncodeBuffer
	encodeBuf = (*C.struct_EncodeBuffer)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_EncodeBuffer)))
	//C.messageRegistrationAcceptEncode(encodeBuf, registrationAccept) //Encode planMsg
	//todo 判断是否需要security header
	//构造security protected message
	var secureMessage *C.struct_SecureNasMessage
	secureMessage = (*C.struct_SecureNasMessage)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_SecureNasMessage)))
	secureMessage.extendedProtocolDiscriminator = C.MOBILITY_MANAGEMENT_MESSAGES
	secureMessage.securityHeaderType = C.INTEGRITY_PROTECTED_AND_CIPHERED
	secureMessage.sequenceNumber = 0x01
	// secureMessage.messageAuthenticationCode = 0x43b81cd7
	secureMessage.messageType = C.REGISTRATION_ACCEPT
	secureMessage.plainNasMessage = unsafe.Pointer(registrationAccept)

	sqnFile, err := os.OpenFile("../../../config/sqntmp.txt", os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		fmt.Println("open sqn file failed, err:", err)
	}
	defer sqnFile.Close()

	buf := bufio.NewReader(sqnFile)
	sqnString, err := buf.ReadString('\n')
	fmt.Println("sqnString: ", sqnString)
	// sqn, _ := hex.DecodeString(sqnString)
	fmt.Println("In BuildSecurityModeCommand, sqnTmp = ", sqnString)
	_, KnasIntstr, _, _ := milenage.Kenckint(sqnString)
	// KnasIntstr := "f1e5d8d7b9c6a7f8f1e5d8d7b9c6a7f8"
	C.secureMessageEncode(encodeBuf, secureMessage, C.CString(KnasIntstr))

	var pduLen = int(encodeBuf.len)
	return C.GoBytes(unsafe.Pointer(&encodeBuf.buffer), C.int(pduLen)), pduLen, nil

	//tmp := []byte{0x01, 0x02}
	//return tmp, nil
}

func BuildDLNasTransport(ue *models.AMFUe, messageType utils.MessageType, args ...interface{}) ([]byte, int, error) {

	switch messageType {
	case utils.PDUSessionEstablishmentAccept:
		{
			nasMsg := args[0].([]byte)
			// pduSessionId := args[0].(int)
			// //payloadContainerType := args[1].(utils.PayloadContainer)
			// //n1MessageContainer := args[2].(models.N1MessageContainer)
			// var messagePDUSessionEstablishmentAccept *C.struct_MessageDLNASTransport
			// messagePDUSessionEstablishmentAccept = (*C.struct_MessageDLNASTransport)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_MessageDLNASTransport)))
			// messagePDUSessionEstablishmentAccept.extendedProtocolDiscriminator = C.MOBILITY_MANAGEMENT_MESSAGES
			// messagePDUSessionEstablishmentAccept.securityHeaderType = C.NOT_PROTECTED
			// messagePDUSessionEstablishmentAccept.messageType = C.DL_NAS_TRANSPORT
			// messagePDUSessionEstablishmentAccept.payloadContainerType = C.N1_SM_INFORMATION

			// var payloadContainer *C.struct_PayloadContainer
			// payloadContainer = (*C.struct_PayloadContainer)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_PayloadContainer)))
			// payloadContainer.length = 0x45

			// var containerPDUSessionEstablishmentAccept *C.struct_MessagePDUSessionEstablishmentAccept
			// containerPDUSessionEstablishmentAccept = (*C.struct_MessagePDUSessionEstablishmentAccept)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_MessagePDUSessionEstablishmentAccept)))
			// containerPDUSessionEstablishmentAccept.extendedProtocolDiscriminator = C.SESSION_MANAGEMENT_MESSAGES
			// containerPDUSessionEstablishmentAccept.pduSessionID = C.uint8_t(pduSessionId)
			// containerPDUSessionEstablishmentAccept.pti = 0x01
			// containerPDUSessionEstablishmentAccept.messageType = C.PDU_SESSION_ESTABLISHMENT_ACCEPT
			// containerPDUSessionEstablishmentAccept.sscModeValue = C.SSC1

			// //pduSessionType
			// var pduSessionType *C.struct_PDUSessionType
			// pduSessionType = (*C.struct_PDUSessionType)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_PDUSessionType)))

			// //pduSessionType.pduSessionTypeIEI = 134//不能直接用IEI，包里面没有，所以要填0
			// pduSessionType.pduSessionTypeIEI = 0x00
			// pduSessionType.pduSessionTypeValue = C.IPV4

			// //authorizedQoSRules
			// var authorizedQoSRules *C.struct_AuthorizedQoSRules
			// authorizedQoSRules = (*C.struct_AuthorizedQoSRules)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_AuthorizedQoSRules)))
			// authorizedQoSRules.length = 0x09 //写死

			// //qosRules
			// var qosRules *C.struct_QoSRules
			// qosRules = (*C.struct_QoSRules)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_QoSRules)))
			// authorizedQoSRules.qosRules = qosRules
			// qosRules.qosRuleIdentifier = 0x01
			// qosRules.length = 0x06
			// qosRules.ruleOperationCode = C.CREATE_NEW_QoS_RULE
			// qosRules.dqr = C.THE_DEFAULT_QoS_RULE
			// qosRules.numberPacketFilters = 0x01

			// var packetFilter *C.struct_PacketFilter
			// packetFilter = (*C.struct_PacketFilter)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_PacketFilter)))
			// packetFilter.packetFilterDirection = C.BIDIRECTIONAL
			// packetFilter.packetFilterIdentifier = 0x01
			// packetFilter.length = 0x01
			// packetFilter.packetFilterComponent = C.MATCH_ALL_TYPE
			// qosRules.packetfilter = packetFilter
			// qosRules.QoSRulePrecedence = 0xff
			// qosRules.segeretion = C.SEGERETION_NOT_REQUESTED
			// qosRules.qfi = C.QFI9

			// //sessionAMBR
			// var sessionAMBR *C.struct_SessionAMBR
			// sessionAMBR = (*C.struct_SessionAMBR)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_SessionAMBR)))
			// sessionAMBR.sessionAMBRIEI = 0x00 //这里不用IEI，因为包里面不存在，故置为0
			// sessionAMBR.length = 0x06
			// sessionAMBR.unitDownlink = C.VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_1KBPS
			// sessionAMBR.sessionAMBRDownlink = 0x03e8
			// sessionAMBR.unitUplink = C.VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_1KBPS
			// sessionAMBR.sessionAMBRUplink = 0x03e8

			// //fivegsmcause
			// var fivegsmcause *C.struct_FiveGSMCause
			// fivegsmcause = (*C.struct_FiveGSMCause)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_FiveGSMCause)))
			// fivegsmcause.fiveGSMCIEI = 0x59
			// fivegsmcause.fiveG_SMCause = C.SMC_PDU_SESSION_TYPE_IPV4_ONLY_ALLOWED

			// //pduAddress
			// var pduAddress *C.struct_PDUAddress
			// pduAddress = (*C.struct_PDUAddress)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_PDUAddress)))
			// pduAddress.pduAddressIEI = 0x29
			// pduAddress.length = 0x05
			// pduAddress.pduSessionType = C.IPV4
			// pduAddress.pduAddressInformation = 0x3c3c0001

			// //snssai
			// var snssai *C.struct_SNSSAI
			// snssai = (*C.struct_SNSSAI)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_SNSSAI)))
			// snssai.snssaiIEI = 0x22
			// snssai.lengthofSNNASI = C.SST_AND_SD
			// snssai.sstValue = 0x01010203

			// //qosFlowDescription
			// var qosFlowDescription *C.struct_QoSFlowDescription
			// qosFlowDescription = (*C.struct_QoSFlowDescription)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_QoSFlowDescription)))
			// qosFlowDescription.qosFlowDescriptionIEI = 0x79
			// qosFlowDescription.length = 0x0006

			// //qosFlowDescriptionUnit
			// var qosFlowDescriptionUnit *C.struct_QoSFlowDescriptionUnit
			// qosFlowDescriptionUnit = (*C.struct_QoSFlowDescriptionUnit)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_QoSFlowDescriptionUnit)))
			// qosFlowDescription.qosFlowDescriptionUnit = qosFlowDescriptionUnit
			// qosFlowDescriptionUnit.qfi = C.QFI9
			// qosFlowDescriptionUnit.operationcode = C.CREATE_NEW_QoS_FLOW_DESCRIPTION
			// qosFlowDescriptionUnit.evalue = C.INCLUDED_OR_NOT_INCLUDED_IN_CREATE_AND_DELETE_OR_REPLACEMENT_IN_MODIFY
			// qosFlowDescriptionUnit.parameterNumber = 0x01

			// var parameterList *C.struct_ParameterList
			// parameterList = (*C.struct_ParameterList)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_ParameterList)))
			// qosFlowDescriptionUnit.parameterList = parameterList
			// parameterList.parameterIdentifier = 0x01
			// parameterList.length = 0x01
			// var parameterContent C.uint8_t = 0x09
			// parameterList.parameterContent = &parameterContent

			// //protocolConfigurationOptions
			// var protocolConfigurationOptions *C.struct_ExtendedProtocolConfigurationOptions
			// protocolConfigurationOptions = (*C.struct_ExtendedProtocolConfigurationOptions)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_ExtendedProtocolConfigurationOptions)))
			// protocolConfigurationOptions.IEI = 0x7b
			// protocolConfigurationOptions.length = 0x0008
			// protocolConfigurationOptions.configurationProtocol = C.FOR_USE_WITH_IP
			// protocolConfigurationOptions.protocolID = 0x000d
			// protocolConfigurationOptions.idLength = 0x04
			// protocolConfigurationOptions.idContent = 0x08080808

			// //dnn
			// var dnn *C.struct_DNN
			// dnn = (*C.struct_DNN)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_DNN)))
			// dnn.DNNIEI = 0x25
			// dnn.DNNLength = 0x09
			// dnn.DNNValue = 0x08696e7465726e65
			// dnn.DNNValueLast = 0x74

			// containerPDUSessionEstablishmentAccept.pduSessionType = pduSessionType
			// containerPDUSessionEstablishmentAccept.authorizedQoSRules = authorizedQoSRules
			// containerPDUSessionEstablishmentAccept.sessionAMBR = sessionAMBR
			// containerPDUSessionEstablishmentAccept.fivegsmcause = fivegsmcause
			// containerPDUSessionEstablishmentAccept.pduAddress = pduAddress
			// containerPDUSessionEstablishmentAccept.snssai = snssai
			// containerPDUSessionEstablishmentAccept.qosFlowDescription = qosFlowDescription
			// containerPDUSessionEstablishmentAccept.protocolConfigurationOptions = protocolConfigurationOptions
			// containerPDUSessionEstablishmentAccept.dnn = dnn

			// payloadContainer.containerPDUSessionEstablishmentAccept = containerPDUSessionEstablishmentAccept

			// var pduSessionIdentity *C.struct_PDUSessionIdentity
			// pduSessionIdentity = (*C.struct_PDUSessionIdentity)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_PDUSessionIdentity)))
			// pduSessionIdentity.PDUSessionIEI = 0x12
			// pduSessionIdentity.PDUSessionValue = 0x01

			// messagePDUSessionEstablishmentAccept.payloadContainer = payloadContainer
			// messagePDUSessionEstablishmentAccept.pduSessionIdentity = pduSessionIdentity

			// var encodeBuf *C.struct_EncodeBuffer
			// encodeBuf = (*C.struct_EncodeBuffer)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_EncodeBuffer)))
			// //C.messageRegistrationAcceptEncode(encodeBuf, registrationAccept) //Encode planMsg
			// //todo 判断是否需要security header
			// //构造security protected message
			// var secureMessage *C.struct_SecureNasMessage
			// secureMessage = (*C.struct_SecureNasMessage)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_SecureNasMessage)))
			// secureMessage.extendedProtocolDiscriminator = C.MOBILITY_MANAGEMENT_MESSAGES
			// secureMessage.securityHeaderType = C.INTEGRITY_PROTECTED_AND_CIPHERED
			// secureMessage.sequenceNumber = 0x02
			// secureMessage.messageAuthenticationCode = 0x331fd6b9
			// AMFHandler.Logger.Info("[NAS]secureMessage.messageAuthenticationCode = 0x331fd6b9")
			// secureMessage.messageType = C.PDU_SESSION_ESTABLISHMENT_ACCEPT
			// secureMessage.plainNasMessage = unsafe.Pointer(messagePDUSessionEstablishmentAccept)

			// _, KnasIntstr, _, _ := milenage.Kenckint(sqnTmp)
			// // KnasIntstr := "f1e5d8d7b9c6a7f8f1e5d8d7b9c6a7f8"
			// C.secureMessageEncode(encodeBuf, secureMessage, C.CString(KnasIntstr))

			// pduLen := int(encodeBuf.len)
			// return C.GoBytes(unsafe.Pointer(&encodeBuf.buffer), C.int(pduLen)), pduLen, nil
			fmt.Print("NAS: PDU Session Establishment Accept\n")
			for _, y := range nasMsg {
				if y < 16 {
					fmt.Printf("%x", 0)
				}
				fmt.Printf("%x", uint(y))
			}
			fmt.Println()
			return nasMsg, len(nasMsg), nil
		}

	}
	return nil, 0, nil
}

func BuildAuthenticationRequest(ue *models.AMFUe, accessType models.AccessType) ([]byte, int, error) {
	var authenticationRequest *C.struct_MessageAuthenticationRequest
	authenticationRequest = (*C.struct_MessageAuthenticationRequest)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_MessageAuthenticationRequest)))
	authenticationRequest.extendedProtocolDiscriminator = C.MOBILITY_MANAGEMENT_MESSAGES
	authenticationRequest.securityHeaderType = C.NOT_PROTECTED
	authenticationRequest.messageType = C.AUTHENTICATION_REQUEST
	authenticationRequest.ngKSI = 0x00

	//abba
	var abba *C.struct_ABBA
	abba = (*C.struct_ABBA)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_ABBA)))
	abba.ieId = 0x00 //
	abba.length = (*C.uint8_t)(unsafe.Pointer(C.calloc(1, C.sizeof_uint8_t)))
	*(abba.length) = 0x02
	abba.abba = 0x0000 //?C.uint8_t(ue.ABBA)
	authenticationRequest.abba = abba

	//authenticationParameterRAND
	var authenticationParameterRAND *C.struct_AuthenticationParameterRAND
	authenticationParameterRAND = (*C.struct_AuthenticationParameterRAND)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_AuthenticationParameterRAND)))
	authenticationParameterRAND.ieId = C.AUTHENTICATION_PARAMETER_RAND
	authenticationParameterRAND.rand1 = 0xa78e3f8e04feaa84 //修改0xa78e3f8e04feaa84
	authenticationParameterRAND.rand2 = 0x723299f140bc56d3 //修改0x723299f140bc56d3
	authenticationRequest.authenticationParameterRAND = authenticationParameterRAND

	//authenticationParameterAUTN
	k, _ := hex.DecodeString("12345678123456781234567812345678")
	op, _ := hex.DecodeString("4DC34FD479D23E5D173871C6C997B5E3")
	rand, _ := hex.DecodeString("a78e3f8e04feaa84723299f140bc56d3")
	amf, _ := hex.DecodeString("8000")
	// sqn,_ := hex.DecodeString("d434c33e49d5")
	sqnFile, err := os.OpenFile("sqn.txt", os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		fmt.Println("open sqn file failed, err:", err)
	}
	defer sqnFile.Close()

	buf := bufio.NewReader(sqnFile)
	sqnString, err := buf.ReadString('\n')
	if err != nil {
		fmt.Println("read sqn file failed, err:", err)
	}
	fmt.Println("sqnString: ", sqnString)
	sqn, _ := hex.DecodeString(sqnString)

	// write to sqnTmp.txt
	sqntmpFile, _ := os.OpenFile("../../../config/sqntmp.txt", os.O_RDWR|os.O_CREATE, 0666)
	defer sqntmpFile.Close()
	err = os.Truncate(sqntmpFile.Name(), 0)
	if err != nil {
		fmt.Println("Failed to truncate file", err)
	}
	sqntmpFile.WriteString(hex.EncodeToString(sqn) + "\n")
	sqnFile.Close()

	// utils.SqnTmp = sqnString
	// fmt.Println("config.sqnTmp: ", utils.SqnTmp)

	opc := milenage.CalculateOpc(k, op)
	ak := make([]byte, 6)
	_ = milenage.F2345(opc, k, rand, nil, nil, nil, ak, nil)
	ak_x := hex.EncodeToString(ak)
	opc_x := hex.EncodeToString(opc)
	fmt.Println("ak_x = ", ak_x)   // [209 72 1 4 88 3] 正确
	fmt.Println("opc_x = ", opc_x) // [254 178 190 200 205 4 89 150 203 163 106 156 63 162 216 155] 正确
	sqnXorAk := make([]byte, 6)
	sqnFromXor := make([]byte, 6)
	for i := 0; i < 6; i++ {
		sqnXorAk[i] = sqn[i] ^ ak[i]
	}
	// 随便加
	for i := 0; i < 6; i++ {
		sqnFromXor[i] = sqnXorAk[i] ^ ak[i]
	}
	sqn_x := hex.EncodeToString(sqn)
	sqnXorAk_x := hex.EncodeToString(sqnXorAk)
	sqnFromXor_x := hex.EncodeToString(sqnFromXor)
	fmt.Println("sqn_x = ", sqn_x)
	fmt.Println("sqnXorAk_x = ", sqnXorAk_x)
	fmt.Println("sqnFromXor_x = ", sqnFromXor_x)
	mac_a := make([]byte, 8)
	mac_s := make([]byte, 8)
	_ = milenage.F1(opc, k, rand, sqn, amf, mac_a, mac_s) //修改了opc为op，sqnms为concsqnms

	var sqnmsUL C.ulong
	for i := 0; i < len(sqnXorAk); i++ {
		sqnmsUL |= C.ulong(sqnXorAk[i]) << (8 * uint(len(sqnXorAk)-i-1))
	} // 有问题
	fmt.Println("转换类型的sqnmsUL = ", sqnmsUL)
	hexString := fmt.Sprintf("%x", sqnmsUL)
	fmt.Println("sqnXorAk in hex:", hexString)
	var mac C.ulong
	for i := 0; i < len(mac_a); i++ {
		mac |= C.ulong(mac_a[i]) << (8 * uint(len(mac_a)-i-1))
	}
	var authenticationParameterAUTN *C.struct_AuthenticationParameterAUTN
	authenticationParameterAUTN = (*C.struct_AuthenticationParameterAUTN)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_AuthenticationParameterAUTN)))
	authenticationParameterAUTN.ieId = C.AUTHENTICATION_PARAMETER_AUTN
	authenticationParameterAUTN.length = (*C.uint8_t)(unsafe.Pointer(C.calloc(1, C.sizeof_uint8_t)))
	*authenticationParameterAUTN.length = 0x10
	authenticationParameterAUTN.sqnXorAk = sqnmsUL //修改 0xe880178ec357
	fmt.Println("cal_sqnxorak = ", sqnmsUL)
	authenticationParameterAUTN.amf = 0x8000 //修改 0x8000
	authenticationParameterAUTN.mac = mac    //修改 0x1f6869dd87f7479e
	fmt.Println("mac = ", mac)
	fmt.Println("mac_a = ", mac_a)
	// authenticationParameterAUTN.mac = 0xAEDD8E1975D231C0
	authenticationRequest.authenticationParameterAUTN = authenticationParameterAUTN

	// Increase sqn
	sqnExtend := make([]byte, 8)
	copy(sqnExtend[2:], sqn)
	sqnInt := binary.BigEndian.Uint64(sqnExtend)
	sqnInt++
	binary.BigEndian.PutUint64(sqnExtend, sqnInt)
	copy(sqn, sqnExtend[2:])
	fmt.Println("increase sqnExtend = ", sqnExtend)
	// Write back to file
	fmt.Println("increase sqn = ", sqn)
	tmpFile, _ := os.OpenFile("tmp.txt", os.O_RDWR|os.O_CREATE, 0666)
	defer tmpFile.Close()
	tmpFile.WriteString(hex.EncodeToString(sqn) + "\n")
	sqnFile.Close()
	tmpFile.Close()
	os.Remove("sqn.txt")
	os.Rename("tmp.txt", "sqn.txt")
	//eapMessage

	var encodeBuf *C.struct_EncodeBuffer
	encodeBuf = (*C.struct_EncodeBuffer)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_EncodeBuffer)))
	C.messageAuthenticationRequestEncode(encodeBuf, authenticationRequest)
	var pduLen = int(encodeBuf.len)
	return C.GoBytes(unsafe.Pointer(&encodeBuf.buffer), C.int(pduLen)), pduLen, nil

}
func BuildSecurityModeCommand(ue *models.AMFUe, accessType models.AccessType) ([]byte, int, error) {
	var securityModeCommand *C.struct_MessageSecurityModeCommand
	securityModeCommand = (*C.struct_MessageSecurityModeCommand)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_MessageSecurityModeCommand)))
	securityModeCommand.extendedProtocolDiscriminator = C.MOBILITY_MANAGEMENT_MESSAGES
	securityModeCommand.securityHeaderType = C.INTEGRITY_PROTECTED_AND_CIPHERED_WITH_NEW_SECURITY_CONTEXT
	securityModeCommand.messageType = C.SECURITY_MODE_COMMAND

	var nasSecurityAlgorithms *C.struct_NasSecurityAlgorithms
	nasSecurityAlgorithms = (*C.struct_NasSecurityAlgorithms)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_NasSecurityAlgorithms)))
	nasSecurityAlgorithms.ieId = 0x00
	nasSecurityAlgorithms.caAlgorithm = 0x00 //C.uint8_t(ue.CipheringAlg)
	nasSecurityAlgorithms.iaAlgorithm = 0x02 //.uint8_t(ue.IntegrityAlg)
	securityModeCommand.selectedNasSecurityAlgorithm = nasSecurityAlgorithms

	// securityModeCommand.ngSKI = 0x00
	// fmt.Println("In BuildSecurityModeCommand, ue.Guti.Tmsi = ", ue.Guti.Tmsi)

	var replayedUESecurityCapability *C.struct_UESecurityCapability
	replayedUESecurityCapability = (*C.struct_UESecurityCapability)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_UESecurityCapability)))
	replayedUESecurityCapability.ieId = 0x00
	replayedUESecurityCapability.length = (*C.uint8_t)(unsafe.Pointer(C.calloc(1, C.sizeof_uint8_t)))
	*replayedUESecurityCapability.length = 0x04
	// 5G-EA0	128-5G-EA1	128-5G-EA2	128-5G-EA3	5G-EA4	5G-EA5	5G-EA6	5G-EA7
	replayedUESecurityCapability.capabilitySet1 = 0xf0 //0xF0  C.uint8_t(ue.SecurityCapability5GEA)
	// 5G-IA0	128-5G-IA1	128-5G-IA2	128-5G-IA3	5G-IA4	5G-IA5	5G-IA6	5G-IA7
	replayedUESecurityCapability.capabilitySet2 = 0xf0 //C.uint8_t(ue.SecurityCapability5GIA)
	// EEA0	128-EEA1	128-EEA2	128-EEA3	EEA4	EEA5	EEA6	EEA7
	replayedUESecurityCapability.capabilitySet3 = 0xf0 //C.uint8_t(ue.SecurityCapabilityEEA)
	// EIA0	128-EIA1	128-EIA2	128-EIA3	EIA4	EIA5	EIA6	EIA7
	replayedUESecurityCapability.capabilitySet4 = 0xf0 //C.uint8_t(ue.SecurityCapabilityEIA)
	securityModeCommand.replayedUESecurityCapability = replayedUESecurityCapability

	var imeisv *C.struct_IMEISVRequest
	imeisv = (*C.struct_IMEISVRequest)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_IMEISVRequest)))
	imeisv.ieId = C.IMEISV_REQUEST
	imeisv.requestContent = 0x01
	securityModeCommand.imeisvRequest = imeisv

	var addtionalSecurityInformation *C.struct_Additional5gSecurityInformation
	addtionalSecurityInformation = (*C.struct_Additional5gSecurityInformation)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_Additional5gSecurityInformation)))
	addtionalSecurityInformation.ieId = C.ADDITIONAL_5G_SECURITY_INFORMATION
	addtionalSecurityInformation.length = (*C.uint8_t)(unsafe.Pointer(C.calloc(1, C.sizeof_uint8_t)))
	*addtionalSecurityInformation.length = 0x01
	addtionalSecurityInformation.RinmrAndHdp = 0x00
	securityModeCommand.additional5gSecurityInformation = addtionalSecurityInformation

	var encodeBuf *C.struct_EncodeBuffer
	encodeBuf = (*C.struct_EncodeBuffer)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_EncodeBuffer)))

	//构造security protected message
	var secureMessage *C.struct_SecureNasMessage
	secureMessage = (*C.struct_SecureNasMessage)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_SecureNasMessage)))
	secureMessage.extendedProtocolDiscriminator = C.MOBILITY_MANAGEMENT_MESSAGES
	secureMessage.securityHeaderType = C.INTEGRITY_PROTECTED_WITH_NEW_SECURITY_CONTEXT
	secureMessage.sequenceNumber = 0x00
	secureMessage.messageAuthenticationCode = 0xf20f11b4
	secureMessage.messageType = C.SECURITY_MODE_COMMAND
	secureMessage.plainNasMessage = unsafe.Pointer(securityModeCommand)

	sqnFile, err := os.OpenFile("../../../config/sqntmp.txt", os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		fmt.Println("open sqn file failed, err:", err)
	}
	defer sqnFile.Close()

	buf := bufio.NewReader(sqnFile)
	sqnString, err := buf.ReadString('\n')
	fmt.Println("sqnString: ", sqnString)
	// sqn, _ := hex.DecodeString(sqnString)
	fmt.Println("In BuildSecurityModeCommand, sqnTmp = ", sqnString)
	_, KnasIntstr, _, _ := milenage.Kenckint(sqnString)
	// KnasIntstr := "f1e5d8d7b9c6a7f8f1e5d8d7b9c6a7f8"
	C.secureMessageEncode(encodeBuf, secureMessage, C.CString(KnasIntstr))

	var pduLen = int(encodeBuf.len)

	fmt.Printf("Buffer: %x\n", C.GoBytes(unsafe.Pointer(&encodeBuf.buffer), C.int(pduLen)))
	return C.GoBytes(unsafe.Pointer(&encodeBuf.buffer), C.int(pduLen)), pduLen, nil
	//return nil, 0, nil
}
