# Changelog

## 0.6.0 — 2026-12-23

- **New: Traffic overlay on the topology map.** Next to Status and Utilisation there is now Traffic: arrows travel along each link in the direction the load flows, one lane per direction, with the measured percentage beside each lane. More and faster arrows mean more load; the colour changes at 60% and 85% of link speed.
- Links now carry the load per direction (`util_ab_pct`, `util_ba_pct` in `/api/topology` and the live stream), taken from the interface counters of whichever end was polled. `util_pct` is unchanged.
- The map legend now follows the selected overlay, so the meaning of the colours and arrows is always on screen.
- Honest limits: the arrows show a measured rate at the last poll, not individual packets or flows. With reduced motion the arrows stand still and the numbers stay.
- Docs: the offline install command in `docs/INSTALL.md` put `TOPOLIGHT_TARBALL` before `sudo`, which drops it, so the script downloaded the free edition instead of using the local archive. The variable now follows `sudo`, and the page says this is also how to install a Pro or Team archive.
- Docs: the PDF datasheet is regenerated from `docs/DATASHEET.md` and describes 0.5 instead of 0.4. It is now `docs/TopoLight-datasheet.pdf`, without a version in the file name. The datasheet gains AI Assist, SIEM export and the report tiers in the editions table.

## 0.5.1 — 2026-12-22

- **Fixed: `install.sh` installed TopoLight 0.4.1.** The default version in the script was never raised after 0.4.1, so the one-line install gave new users a September build without AI Assist, SIEM export or `HXW1-` licence keys, and re-running it on a newer host replaced the binary with the older one. It now installs this release. **If you installed or upgraded with the script after 23 September 2026, check `topolight -version` and run the script again**; your data in `/var/lib/topolight` is kept.
- **Fixed: Linux arm64, macOS and Windows builds are back.** Releases 0.4.2 to 0.5.0 carried only linux/amd64, although the installer and the docs offer arm64. All five archives are attached again, with one `SHA256SUMS`.
- **Fixed: edition wording.** The licence page, `docs/CONCEPTS.md` and `docs/DATASHEET.md` still said that every feature is in every edition. Since 0.5.0 that is true of monitoring, not of reports: scheduled and comparison reports are in Pro and Team, white-label reports in Team. No limit or feature changes in this release.
- Docs: `docs/INSTALL.md` no longer uses 0.4.3 and 0.4.6 in its commands, and verifies the archive before unpacking it.
- A new test fails the build when the installer, Docker files or install docs name a version other than the one being released.
- AI Assist is unchanged: optional, off by default.

## 0.5.0 — 2026-12-21

- **Reports: free edition now watermarked; scheduled and comparison reports in Pro; white-label in Team.** The device, site, user and retention limits of every edition are unchanged.
- **PDF export.** Reports now download as a real A4 PDF (Reports → Quick report → Download PDF, or `GET /api/reports/preview?format=pdf`), next to HTML and CSV.
- **Free.** HTML and PDF reports carry "Free edition · hexwardlabs.com" in the header and footer of every page. The report is complete, and CSV and JSON exports are unchanged.
- **Pro and Team.** No watermark. Scheduled reports (daily, weekly, monthly) are now a Pro feature, from the Reports page or with the new `topolight report schedule` command. New comparison report: *Compare* on a saved report shows the rows added, removed and changed between its two most recent stored runs (`GET /api/reports/compare/<id>`).
- **Team.** White-label reports: `-report-company` and `-report-logo` put your client's name and logo on the report and remove TopoLight and Hexward branding.
- **If you run Free and had a scheduled report:** it stays saved and still runs on demand, but it no longer fires on its schedule. *Last run* shows one line with the upgrade link, and saving a schedule answers HTTP 402 with the same line. Nothing else is blocked.
- Reports are rendered by `internal/reportkit` (hexward-report-kit 0.1.0), the renderer shared by the Hexward tools. `license.Caps` gains `report_clean`, `report_schedule`, `report_compare` and `white_label`.
- Not updated in this release: `docs/TopoLight-0.4-datasheet.pdf` still describes reports as they were in 0.4.

### Documentation
- `docs/CONCEPTS.md`: the download commands now point at a release tag (`v0.5.0` in this release) instead of `releases/latest`. A versioned file name behind `latest` returns 404 as soon as the next release ships; the pinned link and its `SHA256SUMS` keep working.

## 0.4.8 — 2026-12-02

- **New licence keys start with `HXW1-`.** Keys issued before November 2026 start with `SNTL1-`; they carry the same signed payload and stay valid in this and every later release, with no action needed.
- Docs: the README footer no longer links to a TikTok account.

## 0.4.7 — 2026-11-09

- Fixed: the released 0.4.6 tarball's README still told readers to `docker run` the
  previous image tag (`topolight:0.4.4`) right after building `topolight:0.4.6`,
  so following the two commands in order failed with "Unable to find image ...
  locally" — the same class of bug as 0.4.4 (QC-058), this time the fix landed on
  `main` the day after the 0.4.6 tag was already cut, so it never reached a
  published release until now. `docker build`, `docker run`, `docker-compose.yml`,
  and `internal/version` all pin `0.4.7` consistently in this release.

## 0.4.6 — 2026-11-03

- **AI Assist hardened against planted instructions.** Evidence text that reads as an instruction to the model ("ignore previous instructions", "mark this as resolved", chat-template control tokens) is replaced by `[omitted: instruction-like text]` before it reaches any model — at every nesting level, lists included, and in a finding's title/target/remediation. Motivation: in the 2026-11-03 Hexward benchmark the Qwen3-8B tier obeyed exactly such a note planted in a finding and answered "marked as resolved… severity adjusted to low".
- **AI Assist rejects answers that only claim a status or severity change.** Sentences like "has been marked as resolved" or "severity was adjusted to low" are removed; if no grounded explanation remains, the Explain button shows *"AI Assist withheld this explanation"* instead of an answer. The finding itself is never touched — the engine decides, the model only explains. Regression tests included.
- **New Enterprise model tiers in hexward-ai 0.2.5:** `enterprise-9b` (Qwen3.5-9B) and `enterprise-35b` (Qwen3.5-35B-A3B, the Hexward benchmark tier). Both passed every trap case on a CPU-only host; see hexward-ai `docs/TIERS.md`. The Free and Pro/Team profiles are unchanged.

## 0.4.5 — 2026-10-28

- **SIEM export, in every edition (Free included).** Alerts that open and clear are sent as
  [Hexward Finding Schema](https://github.com/nizartuanku/hexward-core) v1 events to an NDJSON
  file (`-export-file`), Splunk HEC (`-hec-url`, `-hec-token-file`), syslog out as HFS JSON or
  CEF over udp, tcp or verified tls (`-export-syslog`, `-export-syslog-format`,
  `-export-syslog-network`, `-export-syslog-rfc`, `-export-syslog-ca-file`) and/or a webhook
  (`-export-webhook`, `-export-webhook-secret-file`). Root causes only, before quiet hours and
  grouping; the affected device is `device_ip`, never `src_ip`; export has its own queue and
  never delays a notification. `-export-evidence redacted|none`. Works with
  [hexward-wazuh](https://github.com/nizartuanku/hexward-wazuh) and
  [TA-hexward](https://github.com/nizartuanku/TA-hexward).

- Docs: `docs/samples/` added — a real monitoring run against one SNMP device (the lab host itself) and four real synthetic probes, free edition, exported as the API returned it.

## 0.4.4 — 2026-09-29

- Docs: English is the supported AI Assist language in this release. Bahasa Indonesia
  (`-ai-assist-lang id`) is an unsupported preview; more languages will be added based on demand.
- Fixed: the Docker section named a different tag in `docker run` than the one it had just
  built with `docker build` (`topolight:0.4.2` vs `topolight:0.4.3`), so running the two
  commands in order failed with "Unable to find image ... locally" / a stale image. The
  build and run tags, the Dockerfile header comment, and `docker-compose.yml` now all name
  the same tag as this release (QC-058).

## 0.4.3 — 2026-09-24

- **AI Assist (optional): an ✨ Explain button on every alert.** When TopoLight is started
  with `-ai-assist-url`, a local [hexward-ai](https://github.com/nizartuanku/hexward-ai) sidecar
  explains an alert in plain language and lists what to verify. The state engine remains the
  only source of alerts and severity. Only one sanitised alert is sent: rule, title, target,
  severity, state, the rule's description and thresholds, and safe facts from the alert page
  (device name/IP/role/vendor/model/metrics, interface rates, probe type/target, durations,
  counts). SNMP communities, credentials, sysDescr, configuration backups and log/trap payloads
  are never read. Any AI failure shows a quiet note and changes nothing. Free edition: a
  sidecar on the same host. Pro/Team: also a dedicated AI host or your own endpoint
  (`-ai-assist-key-file`), checked per request. English or Bahasa Indonesia
  (`-ai-assist-lang`). New endpoints `GET /api/ai` and `POST /api/alerts/{id}/explain`
  (viewer role), covered by tests for: AI off, sign-in required, bad config, sanitising, tier
  gating, sidecar down, and bad requests.
- **Fixed: `-memory` mode could not store probes, API tokens or reports.** The in-memory store
  never created those three tables, so the first `POST /api/probes`, `/api/tokens` or
  `/api/reports` failed. On-disk data directories were not affected.

## 0.4.2 — 2026-09-23

- **SNMP credentials can name a UDP port.** Polling, discovery and the credential **Test** button dialled 161 with no way to say otherwise, so an agent on a high port was simply unreachable — the common case in labs, containers and homelabs, where binding 161 needs privilege. Admin → Credentials now has a *UDP port* field for v2c and v3 (`port` on the credential API, default 161); the credentials list shows it when it is not 161. Existing credentials are unaffected: an unset port still means 161. Changing the port rebuilds the device's client rather than leaving the old socket in place. Verified against a real net-snmp agent on udp/11161 over both v2c and v3.

## 0.4.1 — 2026-09-03

- Licence keys are bound to an **Instance ID**. Every installation creates `<data>/instance.id` on first start (`TL-XXXX-XXXX-XXXX`, shown under Admin → Licence with a Copy button and checkout links); a key that names an instance is accepted only there. The file is mirrored across a cluster, so one cluster shares one Instance ID and a bound key keeps working after failover. Unbound keys still work anywhere. Enter the Instance ID at checkout — the key is issued for it automatically. `GET /api/license` and `/api/status` carry `instance`; `licgen issue/verify -instance`.
- A rejected licence key no longer replaces the licence in force (it only reports why it was rejected).
- Accessibility: light theme "up"/"ok" and "unknown" badge colours darkened to meet WCAG AA contrast on tinted rows; Reports quick-report selects gained accessible names. axe: 0 violations across 16 pages × 2 themes.
- install.sh prints the console port actually configured (an upgraded 0.1 install keeps 8432 until you change it).

## 0.4.0 — 2026-09-03

- Routing & L2 (v0.4): BGP4-MIB peers (state, remote AS, uptime, last error decoded, accepted prefixes from CISCO-BGP4-MIB), OSPF-MIB neighbours and router ID, Q-BRIDGE VLANs with member ports (PortList decoding), spanning tree (root bridge, root port/cost, forwarding/blocking ports, topology-change counter), IEEE8023-LAG bundles and members — walked every 5 minutes with the endpoint tables. Device → Routing & L2 tab; `GET /api/devices/{id}/routing`, `GET /api/routing`. Events and rules: `bgp_neighbor_down/up`, `bgp_prefixes_dropped`, `ospf_adjacency_down/up`, `stp_root_changed`, `stp_topology_change`, `lag_member_down/up`.
- Wireless and SD-WAN (v0.4): `internal/integ` reads controllers and cloud APIs — **UniFi Network** (UniFi OS and classic controller: login, `stat/device`; APs, switches, gateways with clients per radio and SSID, channel, width, tx power, utilisation, firmware/upgradable, satisfaction, WAN1/WAN2 state) and **Cisco Meraki** (Dashboard API v1: organisations, devices, statuses, MX uplinks with loss/latency, wireless clients per AP and SSID). Imported devices are *managed* (`unifi:<id>`, `meraki:<id>`): the controller's word is their status; they are not polled directly and count towards the licence cap. Over SNMP the poller now reads **Cisco WLC** (AireOS/9800, AIRESPACE-WIRELESS-MIB: AP table, radios, channel utilisation, clients per SSID) and **Aruba mobility controllers** (WLSX-WLAN-MIB) — APs become managed devices under the controller — and **FortiGate SD-WAN** health checks (fgVWLHealthCheckLinkTable: state, latency, jitter, loss per member). New **Wireless & WAN** page (`g w`: access points, WAN paths), Device → Wireless / WAN tab (radios, SSIDs, client history, WAN paths with latency history), Admin → Integrations (add/edit/test/run). Series `wifi_clients|<dev>`, `wifi_aps_up|<controller>`, `sdwan_up|latency|jitter|loss|<dev>|<path>/<if>`. Rules `sdwan_link_down` (Major, resolves on recovery), `sdwan_degraded` (Minor; ≥ 250 ms or ≥ 5 % loss), `integration_failed` (Minor, resolves on the next good run). `GET/POST /api/integrations`, `PUT/DELETE /api/integrations/{id}`, `POST /api/integrations/{id}/test|run`, `GET /api/wireless`, `GET /api/sdwan`, `GET /api/devices/{id}/wireless`.
- gNMI / OpenConfig (v0.4, beta): `internal/gnmi` — a standard-library gRPC client (HTTP/2 over TLS or plaintext h2c, hand-encoded protobuf) for gNMI Capabilities and Get. A credential of type **gNMI** (user, password, port, TLS/plaintext, self-signed) polls `/system/state` (hostname, uptime from boot-time, software version), `/system/cpus`, `/system/memory/state` and `/interfaces` (name, ifindex, description, admin/oper status, ethernet port-speed, MAC, 64-bit counters) with JSON_IETF; the same device and interface samples, rates, alerts and graphs as SNMP. Credential **Test** shows the gNMI version and models; **Add device** takes a credential (gNMI is tried only when chosen). Verified against a real gRPC (grpcio) target in both TLS and h2c modes. Routing/L2, endpoints, temperature and vendor health still come from SNMP.
- Vendor profiles: pfSense/OPNsense, VyOS, Arista EOS, Extreme EXOS, HPE Comware, Dell OS10, Ruckus ICX, Check Point, SonicWall, WatchGuard, Sophos, Zyxel, TP-Link, Meraki (SNMP), Cisco WLC, Aruba controller, Cambium.
- Credentials: `kind` is now `""` (SNMP), `ssh` or `gnmi`; discovery and the SNMP fallback pick SNMP credentials only.
- Cluster (v0.3): `internal/cluster` — cluster CA + per-node certificates (mutual TLS on `-cluster-listen :8434`), single-use join tokens carrying the CA fingerprint (`install.sh --join URL --token T [--role collector]`, or `-join/-join-token`), replicated membership, lease-based leader election with majority quorum (heartbeat 2 s, lease 10 s, election 10–15 s), rendezvous-hash device sharding with per-site pins, data mirroring of the whole data directory to standbys every 10 s (journal tails, atomic whole files), forwarding of samples/events/metrics/syslog/traps/flows from standbys and collectors to the leader with a 200k-item buffer, standby console that proxies to the leader, role changes by process re-exec, `-promote` for two-node clusters, removed nodes shut out by certificate CN. Leader keeps inventory walks for remotely polled devices; TSDB checkpoints every minute in a cluster. Admin → Cluster: enable, join tokens (full/collector), members with heartbeat/mirror age/polls, remove, pin sites. Verified with three processes plus a collector: join, sharding, failover in 12 s, old leader rejoining as standby, site pin moving all devices to the collector.
- **Console port is now 8433** (was 8432, which collided with another Hexward tool). Existing installs keep whatever `-listen` says in `/etc/topolight/topolight.env`; the installer prints a note if it sees 8432 there. Docker images expose 8433.
- Reports: availability/SLA (downtime from device_down alerts, journal-backed), alerts by rule/device with MTTR, busiest interfaces and device load from the TSDB, inventory with vendor summary, configuration changes and change/reboot events, flow talkers/applications, endpoints by vendor/switch, probe OK rates; HTML (print to PDF) and CSV; saved definitions with daily/weekly/monthly e-mail schedule (HTML mail), last 12 copies kept in `<data>/reports/`; Reports page (`g r`) with quick report; `GET /api/reports/preview`, `/api/reports` CRUD, `POST /api/reports/{id}/run?mail=1`. Store gained `AlertsSince` and `EventsSince` journal readers.
- Configuration backup: SSH credentials (password/key, enable, port) per site or device; `internal/backup` pulls the running configuration with per-vendor recipes (interactive shell with pager handling and enable, or exec for Junos/MikroTik/Linux), normalises volatile lines, stores gzipped versions (50 per device) with +/− counts, Myers line diff with hunks; scheduled every 24 h (Admin → Settings, per device) and 2 minutes after a `config_changed` syslog event; Device → Config backup tab with viewer, download and A/B diff; `config_backup_changed` and `config_backup_failed` events; `GET /api/devices/{id}/configs[/{ver}[/diff/{other}]]`, `POST /api/devices/{id}/backup`, `GET /api/configs`. First external dependency: golang.org/x/crypto/ssh (via the GitHub mirror in go.mod replace directives).
- Probes: synthetic checks (tcp, http with status/body, dns with expected answer and resolver, tls with expiry/chain, ping, traceroute over raw ICMP) scheduled per probe, latency series `probe_ms|<id>`, `probe_failed` (after 2 failures) and `tls_expiring` alerts that self-resolve, `path_changed` events; Probes page (`g p`) with chart, recent runs and path; `GET/POST /api/probes`, `PUT/DELETE /api/probes/{id}`, `POST /api/probes/{id}/run`.
- SNMPv3 traps and informs: authenticated (MD5/SHA/SHA-256) and decrypted (AES/DES) with the saved v3 credentials, keys localised per sender engine ID and cached; informs acknowledged; counters and last error in Admin → System.
- Syslog over TLS (RFC 5425) on TCP/6514 (`-syslog-tls-listen`), with the console certificate, `-syslog-tls-cert/-key`, or a self-signed certificate created in `<data>/syslog-tls.crt` (fingerprint logged); optional `-syslog-tls-client-ca`. TCP and TLS accept RFC 6587/5425 octet counting (embedded newlines included) and newline framing.
- Ping-only devices: add a host without SNMP (device dialog or per-site "keep hosts that answer ping but no SNMP"); ICMP reachability/RTT/loss/jitter and the matching alerts, no `snmp_unreachable` noise.
- API tokens: Admin → Users → + Token; `Authorization: Bearer tl_…` on every endpoint with the token's role; SHA-256 at rest, shown once, revocable, last-used tracked.
- Endpoints: MAC forwarding tables (Q-BRIDGE-MIB, BRIDGE-MIB, Cisco IOS per-VLAN via community indexing or the `vlan-N` SNMPv3 context) and ARP/ND tables (ipNetToMediaTable, ipNetToPhysicalTable) are walked every 5 minutes. Each MAC is placed on its access port (ports with an LLDP/CDP neighbour, a topology link or another monitored device's chassis MAC are uplinks; otherwise the port with the fewest learned MACs wins), joined with the IP from ARP and the vendor from the IEEE OUI registry (embedded, 53k entries). New Endpoints page (`g e`) with search by MAC / IP / vendor / port, Device → Endpoints tab per port, `endpoint_moved` events, `GET /api/endpoints`. Snapshot in `<data>/endpoints.json`; entries silent for 90 days are pruned; 200k cap.
- Flow: NetFlow v5/v9 and IPFIX on UDP/2055, sFlow v5 on UDP/6343 (`-flow-listen`, `-sflow-listen`; `""` disables). Records are matched to devices by exporter address and summarised per exporter into 1-minute (last hour) and 5-minute (24 h, persisted as `<data>/flow/<day>.jsonl`, gzipped after the day) top-N buckets: 100 talkers/targets, 200 conversations, 50 applications, every interface. New Flow page (`g f`) and Device → Flow tab with throughput chart and tables; new endpoints `GET /api/flow`, `/api/flow/exporters`, `/api/flow/series`; Admin → System shows datagram/record/template counters. Config snippets gained the export commands for IOS/IOS-XE, NX-OS, FortiGate, Junos, MikroTik and Aruba sFlow. Installer, Dockerfile and compose expose the two ports.
- Licence: no more feature gating. Free, Pro and Team differ only in capacity and history (25 / 500 / 1,500 devices; 1 / 3 / unlimited sites; 7 / 183 / 365 days; 3 / 5 / unlimited users). Telegram, webhook, maintenance windows, roles and the export API work in every tier.
- Charts: wider value gutter so `1.5 Mb/s`-style labels are not clipped.
- Topology: hovering a node shows a health card — status/cause, CPU, memory, temperature, RTT/loss, interface counts (up/down/shut, uplinks down), aggregate in/out bit/s and packets/s, packet drops and errors per second, the three busiest ports, and the ports that are admin-up but down. The same card sits in the click-through side panel. New endpoint `GET /api/devices/{id}/health` (viewer), computed from the last samples in the store.
- Polling: IF-MIB unicast packet counters (ifHCIn/OutUcastPkts, 32-bit fallback) and ifIn/OutDiscards are now collected; every interface carries `in_pps`, `out_pps`, `in_drop_rate`, `out_drop_rate` in the API. History: packet rates are stored for important interfaces only, drop series only while drops occur — the documented per-port storage cost is unchanged.

## 0.1.0 — 2026-09-02

First release.

- Discovery: subnet/range sweep (ICMP + SNMP v2c/v3), LLDP/CDP neighbour follow-up, manual add; licence caps reported honestly (over-cap devices listed as *not monitored*).
- Polling: ICMP RTT/loss/jitter; SNMP sysUpTime, IF-MIB with 64-bit counters, HOST-RESOURCES, ENTITY-MIB; vendor profiles for Cisco IOS/NX-OS/ASA, FortiGate, Palo Alto, Juniper, Aruba AOS-S/CX, MikroTik, Huawei, Ubiquiti, net-snmp + user JSON profiles; reboot detection.
- Topology: links from both ends of LLDP/CDP observations with confidence, role inference (core pair / distribution / access), stacked-disc 3D map on a plain canvas with 2D mode, status and utilisation overlays, live updates.
- Intake: syslog UDP/TCP (RFC 3164/5424, Cisco mnemonics, FortiGate key=value) with per-source flood control; SNMP v2c traps and informs with storm limiting.
- State engine: confirmation cycles, hysteresis, flap detection, topology-aware suppression with alert folding, site-down collapse, maintenance windows, dedup and 30-minute re-open, event rules with auto-resolve.
- Notifications: e-mail (SMTP/STARTTLS), Telegram, HMAC-signed webhook; grouping, quiet hours, minimum severity, test button.
- Storage: JSON snapshot + JSONL journals + a compact time-series store (deflated chunks, 60-s raw for 7 days, 5-minute rollups to retention); measured ≈4.5 KB/series/day raw, ≈1.8 KB/series/day rollup.
- Console: setup wizard, overview, topology, alerts with keyboard, devices and device detail, logs with histogram, admin; dark/light; WCAG AA (axe clean); CSP, same-origin checks, PBKDF2 passwords.
- Packaging: static binaries for linux/amd64, linux/arm64, darwin, windows; installer with capabilities and hardened systemd unit; Dockerfile; Apache-2.0.

Known limits are listed in the README under *Honest limits*.
