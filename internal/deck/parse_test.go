package deck

import "testing"

func TestParseFrontmatter(t *testing.T) {
	src := []byte(`---
name: Test Deck
tags: [a, b]
---

# Q: what is 2+2?
4
`)
	d, err := Parse("x.md", src)
	if err != nil {
		t.Fatal(err)
	}
	if d.Name != "Test Deck" {
		t.Errorf("name: %q", d.Name)
	}
	if len(d.Tags) != 2 || d.Tags[0] != "a" {
		t.Errorf("tags: %v", d.Tags)
	}
	if len(d.Cards) != 1 {
		t.Fatalf("cards: %d", len(d.Cards))
	}
	if d.Cards[0].Front != "what is 2+2?" {
		t.Errorf("front: %q", d.Cards[0].Front)
	}
	if d.Cards[0].Back != "4" {
		t.Errorf("back: %q", d.Cards[0].Back)
	}
	if d.Cards[0].Kind != KindRecall {
		t.Errorf("kind: %v", d.Cards[0].Kind)
	}
}

func TestParseNoFrontmatter(t *testing.T) {
	src := []byte(`# first
back1
---
# second
back2
`)
	d, err := Parse("foo.md", src)
	if err != nil {
		t.Fatal(err)
	}
	if d.Name != "foo" {
		t.Errorf("name: %q", d.Name)
	}
	if len(d.Cards) != 2 {
		t.Fatalf("cards: %d", len(d.Cards))
	}
}

func TestParseMCQ(t *testing.T) {
	src := []byte(`# Which is prime?
- [ ] 4
- [x] 7
- [ ] 9
> 7 is prime; 4=2x2, 9=3x3.
`)
	d, err := Parse("", src)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Cards) != 1 || d.Cards[0].Kind != KindMCQ {
		t.Fatalf("expected one MCQ, got %+v", d.Cards)
	}
	c := d.Cards[0]
	if len(c.Choices) != 3 {
		t.Fatalf("choices: %d", len(c.Choices))
	}
	if !c.Choices[1].Correct || c.Choices[0].Correct {
		t.Errorf("correctness wrong: %+v", c.Choices)
	}
	if c.Explain == "" {
		t.Errorf("explain should be populated")
	}
}

func TestHashStable(t *testing.T) {
	a := hashFront("What is 2+2?")
	b := hashFront("what  is   2+2?")
	if a != b {
		t.Errorf("hash should be whitespace/case insensitive: %s vs %s", a, b)
	}
}

func TestRenderAppendEmpty(t *testing.T) {
	out := RenderAppend(nil, "q", "a")
	want := "# q\na\n"
	if string(out) != want {
		t.Errorf("got %q want %q", out, want)
	}
}

func TestRenderAppendExisting(t *testing.T) {
	out := RenderAppend([]byte("# first\nback\n"), "second", "back2")
	want := "# first\nback\n\n---\n\n# second\nback2\n"
	if string(out) != want {
		t.Errorf("got %q want %q", out, want)
	}
}
