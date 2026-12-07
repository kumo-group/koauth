package channel

import (
	"regexp"
	"strings"
)

var (
	htmlTagPattern    = regexp.MustCompile(`(?s)<[^>]*>`)
	htmlScriptPattern = regexp.MustCompile(`(?is)<(script|style)[^>]*>.*?</(script|style)>`)
	blankLinePattern  = regexp.MustCompile(`\n{3,}`)
)

var htmlEntityReplacer = strings.NewReplacer(
	"&nbsp;", " ",
	"&amp;", "&",
	"&lt;", "<",
	"&gt;", ">",
	"&quot;", `"`,
	"&#39;", "'",
)

// stripHTML 把 HTML 正文降级成纯文本，供 IM、短信这类不支持富文本的通道使用。
func stripHTML(value string) string {
	if value == "" {
		return ""
	}
	value = htmlScriptPattern.ReplaceAllString(value, "")
	value = strings.NewReplacer(
		"<br>", "\n", "<br/>", "\n", "<br />", "\n",
		"</p>", "\n", "</div>", "\n", "</li>", "\n", "</tr>", "\n",
	).Replace(value)
	value = htmlTagPattern.ReplaceAllString(value, "")
	value = htmlEntityReplacer.Replace(value)
	value = blankLinePattern.ReplaceAllString(value, "\n\n")
	return strings.TrimSpace(value)
}
