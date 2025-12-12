## Separation配置流程

1. 修改`amf`的n2侧IP地址为核心网所在地址`192.168.1.233`

2. 修改`smf`下发的FAR规则3、4、13、14、10、20，IP地址为UERANSIM所在地址`192.168.1.232`

   - 根据需要修改PDR规则中用户终端的IP地址和DN

3. 修改`ngap`中对UPF的硬编码地址

4. 修改`upf`redirect等

   - cfg.h中

     `#define SAT5GC_RAN_IP  0x0a1db931  // 10.29.185.49` 修改为UERANSIM的IP地址

   - `test_ulcl_rules.c`

     `mp = getMac("wlan0",n3localip,n3remoteip);`修改为核心网的有线连接的网卡

     `__u32 n3_if = if_nametoindex("wlan0");`修改为核心网的有线连接的网卡

     `static const unsigned char n3localip[4]={10,29,172,232};`修改为核心网所在IP地址

     `static const unsigned char n3remoteip[4]={10,29,185,49};`修改为UERANSIM所在IP地址

5. `bootstrap_separation.sh`中修改xdp程序挂载的网卡

6. 修改`gnb`配置

   ```yaml
   linkIp: 127.0.0.1   # gNB's local IP address for Radio Link Simulation (Usually same with local IP)
   ngapIp: 192.168.1.232 # UERANSIM
   gtpIp: 192.168.1.232 # UERANSIM
   # List of AMF address information
   amfConfigs:
     - address: 192.168.1.233 # 5G Core
       port: 38412
   ```

### 