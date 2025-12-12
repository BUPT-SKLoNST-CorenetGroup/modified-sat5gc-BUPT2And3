#ifndef __PROXING_H__
#define __PROXING_H__

#include "ie_base.h"
#include "../utils/types.h"

//-------------------------------------
// 8.2.97 Proxying
typedef struct proxying_s
{
  u8 spare : 6;
  u8 ins : 1;
  u8 arp : 1;
} proxying_t_;

#endif // __PROXING_H__