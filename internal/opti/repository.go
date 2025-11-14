package opti

type (
	OptiRepo interface {
		Vacuum() error
	}
)
