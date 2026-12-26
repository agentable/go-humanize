package humanize

func countForm(count int64, singular, plural string) string {
	if count == 1 || count == -1 {
		return singular
	}
	return plural
}

// Count groups digits with commas as in [Number]. It selects singular for
// ±1 and plural for all other counts. If the selected form is empty, Count
// returns the number alone. Otherwise it appends one space and the form verbatim.
func Count(count int64, singular, plural string) string {
	form := countForm(count, singular, plural)
	if form == "" {
		return Number(count)
	}
	return Number(count) + " " + form
}
