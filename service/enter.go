package service

import (
	"Market/service/basicdata"
)

type ServiceGroup struct {
	BasicdataServiceGroup basicdata.ServiceGroup
}

var ServiceGroupApp = new(ServiceGroup)
