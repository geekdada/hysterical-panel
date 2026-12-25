# Hysterical Panel

A lightweight management panel for Hysteria 2 / AnyTLS nodes: user and node registry, traffic aggregation, subscriptions, and HTTP auth callbacks. Not a billing or node-deployment product.

## Language

**User**:
The person who can log into the panel and whose credential authenticates client connections to nodes. One record covers both; there is no separate account layer.
_Avoid_: Account, Client (for this meaning), Member, Operator (as the entity)

**Auth String**:
One of the User's node credentials, presented raw by Hysteria or hashed by AnyTLS when a client connects. Independent of panel login email and password; its AnyTLS hash is a derived lookup key, not a second credential.
_Avoid_: password (for node auth), API key, token, username, account name

**Current Auth String**:
The User's sole Auth String accepted for new Node Client Auth. Product APIs that expose or search `auth_string` always mean this value.
_Avoid_: active credential, latest key, primary Auth String

**Retired Auth String**:
An Auth String that no longer authenticates new connections but remains associated with its User so legacy Node Client IDs in Node statistics stay attributable. It can never become Current again.
_Avoid_: expired key, disabled credential, alias

**Node Client ID**:
The stable User ID returned by successful Node Client Auth and subsequently used by Nodes for Traffic, Online Device Count, Live, and Kick. It identifies the User without retaining their Auth String as the Node's accounting key.
_Avoid_: Auth String, credential, username, traffic key

**Status**:
Whether the User is `active` or `disabled`. A disabled User cannot log into the panel or start node connections, and their Traffic is not counted; an active User may also need a subscription to connect, unless they retain the legacy exemption.
_Avoid_: enabled, banned, suspended (as synonyms for this switch)

**Verified**:
Whether the User has completed email (or equivalent) confirmation. Required in addition to Status=`active` for the User to be usable.
_Avoid_: enabled, activated (as synonyms for Verified)

**Role**:
Whether the User is `admin` (manages the panel) or `user` (self-service only). Orthogonal to Status and Verified.
_Avoid_: permission level, tier, plan, operator, staff, member (as Role synonyms)

**Node**:
A Hysteria 2 or AnyTLS instance the panel knows how to call (traffic stats, kick) and that may call the panel for client auth. Soft-deleted Nodes remain Nodes for historical traffic attribution. The panel stores interface info only; it does not deploy or own the machine.
_Avoid_: Server, Instance, Endpoint, Proxy, Host (as the domain noun)

**Hysteria**:
The Hysteria 2 protocol / node software. In prose and UI copy always **Hysteria** (or **Hysteria 2** when the version matters); in code identifiers use `hysteria`.
_Avoid_: hysteria (in copy), Hy2 (as the product name)

**AnyTLS**:
The AnyTLS protocol / node software (the stats-and-http-auth fork the panel integrates with). In prose and UI copy always **AnyTLS**; in code identifiers use `anytls`.
_Avoid_: anytls (in copy), AnyTLS-Go (as the domain noun)

**Enabled** (Node):
Whether the Node participates in polling, User visibility, and kick fan-out. Orthogonal to Soft-deleted: a Soft-deleted Node is never treated as Enabled for those purposes.
_Avoid_: online, active (as synonyms for Enabled)

**Soft-deleted**:
A Node removed from the panel's active set but retained so historical traffic still attributes to it. Distinct from Enabled=false.
_Avoid_: destroyed, archived, offline, disabled (as the name for this state)

**Traffic**:
Aggregated tx/rx bytes attributed to a User on a Node over time (hourly/daily buckets and User totals). User totals remain cumulative even when subscription allowances reset; Traffic is not a monetary charge.
_Avoid_: bandwidth, transfer, consumption, metering

**Subscription Type**:
An admin-managed definition of a 360-day subscription's positive Traffic allowance and its 30-day or 360-day reset interval. An allowance change applies only to Allowance Windows that have not started yet, including later windows of current grants and queued grants. A window already in effect keeps its allowance. The interval cannot change once the Type has been granted, and a granted Type can be hidden but not deleted.
_Avoid_: tariff, product, price plan, tier

**User Subscription**:
A Subscription Type granted to a User for a particular 360-day interval. A User may have one current and at most one queued User Subscription; a queued grant starts at its scheduled time and never starts early because the current grant is exhausted or terminated.
_Avoid_: purchase, payment, User Status, Role

**Subscription Reschedule**:
An administrator's move of the current User Subscription's whole 360-day interval to a new start that is not in the future, keeping it current and after any earlier grant that expired on its own; it may overlap terminated grants. A queued User Subscription moves by the same amount, so the two stay back to back. Duration, used Traffic and top-ups in the current Allowance Window are unchanged.
_Avoid_: extend, renew, move start, shift

**Subscription Required**:
The User's permanent node-access policy once their first subscription is granted. New Users require a subscription from creation; preexisting Users retain a legacy exemption until their first grant, after which expiry or cancellation cannot restore it.
_Avoid_: migrated to metered, User Status, Verified

**Legacy Unmetered User**:
A preexisting User who has not yet been granted a subscription and may still connect without one, subject to Status and Verified. Their Traffic continues to accumulate in User totals without an Allowance Window.
_Avoid_: unlimited Subscription Type, free subscription

**Allowance Window**:
One 30-day or 360-day portion of a User Subscription in which tx and rx Traffic across Nodes share one allowance taken from the Subscription Type. The window's base allowance is the Type's allowance when the window starts and does not change while the window is in effect. Windows run from the grant's exact UTC start time; unused allowance does not carry forward, and delayed Collector polls may leave a negative remaining allowance after settlement.
_Avoid_: calendar month, billing cycle, cycle (it also gets used for a User Subscription), User lifetime Traffic

**Grant Usage**:
The tx and rx Traffic counted against one User Subscription across all of its Allowance Windows. Window rollover, Allowance Top-ups and Subscription Type allowance edits do not reset it.
_Avoid_: lifetime Traffic, window usage, total usage

**Allowance Top-up**:
An addition of a positive byte amount, entered for each top-up by an administrator or through the Management API, to the current Allowance Window without changing Traffic already used. Repeated additions accumulate until the window ends. Subscription Type allowance edits do not remove them.
_Avoid_: reset used Traffic, clear counters, renew subscription

**Online Device Count**:
The latest number of client instances reported by a Node for a Node Client ID. A User's count merges stable and legacy IDs and sums Enabled Nodes without deduplicating physical devices; a Node's total also includes unknown IDs.
_Avoid_: unique devices, physical devices, active streams, connections

**Collector**:
The background process that periodically reads each Enabled Node's traffic counters and online client-instance counts, recording Traffic deltas, Current Speed and the latest Online Device Count projection. Distinct from Live diagnostics, which are on-demand and not stored.
_Avoid_: scraper, syncer, meter, poller, importer

**Current Speed**:
Average tx/rx bytes per second over the Collector's most recent successful poll interval, for a Node or for one User on one Node. It is an interval average, not an instantaneous rate, and it is not Live. A User's Current Speed on a Node counts only Traffic that was counted, so a disabled User's speed is zero, and the User speeds on a Node add up to the Node's Current Speed. An unhealthy, disabled or Soft-deleted Node has zero Current Speed for itself and for every User on it.
_Avoid_: realtime speed, bandwidth, instantaneous rate, throughput

**Peak Speed**:
The highest combined (tx + rx) bytes per second recorded in any single Observation for a Node within a rolling window (1h or 24h). Unknown when the window has no Observations; unlike Current Speed, disabling a Node leaves past Observations in effect until they age out.
_Avoid_: max speed, maximum speed, top speed, burst speed

**Average Speed**:
The elapsed-time-weighted combined (tx + rx) bytes per second across a Node's Observations within a rolling 1h window. Unknown when the window has no Observations; missing intervals are omitted rather than counted as zero, and disabling a Node leaves past Observations in effect until they age out.
_Avoid_: mean speed, avg bandwidth, throughput

**Live**:
An on-demand, uncached diagnostic snapshot of current streams for a User or a Node, pulled from Nodes at request time. Not Traffic or Online Device Count; not persisted.
_Avoid_: realtime monitor, session log, online status (as the feature name), telemetry dump

**Kick**:
A best-effort request to Nodes to drop a User's already-established sessions, such as after disabling the User, rotating their Auth String, or exhausting their subscription. Clears existing sessions only; Status, Verified, and subscription access rules continue to block reconnects.
_Avoid_: ban, terminate, force logout, disconnect (as the feature name)

**Invitation**:
A reusable (or limited-use) code that may be required to register, depending on settings. Optional email on an Invitation is metadata or a mail target only, not an entitlement binding.
_Avoid_: invite link (delivery vehicle), coupon, referral, access code, voucher

**Registration Policy**:
The hierarchical rules that decide whether self-serve registration is allowed and whether an Invitation is required. The individual setting knobs are not separate domain nouns.
_Avoid_: signup mode, access mode, onboarding settings (as the domain noun)

**Node Client Auth**:
The panel's HTTP auth callback for Nodes deciding whether a client may connect. Hysteria and AnyTLS validate the Current Auth String through different lookup forms, then return the same stable Node Client ID. Distinct from panel login and from the Management API.
_Avoid_: webhook (as the feature name), AAA, login API, auth server

**Management API**:
An optional, default-absent external channel for systems to query or create Users, read Subscription Types, list and grant User Subscriptions, top up or end them, register, edit, enable, disable, test or soft-delete Nodes, and manage Announcements and Uploaded Files with a Bearer token. Distinct from panel login and Node Client Auth; when disabled it must not advertise itself.
_Avoid_: admin API, public API, provisioning API, service account API (as the product name)

**Connected App**:
An admin-registered site that signs Users in with their panel account through the panel's OpenID Connect provider. It holds a client secret and receives the User ID as `sub`, never the Auth String. Distinct from a Node Client, and from the OAuth2 providers the panel itself uses for panel login.
_Avoid_: Client (for this meaning), OAuth app, integration, relying party (as the product noun)

**Authorized App**:
A Connected App a User has approved, with the scopes approved. The panel remembers it so the consent page is skipped next time; the User or an admin can revoke it, which ends the app's tokens. Disabling or unverifying the User revokes every Authorized App on a best-effort basis; while the User stays unusable, every token is refused anyway.
_Avoid_: connection, linked app, OAuth link (that is a panel login link), session

**Passkey**:
A WebAuthn credential for panel login. It signs a User in on its own; for a User who has Passkeys, password login also requires a Passkey Confirmation. Distinct from Auth String and from Node Client Auth.
_Avoid_: security key (as the only name), biometric login, 2FA, MFA, WebAuthn (as the user-facing noun)

**Passkey Confirmation**:
The step after a correct password where a User who has Passkeys must use one of their own Passkeys before panel login completes. Only password login asks for it; email code and OAuth2 login do not. Only Passkeys registered for the panel's current address count. When passkeys are turned off for the deployment, password login no longer asks for it.
_Avoid_: verification (that is email verification), 2FA, MFA, second factor

**Recent Connection**:
A remembered client IP (no port) on a User from successful Node Client Auth. Capped and distinct from a full session log; ASN/country are enrichment at read time, not stored facts.
_Avoid_: connection history, session log, IP log (as the domain noun)

**Ignored Connection IP**:
A globally configured client IP that must not be recorded as a Recent Connection. Admin-managed; does not by itself block Node Client Auth.
_Avoid_: IP blocklist, banlist, deny list (as the name for this)

**Notification Channel**:
An admin-managed outbound destination for panel messages. A Notification Channel has no triggering logic; Monitors may reference zero or more Channels.
_Avoid_: provider, notifier, alert rule, webhook (as the broad feature name)

**Channel URL**:
The complete Shoutrrr configuration string for one Notification Channel, including its destination and any credentials. It is secret on read.
_Avoid_: endpoint, callback URL, token (as the complete configuration name)

**Channel Test**:
An explicit administrator-initiated verification delivery to one Notification Channel. It is neither a Notification Rule nor normal notification delivery.
_Avoid_: alert, rule run, manual message (as the feature name)

**Observation**:
A timestamped Collector poll interval for a Node, expressed as observed counted tx/rx bytes and elapsed time. Shared by Node Monitors, Peak Speed, and Average Speed; missing Observations mean unknown data rather than zero Traffic.
_Avoid_: sample (as the domain noun), metric row, Traffic bucket

**Monitor**:
An admin-configured condition with a severity and optional Notification Channels. A Node Monitor evaluates an Observation window for all Enabled Nodes or selected Nodes. A User Monitor evaluates the current User Subscription of every active, Verified User who has one.
_Avoid_: Notification Rule, Alert Rule, health check

**Low Allowance**:
A User Monitor condition met when the current Allowance Window's remaining amount is below a configured share of that window's allowance, top-ups included. An exhausted window is still Low Allowance.
_Avoid_: quota warning, exhausted (as the condition name)

**Expiring Subscription**:
A User Monitor condition met when the current User Subscription ends within a configured number of days and no queued User Subscription follows it.
_Avoid_: last cycle, expiring window, renewal reminder

**Alert**:
One Monitor's lifecycle for one Node or one User, from `firing` until it is `resolved` because the condition cleared, or `cancelled` by Monitor, Node, User or subscription lifecycle, or scope changes. Each firing transition is a new Alert, so a condition that clears and recurs produces two Alerts.
_Avoid_: Monitor, Notification, incident (as the domain noun)

**Notification**:
A single best-effort delivery of an Alert firing or recovery transition to one Notification Channel.
_Avoid_: Alert, message queue, reminder

**Notification Language**:
The language a Monitor selects for its automatic Notifications. An Alert snapshots it so firing and recovery Notifications use the same language.
_Avoid_: interface language, Channel language, locale (as the domain noun)

**Email Sendout**:
An administrator-initiated transactional email, composed once from the fixed service template in a chosen language and addressed to one User or to every User who is active and Verified. Recipients cannot unsubscribe.
_Avoid_: Notification, Broadcast, Announcement (that is shown in the panel, not mailed), Campaign, newsletter

**Sendout Recipient**:
One User addressed by an Email Sendout, carrying that User's own delivery outcome. A single-recipient Sendout has exactly one.
_Avoid_: Delivery, Notification, subscriber

**Automatic Email**:
A transactional email the panel sends on its own to one User when that User's current Allowance Window meets the condition of an enabled Automatic Email Kind. It goes to the User's current email only while the User is active and Verified, appears in Sendout history next to Email Sendouts, and cannot be unsubscribed from. It is independent of Monitors and Alerts.
_Avoid_: Notification, User Notification, Alert email, reminder

**Automatic Email Kind**:
One condition that triggers an Automatic Email, with its own on/off switch and Email Template. The kinds are Low Allowance Email, Allowance Exhausted Email and Allowance Restored Email.
_Avoid_: Monitor, notification type, rule

**Low Allowance Email**:
The Automatic Email sent each time the current Allowance Window's remaining amount drops below a configured share of the window's allowance, top-ups included. It can be sent again only after the remaining amount has risen back to that share or above. A drop that also exhausts the window sends only the Allowance Exhausted Email. Distinct from the Low Allowance Monitor condition, which notifies admins.
_Avoid_: quota warning, Low Allowance Alert

**Allowance Exhausted Email**:
The Automatic Email sent each time the current Allowance Window's remaining amount reaches zero or below.
_Avoid_: blocked email, over-quota notice

**Allowance Restored Email**:
The Automatic Email sent when an exhausted User has a positive remaining amount again, because of an Allowance Top-up or because a new Allowance Window started.
_Avoid_: renewal email, reset notice, available email

**Email Template**:
The administrator-edited subject and body of one Automatic Email Kind. It holds placeholders that the panel fills with the User's figures when it sends. A single template carries every language the email should show.
_Avoid_: Sendout (that is one composed message), layout, frame

**Daily Traffic Report**:
The one scheduled email that tells chosen admins, once a day, the Traffic of the last 24 whole hours: the total, every Node that carried Traffic and the ten Users with the most. Its content is fixed; an administrator picks the language, send time and recipients. A chosen recipient who is not an active, Verified admin when it is sent is skipped, and the report turns itself off when nobody is left. It appears in Sendout history but is not an Automatic Email, which goes to a User about that User's own allowance.
_Avoid_: newsletter, digest, Automatic Email, Email Sendout (as its name), summary email

**Resource Link**:
An administrator-curated pointer to an off-panel web resource, shown in the same admin-defined order to every User on their user page. Opening one goes through the panel, which counts the visit before sending the visitor on; anyone holding the link can open it without signing in.
_Avoid_: Bookmark, Shortcut, External Link, Quick Link

**Announcement**:
A rich-text article, written by an administrator or sent through the Management API, published inside the panel for every User who can sign in to read. It is never mailed, and its publish time is when it was created.
_Avoid_: Notice, Post, Bulletin, Email Sendout (that is mailed)

**Pinned Announcement**:
An Announcement the administrator has chosen to list on every User's user page, newest first. Several can be pinned at once, and a hidden Announcement can never be pinned.
_Avoid_: Highlighted, Featured, Sticky

**Uploaded File**:
A file stored in the panel that anyone holding its address can download without signing in. An Announcement may show or link to it, but does not own it: the file outlives the Announcement.
_Avoid_: Attachment (implies the Announcement owns it), Asset, Media
