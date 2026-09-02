# 015 — Research editing/combining permissions on an existing FRITZ!Box user

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Security
**Related**: [014-research-least-privilege-fritzbox-user-permissions.md](014-research-least-privilege-fritzbox-user-permissions.md)

---

## 1. Problem & Motivation

Issue 014 concluded — live-verified against the real FRITZ!Box — that a *newly created* user
with only "Smart Home" checked authenticates to TR-064 but is denied (`606 Action Not
Authorized`) on `X_AVM-DE_HostFilter` actions, and closed as "least-privilege not viable" on
the reasoning that no other single checkbox is a plausible candidate for the undocumented `A`
right AVM's docs say should be sufficient.

Two things 014 did **not** test, which this ticket picks up:

1. **Editing an already-created user**, rather than only setting checkboxes at creation time —
   the user (human) specifically asked whether the FRITZ!Box web UI lets you go back into an
   existing account (e.g. `dev-agent-smarthome`) and grant it *additional* permissions after
   the fact, as opposed to deleting and recreating it. This should behave identically to
   creation-time checkboxes if FRITZ!OS treats rights as a live, editable set — but that's an
   assumption, not something 014 confirmed, and it matters operationally (can permissions be
   iterated on the same account, or does each attempt need a fresh user).
2. **Combining more than one non-admin checkbox at once.** 014 only tested "Smart Home" in
   isolation, reasoning that Voice/NAS/VPN are semantically unrelated to `HostFilter` and so
   not worth testing individually. It did not test whether the *combination* of all non-admin
   checkboxes together unlocks anything — unlikely given AVM's rights model is per-service, not
   combinatorial, but cheap to confirm empirically rather than assumed, especially since 014's
   own conclusion rests partly on "no combination left to try."

The user confirmed today, live in the FRITZ!Box 8.25 web UI, that the permission checkbox list
is exactly the same five as 014 documented — no hidden or additional checkbox exists beyond
what's already known:

- **FRITZ!Box settings**
- **Voice messages, faxes, FRITZ!App Fon and call list**
- **Smart Home**
- **Access to NAS content**
- **VPN**

So this ticket is not about discovering a new checkbox — it's about (a) confirming the
edit-existing-user mechanic works the way we assume, and (b) exhausting the *combination* space
(all four non-admin checkboxes at once) as the last empirically untested variable, to make
014's "not viable" conclusion fully airtight rather than resting on an assumption about
combinations.

## 2. Technical Specification / Questions to Investigate

> [!NOTE]
> **Strict Research Scope**, same as 014: no app code changes or redesign in this ticket.
> Reuse the `-role` flag and multi-role `~/.config/smarthome/fritzbox.json` support added
> during 014 (`internal/fritzbox/config.go`) — that plumbing already exists, this ticket is
> pure investigation using it.

1. **Can an existing FRITZ!Box user's permissions be edited in place?**
   - In the web UI (*System → FRITZ!Box-Benutzer*), open the existing `dev-agent-smarthome`
     user (created during 014) and check additional boxes, rather than creating a new user.
   - Confirm whether the UI allows this (it almost certainly does — FRITZ!OS user management
     is a standard edit form — but confirm rather than assume, and note anything surprising,
     e.g. a required re-login, a password reset, or a delay before the change takes effect).
2. **Does combining all four non-admin checkboxes together change the TR-064 result?**
   - With "FRITZ!Box settings" still unchecked, check **all** of: Voice messages/faxes/FRITZ!App
     Fon and call list, Smart Home, Access to NAS content, VPN.
   - Re-run `go run ./cmd/fritzbox status -role smarthome -ip 198.51.100.50` (credentials
     already in `~/.config/smarthome/fritzbox.json` under the `smarthome` role from 014).
   - Expected (per AVM's per-service rights model, not combinatorial): still `606`. If it
     instead succeeds, that's a significant, surprising finding worth its own follow-up —
     don't just note it, investigate which single checkbox in the combination was actually
     responsible by then removing them one at a time.
3. **If both (1) and (2) confirm 014's conclusion**, close this ticket as the final word on
   this line of investigation — don't leave the door ambiguously open for a third ticket to
   re-litigate the same question. If either produces a genuinely new/positive result, file a
   concrete follow-up implementation ticket for switching the app's production credentials to
   a least-privilege account.

## 3. Deliverables & Exit Criteria

- [ ] Edit the existing `dev-agent-smarthome` user in the FRITZ!Box web UI to add all
      remaining non-admin checkboxes (Voice/NAS/VPN, keeping Smart Home checked, "FRITZ!Box
      settings" still unchecked). Record whether the edit UI worked as expected.
- [ ] Re-run `go run ./cmd/fritzbox status -role smarthome -ip 198.51.100.50` against the
      updated account and record the real result (200/401/606 — exact response, not a guess).
- [ ] Update this ticket with the live result and a final recommendation.
- **Exit criteria**: either (a) a checkbox combination is found that grants `HostFilter`
  access without "FRITZ!Box settings", with a concrete recommendation to act on it, or (b) the
  combination also fails, in which case close this as confirmation that 014's "not viable"
  finding is exhaustive — no further checkbox permutations remain to test, and this line of
  research should not be reopened without a new FRITZ!OS version or a different mechanism.
