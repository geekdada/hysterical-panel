package announcements

import (
	"bytes"
	"regexp"
	"slices"
	"strings"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/strikethrough"
	cjkfriendly "github.com/tats-u/goldmark-cjk-friendly/v2"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	goldmarkhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/net/html"
)

// The converters are safe for concurrent use once built.
var (
	markdownReader = newMarkdownReader()
	markdownWriter = newMarkdownWriter()
	// taggedWriter keeps emphasis and line breaks as HTML tags. Markdown cannot
	// express some of them, such as bold brackets inside a word.
	taggedWriter = newMarkdownWriter("strong", "em", "s", "br")
)

var blankLine = regexp.MustCompile(`\n[ \t\r]*\n`)

// HTMLToMarkdown renders sanitized body HTML as Markdown that MarkdownToHTML
// turns back into the same content (ADR-0018). Each block uses the plainest
// form that survives the way back, and stays HTML when none does.
func HTMLToMarkdown(body string) (string, error) {
	nodes, err := parseBody(body)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	previousList := false
	for i, block := range splitBlocks(nodes) {
		isList := block[0].Data == "ul" || block[0].Data == "ol"
		if i > 0 {
			out.WriteString("\n\n")
		}
		// Two lists in a row would otherwise read as one.
		if isList && previousList {
			out.WriteString("<!-- -->\n\n")
		}
		markdown, err := blockMarkdown(block)
		if err != nil {
			return "", err
		}
		out.WriteString(markdown)
		previousList = isList
	}
	return out.String(), nil
}

func blockMarkdown(block []*html.Node) (string, error) {
	source, err := blockHTML(block)
	if err != nil {
		return "", err
	}
	want := canonicalBody(block)
	for _, writer := range []*converter.Converter{markdownWriter, taggedWriter} {
		markdown, err := writer.ConvertString(source)
		if err != nil {
			return "", err
		}
		if readsAs(markdown, want) {
			return markdown, nil
		}
	}
	// A blank line would end the HTML block.
	if blankLine.MatchString(source) {
		source = strings.ReplaceAll(source, "\n", "&#10;")
	}
	return source, nil
}

func blockHTML(block []*html.Node) (string, error) {
	var out strings.Builder
	paragraph := len(block) > 1 || isInline(block[0])
	if paragraph {
		out.WriteString("<p>")
	}
	for _, node := range block {
		if err := html.Render(&out, node); err != nil {
			return "", err
		}
	}
	if paragraph {
		out.WriteString("</p>")
	}
	return out.String(), nil
}

// readsAs reports whether Markdown turns back into the wanted content. Text
// outside a paragraph is refused, because it would join the block next to it.
func readsAs(markdown, want string) bool {
	rendered, err := MarkdownToHTML(markdown)
	if err != nil {
		return false
	}
	nodes, err := parseBody(SanitizeHTML(rendered))
	if err != nil || slices.ContainsFunc(nodes, func(node *html.Node) bool {
		return isInline(node) && hasContent([]*html.Node{node})
	}) {
		return false
	}
	return canonicalBody(nodes) == want
}

// MarkdownToHTML renders Markdown as body HTML shaped like the editor's. The
// result is not sanitized, because embedded HTML passes through.
func MarkdownToHTML(markdown string) (string, error) {
	if len(markdown) > MaxMarkdownBytes {
		return "", ErrBodyTooLarge
	}
	var out bytes.Buffer
	if err := markdownReader.Convert([]byte(markdown), &out); err != nil {
		return "", err
	}
	return out.String(), nil
}

func newMarkdownWriter(keptTags ...string) *converter.Converter {
	c := converter.NewConverter(converter.WithPlugins(
		base.NewBasePlugin(),
		commonmark.NewCommonmarkPlugin(commonmark.WithHorizontalRule("---")),
		strikethrough.NewStrikethroughPlugin(),
	))
	// Markdown has no syntax for image widths and download names.
	c.Register.RendererFor("img", converter.TagTypeInline, keepTagWith("width"), converter.PriorityEarly)
	c.Register.RendererFor("a", converter.TagTypeInline, keepTagWith("download"), converter.PriorityEarly)
	for _, tag := range keptTags {
		c.Register.RendererFor(tag, converter.TagTypeInline, keepTag, converter.PriorityEarly)
	}
	return c
}

func keepTagWith(attribute string) converter.HandleRenderFunc {
	return func(ctx converter.Context, w converter.Writer, node *html.Node) converter.RenderStatus {
		if !hasAttribute(node, attribute) {
			return converter.RenderTryNext
		}
		return keepTag(ctx, w, node)
	}
}

// keepTag writes an inline element as an HTML tag. Its children are still
// Markdown, because Markdown readers parse the text between inline tags. A
// file name like _a_.pdf would otherwise turn into emphasis.
func keepTag(ctx converter.Context, w converter.Writer, node *html.Node) converter.RenderStatus {
	open := html.Token{Type: html.StartTagToken, Data: node.Data}
	for _, attribute := range node.Attr {
		// The sanitizer adds rel and target to links again.
		if attribute.Key != "rel" && attribute.Key != "target" {
			open.Attr = append(open.Attr, attribute)
		}
	}
	_, _ = w.WriteString(open.String())
	if node.Data != "img" && node.Data != "br" {
		ctx.RenderChildNodes(ctx, w, node)
		_, _ = w.WriteString("</" + node.Data + ">")
	}
	return converter.RenderSuccess
}

func hasAttribute(node *html.Node, name string) bool {
	for _, attribute := range node.Attr {
		if attribute.Key == name {
			return true
		}
	}
	return false
}

func newMarkdownReader() goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(
			// CommonMark does not close emphasis between Chinese punctuation and text.
			cjkfriendly.CJKFriendlyEmphasisAndStrikethrough,
			extension.NewCJK(extension.WithEastAsianLineBreaks()),
		),
		goldmark.WithParserOptions(parser.WithASTTransformers(util.Prioritized(editorShape{}, 100))),
		goldmark.WithRendererOptions(
			goldmarkhtml.WithUnsafe(),
			renderer.WithNodeRenderers(util.Prioritized(strikeRenderer{}, 100)),
		),
	)
}

// strikeRenderer writes the s element the body policy allows instead of del.
type strikeRenderer struct{}

func (strikeRenderer) RegisterFuncs(register renderer.NodeRendererFuncRegisterer) {
	register.Register(extast.KindStrikethrough, func(w util.BufWriter, _ []byte, _ ast.Node, entering bool) (ast.WalkStatus, error) {
		tag := "</s>"
		if entering {
			tag = "<s>"
		}
		_, err := w.WriteString(tag)
		return ast.WalkContinue, err
	})
}

const (
	minHeadingLevel = 2
	maxHeadingLevel = 3
)

// editorShape gives parsed Markdown the structure the editor produces:
// headings of level 2 or 3, list text in paragraphs, images on their own line
// outside paragraphs, and code blocks without a trailing line break.
type editorShape struct{}

func (editorShape) Transform(document *ast.Document, reader text.Reader, _ parser.Context) {
	var blocks []ast.Node
	_ = ast.Walk(document, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering && node.Type() == ast.TypeBlock {
			blocks = append(blocks, node)
		}
		return ast.WalkContinue, nil
	})
	for _, block := range blocks {
		switch node := block.(type) {
		case *ast.Heading:
			node.Level = min(max(node.Level, minHeadingLevel), maxHeadingLevel)
		case *ast.Paragraph:
			if hasOnlyImages(node) {
				replaceBlock(node, ast.NewTextBlock())
			}
		case *ast.TextBlock:
			if !hasOnlyImages(node) {
				replaceBlock(node, ast.NewParagraph())
			}
		case *ast.FencedCodeBlock, *ast.CodeBlock:
			trimLastLineBreak(node.Lines(), reader.Source())
		}
	}
}

func trimLastLineBreak(lines *text.Segments, source []byte) {
	if lines.Len() == 0 {
		return
	}
	last := lines.At(lines.Len() - 1)
	if last.Stop > last.Start && source[last.Stop-1] == '\n' {
		lines.Set(lines.Len()-1, last.WithStop(last.Stop-1))
	}
}

func hasOnlyImages(block ast.Node) bool {
	for child := block.FirstChild(); child != nil; child = child.NextSibling() {
		if child.Kind() != ast.KindImage {
			return false
		}
	}
	return block.HasChildren()
}

func replaceBlock(old, replacement ast.Node) {
	for child := old.FirstChild(); child != nil; child = old.FirstChild() {
		replacement.AppendChild(replacement, child)
	}
	old.Parent().ReplaceChild(old.Parent(), old, replacement)
}
