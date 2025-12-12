#if !defined(IE_PDI_H)
#define IE_PDI_H

#include "../ie_base.h"
#include "../../utils/types.h"
#include "../source_interface.h"
#include "../fteid.h"
#include "../network_instance.h"
#include "../ue_ip_address.h"
#include "../traffic_endpoint_id.h"
#include "../sdf_filter.h"
#include "../application_id.h"
#include "../ethernet_pdu_session_information.h"
#include "../qfi.h"
#include "../framed_route.h"
#include "../framed_routing.h"
#include "../framed_ipv6_routing.h"

//------------------------------------------------------------------------------
// Table 7.5.2.2-2: PDI IE within PFCP Session Establishment Request
typedef struct pdi
{
  ie_base_t_ base;
  source_interface_t_ source_interface;
  _fteid_t_ fteid;
  network_instance_t_ network_instance;
  ue_ip_address_t_ ue_ip_address;
  traffic_endpoint_id_t_ traffic_endpoint_id;
  sdf_filter_t_ sdf_filter;
  application_id_t_ application_id;
  ethernet_pdu_session_information_t_ ethernet_pdu_session_information;
  qfi_t_ qfi;
  framed_route_t_ framed_route;
  framed_routing_t_ framed_routing;
  framed_ipv6_route_t_ framed_ipv6_route;

}pdi_t_;

#endif // IE_PDI_H
