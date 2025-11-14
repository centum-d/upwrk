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
	"github.com/go-playground/validator/v10"
	"github.com/gorilla/feeds"

	frs "upwrk/internal/filter/service"
)

type rssHandler struct {
	l   logger.Interface
	frs *frs.FilterService
	js  *js.JobService
}

func NewRssHandler(
	r chi.Router,
	l logger.Interface,
	frs *frs.FilterService,
	js *js.JobService,
) {

	h := &rssHandler{l, frs, js}

	r.Route("/rss", func(r chi.Router) {
		r.With(httpin.NewInput(input.RssRead{})).Get("/{frid}", h.RSS)
	})
}

func (h *rssHandler) RSS(w http.ResponseWriter, r *http.Request) {
	in := r.Context().Value(httpin.Input).(*input.RssRead)

	v := validator.New()
	err := v.Struct(in)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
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

	layout := "Mon, 02 Jan 2006 15:04:05 -0700"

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

	feed.Items = feedItems

	rss, err := feed.ToRss()
	if err != nil {
		h.l.Fatal(err)
	}

	utils.RespondWithXML(w, http.StatusOK, rss)
}
