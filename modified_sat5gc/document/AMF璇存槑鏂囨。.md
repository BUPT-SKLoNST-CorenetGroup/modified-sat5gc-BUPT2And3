# AMF说明文档

## 总体功能说明

AMF（Access and Mobility Management function，接入移动性管理功能）负责UE（User Equipment，用户终端）的注册、连接、访问验证授权、移动性和可达性管理，在UE和SMF（Session Management function，会话管理功能）之间提供SM（Session Management，会话管理）消息的传输等功能。

## 实现流程

1.  UE注册流程——TS 23.502 4.2.2.2.2\
    目前只实现了Initial Registration的部分功能。

2.  PDU会话建立流程——TS 23.502 4.3.2.2.1\
    目前只实现了PDU会话初始建立的部分功能。

## 实现服务

*   UEContextTransfer，用于UE注册step4,5——TS29.518 5.2.2.2.1

*   RegistrationStatusUpdate，用于UE注册step4,5——TS29.518 5.2.2.2.2

*   N1N2MessageTransfer，用于PDU会话建立step11——TS29.518 5.2.2.3.1

## 目录结构

### 使用的库

*   ishidawataru/sctp

*   issue9/autoinc

*   labstack/echo

*   labstack/gommon (indirect)

*   looplab/fsm

*   go.uber.org/zap

*   gopkg.in/yaml.v3

*   mouse07410/asn1c

### 文件目录

```
--SKL6G
  |--bin
  |--pkg
  |--skl6g		// 项目源代码根目录
  |   |--config			// 配置目录
  |   |--logs			// log目录，暂时还有些问题
  |   |--utils			// 其他工具组件目录，包含协议栈目录
  |   |--nf_services	        // 服务化接口目录
  |   |   |--amf 		// 以amf为例
  |   |      |--models	        // 经由OpenAPI生成的所有AMF微服务的models
  |   |      |--Namf_communication	// 微服务目录
  |   |         |--auth				// TLS所用pem
  |   |    	|--handler			// 处理函数
  |   |     	|--logger			// 该服务初始化的logger
  |   |     	|--services			// 经由OpenAPI生成的所有AMF微服务的api
  |   |     	|--namf_communication.go	// 微服务运行的入口，包含main函数
  |   |--utils			// 协议栈支持目录
  |   |   |--nas                // NAS协议栈
  |   |      |--handler	        // 对应流程处理函数
  |   |      |--message	        // 建立发送NAS消息
  |   |      |--nasfunc	        // NAS功能
  |   |      |--utils	        // 其他工具组件目录
  |   |      |--aes.c	       //AES算法
  |   |      |--nasDecode.c    //NAS消息解码
  |   |      |--nasEncode.c    //NAS消息编码
  |   |      |--nasMessage.h   //NAS消息固定的值
  |   |   |--ngap               // NGAP协议栈
  |   |      |--asn	        // ASN1C生成的相关文件
  |   |      |--handler	        // 对应流程处理函数
  |   |      |--message	        // 建立发送NGAP消息
  |   |      |--service	        // NGAP服务
  |   |      |--utils           // 其他工具组件目录
  |   |      |--decode.c   //NGAP消息解码
  |   |      |--encode.c   //NGAP消息编码
  |   |      |--ngapIE.c   //获取NGAP消息中的对应元素
  |   |      |--ngapMsg.c   //NGAP消息的具体构造
  |   |      |--dispatcher.go   //处理NGAP消息的入口函数 
  |   |      |--procedureCode.go   //NGAP各个过程的代码
  |   |   |--pfcp               // PFCP协议栈 （SMF使用）
          			
```

### 模块说明

|         模块名称        |         模块说明         |
| :-----------------: | :------------------: |
|        Models       |    AMF微服务所使用的数据结构    |
| Namf\_communication | AMF conmmunication服务 |
|         NAS         |        NAS协议栈        |
|         NGAP        |        NGAP协议栈       |

## 主要函数说明

*   **Namf\_communication模块**

    |             函数名            |                          所属文件                          |                 功能                 |
    | :------------------------: | :----------------------------------------------------: | :--------------------------------: |
    |       HandleN2Message      |                     n2\_message.go                     |         UE注册第3步处理N2message         |
    |  SendUERegistrationAccept  |                 registration\_accept.go                |            UE注册第21步注册接受            |
    |      HandleNasMessage      |                     nas\_message.go                    |        建立PDU会话第1、3、5步处理Nas消息       |
    | HandleSmContextCreatedData |                     sm\_context.go                     |  建立PDU会话第5步处理SmContextCreatedData  |
    |     HandleN2PduSession     |                   n2\_pdu\_session.go                  |        建立PDU会话第12步处理N2PDU会话        |
    |    HandleUpdateSMContext   |                 update\_sm\_context.go                 | 建立PDU会话第14、15、17步处理UpdateSMContext |
    |  RegistrationStatusUpdate  |   api\_individual\_ue\_context\_document\_service.go   |        UE注册4、5步获取旧的UEContext       |
    |     N1N2MessageTransfer    | api\_n1\_n2\_message\_collection\_document\_service.go |         建立PDU会话第11步N1N2消息传递        |

<!---->

*   **NAS模块**

    |              函数名              |               所属文件              |              功能             |
    | :---------------------------: | :-----------------------------: | :-------------------------: |
    |        nasMessageDecode       |           nasDecode.c           |           NAS消息解码           |
    |        messageXXEncode        |           nasEncode.c           |        各种NAS消息（XX）编码        |
    |      secureMessageEncode      |           nasEncode.c           |      Security NAS 消息编码      |
    |           HandleNAS           |           dispatch.go           |          处理传入的NAS消息         |
    |            Dispatch           |           dispatch.go           |         处理NAS消息的入口函数        |
    |           InitUEFSM           |             init.go             |        AMF侧的UE状态机初始化        |
    |  HandleAuthenticationResponse | HandleAuthenticationResponse.go | 处理Authentication Response消息 |
    |   HandleRegistrationRequest   |   HandleRegistrationRequest.go  |   处理Registration Request消息  |
    |   HandleSecurityModeComplete  |  HandleSecurityModeComplete.go  |  处理SecurityMode Complete消息  |
    |      HandleULNASTransport     |     HandleULNASTransport.go     |   处理Uplink NAS Transport消息  |
    |            BuildXX            |             build.go            |        创建对应的NAS XX 消息       |
    |             sendXX            |             send.go             |        发送对应的NAS XX 消息       |
    | CommonProcedureULNASTransport |    func\_comonProcedureReq.go   |   处理Uplink NAS Transport消息  |
    | CommonProcedureDLNASTransport |    func\_comonProcedureReq.go   | 处理Downlink  NAS Transport消息 |

<!---->

*   **NGAP模块**

    |                  函数名                  |                   所属文件                   |                   功能                   |
    | :-----------------------------------: | :--------------------------------------: | :------------------------------------: |
    |                Dispatch               |               dispatcher.go              |               NGAP流程入口函数               |
    |              go\_buildXX              |                 ngapMsg.c                |          供Go语言调用的NGAP消息构建接口函数          |
    |                 newXX                 |                 ngapMsg.c                |          C语言自己调用的NGAP消息构建接口函数          |
    |             EncodeWithLen             |                 encode.c                 |           ngap消息编码并获取编码后消息长度           |
    |   HandleInitialContextSetupResponse   |   HandleInitialContextSetupResponse.go   |   处理Initial Context Setup Response消息   |
    |         HandleInitialUEMessage        |         HandleInitialUEMessage.go        |         处理Initial UE Message消息         |
    |          HandleNGSetupRequest         |          HandleNGSetupRequest.go         |          处理NG Setup Request消息          |
    | HandlePDUSessionResourceSetupResponse | HandlePDUSessionResourceSetupResponse.go | 处理PDUSession Resource Setup Response消息 |
    |        HandleUplinkNASTransport       |        HandleUplinkNASTransport.go       |        处理Uplink NAS Transport消息        |
    |                BuildXX                |                 build.go                 |             创建对应的NGAP XX 消息            |
    |                 sendXX                |                  send.go                 |             发送对应的NGAP XX 消息            |
    |                  Run                  |                service.go                |                运行SCTP服务                |
    |             ListenAndServe            |                service.go                |               接受并处理SCTP消息              |
    |                Send2RAN               |                service.go                |             将对应的消息发送给对应的RAN            |

## 流程说明

### UE初始注册流程

- TS 23.502 4.2.2.2
  ![UE注册流程图](images/image-23502UE注册.png "UE注册")
  **由于目前只实现了AMF、SMF这两个网元及初始注册流程，所以注册流程目前只实现了step 1, 3, 9（部分）,21,22**
- UE初始注册过程图
  ![UE注册过程图](images/image-UE注册.png "UE注册过程")
### pdu会话建立流程
- TS 23.502 4.3.2.2
  ![PDU会话建立流程图](images/image-PDU会话建立.png "PDU会话建立")
  **由于目前只实现了AMF、SMF这两个网元及初始PDU会话建立流程，所以会话建立流程目前只实现了step 1, 3, 5, 10, 12, 13, 14**
### AMF侧UE状态转换图
- 核心网侧UE状态转换图
  ![网络侧UE状态转换](images/image-网络侧UE状态机.png "网络侧UE状态机")
  目前仅实现了一部分网络状态转换，具体见NAS文件夹下init.go文件代码所示。
