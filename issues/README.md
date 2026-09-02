# Issues

| # | File | Title | Status |
|---|------|-------|--------|
| 001 | [001-product-roadmap-mockups-dev-plan-tech-research.md](001-product-roadmap-mockups-dev-plan-tech-research.md) | Product roadmap: mockups, dev plan, tech research | Open |
| 002 | [002-phase-1-turn-off-example-tv-lg-webos-tv.md](002-phase-1-turn-off-example-tv-lg-webos-tv.md) | Phase 1: turn off Example TV (LG webOS TV) | Open — paused for today. Two real bugs found and fixed on-device (crash, then |
| 003 | [003-standalone-host-side-cli-to-turn-off-example-tv.md](003-standalone-host-side-cli-to-turn-off-example-tv.md) | Standalone host-side CLI to turn off Example TV (Go) | Closed |
| 004 | [004-add-play-pause-button-to-pause-device-playback.md](004-add-play-pause-button-to-pause-device-playback.md) | Add play/pause button to pause device playback | Closed |
| 005 | [005-add-explicit-connection-and-handshake-timeouts-to-okhttptvsocket.md](005-add-explicit-connection-and-handshake-timeouts-to-okhttptvsocket.md) | Add explicit connection and handshake timeouts to OkHttpTvSocket | Open |
| 006 | [006-research-feasibility-turn-on-example-tv-wake-on-lan.md](006-research-feasibility-turn-on-example-tv-wake-on-lan.md) | Research feasibility of turning on Example TV (Wake-on-LAN / WoL) | In Progress |
| 007 | [007-research-launching-ard-app-and-playing-tagesschau-streams.md](007-research-launching-ard-app-and-playing-tagesschau-streams.md) | Research launching ARD app and playing Tagesschau streams | Resolved |
| 008 | [008-add-tagesschau-and-ard-launcher-buttons.md](008-add-tagesschau-and-ard-launcher-buttons.md) | Add Tagesschau and ARD launcher buttons to Android app and Go CLI | Closed |
| 009 | [009-phase-2-fritzbox-kindersicherung-bonus-time.md](009-phase-2-fritzbox-kindersicherung-bonus-time.md) | Phase 2: FRITZ!Box Kindersicherung bonus-time booking client & UI | In Progress |
| 010 | [010-fix-tagesschau-launcher-404.md](010-fix-tagesschau-launcher-404.md) | Fix Tagesschau launcher button (returns 404 in ARD app) | Open |
| 011 | [011-go-fritzbox-tr064-bonus-time-client.md](011-go-fritzbox-tr064-bonus-time-client.md) | Go client & CLI for FRITZ!Box bonus time (+45m) via TR-064 | Closed |
| 012 | [012-add-refresh-button-and-periodic-refresh-for-fritzbox-budget.md](012-add-refresh-button-and-periodic-refresh-for-fritzbox-budget.md) | Add manual refresh button and periodic auto-refresh for FRITZ!Box budget | Closed |
| 013 | [013-add-block-and-unblock-internet-access-controls.md](013-add-block-and-unblock-internet-access-controls.md) | Add block and unblock internet access controls via TR-064 | Closed |
| 014 | [014-research-least-privilege-fritzbox-user-permissions.md](014-research-least-privilege-fritzbox-user-permissions.md) | Research least-privilege FRITZ!Box user permissions for parental controls | Closed — live-verified. A restricted user with only "Smart Home" checked authenticates to TR-064 successfully but is denied `606 Action Not Authorized` on `X_AVM-DE_HostFilter` actions. FRITZ!OS 8.25's UI does not expose the `A` right independently of "FRITZ!Box settings" for this service — least-privilege via the checkbox matrix alone is not viable. See §4.7. |
| 015 | [015-research-editing-combining-permissions-on-an-existing-fritz-box-user.md](015-research-editing-combining-permissions-on-an-existing-fritz-box-user.md) | Research editing/combining permissions on an existing FRITZ!Box user | Closed — live-verified, not viable. Editing an existing user's permissions works fine (no recreation needed), but checking all four non-admin boxes together still returns `606 Action Not Authorized` on `HostFilter`. This exhausts the FRITZ!OS 8.25 checkbox space; 014's "not viable" conclusion is now airtight. See §4. |
