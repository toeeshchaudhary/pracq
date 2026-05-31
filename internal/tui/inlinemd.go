package tui

import (
	"regexp"
	"strings"
)

// RenderInlineMD applies a tiny subset of Markdown — inline code, bold,
// strikethrough — to short text without invoking Glamour (which is designed
// for block-level rendering and word-wraps, making it wrong for one-liners
// like MCQ choices and sidebar previews).
//
// Italic is deliberately NOT processed: single `*` markers are too easy to
// misfire on snake_case identifiers, mathematical multiplication, and pointer
// types. If you really need italic, use the full Markdown renderer.
//
// Order matters: handle code first (so its backticks aren't reinterpreted),
// then bold (`**`) before strikethrough (`~~`).
func RenderInlineMD(s string) string {
	if s == "" || !strings.ContainsAny(s, "`*~") {
		return s
	}
	s = inlineCodeRE.ReplaceAllStringFunc(s, func(m string) string {
		body := m[1 : len(m)-1]
		return StyleInlineCode.Render(body)
	})
	s = inlineBoldRE.ReplaceAllStringFunc(s, func(m string) string {
		body := m[2 : len(m)-2]
		return StyleInlineBold.Render(body)
	})
	s = inlineStrikeRE.ReplaceAllStringFunc(s, func(m string) string {
		body := m[2 : len(m)-2]
		return StyleInlineStrike.Render(body)
	})
	return s
}

var (
	inlineCodeRE   = regexp.MustCompile("`[^`\n]+`")
	inlineBoldRE   = regexp.MustCompile(`\*\*[^*\n]+\*\*`)
	inlineStrikeRE = regexp.MustCompile(`~~[^~\n]+~~`)
)
