package calc

type Operation interface {
	Name() string
	Arity() int
	Apply(args []float64) (float64, error)
}
