package locale

import "testing"

func TestParseRejectsADuplicateKeyAndABlankBundle(t *testing.T) {
	for name, data := range map[string]string{
		"duplicate key": "a: x\na: y\n",
		"not a mapping": "- a\n- b\n",
		"empty bundle":  "",
	} {
		t.Run(name, func(t *testing.T) {
			messages, err := parse([]byte(data))
			if err == nil {
				t.Fatalf("parse = %v, want an error", messages)
			}
		})
	}
}

func TestParseReadsAFlatBundle(t *testing.T) {
	messages, err := parse([]byte("a: x\nb: \"y {z}\"\n"))
	if err != nil || messages["a"] != "x" || messages["b"] != "y {z}" {
		t.Fatalf("parse = %v, %v; want the two messages", messages, err)
	}
}
