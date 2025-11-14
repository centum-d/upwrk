package request

type Credentials struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type (
	CreateFeed struct {
		Name string `json:"name" validate:"required"`
		Path string `json:"path" validate:"required"`
	}

	UpdateFeed struct {
		Name string `json:"name" validate:"required"`
		Path string `json:"path" validate:"required"`
	}
)

type (
	CreatFilter struct {
		Name         string `json:"name" validate:"required"`
		AndTerms     string `json:"and_terms" validate:"required"`
		OrTerms      string `json:"or_terms" validate:"required"`
		ExcludeTerms string `json:"exclude_terms" validate:"required"`
	}

	UpdateFilter struct {
		Name         string `json:"name" validate:"required"`
		AndTerms     string `json:"and_terms" validate:"required"`
		OrTerms      string `json:"or_terms" validate:"required"`
		ExcludeTerms string `json:"exclude_terms" validate:"required"`
	}
)
