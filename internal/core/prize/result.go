package prize

type Placement int

const (
	FirstPlace Placement = iota + 1
	SecondPlace
	ThirdPlace
)

func (p Placement) String() string {
	switch p {
	case FirstPlace:
		return "first"
	case SecondPlace:
		return "second"
	case ThirdPlace:
		return "third"
	default:
		return ""
	}
}

type ChoiceOptions struct {
	Name    string
	Entries []string
}

type Result struct {
	Player     string
	Placement  Placement
	Guaranteed []Award
	Spins      []Award
	Choices    []ChoiceOptions
}
