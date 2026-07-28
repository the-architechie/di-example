package adaptors

import (
	"fmt"
	"github.com/the-architechie/di-example/service"
	nethttp "net/http"
)

type Handler struct {
	userService *service.UserService
}

func New(s *service.UserService) *Handler {
	return &Handler{userService: s}
}

func (h *Handler) ServeHTTP(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, err := h.userService.GetUser(1)
	if err != nil {
		nethttp.Error(w, err.Error(), 500)
		return
	}

	fmt.Fprintln(w, user.Name)
}
