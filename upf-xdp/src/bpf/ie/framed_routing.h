#if !defined(IE_FRAMED_ROUTING_H)
#define IE_FRAMED_ROUTING_H

#include "ie_base.h"
#include "../utils/types.h"

//-------------------------------------
// 8.2.110 Framed-Routing
typedef struct framed_routing
{
  ie_base_t_ base;
  u32 framed_routing;
}framed_routing_t_;

#endif // IE_FRAMED_ROUTING_H
