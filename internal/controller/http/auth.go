package http

import (
	"github.com/ggicci/httpin"
	"github.com/go-playground/validator/v10"
	"net/http"
	"upwrk/internal/auth"
	"upwrk/internal/controller/input"
	"upwrk/internal/utils"
	"upwrk/pkg/logger"

	"github.com/go-chi/chi"
)

type authHandler struct {
	l  logger.Interface
	as auth.AuthService
}

func NewAuthHandler(r chi.Router, l logger.Interface, as auth.AuthService) {
	h := &authHandler{l, as}

	r.Group(func(r chi.Router) {
		r.With(httpin.NewInput(input.Credentials{})).Post("/login", h.Login)
		r.With(httpin.NewInput(input.Credentials{})).Post("/register", h.Register)
	})
}

func (a *authHandler) Login(w http.ResponseWriter, r *http.Request) {
	in := r.Context().Value(httpin.Input).(*input.Credentials)

	v := validator.New()
	err := v.Struct(in)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	accessToken, refreshToken, err := a.as.Login(r.Context(), in.Payload.Username, in.Payload.Password)
	if err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, map[string]string{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}

func (a *authHandler) Register(w http.ResponseWriter, r *http.Request) {
	in := r.Context().Value(httpin.Input).(*input.Credentials)

	v := validator.New()
	err := v.Struct(in)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	err = a.as.Register(r.Context(), in.Payload.Username, in.Payload.Password)
	if err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	//token, err := a.as.Login(r.Context(), in.Payload.Username, in.Payload.Password)
	//if err != nil {
	//	utils.RespondWithError(w, http.StatusBadRequest, err.Error())
	//	return
	//}

	utils.RespondWithJSON(w, http.StatusCreated, nil)
}
