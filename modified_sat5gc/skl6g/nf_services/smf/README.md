# smf模块

## 代码结构

.
├── config.go
├── models
├── models_amf
├── nsmf_pdusession
│   ├── auth
│   │   ├── cert.pem
│   │   └── key.pem
│   ├── handler
│   │   ├── pfcp_context.go
│   │   └── sm_context.go
│   ├── logger
│   │   └── logger.go
│   ├── nsmf_pdusession.go
│   ├── services
│   │   ├── api_individual_pdu_session_hsmfor_smf_service.go
│   │   ├── api_individual_sm_context_service.go
│   │   ├── api_pdu_sessions_collection_service.go
│   │   ├── api_sm_contexts_collection_service.go
│   │   ├── init.go
│   │   └── routers.go
│   ├── services_backup
│   │   ├── api_individual_pdu_session_hsmfor_smf_service.go
│   │   ├── api_individual_sm_context_service.go
│   │   ├── api_pdu_sessions_collection_service.go
│   │   └── api_sm_contexts_collection_service.go
│   ├── services_backup2
│   │   ├── api_individual_pdu_session_hsmfor_smf_service.go
│   │   ├── api_individual_sm_context_service.go
│   │   ├── api_pdu_sessions_collection_service.go
│   │   └── api_sm_contexts_collection_service.go
│   └── test
│       └── main.go
├── pfcp
│   ├── context
│   │   ├── pfcp_context.go
│   │   ├── pfcp.go
│   │   ├── sm_context.go
│   │   └── upf.go
│   ├── gtp
│   │   └── main.go
│   └── N4
│       ├── dispatcher
│       │   └── dispatch.go
│       ├── handler
│       │   └── handler.go
│       ├── transport
│       │   ├── paramters.go
│       │   └── transport.go
│       └── udp
│           └── server.go
├── README.md
├── smcontext
│   ├── pfcpcontext.go
│   └── smcontext.go
└── test
├── echo.go
└── main.go