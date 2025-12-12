#ifndef __DUPLICATING_PARAMETERS_H__
#define __DUPLICATING_PARAMETERS_H__

#include "../ie_base.h"
#include "../destination_interface.h"
#include "../outer_header_creation.h"
#include "../transport_level_marking.h"
#include "../fowarding_policy.h"

//------------------------------------------------------------------------------
// Table 7.5.2.3-3: Duplicating Parameters IE in FAR
typedef struct duplicating_parameters_s
{
  ie_base_t_ base;
  destination_interface_t_ destination_interface;
  outer_header_creation_t_ outer_header_creation;
  transport_level_marking_t_ transport_level_marking;
  forwarding_policy_t_ forwarding_policy;
} duplicating_parameters_t_;

#endif // __DUPLICATING_PARAMETERS_H__