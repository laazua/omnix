package store

import "testing"

func FuzzValidateDiagnosisSymptom(f *testing.F) {
	f.Add("pod crash")
	f.Add("")
	f.Add(string(make([]rune, 3000)))
	f.Fuzz(func(t *testing.T, s string) {
		_ = ValidateDiagnosisSymptom(s)
	})
}
