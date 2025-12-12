#pragma once

#include <asn_application.h>
#include <stdint-gcc.h>


//@brief: code pdu message in aper
//@ret: return buffer if success, or null if failed.
//@param: desciptor and the pdu message
uint8_t *Encode(const asn_TYPE_descriptor_t desc, void *pdu);

//@brief: code pdu message in aper
//@ret: return buffer if success, or null if failed.
//@param: desciptor, the pdu message , the length of encoded message(need to be allocated)
uint8_t  *EncodeWithLen(const asn_TYPE_descriptor_t desc, void *pdu, ssize_t * len);
