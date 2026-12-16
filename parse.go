package main

import (
	"errors"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var (
	clickMenuRe   = regexp.MustCompile(`clickMenu\(\s*['"]([^'"]+)['"]`)
	queryCourseRe = regexp.MustCompile(`queryCourse\(this,\s*'([^']*)',\s*'([^']*)',\s*'([^']*)',\s*'([^']*)',\s*'([^']*)'\s*\)`)
)

func parseHTML(s string) *html.Node {
	doc, err := html.Parse(strings.NewReader(s))
	if err != nil {
		return &html.Node{Type: html.DocumentNode}
	}
	return doc
}

func walk(n *html.Node, fn func(*html.Node)) {
	fn(n)
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walk(c, fn)
	}
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func textContent(n *html.Node) string {
	var b strings.Builder
	walk(n, func(c *html.Node) {
		if c.Type == html.TextNode {
			b.WriteString(c.Data)
		}
	})
	return strings.Join(strings.Fields(b.String()), " ")
}

func isElement(n *html.Node, tag string) bool { return n.Type == html.ElementNode && n.Data == tag }

func hasClass(n *html.Node, class string) bool {
	for _, c := range strings.Fields(attr(n, "class")) {
		if c == class {
			return true
		}
	}
	return false
}

func insideID(n *html.Node, id string) bool {
	for p := n.Parent; p != nil; p = p.Parent {
		if p.Type == html.ElementNode && attr(p, "id") == id {
			return true
		}
	}
	return false
}

// parseLoginExecution CAS 登录页上的 execution 隐藏域。
func parseLoginExecution(page string) (string, error) {
	var value string
	walk(parseHTML(page), func(n *html.Node) {
		if value == "" && isElement(n, "input") && attr(n, "name") == "execution" {
			value = attr(n, "value")
		}
	})
	if value == "" {
		return "", errors.New("CAS 登录页缺少 execution 字段，页面结构可能已变化")
	}
	return value, nil
}

// parseMenuCode 从教务首页菜单中找到“自主选课”的 gnmkdm。
func parseMenuCode(page string) string {
	var code string
	walk(parseHTML(page), func(n *html.Node) {
		if code != "" || !isElement(n, "a") || textContent(n) != selectMenuText {
			return
		}
		if m := clickMenuRe.FindStringSubmatch(attr(n, "onclick")); m != nil {
			code = m[1]
		}
	})
	return code
}

// parseSelectionPage 解析隐藏域与分页。
func parseSelectionPage(page string) (map[string]string, []Tab) {
	doc := parseHTML(page)
	fields := map[string]string{}
	var tabs []Tab
	walk(doc, func(n *html.Node) {
		switch {
		case isElement(n, "input") && strings.EqualFold(attr(n, "type"), "hidden"):
			name := attr(n, "name")
			if name == "" {
				name = attr(n, "id")
			}
			if name != "" {
				fields[name] = attr(n, "value")
			}
		case isElement(n, "a") && attr(n, "data-toggle") == "tab" && insideID(n, "nav_tab"):
			if m := queryCourseRe.FindStringSubmatch(attr(n, "onclick")); m != nil {
				tabs = append(tabs, Tab{Name: textContent(n), Kklxdm: m[1], XkkzID: m[2], NjdmID: m[3], ZyhID: m[4], XkkzXh: m[5]})
			}
		}
	})
	// 只有一个分页时页面不渲染 nav_tab，参数改放在 first* 隐藏域里
	if len(tabs) == 0 && fields["firstKklxdm"] != "" {
		tabs = append(tabs, Tab{
			Name:   or(fields["firstKklxmc"], "默认"),
			Kklxdm: fields["firstKklxdm"],
			XkkzID: fields["firstXkkzId"],
			NjdmID: fields["firstNjdmId"],
			ZyhID:  fields["firstZyhId"],
			XkkzXh: fields["firstXkkzXh"],
		})
	}
	return fields, tabs
}

// pageMessage 页面无法解析时，尽量提取提示文字（如“当前不属于选课阶段”）。
func pageMessage(page string) string {
	doc := parseHTML(page)
	matchers := []func(*html.Node) bool{
		func(n *html.Node) bool { return n.Type == html.ElementNode && hasClass(n, "nodata") },
		func(n *html.Node) bool { return n.Type == html.ElementNode && hasClass(n, "alert") },
		func(n *html.Node) bool { return n.Type == html.ElementNode && attr(n, "id") == "tips" },
		func(n *html.Node) bool { return isElement(n, "title") },
	}
	for _, match := range matchers {
		var text string
		walk(doc, func(n *html.Node) {
			if text == "" && match(n) {
				text = textContent(n)
			}
		})
		if text != "" {
			if r := []rune(text); len(r) > 120 {
				text = string(r[:120])
			}
			return text
		}
	}
	return ""
}
