package geometry

import "testing"

func TestPoint_Distance(t *testing.T) {
	p := Point{1, 2}
	q := Point{4, 6}
	if r := Distance(p, q); r != 5.0 {
		t.Errorf("got %f, want %f", r, 5.0)
	}
	if r := p.Distance(q); r != 5.0 {
		t.Errorf("got %f, want %f", r, 5.0)
	}
}

func TestPath_Distance(t *testing.T) {
	perim := Path{{1, 1}, {5, 1}, {5, 4}, {1, 1}}
	if r := perim.Distance(); r != 12.0 {
		t.Errorf("got %f, want %f", r, 12.0)
	}
}
