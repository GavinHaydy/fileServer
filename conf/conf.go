package conf

import (
	"os"
)

var Conf Config

type Config struct {
	Files FileServer `yaml:"base"`
}

type FileServer struct {
	Host string `yaml:"host"`
	Port string `yaml:"port"`
}

func initFileServer() {
	Conf.Files.Host = os.Getenv("GR_FILES_HOST")
	if Conf.Files.Host == "" {
		Conf.Files.Host = "http://localhost"
	}

	Conf.Files.Port = os.Getenv("GR_FILES_PORT")
	if Conf.Files.Port == "" {
		Conf.Files.Port = "58888"
	}

}

func MustInitConfByEnv() {
	initFileServer()
}
