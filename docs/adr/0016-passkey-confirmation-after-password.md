# Passkey Confirmation after password, without PocketBase MFA

A User who has Passkeys used to be refused password login outright, while email code and OAuth2 login still worked in one step. Password login now succeeds only after a Passkey Confirmation, matching mainstream sites. When the password is correct, the panel returns a short-lived confirmation handle instead of a token, and issues the token only after an assertion from one of that User's own Passkeys. Email code and OAuth2 login are unchanged. When passkeys are turned off for the deployment, password login no longer asks for a confirmation, so stored Passkeys cannot lock Users out.

## Considered Options

- **PocketBase built-in MFA.** Rejected. PocketBase has no passkey auth method, so the passkey step would have to be a custom method grafted onto its MFA flow. Its MFA also accepts any two different methods, so password plus email code would complete the login without a Passkey. Its settings live in `/_/`, where an admin can change or disable them without knowing the panel depends on them.

## Consequences

- No recovery codes. A User who loses their Passkeys signs in by email code or OAuth2 and removes the lost Passkey, or an admin removes it.
- Neither the User nor an admin can turn the confirmation off while the User has Passkeys.
- Only Passkeys whose RP ID matches the current `PANEL_WEBAUTHN_RP_ID` count. After the RP ID changes, old Passkeys can no longer assert, so they must not hold password login hostage.
