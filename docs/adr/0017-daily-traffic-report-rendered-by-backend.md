---
status: accepted
---

# Render the Daily Traffic Report in the backend from a fixed template

The Daily Traffic Report is composed by the backend from built-in English and Chinese templates. Administrators choose the language, recipients and send time, but cannot edit the content. This is a second exception to ADR-0008, and unlike the one in ADR-0014 the backend also owns the email frame here. The report is two tables whose rows change every day, it is sent when no browser is open, and the placeholders of ADR-0014 can only replace text, not produce rows.

## Considered options

- An editable template like Automatic Emails. We rejected it because it would need a repeating-row syntax inside the editor, validated against broken markup, for a report whose layout nobody asked to change.
- Sending directly over SMTP. We rejected it. A report is queued as an Email Sendout marked automatic, so it shares the rate limit, delivery history and manual resend from ADR-0008. A resend delivers the stored report and does not recalculate it.

## Consequences

- The frame exists twice, in the frontend for composed mail and in the backend for reports. A visual change to one has to be repeated in the other.
- Recipients are stored by User and checked when the report is queued and again when it is delivered. Anyone who is not an active, Verified admin at that moment is skipped but stays chosen. When nobody is left at the send time, the report turns itself off and an administrator has to turn it on again.
- The report covers the 24 whole hours before the send time because Traffic is stored per hour. In time zones with a half-hour offset the period therefore starts and ends on the half hour.
- A report missed by more than five minutes is not sent later. The next one goes out at its usual time.
