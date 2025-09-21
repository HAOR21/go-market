package api

import (
	"Market/api/basicdata"
)

type ApiGroup struct {
	BasicdataGroup basicdata.ApiGroup
}

var ApiGroupApp = new(ApiGroup)
