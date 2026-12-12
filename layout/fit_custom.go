package layout

import "maps"

// Custom returns copied associations to frozen custom interiors. Their origins
// are the corresponding container's content origin in Geometry; no executor,
// callback or trial continuation enters these Boxes.
func (a FitAlternative) Custom() map[BoxID]Box {
	if a.result == nil {
		return nil
	}
	return maps.Clone(a.result.customs)
}

func (p fitReplay) customBox(n *LayoutNode, width float32) (Box, error) {
	b, ok := p.customs[n.BoxID]
	if !ok {
		return Box{}, ErrFitProtocol
	}
	return b, nil
}

func (r *fitRun) exploreCustom(base, s fitState, op fitOp, offer bool) {
	n := r.fitter.program.nodes[op.box]
	b, err := n.Custom.complete(r.ctx, r.used[op.box].ContentWidth, r.fitter.options.Containers)
	if err != nil {
		r.fail(op.box, err)
		return
	}
	i, _ := b.Info()
	if r.req.Complete || i.Height <= r.req.Height && boxFitsAt(b, r.used[op.box].ContentWidth, r.req.Height, 0, 0, false) {
		next := s.fork()
		consumeOpenContainers(&next)
		if next.customs == nil {
			next.customs = map[BoxID]Box{}
		}
		next.customs[op.box] = b
		next.containers = append(next.containers, ContainerFragment{Box: op.box, First: true, Last: true})
		next.progress = true
		if !r.finishChild(&next) {
			return
		}
		_, fits, err := r.fragmentGeometry(next)
		if err != nil {
			r.fail(op.box, err)
			return
		}
		if fits || r.req.Complete {
			r.explore(next, true)
		}
	}
	if offer && r.status == FitExhausted {
		r.publish(base)
	}
}
