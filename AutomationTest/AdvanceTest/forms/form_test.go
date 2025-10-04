package forms

import (
	"math"
	"testing"
)

func TestArea(t *testing.T) {
	t.Run("Rectangle", func(t *testing.T) {
		r := Rectangle{10, 5}
		got := r.area()
		want := 50.0

		if got != want {
			t.Errorf("got %.2f want %.2f", got, want)
		}
	})

	t.Run("Circle", func(t *testing.T) {
		c := Circle{3}
		got := c.area()
		want := 28.27

		if math.Round(got*100)/100 != want {
			t.Errorf("got %.2f want %.2f", got, want)
		}

	})
}
