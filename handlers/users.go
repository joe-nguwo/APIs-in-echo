package handlers
import(
	"github.com/labstack/echo/v4"

)

func User(c echo.Context)error{
	return c.String(200,"ok")
}