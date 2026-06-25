package config

import "github.com/sirupsen/logrus"

func Load() {
	logrus.SetFormatter(&logrus.JSONFormatter{})
	logrus.SetLevel(logrus.InfoLevel)
	logrus.Info("Configuration loaded")
}
