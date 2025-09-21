package router

import "Market/router/basicdata"

type BackStage struct {
	Basicdata basicdata.RouterGroup
}

var BackStageApp = new(BackStage)
