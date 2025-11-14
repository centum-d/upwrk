package http

import (
	"github.com/ggicci/httpin"
	"github.com/go-chi/chi"
	"github.com/go-chi/jwtauth/v5"
	"github.com/go-playground/validator/v10"
	"net/http"
	"upwrk/internal/controller/input"
	"upwrk/internal/utils"
	"upwrk/pkg/logger"

	uService "upwrk/internal/user/service"
)

type userHandler struct {
	l  logger.Interface
	us *uService.UserService
}

func NewUserHandler(
	r chi.Router,
	l logger.Interface,
	us *uService.UserService,
) {

	h := &userHandler{l, us}

	r.Route("/users/", func(r chi.Router) {
		r.Get("/me", h.Me)
		r.With(httpin.NewInput(input.UserRead{})).Get("/{uid}", h.Read)
	})
}

func (h *userHandler) Me(w http.ResponseWriter, r *http.Request) {
	_, claims, _ := jwtauth.FromContext(r.Context())

	u, err := h.us.GetByID(r.Context(), claims["uid"].(string))
	if u == nil {
		utils.RespondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, u)
}

func (h *userHandler) Read(w http.ResponseWriter, r *http.Request) {
	in := r.Context().Value(httpin.Input).(*input.UserRead)

	v := validator.New()
	err := v.Struct(in)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	u, err := h.us.GetByID(r.Context(), in.UserID)
	if u == nil {
		utils.RespondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, u)
}
