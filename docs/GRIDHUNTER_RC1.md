# GridHunter 26.11.9 GH RC1 — source candidate

Status: SOURCE CANDIDATE ONLY. No release, binary, full build, deployment or integration acceptance. Actions quota exhausted per owner; no CI wait. Production branch unchanged.

Base: official v26.11.9 (676eaf66f8f05d4d558ee7a74b4736623d3feeb9). Chosen to retain legacy configuration support while decoupling the December main migration. This branch does not yet include the previous GH keepalive extension or its allowed-network relaxation. Do not substitute this binary for existing GH production core until a compatibility decision is made.

## Changes
- e8b71fc: XHTTP splitConn.Close returns reader error correctly; c012b92: regression tests.
- 7639c56: exact-context backports of upstream #7413 (XHTTP/3 UDP socket cleanup), #7395 (HTTPUpgrade close on failure), #7511 (buffered HTTPUpgrade data), #7431 (compress v1.20.4 and upstream checksums), #7442 (immutable DNS cache record replacement). The dependency security claim is from upstream commit, not an independent vulnerability assessment.
- 9f50fe0: HTTPUpgrade buffered-response, buffered-server-data, net.Pipe pass-through tests.
- All commits request [skip ci]. No Actions results claimed.

## Evidence
- Go 1.23.2 local, standard-library-only reproductions: XHTTP close errors before 3/4 PASS, after 4/4 PASS; HTTPUpgrade corrected read logic 3/3 named tests PASS, with response buffers 1/4/4096 and zero-length reads. HTTPUpgrade source fragment adapted to use standard-library errors/net; not full Xray package execution. DNS/QUIC/dependency runtime tests NOT RUN.
- API comparison verified exact patch contexts before write and seven changed files for the atomic backport. No claim of compile compatibility.
- Stable v26.11.9 still had the same XHTTP close error; correction to prior report recorded in experimental branch.

## Release gates
- Build pinned source with Go 1.27 and verified module dependencies on isolated lab. Run focused package tests and race tests, then full suite.
- Validate actual GridHunter server configurations and existing client feeds using exact candidate binary; include VLESS/RAW, XHTTP, Hysteria, mixed-version tests, routing and accounting.
- Confirm whether existing GH server-only keepalive settings are deployed and needed. Old extension cannot be blindly copied due to protobuf field 30 collision and upstream restrictions. Keep existing production binary and branch for rollback.
- No automatic installation, version-tag publication, release catalog change or production rollout.
