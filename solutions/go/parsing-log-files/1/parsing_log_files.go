package parsinglogfiles

import "regexp"

func IsValidLine(text string) bool {
	pattern := `^\[(TRC|DBG|INF|WRN|ERR|FTL)\]`
	re, err := regexp.Compile(pattern)
	if err != nil {
		panic(err)
	}
	matched := re.MatchString(text)
	return matched
}

func SplitLogLine(text string) []string {
	pattern := `<[~*=-]*>`
	re, err := regexp.Compile(pattern)
	if err != nil {
		panic(err)
	}
	return re.Split(text, -1)
}

func CountQuotedPasswords(lines []string) int {
	count := 0
	pattern := `(?i)".*password.*"`
	re, err := regexp.Compile(pattern)
	if err != nil {
		panic(err)
	}
	for _, line := range lines {
		if re.MatchString(line) {
			count++
		}
	}
	return count
}

func RemoveEndOfLineText(text string) string {
	pattern := `end-of-line\d+`
	re, err := regexp.Compile(pattern)
	if err != nil {
		panic(err)
	}
	return re.ReplaceAllString(text, "")
}

func TagWithUserName(lines []string) []string {
	pattern := `User\s+(\w+)`
	re, err := regexp.Compile(pattern)
	if err != nil {
		panic(err)
	}
	for i, line := range lines {
		matches := re.FindStringSubmatch(line)
		if len(matches) > 1 {
			lines[i] = "[USR] " + matches[1] + " " + line
		}
	}
	return lines
}
