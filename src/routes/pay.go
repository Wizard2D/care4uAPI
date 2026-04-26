package routes
// incomplete
import (
	"github.com/gin-gonic/gin"
)

func RegisterPayRoutes(r *gin.Engine) {
	r.POST("api/v1/checkout", createCheckout)
}

func createCheckout(c *gin.Context) {

}
