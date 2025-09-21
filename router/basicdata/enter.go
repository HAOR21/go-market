package basicdata

type RouterGroup struct {
	MaterialRouter
	UserRouter
}

var RouterGroupApp = new(RouterGroup)
