#if !defined(PROTOCOLS_GTP_H)
#define PROTOCOLS_GTP_H

#include <linux/bpf.h>
#include <stdint.h>

#include "../utils/types.h"

#define GTP_ENCAPSULATED_SIZE (sizeof(struct iphdr) +      \
                                sizeof(struct udphdr) +     \
                                sizeof(struct gtpuhdr) +    \
                                sizeof(struct gtpu_ext_header_s))

// #define GTP_ENCAPSULATED_SIZE (sizeof(struct iphdr) +      \
//                                 sizeof(struct udphdr) +     \
//                                 sizeof(struct gtpuhdr))


#define GTP_UDP_PORT 2152u //!< TS 29 281
#define GTP_FLAGS 0x30     //!< Version: GTPv1, Protocol Type: GTP, Others: 0 
#define GTPU_EXT_HDR_PRESENT 0x34
#define GTPU_EXT_HDR_PDU_SESSION_CONTAINER 133

// TS 29 281 - Section 6 GTP-U Message Formats
// Table 6.1-1: Messages in GTP-U
#define GTPU_ECHO_REQUEST (1)
#define GTPU_ECHO_RESPONSE (2)
#define GTPU_ERROR_INDICATION (26)
#define GTPU_SUPPORTED_EXTENSION_HEADERS_NOTIFICATION (31)
#define GTPU_END_MARKER (254)
#define GTPU_G_PDU (255)

/**
 *		Bits
 * Octets	8	7	6	5	4	3	2	1
 * 1		          Version	PT	(*)	E	S	PN
 * 2		Message Type
 * 3		Length (1st Octet)
 * 4		Length (2nd Octet)
 * 5		Tunnel Endpoint Identifier (1st Octet)
 * 6		Tunnel Endpoint Identifier (2nd Octet)
 * 7		Tunnel Endpoint Identifier (3rd Octet)
 * 8		Tunnel Endpoint Identifier (4th Octet)
 * 9		Sequence Number (1st Octet)1) 4)
 * 10		Sequence Number (2nd Octet)1) 4)
 * 11		N-PDU Number2) 4)
 * 12		Next Extension Header Type3) 4)
 **/

struct gtpuhdr
{
#if __BYTE_ORDER == __LITTLE_ENDIAN
  unsigned int pn : 1;
  unsigned int s : 1;
  unsigned int e : 1;
  unsigned int spare : 1;
  unsigned int pt : 1;
  unsigned int version : 3;
#elif __BYTE_ORDER == __BIG_ENDIAN
  unsigned int version : 3;
  unsigned int pt : 1;
  unsigned int spare : 1;
  unsigned int e : 1;
  unsigned int s : 1;
  unsigned int pn : 1;
#else
#error "Please fix <bits/endian.h>"
#endif
  // Message Type: This field indicates the type of GTP-U message.
  uint8_t message_type;
  // Length: This field indicates the length in octets of the payload, i.e. the rest of the packet following the mandatory
  // part of the GTP header (that is the first 8 octets). The Sequence Number, the N-PDU Number or any Extension
  // headers shall be considered to be part of the payload, i.e. included in the length count.
  uint16_t message_length;
  // Tunnel Endpoint Identifier (TEID): This field unambiguously identifies a tunnel endpoint in the receiving
  // GTP-U protocol entity. The receiving end side of a GTP tunnel locally assigns the TEID value the transmitting
  // side has to use. The TEID value shall be assigned in a non-predictable manner for PGW S5/S8/S2a/S2b
  // interfaces (see 3GPP TS 33.250 [32]). The TEID shall be used by the receiving entity to find the PDP context,
  // except for the following cases:
  // -) The Echo Request/Response and Supported Extension Headers notification messages, where the Tunnel
  //    Endpoint Identifier shall be set to all zeroes
  // -) The Error Indication message where the Tunnel Endpoint Identifier shall be set to all zeros.
  uint32_t teid;

  /*The options start here. */
  uint16_t sequence;
  uint8_t pdu_number;
  uint8_t next_ext_type;
} __attribute__((packed));


struct gtpu_ext_header_s{
  uint8_t len;
  uint16_t pad;
  uint8_t type;
} __attribute__((packed));

// static u32 gtp_handle(struct xdp_md *p_ctx, struct gtpuhdr *p_gtpuh, u32 dest_ip);

#endif // PROTOCOLS_GTP_H
