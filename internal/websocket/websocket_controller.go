package websocket

import (
	"io"
	"net/http"
	"time"

	"github.com/Akkadius/spire/internal/http/routes"
	"github.com/labstack/echo/v4"
	"golang.org/x/net/websocket"
)

type Controller struct {
	manager *ClientManager
}

func NewController(manager *ClientManager) *Controller {
	return &Controller{manager: manager}
}

func (a *Controller) Routes() []*routes.Route {
	return []*routes.Route{
		routes.RegisterRoute(http.MethodGet, "websocket", a.websocketHandler, nil),
	}
}

func (a *Controller) websocketHandler(c echo.Context) error {
	websocket.Handler(a.serveNotifications).ServeHTTP(c.Response(), c.Request())
	return nil
}

func (a *Controller) serveNotifications(ws *websocket.Conn) {
	messages := a.manager.subscribe()
	defer a.manager.unsubscribe(messages)

	// Observe peer closure even when the launcher is idle. Clients only receive notifications.
	go func() {
		_, _ = io.Copy(io.Discard, ws)
		a.manager.unsubscribe(messages)
	}()

	for message := range messages {
		if err := ws.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
			return
		}
		if err := websocket.Message.Send(ws, message); err != nil {
			return
		}
	}
}
