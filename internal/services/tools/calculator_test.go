package tools

import (
	"testing"

	constants "01-basic-api-calling/contants"
)

func TestEvaluate(t *testing.T) {
	tests := []struct {
		expression string
		want       float64
		wantErr    bool
	}{
		{expression: "2+2", want: 4},
		{expression: "2*(3+4)", want: 14},
		{expression: "(2+3)*4", want: 20},
		{expression: "10/4", want: 2.5},
		{expression: "-3+5", want: 2},
		{expression: "1.5*2", want: 3},
		{expression: "  8 - 3 ", want: 5},
		{expression: "2+", wantErr: true},
		{expression: "", wantErr: true},
		{expression: "1/0", wantErr: true},
		{expression: "abc", wantErr: true},
		{expression: "(2+3", wantErr: true},
	}

	for _, test := range tests {
		got, err := evaluate(test.expression)
		if test.wantErr {
			if err == nil {
				t.Fatalf("evaluate(%q) expected an error", test.expression)
			}
			continue
		}
		if err != nil {
			t.Fatalf("evaluate(%q) returned %v", test.expression, err)
		}
		if got != test.want {
			t.Fatalf("evaluate(%q) = %v, want %v", test.expression, got, test.want)
		}
	}
}

func TestRunCalculator(t *testing.T) {
	got := runCalculator(`{"expression":"(2+3)*4"}`)
	if got != "20" {
		t.Fatalf("runCalculator returned %q", got)
	}

	got = run("other", `{"expression":"1+1"}`)
	if got != constants.CalculatorUnknownToolMessage {
		t.Fatalf("run returned %q", got)
	}
}
