# 5G——noun

## 网元

### UE——**User Equipment**

### AMF——**Access and Mobility Management Function**

### SMF——Session Management Function

### UPF——User Plane Function

### UDM——Unified Data Management

### AUSF——The Authentication Server Function

### UDSF——Unstructured Data Storage Function

## 接入网

### E-UTRA(N)——Evolved Universal Terrestrial Radio Access (Network)

### NG-RAN——Next-Generation RAN

FROM:https://www.linkedin.com/pulse/nr-gnb-ng-ran-5gc-why-5g-complex-marcin-dryjanski

> The **NG**-**RAN** represents the newly defined radio access network for **5G**. **NG**-**RAN** provides both NR (New Radio)and LTE radio access.
>
> a gNB (i.e. a **5G** base station), providing NR user plane and control plane services.
>
> an **ng**-eNB, providing LTE/E-UTRAN services towards the UE.

### 5G NR

![image-20210522130607554](images/image-20210522130607554.png)

### SNPN——Stand-alone Non-Public Network

## 网元标识符

### GUAMI——Globally Unique AMF ID

> The GUAMI is used to uniquely identify an AMF within a 5G network. It is comprised of the MCC (Mobile Country Code), MNC (Mobile Network Code), AMF Region ID, AMF Set ID and AMF Pointer.
>
> FROM:https://www.mpirical.com/glossary/guami-globally-unique-amf-id



## 用户标识符

### 5G GUTI——**5G Global Unique Temporary Identifier**

<img src="images/image-20210520145122375.png" alt="image-20210520145122375" style="zoom:70%;" />

https://www.techplayon.com/5g-nr-global-unique-temporary-identifier-guti/

### SUPI ——Subscription Permanent Identifier

FROM：https://www.techplayon.com/5g-identifiers-supi-and-suci/

<img src="images/image-20210604092607587.png" alt="image-20210604092607587" style="zoom: 50%;" />

### SUCI ——Subscription Concealed Identifier

FROM：https://www.techplayon.com/5g-identifiers-supi-and-suci/

<img src="images/image-20210604112236732.png" alt="image-20210604112236732" style="zoom:50%;" />

<img src="./images/v2-266009a4beecf1d445a705b328414276_1440w.jpg" style="zoom:47%;" />

<img src="https://res-static.hc-cdn.cn/fms/img/c678ca9a3abf0a0d9295b55f621207591603441139168.png" alt="5G系统——5G-GUTI、5G-TMSI、5G-S-TMSI、SUPI、SUCI2" style="zoom:50%;" />



### 5G-S-TMSI

FROM:https://www.mpirical.com/glossary/5g-s-tmsi-5g-s-temporary-mobile-subscriber-identity

 The 5G-S-TMSI is comprised of the AMF Set ID, AMF Pointer and 5G-TMSI

![image-20210602095500343](images/image-20210602095500343.png)

### PEI——Permanent Equipment Identifier

FROM：TS 29.571

<img src="images/image-20210604094423372.png" alt="image-20210604094423372" style="zoom:50%;" />

## 技术

### RAT——Radio Access Technology

比如 5G NR就是一个新的RAT技术 FROM：https://zh.wikipedia.org/wiki/5G_NR

### **LTE**——Long Term Evolution

LTE又叫做3.9G，是3G到4G的一个过渡，但其发展迅速，达到了4G标准

4G与LTE

> 首先，所谓4G，就是“The 4th Generation Communication System”（第四代移动通信及其技术）的简称。在ITU（国际电联）的定义里，任何达到或超过100Mbps的无线数据网络系统都可以称为4G。
>
> LTE的全称是“Long term Evolution”，直译“长程演进”。它是3G的演进，是3G与4G技术之间的一个过渡，是3.9G的全球标准。严格意义上，其实LTE一开始的定位仅仅是3G的加强版，但是随着后期的发展，大大超出当初设计者的预期。本来只能称做3.9G，但是由于不断的在继续改善升级，所以后续版本已经成为了真正的4G。
>
> 从两者的概念中我们可以了解到，4G和LTE并不是一回事，不过一般而言，LTE网络都能满足4G网络的标准(下行100Mbps)，而4G时代又以LTE网络为主，所以通常把二者结合在一起，统称为4G LTE。4G LTE最大的数据传输速率超过100Mbps，这个速率是移动电话数据传输速率的1万倍，也是3G移动电话速率的50倍。
>
> FROM:https://www.huaweicloud.com/articles/1fc26c7a8ec49e53adb514235dcb1ee9.html

### CIoT——Cellular Internet of Things

## 协议

### NG-AP——NG Application Protocol

<img src="./images/Snipaste_2021-05-20_16-04-19.png" style="zoom:47%;" />

### NAS——Non-access stratum

https://en.wikipedia.org/wiki/Non-access_stratum

## 服务

### GPRS——General packet radio service

## 其它

### IE—— Information element



### NSSAI——Network Slice Selection Assistance Information

### CP——Control Plane

### SCP——Service Communication Proxy

### PLMN——Public land mobile network

FROM：https://zh.wikipedia.org/wiki/%E5%85%AC%E5%85%B1%E9%99%86%E5%9F%BA%E7%A7%BB%E5%8A%A8%E7%BD%91

![image-20210522105047231](images/image-20210522105047231.png)

FROM：https://zh.wikipedia.org/wiki/%E7%A7%BB%E5%8A%A8%E8%AE%BE%E5%A4%87%E7%BD%91%E7%BB%9C%E4%BB%A3%E7%A0%81

![image-20210522105342903](images/image-20210522105342903.png)

### MCC——Mobile Country Codes

FROM：https://zh.wikipedia.org/wiki/%E8%A1%8C%E5%8B%95%E8%A3%9D%E7%BD%AE%E5%9C%8B%E5%AE%B6%E4%BB%A3%E7%A2%BC

![image-20210522105252361](images/image-20210522105252361.png)

### MNC——Mobile Network Codes

FROM：https://zh.wikipedia.org/wiki/%E7%A7%BB%E5%8A%A8%E8%AE%BE%E5%A4%87%E7%BD%91%E7%BB%9C%E4%BB%A3%E7%A0%81

![image-20210522105725364](images/image-20210522105725364.png)

### IAB——Integrated access and backhaul

### EPS——Evolved Packet System

### TAI——Tracking Area identity

### LADN——**Local Area Data Network**

### PDN——packet data network

### CAG——Closed Access Group

<img src="images/image-20210522150003659.png" alt="image-20210522150003659" style="zoom:67%;" />

### RACS——Radio Capabilities Signalling optimisation

### MICO——Mobile Initiated Connection Only

### USIM ——Universal Subscriber Identity Module

### DNN——Data Network Name

In 5G, Data Networks are specifically identified using a DNN. The DNN is typically in the form of an APN (Access Point Name).

FROM：https://www.mpirical.com/glossary/dnn-data-network-name

### PCO——Protocol Configuration Options

FROM：https://www.mpirical.com/glossary/pco-protocol-configuration-options