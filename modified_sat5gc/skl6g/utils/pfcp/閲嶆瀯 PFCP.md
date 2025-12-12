# 重构 PFCP

目录树如下：
```
└── skl6g                 // 项目目录
    ├── config             // 配置目录
    ├── logs               
    ├── nf_services             
    └── util
            ├── nas
            ├── ngap
            ├── pfcp
            │     ├── N4
            │     │    ├── dispatcher //捕获request/response信息
            │     │    ├── handler //处理收到的request/response信息
            │     │    ├── transport //封装包
            │     │    └── udp //udp发送/接收包
            │     └── test
            │           ├── smf //测试发送请求
            │           └── upf //接收请求，并发送回答
            └── sctp
```