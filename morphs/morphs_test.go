package morphs_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-gl/mathgl/mgl32"

	"github.com/trogonengine/animation"
	"github.com/trogonengine/animation/morphs"
	"github.com/trogonengine/core/contracts/gfx"
)

func TestLink(t *testing.T) {
	r := &anim.Rig{Morphs: []anim.Morph{{Joint: 1, Name: "smile", Weight: .25}, {Joint: 1, Name: "blink"}, {Joint: 2, Name: "smile", Weight: 5}}}
	w, err := morphs.New(r, 1)
	if err != nil {
		t.Fatal(err)
	}
	if w.Len() != 2 || w.At(w.Index("smile")) != .25 || w.At(w.Index("blink")) != 0 {
		t.Errorf("the component is not at rest: %v", w.W0)
	}
	// Another order, and a target the rig does not know.
	if w, err = gfx.NewMorphWeights("jaw", "blink", "smile"); err != nil {
		t.Fatal(err)
	}
	w.Set("jaw", .9)
	morphs.NewLink(r, 1, &w).Write(&w, []float32{.1, .2, .3})
	if want := (mgl32.Vec4{.9, .2, .1}); w.W0 != want {
		t.Errorf("weights %v, want %v", w.W0, want)
	}
	for i := range gfx.MaxMorphWeights {
		r.Morphs = append(r.Morphs, anim.Morph{Joint: 1, Name: fmt.Sprint(i)})
	}
	if _, err := morphs.New(r, 1); err == nil || !strings.Contains(err.Error(), "joint 1: ") {
		t.Errorf("a component with %d targets: %v", gfx.MaxMorphWeights+2, err)
	}
}
