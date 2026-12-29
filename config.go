package main

import (
	"github.com/go-ini/ini"
)

type ConfigHTTP struct {
	Port int `ini:"port"`
}

type ConfigService struct {
	Name        string `ini:"name"`
	DisplayName string `ini:"display_name"`
	Description string `ini:"description"`
}

type ConfigTLS struct {
	Cert string `ini:"cert"`
	Key  string `ini:"key"`
}

type ConfigRTSP struct {
	StreamSecretKey string `ini:"stream_secret_key"`
}

type Config struct {
	HTTP    ConfigHTTP    `ini:"http"`
	Service ConfigService `ini:"service"`
	TLS     ConfigTLS     `ini:"tls"`
	RTSP    ConfigRTSP    `ini:"rtsp"`
}

var config *Config

func init() {
	config = &Config{
		HTTP: ConfigHTTP{
			Port: 10008,
		},
		Service: ConfigService{
			Name:        "EasyDarwin",
			DisplayName: "EasyDarwin",
			Description: "A RTSP server",
		},
	}
	_ = ini.MapTo(config, "./easydarwin.ini")
}

// ReloadConfig re-reads the configuration file.
func ReloadConfig() {
	_ = ini.MapTo(config, "./easydarwin.ini")
}
