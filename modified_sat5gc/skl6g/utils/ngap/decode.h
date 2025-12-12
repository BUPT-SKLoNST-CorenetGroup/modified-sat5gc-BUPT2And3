#pragma once

#include "./asn/asn_application.h"
#include "./asn/asn_codecs.h"
#include "./asn/per_decoder.h"
#include "./asn/NGAP-PDU.h"

NGAP_PDU_t * decode(const asn_TYPE_descriptor_t *desc, const uint8_t* buffer, size_t size);

void FreeNGAPPDU(asn_TYPE_descriptor_t desc, NGAP_PDU_t * pdu);