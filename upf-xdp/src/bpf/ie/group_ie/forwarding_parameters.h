#ifndef __FORWARDING_PARAMETERS_H__
#define __FORWARDING_PARAMETERS_H__

#include "../ie_base.h"
#include "../../utils/types.h"
#include "../destination_interface.h"
#include "../network_instance.h"
#include "../redirect_information.h"
#include "../outer_header_creation.h"
#include "../transport_level_marking.h"
#include "../fowarding_policy.h"
#include "../header_enrichment.h"
#include "../traffic_endpoint_id.h"
#include "../proxing.h"

//-----------------------------------------------------------------------------
// Table 7.5.2.3-2: Forwarding Parameters IE in FAR
typedef struct forwarding_parameters_s
{
  ie_base_t_ base;
  destination_interface_t_ destination_interface;
  redirect_information_t_ redirect_information;
  outer_header_creation_t_ outer_header_creation; 
  transport_level_marking_t_ transport_level_marking;
  forwarding_policy_t_ forwarding_policy;
  header_enrichment_t_ header_enrichment;
  traffic_endpoint_id_t_ traffic_endpoint_id;
  proxying_t_ proxying;
} forwarding_parameters_t_;

#endif // __FORWARDING_PARAMETERS_H__