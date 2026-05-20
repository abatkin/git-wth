package ui

import "testing"

func TestColorizeDisabledReturnsOriginalString(t *testing.T) {
	input := "plain text"
	if got := (ColorManager{}).Colorize("31", input); got != input {
		t.Fatalf("Colorize disabled = %q, want original %q", got, input)
	}
}

func TestColorizeEnabledWrapsString(t *testing.T) {
	got := (ColorManager{Enabled: true}).Colorize("31", "danger")
	want := "\033[31mdanger\033[0m"
	if got != want {
		t.Fatalf("Colorize enabled = %q, want %q", got, want)
	}
}

func TestNamedColorWrappers(t *testing.T) {
	cm := ColorManager{Enabled: true}
	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "Red", got: cm.Red("x"), want: "\033[31mx\033[0m"},
		{name: "Green", got: cm.Green("x"), want: "\033[32mx\033[0m"},
		{name: "Yellow", got: cm.Yellow("x"), want: "\033[33mx\033[0m"},
		{name: "Cyan", got: cm.Cyan("x"), want: "\033[36mx\033[0m"},
		{name: "Grey", got: cm.Grey("x"), want: "\033[1;30mx\033[0m"},
		{name: "Purple", got: cm.Purple("x"), want: "\033[35mx\033[0m"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("%s = %q, want %q", tt.name, tt.got, tt.want)
			}
		})
	}
}
