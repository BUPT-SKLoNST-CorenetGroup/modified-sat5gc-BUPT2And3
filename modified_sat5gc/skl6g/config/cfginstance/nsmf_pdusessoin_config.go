package config

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"io/ioutil"
)

type SmfConfig struct {
	Info Info   `yaml:"info"`
	Cfg  Config `yaml:"config"`
}

type Info struct {
	ServiceName        string `yaml:"serviceName"`
	ServiceId          string `yaml:"serviceId"`
	ServiceDescription string `yaml:"description"`
}

type Config struct {
	Deploy Deployment `yaml:"deployment"`
	Tls    TLS        `yaml:"tls"`
}

type Deployment struct {
	Addr string `yaml:"ipv4_addr"`
	Port int    `yaml:"port"`
}

type TLS struct {
	Perm string `yaml:"perm"`
	Key  string `yaml:"key"`
}

func SmfConfigInit(cfgPath string) SmfConfig {
	cfgFile, err := ioutil.ReadFile(cfgPath)
	if err != nil {
		fmt.Println("read file error - " + cfgPath)
	}

	cfgInstance := SmfConfig{}
	decodeErr := yaml.Unmarshal([]byte(cfgFile), &cfgInstance)
	if decodeErr != nil {
		fmt.Println("read decode error - " + cfgPath)
	}

	return cfgInstance
}
