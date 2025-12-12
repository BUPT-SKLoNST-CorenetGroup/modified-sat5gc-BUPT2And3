package handler

/*
#cgo LDFLAGS: -lnas
#include "../../../../utils/nas/nasMessage.h"
#include "../../../../utils/nas/nasEncode.h"
*/
import "C"
import (
	"fmt"
	// "source/skl6g/config"
	"bufio"
	"os"
	"source/skl6g/nf_services/smf/models"
	"source/skl6g/utils/nas/milenage"
	"source/skl6g/utils/nas/utils"
	"strconv"
	"unsafe"
)

// IsSmfProcessPduSessionEstablishRequest - 判断SMF能否处理pdu session建立的请求
func IsSmfProcessPduSessionEstablishRequest() bool { return true }

// CreateSMContext - SMF creates an SM context and responds to the AMF by providing an SM Context ID
// CreateSMContext creates a new SM context based on the provided SmContextCreateData.
// It returns the created SM context and any error encountered during the process.
func CreateSMContext(SmContextCreateData models.SmContextCreateData) (smContext models.SmContextCreatedData, err error) {
	smContext = models.SmContextCreatedData{
		SmContextId:  SmContextCreateData.Supi + "-" + strconv.FormatInt(int64(SmContextCreateData.PduSessionId), 10),
		PduSessionId: SmContextCreateData.PduSessionId,
		SNssai:       SmContextCreateData.SNssai,
	}
	return smContext, nil
}

// contentId, _, _ = handler.BuildDLNasTransport(utils.PDUSessionEstablishmentAccept, SmContextCreateData.PduSessionId, smf.UeIp)
func BuildDLNasTransport(messageType utils.MessageType, args ...interface{}) ([]byte, int, error) {
	switch messageType {
	case utils.PDUSessionEstablishmentAccept:
		{
			pduSessionId := args[0].(int32)
			//payloadContainerType := args[1].(utils.PayloadContainer)
			//n1MessageContainer := args[2].(models.N1MessageContainer)
			var messagePDUSessionEstablishmentAccept *C.struct_MessageDLNASTransport
			messagePDUSessionEstablishmentAccept = (*C.struct_MessageDLNASTransport)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_MessageDLNASTransport)))
			messagePDUSessionEstablishmentAccept.extendedProtocolDiscriminator = C.MOBILITY_MANAGEMENT_MESSAGES
			messagePDUSessionEstablishmentAccept.securityHeaderType = C.NOT_PROTECTED
			messagePDUSessionEstablishmentAccept.messageType = C.DL_NAS_TRANSPORT
			messagePDUSessionEstablishmentAccept.payloadContainerType = C.N1_SM_INFORMATION

			var payloadContainer *C.struct_PayloadContainer
			payloadContainer = (*C.struct_PayloadContainer)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_PayloadContainer)))
			payloadContainer.length = 0x45

			var containerPDUSessionEstablishmentAccept *C.struct_MessagePDUSessionEstablishmentAccept
			containerPDUSessionEstablishmentAccept = (*C.struct_MessagePDUSessionEstablishmentAccept)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_MessagePDUSessionEstablishmentAccept)))
			containerPDUSessionEstablishmentAccept.extendedProtocolDiscriminator = C.SESSION_MANAGEMENT_MESSAGES
			containerPDUSessionEstablishmentAccept.pduSessionID = C.uint8_t(pduSessionId)
			containerPDUSessionEstablishmentAccept.pti = 0x01
			containerPDUSessionEstablishmentAccept.messageType = C.PDU_SESSION_ESTABLISHMENT_ACCEPT
			containerPDUSessionEstablishmentAccept.sscModeValue = C.SSC1

			//pduSessionType
			var pduSessionType *C.struct_PDUSessionType
			pduSessionType = (*C.struct_PDUSessionType)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_PDUSessionType)))

			//pduSessionType.pduSessionTypeIEI = 134//不能直接用IEI，包里面没有，所以要填0
			pduSessionType.pduSessionTypeIEI = 0x00
			pduSessionType.pduSessionTypeValue = C.IPV4

			//authorizedQoSRules
			var authorizedQoSRules *C.struct_AuthorizedQoSRules
			authorizedQoSRules = (*C.struct_AuthorizedQoSRules)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_AuthorizedQoSRules)))
			authorizedQoSRules.length = 0x09 //写死

			//qosRules
			var qosRules *C.struct_QoSRules
			qosRules = (*C.struct_QoSRules)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_QoSRules)))
			authorizedQoSRules.qosRules = qosRules
			qosRules.qosRuleIdentifier = 0x01
			qosRules.length = 0x06
			qosRules.ruleOperationCode = C.CREATE_NEW_QoS_RULE
			qosRules.dqr = C.THE_DEFAULT_QoS_RULE
			qosRules.numberPacketFilters = 0x01

			var packetFilter *C.struct_PacketFilter
			packetFilter = (*C.struct_PacketFilter)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_PacketFilter)))
			packetFilter.packetFilterDirection = C.BIDIRECTIONAL
			packetFilter.packetFilterIdentifier = 0x01
			packetFilter.length = 0x01
			packetFilter.packetFilterComponent = C.MATCH_ALL_TYPE
			qosRules.packetfilter = packetFilter
			qosRules.QoSRulePrecedence = 0xff
			qosRules.segeretion = C.SEGERETION_NOT_REQUESTED
			qosRules.qfi = C.QFI9

			//sessionAMBR
			var sessionAMBR *C.struct_SessionAMBR
			sessionAMBR = (*C.struct_SessionAMBR)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_SessionAMBR)))
			sessionAMBR.sessionAMBRIEI = 0x00 //这里不用IEI，因为包里面不存在，故置为0
			sessionAMBR.length = 0x06
			sessionAMBR.unitDownlink = C.VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_1KBPS
			sessionAMBR.sessionAMBRDownlink = 0x03e8
			sessionAMBR.unitUplink = C.VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_1KBPS
			sessionAMBR.sessionAMBRUplink = 0x03e8

			//fivegsmcause
			var fivegsmcause *C.struct_FiveGSMCause
			fivegsmcause = (*C.struct_FiveGSMCause)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_FiveGSMCause)))
			fivegsmcause.fiveGSMCIEI = 0x59
			fivegsmcause.fiveG_SMCause = C.SMC_PDU_SESSION_TYPE_IPV4_ONLY_ALLOWED

			//pduAddress
			var pduAddress *C.struct_PDUAddress
			pduAddress = (*C.struct_PDUAddress)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_PDUAddress)))
			pduAddress.pduAddressIEI = 0x29
			pduAddress.length = 0x05
			pduAddress.pduSessionType = C.IPV4
			//pduAddress.pduAddressInformation = 0x3c3c0001 //TODO
			pduAddressInformationTemp := args[1].(int32)
			pduAddress.pduAddressInformation = (C.uint32_t)(pduAddressInformationTemp)
			//snssai
			var snssai *C.struct_SNSSAI
			snssai = (*C.struct_SNSSAI)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_SNSSAI)))
			snssai.snssaiIEI = 0x22
			snssai.lengthofSNNASI = C.SST_AND_SD
			snssai.sstValue = 0x01010203 //TODO

			//qosFlowDescription
			var qosFlowDescription *C.struct_QoSFlowDescription
			qosFlowDescription = (*C.struct_QoSFlowDescription)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_QoSFlowDescription)))
			qosFlowDescription.qosFlowDescriptionIEI = 0x79
			qosFlowDescription.length = 0x0006

			//qosFlowDescriptionUnit
			var qosFlowDescriptionUnit *C.struct_QoSFlowDescriptionUnit
			qosFlowDescriptionUnit = (*C.struct_QoSFlowDescriptionUnit)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_QoSFlowDescriptionUnit)))
			qosFlowDescription.qosFlowDescriptionUnit = qosFlowDescriptionUnit
			qosFlowDescriptionUnit.qfi = C.QFI9
			qosFlowDescriptionUnit.operationcode = C.CREATE_NEW_QoS_FLOW_DESCRIPTION
			qosFlowDescriptionUnit.evalue = C.INCLUDED_OR_NOT_INCLUDED_IN_CREATE_AND_DELETE_OR_REPLACEMENT_IN_MODIFY
			qosFlowDescriptionUnit.parameterNumber = 0x01

			var parameterList *C.struct_ParameterList
			parameterList = (*C.struct_ParameterList)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_ParameterList)))
			qosFlowDescriptionUnit.parameterList = parameterList
			parameterList.parameterIdentifier = 0x01
			parameterList.length = 0x01
			var parameterContent C.uint8_t = 0x09
			parameterList.parameterContent = &parameterContent

			//protocolConfigurationOptions
			var protocolConfigurationOptions *C.struct_ExtendedProtocolConfigurationOptions
			protocolConfigurationOptions = (*C.struct_ExtendedProtocolConfigurationOptions)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_ExtendedProtocolConfigurationOptions)))
			protocolConfigurationOptions.IEI = 0x7b
			protocolConfigurationOptions.length = 0x0008
			protocolConfigurationOptions.configurationProtocol = C.FOR_USE_WITH_IP
			protocolConfigurationOptions.protocolID = 0x000d
			protocolConfigurationOptions.idLength = 0x04
			protocolConfigurationOptions.idContent = 0x08080808

			//dnn
			var dnn *C.struct_DNN
			dnn = (*C.struct_DNN)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_DNN)))
			dnn.DNNIEI = 0x25
			dnn.DNNLength = 0x09
			dnn.DNNValue = 0x08696e7465726e65
			dnn.DNNValueLast = 0x74

			containerPDUSessionEstablishmentAccept.pduSessionType = pduSessionType
			containerPDUSessionEstablishmentAccept.authorizedQoSRules = authorizedQoSRules
			containerPDUSessionEstablishmentAccept.sessionAMBR = sessionAMBR
			containerPDUSessionEstablishmentAccept.fivegsmcause = fivegsmcause
			containerPDUSessionEstablishmentAccept.pduAddress = pduAddress
			containerPDUSessionEstablishmentAccept.snssai = snssai
			containerPDUSessionEstablishmentAccept.qosFlowDescription = qosFlowDescription
			containerPDUSessionEstablishmentAccept.protocolConfigurationOptions = protocolConfigurationOptions
			containerPDUSessionEstablishmentAccept.dnn = dnn

			payloadContainer.containerPDUSessionEstablishmentAccept = containerPDUSessionEstablishmentAccept

			var pduSessionIdentity *C.struct_PDUSessionIdentity
			pduSessionIdentity = (*C.struct_PDUSessionIdentity)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_PDUSessionIdentity)))
			pduSessionIdentity.PDUSessionIEI = 0x12
			pduSessionIdentity.PDUSessionValue = 0x01

			messagePDUSessionEstablishmentAccept.payloadContainer = payloadContainer
			messagePDUSessionEstablishmentAccept.pduSessionIdentity = pduSessionIdentity

			var encodeBuf *C.struct_EncodeBuffer
			encodeBuf = (*C.struct_EncodeBuffer)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_EncodeBuffer)))
			//C.messageRegistrationAcceptEncode(encodeBuf, registrationAccept) //Encode planMsg
			//todo 判断是否需要security header
			//构造security protected message
			var secureMessage *C.struct_SecureNasMessage
			secureMessage = (*C.struct_SecureNasMessage)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_SecureNasMessage)))
			secureMessage.extendedProtocolDiscriminator = C.MOBILITY_MANAGEMENT_MESSAGES
			secureMessage.securityHeaderType = C.INTEGRITY_PROTECTED_AND_CIPHERED
			secureMessage.sequenceNumber = 0x02
			// secureMessage.messageAuthenticationCode = 0x331fd6b9
			secureMessage.messageType = C.PDU_SESSION_ESTABLISHMENT_ACCEPT
			secureMessage.plainNasMessage = unsafe.Pointer(messagePDUSessionEstablishmentAccept)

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

			pduLen := int(encodeBuf.len)
			//fmt.Println("raw data:")
			//z := C.GoBytes(unsafe.Pointer(&encodeBuf.buffer), C.int(pduLen))
			//for _,y := range z{
			//	if uint8(y) < 16{
			//		fmt.Printf("%x",0)
			//	}
			//	fmt.Printf("%x",uint8(y))
			//}
			//fmt.Println()
			//fmt.Println("has string:")
			//String x = new String(C.GoBytes(unsafe.Pointer(&encodeBuf.buffer), C.int(pduLen)), "ISO-8859-1")
			//for _,y := range x{
			//	if uint8(y) < 16{
			//		fmt.Printf("%x",0)
			//	}
			//	fmt.Printf("%x",uint8(y))
			//}
			//fmt.Println()
			//String string = new String(bytes, "ISO-8859-1");
			return C.GoBytes(unsafe.Pointer(&encodeBuf.buffer), C.int(pduLen)), pduLen, nil
		}
	}
	return []byte{}, 0, nil
}

// DecideWhetherAcceptPduSessionRequest - SMF decides whether to accept or reject the PDU Session request
func DecideWhetherAcceptPduSessionRequest(rate models.MaxIntegrityProtectedDataRate) bool {
	return true
}

// SMF shall identify the existing PDU session or emergency PDU session based on the PDU Session ID
func IdentifyExisitedPduSessionOrEmergencyPduSession(SmContextCreateData models.SmContextCreateData) {
}

// SMF updates SM context
func UpdateSMContext(SmContextCreateData models.SmContextCreateData) {}

// TODO - N1N2 message deal
func N1N2MsgTransferProcess(result []byte) bool {
	return true
}

// SMF may use DNN Selection Mode when deciding whether to accept or reject the UE request
// TODO fill into a string
func useDNNSelectionMode() {}

// distinguish Establishment cause is associated with priority services
func establishmentCauseAssociatedWithPriorityServicesOrNot() bool { return true }

// SMF uses the Message Priority header to determine if the UE request is subject to exemption from NAS level congestion control
func ueRequestForNASCC(msgPriorityHeader string) bool { return true }

// if the SMF (in the VPLMN) is not able to process some part of the N1 SM information that Home Routed Roaming is required
func processN1SMInfo() bool { return true }

// UP Security Policy for the PDU Session is determined to have Integrity Protection set to "Required"
func uPsecPolicyForPDUSession() bool { return true }
