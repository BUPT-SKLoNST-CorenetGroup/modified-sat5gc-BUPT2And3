#ifndef __FAR_ID_H__
#define __FAR_ID_H__

#include "ie_base.h"
#include "../utils/types.h"

//-------------------------------------
// 8.2.74 FAR ID
typedef struct far_id_s
{
  ie_base_t_ base;
  u32 far_id;
} far_id_t_;

#endif // __FAR_ID_H__