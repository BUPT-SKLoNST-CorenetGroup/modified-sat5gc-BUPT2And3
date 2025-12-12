# sat5gc

## 该版本包含多用户、auth算法

## 1. 需求清单

### 1.1 实现流程

1. UE注册——TS23.502 4.2.2.2.2
2. PDU会话建立——TS23.502 4.3.2.2.1

### 1.2 实现服务

1. UEContextTransfer，用于UE注册step4,5——TS29.518 5.2.2.2.1
2. RegistrationStatusUpdate，用于UE注册step4,5——TS29.518 5.2.2.2.2
3. N1N2MessageTransfer，用于PDU会话建立step11——TS29.518 5.2.2.3.1

## 2. 目录结构

源代码位于skl6g下，目录树结构为如下。为了尽可能的减少网络依赖，目前已尽可能的将依赖的文件get到了项目目录下，方便直接开发调试。

/config下为基础组件和各微服务的配置，暂时还没有写成yaml的格式，后续改进。

/log下为生成的log，echo的log会自行记录，各微服务的log需自行记录，格式见后文。

/nf_services为各网元微服务的源码，其中一级目录为网元名称（如/amf，/smf）。一级目录下包含/models，为该网元微服务的yaml集合生成的model文件集合，目前为了防止出现同名冲突，暂时不合并。其余文件夹为各微服务归属文件夹。以/nf_services/smf/nsmf_pdusession为例，其中/auth为支持TLS的pem文件，/service为其接口服务，也是**服务化接口开发的同学主要负则的部分**，同名的go文件包含微服务的main函数，即配置和部署。

/util目录下为其他工具组件，其中**包含协议栈开发的同学主要负责的各个目录**，后续依赖包整合之后也会放在这里。

目录树如下：
```
ROOT PATH OF THE PROJECT, BOTH ON WINDOWS AND LINUX (using Goland) !
    
.idea
├── skl6g
│   ├── config              // 配置目录
│   ├── logs                // 日志目录
│   ├── nf_services         // 服务化接口目录
│   │   ├── amf
│   │   ├── gnb
│   │   ├── smf
│   │   ├── test
│   │   └── ue
│   ├── utils               // 协议栈支持目录
│   │   ├── nas
│   │   ├── ngap
│   │   └── pfcp
│   └── go.mod 
```

文件树更新为上图所示，暂时使用go mod进行包管理。为了一致性，大家在构建module的时候可以考虑用go mod的特性，参考命令如下：

```bash
// 初始化module
go mod init __MODULE_NAME__

// 处理依赖
go mod tidy

// 下载依赖module
go mod download
```

## 3. 编译和安装

### 3.1 推荐环境

> - OS：Ubuntu 18.04.5 (暂定，具体由UPF的要求决定)
> - GO 1.16.5 linux/amd64
> - gcc version 9.3.0 or higher
> - cmake version 3.20.5 or higher
> - kernel version 5.4.0-84-generic (暂定，具体由UPF的要求决定)

### 3.2 安装UPF依赖

1. 编译工具安装

```bash
sudo apt install git gcc make autoconf libtool
```

2. 安装 gtp5g

默认在~路径下安装，下同

```bash
git clone https://github.com.cnpmjs.org/PrinzOwO/gtp5g.git
cd gtp5g
git tag 
git checkout 
make clean && make
sudo make install
```

3. 安装 libmnl

```bash
git clone git://git.netfilter.org/libmnl
cd libmnl
sh autogen.sh
./configure
sudo make
sudo make install

ldd /usr/local/lib/libmnl.so
sudo apt install -y aptitude
sudo aptitude install -y pkg-config libgmp3-dev
PKG_CONFIG_PATH=/usr/local/lib/pkgconfig
export PKG_CONFIG_PATH
```

4. 安装 libgtp5gnl

```bash
git clone https://github.com.cnpmjs.org/PrinzOwO/libgtp5gnl.git
cd libgtp5gnl
autoreconf -iv
./configure --prefix=`pwd`
sudo make
```

### 3.3 ngap和nas的CGO部分编译
1. 将对应目录下的.c文件编译为动态链接库.so文件：
2. 将对应动态链接库放入默认读取的目录下：
3. 将对应.h头文件放入默认读取的目录下：（似乎是需要的,不太确定了）

```bash
# for ngap:
cd ./skl6g/utils/ngap
sudo cp -r asn /usr/local/include/
# if still fail, try
sudo cp asn/* /usr/local/include/
gcc -fPIC -shared *.c ./asn/*.c ./utils/*.c -o libngap.so 
sudo cp libngap.so /usr/lib/libngap.so

# for security
sudo apt-get install openssl libssl-dev

# for nas:
# gcc -fPIC -shared nasDecode.c nasEncode.c nasMessage.c aes.c -o libnas.so
gcc -fPIC -shared nasDecode.c nasEncode.c nasMessage.c aes.c security.c -o libnas.so -lssl -lcrypto
sudo cp libnas.so /usr/lib/libnas.so
```

## 4. 使用说明

![自研核心网网络拓扑](document/images/自研核心网网络拓扑_220112_214622_1.jpg)
上图展示了脚本setup-link.sh所构建的网络拓扑

```bash
# 每次重启后需要重新安装gtp5g内核模块
cd ~/gtp5g
make
sudo make install

cd ~/source
# 实验开始最先执行此脚本，用途是设定网络配置，以普通用户身份执行
./setup-link.sh

# 以下命令也可以在goland执行
# 启动AMF
sudo ip netns exec ns2 /usr/local/go/bin/go run skl6g/nf_services/amf/namf_communication/namf_communication.go

# 启动SMF
sudo ip netns exec ns2 /usr/local/go/bin/go run skl6g/nf_services/smf/nsmf_pdusession/nsmf_pdusession.go

# 启动UPF
sudo ip netns exec ns2 /usr/local/go/bin/go run skl6g/nf_services/upf/main.go

# 启动UE和gNB
# 应预先安装好UERANSIM，并修改配置，官网有详细教程
cd ~/UERANSIM
sudo build/nr-gnb -c config/free5gc-gnb.yaml
sudo build/nr-ue -c config/free5gc-ue.yaml

# 进行ping连通性测试
ping -I uesimtun0 60.60.1.10

# 禁止手动执行setup-tunnel.sh
# 该脚本中的绝对路径需要手动修改！！！
# UPF接收到PFCP报文后自动执行此脚本，调用此脚本的代码在~/source/skl6g/upf/main.go
./setup-tunnel.sh

# 实验做完后执行remove-env.sh，用于删除网络环境
./remove-env.sh
```

## 5. Detail修改

### 5.1 OpenAPI生成的文件

1. 生成文件的分离

OpenAPI生成的文件一共两类，一类是model_XXX.go，即model文件，统一放在/models目录下；另一类为api_XXX.go，即接口文件，统一放在各网元微服务的/services目录下。服务化接口开发的主要工作是**完善api中的消息处理逻辑**。

2. api文件的修改

由于只使用OpenAPI生成的接口文件，并不使用OpenAPI的Server，所以接口函数文件要重写，服务器的路由也需要重写，即删除XXX_collection.go文件并重写XXX_service.go文件。具体如下，以api_pdu_sessions_collection_service为例：

```go
// 原先的func
//PostPduSessions - Create
//func PostPduSessions(ctx context.Context, pduSessionCreateData models.PduSessionCreateData) (openapi.ImplResponse, error) {
//	
//}

// 修改后的func
// 接口为统一格式，函数名不变
func PostPDUSession(c echo.Context) error{
	var sessionData models.PduSessionCreateData
	//entity := "{\"mnc\":\"VP\", \"mcc\":\"Noone\"}"

	// 从request中取body
	result, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		fmt.Println("ioutil.ReadAll err:", err)
		return err
	}
	fmt.Println(result)
	//fmt.Println([]byte(entity))

	//以json格式解码
	er := json.Unmarshal(result, &sessionData)
	if er != nil {
		fmt.Println("json.Unmarshal err:", err)
		return er
	}

	print(sessionData.Supi + strconv.Itoa(int(sessionData.PduSessionId)))
	
	// 用定义的logger记录具体消息
	logs.GetCommonLogger().Infow("From AMF" + string(result))
	
	// 处理逻辑，此处略过
	
	// 返回值，根据不同情况返回值不相同，此处仅为测试
	return c.String(http.StatusOK, "Interface Test")
}
```

### 5.2 Logger的使用

CommonLogger.go位于/logs目录下。使用Go开发的同学可以参照这个来写各个微服务自己使用的Logger，使用相对路径作为文件地址，打印自己的日志方便后续挑错，go-pfcp的部分也可以这么用，避免stdout输出信息爆炸。

```go
// 调用形式基本就是类似的，用package中定义变量的Get方法，后续的接口为zap.SugaredLogger类的接口
// 可以参考文档
logs.GetCommonLogger().Infow("From AMF" + string(result))
```

## 6. 相关链接

**Echo Go Server：**

[echo server简单示例教程](https://www.cnblogs.com/remixnameless/category/1921316.html)

[echo sample，一个比较完整的后端](https://github.com/pangpanglabs/echosample)

**Zap Logger:**

[zap 自定义日志及输出](http://docs.lvrui.io/2020/03/25/go%E8%AF%AD%E8%A8%80zap%E6%97%A5%E5%BF%97%E8%87%AA%E5%AE%9A%E4%B9%89%E8%BE%93%E5%87%BA/)

[zap-example, 官方API的一些使用](https://github.com/sandipb/zap-examples)

**Validator：**

[数据校验项目，后续可能用到](https://github.com/go-playground/validator)