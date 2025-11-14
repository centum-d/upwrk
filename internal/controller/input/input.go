package input

type Credentials struct {
	Payload struct {
		Username string `json:"username" validate:"required"`
		Password string `json:"password" validate:"required"`
	} `in:"body=json"`
}

type (
	UserRead struct {
		UserID string `in:"path=uid" validate:"required,uuid4"`
	}
)

type (
	FeedCreate struct {
		Payload struct {
			Name string `json:"name" validate:"required"`
			Path string `json:"path"`
		} `in:"body=json"`
	}

	FeedRead struct {
		FeedID string `in:"path=fdid" validate:"required,uuid4"`
	}

	FeedUpdate struct {
		FeedID  string `in:"path=fdid" validate:"required,uuid4"`
		Payload struct {
			Name string `json:"name" validate:"required"`
			Path string `json:"path"`
		} `in:"body=json"`
	}

	FeedDelete struct {
		FeedID string `in:"path=fdid" validate:"required,uuid4"`
	}
)

type (
	JobList struct {
		FeedID string `in:"path=fdid" validate:"required,uuid4"`
	}

	JobRead struct {
		FeedID string `in:"path=fdid" validate:"required"`
		JobID  string `in:"path=jid" validate:"required"`
	}

	JobUpdate struct {
		FeedID  string `in:"path=fdid" validate:"required"`
		JobID   string `in:"path=jid" validate:"required"`
		Payload struct {
			GUID        string `json:"guid"`
			Title       string `json:"title"`
			Link        string `json:"link"`
			Description string `json:"description"`
			Published   string `json:"published"`
			Read        string `json:"read"`
			Start       string `json:"start"`
		} `in:"body=json"`
	}
)

type (
	FilterCreate struct {
		FeedID  string `in:"path=fdid" validate:"required,uuid4"`
		Payload struct {
			Name         string `json:"name" validate:"required"`
			AndTerms     string `json:"and_terms"`
			OrTerms      string `json:"or_terms"`
			ExcludeTerms string `json:"exclude_terms"`
		} `in:"body=json"`
	}

	FilterList struct {
		FeedID string `in:"path=fdid" validate:"required,uuid4"`
	}

	FilterRead struct {
		FeedID   string `in:"path=fdid" validate:"required,uuid4"`
		FilterID string `in:"path=frid" validate:"required,uuid4"`
	}

	FilterUpdate struct {
		FeedID   string `in:"path=fdid" validate:"required,uuid4"`
		FilterID string `in:"path=frid" validate:"required,uuid4"`
		Payload  struct {
			Name         string `json:"name" validate:"required"`
			AndTerms     string `json:"and_terms"`
			OrTerms      string `json:"or_terms"`
			ExcludeTerms string `json:"exclude_terms"`
		} `in:"body=json"`
	}

	FilterDelete struct {
		FeedID   string `in:"path=fdid" validate:"required,uuid4"`
		FilterID string `in:"path=frid" validate:"required,uuid4"`
	}
)

type (
	RssRead struct {
		FilterID string `in:"path=frid" validate:"required,uuid4"`
	}
)
