package nac

func boolToString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func PolicySliceToSet(p []*Policy) PolicySet {
	ps := make(map[string]*Policy, len(p))
	for _, po := range p {
		ps[po.Name] = po
	}
	return ps
}
