package main

// Release notes are written in Markdown, but the system's dialogs show plain text only.

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	mdHeading = regexp.MustCompile(`^ {0,3}#{1,6}\s+(.*?)\s*#*$`)
	mdBullet  = regexp.MustCompile(`^(\s*)[-*+]\s+(.*)$`)
	mdNumber  = regexp.MustCompile(`^\s*\d+[.)]\s+`)
	mdRule    = regexp.MustCompile(`^ {0,3}(-{3,}|\*{3,}|_{3,})\s*$`)
	mdFence   = regexp.MustCompile("^\\s*(```|~~~)")
	mdComment = regexp.MustCompile(`(?s)<!--.*?-->`)

	mdCode   = regexp.MustCompile("`([^`]+)`")
	mdLink   = regexp.MustCompile(`!?\[([^\]]*)\]\([^)\s]*(?:\s+"[^"]*")?\)`)
	mdAuto   = regexp.MustCompile(`<(https?://[^>\s]+)>`)
	mdBold   = regexp.MustCompile(`\*\*(\S|\S.*?\S)\*\*`)
	mdItalic = regexp.MustCompile(`\*(\S|\S[^*]*?\S)\*`)
	mdKept   = regexp.MustCompile("\x00(\\d+)\x00")
)

// plainNotes turns Markdown into plain text: headings and list items keep a line of their own, lines that were only
// wrapped in the source are joined, and the marks for bold, italic, code and links are removed.
func plainNotes(md string) string {
	md = strings.ReplaceAll(strings.ReplaceAll(md, "\r\n", "\n"), "\x00", "")
	md = mdComment.ReplaceAllString(md, "")
	var out []string
	verbatim := map[int]bool{} // the lines of code blocks, whose marks stay
	open := false              // the last line may be continued by the next one
	blank := false             // an empty line is due before the next one
	fence := false
	add := func(line string, continues bool) {
		if blank && len(out) > 0 {
			out = append(out, "")
		}
		out, open, blank = append(out, line), continues, false
	}
	for _, line := range strings.Split(md, "\n") {
		if mdFence.MatchString(line) {
			fence, open = !fence, false
			continue
		}
		if fence {
			add(strings.TrimRight(line, " \t"), false)
			verbatim[len(out)-1] = true
			continue
		}
		text := strings.TrimSpace(line)
		if text == "" || mdRule.MatchString(line) {
			blank, open = true, false
			continue
		}
		if m := mdHeading.FindStringSubmatch(line); m != nil {
			blank = true
			add(m[1], false)
			continue
		}
		if m := mdBullet.FindStringSubmatch(line); m != nil {
			add(m[1]+"• "+m[2], true)
			continue
		}
		if open && !mdNumber.MatchString(line) {
			out[len(out)-1] += " " + text
			continue
		}
		add(text, true)
	}
	// marks are removed after the joining, since bold text or a link may be wrapped over two lines
	for i := range out {
		if !verbatim[i] {
			out[i] = plainInline(out[i])
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// plainInline removes the marks inside the text. What stands in `code` is kept as it is.
func plainInline(s string) string {
	var code []string
	s = mdCode.ReplaceAllStringFunc(s, func(m string) string {
		code = append(code, m[1:len(m)-1])
		return "\x00" + strconv.Itoa(len(code)-1) + "\x00"
	})
	s = mdLink.ReplaceAllString(s, "$1")
	s = mdAuto.ReplaceAllString(s, "$1")
	s = mdBold.ReplaceAllString(s, "$1")
	s = mdItalic.ReplaceAllString(s, "$1")
	return mdKept.ReplaceAllStringFunc(s, func(m string) string {
		i, _ := strconv.Atoi(strings.Trim(m, "\x00"))
		return code[i]
	})
}
