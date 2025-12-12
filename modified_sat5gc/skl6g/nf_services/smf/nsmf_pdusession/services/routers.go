package services

import (
	"github.com/labstack/echo"
	"net/http"
	"strings"
)

type Route struct {
	Name        string
	Method      string
	Pattern     string
	HandlerFunc echo.HandlerFunc
}

type Routes []Route

func HandleIndex(c echo.Context) error {
	return c.String(http.StatusOK, "hello,smf!")
}
func ServicesRouterRegistration(e *echo.Group) {
	rpath := ""
	for _, r := range routes {
		switch r.Method {
		case "GET":
			e.GET(rpath+r.Pattern, r.HandlerFunc)
		case "POST":
			e.POST(rpath+r.Pattern, r.HandlerFunc)
		case "PUT":
			e.PUT(rpath+r.Pattern, r.HandlerFunc)
		case "DELETE":
			e.DELETE(rpath+r.Pattern, r.HandlerFunc)
		}
	}
}

var routes = Routes{
	{
		"PostSMContext",
		strings.ToUpper("Post"),
		"/sm-contexts/:smContextId",
		PostSmContexts,
	},
	//{
	//	"N1N2MessageTransfer",
	//	strings.ToUpper("Post"),
	//	"/sm-contexts/postTransfer",
	//	N1N2MessageTransfer,
	//},
	{
		"UpdateSmContexts",
		strings.ToUpper("Post"),
		"/sm-contexts/:smfId/modify",
		UpdateSmContexts,
	},
	//{
	//	"ModifySmContexts",
	//	strings.ToUpper("Post"),
	//	"/sm-contexts/:smfId/modify",
	//	ModifySmContexts,
	//},
	{
		"SMContextStatusNotify",
		strings.ToUpper("Post"),
		"/sm-contexts/nsmf_comm/v1/smstatusnotify",
		SMContextStatusNotify,
	},
}
