package piscine

func Compact(ptr *[]string) int {
	slc := []string{}
	for _, i := range *ptr {
		if i != "" {
			slc = append(slc, i)
		}
	}
	*ptr = slc
	return len(slc)
}
