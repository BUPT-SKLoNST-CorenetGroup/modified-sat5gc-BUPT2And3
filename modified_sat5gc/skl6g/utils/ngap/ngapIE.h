#pragma once
#include <asn_application.h>
#include <ProtocolIE-Field.h>
#include <ProtocolIE-ID.h>
#include <ServedGUAMIItem.h>
#include <NGAP-PDU.h>
#include <InitiatingMessage.h>
#include <SuccessfulOutcome.h>
#include "asn/asn_application.h"
#include "asn/asn_codecs.h"
#include "asn/per_decoder.h"
#include "asn/NGAP-PDU.h"
#include "decode.h"
#include "utils/utils.h"
#include "asn/ProtocolIE-ID.h"
#include "asn/GlobalGNB-ID.h"
#include "asn/SupportedTAList.h"
#include "asn/NRCellIdentity.h"
#include "asn/PDUSessionID.h"
#include "asn/TimeStamp.h"
#include "asn/PDUSessionResourceSetupItemSURes.h"
#include "asn/UserLocationInformation.h"
#include "asn/UserLocationInformationNR.h"


void * getNGSetupRequestProtocolIE(InitiatingMessage_t *msg, ProtocolIE_ID_t id);

void * getNGSetupResponseProtocolIE(SuccessfulOutcome_t *msg, ProtocolIE_ID_t id);

void * getInitialUEMessageProtocolIE(InitiatingMessage_t *msg, ProtocolIE_ID_t id);

void * getDownlinkNASTransportProtocolIE(InitiatingMessage_t *msg, ProtocolIE_ID_t id);

void * getUplinkNASTransportProtocolIE(InitiatingMessage_t *msg, ProtocolIE_ID_t id);

void * getInitialContextSetupRequestProtocolIE(InitiatingMessage_t *msg, ProtocolIE_ID_t id);

void * getInitialContextSetupResponseProtocolIE(SuccessfulOutcome_t *msg, ProtocolIE_ID_t id);

void * getPDUSessionResourceSetupRequestProtocolIE(InitiatingMessage_t *msg, ProtocolIE_ID_t id);

void * getPDUSessionResourceSetupResponseProtocolIE(SuccessfulOutcome_t *msg, ProtocolIE_ID_t id);


int getPduPresent(NGAP_PDU_t *pdu);

long getInitiatingMessageProcedureCode(NGAP_PDU_t *pdu);

long getSuccessfulOutcomeProcedureCode(NGAP_PDU_t *pdu);


// NG Setup Request
ngap_PLMNIDENTITY *getNGSetupRequest_GlobalGNBID_PLMNIdentity(NGAP_PDU_t *pdu);

BIT_STRING_t *getNGSetupRequest_GlobalGNBID_gnbId(NGAP_PDU_t *pdu);

SupportedTAList_t *getNGSetupRequest_SupportedTAList(NGAP_PDU_t *pdu);

PLMNIdentity_t *getNGSetupRequest_GlobalGNBID_gnbIdtest(NGAP_PDU_t *pdu);

RANNodeName_t *getNGSetupRequest_RANNodeName_ranNodeName(NGAP_PDU_t *pdu);

PagingDRX_t *getNGSetupRequest_PagingDRX_pagingDRX(NGAP_PDU_t *pdu);

// Initial UE Message 
 
RAN_UE_NGAP_ID_t *getInitialUEMessage_RAN_UE_NGAP_ID(NGAP_PDU_t *pdu);

NAS_PDU_t *getInitialUEMessage_NAS_PDU(NGAP_PDU_t *pdu);

UserLocationInformationNR_t *getInitialUEMessage_UserLocationInformationNR(NGAP_PDU_t *pdu);

RRCEstablishmentCause_t *getInitialUEMessage_RRCEstablishmentCause(NGAP_PDU_t *pdu);

UEContextRequest_t *getInitialUEMessage_UEContextRequest(NGAP_PDU_t *pdu);

// Uplink NAS Transport
AMF_UE_NGAP_ID_t *getUplinkNASTransport_AMF_UE_NGAP_ID(NGAP_PDU_t *pdu);

RAN_UE_NGAP_ID_t *getUplinkNASTransport_RAN_UE_NGAP_ID(NGAP_PDU_t *pdu);

NAS_PDU_t *getUplinkNASTransport_NAS_PDU(NGAP_PDU_t *pdu);

PLMNIdentity_t *getUplinkNASTransport_nr_CGI(NGAP_PDU_t *pdu);

NRCellIdentity_t *getUplinkNASTransport_nr_CGI_nRCell(NGAP_PDU_t *pdu);

PLMNIdentity_t *getUplinkNASTransport_tAI_PLMNIdentity(NGAP_PDU_t *pdu);

TAC_t *getUplinkNASTransport_tAI_tAC(NGAP_PDU_t *pdu);

TimeStamp_t *getUplinkNASTransport_tAI_timeStamp(NGAP_PDU_t *pdu);


// Initial Context Response
AMF_UE_NGAP_ID_t *getInitialContextResponse_AMF_UE_NGAP_ID(NGAP_PDU_t *pdu);

RAN_UE_NGAP_ID_t *getInitialContextResponse_RAN_UE_NGAP_ID(NGAP_PDU_t *pdu);


// PDU Session Resource Setup Response
AMF_UE_NGAP_ID_t *getPDUSessionResourceSetupResponse_AMF_UE_NGAP_ID(NGAP_PDU_t *pdu);

RAN_UE_NGAP_ID_t *getPDUSessionResourceSetupResponse_RAN_UE_NGAP_ID(NGAP_PDU_t *pdu);

PDUSessionID_t *getPDUSessionResourceSetupResponse_PDUSessionID(NGAP_PDU_t *pdu, int pos);

OCTET_STRING_t *getPDUSessionResourceSetupResponse_pDUSessionResourceSetupResponseTransfer(NGAP_PDU_t *pdu, int pos);

int getPDUSessionResourceSetupResponse_PDUSessionResourceSetupListSURes_count(NGAP_PDU_t *pdu);
