package application

import koanf "github.com/AnjeZenda/finance-helper-az/toolkit/pkg/config/engine"

type Application struct {
	config *koanf.Config
}

type Congig struct {
}

func New() *Application {
	return &Application{}
}

func Run() error {

	return nil
}
