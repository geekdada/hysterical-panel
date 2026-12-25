package announcements

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// parseBody returns the top-level nodes of body HTML. The parser refuses
// elements nested more than 512 deep.
func parseBody(body string) ([]*html.Node, error) {
	context := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	return html.ParseFragment(strings.NewReader(body), context)
}

// canonicalBody writes nodes in a form that is equal for bodies a reader sees
// as the same. It ignores whitespace the browser collapses, paragraphs
// without content, and whether list text or a lone image has a paragraph.
func canonicalBody(nodes []*html.Node) string {
	c := &canonicalWriter{}
	c.blocks(nodes)
	return c.out.String()
}

type canonicalWriter struct {
	out strings.Builder
	// pendingSpace is collapsed whitespace that counts once text follows it.
	pendingSpace bool
	lineStart    bool
}

func (c *canonicalWriter) blocks(nodes []*html.Node) {
	for _, block := range splitBlocks(nodes) {
		c.lineStart, c.pendingSpace = true, false
		if len(block) > 1 || isInline(block[0]) {
			c.out.WriteString("<p>")
			c.inlines(block)
			c.out.WriteString("</p>")
			continue
		}
		c.block(block[0])
	}
}

func (c *canonicalWriter) block(node *html.Node) {
	c.openTag(node)
	switch node.Data {
	case "img", "hr":
		return
	case "ul", "ol", "li", "blockquote":
		c.blocks(children(node))
	case "pre":
		// Browsers do not show the last line break of a code block.
		c.out.WriteString(html.EscapeString(strings.TrimSuffix(textOf(node), "\n")))
	default:
		c.inlines(children(node))
	}
	c.out.WriteString("</" + node.Data + ">")
}

func (c *canonicalWriter) inlines(nodes []*html.Node) {
	for _, node := range nodes {
		switch {
		case node.Type == html.TextNode:
			c.text(node.Data)
		case node.Type != html.ElementNode:
		case node.Data == "br":
			c.out.WriteString("<br>")
			c.lineStart, c.pendingSpace = true, false
		default:
			c.flushSpace()
			c.openTag(node)
			if node.Data == "img" {
				c.lineStart = false
				continue
			}
			c.inlines(children(node))
			c.flushSpace()
			c.out.WriteString("</" + node.Data + ">")
		}
	}
}

func (c *canonicalWriter) text(value string) {
	for _, char := range value {
		if isCollapsible(char) {
			c.pendingSpace = !c.lineStart
			continue
		}
		c.flushSpace()
		c.lineStart = false
		c.out.WriteString(html.EscapeString(string(char)))
	}
}

func (c *canonicalWriter) flushSpace() {
	if c.pendingSpace {
		c.out.WriteByte(' ')
	}
	c.pendingSpace = false
}

// urlParentheses undoes an escape Markdown links need for ( and ).
var urlParentheses = strings.NewReplacer("%28", "(", "%29", ")")

func (c *canonicalWriter) openTag(node *html.Node) {
	token := html.Token{Type: html.StartTagToken, Data: node.Data}
	for _, attribute := range node.Attr {
		switch {
		// The sanitizer adds rel and target to links by itself.
		case attribute.Key == "rel", attribute.Key == "target":
			continue
		case attribute.Key == "alt" && attribute.Val == "", attribute.Key == "start" && attribute.Val == "1":
			continue
		case attribute.Key == "href", attribute.Key == "src":
			attribute.Val = urlParentheses.Replace(attribute.Val)
		}
		token.Attr = append(token.Attr, attribute)
	}
	if node.Data == "pre" && node.FirstChild != nil {
		token.Attr = append(token.Attr, node.FirstChild.Attr...)
	}
	slices.SortFunc(token.Attr, func(a, b html.Attribute) int { return strings.Compare(a.Key, b.Key) })
	c.out.WriteString(token.String())
}

// splitBlocks groups nodes into blocks. A block is one block element, one
// image on its own, or a run of inline nodes that reads as a paragraph.
// Paragraphs without content are left out, because readers do not see them.
func splitBlocks(nodes []*html.Node) [][]*html.Node {
	var blocks [][]*html.Node
	var run []*html.Node
	endRun := func() {
		if images := loneImages(run); images != nil {
			blocks = append(blocks, images...)
		} else if hasContent(run) {
			blocks = append(blocks, run)
		}
		run = nil
	}
	for _, node := range nodes {
		if isInline(node) || node.Data == "img" {
			run = append(run, node)
			continue
		}
		endRun()
		if node.Data == "p" {
			run = children(node)
			endRun()
			continue
		}
		blocks = append(blocks, []*html.Node{node})
	}
	endRun()
	return blocks
}

// loneImages returns one block per image when nodes hold nothing else.
func loneImages(nodes []*html.Node) [][]*html.Node {
	var images [][]*html.Node
	for _, node := range nodes {
		switch {
		case node.Data == "img" && node.Type == html.ElementNode:
			images = append(images, []*html.Node{node})
		case hasContent([]*html.Node{node}):
			return nil
		}
	}
	return images
}

func hasContent(nodes []*html.Node) bool {
	return slices.ContainsFunc(nodes, func(node *html.Node) bool {
		if node.Type == html.TextNode {
			return strings.ContainsFunc(node.Data, func(char rune) bool { return !isCollapsible(char) })
		}
		return node.Type == html.ElementNode &&
			(node.Data == "img" || node.Data == "br" || hasContent(children(node)))
	})
}

func isInline(node *html.Node) bool {
	if node.Type != html.ElementNode {
		return true
	}
	switch node.Data {
	case "a", "br", "code", "em", "s", "strong":
		return true
	}
	return false
}

func isCollapsible(char rune) bool {
	return char == ' ' || char == '\n' || char == '\t' || char == '\r' || char == '\f'
}

func children(node *html.Node) []*html.Node {
	return slices.Collect(node.ChildNodes())
}

func textOf(node *html.Node) string {
	var text strings.Builder
	for child := range node.Descendants() {
		if child.Type == html.TextNode {
			text.WriteString(child.Data)
		}
	}
	return text.String()
}
