#if !defined(IE_APPLICATION_ID_H)
#define IE_APPLICATION_ID_H

#include "ie_base.h"
#include "../utils/types.h"

//-------------------------------------
//  8.2.6 Application ID
typedef struct application_id_s
{
  ie_base_t_ base;
  // TODO string size is not 10. 
  u8 application_id[10];
} application_id_t_;

#endif // IE_APPLICATION_ID_H
