package api

import (
	"errors"
	"slices"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/getkin/kin-openapi/openapi3"

	"hysterical-panel/internal/sendouts"
	"hysterical-panel/internal/trafficreport"
)

func (h *Handlers) getDailyTrafficReport(e *core.RequestEvent) error {
	settings, err := trafficreport.Load(h.app)
	if err != nil {
		return apis.NewBadRequestError("failed to load the daily traffic report", err)
	}
	return h.respondDailyTrafficReport(e, settings)
}

func (h *Handlers) updateDailyTrafficReport(e *core.RequestEvent) error {
	var in DailyTrafficReportUpdateRequest
	if err := e.BindBody(&in); err != nil {
		return apis.NewBadRequestError("invalid body", err)
	}
	settings, err := trafficreport.Update(h.app, trafficreport.Change{
		Enabled: in.Enabled, Language: in.Language, SendHour: in.SendHour,
		TimeZone: in.TimeZone, RecipientIDs: in.RecipientIDs,
	}, time.Now().UTC())
	if err != nil {
		return trafficReportError(err)
	}
	return h.respondDailyTrafficReport(e, settings)
}

// sendDailyTrafficReportTest works while the report is off so an admin can
// check it before switching it on.
func (h *Handlers) sendDailyTrafficReportTest(e *core.RequestEvent) error {
	var in DailyTrafficReportTestRequest
	if err := e.BindBody(&in); err != nil {
		return apis.NewBadRequestError("invalid body", err)
	}
	if !h.smtpEnabled() {
		return errSMTPUnavailable()
	}
	service := trafficreport.New(h.app, h.sendoutQueue, h.publicConfig.FrontendURL)
	sendout, err := service.SendTest(e.Auth, in.Language, in.TimeZone, time.Now().UTC())
	if err != nil {
		return trafficReportError(err)
	}
	return h.respondEmailSendout(e, sendout)
}

func trafficReportError(err error) error {
	for _, known := range []error{
		trafficreport.ErrInvalidLanguage, trafficreport.ErrInvalidSendHour, trafficreport.ErrInvalidTimeZone,
		trafficreport.ErrInvalidRecipient, trafficreport.ErrNoRecipient, trafficreport.ErrIncomplete,
	} {
		if errors.Is(err, known) {
			return apis.NewBadRequestError(known.Error(), nil)
		}
	}
	return apis.NewBadRequestError("daily traffic report request failed", err)
}

func (h *Handlers) respondDailyTrafficReport(e *core.RequestEvent, settings *core.Record) error {
	recipients, err := h.trafficReportRecipients(settings.GetStringSlice("recipients"))
	if err != nil {
		return apis.NewBadRequestError("failed to load admins", err)
	}
	return ok(e, DailyTrafficReportResponse{
		SMTPEnabled:    h.smtpEnabled(),
		Enabled:        settings.GetBool("enabled"),
		Language:       optionalString(settings.GetString("language")),
		SendHour:       settings.GetInt("send_hour"),
		TimeZone:       optionalString(settings.GetString("time_zone")),
		NextSendAt:     optionalString(settings.GetString("next_send_at")),
		AutoDisabledAt: optionalString(settings.GetString("auto_disabled_at")),
		Recipients:     recipients,
	})
}

func (h *Handlers) trafficReportRecipients(selected []string) ([]DailyTrafficReportRecipient, error) {
	ids := make([]any, len(selected))
	for i, id := range selected {
		ids[i] = id
	}
	var users []*core.Record
	err := h.app.RecordQuery("users").
		AndWhere(dbx.Or(dbx.HashExp{"role": "admin"}, dbx.In("id", ids...))).
		OrderBy("email").All(&users)
	if err != nil {
		return nil, err
	}
	out := make([]DailyTrafficReportRecipient, 0, len(users))
	for _, user := range users {
		recipient := DailyTrafficReportRecipient{
			ID: user.Id, Email: user.Email(),
			Eligible: sendouts.EligibleAdmin(user), Selected: slices.Contains(selected, user.Id),
		}
		if recipient.Eligible || recipient.Selected {
			out = append(out, recipient)
		}
	}
	return out, nil
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func describeDailyTrafficReportSchemas(schemas openapi3.Schemas) {
	languages := []any{"en", "zh-cn"}
	for _, name := range []string{"DailyTrafficReportUpdateRequest", "DailyTrafficReportTestRequest"} {
		schemas[name].Value.Properties["language"] = &openapi3.SchemaRef{Value: openapi3.NewStringSchema().WithEnum(languages...)}
	}
	response := schemas["DailyTrafficReportResponse"].Value
	// OpenAPI 3.1 spells nullable as a type list, and the enum must allow null.
	for _, name := range []string{"language", "time_zone", "next_send_at", "auto_disabled_at"} {
		response.Properties[name] = &openapi3.SchemaRef{Value: &openapi3.Schema{Type: &openapi3.Types{"string", "null"}}}
	}
	response.Properties["language"].Value.Enum = append(languages, nil)
	response.Properties["recipients"].Value.Items = &openapi3.SchemaRef{Ref: "#/components/schemas/DailyTrafficReportRecipient"}
}

func addDailyTrafficReportPaths(t *openapi3.T, ref func(string) *openapi3.SchemaRef, withAuth func(*openapi3.Operation), badRequest, smtpUnavailable *openapi3.ResponseRef) {
	op := func(id, summary, response, body string) *openapi3.Operation {
		o := &openapi3.Operation{
			OperationID: id, Summary: summary, Tags: []string{"automatic emails"},
			Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{Value: &openapi3.Response{
				Description: ptr(summary),
				Content:     openapi3.NewContentWithJSONSchemaRef(ref(response)),
			}})),
		}
		if body != "" {
			o.RequestBody = &openapi3.RequestBodyRef{Value: openapi3.NewRequestBody().WithRequired(true).WithJSONSchemaRef(ref(body))}
			o.Responses.Set("400", badRequest)
		}
		withAuth(o)
		return o
	}
	t.Paths.Set("/api/panel/daily-traffic-report", &openapi3.PathItem{
		Get:   op("getDailyTrafficReport", "Get the Daily Traffic Report settings", "DailyTrafficReportResponse", ""),
		Patch: op("updateDailyTrafficReport", "Update or switch the Daily Traffic Report", "DailyTrafficReportResponse", "DailyTrafficReportUpdateRequest"),
	})
	test := op("sendDailyTrafficReportTest", "Queue a report over the latest 24 whole hours to the calling admin", "EmailSendout", "DailyTrafficReportTestRequest")
	test.Responses.Set("503", smtpUnavailable)
	t.Paths.Set("/api/panel/daily-traffic-report/test", &openapi3.PathItem{Post: test})
}
