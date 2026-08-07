package httpapi

import (
	"github.com/dronm/webapp"
)

func proxyAIRoutes(api *webapp.Group) {
	api.GET(
		"/proxy-ai/balance",
		webapp.WithName("proxyAI.balance"),
		webapp.WithPermission("proxyAI.balance"),
		webapp.WithService("ProxyAI", "Balance"),
	)
}

