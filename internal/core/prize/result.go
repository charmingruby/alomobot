package prize

type Placement string

const (
	FirstPlace  Placement = "1st"
	SecondPlace Placement = "2nd"
	ThirdPlace  Placement = "3rd"
)

func (p Placement) String() string {
	return string(p)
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
