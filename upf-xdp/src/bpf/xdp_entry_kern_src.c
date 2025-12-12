#define KERNEL_SPACE 1  // assign <linux/in.h> in kernel space instead of <netinet/in.h>

#include <linux/bpf.h>
#include <linux/if_ether.h>
#include <linux/in.h>
#include <linux/ip.h>
#include <linux/types.h>

#include <string.h>

#include "utils/types.h"
#include "utils/utils.h"
#include "utils/logger.h"

#include "protocols/eth.h"
#include "protocols/gtpu.h"
#include "protocols/ip.h"
#include "protocols/udp.h"

#include "ie/teid.h"
#include "ie/destination_interface.h"

// for packets processing
#include <linux/udp.h>

#include <bpf/bpf_helpers.h>

#include "pfcp/pfcp_pdr.h"
#include "pfcp/pfcp_far.h"
#include "utils/csum.h"

// #include "upf_bpf_maps.h"  // 不再使用tail call
#include "upf_session_maps.h"

#include "cfg.h"

#ifndef LOCAL_IP
// 10.200.200.101 
#define LOCAL_IP 180930661
#endif

// uint32_t local_ip;


/**
 * PART 1:
 * For Packets Processing
 **/

/**
 * @brief 更新packet头部MAC地址
 * 
 * @param p_ip 目的IP地址的ip首部
 * @param p_eth 待填充新MAC地址的ether首部
 * @return u32 0 (Success), 1 (Fail)
 */
static u32 update_dst_mac_address(struct iphdr *p_ip, struct ethhdr *p_eth)
{
  void *p_mac_address;
  // 尝试在 m_arp_table 这个 BPF map 中查找与 IP 目标地址 p_ip->daddr 对应的 MAC 地址
  p_mac_address = bpf_map_lookup_elem(&m_arp_table, &p_ip->daddr);
  if(!p_mac_address) {
    bpf_debug("mac not found!!0x%x\n", p_ip->daddr);
    return 1;
  }
  // 将这个 MAC 地址复制到 p_eth->h_dest 中,p_eth->h_dest 是 ethhdr 结构的一个成员，表示 Ethernet 帧的目标 MAC 地址
  memcpy(p_eth->h_dest, p_mac_address, sizeof(p_eth->h_dest));
  bpf_debug("update mac %x %llx",  p_ip->daddr, *(u64 *)p_eth->h_dest);
  return 0;
}


/**
 * @brief 在outer header增加ipv4和gtpu首部
 * 
 * @param p_ctx 
 * @param p_far 
 * @return u32 XDP action
 */
static u32 create_outer_header_gtpu_ipv4(struct xdp_md *p_ctx, pfcp_far_t_ *p_far)
{
  bpf_debug("create_outer_header_gtpu_ipv4");
  struct ethhdr *p_eth;
  struct iphdr *p_ip;
  void *p_data = (void *)(long)p_ctx->data;
  void *p_data_end = (void *)(long)p_ctx->data_end;
  void *p_mac_address;

  // 为了增加TP/UPD/IP headers，resize首部大小
  // adjust space to the left
  bpf_xdp_adjust_head(p_ctx, (int32_t)-GTP_ENCAPSULATED_SIZE);

  // Packet buffer changed, all pointers need to be recomputed
  p_data = (void *)(long)p_ctx->data;
  p_data_end = (void *)(long)p_ctx->data_end;

  p_eth = p_data;
  if((void *)(p_eth + 1) > p_data_end) {
    bpf_debug("Invalid pointer");
    return XDP_DROP;
  }

  // 先前的ether hdr
  struct ethhdr *p_orig_eth = p_data + GTP_ENCAPSULATED_SIZE;
  if((void *)(p_orig_eth + 1) > p_data_end) {
    // 如果超出，表示数据包的大小不足以包含一个完整的 Ethernet 头部
    return XDP_DROP;
  }
  // 将原始的 Ethernet 头部复制到新的位置 p_eth
  memcpy(p_eth, p_orig_eth, sizeof(*p_eth));

  p_ip = (void *)(p_eth + 1);
  if((void *)(p_ip + 1) > p_data_end) {
    // 如果超出了，表示数据包的大小不足以包含一个完整的 IP 头部
    return XDP_DROP;
  }

  // 获取内部 IP 头部的位置
  struct iphdr *p_inner_ip = (void *)p_ip + GTP_ENCAPSULATED_SIZE;
  if((void *)(p_inner_ip + 1) > p_data_end) {
    // 如果超出了，表示数据包的大小不足以包含一个完整的内部 IP 头部
    return XDP_DROP;
  }

  // local_ip = upfcfg.n3_local_ip_network;

  // Add the outer IP header
  p_ip->version = 4; // 版本字段
  p_ip->ihl = 5; // No options
  p_ip->tos = 0; // 默认的服务类型
  p_ip->tot_len = htons(ntohs(p_inner_ip->tot_len) + GTP_ENCAPSULATED_SIZE); // 总长度字段被设置为内部 IP 数据包的总长度加上 GTP-U/IPv4 外部头部的大小
  p_ip->id = 0;            // No fragmentation
  p_ip->frag_off = 0x0040; // Don't fragment; Fragment offset = 0
  p_ip->ttl = 64;
  p_ip->protocol = IPPROTO_UDP; // 下一层的协议是 UDP
  p_ip->check = 0;
  // p_ip->saddr = local_ip;
  p_ip->saddr = htonl(LOCAL_IP); // 源 IP 地址
  bpf_debug("Source IP:%d\n", LOCAL_IP);
  // 目标地址为FAR 中的外部头部创建参数中的 IPv4 地址
  p_ip->daddr = p_far->forwarding_parameters.outer_header_creation.ipv4_address.s_addr;

  // Add the UDP header
  // 获取了新的 UDP 头部的位置，并检查是否超出了数据包的结束位置
  struct udphdr *p_udp = (void *)(p_ip + 1);
  if((void *)(p_udp + 1) > p_data_end) {
    return XDP_DROP;
  }

  p_udp->source = htons(GTP_UDP_PORT);
  p_udp->dest = htons(GTP_UDP_PORT);
  // 长度字段被设置为内部 IP 数据包的总长度加上 UDP 头部的长度、GTP-U 头部的长度和 GTP-U 扩展头部的长度
  p_udp->len = htons(ntohs(p_inner_ip->tot_len) + sizeof(*p_udp) + sizeof(struct gtpuhdr) + sizeof(struct gtpu_ext_header_s));
  p_udp->check = 0;

  bpf_debug("Destination MAC:%x:%x:%x\n", p_eth->h_dest[0], p_eth->h_dest[1], p_eth->h_dest[2]);
  bpf_debug("Destination MAC:%x:%x:%x\n", p_eth->h_dest[3], p_eth->h_dest[4], p_eth->h_dest[5]);
  p_mac_address = bpf_map_lookup_elem(&m_arp_table, &p_ip->daddr);
  if(!p_mac_address) {
    // 找不到目标IP对应的MAC地址
    bpf_debug("mac not found!!\n");
    return XDP_DROP;
  }
  // swap_src_dst_mac(p_data);
  memcpy(p_eth->h_dest, p_mac_address, sizeof(p_eth->h_dest));
  bpf_debug("Destination MAC:%x:%x:%x\n", p_eth->h_dest[0], p_eth->h_dest[1], p_eth->h_dest[2]);
  bpf_debug("Destination MAC:%x:%x:%x\n", p_eth->h_dest[3], p_eth->h_dest[4], p_eth->h_dest[5]);
  bpf_debug("Destination IP:%d Port:%d\n", p_ip->daddr, p_far->forwarding_parameters.outer_header_creation.port_number);

  // Add the GTP header
  struct gtpuhdr *p_gtpuh = (void *)(p_udp + 1);
  if((void *)(p_gtpuh + 1) > p_data_end) {
    return XDP_DROP;
  }

  u8 flags = GTPU_EXT_HDR_PRESENT;
  memcpy(p_gtpuh, &flags, sizeof(u8));
  p_gtpuh->message_type = GTPU_G_PDU;
  p_gtpuh->message_length = htons(ntohs(p_inner_ip->tot_len) + 4 + 4);
  p_gtpuh->teid = htonl(p_far->forwarding_parameters.outer_header_creation.teid);
  p_gtpuh->sequence = 0x0000;
  p_gtpuh->pdu_number = 0x00;
  p_gtpuh->next_ext_type = GTPU_EXT_HDR_PDU_SESSION_CONTAINER;

  struct gtpu_ext_header_s *p_gtpu_ext = (void *)(p_gtpuh + 1);
  // if((void *)(p_gtpu_ext + 1) > p_data_end) {
  //   return XDP_DROP;
  // }
  p_gtpu_ext->len = 0x01;
  p_gtpu_ext->pad = 0x0000;
  p_gtpu_ext->type = 0x00;

  // Compute l3 checksum 校验和
  __wsum l3sum = pcn_csum_diff(0, 0, (__be32 *)p_ip, sizeof(*p_ip), 0);
  pcn_l3_csum_replace(p_ctx, IP_CSUM_OFFSET, 0, l3sum, 0);

  bpf_debug("GTPU header were pushed!");
  
  return XDP_PASS;
}


/* apply the far*/
static u32 pfcp_far_apply(struct xdp_md *p_ctx, pfcp_far_t_ *p_far, enum FlowDirection direction)
{
  void *p_data = (void *)(long)p_ctx->data;
  void *p_data_end = (void *)(long)p_ctx->data_end;
  struct ethhdr *p_eth = p_data;

  u8 dest_interface;
  u16 outer_header_creation;

  if((void *)(p_eth + 1) > p_data_end) {
    bpf_debug("Invalid pointer");
    return XDP_DROP;
  }

  if(!p_far) {
    bpf_debug("Invalid FAR!");
    return XDP_DROP;
  }
  bpf_debug("in far");
  dest_interface = p_far->forwarding_parameters.destination_interface.interface_value;
  outer_header_creation = p_far->forwarding_parameters.outer_header_creation.outer_header_creation_description;


  if(p_far->apply_action.forw) {
    if(dest_interface == INTERFACE_VALUE_CORE) {
      // Redirect to DN
      bpf_debug("Destination is to INTERFACE_VALUE_CORE\n");
      // 根据Outer header creation去包头
      switch(outer_header_creation) {
      case OUTER_HEADER_CREATION_UDP_IPV4:
        bpf_debug("OUTER_HEADER_CREATION_UDP_IPV4\n");
        struct ethhdr *p_new_eth = p_data + GTP_ENCAPSULATED_SIZE;

        // Move eth header forward.
        if((void *)(p_new_eth + 1) > p_data_end) {
          return 1;
        }
        __builtin_memcpy(p_new_eth, p_eth, sizeof(*p_eth));

        // Update destination mac address.
        struct iphdr *p_ip = (void *)(p_new_eth + 1);

        if((void *)(p_ip + 1) > p_data_end) {
          return XDP_DROP;
        }

        if(update_dst_mac_address(p_ip, p_new_eth)) {
          return XDP_DROP;
        }

        // Adjust head to the right.
        bpf_xdp_adjust_head(p_ctx, GTP_ENCAPSULATED_SIZE);
        

        __u32 rtn = bpf_redirect_map(&m_redirect_interfaces, direction, 0);
        bpf_debug("%d", rtn);
        if (rtn == XDP_REDIRECT) {
          bpf_debug("redirect");
          return rtn;
        }
        bpf_debug("OUTER_HEADER_CRAEATION_UDP_IPV4 REDIRECT FAILED\n");
        break;
      case OUTER_HEADER_CREATION_UDP_IPV6:
        bpf_debug("OUTER_HEADER_CREATION_UDP_IPV6\n");
        // 尚未实现ipv6
        break;
      default:
        bpf_debug("In destination to CORE - Invalid option: %d", outer_header_creation);
      }
    } else if(dest_interface == INTERFACE_VALUE_ACCESS) {
      // Redirect to gNB.
      bpf_debug("Destination is to INTERFACE_VALUE_ACCESS");
      switch(outer_header_creation) {
      case OUTER_HEADER_CREATION_GTPU_UDP_IPV4:
        bpf_debug("OUTER_HEADER_CREATION_GTPU_UDP_IPV4");
        // bpf_debug2("outer header creation ipv4");
        create_outer_header_gtpu_ipv4(p_ctx, p_far);
        return bpf_redirect_map(&m_redirect_interfaces, direction, 0);
        break;
      case OUTER_HEADER_CREATION_GTPU_UDP_IPV6:
        bpf_debug("OUTER_HEADER_CREATION_GTPU_UDP_IPV6");
        break;
      default:
        bpf_debug("In destination to ACCESS - Invalid option: %d", outer_header_creation);
      }
    }
  } else {
    // 不是转发操作
    bpf_debug("Forward action unset");
  }
  return XDP_PASS;
}


/**
 * @brief 检查pdr匹配情况，上行
 * 
 * @return u32 0 (Success), 1 (Fail)
 */
static u32 pfcp_pdr_match_pdi_access(struct xdp_md *p_ctx, pfcp_pdr_t_ *p_pdr, struct iphdr *p_iph, teid_t_ teid)
{
  if(!p_iph) {
    bpf_debug("IP header is NULL!!");
    return 1;
  }


  if(p_pdr->outer_header_removal.outer_header_removal_description != OUTER_HEADER_REMOVAL_GTPU_UDP_IPV4
      || p_pdr->pdi.source_interface.interface_value != INTERFACE_VALUE_ACCESS
      || p_pdr->pdi.fteid.teid != teid
      // || p_pdr->pdi.ue_ip_address.ipv4_address != p_iph->saddr
    ){
        bpf_debug("Not match:");
        bpf_debug("OHRD: %d", OUTER_HEADER_REMOVAL_GTPU_UDP_IPV4 );
        bpf_debug("OHRD: %d", p_pdr->outer_header_removal.outer_header_removal_description);
        bpf_debug("Interface: %d", INTERFACE_VALUE_ACCESS);
        bpf_debug("Interface: %d", p_pdr->pdi.source_interface.interface_value);
        bpf_debug("TEID: %d", teid);
        bpf_debug("TEID: %d", p_pdr->pdi.fteid.teid);
        // bpf_debug("IPv4: %d", p_iph->saddr);
        bpf_debug("IPv4: %d", p_pdr->pdi.ue_ip_address.ipv4_address);
        return 1;
    }

  bpf_debug("All atrributes were matched!!");
  return 0;
}


/**
 * @brief 检查pdr匹配情况，下行
 * 
 * @return u32 0 (Success), 1 (Fail)
 */
static u32 pfcp_pdr_match_pdi_downlink(pfcp_pdr_t_ *p_pdr, struct iphdr *p_iph)
{
  if(!p_iph) {
    bpf_debug("IP header is NULL!!");
    return 0;
  }


  if(p_pdr->outer_header_removal.outer_header_removal_description != OUTER_HEADER_REMOVAL_UDP_IPV4
      || p_pdr->pdi.source_interface.interface_value != INTERFACE_VALUE_CORE
      // || p_pdr->pdi.fteid.teid != teid
      || p_pdr->pdi.ue_ip_address.ipv4_address != p_iph->daddr
    ){
        bpf_debug("Not match:");
        bpf_debug("OHRD: %d", OUTER_HEADER_REMOVAL_UDP_IPV4 );
        bpf_debug("OHRD: %d", p_pdr->outer_header_removal.outer_header_removal_description);
        bpf_debug("Interface: %d", INTERFACE_VALUE_CORE);
        bpf_debug("Interface: %d", p_pdr->pdi.source_interface.interface_value);
        // bpf_debug("TEID: %d", teid);
        // bpf_debug("TEID: %d", p_pdr->pdi.fteid.teid);
        bpf_debug("IPv4: %d", p_iph->daddr);
        bpf_debug("IPv4: %d", p_pdr->pdi.ue_ip_address.ipv4_address);
        return 1;
    }

  bpf_debug("All atrributes were matched!!");
  return 0;
}


// 根据teid找pdr，上行

static u32 pfcp_pdr_lookup_uplink(struct xdp_md *p_ctx)
{
  pfcp_pdr_t_ *p_pdr;
  pfcp_far_t_ *p_far;
  struct gtpuhdr *p_gtpuh;
  u64 offset;
  teid_t_ teid;
  u32 i = 0;

  void *p_data = (void *)(long)p_ctx->data;
  void *p_data_end = (void *)(long)p_ctx->data_end;

  offset = sizeof(struct ethhdr) + sizeof(struct iphdr) + sizeof(struct udphdr) + sizeof(struct gtpuhdr) + sizeof(struct gtpu_ext_header_s);

  if(p_data + offset > p_data_end) {
    bpf_debug("Invalid GTP packet!");
    return XDP_PASS;
  }

  // Get GTP base address.
  p_gtpuh = p_data + sizeof(struct ethhdr) + sizeof(struct iphdr) + sizeof(struct udphdr);

  // 假设该包是G-PDU.
  // 假设有一个4字节长的extension header
  u8 *p_iph = (u8 *)p_gtpuh + + sizeof(struct gtpuhdr) + sizeof(struct gtpu_ext_header_s);

  teid = htonl(p_gtpuh->teid);
  bpf_debug("GTP GPDU teid %d with IPv4 payload received\n", teid);

  p_pdr = bpf_map_lookup_elem(&m_teid_pdr, &teid);

  if(!p_pdr) {
    bpf_debug("Error - unsync teid->pdrs map.");
    return XDP_DROP;
  }

  // check pdr parameters.
  if(pfcp_pdr_match_pdi_access(p_ctx, &p_pdr[i], (struct iphdr *)p_iph, teid) == 0) {
    bpf_debug("PDR associated with teid %d found! PDR id is %d\n", teid, p_pdr->pdr_id.rule_id);

    // apply far
    p_far = bpf_map_lookup_elem(&my_fars, &p_pdr->far_id.far_id);
    return pfcp_far_apply(p_ctx, p_far, UPLINK);
  }

  return XDP_PASS;
}


// 根据ip找pdr，下行
static u32 pfcp_pdr_lookup_downlink(struct xdp_md *p_ctx)
{
  pfcp_pdr_t_ *p_pdr;
  pfcp_far_t_ *p_far;
  struct iphdr *p_iph;
  u64 offset;
  u32 dest_ip;
  u32 i = 0;

  void *p_data = (void *)(long)p_ctx->data;
  void *p_data_end = (void *)(long)p_ctx->data_end;

  // 最短，但不一定是UDP
  offset = sizeof(struct ethhdr) + sizeof(struct iphdr) + sizeof(struct udphdr);

  if(p_data + offset > p_data_end) {
    bpf_debug("Invalid GTP packet!");
    return XDP_PASS;
  }

  // Get GTP base address.
  p_iph = p_data + sizeof(struct ethhdr);

  dest_ip = p_iph->daddr;
  bpf_debug("Destination IP %x in IPv4 payload received", dest_ip);
  p_pdr = bpf_map_lookup_elem(&m_ueip_pdr, &dest_ip);

  if(!p_pdr) {
    bpf_debug("Error - unsync teid->pdrs map.");
    // return XDP_DROP;
    return XDP_PASS;
  }

  // check pdr parameters
  if(pfcp_pdr_match_pdi_downlink(&p_pdr[i], (struct iphdr *)p_iph) == 0) {
    // apply far
    p_far = bpf_map_lookup_elem(&my_fars, &p_pdr->far_id.far_id);
    bpf_debug("PDR associated with UP IP %d found! PDR id:%d and FAR id:%d", htonl(p_iph->daddr), p_pdr->pdr_id.rule_id,
              p_pdr->far_id.far_id);
    return pfcp_far_apply(p_ctx, p_far, DOWNLINK);
  }

  return XDP_PASS;
}


// Uplink entry point.
static int uplink_entry_point(struct xdp_md *p_ctx)
{
  bpf_debug("XDP SESSION CONTEXT - UPLINK\n");
  u32 action = pfcp_pdr_lookup_uplink(p_ctx);
  bpf_debug("up entry %d", action);
  return action;
}


// Downlink entry point.
static int downlink_entry_point(struct xdp_md *p_ctx)
{
  bpf_debug("XDP SESSION CONTEXT - DOWNLINK\n");
  u32 action = pfcp_pdr_lookup_downlink(p_ctx);
  bpf_debug("down entry %d", action);
  return action;
}



/**
 * PART 2:
 * For Packets Classification 
 **/

// 判断ipv4包是否合法
static u8 ip_inner_check_ipv4(struct xdp_md *ctx, struct iphdr *iph);


/**
 * @brief 调用处理函数
 * 
 * @param p_ctx The user accessible metadata for xdp packet hook
 * @param teid 不再使用
 * @param source_value 包来源
 * @param ipv4_address 不再使用
 * @return u32 XDP action
 */
static u32 tail_call_next_prog(struct xdp_md *p_ctx, teid_t_ teid, u8 source_value, u32 ipv4_address)
{
  // 为提升兼容性，当前版本不再使用tail call，改为普通的函数调用
  int rtn = XDP_PASS;
  switch (source_value) {
  case INTERFACE_VALUE_ACCESS:{
    // bpf_debug("test ACCESS\n");
    rtn = uplink_entry_point(p_ctx);  // replace tail call
    // bpf_debug("test ACCESS2\n");
    break;
  }
  case INTERFACE_VALUE_CORE:
    // bpf_debug("test CORE\n");
    rtn = downlink_entry_point(p_ctx);  // replace tail call
    // bpf_debug("test CORE2\n");
    break;
    default: break;
  }
  bpf_debug("Function call %d", rtn);
  return rtn;
}


// 检查一个GTP包是否为G-PDU，如果是，则交由处理链下一步处理
static u32 gtp_handle(struct xdp_md *p_ctx, struct gtpuhdr *p_gtpuh, u32 src_ue_ip)
{
  void *p_data_end = (void *)(long)p_ctx->data_end;

  // 假设有只有一个长度为4字节的ext header
  if((void *)p_gtpuh + sizeof(*p_gtpuh) + sizeof(struct gtpu_ext_header_s)> p_data_end) {
    bpf_debug("Invalid GTPU packet");
    return XDP_DROP;
  }
  __u8 flags;
  memcpy(&flags, p_gtpuh, sizeof(__u8));
  if((flags & 0x34) != 0x34) {
    bpf_debug("Unacceptable header flag");
    return XDP_DROP;
  }

  // 不是G-PDU，是其他类型的PDU.
  if(p_gtpuh->message_type != GTPU_G_PDU) {
    bpf_debug("Message type 0x%x is not GTPU GPDU(0x%x)", p_gtpuh->message_type, GTPU_G_PDU);
    return XDP_PASS;
  }

  bpf_debug("GTP GPDU received");

  struct gtpu_ext_header_s *p_gtpu_ext_hdr = (struct gtpu_ext_header_s *)(p_gtpuh + 1);

  if(!ip_inner_check_ipv4(p_ctx, (struct iphdr *)(p_gtpu_ext_hdr + 1))) {
    bpf_debug("Invalid IP inner");
    return XDP_DROP;
  }

  // 交由下一步处理函数
  int rtn = XDP_PASS;
  rtn = tail_call_next_prog(p_ctx, p_gtpuh->teid, INTERFACE_VALUE_ACCESS, src_ue_ip);
  // 如果tail call成功，则不会执行以下语句，因为tail_call_next_prog不会返回
  // bpf_debug("BPF tail call was not executed! teid %d\n", htonl(p_gtpuh->teid));

  // return XDP_PASS;
  // 但现在不再使用tail call，改为普通的函数调用
  return rtn;
}


// 处理UDP头
static u32 udp_handle(struct xdp_md *p_ctx, struct udphdr *udph, u32 src_ip, u32 dest_ip)
{
  void *p_data_end = (void *)(long)p_ctx->data_end;
  u32 dport;


  if((void *)udph + sizeof(*udph) > p_data_end) {
    bpf_debug("Invalid UDP packet");
    return XDP_ABORTED;
  }

  bpf_debug("UDP packet validated");
  dport = htons(udph->dest);

  int rtn = XDP_PASS;

  switch(dport) {
  case GTP_UDP_PORT:
    // 源ip是ue ip (uplink).
    rtn = gtp_handle(p_ctx, (struct gtpuhdr *)(udph + 1), src_ip);
    break;
  default:
    // 目的ip是ueip (donwlink).
    rtn = tail_call_next_prog(p_ctx, 0, INTERFACE_VALUE_CORE, dest_ip);

    // return XDP_PASS;
  }
  return rtn;
}


// 处理ipv4首部
static u32 ipv4_handle(struct xdp_md *p_ctx, struct iphdr *iph)
{
  void *p_data_end = (void *)(long)p_ctx->data_end;
  u32 ip_src;
  u32 ip_dest;


  if((void *)iph + sizeof(*iph) > p_data_end) {
    bpf_debug("Invalid IPv4 packet");
    return XDP_ABORTED;
  }
  ip_src = iph->saddr;
  ip_dest = iph->daddr;
  
  bpf_debug("Valid IPv4 packet: raw source addr:0x%x, raw dest addr:0x%x\n", ip_src,ip_dest);

  // bpf_debug("Valid IPv4 packet: raw daddr:0x%x", ip_dest);
  int rtn = XDP_PASS;
  bpf_debug2("ip protocal: %d",iph->protocol);
  switch(iph->protocol) {
  case IPPROTO_UDP:
    rtn = udp_handle(p_ctx, (struct udphdr *)(iph + 1), ip_src, ip_dest);
    break;
  case IPPROTO_TCP:
    bpf_debug("TCP protocol L4");
  default:
    bpf_debug("Other protocal L4");
    // 目的ip是ue ip (donwlink).
    rtn = tail_call_next_prog(p_ctx, 0, INTERFACE_VALUE_CORE, ip_dest);
    // return XDP_PASS;
  }
  // bpf_debug2("ipv4 handle %d", rtn);
  return rtn;
}


// 判断是否是ipv4
static u8 ip_inner_check_ipv4(struct xdp_md *p_ctx, struct iphdr *iph)
{
  void *p_data_end = (void *)(long)p_ctx->data_end;

  if((void *)iph + sizeof(*iph) > p_data_end) {
    bpf_debug("Invalid IPv4 packet");
    return XDP_ABORTED;
  }

  return iph->version == 4;
}


/**
 * @brief 解析数据包的二层字段，交由三层处理函数处理
 * 
 * @param p_ctx 
 * @param ethh 
 * @return u32 XDP action
 */
static u32 eth_handle(struct xdp_md *p_ctx, struct ethhdr *ethh)
{
  void *p_data_end = (void *)(long)p_ctx->data_end;
  u16 eth_type;
  u64 offset;

  offset = sizeof(*ethh);
  if((void *)ethh + offset > p_data_end) {
    bpf_debug("Cannot parse L2");
    return XDP_PASS;
  }

  eth_type = htons(ethh->h_proto);
  bpf_debug("Debug: eth_type:0x%x", eth_type);

  switch(eth_type) {
  case ETH_P_IP:
    return ipv4_handle(p_ctx, (struct iphdr *)((void *)ethh + offset));
  case ETH_P_IPV6:
  case ETH_P_ARP:
  default:
    bpf_debug("Cannot parse L2: L3off:%llu proto:0x%x", offset, eth_type);
    // 假设只有ETH_P_IP
    return ipv4_handle(p_ctx, (struct iphdr *)((void *)ethh + offset));
  }
}

/**
 * @brief UPF处理逻辑入口
 * 
 */
SEC("xdp_entry_point")
int entry_point(struct xdp_md *p_ctx)
{
  void *p_data = (void *)(long)p_ctx->data;
  struct ethhdr *eth = p_data;

  bpf_debug("XDP ENTRY POINT\n");

  int rtn = eth_handle(p_ctx, eth);
  bpf_debug("entry return %d", rtn);
  return rtn;
}

char _license[] SEC("license") = "GPL";
