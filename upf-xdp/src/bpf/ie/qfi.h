#if !defined(IE_QFI_H)
#define IE_QFI_H

#include "ie_base.h"
#include "../utils/types.h"
//-------------------------------------
// 8.2.89 QFI
typedef struct qfi
{
  ie_base_t_ base;
  u8 spare : 2;
  u8 qfi : 6;
}qfi_t_;

#endif // IE_QFI_H
