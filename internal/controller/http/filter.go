package http

import (
	"fmt"
	"net/http"
	"time"
	"upwrk/internal/controller/input"
	js "upwrk/internal/job/service"
	"upwrk/internal/utils"
	"upwrk/pkg/logger"

	"github.com/ggicci/httpin"
	"github.com/go-chi/chi"
	"github.com/go-chi/jwtauth/v5"
	"github.com/go-playground/validator/v10"
	"github.com/gorilla/feeds"

	fre "upwrk/internal/filter/entity"

	fds "upwrk/internal/feed/service"
	frs "upwrk/internal/filter/service"
)

type filterHandler struct {
	l   logger.Interface
	fds *fds.FeedService
	frs *frs.FilterService
	js  *js.JobService
}

func NewFilterHandler(
	r chi.Router,
	l logger.Interface,
	fds *fds.FeedService,
	frs *frs.FilterService,
	js *js.JobService,
) {

	h := &filterHandler{l, fds, frs, js}

	r.Route("/feeds/{fdid}/filters", func(r chi.Router) {
		r.With(httpin.NewInput(input.FilterCreate{})).Post("/", h.Create)
		r.With(httpin.NewInput(input.FilterList{})).Get("/", h.List)
		r.With(httpin.NewInput(input.FilterRead{})).Get("/{frid}", h.Read)
		r.With(httpin.NewInput(input.FilterRead{})).Get("/{frid}/jobs", h.Jobs)
		r.With(httpin.NewInput(input.FilterUpdate{})).Put("/{frid}", h.Update)
		r.With(httpin.NewInput(input.FilterDelete{})).Delete("/{frid}", h.Delete)
	})
}

func (h *filterHandler) Create(w http.ResponseWriter, r *http.Request) {
	_, claims, _ := jwtauth.FromContext(r.Context())

	in := r.Context().Value(httpin.Input).(*input.FilterCreate)

	v := validator.New()
	err := v.Struct(in)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	fd, err := h.fds.GetByID(r.Context(), in.FeedID)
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

	var fr fre.Filter
	fr.Name = in.Payload.Name
	fr.AndTerms = in.Payload.AndTerms
	fr.OrTerms = in.Payload.OrTerms
	fr.ExcludeTerms = in.Payload.ExcludeTerms
	fr.FeedID = in.FeedID

	err = h.frs.Create(r.Context(), &fr)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, fr)
}

func (h *filterHandler) Update(w http.ResponseWriter, r *http.Request) {
	_, claims, _ := jwtauth.FromContext(r.Context())

	in := r.Context().Value(httpin.Input).(*input.FilterUpdate)

	v := validator.New()
	err := v.Struct(in)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	fd, err := h.fds.GetByID(r.Context(), in.FeedID)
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

	fr, err := h.frs.GetByID(r.Context(), in.FilterID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	fr.Name = in.Payload.Name
	fr.AndTerms = in.Payload.AndTerms
	fr.OrTerms = in.Payload.OrTerms
	fr.ExcludeTerms = in.Payload.ExcludeTerms

	err = h.frs.Update(r.Context(), fr)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, fr)
}

func (h *filterHandler) List(w http.ResponseWriter, r *http.Request) {
	_, claims, _ := jwtauth.FromContext(r.Context())

	in := r.Context().Value(httpin.Input).(*input.FilterList)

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

	filters, err := h.frs.ListByFeedID(r.Context(), in.FeedID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, filters)
}

func (h *filterHandler) Read(w http.ResponseWriter, r *http.Request) {
	_, claims, _ := jwtauth.FromContext(r.Context())

	in := r.Context().Value(httpin.Input).(*input.FilterRead)

	v := validator.New()
	err := v.Struct(in)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	fd, err := h.fds.GetByID(r.Context(), in.FeedID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if fd.UserID != claims["uid"] {
		utils.RespondWithError(w, http.StatusForbidden, http.StatusText(http.StatusForbidden))
		return
	}

	fr, err := h.frs.GetByID(r.Context(), in.FilterID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, fr)
}

func (h *filterHandler) Jobs(w http.ResponseWriter, r *http.Request) {
	_, claims, _ := jwtauth.FromContext(r.Context())

	in := r.Context().Value(httpin.Input).(*input.FilterRead)

	v := validator.New()
	err := v.Struct(in)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	fd, err := h.fds.GetByID(r.Context(), in.FeedID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if fd.UserID != claims["uid"] {
		utils.RespondWithError(w, http.StatusForbidden, http.StatusText(http.StatusForbidden))
		return
	}

	fr, err := h.frs.GetByID(r.Context(), in.FilterID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	jobs, err := h.js.ListByFilter(r.Context(), *fr)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, jobs)
}

func (h *filterHandler) RSS(w http.ResponseWriter, r *http.Request) {
	_, claims, _ := jwtauth.FromContext(r.Context())

	in := r.Context().Value(httpin.Input).(*input.FilterRead)

	v := validator.New()
	err := v.Struct(in)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	fd, err := h.fds.GetByID(r.Context(), in.FeedID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if fd.UserID != claims["uid"] {
		utils.RespondWithError(w, http.StatusForbidden, http.StatusText(http.StatusForbidden))
		return
	}

	fr, err := h.frs.GetByID(r.Context(), in.FilterID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	jobs, err := h.js.ListByFilter(r.Context(), *fr)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	now := time.Now()
	feed := &feeds.Feed{
		Title:       "Upwrk",
		Link:        &feeds.Link{Href: "https://upwrk.com"},
		Description: "Upwork advanced search",
		Author:      &feeds.Author{Name: "John Doe", Email: "example@upwrk.com"},
		Created:     now,
	}

	var feedItems []*feeds.Item

	layout := "2006-01-02 15:04:05"

	for _, j := range jobs {
		t, err := time.Parse(layout, j.Published)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		feedItems = append(feedItems, &feeds.Item{
			Title:       j.Title,
			Link:        &feeds.Link{Href: j.Link},
			Description: j.Description,
			Created:     t,
		})
	}

	rss, err := feed.ToRss()
	if err != nil {
		h.l.Fatal(err)
	}

	utils.RespondWithJSON(w, http.StatusOK, rss)
}

func (h *filterHandler) Delete(w http.ResponseWriter, r *http.Request) {
	_, claims, _ := jwtauth.FromContext(r.Context())

	in := r.Context().Value(httpin.Input).(*input.FilterDelete)

	v := validator.New()
	err := v.Struct(in)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	fd, err := h.fds.GetByID(r.Context(), in.FeedID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if fd.UserID != claims["uid"] {
		utils.RespondWithError(w, http.StatusForbidden, http.StatusText(http.StatusForbidden))
		return
	}

	err = h.frs.Delete(r.Context(), in.FilterID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, nil)
}
