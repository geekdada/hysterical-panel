import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { Button, Dropdown, Label, Separator } from "@heroui/react";
import {
  ArrowRightFromSquare,
  ChartColumn,
  ChevronDown,
  Envelope,
  Gear,
  Person,
  Persons,
  ShieldCheck,
} from "@gravity-ui/icons";
import type { Key } from "react";
import { clearAuth, type Auth } from "~/api/auth";
import { settingsQueryOptions } from "~/api/queries";
import { LocaleToggle } from "~/components/locale-toggle";
import { ThemeToggle } from "~/components/theme-toggle";
import { defaultUsersListSearch } from "~/lib/users-list-search";
import { usePanelApiOrigin } from "~/lib/use-panel-api-origin";
import * as m from "~/paraglide/messages.js";

export function UserMenu({ auth }: { auth: Auth }) {
  const navigate = useNavigate();
  const pbAdminUrl = usePocketBaseAdminUrl(auth.user.role === "admin");
  const initial = auth.user.email.trim().charAt(0).toUpperCase() || "U";
  const roleLabel = auth.user.role === "admin" ? m.role_admin() : m.role_user();
  const itemClass =
    "h-7 rounded-md px-2 text-[13px] text-foreground transition-colors duration-150 hover:bg-surface-secondary data-[focus=true]:bg-surface-secondary data-[hovered=true]:bg-surface-secondary";
  const dangerItemClass =
    "h-7 rounded-md px-2 text-[13px] text-danger transition-colors duration-150 hover:bg-danger-soft data-[focus=true]:bg-danger-soft data-[hovered=true]:bg-danger-soft";
  const iconClass = "size-3.5 shrink-0 text-muted";

  function handleAction(key: Key) {
    if (key === "account") {
      navigate({ to: "/users/$userId", params: { userId: auth.user.id } });
      return;
    }
    if (key === "pb-admin") {
      window.open(pbAdminUrl, "_blank", "noopener,noreferrer");
      return;
    }
    if (key === "users") {
      navigate({ to: "/users", search: defaultUsersListSearch() });
      return;
    }
    if (key === "analytics") {
      navigate({ to: "/analytics" });
      return;
    }
    if (key === "invitations") {
      navigate({ to: "/invitations" });
      return;
    }
    if (key === "settings") {
      navigate({ to: "/settings" });
      return;
    }
    if (key === "sign-out") {
      void clearAuth().then(() => {
        window.location.href = "/login";
      });
    }
  }

  return (
    <Dropdown>
      <Button
        variant="ghost"
        size="sm"
        aria-label={m.nav_account_menu()}
        className="h-8 max-w-[220px] gap-1.5 rounded-lg px-1.5 pr-2 text-[13px] font-medium text-foreground transition-colors duration-150 hover:border-border hover:bg-surface-secondary"
      >
        <AvatarInitial value={initial} />
        <span className="min-w-0 truncate sm:hidden">{m.nav_account()}</span>
        <span className="hidden min-w-0 truncate sm:inline">{auth.user.email}</span>
        <ChevronDown className="size-3 shrink-0 text-muted" aria-hidden />
      </Button>
      <Dropdown.Popover
        placement="bottom end"
        className="min-w-64 rounded-lg border bg-surface p-1 shadow-none"
      >
        <div className="px-2 py-2">
          <div className="flex min-w-0 items-center gap-2">
            <AvatarInitial value={initial} />
            <div className="min-w-0">
              <div className="truncate text-[13px] font-medium text-foreground">
                {auth.user.email}
              </div>
              <div className="mt-0.5 text-[11px] leading-none text-muted">{roleLabel}</div>
            </div>
          </div>
        </div>
        <Separator className="my-1 bg-separator" />
        <Dropdown.Menu onAction={handleAction}>
          <Dropdown.Item id="account" textValue={m.nav_your_account()} className={itemClass}>
            <Person className={iconClass} aria-hidden />
            <Label className="truncate">{m.nav_your_account()}</Label>
          </Dropdown.Item>
          {pbAdminUrl && (
            <Dropdown.Item id="pb-admin" textValue={m.nav_pb_admin()} className={itemClass}>
              <ShieldCheck className={iconClass} aria-hidden />
              <Label className="truncate">{m.nav_pb_admin()}</Label>
            </Dropdown.Item>
          )}
          {auth.user.role === "admin" && (
            <Dropdown.Item id="users" textValue={m.nav_users()} className={itemClass}>
              <Persons className={iconClass} aria-hidden />
              <Label className="truncate">{m.nav_users()}</Label>
            </Dropdown.Item>
          )}
          {auth.user.role === "admin" && (
            <Dropdown.Item id="analytics" textValue={m.nav_analytics()} className={itemClass}>
              <ChartColumn className={iconClass} aria-hidden />
              <Label className="truncate">{m.nav_analytics()}</Label>
            </Dropdown.Item>
          )}
          {auth.user.role === "admin" && (
            <Dropdown.Item id="invitations" textValue={m.nav_invitations()} className={itemClass}>
              <Envelope className={iconClass} aria-hidden />
              <Label className="truncate">{m.nav_invitations()}</Label>
            </Dropdown.Item>
          )}
          <Dropdown.Item id="settings" textValue={m.nav_settings()} className={itemClass}>
            <Gear className={iconClass} aria-hidden />
            <Label className="truncate">{m.nav_settings()}</Label>
          </Dropdown.Item>
          <Separator className="my-1 bg-separator" />
          <Dropdown.Item
            id="sign-out"
            variant="danger"
            textValue={m.nav_sign_out()}
            className={dangerItemClass}
          >
            <ArrowRightFromSquare className="size-3.5 shrink-0 text-current" aria-hidden />
            <Label className="truncate">{m.nav_sign_out()}</Label>
          </Dropdown.Item>
        </Dropdown.Menu>
        <Separator className="my-1 bg-separator" />
        <div className="flex items-center justify-between gap-3 px-2 py-1">
          <span className="text-[13px] text-foreground">{m.nav_language()}</span>
          <LocaleToggle />
        </div>
        <div className="flex items-center justify-between gap-3 px-2 py-1">
          <span className="text-[13px] text-foreground">{m.nav_theme()}</span>
          <ThemeToggle />
        </div>
        <div className="mt-1 flex items-center justify-between gap-3 border-t border-separator text-[10px] px-2 pt-1.5 pb-0.5 text-xs leading-4 text-muted/80">
          <span className="font-mono tabular-nums">v{__APP_VERSION__}</span>
        </div>
      </Dropdown.Popover>
    </Dropdown>
  );
}

// Empty until known, so the menu never links to an address the deployment replaced.
function usePocketBaseAdminUrl(isAdmin: boolean): string {
  const origin = usePanelApiOrigin();
  const settingsQuery = useQuery({ ...settingsQueryOptions(), enabled: isAdmin });
  if (settingsQuery.isPending) return "";
  return settingsQuery.data?.pocketbase_admin_url || (origin && `${origin}/_/`);
}

function AvatarInitial({ value }: { value: string }) {
  return (
    <span className="grid size-5 shrink-0 place-items-center rounded-[5px] border bg-surface-secondary text-[11px] font-semibold uppercase text-foreground">
      {value}
    </span>
  );
}
