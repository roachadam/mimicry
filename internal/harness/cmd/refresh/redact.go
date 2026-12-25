package main

import (
	"os"
	"os/user"
	"regexp"
	"slices"
	"sort"
	"strings"
)

var (
	redactWindowsUser = regexp.MustCompile(`(?i)\b[A-Za-z]:\\Users\\[^\s"'` + "`" + `]+`)
	redactWindowsPath = regexp.MustCompile(`(?i)\b[A-Za-z]:\\[^\s"'` + "`" + `]+`)
	redactUserPath    = regexp.MustCompile(`/(?:Users|home)/[^\s"'` + "`" + `)\]]+`)
	redactAbsPath     = regexp.MustCompile(`/(?:tmp|var|private|root|opt|etc|Library|Volumes)/[^\s"'` + "`" + `)\]]*`)
	redactIPv4        = regexp.MustCompile(`\b\d{1,3}(?:\.\d{1,3}){3}\b`)
)

// recordPreflightUsers remembers machine user names so redact removes them.
func (r *refreshRun) recordPreflightUsers(rep *preflightReport) {
	if rep == nil {
		return
	}

	for _, u := range []string{rep.User, rep.ConsoleUser} {
		if u != "" && !slices.Contains(r.Users, u) {
			r.Users = append(r.Users, u)
		}
	}
}

// redact removes from committed text (PR, evidence notes, reports) every
// absolute path, ssh alias, user name, host name and IP address the run
// knows: its hosts, users, home and staging paths, POSIX and Windows paths.
func (r *refreshRun) redact(s string) string {
	if s == "" {
		return s
	}

	type replacement struct {
		old, new string
	}

	var replacements []replacement

	add := func(old, repl string) {
		if old != "" {
			replacements = append(replacements, replacement{old: old, new: repl})
		}
	}

	if r != nil {
		add(r.Dir, "<staging>")
		add(strings.ReplaceAll(r.Dir, `\`, "/"), "<staging>")
		add(r.Mini, "<host>")

		for _, p := range r.Plans {
			add(p.Host, "<host>")
		}

		for _, u := range r.Users {
			add(u, "<user>")
		}

		add(r.WSLUser, "<user>")
	}

	if home, err := os.UserHomeDir(); err == nil {
		add(home, "<home>")
		add(strings.ReplaceAll(home, `\`, "/"), "<home>")
	}

	if host, err := os.Hostname(); err == nil {
		add(host, "<host>")
	}

	if u, err := user.Current(); err == nil {
		add(u.Username, "<user>")
		add(u.Name, "<user>")
	}

	for _, k := range []string{"USER", "USERNAME", "LOGNAME"} {
		add(os.Getenv(k), "<user>")
	}

	sort.SliceStable(replacements, func(i, j int) bool {
		return len(replacements[i].old) > len(replacements[j].old)
	})

	for _, rep := range replacements {
		if rep.old == "" {
			continue
		}

		s = strings.ReplaceAll(s, rep.old, rep.new)
	}

	s = redactWindowsUser.ReplaceAllString(s, `<path>`)
	s = redactWindowsPath.ReplaceAllString(s, `<path>`)
	s = redactUserPath.ReplaceAllString(s, `<path>`)
	s = redactAbsPath.ReplaceAllString(s, `<path>`)
	s = redactIPv4.ReplaceAllString(s, `<ip>`)

	return s
}
