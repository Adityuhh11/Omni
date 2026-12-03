package scripts

import "testing"

func TestADictationGoesToTheScriptWhosePhraseBeginsIt(t *testing.T) {
	list := []Script{
		{Name: "clean.py", Title: "Clean up", Dictation: Always},
		{Name: "todo.py", Title: "Todo", Dictation: "todo"},
		{Name: "todo-work.py", Title: "Work todo", Dictation: "todo work"},
		{Name: "plain.py", Title: "Plain"},
	}
	for _, tc := range []struct{ said, script, input string }{
		{"Todo, buy milk.", "todo.py", "buy milk."},
		{"todo work - send the deck", "todo-work.py", "send the deck"},
		{"Todo work.", "todo-work.py", ""},
		{"Todos are fun", "clean.py", "Todos are fun"},
		{"  hello there ", "clean.py", "hello there"},
	} {
		s, input, ok := ForDictation(list, tc.said)
		if !ok || s.Name != tc.script || input != tc.input {
			t.Errorf("%q went to %q with %q (%v); want %q with %q", tc.said, s.Name, input, ok, tc.script, tc.input)
		}
	}
	if _, _, ok := ForDictation(list[1:], "hello"); ok {
		t.Error("a dictation no phrase claims went to a script, with no script marked always")
	}
}

func TestTheDictationLineIsRead(t *testing.T) {
	s, ok := parse("todo.ps1", []byte("# @omni.title Todo\n# @omni.dictation  Todo  \n"))
	if !ok || s.Dictation != "Todo" {
		t.Fatalf("%+v", s)
	}
}
