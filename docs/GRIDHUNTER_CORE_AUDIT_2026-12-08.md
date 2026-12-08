# GridHunter Core upstream audit — 2026-12-08

Status: PARTIAL. Static audit and isolated regression completed; full build, integration and production acceptance NOT RUN. CI is not a release gate for continuing the audit because the owner reports exhausted Actions quota. No production changes.

## Pinned revisions

- Existing GH branch gridhunter/26.7.28-mux-ka: 3610e4b87bfcaa1c8b39ce7b49fb024bb3376305 (unchanged).
- Common upstream base: 5ca6f4b7d4dc20a881d4330e498892697627ec0c.
- Official latest non-prerelease v26.11.9: 676eaf66f8f05d4d558ee7a74b4736623d3feeb9; 195 upstream commits since base. Clean baseline gridhunter/baseline-26.11.9.
- Upstream main: a352b7807651abd31eb14f02306c0b2a1314d010; 250 commits since base, 55 after release.
- Experimental fixes: 09be4d611a6ad9ad646b602eccbcde7bedf30669 and 8fef492fcf39e7dd7d6ad260fcbe06ca61cf5219.
- Full 250 commit subjects retrieved through three paginated compare API calls (100/100/50). This is a metadata-level review, not a line-by-line review of every diff.

## Compatibility decisions

Prefer official v26.11.9 as the first server-side comparison baseline, not the December main for immediate rollout. Both are test candidates only. Stable source retains single-entry VLESS/VMess vnext, Trojan servers and top-level mux. Main removes legacy nested proxy outbound schemas (#7505) and ignores legacy mux (#7364). Do not globally switch feed format while old clients are deployed. First verify the exact installed runtime and generated configs. A compatibility bridge must preserve authentication, routing, traffic accounting and reject ambiguous or unsupported inputs; no blind default rewrites.

Verified GridHunter Panel main paths:
- backend/internal/configgen/xray/client_feed.go emits vnext/servers and top-level mux from client_mux.
- backend/internal/configgen/xray/generator.go emits vnext/servers and top-level mux for server outbounds.
- backend/internal/configgen/xray/xhttp.go canonical XHTTP extra mapping targets 26.7.28.
- docs/XRAY_SCHEMA_AUDIT.md describes GH server-only muxKeepAliveSecs and muxKeepAliveBytes; current actual deployment usage unknown.
- backend/internal/configgen/xray/xray_binary_integration_test.go has opt-in XRAY_BIN parser tests (seven representative server inbound combinations). Extend test coverage to server outbounds, full client feed, routing, stats, mixed versions before rollout.
- backend/internal/servicecatalog/xray/releases.json static catalog currently lists v26.7.28 and older. No catalog change until acceptance.
- backend/cmd/gridhunter-agent/xray_stats.go invokes xray api statsquery. Upstream stats_query.go and app/stats/command/command.proto have identical blob SHA at original base and December main. CLI/schema compatibility supported by static evidence only; counter behavior and accounting NOT RUN.

Android main:
- docs/XRAY_CORE_BUILD.md pins official 26.7.28, Go 1.26.4, AndroidLibXrayLite binding.
- app/src/main/java/com/gridhunter/vpn/XrayConfigBuilder.kt emits legacy vnext in local builders; canonical feed is consumed directly.
- Do not replace AAR without separately verifying binding, toolchain, all ABIs and tests.

Windows Wintun main:
- docs/XRAY_CORE_ALIGNMENT.md and src-tauri/src/xray_core.rs pin 26.7.28. Version guard rejects another runtime; feed schema negotiation absent. Separate release required for client migration.

## GH patch and defect

Old GH patch touches inbound allowed-network restriction, Mux worker, splitConn, hub, proto and JSON configuration. Do not blindly cherry-pick: upstream h2Params occupies proto tag 30; main removed common/mux/server.go and moved Multiplex. Need decide whether to retain feature based on authorized deployment usage and measured idle-session regression. Existing production branch remains intact. No port attempted in this phase.

XHTTP splitConn.Close: upstream main returns writer error even when only reader close failed. Fixed in experimental branch; Reinspection of the pinned v26.11.9 source confirmed the identical defect; the earlier claim that it was already fixed in that release was incorrect. The correction is now backported to gridhunter/26.11.9-gh-rc1. Independently reconstructed standard-library-only isolated test run under local Go 1.23.2: unpatched 3/4 PASS (reader FAIL), fixed 4/4 PASS. Not a full source checkout or package test. No evidence of effect on previously observed production connectivity.

## Priority upstream changes reviewed by subject

XHTTP #6665 race, #6632 HTTP/2 replay after GOAWAY, #6694 WaitReadCloser race, #7413 UDP socket leak; Routing API #6678; Observatory CPU #6669; Windows WSARecv #6743; Hysteria #7119 cancellation, #7172 stalled writes; Geodata #6867 memory; DNS #7442 cache; HTTPUpgrade #7511 data loss; dependency security #7431. All included in December base; verify runtime impact separately. Other compatibility changes include native TCP/IP stack (#7130), changed default TLS root CA behavior (#7105), Mux rewrite (#7364), flat schema (#7505). No claims of full diff or vulnerability verification.

## Acceptance / stop gates

1. Obtain verified official stable binaries (release asset SHA256) or compile pinned sources with required Go 1.27 on isolated lab. Do not deploy.
2. Run existing Panel XRAY_BIN tests against current GH, stable and experimental binaries. Validate generated legacy and new outbound formats separately, check client feed on both client generations.
3. Smoke VLESS RAW/REALITY, XHTTP TLS/REALITY, Hysteria where used; compare traffic accounting, routing, DNS, auth, rollback and resource use on owned test systems.
4. Only retain or migrate GH-specific changes with evidence. Decide stable server update independently of client upgrades; December main requires explicit schema migration strategy.
5. Release only after runtime acceptance and explicit production approval.

Environment blocker: local Go 1.23.2; upstream requires Go 1.27. Git clone DNS lookup for github.com failed. GitHub API reads/writes work. No full build, no binary artifact, no CI wait, no Panel/Agent/client changes. Official release asset ZIP hashes observed via API: linux-amd64 b651f7e1d9966ee2c1b1ee1bf8b52c72771824d3065dce96bbc8bcc19ed95f82; linux-arm64 64ed6858982a7f5eb85d88b811089063bd4f17561f4c8f44e0f1dc8e6f6430be. These are expected archive digests, not locally verified downloads.
