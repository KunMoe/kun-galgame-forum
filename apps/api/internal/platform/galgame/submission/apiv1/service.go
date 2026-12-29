package apiv1

import (
	"kun-galgame-api/internal/platform/galgame/kernel"
	"kun-galgame-api/internal/platform/trust/gate"
)

type Service struct {
	kernel.Kernel
	catalog Catalog
	check   *gate.CheckService
	scan    *gate.ScanService
}

func New(k kernel.Kernel, catalog Catalog, check *gate.CheckService, scan *gate.ScanService) *Service {
	return &Service{Kernel: k, catalog: catalog, check: check, scan: scan}
}
