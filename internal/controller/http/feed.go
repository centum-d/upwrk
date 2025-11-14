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

	fde "upwrk/internal/feed/entity"
	fds "upwrk/internal/feed/service"
)

type feedHandler struct {
	l   logger.Interface
	fds *fds.FeedService
}

func NewFeedHandler(
	r chi.Router,
	l logger.Interface,
	fds *fds.FeedService,
) {
	h := &feedHandler{l, fds}

	r.Route("/feeds", func(r chi.Router) {
		r.Get("/", h.List)
		r.With(httpin.NewInput(input.FeedCreate{})).Post("/", h.Create)
		r.With(httpin.NewInput(input.FeedRead{})).Get("/{fdid}", h.Read)
		r.With(httpin.NewInput(input.FeedUpdate{})).Put("/{fdid}", h.Update)
		r.With(httpin.NewInput(input.FeedDelete{})).Delete("/{fdid}", h.Delete)
	})
}

func (h *feedHandler) List(w http.ResponseWriter, r *http.Request) {
	_, claims, _ := jwtauth.FromContext(r.Context())

	fs, err := h.fds.ListByUserID(r.Context(), claims["uid"].(string))
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, fs)
}

func (h *feedHandler) Read(w http.ResponseWriter, r *http.Request) {
	_, claims, _ := jwtauth.FromContext(r.Context())

	in := r.Context().Value(httpin.Input).(*input.FeedRead)

	v := validator.New()
	err := v.Struct(in)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	f, err := h.fds.GetByID(r.Context(), in.FeedID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if f.UserID != claims["uid"] {
		utils.RespondWithError(w, http.StatusForbidden, http.StatusText(http.StatusForbidden))
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, f)
}

func (h *feedHandler) Create(w http.ResponseWriter, r *http.Request) {
	_, claims, _ := jwtauth.FromContext(r.Context())

	in := r.Context().Value(httpin.Input).(*input.FeedCreate)

	v := validator.New()
	err := v.Struct(in)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var f fde.Feed
	f.Name = in.Payload.Name
	f.Path = in.Payload.Path
	f.UserID = claims["uid"].(string)

	err = h.fds.Create(r.Context(), &f)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, f)
}

func (h *feedHandler) Update(w http.ResponseWriter, r *http.Request) {
	_, claims, _ := jwtauth.FromContext(r.Context())

	in := r.Context().Value(httpin.Input).(*input.FeedUpdate)

	v := validator.New()
	err := v.Struct(in)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	f, err := h.fds.GetByID(r.Context(), in.FeedID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if f == nil {
		utils.RespondWithError(w, http.StatusBadRequest, http.StatusText(http.StatusBadRequest))
		return
	}

	if f.UserID != claims["uid"] {
		utils.RespondWithError(w, http.StatusForbidden, http.StatusText(http.StatusForbidden))
		return
	}

	f.Name = in.Payload.Name
	f.Path = in.Payload.Path

	err = h.fds.Update(r.Context(), f)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, f)
}

func (h *feedHandler) Delete(w http.ResponseWriter, r *http.Request) {
	_, claims, _ := jwtauth.FromContext(r.Context())

	in := r.Context().Value(httpin.Input).(*input.FeedDelete)

	v := validator.New()
	err := v.Struct(in)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	f, err := h.fds.GetByID(r.Context(), in.FeedID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if f.UserID != claims["uid"] {
		utils.RespondWithError(w, http.StatusForbidden, http.StatusText(http.StatusForbidden))
		return
	}

	err = h.fds.Delete(r.Context(), in.FeedID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, nil)
}
