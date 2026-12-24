package catalog

func GroupOfValue(id string) string {
	for _, v := range values {
		if v.id == id {
			return v.group
		}
	}
	return ""
}
