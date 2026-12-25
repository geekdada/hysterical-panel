// Package trafficreport builds, schedules and queues the Daily Traffic Report
// for administrators (ADR 0017).
package trafficreport

import (
	"cmp"
	"slices"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

const (
	window       = 24 * time.Hour
	topUserCount = 10
)

type nodeState string

const (
	nodeEnabled  nodeState = ""
	nodeDisabled nodeState = "disabled"
	nodeDeleted  nodeState = "deleted"
)

type usage struct{ Tx, Rx int64 }

func (u usage) Total() int64 { return u.Tx + u.Rx }

func (u usage) plus(other usage) usage { return usage{u.Tx + other.Tx, u.Rx + other.Rx} }

type row struct {
	id    string
	Name  string
	State nodeState
	usage
}

type report struct {
	From, To time.Time
	Total    usage
	Nodes    []row
	TopUsers []row
}

type userNodeTraffic struct {
	User string `db:"user"`
	Node string `db:"node"`
	Tx   int64  `db:"tx"`
	Rx   int64  `db:"rx"`
}

// build aggregates the 24 whole UTC hours before end. Only traffic_hourly is
// read because pruning never removes hours this recent.
func build(app core.App, end time.Time) (report, error) {
	to := end.UTC().Truncate(time.Hour)
	out := report{From: to.Add(-window), To: to}
	var traffic []userNodeTraffic
	err := app.DB().NewQuery(`
		SELECT user, node, CAST(SUM(tx) AS INTEGER) AS tx, CAST(SUM(rx) AS INTEGER) AS rx
		FROM traffic_hourly
		WHERE bucket >= {:from} AND bucket < {:to}
		GROUP BY user, node`).
		Bind(dbx.Params{"from": out.From.Format(types.DefaultDateLayout), "to": to.Format(types.DefaultDateLayout)}).
		All(&traffic)
	if err != nil {
		return report{}, err
	}

	perNode, perUser := map[string]usage{}, map[string]usage{}
	for _, t := range traffic {
		amount := usage{t.Tx, t.Rx}
		out.Total = out.Total.plus(amount)
		perNode[t.Node] = perNode[t.Node].plus(amount)
		perUser[t.User] = perUser[t.User].plus(amount)
	}
	out.Nodes = rank(perNode)
	out.TopUsers = rank(perUser)
	out.TopUsers = out.TopUsers[:min(len(out.TopUsers), topUserCount)]
	return out, nameRows(app, &out)
}

// rank orders by total, highest first, and drops entries without Traffic.
func rank(totals map[string]usage) []row {
	rows := make([]row, 0, len(totals))
	for id, amount := range totals {
		if amount.Total() > 0 {
			rows = append(rows, row{id: id, usage: amount})
		}
	}
	slices.SortFunc(rows, func(a, b row) int {
		return cmp.Or(cmp.Compare(b.Total(), a.Total()), cmp.Compare(a.id, b.id))
	})
	return rows
}

func nameRows(app core.App, r *report) error {
	err := describe(app, "nodes", r.Nodes, func(target *row, node *core.Record) {
		target.Name = node.GetString("name")
		switch {
		case !node.GetDateTime("deleted_at").IsZero():
			target.State = nodeDeleted
		case !node.GetBool("enabled"):
			target.State = nodeDisabled
		}
	})
	if err != nil {
		return err
	}
	return describe(app, "users", r.TopUsers, func(target *row, user *core.Record) {
		target.Name = user.Email()
	})
}

func describe(app core.App, collection string, rows []row, apply func(*row, *core.Record)) error {
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.id)
	}
	records, err := app.FindRecordsByIds(collection, ids)
	if err != nil {
		return err
	}
	byID := make(map[string]*core.Record, len(records))
	for _, record := range records {
		byID[record.Id] = record
	}
	for i := range rows {
		rows[i].Name = rows[i].id
		if record := byID[rows[i].id]; record != nil {
			apply(&rows[i], record)
		}
	}
	return nil
}
