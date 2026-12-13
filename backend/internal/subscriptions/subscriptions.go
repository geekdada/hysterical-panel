package subscriptions

import (
	"errors"
	"fmt"
	"math"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

const grantDays = 360

// WindowAt returns the zero-based allowance window for a grant's exact UTC start.
func WindowAt(start, now time.Time, resetDays int) (int, bool) {
	if (resetDays != 30 && resetDays != 360) || now.Before(start) || !now.Before(start.Add(grantDays*24*time.Hour)) {
		return 0, false
	}
	return int(now.Sub(start) / (time.Duration(resetDays) * 24 * time.Hour)), true
}

// WindowEnd returns the exclusive end of window index, capped at the grant end.
func WindowEnd(start, end time.Time, index, resetDays int) time.Time {
	windowEnd := start.Add(time.Duration(index+1) * time.Duration(resetDays) * 24 * time.Hour)
	if windowEnd.After(end) {
		return end
	}
	return windowEnd
}

// Usage is Traffic counted against a User Subscription, split by direction.
type Usage struct {
	Tx int64
	Rx int64
}

// Total cannot overflow because every write rejects a Usage whose sum would.
func (u Usage) Total() int64 { return u.Tx + u.Rx }

func (u Usage) add(tx, rx int64) (Usage, error) {
	if tx > math.MaxInt64-u.Tx || rx > math.MaxInt64-u.Rx {
		return Usage{}, fmt.Errorf("subscription usage overflow")
	}
	next := Usage{Tx: u.Tx + tx, Rx: u.Rx + rx}
	if next.Rx > math.MaxInt64-next.Tx {
		return Usage{}, fmt.Errorf("subscription usage overflow")
	}
	return next, nil
}

func (u Usage) valid() bool {
	return u.Tx >= 0 && u.Rx >= 0 && u.Rx <= math.MaxInt64-u.Tx
}

// WindowUsage returns the usage and top-up stored for window index. A grant
// only keeps the window it was last written in, so any other window is empty.
func WindowUsage(grant *core.Record, index int) (Usage, int64) {
	if grant.GetInt("window_index") != index {
		return Usage{}, 0
	}
	used := Usage{Tx: storedBytes(grant, "used_tx_bytes"), Rx: storedBytes(grant, "used_rx_bytes")}
	return used, storedBytes(grant, "extra_bytes")
}

// WindowAllowance returns window index's base allowance, before top-ups. A
// window follows the Type's allowance until it is fixed, and a Type edit fixes
// every window in effect, so a window keeps the allowance it started with.
func WindowAllowance(grant *core.Record, index int, typeAllowance int64) int64 {
	if grant.GetInt("window_index") == index {
		if fixed := storedBytes(grant, "window_allowance_bytes"); fixed > 0 {
			return fixed
		}
	}
	return typeAllowance
}

// SetWindow replaces the grant's window state without saving the record.
func SetWindow(grant *core.Record, index int, used Usage, extra, allowance int64) {
	grant.Set("window_index", index)
	grant.Set("used_tx_bytes", used.Tx)
	grant.Set("used_rx_bytes", used.Rx)
	grant.Set("extra_bytes", extra)
	grant.Set("window_allowance_bytes", allowance)
}

// FixWindow stores typeAllowance as window index's base allowance unless the
// window already has one. It reports whether the grant needs saving.
func FixWindow(grant *core.Record, index int, typeAllowance int64) bool {
	if grant.GetInt("window_index") == index && storedBytes(grant, "window_allowance_bytes") > 0 {
		return false
	}
	used, extra := WindowUsage(grant, index)
	SetWindow(grant, index, used, extra, typeAllowance)
	return true
}

// GrantUsage is the Traffic counted across every window of the grant. Window
// rollover, top-ups and Type allowance edits do not reset it.
func GrantUsage(grant *core.Record) Usage {
	return Usage{Tx: storedBytes(grant, "grant_tx_bytes"), Rx: storedBytes(grant, "grant_rx_bytes")}
}

// storedBytes reads the decimal text byte counters; see the subscriptions
// migration for why they are not NumberFields.
func storedBytes(record *core.Record, field string) int64 {
	return int64(record.GetInt(field))
}

type State struct {
	Grant     *core.Record
	Type      *core.Record
	Window    int
	Used      Usage
	Extra     int64
	Base      int64
	Allowance int64
	Remaining int64
}

func Current(app core.App, userID string, at time.Time) (*State, error) {
	grants, err := app.FindRecordsByFilter("user_subscriptions", "user = {:user} && terminated_at = ''", "-starts_at", 0, 0, map[string]any{"user": userID})
	if err != nil {
		return nil, err
	}
	var grant *core.Record
	for _, candidate := range grants {
		if !at.Before(candidate.GetDateTime("starts_at").Time()) && at.Before(candidate.GetDateTime("ends_at").Time()) {
			grant = candidate
			break
		}
	}
	if grant == nil {
		return nil, nil
	}
	typ, err := app.FindRecordById("subscription_types", grant.GetString("subscription_type"))
	if err != nil {
		return nil, err
	}
	index, ok := WindowAt(grant.GetDateTime("starts_at").Time(), at, typ.GetInt("reset_days"))
	if !ok {
		return nil, fmt.Errorf("invalid subscription window for %s", grant.Id)
	}
	used, extra := WindowUsage(grant, index)
	base := WindowAllowance(grant, index, storedBytes(typ, "allowance_bytes"))
	if base <= 0 || extra < 0 || !used.valid() || !GrantUsage(grant).valid() || base > math.MaxInt64-extra {
		return nil, fmt.Errorf("invalid subscription allowance for %s", grant.Id)
	}
	allowance := base + extra
	return &State{Grant: grant, Type: typ, Window: index, Used: used, Extra: extra, Base: base, Allowance: allowance, Remaining: allowance - used.Total()}, nil
}

// WindowEndsAt is the exclusive end of the current Allowance Window.
func (s *State) WindowEndsAt() time.Time {
	return WindowEnd(s.Grant.GetDateTime("starts_at").Time(), s.Grant.GetDateTime("ends_at").Time(), s.Window, s.Type.GetInt("reset_days"))
}

// Queued returns the User's grant that starts after at and has not been
// cancelled, or nil when no grant follows the current one.
func Queued(app core.App, userID string, at time.Time) (*core.Record, error) {
	grants, err := app.FindRecordsByFilter("user_subscriptions", "user = {:user} && terminated_at = '' && starts_at > {:at}", "starts_at", 1, 0, map[string]any{"user": userID, "at": at.UTC().Format(types.DefaultDateLayout)})
	if err != nil || len(grants) == 0 {
		return nil, err
	}
	return grants[0], nil
}

func Allowed(app core.App, user *core.Record, at time.Time) (bool, error) {
	if !user.GetBool("subscription_required") {
		return true, nil
	}
	state, err := Current(app, user.Id, at)
	return err == nil && state != nil && state.Remaining > 0, err
}

// AddUsage persists a settled counter delta without changing lifetime User totals.
// The caller must run this in the same transaction as the cursor and totals.
func AddUsage(app core.App, userID string, at time.Time, tx, rx int64) (bool, error) {
	if tx < 0 || rx < 0 {
		return false, fmt.Errorf("negative usage")
	}
	state, err := Current(app, userID, at)
	if err != nil || state == nil {
		return false, err
	}
	used, err := state.Used.add(tx, rx)
	if err != nil {
		return false, err
	}
	grantUsed, err := GrantUsage(state.Grant).add(tx, rx)
	if err != nil {
		return false, err
	}
	SetWindow(state.Grant, state.Window, used, state.Extra, state.Base)
	state.Grant.Set("grant_tx_bytes", grantUsed.Tx)
	state.Grant.Set("grant_rx_bytes", grantUsed.Rx)
	if err := app.Save(state.Grant); err != nil {
		return false, err
	}
	return state.Remaining > 0 && state.Allowance-used.Total() <= 0, nil
}

var (
	ErrRescheduleNotCurrent = errors.New("only the current subscription can be rescheduled")
	ErrRescheduleFuture     = errors.New("a rescheduled subscription cannot start in the future")
	ErrRescheduleEnded      = errors.New("a rescheduled subscription must still be current")
	ErrRescheduleOverlap    = errors.New("a rescheduled subscription cannot start before the previous one expired")
)

// Reschedule moves the current grant's whole interval so it starts at start,
// and moves a queued grant by the same amount so the two stay back to back.
// Window usage, top-ups and base allowance follow to the window that covers
// now, so access does not change. The caller must run this in a transaction.
func Reschedule(app core.App, userID, grantID string, start, now time.Time) error {
	state, err := Current(app, userID, now)
	if err != nil {
		return err
	}
	if state == nil || state.Grant.Id != grantID {
		return ErrRescheduleNotCurrent
	}
	if start.After(now) {
		return ErrRescheduleFuture
	}
	index, ok := WindowAt(start, now, state.Type.GetInt("reset_days"))
	if !ok {
		return ErrRescheduleEnded
	}
	grants, err := app.FindRecordsByFilter("user_subscriptions", "user = {:user} && id != {:id}", "", 0, 0, map[string]any{"user": userID, "id": grantID})
	if err != nil {
		return err
	}
	oldStart := state.Grant.GetDateTime("starts_at").Time()
	shift := start.Sub(oldStart)
	var queued []*core.Record
	for _, grant := range grants {
		from := grant.GetDateTime("starts_at").Time()
		if from.After(now) && grant.GetDateTime("terminated_at").IsZero() {
			queued = append(queued, grant)
			continue
		}
		// Terminated grants were ended by an admin, often to replace a
		// mistaken grant, so the rescheduled grant may overlap them.
		if !from.Before(oldStart) || !grant.GetDateTime("terminated_at").IsZero() {
			continue
		}
		if start.Before(grant.GetDateTime("ends_at").Time()) {
			return ErrRescheduleOverlap
		}
	}
	SetWindow(state.Grant, index, state.Used, state.Extra, state.Base)
	moveGrant(state.Grant, shift)
	if err := app.Save(state.Grant); err != nil {
		return err
	}
	for _, grant := range queued {
		moveGrant(grant, shift)
		if err := app.Save(grant); err != nil {
			return err
		}
	}
	return nil
}

func moveGrant(grant *core.Record, shift time.Duration) {
	grant.Set("starts_at", grant.GetDateTime("starts_at").Time().Add(shift))
	grant.Set("ends_at", grant.GetDateTime("ends_at").Time().Add(shift))
}

// IsLowAllowance reports whether remaining is below percent of allowance.
// The threshold is rounded up so the comparison matches exact arithmetic
// without overflowing on large allowances.
func IsLowAllowance(remaining, allowance, percent int64) bool {
	threshold := allowance/100*percent + (allowance%100*percent+99)/100
	return remaining < threshold
}
