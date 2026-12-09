package models

import "testing"

func TestPtr(t *testing.T) {
	s := "hello"
	p := Ptr(s)
	if p == nil {
		t.Fatal("Ptr should not return nil")
	}
	if *p != s {
		t.Errorf("Ptr value = %s, want %s", *p, s)
	}
}

func TestPtr_Int(t *testing.T) {
	n := 42
	p := Ptr(n)
	if *p != 42 {
		t.Errorf("Ptr value = %d, want 42", *p)
	}
}

func TestDeref_NonNil(t *testing.T) {
	s := "hello"
	result := Deref(&s)
	if result != "hello" {
		t.Errorf("Deref = %s, want hello", result)
	}
}

func TestDeref_Nil(t *testing.T) {
	var p *string
	result := Deref(p)
	if result != "" {
		t.Errorf("Deref(nil) = %q, want empty string", result)
	}
}

func TestDeref_NilInt(t *testing.T) {
	var p *int
	result := Deref(p)
	if result != 0 {
		t.Errorf("Deref(nil int) = %d, want 0", result)
	}
}

func TestDeref_NilBool(t *testing.T) {
	var p *bool
	result := Deref(p)
	if result != false {
		t.Errorf("Deref(nil bool) = %v, want false", result)
	}
}

func TestDecimalKeepsScaleInPlainNotation(t *testing.T) {
	for input, want := range map[Decimal]string{"1.2300e1": "12.300", "0.001E2": "0.1", "1e-3": "0.001", "-0.00": "0.00", "-0.000e2": "0.0", "-3.10E2": "-310", "90.00": "90.00"} {
		got, err := input.MarshalJSON()
		if err != nil || string(got) != want {
			t.Errorf("%s became %s, expected %s (%v)", input, got, want, err)
		}
	}
}
