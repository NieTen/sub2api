package service

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

var bulkEmailStyleValue = regexp.MustCompile(`^[a-zA-Z0-9#.,()% \-]+$`)

// 富文本仅保留邮件编辑器支持的标签和内联排版，不允许外部图片、脚本或任意 CSS。
func sanitizeBulkEmailHTML(source string) (string, string, error) {
	nodes, err := xhtml.ParseFragment(strings.NewReader(source), &xhtml.Node{Type: xhtml.ElementNode, Data: "body", DataAtom: atom.Body})
	if err != nil {
		return "", "", err
	}
	var markup, text strings.Builder
	for _, node := range nodes {
		writeBulkEmailNode(node, &markup, &text)
	}
	return markup.String(), text.String(), nil
}

func writeBulkEmailNode(node *xhtml.Node, markup, text *strings.Builder) {
	if node.Type == xhtml.TextNode {
		markup.WriteString(html.EscapeString(node.Data))
		text.WriteString(node.Data)
		return
	}
	if node.Type != xhtml.ElementNode {
		return
	}
	// 不明命名空间及主动内容连同子节点一起丢弃。
	if node.Namespace != "" {
		return
	}
	switch node.Data {
	case "script", "style", "iframe", "object", "embed", "template", "svg", "math", "form", "input", "textarea", "button", "select", "video", "audio", "img":
		return
	}
	allowed := false
	switch node.Data {
	case "div", "p", "span", "h1", "h2", "h3", "h4", "br", "hr", "strong", "b", "em", "i", "u", "s", "ul", "ol", "li", "blockquote", "a", "pre", "code":
		allowed = true
	}
	if allowed {
		markup.WriteString("<" + node.Data)
		for _, attribute := range node.Attr {
			if attribute.Namespace != "" {
				continue
			}
			if attribute.Key == "style" {
				if style := sanitizeBulkEmailStyle(attribute.Val); style != "" {
					fmt.Fprintf(markup, ` style="%s"`, html.EscapeString(style))
				}
			}
			if node.Data == "a" && attribute.Key == "href" && validBulkEmailLink(attribute.Val) {
				fmt.Fprintf(markup, ` href="%s" rel="noopener noreferrer"`, html.EscapeString(attribute.Val))
			}
		}
		markup.WriteString(">")
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		writeBulkEmailNode(child, markup, text)
	}
	if allowed && node.Data != "br" && node.Data != "hr" {
		markup.WriteString("</" + node.Data + ">")
	}
}

func sanitizeBulkEmailStyle(source string) string {
	var safe []string
	for _, declaration := range strings.Split(source, ";") {
		property, value, found := strings.Cut(declaration, ":")
		property, value = strings.ToLower(strings.TrimSpace(property)), strings.TrimSpace(value)
		if !found || value == "" || len(value) > 120 || !bulkEmailStyleValue.MatchString(value) {
			continue
		}
		switch property {
		case "color", "background-color", "font-size", "font-weight", "font-style", "font-family", "text-align", "text-decoration", "line-height", "letter-spacing", "padding", "padding-top", "padding-bottom", "padding-left", "padding-right", "margin", "margin-top", "margin-bottom", "margin-left", "margin-right", "border", "border-left", "border-top", "border-bottom", "border-color", "border-radius", "width", "max-width", "white-space":
			safe = append(safe, property+":"+value)
		}
	}
	return strings.Join(safe, ";")
}

func validBulkEmailLink(value string) bool {
	if strings.ContainsAny(value, "\r\n\t\x00") {
		return false
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}
	return ((parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Host != "") || (parsed.Scheme == "mailto" && parsed.Opaque != "")
}

func bulkEmailHTML(batch *BulkEmailBatch) string {
	if batch.BodyFormat != "html" {
		return supportEmailHTML(batch.Body, batch.Images)
	}
	// 发送前再次清理，确保从数据库读取的内容也遵守相同规则。
	body, _, err := sanitizeBulkEmailHTML(batch.Body)
	if err != nil {
		return supportEmailHTML(batch.Body, batch.Images)
	}
	var result strings.Builder
	result.WriteString(`<div style="font-family:Arial,sans-serif;font-size:14px;line-height:1.7;color:#1f2937">`)
	result.WriteString(body)
	for i := range batch.Images {
		fmt.Fprintf(&result, `<p><img src="cid:image-%d" style="max-width:100%%" alt="附件图片"></p>`, i)
	}
	result.WriteString("</div>")
	return result.String()
}
