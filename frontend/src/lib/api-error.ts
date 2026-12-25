import * as m from "~/paraglide/messages.js";

const API_ERROR_MAP: Record<string, () => string> = {
  "account is disabled": () => m.error_account_disabled(),
  "email not verified": () => m.error_email_not_verified(),
  "invalid token": () => m.error_invalid_token(),
  "invalid auth": () => m.error_invalid_auth(),
  "passkeys are not configured": () => m.error_passkeys_not_configured(),
  "passkey authentication failed": () => m.error_passkey_auth_failed(),
  "active account required": () => m.error_active_account_required(),
  "password is required": () => m.settings_password_required(),
  "passwords do not match": () => m.settings_password_mismatch(),
  "password is too short": () => m.error_password_too_short(),
  "password is too long": () => m.error_password_too_long(),
  "password format is invalid": () => m.error_password_format_invalid(),
  "failed to change password": () => m.error_password_change(),
  "user not found": () => m.error_user_not_found(),
  "passkey not found": () => m.error_passkey_not_found(),
  "invalid body": () => m.error_invalid_body(),
  "invitations are disabled": () => m.error_invitations_disabled(),
  "node not found": () => m.error_node_not_found(),
  "invitation not found": () => m.error_invitation_not_found(),
  "invalid login credentials": () => m.error_invalid_login_credentials(),
  "failed to authenticate": () => m.error_failed_to_authenticate(),
  "no account matches this sign-in": () => m.error_no_account_for_oauth(),
  "failed to fetch oauth2 token": () => m.error_oauth_exchange_failed(),
  "failed to fetch oauth2 user": () => m.error_oauth_exchange_failed(),
  "this social account is linked to another user": () => m.error_oauth_linked_to_other_user(),
  "invalid or expired otp": () => m.error_email_code_invalid(),
  "too many attempts, please try again later with a new otp": () => m.error_email_code_too_many(),
  "the collection is not configured to allow otp authentication": () =>
    m.error_email_code_disabled(),
  "email sign-in is unavailable: smtp is not configured": () =>
    m.error_email_code_smtp_unavailable(),
  "the email is invalid or already in use": () => m.error_email_invalid_or_taken(),
  "not found": () => m.error_not_found(),
  "email sendouts are unavailable: smtp is not configured": () => m.error_email_smtp_unavailable(),
  "no users are active and verified": () => m.error_email_no_recipients(),
  "recipient must be active and verified": () => m.error_email_recipient_ineligible(),
  "recipient not found": () => m.error_email_recipient_ineligible(),
  "email sendout is cancelled": () => m.error_email_sendout_cancelled(),
  "email sendout has no pending recipients": () => m.error_email_nothing_to_cancel(),
  "subject must be between 1 and 200 characters": () => m.error_email_subject_invalid(),
  "subject cannot contain control characters": () => m.error_email_subject_invalid(),
  "email content is too large": () => m.error_email_content_too_large(),
  "content is too large": () => m.error_email_content_too_large(),
  "email_sendout_rate_per_minute must be between 1 and 600": () => m.error_email_rate_invalid(),
  "connected app name must be between 1 and 128 characters": () =>
    m.error_oidc_client_name_invalid(),
  "connected app name cannot contain control characters": () => m.error_oidc_client_name_invalid(),
  "connected app not found": () => m.error_oidc_client_not_found(),
  "redirect_uris must contain between 1 and 10 entries": () => m.error_oidc_redirect_uris_count(),
  "redirect uri must be an absolute https url, or http on a loopback host, with a lowercase ascii host and no spaces, fragment or credentials":
    () => m.error_oidc_redirect_uri_invalid(),
  "redirect uris must be unique": () => m.error_oidc_redirect_uris_duplicate(),
  "allowed_scopes must include openid and only contain openid or email": () =>
    m.error_oidc_scopes_invalid(),
  "oidc provider requires an https panel_backend_url_base and panel_frontend_url_base": () =>
    m.error_oidc_unavailable(),
  "invalid url": () => m.error_resource_link_url_invalid(),
  "title is too long": () => m.error_resource_link_title_too_long(),
  "unknown placeholder": () => m.error_automatic_email_unknown_placeholder(),
  "a placeholder was split by formatting; retype it as plain text": () =>
    m.error_automatic_email_split_placeholder(),
  "placeholders cannot be used inside links": () => m.error_automatic_email_placeholder_in_link(),
  "save a template before enabling": () => m.error_automatic_email_needs_template(),
  "threshold_percent must be between 1 and 99": () => m.error_automatic_email_threshold_invalid(),
  "recipients must be active and verified admins": () => m.error_traffic_report_recipient(),
  "choose at least one active and verified admin": () => m.error_traffic_report_no_recipient(),
  "time_zone must be an iana time zone": () => m.error_traffic_report_time_zone(),
  "automatic email not found": () => m.error_not_found(),
  "title is required": () => m.error_announcement_title_required(),
  "body is empty": () => m.error_announcement_body_empty(),
  "body is too large": () => m.error_announcement_body_too_large(),
  "editor content must be a json object": () => m.error_announcement_save(),
  "html and content must be sent together": () => m.error_announcement_save(),
  "a hidden announcement cannot be pinned": () => m.error_announcement_pinned_hidden(),
  "announcement not found": () => m.error_not_found(),
  "file is required": () => m.error_upload_failed(),
  "invalid upload": () => m.error_upload_failed(),
  "upload one file at a time": () => m.error_upload_failed(),
  "failed to save file": () => m.error_upload_failed(),
  "file is too large": () => m.error_upload_too_large(),
  "request entity too large": () => m.error_upload_too_large(),
};

export function localizeApiError(message: string): string {
  const trimmed = message.trim();
  if (!trimmed) return trimmed;
  // PocketBase capitalises API error messages and appends a period.
  const mapped = API_ERROR_MAP[trimmed.toLowerCase().replace(/\.$/, "")];
  return mapped ? mapped() : trimmed;
}
