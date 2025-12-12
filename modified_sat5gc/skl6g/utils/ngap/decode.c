#include "decode.h"

NGAP_PDU_t * decode(const asn_TYPE_descriptor_t *desc, const uint8_t* buffer, size_t size) {
    NGAP_PDU_t  *pdu = (NGAP_PDU_t*)calloc(1, sizeof(NGAP_PDU_t));
    asn_dec_rval_t result = aper_decode(NULL, desc, (void**)&pdu, buffer, size, 0,0);
    if(result.code != RC_OK) {
        ASN_STRUCT_FREE(*desc, pdu);
        return NULL;
    }
    
    return pdu;
}

void FreeNGAPPDU(asn_TYPE_descriptor_t desc, NGAP_PDU_t * pdu) {
    ASN_STRUCT_FREE(desc, pdu);
    return;
}