package piscine

func ReverseMenuIndex(menu []string) []string {
	revMenu := make([]string, len(menu))

	for i := 0; i < len(menu); i++ {
		revMenu[i] = menu[len(menu)-1-i]
	}
	return revMenu
}
