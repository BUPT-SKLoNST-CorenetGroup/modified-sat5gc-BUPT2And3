#pragma once

#include <string.h>
#include <asn_application.h>
#include <NGAP-PDU.h>
#include <ProcedureCode.h>
#include <InitiatingMessage.h>
#include <SuccessfulOutcome.h>
#include <UnsuccessfulOutcome.h>
#include <ProtocolIE-Field.h>
#include <ProtocolIE-ID.h>
#include <NGSetupResponse.h>
#include <PLMNSupportItem.h>
#include <OCTET_STRING.h>
#include <ServedGUAMIItem.h>
#include <asn_SET_OF.h>
#include <SliceSupportItem.h>
#include <DownlinkNASTransport.h>
#include <AllowedNSSAI-Item.h>
#include <PDUSessionResourceSetupRequest.h>
#include <PDUSessionResourceSetupItemSUReq.h>
#include <PDUSessionResourceSetupRequestTransfer.h>
#include <GTP-TEID.h>
#include <QosFlowSetupRequestItem.h>
#include <QosFlowLevelQosParameters.h>
#include <NonDynamic5QIDescriptor.h>
#include <QosCharacteristics.h>
#include <NonDynamic5QIDescriptor.h>
#include <FiveQI.h>
#include "./utils/utils.h"
#include <GTPTunnel.h>
#include "encode.h"


//@brief：get procedurePresent according to messageType
//@ret：procedurePresent value
//@param: ngap pdu type, messagetype
int getProcedurePresent(int NgapPduType, enum NGAPMessageType msgType);

//@brief: add IEs to pduValue according to messageType, IEs order must be correct.
//@ret: void
//@param: pduValue, ie ,messagetype
void addProtocolIE(void *pduValue, void *IE, enum NGAPMessageType msgType);

//@brief: get ProcedureCriticality according to messageType
//@ret: ProcedureCriticality value
//@param: ngap pdu type, messagetype
Criticality_t getProcedureCriticality(int NgapPduType, enum NGAPMessageType msgType);

//@brief: build NGAP message according to messageType
//@ret: a pointer to initatingMessage/succsessfuloutcome/unsuccessfuloutcome
//@param: ngap pdu type, procedureCode, messageType, a pointer to ngap pdu's value (unallocated)
void *
newDescFromMessageType(int NgapPduType, ProcedureCode_t procedureCode, enum NGAPMessageType msgType, void **pDesc);

//@brief: build a NGAP PDU, and IEs must conform to ASN definition order
//@ret: a pointer to NGAP PDU
//@param: ngap pdu type, procedureCode, messageType, IEs, IEs length
NGAP_PDU_t *
newNgapMsgPDU(int NgapPduType, ProcedureCode_t procedureCode, enum NGAPMessageType msgType, void *IEs[], int length);

//@brief: build NGSetupResponse
//@ret: a pointer to NGAP_PDU_t
//@param: PLMNSupportLen is needed
NGAP_PDU_t *newNGSetupResponse(ServedGUAMIItem_t *servedGuamiItem[], int servedGuamiLen, const char *AMFName,
                               RelativeAMFCapacity_t relativeAMFCapacity, PLMNSupportItem_t *PLMNSupportItem[],
                               int PLMNSupportLen);


//@brief: a function to build NGSetupResponse in go
//@ret: a pointer to NGAP_PDU_t
//@param: user should make sure the lengths are correct.
NGAP_PDU_t *go_buildNGSetupResponse(const char *amfName,
                                    ngap_PLMNIDENTITY guami_plmnidentity[], int guami_amfRegionID[],
                                    int guami_amfSetID[], int guami_amfPointer[], int guamiLen,
                                    long relativeAMFCapacity,
                                    ngap_PLMNIDENTITY plmnSupport_plmnidentity[], int plmnSupportLen,
                                    const int plmnSupport_sliceSupportLen[], ngap_NSSAI nssai[]);

//@brief: build DownlinkNASTransport
//@ret: a pointer to NGAP_PDU_t
//@param:
NGAP_PDU_t *newDownlinkNASTransport(int64_t amfUeNgapId, uint64_t ranUeNgapId, const char *nasPdu, int nasLen);

//@brief: a function to build DownlinkNASTransport in go
//@ret: a pointer to NGAP_PDU_t
//@param:
NGAP_PDU_t *go_buildDownlinkNASTransport(int64_t amfUeNgapId, uint64_t ranUeNgapId, const char *nasPdu, int nasLen);

//@brief: build InitialContextSetupRequest
//@ret: a pointer to NGAP_PDU_t
//@param:
NGAP_PDU_t *
newInitialContextSetupRequest(int64_t amfUeNgapId, uint64_t ranUeNgapId, ngap_PLMNIDENTITY guami_plmnidentity,
                              int guami_amfRegionID, int guami_amfSetID, int guami_amfPointer,
                              ngap_NSSAI *AllowedNssai, int AllowedNssaiLen, int NEA1, int NEA2, int NEA3, int NIA1,
                              int NIA2, int NIA3, int EEA1, int EEA2, int EEA3, int EIA1, int EIA2, int EIA3,
                              uint8_t *securityKey, ngap_PLMNIDENTITY servingPLMN, uint64_t maskedIMEISV,
                              const char *nasPdu, int nasLen);


//@brief: a function to build InitialContextSetupRequest in go
//@ret: a pointer to NGAP_PDU_t
//@param:
NGAP_PDU_t *
go_buildInitialContextSetupRequest(int64_t amfUeNgapId, uint64_t ranUeNgapId, ngap_PLMNIDENTITY guami_plmnidentity,
                                   int guami_amfRegionID, int guami_amfSetID, int guami_amfPointer,
                                   ngap_NSSAI *AllowedNssai, int AllowedNssaiLen, int NEA1, int NEA2, int NEA3,
                                   int NIA1, int NIA2, int NIA3, int EEA1, int EEA2, int EEA3, int EIA1, int EIA2,
                                   int EIA3, uint8_t *securityKey, ngap_PLMNIDENTITY servingPLMN,
                                   uint64_t maskedIMEISV, const char *nasPdu, int nasLen);

//@brief: build PDUSessionResourceSetupRequest
//@ret: a pointer to NGAP_PDU_t
//@param:
NGAP_PDU_t *newPDUSessionResourceSetupRequest(int64_t amfUeNgapId, uint64_t ranUeNgapId, long *pduSessionId,
                                              const char **pDUSessionNAS_PDU, int *nasLen, ngap_NSSAI *snssai,
                                              OCTET_STRING_t **pduSessionResourceSetupRequestTransfer,
                                              int PDUSessionResourceSetupRequestListSUReqLen);

//@brief: build PDUSessionResourceSetupRequestTransfer, only support Dynamic5QI in qosCharacteristic
//@ret: -1 for error
//@param:
int
buildPDUSessionResourceSetupRequestTransfer(OCTET_STRING_t *result, const uint8_t *transportLayerAddress,
                                            const uint8_t *gtpTEID, PDUSessionType_t pduSessionType,
                                            QosFlowIdentifier_t *qosFlowIdentifier, FiveQI_t *fiveQI,
                                            PriorityLevelARP_t *priorityLevelArp,
                                            Pre_emptionCapability_t *preEmptionCapability,
                                            Pre_emptionVulnerability_t *preEmptionVulnerability,
                                            int qosFlowSetupRequestLen);

//@brief: a function to build PDUSessionResourceSetupRequest in go
//@ret: a pointer to NGAP_PDU_t
//@param:
NGAP_PDU_t *go_buildPDUSessionResourceSetupRequest(long amfUeNgapId, unsigned long ranUeNgapId, long *pduSessionId,
                                                   const char **pDUSessionNAS_PDU, int *nasLen, ngap_NSSAI *snssai,
                                                   const uint8_t **transportLayerAddress, const uint8_t **gtpTEID,
                                                   long *pduSessionType,
                                                   long **qosFlowIdentifier,
                                                   long **fiveQI,
                                                   long **priorityLevelArp,
                                                   long **preEmptionCapability,
                                                   long **preEmptionVulnerability,
                                                   int *qosFlowSetupRequestLen,
                                                   int PDUSessionResourceSetupRequestListSUReqLen);