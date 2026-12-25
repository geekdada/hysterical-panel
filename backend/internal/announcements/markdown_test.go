package announcements

import (
	"errors"
	"fmt"
	"html"
	"math/rand/v2"
	"strings"
	"testing"
)

const testImage = "/api/files/files/abcdefghij12345/a_1b2c3d4e5f.png"

func toMarkdown(t *testing.T, body string) string {
	t.Helper()
	markdown, err := HTMLToMarkdown(body)
	if err != nil {
		t.Fatalf("to markdown: %v\nhtml: %q", err, body)
	}
	return markdown
}

func fromMarkdown(t *testing.T, markdown string) string {
	t.Helper()
	body, err := MarkdownToHTML(markdown)
	if err != nil {
		t.Fatalf("to html: %v\nmarkdown: %q", err, markdown)
	}
	return SanitizeHTML(body)
}

func canonical(t *testing.T, body string) string {
	t.Helper()
	nodes, err := parseBody(body)
	if err != nil {
		t.Fatal(err)
	}
	return canonicalBody(nodes)
}

func assertRoundTrip(t *testing.T, body string) {
	t.Helper()
	body = SanitizeHTML(body)
	markdown := toMarkdown(t, body)
	back := fromMarkdown(t, markdown)
	if canonical(t, back) != canonical(t, body) {
		t.Fatalf("content changed\nhtml:     %q\nmarkdown: %q\nback:     %q", body, markdown, back)
	}
}

func TestHTMLToMarkdownUsesPlainSyntax(t *testing.T) {
	cases := []struct{ name, html, markdown string }{
		{"blocks", `<h2>T</h2><p>a <strong>b</strong> <em>c</em> <s>d</s> <code>e</code></p><hr><h3>x</h3>`,
			"## T\n\na **b** *c* ~~d~~ `e`\n\n---\n\n### x"},
		{"bold before Chinese text", `<p><strong>注意：</strong>周日维护</p>`, "**注意：**周日维护"},
		{"code block", `<pre><code class="language-go">a &lt; b</code></pre>`, "```go\na < b\n```"},
		{"image", `<img src="` + testImage + `">`, "![](" + testImage + ")"},
		{"image width", `<p>x</p><img src="` + testImage + `" width="300"><p>y</p>`,
			"x\n\n<img src=\"" + testImage + "\" width=\"300\">\n\ny"},
		{"download name", `<p><a download="_a_.pdf" href="` + testImage + `?download=1">_a_.pdf</a></p>`,
			`<a download="_a_.pdf" href="` + testImage + `?download=1">\_a\_.pdf</a>`},
		{"bold Markdown cannot express", `<p>共<strong>50%</strong>off</p>`, "共<strong>50%</strong>off"},
		{"lists in a row", `<ul><li><p>a</p></li></ul><ul><li><p>b</p></li></ul>`, "- a\n\n<!-- -->\n\n- b"},
		{"empty paragraph", `<p>a</p><p></p><p>b</p>`, "a\n\nb"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := toMarkdown(t, SanitizeHTML(tc.html)); got != tc.markdown {
				t.Errorf("markdown = %q, want %q", got, tc.markdown)
			}
			assertRoundTrip(t, tc.html)
		})
	}
}

func TestMarkdownRoundTripKeepsContent(t *testing.T) {
	cases := map[string]string{
		"marks side by side":     `<p>a<strong>b<em>c</em></strong><em>d</em><strong><em>e</em></strong>f<strong>粗</strong><em>斜</em></p>`,
		"mark with spaces":       `<p>a<strong> b </strong>c</p>`,
		"brackets inside a word": `<p>foo<strong>(bar)</strong>baz</p>`,
		"only a line break":      `<img src="` + testImage + `"><p><br></p><img src="` + testImage + `"><p>a</p>`,
		"line breaks":            `<p>a<br>b<br><br>c<br></p><h2>h<br>i</h2>`,
		"text like markdown":     `<p># a</p><p>1. b</p><p>- c</p><p>&gt; d</p><p>---</p><p>[x](y) ![z](w) _q_ \*</p><p>[r]: https://e.com</p><p>[r]</p>`,
		"text like html":         `<p>&lt;b&gt;x&lt;/b&gt; &lt;!-- c --&gt; &amp;amp; &amp;lt;</p>`,
		"code with backticks":    "<p><code>a`b</code> <code> ` </code></p><pre><code>```\nx\n```</code></pre>",
		"code with blank lines":  "<pre><code>\n\n  a\t\n\n\nb\n\n</code></pre><p>x</p>",
		"blank line in a list":   "<ul><li><p>a<em>b</em><strong>c</strong></p><pre><code>\n\nx\n \ny</code></pre></li></ul>",
		"nested lists":           `<ol start="3"><li><p>a</p><p>b</p><ul><li><p>c</p></li></ul></li><li><p>d</p><img src="` + testImage + `" width="20"></li></ol>`,
		"empty list item":        `<ul><li><p></p></li><li><p>b</p></li></ul>`,
		"quotes":                 `<blockquote><p>a</p><blockquote><ul><li><p>b</p></li></ul></blockquote></blockquote><blockquote><p>c</p></blockquote>`,
		"link with parentheses":  `<p><a href="https://e.com/a_(b)?x=1&amp;y=%20z#q"><strong>g</strong> h</a></p>`,
		"text without paragraph": `Hello <strong>x</strong><ul><li>a</li><li>b</li></ul>bye`,
		"images side by side":    `<img src="` + testImage + `"><img src="` + testImage + `" width="9" alt="a &quot;b&quot; [x]" title="t">`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) { assertRoundTrip(t, body) })
	}
}

func TestMarkdownRoundTripKeepsRandomBodies(t *testing.T) {
	random := rand.New(rand.NewPCG(18, 2026))
	for range 2000 {
		assertRoundTrip(t, randomBody(random))
	}
}

var randomTexts = []string{
	"a", "word", "周日", "注意：", "（重要）", "「旧」", "50%", "$5", "(b)", ".", " ", " x ", "*", "**", "_", "__", "~~", "`",
	"``", "# ", "1. ", "- ", "+ ", "> ", "---", "===", "|", "[r]", "[r]: /u", "](", "![", "!", "\\", "&", "&amp;", "&#42;",
	"<b>", "<!--", "-->", "https://e.com/a_b", "a@b.c", "🚀", "⚠️", "\u00a0", "\u3000", "\u200b", "\t", ":", "\n",
}

func pick(random *rand.Rand, options []string) string { return options[random.IntN(len(options))] }

func randomInline(random *rand.Rand, depth int) string {
	var out strings.Builder
	for range 1 + random.IntN(4) {
		inner := html.EscapeString(pick(random, randomTexts))
		if depth > 0 && random.IntN(3) == 0 {
			inner = randomInline(random, depth-1)
		}
		switch random.IntN(12) {
		case 0, 1:
			inner = "<strong>" + inner + "</strong>"
		case 2:
			inner = "<em>" + inner + "</em>"
		case 3:
			inner = "<s>" + inner + "</s>"
		case 4:
			inner = "<code>" + html.EscapeString(pick(random, randomTexts)) + "</code>"
		case 5:
			inner = "<br>"
		case 6:
			inner = `<a href="https://e.com/?a=1&amp;b=(2)">` + html.EscapeString(pick(random, randomTexts)) + "</a>"
		case 7:
			inner = `<a href="` + testImage + `?download=1" download="_a_ *1*.pdf">` + html.EscapeString(pick(random, randomTexts)) + "</a>"
		}
		out.WriteString(inner)
	}
	return out.String()
}

func randomBody(random *rand.Rand) string { return randomBlocks(random, 2) }

func randomBlocks(random *rand.Rand, depth int) string {
	var out strings.Builder
	for range 1 + random.IntN(4) {
		kind := random.IntN(10)
		if depth == 0 {
			kind = random.IntN(7)
		}
		switch kind {
		case 0, 1, 2:
			out.WriteString("<p>" + randomInline(random, 2) + "</p>")
		case 3:
			fmt.Fprintf(&out, "<h%[1]d>%[2]s</h%[1]d>", 2+random.IntN(2), randomInline(random, 1))
		case 4:
			fmt.Fprintf(&out, "<pre><code>%s</code></pre>", html.EscapeString(pick(random, randomTexts)+"\n"+pick(random, randomTexts)+pick(random, []string{"", "\n", "\n\n  z"})))
		case 5:
			out.WriteString(pick(random, []string{"<hr>", "<p></p>"}))
		case 6:
			out.WriteString(pick(random, []string{`<img src="` + testImage + `">`, `<img src="` + testImage + `" width="300" alt="a]b">`}))
		case 7:
			out.WriteString("<blockquote>" + randomBlocks(random, depth-1) + "</blockquote>")
		default:
			tag := pick(random, []string{"ul", "ol"})
			out.WriteString("<" + tag + ">")
			for range 1 + random.IntN(3) {
				out.WriteString("<li><p>" + randomInline(random, 1) + "</p>")
				if random.IntN(3) == 0 {
					out.WriteString(randomBlocks(random, depth-1))
				}
				out.WriteString("</li>")
			}
			out.WriteString("</" + tag + ">")
		}
	}
	return out.String()
}

func TestMarkdownToHTMLMatchesEditorShape(t *testing.T) {
	cases := []struct{ name, markdown, html string }{
		{"heading levels", "# a\n\n## b\n\n##### c", "<h2>a</h2><h2>b</h2><h3>c</h3>"},
		{"list text in paragraphs", "- a\n- b", "<ul><li><p>a</p></li><li><p>b</p></li></ul>"},
		{"strikethrough", "~~a~~", "<p><s>a</s></p>"},
		{"wrapped Chinese lines", "周日\n维护", "<p>周日维护</p>"},
		{"script", "a<script>alert(1)</script>\n\n[x](javascript:alert(1))", "<p>a</p><p>x</p>"},
		{"external image", "a ![x](https://e.com/a.png)", "<p>a </p>"},
		{"tag on its own line", "<img src=\"" + testImage + "\" width=\"300\">\n\n**a**", `<img src="` + testImage + `" width="300"><p><strong>a</strong></p>`},
	}
	for _, tc := range cases {
		if got := strings.ReplaceAll(fromMarkdown(t, tc.markdown), "\n", ""); got != tc.html {
			t.Errorf("%s: html = %q, want %q", tc.name, got, tc.html)
		}
	}
	if _, err := MarkdownToHTML(strings.Repeat("a", MaxMarkdownBytes+1)); !errors.Is(err, ErrBodyTooLarge) {
		t.Errorf("oversized markdown err = %v", err)
	}
}

// The HTML parser refuses such a body, so storing it would break every read.
func TestCreateRejectsDeepNesting(t *testing.T) {
	in := validInput("Deep")
	in.Body.HTML = strings.Repeat("<blockquote>", 600) + "<p>x</p>"
	if _, err := Create(newTestApp(t), "", in); !errors.Is(err, ErrBodyTooDeep) {
		t.Fatalf("err = %v, want ErrBodyTooDeep", err)
	}
}
