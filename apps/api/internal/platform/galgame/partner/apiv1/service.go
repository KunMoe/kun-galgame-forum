package apiv1

import (
	"kun-galgame-api/internal/platform/galgame/kernel"
	"kun-galgame-api/pkg/letmoeclient"
	"kun-galgame-api/pkg/moyuclient"
)

// Service shows what the two sister sites hold for a work.
type Service struct {
	kernel.Kernel
	moyu           *moyuclient.Client
	letmoe         *letmoeclient.Client
	letmoeFetchErr string
}

func New(k kernel.Kernel, moyu *moyuclient.Client, letmoe *letmoeclient.Client) *Service {
	return &Service{Kernel: k, moyu: moyu, letmoe: letmoe}
}
