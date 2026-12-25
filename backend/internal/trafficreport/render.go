package trafficreport

import (
	"embed"
	htmltemplate "html/template"
	"strings"
	texttemplate "text/template"
	"time"

	"hysterical-panel/internal/bytesize"
)

//go:embed templates/report.html templates/report.txt
var templateFiles embed.FS

var (
	htmlReport = htmltemplate.Must(htmltemplate.New("report.html").
			Funcs(htmltemplate.FuncMap{"bytes": bytesize.Format}).ParseFS(templateFiles, "templates/report.html"))
	textReport = texttemplate.Must(texttemplate.New("report.txt").
			Funcs(texttemplate.FuncMap{"bytes": bytesize.Format}).ParseFS(templateFiles, "templates/report.txt"))
)

type labels struct {
	Lang, Title, Period, Total, Upload, Download string
	Nodes, Node, NoNodes                         string
	TopUsers, User, NoUsers                      string
	Disabled, Deleted, Notice, OpenPanel         string
}

var labelsByLanguage = map[string]labels{
	"en": {
		Lang: "en", Title: "Daily traffic report", Period: "Period", Total: "Total", Upload: "Upload", Download: "Download",
		Nodes: "Traffic by node", Node: "Node", NoNodes: "No node traffic in this period.",
		TopUsers: "Top 10 users by traffic", User: "User", NoUsers: "No user traffic in this period.",
		Disabled: "disabled", Deleted: "deleted",
		Notice:    "You receive this report because an administrator chose you as a recipient.",
		OpenPanel: "Open the panel",
	},
	"zh-cn": {
		Lang: "zh-CN", Title: "每日流量报告", Period: "统计区间", Total: "合计", Upload: "上行", Download: "下行",
		Nodes: "各节点流量", Node: "节点", NoNodes: "此时间范围内无节点流量。",
		TopUsers: "用户流量前 10", User: "用户", NoUsers: "此时间范围内无用户流量。",
		Disabled: "已停用", Deleted: "已删除",
		Notice:    "你收到这份报告，是因为管理员将你设为收件人。",
		OpenPanel: "打开面板",
	},
}

type view struct {
	labels
	AppName, PanelURL, PeriodText string
	Report                        report
	Sections                      []section
}

// section is one table: either every node or the top users.
type section struct {
	labels
	Heading, NameHeading, Empty string
	Rows                        []row
}

type message struct{ Subject, HTML, Text string }

// StateLabel is called by the templates to mark nodes no longer in service.
func (s section) StateLabel(state nodeState) string {
	switch state {
	case nodeDisabled:
		return s.Disabled
	case nodeDeleted:
		return s.Deleted
	}
	return ""
}

func render(r report, language string, location *time.Location, appName, panelURL string) (message, error) {
	text := labelsByLanguage[language]
	const layout = "2006-01-02 15:04"
	data := view{
		labels: text, Report: r, AppName: appName, PanelURL: panelURL,
		PeriodText: r.From.In(location).Format(layout) + " – " + r.To.In(location).Format(layout) + " (" + location.String() + ")",
		Sections: []section{
			{labels: text, Heading: text.Nodes, NameHeading: text.Node, Empty: text.NoNodes, Rows: r.Nodes},
			{labels: text, Heading: text.TopUsers, NameHeading: text.User, Empty: text.NoUsers, Rows: r.TopUsers},
		},
	}
	var html, plain strings.Builder
	if err := htmlReport.Execute(&html, data); err != nil {
		return message{}, err
	}
	if err := textReport.Execute(&plain, data); err != nil {
		return message{}, err
	}
	subject := text.Title + " " + r.To.In(location).Format(time.DateOnly)
	return message{Subject: subject, HTML: html.String(), Text: plain.String()}, nil
}
