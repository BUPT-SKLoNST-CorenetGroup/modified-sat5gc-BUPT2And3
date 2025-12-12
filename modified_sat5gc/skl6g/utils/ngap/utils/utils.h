#pragma once

#include <string.h>
#include <OCTET_STRING.h>
#include <BIT_STRING.h>
#include <INTEGER.h>
#include <TransportLayerAddress.h>

enum NGAPMessageType {
    AMFConfigurationUpdate = 0,
    HandoverCancel,
    HandoverRequired,
    HandoverRequest,
    InitialContextSetupRequest,
    NGReset,
    NGSetupRequest,
    PathSwitchRequest,
    PDUSessionResourceModifyRequest,
    PDUSessionResourceModifyIndication,
    PDUSessionResourceReleaseCommand,
    PDUSessionResourceSetupRequest,
    PWSCancelRequest,
    RANConfigurationUpdate,
    UEContextModificationRequest,
    UEContextReleaseCommand,
    UEContextResumeRequest,
    UEContextSuspendRequest,
    UERadioCapabilityCheckRequest,
    UERadioCapabilityIDMappingRequest,
    WriteReplaceWarningRequest,
    AMFCPRelocationIndication,
    AMFStatusIndication,
    ConnectionEstablishmentIndication,
    DeactivateTrace,
    DownlinkNASTransport,
    DownlinkNonUEAssociatedNRPPaTransport,
    DownlinkRANConfigurationTransfer,
    DownlinkRANEarlyStatusTransfer,
    DownlinkRANStatusTransfer,
    DownlinkRIMInformationTransfer,
    DownlinkUEAssociatedNRPPaTransport,
    ErrorIndication,
    HandoverNotify,
    HandoverSuccess,
    InitialUEMessage,
    LocationReport,
    LocationReportingControl,
    LocationReportingFailureIndication,
    NASNonDeliveryIndication,
    OverloadStart,
    OverloadStop,
    Paging,
    PDUSessionResourceNotify,
    PrivateMessage,
    PWSFailureIndication,
    PWSRestartIndication,
    RANCPRelocationIndication,
    RerouteNASRequest,
    RetrieveUEInformation,
    RRCInactiveTransitionReport,
    SecondaryRATDataUsageReport,
    TraceFailureIndication,
    TraceStart,
    UEContextReleaseRequest,
    UEInformationTransfer,
    UERadioCapabilityInfoIndication,
    UETNLABindingReleaseRequest,
    UplinkNASTransport,
    UplinkNonUEAssociatedNRPPaTransport,
    UplinkRANConfigurationTransfer,
    UplinkRANEarlyStatusTransfer,
    UplinkRANStatusTransfer,
    UplinkRIMInformationTransfer,
    UplinkUEAssociatedNRPPaTransport,

    AMFConfigurationUpdateAcknowledge,
    HandoverCancelAcknowledge,
    HandoverCommand,
    HandoverRequestAcknowledge,
    InitialContextSetupResponse,
    NGResetAcknowledge,
    NGSetupResponse,
    PathSwitchRequestAcknowledge,
    PDUSessionResourceModifyResponse,
    PDUSessionResourceModifyConfirm,
    PDUSessionResourceReleaseResponse,
    PDUSessionResourceSetupResponse,
    PWSCancelResponse,
    RANConfigurationUpdateAcknowledge,
    UEContextModificationResponse,
    UEContextReleaseComplete,
    UEContextResumeResponse,
    UEContextSuspendResponse,
    UERadioCapabilityCheckResponse,
    UERadioCapabilityIDMappingResponse,
    WriteReplaceWarningResponse,

    AMFConfigurationUpdateFailure,
    HandoverPreparationFailure,
    HandoverFailure,
    InitialContextSetupFailure,
    NGSetupFailure,
    PathSwitchRequestFailure,
    RANConfigurationUpdateFailure,
    UEContextModificationFailure,
    UEContextResumeFailure,
    UEContextSuspendFailure,

} MessageType;

typedef struct ngap_NSSAI {
    const char *SST;
    int SSTLen;
    const char *SD;
    int SDLen;
} ngap_NSSAI;

typedef struct ngap_PLMNIDENTITY {
    const char *MCC;
    const char *MNC;
    int MCCLen;
    int MNCLen;
} ngap_PLMNIDENTITY;

void setOctetString(OCTET_STRING_t *result, const char *buf, int len);

void setBitString(BIT_STRING_t *result, const char *buf);

int setPlmnIdentity(OCTET_STRING_t *result, const char *MCC, size_t MCCLen, const char *MNC, size_t MNCLen);

int setAmfRegionID(BIT_STRING_t *result, int amfRegionID);

int setAmfSetID(BIT_STRING_t *result, int amfSetID);

int setAmfPointer(BIT_STRING_t *result, int amfPointer);

//sd长度一定是6位，例如“010203”,每两位代表一个octet（十六进制表示）
int setSd(OCTET_STRING_t *result, const char *sd, int sdLen);

//sst长度一定是2位，例如“01”,每两位代表一个octet（十六进制表示）
int setSst(OCTET_STRING_t *result, const char *sst, int sdLen);

int long2INTEGER_t(INTEGER_t *result, int64_t value);

int setNREncryptionAlgorithms(BIT_STRING_t *result, int NEA1, int NEA2, int NEA3);

int setNRIntegrityProtectionAlgorithms(BIT_STRING_t *result, int NIA1, int NIA2, int NIA3);

int setEUTRAEncryptionAlgorithms(BIT_STRING_t *result, int EEA1, int EEA2, int EEA3);

int setEUTRAIntegrityProtectionAlgorithms(BIT_STRING_t *result, int EIA1, int EIA2, int EIA3);

int setMaskedIMEISV(BIT_STRING_t *result, uint64_t MaskedIMEISV);

//security[]数组一共256位，即长度固定为32，如果数组长度大于32，默认只读取前32个uint8
//only get the first 256 bit, which is 32 uint8
int setSecurityKey(BIT_STRING_t *result, uint8_t securitykey[]);

//ipv4.length must be 4
int ipv42BIT_STRING_t(BIT_STRING_t* result, const uint8_t * ipv4);

ngap_PLMNIDENTITY* getPlmnIdentity(OCTET_STRING_t *result);

int setTransportLayerAddress(TransportLayerAddress_t* transportLayerAddress, const uint8_t* ipv4);

int setGTPTEID(OCTET_STRING_t *result, const uint8_t *gtpTEID, int len);


