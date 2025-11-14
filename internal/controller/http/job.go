package http

import (
	"github.com/ggicci/httpin"
	"github.com/go-chi/chi"
	"github.com/go-chi/jwtauth/v5"
	"github.com/go-playground/validator/v10"
	"net/http"
	"strconv"
	"upwrk/internal/controller/input"
	fds "upwrk/internal/feed/service"
	js "upwrk/internal/job/service"
	"upwrk/internal/utils"
	"upwrk/pkg/logger"
)

type jobHandler struct {
	l  logger.Interface
	fs *fds.FeedService
	js *js.JobService
}

func NewJobHandler(
	r chi.Router,
	l logger.Interface,
	fs *fds.FeedService,
	js *js.JobService,
) {

	h := &jobHandler{l, fs, js}

	r.Route("/feeds/{fdid}/jobs", func(r chi.Router) {
		r.With(httpin.NewInput(input.JobList{})).Get("/", h.List)
		r.With(httpin.NewInput(input.JobRead{})).Get("/{jid}", h.Read)
		r.With(httpin.NewInput(input.JobUpdate{})).Put("/{jid}", h.Update)
	})
}

func (h *jobHandler) List(w http.ResponseWriter, r *http.Request) {
	_, claims, _ := jwtauth.FromContext(r.Context())

	in := r.Context().Value(httpin.Input).(*input.JobList)

	v := validator.New()
	err := v.Struct(in)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	ws, err := h.fs.GetByID(r.Context(), in.FeedID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if ws.UserID != claims["uid"] {
		utils.RespondWithError(w, http.StatusForbidden, http.StatusText(http.StatusForbidden))
		return
	}

	jobs, err := h.js.ListByFeedID(r.Context(), in.FeedID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, jobs)
}

func (h *jobHandler) Read(w http.ResponseWriter, r *http.Request) {
	_, claims, _ := jwtauth.FromContext(r.Context())

	in := r.Context().Value(httpin.Input).(*input.JobRead)

	v := validator.New()
	err := v.Struct(in)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	ws, err := h.fs.GetByID(r.Context(), in.FeedID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if ws.UserID != claims["uid"] {
		utils.RespondWithError(w, http.StatusForbidden, http.StatusText(http.StatusForbidden))
		return
	}

	j, err := h.js.GetByID(r.Context(), in.JobID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, j)
}

func (h *jobHandler) Update(w http.ResponseWriter, r *http.Request) {
	_, claims, _ := jwtauth.FromContext(r.Context())

	in := r.Context().Value(httpin.Input).(*input.JobUpdate)

	v := validator.New()
	err := v.Struct(in)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	fd, err := h.fs.GetByID(r.Context(), in.FeedID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if fd == nil {
		utils.RespondWithError(w, http.StatusBadRequest, http.StatusText(http.StatusBadRequest))
		return
	}

	if fd.UserID != claims["uid"] {
		utils.RespondWithError(w, http.StatusForbidden, http.StatusText(http.StatusForbidden))
		return
	}

	j, err := h.js.GetByID(r.Context(), in.JobID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if in.Payload.GUID != "" {
		j.GUID = in.Payload.GUID
	}
	if in.Payload.Title != "" {
		j.Title = in.Payload.Title
	}
	if in.Payload.Link != "" {
		j.Link = in.Payload.Link
	}
	if in.Payload.Description != "" {
		j.Description = in.Payload.Description
	}
	if in.Payload.Published != "" {
		j.Published = in.Payload.Published
	}
	if in.Payload.Read != "" {
		j.Read, _ = strconv.ParseBool(in.Payload.Read)
	}
	if in.Payload.Start != "" {
		j.Start, _ = strconv.ParseBool(in.Payload.Start)
	}

	err = h.js.Update(r.Context(), j)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, j)
}
