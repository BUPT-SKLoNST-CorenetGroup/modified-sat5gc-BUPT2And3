#include "encode.h"
#include <memory.h>
#include <string.h>

uint8_t *Encode(const asn_TYPE_descriptor_t desc, void *pdu) {
	asn_encode_to_new_buffer_result_t res = asn_encode_to_new_buffer(0, ATS_ALIGNED_CANONICAL_PER, &desc, pdu);
	
	ssize_t encoded = res.result.encoded;

	if (res.buffer && encoded > 0) {
		uint8_t *buffer = (uint8_t*)calloc(encoded, sizeof(uint8_t));
		memcpy(buffer, res.buffer, encoded);
		free(res.buffer);
		return buffer;
	}
	else {
		fprintf(stderr, "Failed to encode %s, estimated % zd bytes\n",desc.name, res.result.encoded);
		return NULL;
	}
}

uint8_t *EncodeWithLen(const asn_TYPE_descriptor_t desc, void *pdu, ssize_t *len) {
    asn_encode_to_new_buffer_result_t res = asn_encode_to_new_buffer(0, ATS_ALIGNED_CANONICAL_PER, &desc, pdu);

    ssize_t encoded = res.result.encoded;

    if (res.buffer && encoded > 0) {
        uint8_t *buffer = (uint8_t*)calloc(encoded, sizeof(uint8_t));
        memcpy(buffer, res.buffer, encoded);
        free(res.buffer);
        *len = encoded;
        return buffer;
    }
    else {
        fprintf(stderr, "Failed to encode %s, estimated % zd bytes\n",desc.name, res.result.encoded);
        return NULL;
    }
}
