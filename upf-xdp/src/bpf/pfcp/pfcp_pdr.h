#ifndef __PFCP_PDR_H__
#define __PFCP_PDR_H__

// #include <types.h>
#include "../utils/types.h"
#include "../ie/group_ie/create_pdr.h"

typedef struct pfcp_pdr_s
{
  // TODO navarrothiago - Remove local_seid.
  pdr_id_t_ pdr_id;
  precedence_t_ precedence; // 优先级
  pdi_t_ pdi; // 数据包检测信息 描述如何检测和匹配数据包
  outer_header_removal_t_ outer_header_removal;
  far_id_t_ far_id;
  urr_id_t_ urr_id;
  qer_id_t_ qer_id;
  activate_predefined_rules_t_ activate_predefined_rules;
} pfcp_pdr_t_;

#endif // __PFCP_PDR_H__
