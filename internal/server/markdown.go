package server

import (
	"bytes"
	"strings"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

var markdownParser = goldmark.New(goldmark.WithExtensions(extension.Table, extension.Strikethrough))

var summaryPolicy = func() *bluemonday.Policy {
	policy := bluemonday.NewPolicy()
	// Permit structural formatting only. In particular, this policy allows no attributes or URLs.
	policy.AllowElements("p", "br", "hr", "em", "strong", "del", "ul", "ol", "li", "blockquote", "pre", "code")
	policy.AllowElements("h1", "h2", "h3", "h4", "h5", "h6", "table", "thead", "tbody", "tr", "th", "td")
	return policy
}()

func renderMarkdown(text string) string {
	var rendered bytes.Buffer
	if err := markdownParser.Convert([]byte(text), &rendered); err != nil {
		return ""
	}
	return strings.TrimSpace(string(summaryPolicy.SanitizeBytes(rendered.Bytes())))
}
