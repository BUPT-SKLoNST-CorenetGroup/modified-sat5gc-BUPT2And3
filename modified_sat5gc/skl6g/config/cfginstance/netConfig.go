package config

import (
	"crypto/tls"
	"net/http"
	"time"
)

var Transport = &http.Transport{
	TLSClientConfig:     &tls.Config{InsecureSkipVerify: true}, // 不校验服务端证书
	MaxIdleConns:        100,
	MaxIdleConnsPerHost: 10,
	IdleConnTimeout:     60 * time.Second, // 连接空闲超时
}
