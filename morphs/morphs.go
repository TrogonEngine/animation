// Package morphs shows the morph weights of a rig on an entity's mesh, through
// its gfx.morph_weights. It is apart from package anim, which the simulation
// uses: what is drawn never goes back there.
package morphs

import (
	"fmt"

	"github.com/trogonengine/animation"
	"github.com/trogonengine/core/contracts/gfx"
)

// New returns a component for the mesh on a joint of r, with its morphs at
// rest. It fails for more than [gfx.MaxMorphWeights]: name those that matter
// with [gfx.NewMorphWeights] then.
func New(r *anim.Rig, joint int) (gfx.MorphWeights, error) {
	var names []string
	for _, m := range r.Morphs {
		if m.Joint == joint {
			names = append(names, m.Name)
		}
	}
	w, err := gfx.NewMorphWeights(names...)
	if err != nil {
		return gfx.MorphWeights{}, fmt.Errorf("morphs: joint %d: %w", joint, err)
	}
	NewLink(r, joint, &w).Write(&w, r.NewMorphs())
	return w, nil
}

// Link says which morph of a rig drives each target of a component.
type Link []int

// NewLink matches a component's targets with the morphs of a joint of r, by
// name. Link again after its names change.
func NewLink(r *anim.Rig, joint int, w *gfx.MorphWeights) Link {
	l := make(Link, w.Len())
	for i := range l {
		l[i] = -1
	}
	for k, m := range r.Morphs {
		if m.Joint == joint {
			if i := w.Index(m.Name); i >= 0 {
				l[i] = k
			}
		}
	}
	return l
}

// Write copies weights, one for each of the rig's Morphs, to the component it
// was linked with. Targets that the rig does not have keep theirs, so another
// source may set them.
func (l Link) Write(w *gfx.MorphWeights, weights []float32) {
	for i, k := range l {
		if k >= 0 {
			w.SetAt(i, weights[k])
		}
	}
}
