package naming

import "testing"

func TestCleanName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "plain title unchanged", input: "Dune", want: "Dune"},
		{name: "colon and space becomes dash", input: "Mission: Impossible", want: "Mission - Impossible"},
		{name: "colon with no space", input: "10:30", want: "10-30"},
		{name: "slash replaced", input: "AC/DC: Let There Be Rock", want: "AC+DC - Let There Be Rock"},
		{name: "backslash replaced", input: `Back\Slash`, want: "Back+Slash"},
		{name: "forbidden characters removed", input: `Who? "Me" <You> *|*`, want: "Who Me You"},
		{name: "trailing dots removed", input: "What If...?", want: "What If"},
		{name: "outer spaces trimmed", input: "  Dune  ", want: "Dune"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := CleanName(test.input)
			if got != test.want {
				t.Errorf("CleanName(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}
