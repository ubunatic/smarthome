# 014 — Research least-privilege FRITZ!Box user permissions for parental controls

**Status**: Open — documentation research complete; live verification with a restricted test user still needed (must be done manually via the FRITZ!Box web UI, see §4.5; not blocked on future agent LAN access, only on someone doing the 10-minute manual UI step)
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Security
**Related**: [009-phase-2-fritzbox-kindersicherung-bonus-time.md](009-phase-2-fritzbox-kindersicherung-bonus-time.md), [011-go-fritzbox-tr064-bonus-time-client.md](011-go-fritzbox-tr064-bonus-time-client.md), [013-add-block-and-unblock-internet-access-controls.md](013-add-block-and-unblock-internet-access-controls.md)

---

## 1. Problem & Motivation

The application currently authenticates against the FRITZ!Box TR-064 interface using the `dev-agent` user account. This account possesses full administrative rights ("FRITZ!Box settings" / full admin privileges), which violates the principle of least privilege. If credentials stored on the phone are compromised or leaked, an attacker could alter router configuration, telephony, VPN, or network settings.

We want to investigate whether FRITZ!OS allows creating a restricted, least-privilege user account that is only permitted to manage parental controls (Kindersicherung) and view host status via TR-064 (`X_AVM-DE_HostFilter`), without granting full router administrative privileges.

## 2. Technical Specification / Questions to Investigate

### 2.1 FRITZ!OS User Permission Matrix
FRITZ!OS user management (*System -> FRITZ!Box-Benutzer*) offers standard permission checkboxes:
- **FRITZ!Box settings**: Full administration (currently enabled).
- **Voice messages, faxes, call list**: Telephony permissions.
- **Smart Home**: Smart home device control (AHA).
- **Access to NAS contents**: Storage read/write permissions.
- **VPN**: VPN connection rights.

### 2.2 Research Questions
> [!NOTE]
> **Strict Research Scope**: This ticket is strictly for research and feasibility findings. No app code changes or redesign work should be performed in this ticket. Findings will inform future implementation tickets if split-role apps or restricted modes are deemed feasible.

1. **TR-064 Service Permissions for `X_AVM-DE_HostFilter`**:
   - What specific right does AVM require to invoke `AddTicketTimeToHostEntryByIP`, `GetHostEntryByIP`, and `DisallowWANAccessByIP`?
   - Does unchecking "FRITZ!Box settings" and enabling only e.g. "Smart Home" or a specific subset still allow calling `X_AVM-DE_HostFilter` actions over TR-064?
   - Or does AVM categorize the `HostFilter` TR-064 service under the global "FRITZ!Box settings" administrative role?
2. **Feasibility of Role-Based Separation (Super-Admin vs. Restricted App)**:
   - Can a restricted user account be created that is cryptographically limited to *only* checking status and booking bonus time, without having the right to call `DisallowWANAccessByIP` or change router settings?
   - If yes, document how this could enable a future separation into:
     - Parent/Admin app: full control over power, media, internet blocking, and bonus time.
     - Child/Guest app: restricted to viewing remaining budget and self-booking allowed bonus time.
3. **FRITZ!OS Built-in vs Custom User Profiles**:
   - What default user profile templates exist in FRITZ!OS 8.25?
   - Can custom user groups or restricted API tokens be defined, or are we limited to the standard FRITZ!OS checkbox matrix?

## 3. Deliverables & Exit Criteria

- [x] Inspect AVM TR-064 security documentation for service `urn:dslforum-org:service:X_AVM-DE_HostFilter:1` required access rights.
- [ ] Create a restricted test user in FRITZ!Box without the "FRITZ!Box settings" checkbox. **Not done by the agent — see §4.3.** Requires the FRITZ!Box web UI; no TR-064 (or any documented AVM) API exists for account management, and blind-scripting the web UI's undocumented `data.lua` session/form flow against the family's live router was judged too risky to attempt without visual verification. Manual steps for the user are in §4.4.
- [ ] Run `make fritzbox-status` and `make fritzbox-extend` using the restricted user to observe whether the router returns `401 Unauthorized` / `606 Action Not Authorized` or succeeds. **Not run — blocked on the step above.** Exact commands are in §4.4.
- [x] Document the minimum viable permission set and recommendations in this ticket.
- [x] Conclude with a recommendation for whether a split-role app (Admin vs. Kid) is technically viable with FRITZ!OS permission boundaries — recommendation given in §4.5, but flagged as **documentation-based, not live-verified** (see Status below).

## 4. Findings (2026-09-03)

### 4.1 Environment used for this research

LAN access to the FRITZ!Box (`fritz.box`) was available in this session (confirmed via `ping` and reaching `https://fritz.box:49443/`), unlike an earlier session today that had no route to `198.51.100.0/24`. All live checks below were run directly against the production box using the existing full-admin `dev-agent` credentials from `~/.config/smarthome/fritzbox.json`. No settings were changed; only read (`GetHostEntryByIP`) actions and unauthenticated probe requests were issued.

### 4.2 Primary-source evidence: AVM's documented TR-064 user-rights model

AVM publishes the authoritative action-to-right mapping in **"FRITZ! TR-064 – First Steps"** (Version 59, 2025-08-06), `https://fritz.support/resources/TR-064_First_Steps.pdf`, §6.1 "Actions and User Rights". Key excerpts (fetched and read directly, not paraphrased from a secondary source):

> The following user rights are supported: no rights / configuration / phone contents and phone configuration / NAS contents and NAS configuration [...]
>
> C – Configuration
> A – restricted configuration for applications
> P – Phone contents and phone configuration
> N – NAS contents and NAS configuration
> H – Home automation contents and configuration
> – – No rights
>
> If a user is not authenticated, 401 ("Unauthorized") will be returned. If a user is authenticated but has not the needed rights, 606 ("Action not authorized") will be returned.

§6.1.34 "Service X_AVM-DE_HostFilter" lists the required right for **every** action in the service, including the three this project calls, as **`C or A`**:

| Action | User Rights |
|---|---|
| `AddTicketTimeToHostEntryByIP` | C or A |
| `GetHostEntryByIP` | C or A |
| `DisallowWANAccessByIP` | C or A |
| `GetWANAccessByIP` | C or A |
| (all other HostFilter actions) | C or A |

This was cross-checked live against the box's own SCPD document, `https://fritz.box:49443/x_hostfilterSCPD.xml` (fetched directly), which lists the same action/argument set (`AddTicketTimeToHostEntryByIP`, `GetHostEntryByIP`, `DisallowWANAccessByIP`, `GetWANAccessByIP`, `MarkTicket`, `DiscardAllTickets`, `GetFilterProfiles`, `GetFilterProfileByID`, `AddHostEntryToFilterProfile`, `GetTicketIDStatus`). The SCPD itself carries **no** access-right or permission annotation — TR-064 SCPD XML has no field for that; the rights table above (from the separate PDF) is the only place AVM documents it.

### 4.3 The open question: does FRITZ!OS 8.25's user-checkbox UI expose the "A" right?

This is the crux the ticket asks about, and it is **not settled by documentation alone**:

- `C` ("Configuration") unambiguously corresponds to the "FRITZ!Box settings" checkbox — the full-admin right `dev-agent` currently has.
- `A` ("restricted configuration for applications") is a **separate, narrower** right that AVM's own doc says is sufficient on its own (`C or A`) for HostFilter actions. Critically, the FRITZ!OS 8.25 *System → FRITZ!Box-Benutzer* checkbox matrix (§2.1 above: FRITZ!Box settings / Voice messages & faxes & call list / Smart Home / NAS access / VPN) has **no checkbox literally named "Apps" or "A"**. Whether any of the existing checkboxes (most plausibly "Smart Home", since that's the closest categorical fit for an app-scoped automation right) actually grants the `A` right server-side is undocumented in AVM's public TR-064 material.
- A secondary, non-authoritative data point from a 2023 IP-Phone-Forum thread found during this research claims that FRITZ!Box users **without** "FRITZ!Box Settings" checked cannot authenticate to the TR-064 SOAP interface at all (i.e., TR-064 access itself, not just HostFilter specifically, may be gated behind the full-admin checkbox in practice, regardless of the `C or A` grant documented for the service). This is a forum report, not an AVM primary source, and could not be corroborated against FRITZ!OS 8.25 specifically — it is flagged here as a reason for skepticism about the optimistic reading of §6.1.34, not as a settled fact.

**Net effect**: AVM's documentation establishes that a right *other than* full admin (`A`) is formally sufficient for the exact three actions this project needs. It does **not** establish whether that right is reachable through FRITZ!OS 8.25's actual user-creation UI, or whether TR-064 access as a whole requires the admin checkbox as a gate independent of the per-action right. This can only be resolved by the live test in the unchecked checklist item above.

### 4.4 Live baseline (control) test performed

To establish a working baseline before any restricted-user test, this session ran, against the real box with the existing full-admin `dev-agent` account:

```
$ make fritzbox-status
Host Status for Example TV (198.51.100.50):
  Profile ID:         filtprof8470
  WAN Access:         granted
  ...
```
→ `200 OK`, successful `GetHostEntryByIP` call, as expected for a full-admin (`C`) user.

An unauthenticated probe (no `Authorization` header) against the same SOAP endpoint/action returned `401`, confirming the documented "no auth → 401" behavior live:
```
$ curl -sk -X POST https://fritz.box:49443/upnp/control/x_hostfilter \
    -H 'Content-Type: text/xml; charset="utf-8"' \
    -H 'SoapAction: "urn:dslforum-org:service:X_AVM-DE_HostFilter:1#GetHostEntryByIP"' \
    --data '<...GetHostEntryByIP SOAP envelope...>'
401
```

**No restricted test user was created.** There is no TR-064 (or any other documented AVM) API for FRITZ!Box account management — confirmed by enumerating the full live `tr64desc.xml` service list, which has no user/account service. Creating one requires the FRITZ!Box web UI (`data.lua`), whose session/login and form-submission protocol is undocumented by AVM and would have to be reverse-engineered and scripted blind against the family's live production router with no way to visually confirm the resulting user's checkbox state before running write actions against it. Given this is shared home infrastructure, that was judged out of proportion to a research ticket and left for the user to do manually (2 minutes in the actual web UI) rather than scripted.

### 4.5 Manual steps for the user to complete the live verification

1. Open `https://fritz.box` (or `https://fritz.box`) in a browser, log in as an admin.
2. Go to **System → FRITZ!Box-Benutzer → Benutzer hinzufügen** (System → FRITZ!Box Users → Add User).
3. Create a user, e.g. name `dev-agent-restricted`, set a password.
4. In the permissions checkboxes, leave **"FRITZ!Box Einstellungen" / "FRITZ!Box settings" UNCHECKED**. Check only **"Smart Home"** (the closest candidate for the undocumented `A` right per §4.3) for this first test. Leave Voice/NAS/VPN unchecked.
5. Save.
6. From a machine with LAN access, point the CLI at the new user (either edit a copy of `~/.config/smarthome/fritzbox.json` with the new `user`/`pass`, or pass `-config` to point at a copy):
   ```
   go run ./cmd/fritzbox status -ip 198.51.100.50 -config /path/to/restricted-user-config.json
   ```
   or, after swapping `~/.config/smarthome/fritzbox.json` credentials temporarily:
   ```
   make fritzbox-status
   make fritzbox-extend
   ```
7. Observe the result:
   - **Success (200, real data)** → the "Smart Home" checkbox (or lack of any checkbox at all) grants the `A` right server-side; least-privilege via unchecking "FRITZ!Box settings" is confirmed feasible for these three actions.
   - **`401 Unauthorized`** → the restricted user's TR-064 session/digest auth itself is being rejected before rights are even checked — would corroborate the forum report in §4.3 that non-admin users can't reach TR-064 at all.
   - **`500` wrapping a SOAP fault with `<errorCode>606</errorCode>`** → authenticated but insufficient rights — the account has neither `C` nor `A`; try re-testing with each checkbox toggled individually (Smart Home, then each other one) to empirically map which UI checkbox (if any) actually grants `A` for HostFilter.
8. Delete the `dev-agent-restricted` test user afterward (or keep it, clearly labeled, if the answer is "yes, feasible" and it becomes the basis for a future least-privilege ticket). **Do not modify the existing `dev-agent` user's permissions** as part of this test.

### 4.6 Recommendation

Documentation-based conclusion, **pending the live test above**:

- AVM's own TR-064 rights table formally supports least-privilege for this project's exact use case: `GetHostEntryByIP`, `AddTicketTimeToHostEntryByIP`, and `DisallowWANAccessByIP` are all `C or A`, not `C`-only, meaning a non-full-admin right is *supposed* to be sufficient.
- However, whether FRITZ!OS 8.25's actual account-creation UI exposes a path to grant `A` without also granting `C` is unverified, and one credible (if non-authoritative) community report suggests restricted (non-"FRITZ!Box settings") users may not be able to authenticate to TR-064 at all in practice, which would make the split-role design in §2.2.2 (Parent/Admin app with `C`, Child/Guest app with `A`-only) **infeasible regardless of the per-action rights table**, purely due to a coarser access gate.
- **Recommendation**: worth pursuing — the downside (having to keep `dev-agent` as full-admin) is exactly today's status quo, so there is no regression risk in testing. Do the 10-minute manual test in §4.5 before opening any implementation ticket for a split-role app. If it succeeds, file a follow-up implementation ticket to formalize a `dev-agent-restricted` (or renamed) production account and switch the bonus-time/block-unblock code path to use it. If it returns 401/606 across every checkbox combination, close the split-role idea as not viable under FRITZ!OS 8.25 and keep `dev-agent` full-admin, documenting the residual risk (compromised credentials → full router control) as an accepted risk in `docs/` rather than re-attempting this research.

