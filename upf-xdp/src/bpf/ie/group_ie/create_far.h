#ifndef __CREATE_FAR_H__
#define __CREATE_FAR_H__

#include "../far_id.h"
#include "../apply_action.h"
#include "../group_ie/forwarding_parameters.h"
#include "../group_ie/duplicating_parameters.h"
#include "../bar_id.h"

//------------------------------------------------------------------------------
// Table 7.5.2.3-1: Create FAR IE within PFCP Session Establishment Request
typedef struct create_far_s
{
  far_id_t_ far_id;
  apply_action_t_ apply_action;
  forwarding_parameters_t_ forwarding_parameters;
  duplicating_parameters_t_ duplicating_parameters;
  bar_id_t_ bar_id;
} create_far_t_;


#endif // __CREATE_FAR_H__