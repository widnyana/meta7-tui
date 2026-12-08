package implfile

import "testing"

func TestSummarizePicksHeaderFields(t *testing.T) {
	text := "# Identity\n\nCURRENT_NAME    : foras\nPROJECT_REPO    : /x\nIMPL_TYPE       : code\nSOURCE          : \"do the thing\"\nIMPL_TYPE : dup\n"
	s := Summarize(text)
	if s.Get("CURRENT_NAME") != "foras" || s.Get("IMPL_TYPE") != "code" || s.Get("SOURCE") != "do the thing" {
		t.Fatalf("fields = %+v", s.Fields)
	}
	if s.Get("PROJECT_REPO") != "" {
		t.Fatalf("unwanted field kept")
	}
	if len(s.Fields) != 3 {
		t.Fatalf("fields = %+v", s.Fields)
	}
}

func TestSummarizeIgnoresLateFields(t *testing.T) {
	text := ""
	for i := 0; i < scanLimit; i++ {
		text += "prose\n"
	}
	text += "MODE : impl\n"
	if got := Summarize(text); len(got.Fields) != 0 {
		t.Fatalf("fields = %+v", got.Fields)
	}
}

func TestSummarizeEmpty(t *testing.T) {
	if got := Summarize(""); len(got.Fields) != 0 || got.Get("MODE") != "" {
		t.Fatalf("got = %+v", got)
	}
}
