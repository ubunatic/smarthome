# 014 — Research least-privilege FRITZ!Box user permissions for parental controls

**Status**: Open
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

- [ ] Inspect AVM TR-064 security documentation for service `urn:dslforum-org:service:X_AVM-DE_HostFilter:1` required access rights.
- [ ] Create a restricted test user in FRITZ!Box without the "FRITZ!Box settings" checkbox.
- [ ] Run `make fritzbox-status` and `make fritzbox-extend` using the restricted user to observe whether the router returns `401 Unauthorized` / `500 Action Not Authorized` or succeeds.
- [ ] Document the minimum viable permission set and recommendations in this ticket.
- [ ] Conclude with a recommendation for whether a split-role app (Admin vs. Kid) is technically viable with FRITZ!OS permission boundaries.

