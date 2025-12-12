#ifndef __APPLY_ACTION_H__
#define __APPLY_ACTION_H__

#include "ie_base.h"
#include "../utils/types.h"

//-------------------------------------
// 8.2.26 Apply Action
typedef struct apply_action_s
{
  // ie_base_t_ base;
  u8 spare : 3; // 存储一些备用的信息或者未来的扩展
  u8 dupl : 1; // 是否需要复制数据包
  u8 nocp : 1; // 是否需要压缩数据包
  u8 buff : 1; // 是否需要缓存数据包
  u8 forw : 1; // 是否需要转发数据包
  u8 drop : 1; // 是否需要丢弃数据包
} apply_action_t_;

#endif // __APPLY_ACTION_H__
