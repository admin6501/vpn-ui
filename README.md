# VPN-UI v1.0.0 — First stable release

[English](README.md) | [فارسی](README_FA.md) | [العربية](README_AR.md) | [Español](README_ES.md) | [Bahasa Indonesia](README_ID.md) | [日本語](README_JA.md) | [Português (Brasil)](README_PT_BR.md) | [Русский](README_RU.md) | [Türkçe](README_TR.md) | [Українська](README_UK.md) | [Tiếng Việt](README_VI.md) | [简体中文](README_ZH.md) | [繁體中文](README_ZH_TW.md)

[**Panel option reference**](#panel-options)

VPN-UI is a multi-protocol VPN management panel. **v1.0.0 is the first stable release of this fork.** Source, installers and updates come from [admin6501/vpn-ui](https://github.com/admin6501/vpn-ui), based on [Sir-MmD/vpn-ui](https://github.com/Sir-MmD/vpn-ui) and [3X-UI](https://github.com/MHSanaei/3x-ui).

## Thirteen languages

The panel, subscription browser page, built-in Telegram bot and shared UI controls support English, Persian, Arabic, Spanish, Indonesian, Japanese, Brazilian Portuguese, Russian, Turkish, Ukrainian, Vietnamese, Simplified Chinese and Traditional Chinese. Choose the web language in the language selector; configure the bot language in Telegram settings. The bot uses the configured language, not a separate automatic preference for each Telegram chat.

Web requests keep their own language, including concurrent panel and subscription requests. Regional variants resolve to supported locales. Dialogs, calendars and pagination use the selected language. Protocol identifiers, configuration keys, command names and diagnostic output retain their original syntax. Terminal installers use English; the migration wizard offers Persian and English. See [docs/TRANSLATIONS.md](#guide-docs-translations-md).

## Protocols and cores

| Runtime | Protocols and implementations |
| --- | --- |
| Bundled Xray | VLESS, VMess, Trojan, Shadowsocks, Hysteria2, AnyTLS, TUIC, NaiveProxy, WireGuard |
| Portable VPN backends | OpenVPN (TCP/UDP), OpenConnect (ocserv), L2TP, PPTP, SSTP and IKEv2 |
| Kernel tunnels | WireGuard (`wg-c`), AmneziaWG (`awg`) and GRE, with optional IPsec or FOU where supported |
| Built-in relays | MTProto proxy and SSH proxy with per-account authentication |

IPsec is selectable in core installation and is also a shared dependency of L2TP/IKEv2. Required dependencies are retained while another installed core needs them. Kernel WireGuard and native Xray WireGuard are different implementations. The built-in SSH feature forwards VPN traffic; it does not provide a root shell.

The full binaries include portable backends, the patched Xray core, an ACME client and six geodata files: base, Iran and Russia geoip/geosite. OS packages, kernel modules, kernel headers and DKMS remain host requirements. The Cores page shows installation progress, missing prerequisites and actual service status. Plain GRE is unencrypted unless IPsec is enabled; PPTP is a legacy protocol. See [docs/ARCHITECTURE.md](#guide-docs-architecture-md).

## Users, groups and subscriptions

Manage customers in **Users**, infrastructure in **Inbounds**, and reusable inbound assignments in **Groups**. One account may use several compatible inbounds and locations with a shared quota and subscription. Group changes update assignments without replacing account credentials. Individual membership switches and the global account switch remain separate.

Traffic limits are stored in bytes despite the API field name `totalGB`. An account with zero traffic limit is unlimited in traffic; an expiry of zero means unlimited time. Delayed-start plans begin on first use. Overview totals count unique accounts, not one user for every membership. Sharing a subscription ID between distinct accounts publishes their configurations together; it does not merge their identities or turn their separate limits into one shared account quota.

The bundled core attributes new usage to its source inbound. Account Info shows measured shares and any historical unattributed remainder separately. Upgrading preserves existing usage; old account-only records cannot recreate a historical split. External Proxy endpoints are used consistently in account/configuration exports. OpenVPN profiles and WireGuard peer files can be downloaded from their corresponding configuration views.

### Renew, reset traffic and freeze

**Users → the client's three-dot menu → Renew** clears current upload/download across its memberships, starts the full package duration from now and enables the account. Traffic-only, time-only, combined and fully unlimited plans are supported. Quota, password, UUID, subscription ID, device keys, peer addresses and inbound access remain unchanged. Unknown legacy durations ask for the number of days once and remember it.

**Reset traffic** clears current usage without restarting expiry or enabling a manually disabled account. **Freeze** pauses remaining days; unfreezing restores the remainder. Renewal uses the full recorded package duration instead. Lifetime accounting and cumulative node counters are preserved. Representative limits and disabled memberships still apply. See [docs/CLIENT-RENEWAL.md](#guide-docs-client-renewal-md) and [docs/PANEL-GUIDE.md](#guide-docs-panel-guide-md).

### Speed and access limits

Download/upload overrides accept KB/s, MB/s or Mbps. Empty inherits the inbound setting; zero means unlimited in that direction. Storage uses 1024-byte KB/s, while Mbps means decimal megabits. The UI's MB/s uses 1024-based bytes: **3 MB/s = 24 Mib/s ≈ 25.17 Mbps**. Speed values are rounded to at least 1 KB/s when positive.

Source-IP limits count visible addresses, not physical devices behind one NAT. Session and peer limits depend on the protocol. WireGuard/AmneziaWG issue separate device configurations. Supported limits are shown in each form; node session/IP limits are local to each node.

## Administrators and representatives

The initial administrator is the protected panel owner. Administrator roles and custom grants determine operations; group/inbound assignments determine their scope. Owner-sensitive database, authentication and executable operations retain separate protection. An explicit panel-settings grant opens its complete permitted settings page, including Telegram, LDAP, certificates and service settings.

New representative accounts use consumption-based accounting and scoped roles. Existing prepaid accounts retain their own billing rules. Update, delete and usage-reset grants are separate. Manual renewal requires both update and reset permission with the narrower scope. Ownership transfer preserves customer credentials and is restricted to eligible owners. A representative whose allowance is exhausted remains subject to the configured disconnection policy.

Every signed-in account can manage its own authenticator in **Account security**. Enrollment requires the current password and a valid one-time code. Managers can require two-factor enrollment for representatives; pending enrollment permits only account security and logout. Secrets and subscription links must be treated as credentials.

## Multi-location nodes

One central panel manages dedicated location agents over outbound verified HTTPS. A node is paired with one panel. Install the agent on a separate location server, then select the required cores in the node's Cores dialog; initial agent installation activates no VPN core. Delegate node management with **Manage nodes and locations**. Representatives cannot obtain this infrastructure grant.

Agent polling and the visible Nodes page refresh every second. Host diagnostics refresh separately, normally every five seconds. Unchanged snapshots avoid rewriting client tables; changed configuration reconciles the affected cores. Core installation/removal, runtime controls and configuration edits show persistent progress and acknowledgments.

Accounts retain one central quota and subscription across locations. Accepted cumulative reports are not billed twice. Changes propagate asynchronously; in-flight traffic and simultaneous locations can briefly exceed a quota. Online node data becomes stale after 35 seconds. Losing the management lease for 90 seconds stops the VPN data plane while retaining counters; a fresh valid snapshot restores service. See [docs/NODES.md](#guide-docs-nodes-md) and [docs/NODES.fa.md](#guide-docs-nodes-md).

## System requirements

Linux amd64 (x86-64) or arm64 (aarch64), root access, Bash and a running systemd system are required. Ubuntu 24.04 and Debian 12/13 are recommended deployment targets. Host networking privileges and protocol-specific modules are still necessary. A successful panel installation does not certify every protocol on every distribution, kernel or VPS. See [table.md](#guide-table-md).

The standard installation directory is `/opt/vpn-ui`. The installed executable keeps the compatibility name `/opt/vpn-ui/vpn-ui-amd64` on both architectures. Bundled core filenames follow their actual architecture. The node uses `/opt/vpn-ui-node` and its own systemd service.

## Install or update online

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/deploy.sh -o deploy.sh
sudo bash deploy.sh
```

The same command updates an existing standard installation while retaining its database and login settings. Back up first. Fresh installations print random credentials, port and web path. Open the exact URL with the printed HTTP/HTTPS scheme and replace a listen address such as `0.0.0.0` with the server's reachable address. Fresh installations use HTTP until TLS is configured.

For an existing paired node, download and run its installer; choose install/update from the menu. Existing pairing and counters are preserved:

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/install-node.sh -o install-node.sh
sudo bash install-node.sh
```

A new node must use the pairing command generated in the central panel. The node menu also provides status, start, stop, restart, recent logs and confirmed removal. `--install` keeps the direct non-menu update path. See [management-cli-plan.md](#guide-management-cli-plan-md).

## Offline installation and update

Download the architecture-matching binary, `install-offline.sh` and `SHA256SUMS` from the [stable release](https://github.com/admin6501/vpn-ui/releases/tag/v1.0.0). Transfer them together and verify the available files before installation:

```bash
sha256sum --ignore-missing -c SHA256SUMS
sudo bash install-offline.sh ./vpn-ui-amd64
# ARM64: sudo bash install-offline.sh ./vpn-ui-arm64
```

The optional apt prerequisite question defaults to **No**, including EOF. No keeps panel installation local; Yes requires reachable apt repositories. apt failures are reported and local installation continues. Preinstall or transfer the required OS packages and kernel modules separately. Updates preserve the database, credentials and TLS settings and keep private rollback backups.

The installer records `VPNUI_OFFLINE=1`, disabling automatic package downloads, public-IP lookup and geodata updates. VPN traffic still works; manual updates, WARP and ACME issuance/renewal still need internet. For offline node installation use the matching node binary and `install-node.sh` with its pairing options. See [docs/OFFLINE-INSTALL.md](#guide-docs-offline-install-md).

## PasarGuard backup migration

Install a compatible destination panel first. Its VPN accounts and inbounds must be empty; existing panel web/TLS settings are preserved. Run:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/migration/install.sh)
```

Choose Persian or English and supply the absolute backup ZIP path. The migration package contains scripts and configuration, not another panel binary. Python 3 and unzip are required. For offline conversion, transfer and extract `vpn-ui-auto-migration.zip`, then run its `migrate.sh` directly with the backup path.

Supported account identities, administrator ownership, groups/assignments, hosts, password hashes and subscription compatibility metadata are imported. Use the previous administrator password; hashes cannot reveal the plaintext password. PasarGuard nodes are not imported. A changed domain/IP requires updating the subscription base address and checking exported endpoints. Review converted configuration and test the protocols you actually use. See [migration/INSTALL-MIGRATION.fa.md](#guide-migration-install-migration-fa-md).

## Operation, backup and recovery

```bash
sudo vpn-ui
systemctl status vpn-ui --no-pager
journalctl -u vpn-ui -n 100 --no-pager
```

Use the printed private login details or the management menu to recover access. Stop the service before copying SQLite files and retain WAL/SHM sidecars, or make a consistent SQLite backup. Preserve TLS material, service overrides and node databases securely. A traffic reset or renewal is not a database restore. Uninstall removes data; inspect its confirmation before continuing. See [accounts-upgrade-guide.md](#guide-accounts-upgrade-guide-md) and [SECURITY.md](#guide-security-md).

## Release assets

| File | Purpose |
| --- | --- |
| `vpn-ui-amd64` | Full central panel for Linux x86-64 |
| `vpn-ui-arm64` | Full central panel for Linux aarch64 |
| `vpn-ui-node-amd64` | Dedicated location agent for Linux x86-64 |
| `vpn-ui-node-arm64` | Dedicated location agent for Linux aarch64 |
| `install-offline.sh` | Local panel installer/update with rollback support |
| `install-node.sh` | Node installation, update and management menu |
| `vpn-ui-auto-migration.zip` | PasarGuard conversion scripts and configuration |
| `SHA256SUMS` | SHA-256 checksums for the seven downloadable artifacts above |

## Build, testing and documentation

```bash
git clone --recurse-submodules https://github.com/admin6501/vpn-ui.git
cd vpn-ui
./build.sh --help
./build.sh
```

Use the Go toolchain from `go.mod` and the pinned submodules/security patches. A full release must build its cores, backends and all geodata; skipped bundles produce development binaries. Building requires online dependencies, a C toolchain and the backend build tools, including Docker where required. ACME needs internet even with its client bundled.

The release workflow validates both native architectures, focused accounting and permission behavior, real Xray/node data paths, offline install/update, and browser behavior in supported languages. The separate Incus protocol/distribution matrix requires a prepared privileged VM host and internet; its presence is not evidence that every matrix entry was rerun. See [test_unit/README.md](#guide-test-unit-readme-md), [docs/INDEX.md](#documentation), [api-reference.md](api-reference.md) and [.github/workflows/release.yml](.github/workflows/release.yml).

## License

[GPL-3.0](LICENSE). Original project and third-party notices remain intact. Vendored/submodule READMEs describe their own components; use this fork's guides for panel installation and operation.


## Telegram sales bot

An optional Telegram sales bot for VPN-UI can be installed on an Ubuntu/Debian server. It includes service management and a wallet. A fresh install creates a new local database; it does not import an existing Cloudflare bot. See [bot instructions](#guide-telegram-bot-readme-sales-bot-md).

The separate sales bot uses Persian and supports multiple panels, categories, additive renewal and optional migration. See [bot integration API](api-reference.md#representative-and-bot-integration) and [migration guide](#guide-docs-bot-location-migration-fa-md).

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/scripts/install-telegram-bot.sh -o install-telegram-bot.sh && sudo bash install-telegram-bot.sh
```

<!-- embedded-guides -->
<a id="documentation"></a>
## Documentation

<a id="guide-docs-panel-guide-md"></a>
<details>
<summary>Operating VPN-UI v1.0.0</summary>

This guide describes the first stable release of `admin6501/vpn-ui`. Start with the
[installation guide](README.md), then use the exact URL and credentials printed by the installer.
The [documentation index](#documentation) links protocol-specific references and historical designs.

## First login and branding

Use a publicly trusted HTTPS certificate or a trusted private CA before pairing remote nodes.
Set your own password and enroll your authenticator in **Account security**. Preserve recovery
material privately. Initial random credentials, the listen port and web base path are independent.
A browser 403 does not by itself prove intrusion: inspect reverse-proxy rules, request origin and
server logs rather than disabling authentication or origin checks.

In **Panel settings**, set the brand name. Panel titles, login/Overview, subscription presentation
and other brand-aware controls use that value; protocol identifiers, executable names, download
filenames and the project's attribution keep their technical names. Choose one of thirteen web
languages. Telegram has its own configured bot language. Installers are English; migration offers
Persian and English. See [translation behavior](#guide-docs-translations-md).

## Inbounds, users and groups

1. Install the required core on the central server or selected node. IPsec is selectable and is a
   shared dependency for L2TP/IKEv2. Kernel protocols also need suitable host modules.
2. Add an inbound with its listener, port/transport, external endpoint and location. A group does not need to exist yet; the listener starts with no accounts, including after a cipher change or clone. Verify port
   availability and firewall rules. Moving an existing inbound between hosts is not supported.
3. Create an account in **Users** and assign its groups/inbounds. Accounts have one identity and
   shared quota across their memberships; memberships have separate access switches.
4. Open **Info** or the subscription page, download the appropriate client profile and test an
   actual connection. For External Proxy, verify the advertised endpoint, port and label.

Deleting an inbound removes its group links; it keeps accounts, subscription identities and their
usage. Recreating the same name/port creates a new listener identity. Add that replacement to the
existing group explicitly to restore its users; matching a name never grants access automatically.

Groups are reusable access assignments. Edit group membership instead of duplicating credentials
for every location. Administrator scope and representative ownership still restrict assignments.
Two distinct accounts can share a Sub ID and appear in one subscription, but remain distinct
identities with separate quota/state. Use a single account with multiple memberships for a shared
quota. A subscription token is a credential: never publish screenshots containing complete links,
UUIDs, passwords, private keys or QR codes.

## Client ownership

New clients created by a super administrator record that administrator as owner. A super administrator can transfer ownership from the Users page to another super administrator or an eligible representative. Admin-to-admin transfer preserves usage, credentials, subscription, status and memberships; representative billing rules still apply. Transfer owned clients before deleting their administrator.

Older administrator-created clients may lack creator records. The panel shows the default owner for those accounts and cannot infer the original creator; assign the correct owner manually if needed.

## Reading status and usage

A checked **Enabled** switch records the administrator's intent. Effective access additionally
requires an enabled membership/inbound, available quota, a valid expiry, permitted owner policy
and an available runtime/location. Thus an account can be enabled but its subscription unavailable.
When a representative runs out of allowance, the configured blocking policy still applies; a
customer switch does not automatically override the representative's allowance.

Overview counts accounts, while inbound lists describe memberships/services. They need not show
the same count. Expired/exhausted views include accounts whose finite time or traffic is finished.
Usage is upload plus download at the panel's accounting layer. Tunnel/interface/provider meters
can also include encryption, encapsulation, retransmissions and both legs of a forwarded flow.
A discrepancy with a tunnel menu alone is not proof of a panel accounting loss.

Info separates measured per-inbound traffic from any historical unattributed remainder. Upgrading
cannot reconstruct source inbounds from old account-only totals. This remainder can occur with
any protocol; it is not another hidden user's traffic. Preserve a consistent backup before
repairing records, and compare newly measured traffic separately from historical consumption.
Lifetime/representative accounting and current-period traffic are different counters.

Native restore and upgrade preserve shared account counters, including accounts without a
legacy home inbound or with no memberships. Deleting an Xray outbound changes its configuration
without resetting client traffic. If an older migration already deleted a shared counter, compare
a matching backup before restoring usage; an upgrade alone cannot recreate the lost history.

## Renewing and resetting a customer

Use **Users → three-dot menu → Renew**. This clears current upload/download for the account and
its memberships, restarts the complete recorded package duration from now and enables the account.
Unknown old package durations prompt for days. A time-unlimited account stays time-unlimited;
a traffic-unlimited account keeps that property. Credentials, quota, access assignments, device
keys, peer addresses and the subscription URL are preserved. Lifetime/node billing cursors remain.
See [full renewal and permission rules](#guide-docs-client-renewal-md).

**Reset traffic**, also available beside quota in the client editor, clears current usage only;
it does not restart expiry or deliberately disabled access. **Freeze** pauses remaining days;
unfreeze restores the remaining time rather than a fresh full package. Automatic renewal is a
separate policy and is not switched on by manual Renew.

## Speed, addresses and devices

Client download/upload overrides inherit the inbound value when empty; zero is unlimited.
Positive rates are stored in 1024-byte KB/s. MB/s uses 1024-based bytes; Mbps is decimal bits.
For example, 3 MB/s is 24 Mib/s, approximately 25.17 Mbps. The restrictive active policy governs
shared account pacing. Threshold-based throttling follows current-period usage and resets with it.

Source-IP limits count visible addresses, not physical devices behind NAT. Device/session limits
vary by protocol and appear in its form. WireGuard and AmneziaWG assign individual device keys
and profiles; copying the same profile shares the same peer. Keep a GRE router's outer endpoint
reachable through its original gateway before routing the default through the tunnel. Enter each
peer's public IP in the client editor when pinning it. Plain GRE is not encrypted.

## Representatives, administrators and nodes

The initial administrator is the protected owner. Roles/grants govern operations and their
scope; explicit panel-settings access includes its permitted settings subsections. Representatives
have separate user-update and usage-reset rights; manual renewal needs both. Consumption-based
accounts retain lifetime consumption, while existing prepaid billing follows its package rules.
Two-factor requirements are enforced per signed-in account, including required enrollment.

Nodes are dedicated agents paired to one central panel. Their initial installation enables no
VPN core. Install selected cores from the node card, then add location inbounds and assignments.
Poll/page refresh is one second; diagnostics normally refresh every five seconds. Commands remain
pending until acknowledged. Counters survive updates. Online reports are stale after 35 seconds;
a management lease lost for 90 seconds stops the data plane. See [Nodes](#guide-docs-nodes-md).

## Time, backups and recovery

In the panel's time-location setting, use the IANA name `Asia/Tehran`. The default `Local` means
the server process's local zone. The server OS, panel scheduler and browser calendar can use
different time zones; check each clock instead of assuming that changing one rewrites stored
Unix timestamps. On the host, `timedatectl` shows OS configuration. A Unix expiry stores an instant,
not a timezone; changing its display zone must not add extra subscription time.

Use a consistent SQLite backup or stop the service before copying database files; retain relevant
WAL/SHM sidecars. Back up TLS files, systemd overrides and node databases privately. Do not restore
an old node counter database onto an already accepted central record. After an update, verify
login, settings, one real connection per deployed protocol, subscription rendering and node status.

For diagnosis use `systemctl status vpn-ui --no-pager` and
`journalctl -u vpn-ui -n 100 --no-pager`; node service names end in `-node`.
The [unlisted-user checker](scripts/check-unlisted-xray-users.py) compares configured identities;
a zero result is not a complete host compromise assessment. Inspect live runtime and host access
separately. No database-only check can certify an entire server clean.

## Xray outbound traffic and tests

The Outbounds table shows upload and download on separate lines. Narrow screens scroll the
table horizontally; traffic and IPv6 addresses remain inside their columns. A successful
connectivity test remains successful when the optional exit-address probe cannot answer.

## Finding settings and actions

The [panel option reference](#panel-options) lists English and Persian labels,
form fields and source templates. The panel shows controls according to the
signed-in account, protocol, configuration and execution location.

| Area | Where to work |
| --- | --- |
| Overview | Service and Xray status, resources, network, and account counts |
| Users | Account details, memberships, profiles and QR codes, ownership, renewal, traffic reset, freeze and bulk actions |
| Inbounds and groups | Listeners, credentials and protocol options, external endpoints, location, connection settings and reusable group assignments |
| Admins and resellers | Management accounts, roles, access scope and sign-in controls |
| Nodes and cores | Node enrollment and status, configuration, core availability and runtime controls |
| Account security | Credentials, two-factor authentication, trusted devices and device PIN controls |
| Panel settings | General settings, service, security, SSL, Telegram, subscription service, subscription JSON and subscription page |
| Xray configuration | Basic and advanced settings, outbounds, DNS, FakeDNS, routing, balancers and reverse |
| Activity | Logins, expired clients, pending payments, low quota and validity, automatic renewals, connections, trash, changes, app downloads and balancer status |

### Trusted devices

Open **Account security** to trust the current device and set its PIN.
Manage auto-lock, change or reset the PIN, and revoke trust from the device list.
The owner can control the trust period, allowable idle times, whether users may
disable auto-lock, and whether a new trust period applies to existing devices.

### Speed units and Fair Usage

Client speed fields accept `KB/s`, `MB/s` and `Mbps`. A blank client override
inherits the inbound setting, and a zero override is unlimited. Switching units
converts the configured rate. One MB/s equals eight Mbps.

Fair Usage applies to unlimited-data accounts with a positive threshold and
positive upload and download rates. After the threshold, the lower active limit
applies in each direction. The client editor can show the policy on the
subscription page.

### Telegram and appearance

Use Telegram settings for the bot language, backup and report schedule,
usage and validity notices, branding and support contact. Use the individual
client's controls to link or disconnect their Telegram account. The separate
[sales bot guide](#guide-telegram-bot-readme-sales-bot-md) covers the sales bot.

The theme switch offers Light, Dark and Ultra Dark. The web and management
bot languages are configured separately.

</details>

<a id="guide-docs-nodes-md"></a>
<details>
<summary>Dedicated VPN-UI nodes</summary>

**Stable release:** v1.0.0. Update the central panel and each agent to use the complete current node UI. Each agent pairs to one panel. See the [panel guide](#guide-docs-panel-guide-md) for account state, permissions and renewal.

One central panel can manage separate location servers. Accounts, owners, quotas,
subscription tokens and representative limits stay in the central database.
Assign the same account to inbounds on several nodes to publish those locations in
one subscription and use one shared quota.

Node management is shared infrastructure access: it allows managing all nodes,
cores and their configurations. Only the main administrator can grant or revoke
`manageNodes` through the administrator form. It does not grant central administrator
management, panel database export/restore, or host reboot. Representatives cannot
obtain this permission through their stored administrator mask.

## Setup

1. Update the central panel using `vpn-ui` → Update, or run `deploy.sh` from this repository.
2. Use an HTTPS panel URL with its exact web path. A publicly trusted certificate
   works without Cloudflare; DNS validation is optional. For a private certificate,
   pass its trusted CA certificate with `--ca-file` on the node.
3. As the main administrator or an admin granted **Manage nodes and locations**, open **Nodes / locations**, add a name and the
   node's public IP or hostname, and copy its installation command.
4. Run the copied command as root on a separate location server. It installs the
   agent and systemd service. No VPN core is extracted, installed or started yet.
5. In the central node card, open **Cores**, select the cores you need, and click
   **Install selected**. The agent receives the request on its next poll. Watch
   the actual installation steps/status; a queued command is not a completed setup.
6. Add an inbound, choose its **Server / location**, then assign accounts to it.
   Existing inbounds cannot be moved between hosts. Create another inbound on the
   destination and attach the same accounts instead.

The installer optionally asks Yes/No before installing apt prerequisites. Answer
No to keep installation local. Kernel VPNs still require the matching kernel
modules, networking utilities and privileges. If provisioning requests a reboot,
reboot the **node**, not the central server. The agent does not reboot automatically.

## Cores and protocols

The agent reuses the panel's data-plane implementations: Xray-native protocols,
OpenVPN, L2TP, PPTP, OpenConnect, SSTP, IKEv2, kernel WireGuard, AmneziaWG, GRE,
MTProto and the built-in SSH proxy. The embedded RADIUS service is an internal VPN dependency. It can be controlled or disabled separately; selecting it restores the built-in service rather than installing an external daemon.

Selecting a core installs that core and its required dependencies. Xray and
geodata are also extracted when another VPN core needs routing/accounting. This
never selects every unrelated core. The agent binary carries bundled assets, so
its download size does not describe which cores are installed on disk.

IPsec is also selectable on both the central and node core-installation dialogs.
It installs the shared strongSwan engine; L2TP and IKEv2 still bring this dependency
automatically. Removing an explicit IPsec selection retains the engine while
another installed core needs it.

Kernel support depends on the node's OS/kernel. An implementation being available
in the panel does not guarantee that its kernel modules are available on every VPS.

## Offline installation and updates

Copy the architecture-matching release asset (`vpn-ui-node-amd64` or
`vpn-ui-node-arm64`) and `install-node.sh` to the location server. Verify the
release checksums before copying. Then run:

```bash
bash install-node.sh --binary ./vpn-ui-node-arm64 \
  --panel-url 'https://panel.example.com/YOUR_WEB_PATH/' \
  --pair-token 'TOKEN_COPIED_FROM_THE_CENTRAL_PANEL'
```

For x86-64, replace the binary name with `vpn-ui-node-amd64`. Answer No to the apt
question on an offline host. Central-panel connectivity is still necessary: this
means installation without downloading assets, not operation without management.

For an existing paired node, update with `bash install-node.sh --binary ./vpn-ui-node-arm64`.
The agent configuration, database and cumulative counters are retained. Do not
remove the agent database or reuse it for a different node. A fresh reinstall
needs a new node record; attach accounts to new inbounds rather than resetting
accepted counters on an existing record. Back up `/opt/vpn-ui-node` securely.

## Uninstall a location server

On the **node server**, run:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/install-node.sh) --uninstall
```

Answer Yes to confirm; No or EOF cancels. `--yes` confirms a scripted removal.
The installer stops/disables the node service, cleans the cores it installed,
then removes `/opt/vpn-ui-node` and the node systemd unit/drop-ins. Pairing credentials,
the local database and local binaries are removed. Cleanup failures retain the agent
files for diagnosis/retry. OS packages and host files of unknown provenance are kept;
recorded host configuration changes are restored where their backups are available.
A server with a central panel installation or symlinked node data is refused.

For offline removal, supply a **current** architecture-matching node binary:

```bash
bash install-node.sh --uninstall --binary ./vpn-ui-node-arm64
```

Older installed agents need the new cleanup command; the installer downloads a verified
current agent when necessary, or uses `--binary`. Removal does not need a live central
panel connection. The central node record remains and becomes offline; remove its
inbounds and then the node record from the central panel if retiring the location.
A fresh installation needs a new pairing record as described above.

## Connection and accounting

The node polls the central panel every second over verified TLS. Host diagnostics
refresh separately, normally every five seconds, so slow system probes cannot
delay command receipt. Meter-only heartbeats keep their cumulative reporting and
speed-threshold updates without rewriting unchanged client tables. The visible
Nodes page refreshes every second and avoids
overlapping list requests. Changes reconcile the affected VPN cores and Xray
routing, rather than restarting every unrelated protocol. No inbound
node management port, SSH password or remote admin login is needed. Allow the
panel's HTTPS port outbound and each configured VPN port inbound on the node.
Pairing codes expire after 15 minutes and can connect only one agent. Ordinary
node lists contain neither the agent token nor pairing credentials.

Cumulative reports and their sequence numbers persist in SQLite. Central billing
and accepted counters commit in one transaction, so retrying a lost response does
not bill the same bytes twice. Each location receives its account's remaining
shared quota. Bytes transferred after the last acknowledged report are deducted
from that local budget too. Different traffic multipliers within one node use the
highest active multiplier for that account, conservatively.

Shared quota and disable changes propagate at the polling interval; traffic
already in flight and concurrent use across locations can exceed a limit before
the next update. IP/session limits operate per node, not as a globally atomic
cross-server session lock. Online counts deduplicate account identities and stop
using stale node reports after 35 seconds.

If the agent cannot refresh its management lease for 90 seconds, it disables
admission and stops its VPN data plane while keeping counters. A fresh valid
snapshot restores service. This prevents a disconnected node serving indefinitely
with old quota/permissions; it also means a prolonged central outage interrupts
node service.

## Troubleshooting

```bash
systemctl status vpn-ui-node --no-pager
journalctl -u vpn-ui-node -n 100 --no-pager
```

Check the central node card's last error, core status and provisioning steps.
Use the exact HTTPS URL and web path. A certificate error requires a correct
certificate or trusted CA, not disabling TLS verification. A private CA supplied
at install time is copied to `/opt/vpn-ui-node/panel-ca.crt`.

The release workflow tests actual TCP forwarding through a selected Xray core and
returning those bytes to central quota accounting. Other protocol and kernel
implementations share the existing runtime; every kernel protocol has not been
live-tested on every supported distribution.

## Runtime controls and configuration

Update both the central panel (`deploy.sh`) and each existing node (`install-node.sh`, run again without pairing options). Existing node credentials, users and counters are retained. Older agents show an update notice and the new buttons stay disabled.

The Nodes page provides **Start**, **Stop** and **Restart** for the node's VPN services. The management agent stays connected, so a stopped location can be started remotely. Requests are persistent and remain pending until acknowledged by the agent. Start and Reconnect also enable the node. Reconnect queues a start request; it cannot bypass an unavailable network path. The agent keeps retrying after the 90-second lease expires and resumes automatically when a valid snapshot arrives.

**Core configuration** reuses the main panel editors. Xray opens the same graphical settings page (basics, routing, outbounds, DNS, reverse, balancers and advanced JSON), scoped to the selected node. Other cores open the same CodeMirror file editor: select the file, edit and choose **Save and apply**. Provider accounts, panel-managed outbound tunnels and outbound tests/traffic controls remain local-panel features and are not offered in the node editor. Changes are stored on that node and survive configuration regeneration and restart. **Reset** restores generated defaults. Xray edits are checked using the node's own binary and geo files; other cores use the same validation and rollback mechanisms as local core settings. Errors are returned in the configuration dialog.

Full file overrides for non-Xray cores replace generated configuration: later user/inbound changes may require resetting the override. Kernel-configured and built-in cores expose their assigned inbounds as JSON configuration targets in this same editor. Those edits are validated and stored centrally; generated account credentials, quota and subscription tokens are preserved. Start the node before applying an edit. Reading configuration is available while stopped.

Each installed core has its own Start, Stop, Restart, Configuration and Remove controls in the Cores dialog. Stop switches persist on the node, including across routine syncs and agent restarts. Remove keeps central inbounds, accounts and usage; reinstalling restores them. Uninstall progress and errors are reported by the agent. SSH/RADIUS are compiled into the agent, so removing them disables the feature rather than shrinking the binary. Shared dependencies cannot be stopped while active dependent cores need them; remove dependent cores before removing Xray. Shared IPsec services may affect more than one protocol.

Xray templates must preserve the reserved API inbound, API routing and traffic counters used for central accounting. The node validates a generated candidate before replacing the active template. Editing an `inbound-N.json` target changes only that inbound's listener, protocol and transport settings; clients stay under central account management. Reset applies to daemon-file overrides, not direct inbound edits.

The node installer uses English for all prompts, status messages and errors.

Run `bash install-node.sh` without arguments (or with `--menu`) for the interactive
node menu: install/update, status, start, stop, restart, recent logs and uninstall.
Uninstall still asks for confirmation. Copied pairing commands and commands with
`--binary` keep running directly without opening the menu. For a direct download
update without the menu, use `bash install-node.sh --install`.

In the node Xray editor, Advanced → Final node configuration displays the actual generated runtime file with enabled node inbounds. This view is read-only; edit managed inbounds using their forms and core settings using the template. It requires an updated node agent and an existing runtime file.

### Installing AmneziaWG

AmneziaWG needs a kernel module built for the node's running kernel. Its first
installation can take several minutes to download missing DKMS/compiler/header
packages and compile the module. The node core dialog shows prerequisite and
build steps, expandable command logs, and a reboot warning when required.
Already installed packages are reused, and package indexes are refreshed once
for that prerequisite batch. Existing node services keep running during an
additional core installation; central admission/quota updates and lease expiry
continue to apply. A fresh node starts its data plane after setup finishes.
Update the node agent as well as the central panel to receive these changes.

Removing a core pauses/stops that core while the node scheduler and unrelated
services stay active. Dependencies such as Xray/RADIUS still cannot be removed
while dependent installed cores need them. Quota synchronization and the central
lease continue during background removal. If an inbound/client update fails,
inspect the local node journal: `journalctl -u vpn-ui-node -n 100 --no-pager`.
The central report distinguishes connection, snapshot and core-start failures
and does not include configuration bodies or credentials.

### Reused inbound tags and report conflicts

The agent retains inactive inbound rows to preserve final cumulative meters.
When a new central inbound reuses an old tag, synchronization now releases that
tag from the retired local row inside the snapshot transaction. It keeps the
central routing tag, inbound IDs, client credentials and counters intact, and
also supports tag swaps between existing IDs. Updating the existing agent repairs
this conflict on its next valid snapshot; its database/configuration are retained.

The central panel records counter identities when issuing their scoped snapshot,
so removing an assignment before its first report does not reject its final meter.
Legacy unknown zero counters are ignored without granting permission for later
positive counters. Foreign positive usage and counter regression remain rejected.
The journal distinguishes HTTP 409 codes `counter_out_of_scope`,
`counter_regressed`, `sequence_gap` and `invalid_report`. Update both the panel
and agent for these diagnostics and counter-history handling.

</details>

<a id="guide-docs-offline-install-md"></a>
<details>
<summary>نصب آفلاین / Offline installation</summary>

**First stable release: v1.0.0.** The release contains four Linux binaries (panel and node, each amd64/arm64), two installers, the migration ZIP and `SHA256SUMS`. Check the architecture before choosing a binary; the installed panel compatibility filename ends in `-amd64` on both architectures. The agent installer opens a management menu when run without arguments; use `--install` for direct scripted update. See [all assets](README.md#release-assets).

## فارسی

باینری `vpn-ui-amd64` و اسکریپت `install-offline.sh` را از ریلیز رسمی **admin6501/vpn-ui** روی یک
دستگاه دارای اینترنت دانلود کنید و کنار هم روی سرور کپی کنید. `SHA256SUMS` اختیاری است، ولی برای
کنترل صحت انتقال پیشنهاد می‌شود. باینری باید از منبع مطمئن باشد: اسکریپت آن را با دسترسی root اجرا
می‌کند.

```bash
sudo bash install-offline.sh ./vpn-ui-amd64
```

پیام‌ها و پرسش‌های نصب آفلاین همیشه انگلیسی هستند. گزینهٔ قدیمی `--lang` برای سازگاری پذیرفته می‌شود، ولی زبان پیام‌ها را تغییر نمی‌دهد.

Linux amd64 یا arm64، Bash، systemd فعال و ابزارهای پایهٔ سیستم (از جمله coreutils و awk) لازم‌اند. باینری
شامل Xray، هسته‌های قابل‌حمل و داده‌های عمومی، ایران و روسیه است. برای برخی پروتکل‌ها، nftables،
iproute2، هدرهای کرنل/DKMS یا ماژول‌های WireGuard/AmneziaWG/PPP باید از قبل فراهم شوند. نصب پنل با
دو فایل انجام می‌شود؛ این دو فایل جایگزین بسته‌های سیستم‌عامل نیستند. آن بسته‌ها را قبل از محدود شدن
اینترنت نصب کنید یا بسته‌های مناسب همان توزیع و تمام وابستگی‌ها را جداگانه آفلاین منتقل کنید. برای
راه‌اندازی هسته‌ها صفحهٔ هسته‌ها را بررسی کنید؛ شکست مرحلهٔ پیش‌نیاز را نادیده نگیرید.

اسکریپت پیش از مرحلهٔ apt یک سؤال Yes/No می‌پرسد. با No (پیش‌فرض، از جمله ورودی بسته/EOF) هیچ
دانلودی انجام نمی‌شود. با Yes مخازن apt به‌روزرسانی و پیش‌نیازهای میزبان نصب می‌شوند؛ این مرحله
اینترنت لازم دارد. اگر مخزن یا نصب بسته شکست بخورد، خطا گزارش و نصب محلی پنل ادامه پیدا می‌کند. این
مرحله قبل از توقف سرویس پنل است؛ بسته‌های apt جزو بازگردانی فایل‌های پنل نیستند.

`VPNUI_OFFLINE=1` در یک drop-in سرویس ثبت می‌شود تا نصب خودکار بسته‌ها، کشف IP از سرویس‌های اینترنتی
و به‌روزرسانی خودکار geodata غیرفعال شوند. این گزینه VPN را قطع نمی‌کند و فایروال مسدودکنندهٔ تمام
اینترنت هم نیست. عملیات دستی مانند آپدیت از منو، WARP یا صدور گواهی همچنان اینترنت می‌خواهند؛ در
سرور محدود آن‌ها را اجرا نکنید.

نصب جدید: رمز تصادفی و پورت/مسیر چاپ می‌شود و نسخهٔ خصوصی اطلاعات ورود در پوشهٔ بکاپ ذخیره می‌شود.
IP چاپ‌شده در حالت آفلاین ممکن است `127.0.0.1` باشد؛ در مرورگر IP عمومی سرور یا دامنه را جایگزین
کنید. برای چاپ آدرس عمومی دلخواه:

```bash
sudo env VPNUI_PUBLIC_IP=YOUR_SERVER_IP bash install-offline.sh ./vpn-ui-amd64
```

نصب تازه HTTP است. اگر TLS موجود دارید، به‌روزرسانی آن را حفظ می‌کند؛ صدور/تمدید ACME به دسترسی
اینترنت نیاز دارد.

به‌روزرسانی: رمز، دیتابیس و تنظیمات قبلی حفظ می‌شود. قبل از تغییر، سرویس متوقف و باینری، SQLite و
WAL/SHM، منو، unit و drop-in در `/opt/vpn-ui/offline-backup.*` با دسترسی خصوصی ذخیره می‌شوند. در
خطای نصب فایل‌های قبلی بازگردانده می‌شوند. اسکریپت برای مسیر استاندارد `/opt/vpn-ui` است؛ سرویس با
مسیر باینری یا دیتابیس سفارشی را رد می‌کند. برای چنین نصب‌هایی همان unit و متغیر `VPNUI_DB_FOLDER`
را نگه دارید، سرویس را متوقف کنید، از پوشهٔ دیتابیس و باینری بکاپ بگیرید، باینری را دستی جایگزین و
سرویس را دوباره اجرا کنید.

پس از نصب، `systemctl status vpn-ui` و ورود با مرورگر را بررسی کنید. برای خطا
`journalctl -u vpn-ui -n 100 --no-pager` را بخوانید. فعال بودن سرویس به معنی تست اتصال VPN نیست.

برای خروج از حالت آفلاین در نصب استاندارد، بعد از بازگشت اینترنت:

```bash
sudo rm /etc/systemd/system/vpn-ui.service.d/90-offline.conf
sudo systemctl daemon-reload
sudo systemctl restart vpn-ui
```

اگر نام سرویس سفارشی است، `vpn-ui` را با نام آن جایگزین کنید. سپس پیش‌نیازهای هسته‌های ناقص را از
صفحهٔ هسته‌ها نصب کنید. با هر اجرای مجدد اسکریپت آفلاین، drop-in دوباره ساخته می‌شود.

## English

Installer messages and Yes/No prompts are always in English.

Transfer the release's `vpn-ui-amd64` and `install-offline.sh` into the same directory, optionally
with `SHA256SUMS`. Run:

```bash
sudo bash install-offline.sh ./vpn-ui-amd64
```

Requires Linux amd64 or arm64, Bash, an active systemd system and standard utilities (coreutils/awk). The
installer asks Yes/No before optional apt installation. No (the default, including EOF) keeps
installation local without downloads. Yes refreshes apt indexes and installs host prerequisites,
requiring connectivity. apt failures are reported and local installation continues. This happens
before stopping the panel; apt package changes are not part of panel-file rollback. Portable cores
and six base/IR/RU geodata files are embedded, but OS packages/kernel modules are not. Preinstall
the prerequisites for the protocols you use (nftables, iproute2, kernel headers/DKMS,
WireGuard/AmneziaWG/PPP as applicable). Missing packages are reported instead of attempting online
installation. Check the cores page after installing the panel.

A fresh database receives random credentials. Updates preserve credentials, TLS and database
settings. Private backups under `/opt/vpn-ui/offline-backup.*` include the stopped database and its
sidecars, binary, service configuration and menu; installation errors restore previous files. Custom
binary/database locations are rejected to avoid modifying the wrong database; back up and update
these manually, preserving their service environment.

The installer persists `VPNUI_OFFLINE=1` in the service drop-in `90-offline.conf`. This disables
package-install downloads, public-IP discovery and automatic geodata updates. It does not block VPN
networking or all manual internet operations. Manual updates, WARP and ACME issuance/renewal still
need connectivity. Printed localhost URLs must be changed to the actual server address; optionally
supply `VPNUI_PUBLIC_IP` for the installation report. New installs use HTTP.

To restore automatic online operations, remove
`/etc/systemd/system/vpn-ui.service.d/90-offline.conf`, run `systemctl daemon-reload` and restart
`vpn-ui` (substitute the actual unit name on custom units). Check service logs, browser access and
actual VPN traffic; a running service alone is not a connectivity test.

## بسته‌های apt / apt package list

| Purpose / کاربرد                         | Packages                                                       |
| ---------------------------------------- | -------------------------------------------------------------- |
| Certificates, download and archive tools | `ca-certificates`, `curl`, `unzip`, `openssl`                  |
| Conversion and database tools            | `python3`, `sqlite3`                                           |
| Host networking and modules              | `iproute2`, `nftables`, `kmod`                                 |
| Base utilities and scheduled tasks       | `coreutils`, `gawk`, `cron`                                    |
| Local kernel-module compilation          | `build-essential`, `dkms`, `pkg-config`                        |
| Running-kernel packages, when available  | `linux-headers-$(uname -r)`, `linux-modules-extra-$(uname -r)` |

باینری کامل، هسته‌های قابل‌حمل را فراهم می‌کند؛ apt ابزارهای میزبان را نصب می‌کند. اسکریپت کرنل
عمومی جدید را برای جایگزینی کرنل فعلی انتخاب نمی‌کند و خودش reboot نمی‌کند. اگر بستهٔ همان کرنل
موجود نباشد، آن را گزارش می‌کند؛ بررسی ماژول‌ها و راه‌اندازی پروتکل از صفحهٔ هسته‌ها همچنان لازم
است. در توزیع بدون apt این مرحله رد می‌شود و مدیر بستهٔ همان توزیع باید پیش‌نیازها را فراهم کند.

The full binary provides portable cores; apt supplies host utilities. Only matching running-kernel
package names are considered, when present in the refreshed repository metadata. The script does not
choose a replacement generic kernel or reboot the server. Check module availability and core setup
after installing. Non-apt distributions skip this optional step.

[فهرست مستندات / Documentation index](#documentation)

## ARM64 / aarch64

برای سرور ARM64 فایل `vpn-ui-arm64` را دانلود کنید و اجرا کنید:

```bash
sudo bash install-offline.sh ./vpn-ui-arm64
```

On ARM64, download `vpn-ui-arm64` instead of `vpn-ui-amd64`. The installed path remains
`/opt/vpn-ui/vpn-ui-amd64` for menu and migration compatibility; the executable and bundled cores
are native ARM64.

## Account overview and imported subscriptions

The overview refreshes account counts every ten seconds. Deleting an inbound preserves the shared
usage of accounts served by other inbounds. Expiry remains visible when a historical traffic row
is missing; missing historical usage still requires a database backup for exact recovery.
The subscription dialog shows a copyable URL alongside the QR code. New PasarGuard migrations
enable subscriptions and inherit the destination panel certificate for an unconfigured listener.
An already enabled subscription listener retains its own TLS settings.

</details>

<a id="guide-docs-client-renewal-md"></a>
<details>
<summary>Manual client renewal — v1.0.0</summary>

Use **Users → the client's three-dot menu → Renew**. Renewal clears current
upload/download usage on the account and all its inbound memberships, starts the
original package duration from now, and enables the account. It preserves the
traffic quota, subscription ID, all credentials, devices, peer addresses, group
assignments, speed/IP/device limits, and individual inbound access switches.
An account without a time limit stays unlimited in time; one without a traffic
limit keeps unlimited traffic. Clients without an assigned inbound can also be
renewed by the main administrator.

New packages created in the Users form record their full duration separately
from their expiry timestamp. Editing the duration updates that record; ordinary
edits, first use, freezing and renewal retain it. Older packages whose original
duration is unknown ask for their days on the first renewal and remember that
answer. The automatic-renewal setting is independent and is not enabled by this
action. Renewal starts a first-use package immediately.

Lifetime accounting and cumulative core/node cursors are retained so renewing
does not erase a representative's consumption, manufacture a refund, or bill old
node traffic twice. The visible current-period upload and download start at zero.
Representative blocking and deliberately disabled inbound memberships still
apply. Renewal does not grant access to additional inbounds.

Representatives need both user-update and usage-reset grants; the narrower scope
applies. Consumption-based representatives retain their measured usage and role
limits. Native prepaid traffic renewal uses existing reset pricing (the cleared
bytes); a days-per-GB package purchases the full package to restore its duration
and cannot exceed the representative's days-per-GB allowance. Administrators do
not incur a representative balance charge. All database changes, including
billing and membership usage, commit or roll back together.

API: `POST /panel/api/inbounds/renewClient/:email` with the usual authenticated
panel session. The optional `renewalDuration` field is an integer number of
milliseconds. Supply it for a legacy timed account with an unknown period. An
existing recorded period must match any supplied value; no-expiry accounts accept
only zero. The maximum supported period is 36,500 days. Renewing preserves the
account's subscription URL and connection configuration.


For the separate sales bot, renewal is additive and edits the existing client without resetting its consumption. The customer can select another plan in the service category. See [sales bot](#guide-telegram-bot-readme-sales-bot-md), [migration](#guide-docs-bot-location-migration-fa-md) and [integration API](api-reference.md#representative-and-bot-integration). The panel `renewClient` operation described above has different reset semantics.

</details>

<a id="guide-docs-panel-backup-restore-fa-md"></a>
<details>
<summary>پشتیبان‌گیری و انتقال VPN-UI</summary>

در صفحهٔ اصلی پنل، گزینهٔ دریافت بکاپ یک آرشیو نسخه‌بندی‌شده می‌سازد. دانلود دستی و ارسال زمان‌بندی‌شدهٔ ربات تلگرام از یک مسیر خروجی استفاده می‌کنند. مسیر API دریافت SQLite خام برای اسکریپت‌های قدیمی همچنان در دسترس است. فرم بازیابی فایل خام قدیمی و ZIP نسخهٔ ۱ را می‌پذیرد.

## محتوای آرشیو

- یک Snapshot سازگار SQLite شامل همهٔ جدول‌ها و رکوردهای ثبت‌شده، ارتباط کلاینت‌ها و ورودی‌ها، سهمیه و اعتبار، اطلاعات تمدید و رزرو، تنظیمات و اتصال‌های Telegram و تنظیمات پنل.
- دایرکتوری گواهی هم‌مسیر دیتابیس، شامل مخزن اصلی `cert/managed`، مخزن پروفایل‌های نام‌گذاری‌شده `cert/profiles`، نسخه‌های گواهی و لینک فعال، کلید خصوصی، زنجیرهٔ کامل، دفترچهٔ SSL Manager، ترجیح Auto Renew و وضعیت و حساب ACME.
- گواهی و کلید TLS پیکربندی‌شده برای رابط وب و Subscription، حتی اگر این جفت‌ها خارج از مخزن گواهی پنل باشند. در مقصد، نسخهٔ پشتیبان آن‌ها زیر دایرکتوری گواهی بازیابی می‌شود.
- برنامهٔ ACME و افزونه‌های DNS توسط همان باینری پنل در اولین استفاده استخراج می‌شوند. فایل‌های موقت کار، سوکت‌ها و قفل صدور همراه آرشیو نیستند.

## بازیابی روی مسیر نصب دیگر

1. همان نسخهٔ سفارشی پنل یا نسخهٔ سازگار را روی مقصد نصب کنید.
2. از گزینهٔ بازیابی در پنل استفاده کنید. برنامه مسیرهای داخل آرشیو، سلامت SQLite و جفت گواهی و کلید فعال را پیش از جایگزینی بررسی می‌کند. قبل از اعمال تغییر، آرشیو بازیابی جداگانه با دسترسی `0600` روی مقصد نگه داشته می‌شود.
3. مسیرهای مصرف‌کنندهٔ SSL Manager در تنظیمات پنل، اشتراک و تنظیمات ورودی‌ها به مسیر گواهی مقصد منتقل می‌شوند. لینک فعال نسبی است و مسیرهای نصب استاندارد ACME هم به مقصد بازنویسی می‌شوند.
4. زمان بازیابی را هماهنگ کنید. بازیابی از مسیر موجود جایگزینی دیتابیس استفاده می‌کند و برای فعال‌شدن پیکربندی بازیابی‌شده به راه‌اندازی مجدد کنترل‌شدهٔ هسته و پنل نیاز دارد. گرفتن بکاپ به Restart نیاز ندارد.
5. SSL Manager، سرویس HTTPS پنل و Subscription و تنظیمات Auto Renew را پس از بالا آمدن کنترل کنید.

DNS، اعتبارنامه‌ها و مجوزهای خارجی و امکان رسیدن CA به HTTP/DNS Challenge باید روی سرور مقصد برقرار باشند. فایل‌های دلخواه بیرون از مخزن SSL، به‌جز جفت‌های TLS رابط وب و اشتراک که صریحاً بسته‌بندی می‌شوند، و فایل‌ها و سرویس‌های خود Nodeهای راه دور در آرشیو پنل نیستند. فایل SQLite قدیمی دادهٔ خارج از دیتابیس را ندارد و نمی‌تواند گواهی غایب را بازیابی کند.

</details>

<a id="guide-docs-groups-fa-md"></a>
<details>
<summary>گروه‌های پویا و مهاجرت کاربران فعلی</summary>

**نسخهٔ پایدار v1.0.0:** گروه‌ها مرجع دسترسی قابل استفادهٔ مجدد هستند؛ مالک و مجوزهای مدیر/نماینده همچنان محدودهٔ عملیات را محدود می‌کنند. تغییر گروه نباید رمز یا شناسهٔ ساب را عوض کند. تمدید دستی هم عضویت و دسترسی را بازنشانی نمی‌کند. [راهنمای پنل](#guide-docs-panel-guide-md) و [تمدید](#guide-docs-client-renewal-md).

در اولین اجرای نسخهٔ جدید، برای هر اینباند موجود یک گروه جدا با نام اینباند و شناسهٔ آن ساخته می‌شود. هر کاربر دقیقاً عضو گروه‌های متناظر با اینباندهای فعلی خودش می‌شود. مثلاً کاربری که اینباندهای ۲ و ۵ را دارد، عضو گروه‌های همان دو اینباند می‌شود؛ کاربری که فقط اینباند ۲ را دارد، فقط عضو گروه آن خواهد بود.

مهاجرت تنظیمات اتصال را بازنویسی نمی‌کند. نام کاربر، رمز، UUID، کلیدهای مخصوص پروتکل، حجم و مصرف، تاریخ انقضا، وضعیت فعال یا غیرفعال هر اتصال و لینک اشتراک حفظ می‌شوند. فرایند یک بار و داخل تراکنش اجرا می‌شود؛ شکست فرایند، گروه یا عضویت ناقص باقی نمی‌گذارد.

پس از آپدیت:

1. مدیر دارای مجوز مشاهده و ساخت/ویرایش گروه، از منوی «گروه‌ها» گروه می‌سازد یا ویرایش می‌کند.
2. اینباند جدید ابتدا ساخته می‌شود و سپس باید به یک گروه اضافه شود. راه‌اندازی مجدد پنل برای اینباندهای جدید گروه خودکار نمی‌سازد.
3. در ساخت، ویرایش و ساخت گروهی کاربران، گروه انتخاب می‌شود؛ اینباندها از اجتماع گروه‌های انتخاب‌شده محاسبه می‌شوند.
4. مدیر اصلی در ویرایش نقش نماینده می‌تواند «گروه‌های مجاز» یا «اجازهٔ همهٔ گروه‌ها» را تنظیم کند. در فرم افزودن و ویرایش نماینده هم گروه انتخاب می‌شود و نیازی به واگذاری جداگانهٔ اینباند نیست. دسترسی اینباند نماینده از گروه‌های انتخاب‌شده محاسبه می‌شود و با تغییر گروه به‌روز می‌شود.

افزودن یا حذف اینباند در گروه، برای همهٔ کاربران آن گروه اعمال می‌شود. اگر کاربر از گروه دیگری هم به همان اینباند دسترسی داشته باشد، آن اتصال حفظ می‌شود. خالی کردن گروه، حساب و اعتبار کاربران را حذف نمی‌کند و با افزودن دوبارهٔ اینباند، اعضای قبلی دوباره سرویس می‌گیرند. اگر ظرفیت یک اینباند کافی نباشد یا ترکیب پروتکل‌ها ناسازگار باشد، کل تغییر گروه رد می‌شود و وضعیت قبلی باقی می‌ماند.

گروهی که کاربر دارد یا در نقش نماینده استفاده شده، پیش از انتقال کاربران یا تغییر نقش قابل حذف نیست. تغییر صرف نام گروه، تنظیمات کاربران را بازنویسی نمی‌کند.

باگ ذخیرهٔ نمایندهٔ منتقل‌شده از بکاپ نیز رفع شده است: تغییر مشخصات یا الزام تأیید دومرحله‌ای، دسترسی‌های قبلی را حفظ می‌کند. دسترسی افزوده‌شده با گروه‌های مجاز نقش بررسی می‌شود. خطای ذخیره داخل فرم نمایش داده می‌شود و فرم برای اصلاح باز می‌ماند.

## گروه‌های منتقل‌شده از بکاپ پاسارگاد

آپدیت، گروه‌های اصلی را از اطلاعات ذخیره‌شدهٔ بکاپ، با نام، شناسهٔ مبدأ، اینباندها و وضعیت غیرفعال بازیابی می‌کند. این گروه‌ها با برچسب PasarGuard در صفحهٔ گروه‌ها قابل مدیریت هستند. نیازی به واردکردن دوبارهٔ بکاپ نیست.

گروه‌های جداگانهٔ اینباندها و عضویت کاربران فعلی طبق مهاجرت قبلی حفظ می‌شوند. کاربران خودکار عضو گروه بزرگ‌تر پاسارگاد نمی‌شوند؛ چنین کاری ممکن است ورودی اضافه به آن‌ها بدهد. عضویت اصلی کاربران در گروه‌های بکاپ‌های قدیمی به شکل مستقل نگه‌داری نشده بود؛ از روی اینباندها هم نمی‌توان آن را با قطعیت بازسازی کرد. برای انتقال کاربران فعلی به یک گروه اصلی، در ویرایش کاربر یا عملیات گروهی گروه مقصد را انتخاب و گروه‌های جایگزین قبلی را حذف کنید.

نماینده‌های قدیمی به گروه‌هایی منتقل می‌شوند که اجتماع اینباندهایشان دقیقاً با دسترسی فعلی برابر است. گروه اصلی پاسارگاد فقط وقتی واگذار می‌شود که تمام اینباندهای آن از قبل در دسترس نماینده بوده باشند؛ برای بخش باقی‌مانده از گروه‌های تک‌اینباندی استفاده می‌شود. تغییر دستی محدودیت نقش در پنل حفظ می‌شود. پس از مهاجرت، مجوزهای قدیمی اینباند دیگر منبع دسترسی نماینده نیستند.

غیرفعال‌کردن گروه، اتصال‌های مختص آن را از اعضا و دسترسی‌های نمایندگان می‌گیرد؛ عضویت و حساب باقی می‌ماند. گروه غیرفعال برای ساخت کاربر قابل انتخاب نیست. فعال‌کردن مجدد گروه، با همان کنترل ظرفیت و سازگاری پروتکل انجام می‌شود.

## نقش‌ها و دسترسی ادمین‌ها

در نقش‌های ادمین چهار مجوز مستقل «مشاهدهٔ گروه‌ها»، «ساخت گروه»، «ویرایش گروه» و «حذف گروه» وجود دارد. مجوز مشاهده، صفحه و فهرست گروه‌ها را باز می‌کند؛ هر تغییر به مجوز همان عملیات هم نیاز دارد. این مجوزها در حالت «مجوزهای سفارشی» ادمین هم قابل تنظیم‌اند. مجوزهای مدیریت خود اینباندها همچنان جدا هستند.

در ساخت و ویرایش ادمین، گروه‌های قابل دسترسی انتخاب می‌شوند. این انتخاب محدوده را تعیین می‌کند؛ نقش یا مجوزهای سفارشی تعیین می‌کنند ادمین در آن محدوده چه کاری می‌تواند انجام دهد. تغییر ورودی‌های گروه، دسترسی ادمین‌های عضو را خودکار به‌روز می‌کند. برای مدیریت زیرساخت، گروه غیرفعال هم برای ادمین قابل دسترسی می‌ماند تا بتواند تنظیم و فعالش کند؛ مشتری جدید از گروه غیرفعال سرویس نمی‌گیرد.

آپدیت، دسترسی ادمین‌های قبلی را یک بار به گروه‌های معادل تبدیل می‌کند، بدون اینکه ورودی اضافه‌ای به آن‌ها بدهد یا عضویت و اطلاعات مشتریان را تغییر دهد. اگر گروه فعلی شامل ورودیِ خارج از دسترسی ادمین باشد، برای حفظ محدودهٔ دقیق، گروه تک‌ورودی مناسب استفاده یا ساخته می‌شود. دارندگان قبلی مجوز ویرایش اینباند که از قبل همهٔ عملیات گروه را داشتند، مجوزهای معادل گروه را می‌گیرند؛ تغییرات بعدی نقش و لغو دسترسی با ری‌استارت برنمی‌گردد.

ادمین سازنده می‌تواند ورودی جدیدِ بدون گروه را تنظیم کند و سپس خودش یا مدیر آن را به گروه مناسب اضافه کند. ورودی جدید خودکار گروه‌بندی نمی‌شود. پس از اولین تخصیص گروه، دسترسی فقط از گروه‌ها پیروی می‌کند؛ حذف آن از گروه، دسترسی قبلی سازنده را زنده نمی‌کند.

## ساخت و جایگزینی اینباند

اینباند را می‌توان پیش از ایجاد هر گروهی ساخت. فرم افزودن و کلون، فقط شنوندهٔ بدون کاربر می‌سازند؛
تغییر الگوریتم Shadowsocks هم کاربر تصادفی ایجاد نمی‌کند. بعد از حذف اینباند، پیوند گروه به آن حذف
می‌شود ولی حساب و مصرف حفظ می‌شود. اینباند جدید با همان نام و پورت را دوباره در گروه انتخاب کنید؛
شناسه و دسترسی اینباند حذف‌شده خودکار به آن منتقل نمی‌شود.

</details>

<a id="guide-security-audit-fixes-md"></a>
<details>
<summary>Security audit fixes — 2026-10-14</summary>

## Stable v1.0.0 security scope

The first stable release retains authenticated sessions bound to account security state, protected owner operations, role/assignment checks, representative two-factor enrollment, verified node TLS/leases and private backups. The pinned toolchain/dependency checks are defined by [go.mod](go.mod) and the [release workflow](.github/workflows/release.yml), including dependency scanning. Per-request HTML language isolation prevents concurrent visitors changing each other's displayed locale. Subscription tokens and exported client profiles remain secrets.

Dated audit findings below are records of the examined source and fixes, not a guarantee that a running server is uncompromised. Database/configuration comparison alone cannot inspect every live runtime or host persistence mechanism. Do not disable TLS/origin/authentication protections to diagnose access issues. For backup and operating procedures see the [panel guide](#guide-docs-panel-guide-md).

Delegated settings follow-up: the explicitly granted panel-settings permission
now opens and manages the complete settings page through roles or custom grants,
including Telegram, LDAP, certificates and the systemd service. Settings API
routes use this grant rather than an additional owner-only check. Per-account
password/2FA operations still target only the caller, and the retired global 2FA
secret is never returned. Protected owner-account edits, database access and
executable replacement retain their separate guards. API tests cover manual and
role grants, absent/revoked permissions and input validation; Chromium verifies
load/save/reload in English and Persian.

These fixes address the six confirmed findings reviewed against
`67cb5d40a85764a28fb26e3f7c227486d75e3242`. Update both the central panel and
location agents to receive the embedded Xray fix.

| Finding | Change | Compatibility checks |
| --- | --- | --- |
| A1: OpenVPN directive injection | Validate DNS as IP addresses and reject control characters in certificate paths, both on writes and configuration generation. Quote paths using OpenVPN token escaping. | IPv4/IPv6 DNS, paths containing spaces and quotes, inline certificates, optional TLS-Crypt, and both TCP/UDP exports. |
| A2: host file transfer through node snapshots | Read only active, protocol-specific certificate fields. Require regular, bounded files with valid certificate/key/static-key material. Stage bundles before publishing them. | Certificate chains, managed renewal symlinks, native OpenVPN static keys and ordinary node synchronization. |
| A3: SSH host key exposure | Redact the singular `hostKey` from representative inbound reads, including the shared WebSocket read model. | Keep the representative's own SSH credentials and retain the stored server identity. |
| A4: incomplete socket setup reported as ready | Propagate listener controller and configured socket-option failures. Preserve the existing unsupported optional TCP timeout fallback and explicit MPTCP behavior. | Actual TCP/UDP TPROXY sockets, socket marks, normal TCP and existing native VPN data-plane tests. |
| A5: overview status permission bypass | Apply Overview permission checks to server status/history endpoints and revalidate live roles before WebSocket status delivery. Remove global traffic from representative status and hide its graph. | Assigned client operations, UUID generation, own representative quota and client refreshes after Overview revocation. |
| A6: Telegram backup without owner authorization | Require the panel owner and Overview management on `POST /panel/api/backuptotgbot`; GET cannot trigger a backup. | Owner access and rejection of delegated managers and non-owner super administrators; tests never send a Telegram message. |

## Certificate path permissions

A delegated inbound administrator can keep an existing certificate binding, use
inline certificate material, or choose a certificate from SSL Manager. Only the
panel owner can introduce a new external file path through inbound creation,
editing or import. Existing certificate paths and renewal links remain in place;
this change does not move certificates or replace client keys.

## Existing SSH host keys

The redaction fix does not rotate server host keys, which would invalidate
clients' existing host-key pins. If an untrusted representative previously had
access to an SSH inbound, the owner should rotate that inbound's host key and
update affected clients' trusted fingerprints.

## Verification scope

Regression tests cover the six reported cases and corresponding allowed
behavior. The release workflow also exercises both CPU architectures, native VPN
integration, node billing and synchronization, subscriptions, browser navigation,
installation/rollback and dependency scans. These checks do not replace testing
an operator's own firewall, kernel and client networks.

## Representative Overview permission follow-up

An imported or default representative role can contain `system.read=true` while
that representative's explicit Overview switch is off. The switch now governs
navigation, direct page access, server APIs and live WebSocket status consistently.
It also governs Overview management separately. Removing access hides an already
open dashboard and navigates back through the server's current page permissions;
client operations remain available. Host status/Xray events are withheld without
the required view permission, and Overview responses use `Cache-Control: no-store`.

</details>

<a id="guide-security-md"></a>
<details>
<summary>Security and deployment</summary>

## Stable v1.0.0 security scope

The first stable release retains authenticated sessions bound to account security state, protected owner operations, role/assignment checks, representative two-factor enrollment, verified node TLS/leases and private backups. The pinned toolchain/dependency checks are defined by [go.mod](go.mod) and the [release workflow](.github/workflows/release.yml), including dependency scanning. Per-request HTML language isolation prevents concurrent visitors changing each other's displayed locale. Subscription tokens and exported client profiles remain secrets.

Dated audit findings below are records of the examined source and fixes, not a guarantee that a running server is uncompromised. Database/configuration comparison alone cannot inspect every live runtime or host persistence mechanism. Do not disable TLS/origin/authentication protections to diagnose access issues. For backup and operating procedures see the [panel guide](#guide-docs-panel-guide-md).

## Security update (2026-10-11)

This update fixes confirmed issues in the panel:

- Submitted login passwords no longer enter logs or Telegram login notifications.
- Signed login cookies are bound to current credentials and two-factor settings.
  Password changes and disabling an administrator revoke previous sessions;
  logout revokes every session for that account, including copied cookies.
  Existing WebSockets revalidate credentials before sending each update.
- Existing authenticators cannot be replaced using a new authenticator's code.
  First-time authenticator enrollment requires the current password.
- Login and credential-change requests have bounded bodies and rate limits.
  Untrusted forwarded IP headers cannot bypass the per-IP limit.
- Browser requests and WebSocket upgrades check the complete origin, including
  scheme and port. Config previews and connection logs display untrusted values
  as text rather than executable HTML.
- Database files, SQLite sidecars and newly created database backups use mode
  0600. New database directories use mode 0700.
- Known vulnerable Go dependencies were updated in both the panel and embedded
  Xray. The custom QUIC fork retains its transport features and includes the
  upstream HTTP/3 trailer decoding fix (GO-2026-5676).

Hysteria managed inbounds reject shared fallback authentication when their account
list is empty. Duplicate credentials cannot replace another account. Removed accounts
cannot open new TCP streams or continue sending UDP datagrams on an authenticated
QUIC connection; authentication state is synchronized with stream dispatch.

All users must log in again after installing this update. Update both the panel
and dedicated node agents. For each existing node, then request installation
of Xray again from the central panel's Nodes → Cores page. This refreshes the
on-disk Xray binary; updating the agent alone preserves existing installed cores.

Old logs, Telegram messages and backups are not erased by this update. If login
failures or incorrect two-factor codes were submitted on an older version,
rotate the affected panel passwords and restrict access to those old records.
Existing copies of backups may still have their old filesystem permissions.

## Browser navigation and domain checks

User-initiated top-level GET navigation to the registered panel HTML pages is allowed
through Fetch Metadata checks, including the existing-session redirect after opening
an external link. Login and role/permission guards still decide access. The exception
matches the configured base path and registered route exactly; it does not permit
cross-site API reads, POST requests, iframes, logout or WebSocket connections. Explicit
foreign Origin headers remain rejected.

Domain checks compare DNS names without case or a final root dot and normalize IP
literals; other domains and malformed authorities remain forbidden. Panel middleware
403 responses are not cached and include `X-VPN-UI-Error: origin-rejected` or
`domain-rejected` for diagnosis without exposing credentials or the private base path.

## HTTPS and reverse proxies

Use HTTPS for browser access. HTTP cannot protect passwords or cookies in transit.
Native panel TLS sets Secure login cookies automatically.

The default configuration trusts no reverse proxy headers. If HTTPS terminates
at a proxy, configure only its actual IP addresses or CIDRs using the service
variable `VPN_UI_TRUSTED_PROXIES`. For a local reverse proxy, for example:

```ini
# systemctl edit vpn-ui
[Service]
Environment="VPN_UI_TRUSTED_PROXIES=127.0.0.1,::1"
```

Then run `systemctl daemon-reload` and `systemctl restart vpn-ui`. The proxy must
preserve the public Host header and overwrite X-Forwarded-Proto and forwarded
client IP headers. Restrict direct access to the backend when using a proxy.
Do not trust 0.0.0.0/0 or ::/0.

## Administrative permissions

The historic first active administrator is recorded as the protected panel owner
on upgrade; new installs mark the initial account as owner. Ownership is independent
of the super-administrator switch. The active owner retains administrator and role
management, so it can restrict its operational permissions without losing recovery
access. Other super administrators cannot edit, disable or delete that account, or
change a role assigned to it.

Database export/restore, executable replacement, private authentication settings and
central daemon configuration writes additionally require the protected owner. These
operations could otherwise bypass account protection. Node management remains an
explicit delegated permission and applies to the remote node.

Administrator roles are live permission sets. Existing sessions use the current
role on each request; missing roles grant no operational permissions. Inbound access
is assigned per administrator. Roles never grant super-administrator status or panel
ownership. Assigned roles must be detached before deletion. The owner can repair a
missing role through administrator management.
Protect database backups: they contain credential hashes, VPN credentials and
subscription tokens. The panel's process and root account require protection.

## Verification and scope

Regression tests cover authentication, credential changes, copied-cookie
revocation, cross-origin requests, proxy spoofing, private database/backup modes,
role and ownership boundaries, and browser HTML injection. CI scans the panel
and embedded Xray with govulncheck and tests the backported QUIC trailer limit.
The final scan finds no affected symbols or imported packages. The unused
`golang.org/x/crypto/openpgp` package has an advisory without a fixed version;
neither the panel nor Xray imports it.

This review is not a guarantee that all vulnerabilities are absent. Other bundled
third-party VPN engines and live-server operating-system configuration have not had a
complete penetration test as part of this review.

Report suspected vulnerabilities privately to the repository owner before
posting credentials, tokens or exploit details publicly.

</details>

<a id="guide-account-slot-plan-md"></a>
<details>
<summary>Stable account addressing</summary>

## v1.0.0: current behavior

Account slots are persisted identities, not the current row order. Deleting another account must not renumber existing peers. User/device limits reserve address capacity; changing them can require reconciliation. Back up before importing or repairing slot assignments. A membership change is not a credential reset.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/vpnrange.go](web/service/vpnrange.go) ·
[web/service/account_slot_test.go](web/service/account_slot_test.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/account-slot-plan.md).

</details>

<a id="guide-accounts-upgrade-guide-md"></a>
<details>
<summary>Upgrading to the accounts model</summary>

## Stable release account rules

v1.0.0 retains existing identities and usage during upgrade. An unassigned account can be managed by the protected owner; the backfill invariant below describes migration of old served accounts, not a rule requiring every newly created account to have a membership. Groups control reusable assignments. Distinct accounts sharing a subscription ID stay separate accounts and quotas. Current-period counters, lifetime representative usage and cumulative node cursors must not be confused.

Manual **Renew** resets current usage, restarts the recorded duration and enables the account without changing credentials/access; unknown old durations prompt for days. Ordinary **Reset traffic** does not restart expiry. See [renewal](#guide-docs-client-renewal-md) and [panel operations](#guide-docs-panel-guide-md). Back up consistently before migration/repair; usage repair cannot reconstruct historical source-inbound attribution that was never recorded.

> This guide describes the account layer, not importing a PasarGuard ZIP. For ZIP conversion use
> [the migration guide](#guide-migration-install-migration-fa-md). Representative ownership follows the
> [current role/account model](#guide-reseller-plan-md).

What happens to a live panel when this version starts, what it does to your data, and how to get
back if you want to.

Written for the case that matters: a panel with hundreds of sold accounts, being upgraded by an
operator who cannot afford to move a single address or invalidate a single installed client config.

---

## 0. The short version

The accounts backfill is designed to preserve existing client data while adding account/membership
records. Preparatory subscription-ID and slot migrations may also populate missing metadata. Back up
the stopped database before upgrading and verify actual subscriptions and VPN connectivity
afterwards.

The new capability is opt-in per account: until you tick a second inbound on somebody, every account
behaves exactly as it did before.

---

## 1. What actually runs on first start

In order, on every start (not only the first):

1. `MigrationSubIds` and `MigrationAccountSlots`, which already ran in previous versions.
2. **A tagged database backup**, once, to `<db dir>/backups/vpn-ui_pre-accounts_<timestamp>.db`
   (with its `-wal`/`-shm` sidecars). The WAL is checkpointed first so the copy is as close to a
   point-in-time snapshot as a file copy gets. **If this fails, the migration does not run at all.**
   The panel starts normally on the legacy model and logs an error. An upgrade without a good backup
   is not worth it.
3. **`MigrationAccounts`**, the backfill.

### The one property everything rests on

> `MigrationAccounts` is **additive only**. It inserts into `accounts` and `account_inbounds`. It
> never writes to `inbounds`, `client_traffics`, `reseller_clients` or `inbound_client_ips`.

That single constraint is what makes the upgrade safe, and it buys four things for free:

- A failed backfill rolls back its transaction; protected client data stays unchanged. Schema
  creation and other migrations can still change database bytes.
- There is no half-migrated state you could be left serving from. `settings.clients` stays the truth
  the whole time, and every daemon, config generator and address allocator keeps reading it
  unchanged.
- An **older binary put back afterwards ignores both new tables** and behaves exactly as it did
  before.
- The pass can be aborted, retried or skipped with no consequence.

There is a test that snapshots all four of those tables before and after the pass and fails loudly
if a single byte moved (`TestMigrationAccountsIsAdditiveOnly`).

### The verification gate

Before the transaction commits, three invariants are checked:

1. Every client entry with an email has exactly one account and exactly one membership on that
   inbound.
2. Every account has at least one membership.
3. **The projection round-trips.** Re-rendering each account back into a client entry reproduces the
   entry that is stored.

If any check fails the **whole pass rolls back**, the migrated flag stays unset, and the panel runs
on the legacy model exactly as before. Half-enabling is not an option.

Check 3 compares _effective meaning_, not stored bytes, and the difference is deliberate. An absent
JSON key equals its zero value (`model.Client` declares `totalGB`, `subId`, `comment` and friends
without `omitempty`, so entries written by older binaries are simply missing keys the projection now
writes as zeros); `email` folds through the same lower-and-trim rule identity is compared by
everywhere else; and a missing `slot` falls back to the list index, which is the address the account
is on right now. A byte-identity gate would have rolled the migration back on essentially every
upgraded panel.

---

## 2. Cases it handles, and how

| Case                                         | What happens                                                                                                                                                                                  |
| -------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Client with no email                         | Skipped and counted. No email, no account identity.                                                                                                                                           |
| `"bob "` and `"bob"`                         | Folded into ONE account. They were always the same person.                                                                                                                                    |
| Same email on two inbounds, same values      | One account, two memberships. This is the feature.                                                                                                                                            |
| Same email on two inbounds, DIFFERENT quotas | First inbound (lowest id) wins, both memberships created, the divergence is **recorded in the report**. Reachable only through a DB import or a hand-edited DB; the service layer refuses it. |
| Copied accounts `bob` and `bob_5`            | Stay **two separate accounts**. They have separate emails and separate quotas, which is what they are. No merge is guessed from the suffix.                                                   |
| Unparseable settings JSON on one inbound     | That inbound is skipped and listed in the report. It stays on the legacy path and keeps working. The rest migrate.                                                                            |
| Client with no `slot`                        | Stamped with its list index, which is the address it is already on.                                                                                                                           |
| wg-c / awg per-device keypairs               | Preserved verbatim. See section 5.                                                                                                                                                            |
| Orphaned `client_traffics` rows              | Left alone.                                                                                                                                                                                   |

The report (accounts created, memberships created, inbounds skipped, clients skipped, conflicts) is
stored in the settings table under `accountsMigrationReport`.

---

## 3. Using the feature

An account is put on several inbounds by sending a repeated `inboundIds` field to the existing
routes:

```
POST /panel/api/inbounds/addClient
POST /panel/api/inbounds/updateClient/:clientId
```

Bodies are **form-urlencoded**, not JSON (the panel posts everything through `Qs.stringify`, and Gin
binds with `ShouldBind`).

```
id=3&inboundIds=3&inboundIds=7&inboundIds=9&settings={"clients":[{...}]}
```

Semantics, and the distinction matters:

- **`inboundIds` absent** means "just the inbound in the body". This is what every existing caller
  sends, so the Telegram bot, the bulk paths and any script you already wrote keep behaving exactly
  as before.
- **`inboundIds` present** means "these inbounds and no others". Unticking one **removes** the
  account from it.

### What it refuses, and why

**Two inbounds of the same protocol, for l2tp, pptp and ikev2.** Those three authenticate through a
shared daemon that sends a bare NAS-Identifier (`l2tp`, not `l2tp-3`), so the RADIUS server cannot
tell which inbound a login belongs to and resolves it to whichever has the lower id. The account
would be created, appear on both, log in fine, and always be served by one of them, silently taking
that inbound's address range and user limit.

`openvpn`, `openconnect` and `sstp` already send `<proto>-<inboundId>` and resolve exactly, so two
memberships on those are allowed.

### Ownership

Every id in `inboundIds` is checked against the caller's grants, not just the target. Adding and
removing are authorized separately: you may only remove an account from an inbound you own, so
editing a shared account without ticking an inbound you cannot see leaves it alone rather than
unprovisioning it.

---

## 4. What this fixes on the way

These were live bugs before the accounts layer and are fixed by it. If you have ever used **Copy
Clients**, you have been exposed to them.

- **Quota depletion was inbound-scoped.** One traffic row names one inbound, so when an account ran
  out of traffic it was removed from that inbound only and **kept passing traffic on every other
  one**, while still billing into the same row. `up + down` grew past `total` forever with `enable`
  already false. Free traffic, silently. (Three separate code paths had this: the disable sweep, the
  generated Xray config, and the live no-restart push.)
- **Delayed start and auto-renew converted on one inbound only**, so the others kept a negative
  expiry forever and rendered as "delayed start" on an account whose clock had been running since
  its first connection.
- **An account on vless AND l2tp lost its vless routing rule.** The moment an email had any tunnel
  address it was moved out of the rule's `user` list and replaced by a source-IP match, which covers
  tunnel addresses only.
- **Admin visibility was decided by whichever inbound the traffic row named.** An admin holding
  inbound B but not A was denied every per-client route for a client sitting in their own inbound.
- **No validation existed on emails, subIds or VPN usernames.** The credential VPNs authenticate out
  of whitespace-delimited, line-oriented files (so a newline in a username appends a record the
  operator never created), the openvpn per-client block is a file _named_ after the username (so a
  `/` or `..` escapes the directory), the subId is used directly as the `/sub/<subId>` path
  component, and Xray's counter is named `user>>><email>>>>traffic` (so a `>` misattributes traffic
  between accounts). None of it was rejected anywhere.

  Now enforced on all four write paths: `AddInbound`, `UpdateInbound`, `AddInboundClient` and
  `UpdateInboundClient`. Each is separately reachable from the API, so any one left out would be a
  hole the whole class walks through.

  **The upgrade itself cannot strand anyone, and neither can a legacy account.** Only entries that
  actually CHANGED are held to the rules. The whole-inbound save posts every client on the inbound,
  so without that exemption a single account created years ago with a space in its username would
  fail validation on every later save, and the operator could not change the inbound's DNS, rename
  it, or add an unrelated account until they first fixed that one row. On a panel with hundreds of
  sold accounts that would be an upgrade that bricks an inbound.

  So: a pre-existing bad value keeps working, stays deletable, and can still have its quota or
  expiry edited. What it cannot do is be edited into a _different_ bad value, because the exemption
  is on the exact (email, subId, username) triple: touch any part of it and the whole triple is new
  and is held to the current rules. Creating a bad value is refused outright.

---

## 5. Why the projection cannot lose your data

`settings.clients` remains the only thing every daemon, allocator and config generator reads.
Accounts are rendered back _into_ it. Two rules make that safe:

1. **Overlay, never rebuild.** Rendering starts from the entry that is already there and writes only
   the fields the account owns. This is load-bearing: `model.Client` does not model wg-c/awg
   `devices[]` at all, so a rebuild-from-known-fields would have destroyed **every per-device
   WireGuard keypair on first write**, invalidating configs already installed on your users'
   devices. The membership row also keeps the original entry verbatim.
2. **Splice in place, never reorder.** Position is load-bearing: an account with no explicit slot
   falls back to its index in `clients[]`, so compacting the array would move live sessions onto
   other accounts' tunnel addresses. Every pool-protocol entry is written with an explicit slot so
   this cannot happen.

---

## 6. Getting back out

Three levels, in increasing order of bluntness.

### 6.1 Binary rollback

The two tables are additive, so an older binary ignores them and reads `settings.clients` unchanged.
Clean right up until you create your first multi-inbound account; lossy after that, because the
non-home inbounds lose quota enforcement again.

### 6.2 `/opt/vpn-ui/vpn-ui-amd64 revert-accounts`

Drops the accounts layer and clears the migrated flag.

On a panel where every account is on ONE inbound this is **exactly a no-op for the data plane**:
every account keeps its entry, credentials and address, and only the two index tables go.

It **refuses** while any account is on several inbounds, and names them. That refusal is the point,
not an inconvenience: dropping the tables there would leave several settings entries sharing one
email and one `client_traffics` row, which is the shape that leaks quota between inbounds. Put those
accounts back on a single inbound first (edit the client, untick the extras), then re-run it.

### 6.3 The pre-accounts backup

`<db dir>/backups/vpn-ui_pre-accounts_<timestamp>.db`, taken before the first pass. Stop the panel,
put the file back, start it.

---

## 7. Known limits

- **Two inbounds of the same protocol** are refused for l2tp, pptp and ikev2 (see section 3).
  Lifting it needs per-inbound NAS-Identifiers in those three shared daemon configs.
- **Traffic multipliers cannot be attributed for the Xray-native protocols.** The core's own counter
  is named `user>>><email>>>>traffic>>>uplink` with no inbound component, so an account on vless
  _and_ trojan gets one number covering both and there is nothing to attribute it by. Those bytes
  bill at the **highest** multiplier among the account's inbounds, so the ambiguity can only
  over-bill, never hand out free traffic. The tunnel protocols and the two relays are billed at
  their real source.
- **Address pool consumption multiplies.** One account on l2tp + pptp + openvpn + openconnect at K=1
  consumes 4 slots and 5 addresses (openvpn contributes two, its UDP address and its TCP mirror). At
  K=16 it consumes 4 slots and 80. The pool capacity guard will fire sooner than it used to.
- **Per-membership quotas do not exist.** The whole point is one quota per account. A per-inbound
  sub-cap would be a new column on the membership row.

</details>

<a id="guide-amneziawg-plan-md"></a>
<details>
<summary>AmneziaWG</summary>

## v1.0.0: current behavior

Install the core and matching kernel/module prerequisites before enabling an inbound. Obfuscation parameters belong to the server and must match exported profiles. Device slots have separate keys and tunnel IPs; reuse of one profile shares its peer. Node and central forms use the same account model. Reinstallation must preserve device credentials and address slots.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/awg.go](web/service/awg.go) ·
[awgsrc/awgsrc.go](awgsrc/awgsrc.go) · [web/service/corecatalog.go](web/service/corecatalog.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/amneziawg-plan.md).

</details>

<a id="guide-build-acme-readme-md"></a>
<details>
<summary>Bundled acme.sh</summary>

**v1.0.0 packaging:** the full central and node release binaries embed the pinned ACME client. Installing the client offline does not make certificate issuance offline: challenge validation and renewal need the relevant network/DNS access. Keep account keys and certificates private. See [offline installation](#guide-docs-offline-install-md) and [panel operation](#guide-docs-panel-guide-md).

`acme.sh` here is the vendored Let's Encrypt / ACME client, embedded into the panel binary via
`//go:embed build/acme/acme.sh` (see main.go) and written out by `vpn-ui install-acme <path>`.

## Why it is bundled

`obtain_letsencrypt_cert` in `vpn-ui.sh` used to acquire the client at runtime with
`curl https://get.acme.sh | sh`. On a box with no outbound access (or blocked DNS / firewalled
egress to get.acme.sh) that fetch fails, and the deploy printed:

    warning: acme.sh not found after install, skipping real SSL.

silently dropping to plain HTTP. Bundling makes client installation work offline; certificate
issuance and renewal still require access to the ACME service: the menu extracts this copy and runs
its `--install` locally (no network), and only the final `--issue` reaches out to Let's Encrypt
(which needs egress regardless).

## Pinned version

- Upstream: https://github.com/acmesh-official/acme.sh
- Tag: `3.1.4`
- sha256: `fcabf274d4f96966ec933879ae0257266e8ef2f7d16161f14b84dd896c0cac32`

## `dnsapi/dns_cf.sh`

The Cloudflare DNS-01 hook, from the same tag, bundled for the same reason as the client itself and
written out beside `acme.sh` by `vpn-ui install-acme <path>`.

- sha256: `9628ee8238cb3f9cfa1b1a985c0e9593436a3e4f8a9d65a6f775b981be9e76c8`

`acme.sh --install` copies a `dnsapi/` directory sitting next to it into `$HOME/.acme.sh/dnsapi/`,
which is where `_findHook` looks at issue time. Without the file on disk 3.1.4 does not fetch it:
`--dns dns_cf` fails with "Cannot find DNS API hook", and the operator is told to add the TXT record
by hand. That is why the DNS-01 path (Cloudflare token, and every wildcard certificate) needs it
vendored.

No other plugin is bundled: HTTP-01 standalone and DNS-01 via Cloudflare are the only two challenges
the menu offers, and neither `deploy/` nor `notify/` is used.

## Updating

Fetch the new tag's raw files, drop them in place, and refresh the tag + sha256s above:

    curl -fsSL https://raw.githubusercontent.com/acmesh-official/acme.sh/<tag>/acme.sh \
        -o build/acme/acme.sh
    curl -fsSL https://raw.githubusercontent.com/acmesh-official/acme.sh/<tag>/dnsapi/dns_cf.sh \
        -o build/acme/dnsapi/dns_cf.sh
    sha256sum build/acme/acme.sh build/acme/dnsapi/dns_cf.sh

</details>

<a id="guide-control-plane-framework-md"></a>
<details>
<summary>Current control plane</summary>

## v1.0.0: current behavior

The proposed web/service/cplane package is absent. Current reconciliation uses the existing services, jobs and rbridge adapters. This research is not an installation step or an unfulfilled requirement for the stable release. Central accounts, groups and node snapshots are authoritative; nodes report cumulative counters and reconcile the affected runtime.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/rbridge/rbridge.go](web/service/rbridge/rbridge.go) ·
[web/job/xray_traffic_job.go](web/job/xray_traffic_job.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/control-plane-framework.md).

</details>

<a id="guide-device-limit-plan-md"></a>
<details>
<summary>Device and session limits</summary>

## v1.0.0: current behavior

The meaning of UserLimit depends on the protocol: address slots, VPN sessions or visible source IPs. WireGuard/AmneziaWG provide distinct device profiles. Source-IP limiting cannot distinguish physical devices behind one NAT. Zero may reserve finite address slots for some kernel VPNs, so read the protocol form rather than assuming zero always means unlimited. Node session limits are local.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/speedlimit.go](web/service/speedlimit.go) ·
`third_party/Xray-core/common/speedlimit/iplimit.go`
· [web/service/awg_devices_test.go](web/service/awg_devices_test.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/device-limit-plan.md).

</details>

<a id="guide-docs-architecture-md"></a>
<details>
<summary>Protocol architecture</summary>

## Stable v1.0.0 control and presentation layers

Central accounts own credentials, quota, expiry and subscription identity. Memberships and groups determine inbound access; role/owner policy bounds every operation. Jobs project changes into native and daemon-backed data paths. Dedicated location agents receive authenticated snapshots and return cumulative, sequenced counters. Nodes poll every second; host diagnostics normally refresh every five seconds. A lost 90-second management lease stops their data plane. See [node architecture and limits](#guide-docs-nodes-md).

HTML templates use thirteen bounded language-specific renderers. Middleware resolves cookie/header dialects per request; panel and subscription renders no longer depend on a concurrently mutable global language. The built-in management Telegram bot uses its configured language. The separate sales bot currently uses Persian; see [sales bot](#guide-telegram-bot-readme-sales-bot-md). Shared component/calendar assets are local. See [translation checks](#guide-docs-translations-md).

The diagrams below explain implementations, not certification of every protocol/kernel/distribution combination. The cplane proposal remains historical research. For current UI operations use the [panel guide](#guide-docs-panel-guide-md).

These diagrams explain representative data/control paths, not a complete protocol inventory or
live-connectivity certification. GRE also uses a managed interface and nftables; see
[its service](web/service/gre.go). Host prerequisites are listed in
[the offline guide](#guide-docs-offline-install-md).

## How the New Protocols Interact with Xray-core

```mermaid
flowchart TB
  Client["VPN Client<br/>(L2TP/IPsec · PPTP · OpenVPN · OpenConnect · SSTP · IKEv2 · WireGuard (C) · AmneziaWG)"]
  TGC["Telegram Client<br/>(MTProto Proxy)"]
  SSHC["SSH Client<br/>(ssh -D dynamic SOCKS · badvpn-udpgw for UDP)"]
  GREC["Customer Router<br/>(GRE · IP protocol 47 · optional IPsec / FOU)"]

  subgraph PANEL["vpn-ui panel — root process"]
    PROC["procmgr<br/>supervises the daemons"]
    RAD["in-binary RADIUS<br/>127.0.0.1:1812 auth · :1813 acct"]
    HOOK["OpenVPN hooks<br/>auth / connect / disconnect / evict"]
    CONF["writes Xray config:<br/>dokodemo-door inbound +<br/>per-account source-IP routing"]
    STAT["reads Xray stats (gRPC)<br/>enforces traffic / device limits"]
    SSHSRV["in-binary SSH gateway (x/crypto/ssh)<br/>no daemon, no bundle: direct-tcpip + udpgw"]
  end

  subgraph DAEMON["Bundled VPN daemons (panel children)"]
    D["xl2tpd + strongSwan/charon · pptpd · openvpn · ocserv · accel-ppp<br/>(pppd for L2TP/PPTP · accel-ppp for SSTP · charon for IKEv2 and GRE-over-IPsec)"]
    MT["telemt (MTProto Proxy)<br/>userspace relay: no tunnel, no pool IP"]
  end

  subgraph KERNEL["Linux kernel data plane"]
    IFACE["ppp0 / tun0 / wgc0 / awg0 / gre-*<br/>client is assigned a pool IP"]
    NFT["nftables mark:<br/>UDP → TPROXY · TCP → REDIRECT"]
    RULE["ip rule fwmark 1 → table 100"]
  end

  subgraph XRAY["Xray-core (bundled, panel-managed)"]
    DOKO["dokodemo-door inbound<br/>sockopt tproxy, mark 255"]
    SOCKS["socks inbound (loopback)<br/>tag = MTProto / SSH inbound<br/>username = account"]
    ROUTE{"routing:<br/>match source IP → account<br/>or socks username → account"}
    OUT["outbound<br/>freedom / proxy / WARP"]
  end

  NET["Internet"]

  %% control plane
  Client -->|"tunnel + credentials"| D
  Client -.->|"WireGuard (C): in-kernel wgc, no daemon"| IFACE
  Client -.->|"AmneziaWG: in-kernel awg (DKMS module), no daemon<br/>obfuscated handshake: Jc/Jmin/Jmax · S1/S2 · H1-H4"| IFACE
  GREC -.->|"GRE: in-kernel tunnel, no daemon and no credentials<br/>peer pinned by its public IP, or learned from its first packets<br/>optional ESP transport on the shared charon · FOU for peers behind NAT"| IFACE
  TGC -->|"obfuscated2 / dd / FakeTLS secret"| MT
  SSHC -->|"username + password (checked in-process, no RADIUS)"| SSHSRV
  D -.->|"MS-CHAPv2 Access-Request"| RAD
  RAD -.->|"Accept + pool IP"| D
  D -.->|"user-pass / client-connect"| HOOK
  HOOK -.->|"lease per-account IP"| D
  PROC --- D
  CONF --> DOKO
  CONF --> ROUTE

  %% data plane
  D -->|"decapsulated packets"| IFACE
  IFACE --> NFT --> RULE --> DOKO
  DOKO --> ROUTE --> OUT --> NET
  MT -->|"relayed TCP, socks user = account"| SOCKS
  SSHSRV -->|"direct-tcpip → socks CONNECT · udpgw → socks UDP ASSOCIATE<br/>socks user = account"| SOCKS
  SOCKS --> ROUTE

  %% accounting + return
  OUT -.->|"per-account counters"| STAT
  MT -.->|"per-account octets (Prometheus scrape)"| STAT
  SSHSRV -.->|"per-account octets (in-process counters)"| STAT
  STAT -.->|"disconnect over-limit"| RAD
  NET -.->|"replies (symmetric path back)"| OUT
```

## How RBridge Handles Non-RADIUS Protocols

WireGuard (C), AmneziaWG and the IKEv2 **PSK** / **EAP-TLS** modes authenticate with a public key or
a certificate, so they never make a RADIUS round-trip. On their own they would get no session
record, no traffic accounting, and no **User Limit** enforcement. **RBridge** (Radius Bridge) closes
that gap: once per traffic tick its **Sweeper** polls each protocol's live tunnels, enforces quota,
disable, and the per-account **User Limit** K (evicting the losers), then reconciles the survivors
into the very same in-binary **RADIUS** session registry and **nftables** accounting the RADIUS
protocols already use. A key-based protocol therefore behaves identically for usage, quota, and
device limits, and egresses through the same Xray **dokodemo-door** data plane.

For the two key-based tunnel protocols, **WireGuard (C)** and **AmneziaWG**, a **User Limit** of K
provisions K device slots per account: K keypairs, K configs and K distinct tunnel IPs, one config
per device. That is the same model the commercial providers use, and it is what makes a single
account usable on a phone, a laptop and a router at once without the devices fighting over one key.

```mermaid
flowchart TB
  subgraph SRC["Non-RADIUS protocols (public-key / certificate auth, no RADIUS round-trip)"]
    WG["WireGuard (C)<br/>in-kernel, wgctrl-managed"]
    AWG["AmneziaWG<br/>in-kernel amneziawg (DKMS), obfuscated"]
    IKE["IKEv2 PSK / EAP-TLS<br/>strongSwan charon"]
  end

  subgraph BRIDGE["RBridge, the Radius Bridge (one pass per traffic tick)"]
    SWEEP["Sweeper.Tick()"]
    P1["1 · Poll live tunnels via each Adapter"]
    P2["2 · Enforce quota + disable<br/>+ User-Limit K + strategy"]
    P3["3 · Reconcile survivors into the Sink"]
  end

  subgraph SINK["Sink, the existing RADIUS session model"]
    REG["in-binary RADIUS<br/>session registry"]
    ACCT["nftables per-account counters<br/>→ client_traffics (usage / quota)"]
  end

  XRAY["Xray-core<br/>source-IP routing → outbound → Internet"]

  %% control plane
  WG -.->|"peers + last-handshake"| P1
  AWG -.->|"peers + last-handshake"| P1
  IKE -.->|"active SAs + Framed-IP"| P1
  SWEEP --> P1 --> P2 --> P3
  P2 -.->|"evict: remove peer / terminate SA"| WG
  P2 -.->|"evict: remove peer"| AWG
  P2 -.->|"evict: terminate SA"| IKE
  P3 -->|"tunnel IP → account"| REG
  P3 -->|"add / remove counters"| ACCT
  ACCT -.->|"disabled / over-quota"| P2

  %% data plane
  WG ==> XRAY
  AWG ==> XRAY
  IKE ==> XRAY
  ACCT -.- XRAY
```

## Dedicated nodes

`cmd/vpn-ui-node` reuses the data-plane runtime without panel/admin HTTP listeners.
`nodewire` is the versioned enrollment/snapshot/report protocol; `nodeagent` persists
report delivery and polls central HTTPS. `web/service/node.go` scopes assignments
and commits cumulative high-water marks with shared billing in one transaction.
`web/service/node_worker.go` projects snapshots without resetting local meters.
An inbound `node_id` of zero denotes the central server; runtime queries exclude
remote inbounds. See [node operation and accounting limits](#guide-docs-nodes-md).

</details>

<a id="guide-docs-bot-location-migration-fa-md"></a>
<details>
<summary>انتقال سرویس بین پنل‌ها</summary>

هر پنل مبدأ و مقصد باید به ربات متصل و پنل مقصد به نسخه‌ای مجهز به API انتقال مصرف به‌روزرسانی شده باشد. مسیر انتقال مصرف فقط در اختیار ادمین اصلی پنل مقصد است. برای هر مقصد، یک دسته‌بندی متصل به گروه همان پنل تنظیم کنید. آدرس HTTP قابل استفاده است، اما نام کاربری، رمز و اطلاعات آن رمزگذاری نمی‌شوند؛ HTTPS توصیه می‌شود.

ادمین اصلی ربات در «پنل‌های متصل» می‌تواند یک، چند یا همهٔ سرویس‌های پنل مبدأ را انتخاب، دسته‌بندی مقصد را تعیین و انتقال را تأیید کند. کاربر می‌تواند فقط در صورت فعال‌بودن «تغییر لوکیشن توسط مشتری» در تنظیمات ربات، سرویس خودش را از «سرویس‌های من» منتقل کند. گروه مقصد می‌تواند چند ورودی داشته باشد. لینک جدید در سرویس‌های من ظاهر می‌شود.

ربات سهمیهٔ اصلی، مصرف ثبت‌شده، زمان پایان و مدت تمدید را به مقصد منتقل می‌کند و بعد از تأیید حساب مقصد، سرویس مبدأ را حذف می‌کند. مصرفی که هنوز در پنل مبدأ ثبت نشده ممکن است منتقل نشود؛ برای این اختلاف سقف بایتی تضمین نمی‌شود. مصرف منتقل‌شده به یک ورودی مشخص مقصد نسبت داده نمی‌شود. حساب‌هایی که نامشان در مقصد قبلاً وجود دارد و سفارش‌هایی که در حال بررسی یا تمدید هستند خودکار منتقل نمی‌شوند.

در تمدید از طریق ربات، همهٔ بسته‌های دسته‌بندی مربوط به سرویس ارائه می‌شوند و حجم و مدت بستهٔ انتخابی به سهمیه و زمان باقی‌مانده افزوده می‌شوند. اگر زمان پایان گذشته باشد، روزهای جدید از زمان تمدید محاسبه می‌شوند؛ مصرف قبلی صفر نمی‌شود. حجم یا زمان نامحدود نامحدود باقی می‌ماند. برای سرویس قدیمی که چند دسته‌بندی با گروه آن مطابقت دارند و دستهٔ اصلی ثبت نشده، مشتری دسته‌بندی را انتخاب می‌کند. ربات برای این کار از ویرایش کلاینت موجود استفاده می‌کند و نتیجه را در پنل بررسی می‌کند؛ نتیجهٔ نامشخص به بررسی ادمین نیاز دارد.

اگر شناسهٔ ویرایش کلاینت شامل کاراکترهایی مانند `/` باشد و ورودی دیگری با شناسهٔ قابل استفاده نداشته باشد، پنل باید نسخهٔ پشتیبان ویرایش با ایمیل را داشته باشد. تمدید با حساب نماینده نیز برای جلوگیری از تغییر ناخواستهٔ روزهای بسته توسط سیاست «روز به‌ازای گیگ» به نسخهٔ دارای کنترل تاریخ نیاز دارد. ربات پیش از ویرایش این قابلیت را بررسی می‌کند؛ سیاست‌های اعتبار و محدودیت‌های نماینده همچنان اعمال می‌شوند. در صورت ناسازگاری سیاست نماینده با مدت بسته، تمدید رد می‌شود و نیاز به اصلاح تنظیمات دارد.

انتقال گروهی به‌صورت صف پایدار اجرا می‌شود. اگر نتیجهٔ یک درخواست نامشخص شود، سرویس برای بررسی متوقف می‌شود و خودکار تکرار نخواهد شد؛ نتیجهٔ هر سرویس در وضعیت انتقال مشخص است. پیش از برداشتن قفل یک سرویس نیازمند بررسی، حساب‌ها و مصرف دو پنل و لینک ثبت‌شده در ربات را دستی بررسی و اصلاح کنید. انتقالی که نتیجهٔ آن مشخص نیست ممکن است بخشی از مبدأ یا مقصد را تغییر داده باشد.

ربات سروری نسخهٔ جدید را با اسکریپت مدیریت جدید به‌روزرسانی کنید. بعد از به‌روزرسانی، گزینهٔ ۹ منوی `vpn-ui-bot` برای نسخه‌های بعدی در دسترس است. پنل‌ها را نیز با نسخهٔ دارای API انتقال به‌روزرسانی کنید. پس از نصب، انتقال را ابتدا روی یک سرویس کم‌اهمیت امتحان کنید.

</details>

<a id="guide-docs-release-notes-v1-0-0-md"></a>
<details>
<summary>VPN-UI v1.0.0 — First stable release / اولین نسخهٔ پایدار</summary>

**v1.0.0 is the first stable release of the admin6501/vpn-ui fork**, based on Sir-MmD/vpn-ui
and 3X-UI. This release brings the central panel, dedicated location agent, installers and
migration tools together with a complete, current documentation set. This page describes the
stable release as a whole; older version numbers and dated live-test reports in retained design
records describe upstream development, not previous stable releases of this fork.

## اصلاحات پنل و صفحهٔ اشتراک / Panel and subscription fixes

### فارسی

- نوشته‌های منوی «فعالیت‌ها» و کارت‌های ساب در تم تیره خواناتر شدند. عنوان «مشخصات اتصال پروتکل‌های VPN» در نسخهٔ فارسی با ترتیب درست راست‌به‌چپ نمایش داده می‌شود.
- سرعت دانلود و آپلود در فهرست کلاینت‌ها همیشه زیر وضعیت آنلاین قرار می‌گیرد و با بزرگ‌نمایی روی وضعیت نمی‌افتد.
- لاگ تغییرات کلاینت، حجم قبل و بعد، اختلاف حجم، انقضای قبلی و جدید، مدت تمدید و صفر شدن مصرف را ثبت می‌کند. ثبت این جزئیات از زمان نصب شروع می‌شود.
- کارت‌های L2TP، PPTP، IKEv2، OpenVPN، OpenConnect و SSTP نام کاربری اتصال را نشان می‌دهند و در صورت تنظیم External Proxy، از آدرس و پورت آن استفاده می‌کنند.

### English

- Improved dark-theme text contrast for the Activity menu and subscription cards, and isolated the Persian native VPN heading so it reads right-to-left.
- Stacked download and upload rates below client status to prevent overlap at narrow widths and higher zoom.
- Added before-and-after quota and expiry, renewal duration, and usage-reset details to newly recorded client activity.
- Fixed the VPN login name and advertised external proxy endpoints shown on L2TP, PPTP, IKEv2, OpenVPN, OpenConnect, and SSTP subscription cards.

## فعالیت‌های پنل و صفحهٔ اشتراک / Panel activity and subscriptions

### فارسی

- **ظاهر پنل** — آیکن‌های Info در فهرست کلاینت‌ها وسط‌چین شدند و جدول اوت‌باند روی موبایل اسکرول افقی دارد تا دکمهٔ تست پینگ در دسترس باشد.
- **ورود و خروج** — مدیران و نمایندگان تاریخچهٔ حساب خودشان را با نام کاربری، IP و سیستم‌عامل می‌بینند. مالک پنل به تاریخچهٔ همه دسترسی دارد و می‌تواند لاگ قدیمی را حذف کند. ۶۰ رویداد آخر و همهٔ رویدادهای ۲۴ ساعت گذشته از حذف محافظت می‌شوند.
- **انقضای کلاینت‌ها** — اتمام حجم یا زمان به مالک ثبت‌شدهٔ کلاینت اعلام می‌شود. اعلان، تعداد موارد دیده‌نشده و پیش‌نمایش نام‌ها را نشان می‌دهد و قابل بستن است. صفحهٔ جداگانهٔ انقضا همهٔ موارد منقضی همان حساب را برای ویرایش و تمدید نشان می‌دهد.
- **تمدید خودکار** — اعلان و تاریخچهٔ جداگانه برای مالک کلاینت و مالک پنل اضافه شد.
- **تاریخچهٔ تغییرات کلاینت** — مالک پنل می‌تواند ثبت تغییرات را روشن یا خاموش کند، تاریخچه را بر اساس ماه و مالک کلاینت ببیند و لاگ ماه انتخابی را حذف کند.
- **اشتراک‌ها** — زبان پیش‌فرض فارسی است و امکان انتخاب هر ۱۳ زبان وجود دارد. نام کانفیگ از اینباند می‌آید. اطلاعات اتصال و فایل‌های VPNهای بومی در کارت‌های جدا نمایش داده می‌شوند و لینک‌های ساختگی Trojan وارد فهرست v2ray نمی‌شوند. مالک پنل می‌تواند لینک دانلود برنامه‌های Android و iOS را از منوی فعالیت‌ها مدیریت کند.

ثبت لاگ‌های جدید از زمان نصب این به‌روزرسانی شروع می‌شود.

### English

- Centered the client and protocol Info icons and made the mobile outbound table scroll horizontally to reach its ping controls.
- Added separate pages for sign-in and sign-out history, expired clients, client changes, and automatic renewals. Account visibility follows recorded ownership, with owner-wide access to sign-in and sign-out logs, client changes, and renewal history. Sign-in and sign-out log cleanup preserves both the latest 60 entries and all entries from the past 24 hours.
- Added dismissible, per-owner expiry notices and separate automatic renewal notices for the client owner and panel owner. Client change logging can be configured and cleared by month.
- Made Persian the default subscription language, retained all 13 language choices, and used inbound names as configuration names. Native VPN credentials and profiles have separate browser cards. The panel owner can manage download links for Android and iOS apps.

## Sales bot updates / به‌روزرسانی ربات فروش

The optional server bot supports multiple panels and category-bound plans, customer-selected names, wallet and card checkout, coupon limits, customer/admin messaging, subscription alerts, optional expired-service deletion, and backup/restore with scheduled Telegram backups. Transfer of bot-managed services requires a super-admin destination for importing recorded usage; unrecorded source usage can be missed. Additive renewal edits the existing client and preserves consumption, unlike the panel reset-style renewal. The bot UI is Persian; the panel's built-in Telegram management bot has separate language settings. [Bot guide](#guide-telegram-bot-readme-sales-bot-md), [راهنمای فارسی](#guide-telegram-bot-readme-sales-bot-md), [migration](#guide-docs-bot-location-migration-fa-md), [API for panel owners and representatives](api-reference.md#representative-and-bot-integration).

## تغییر جدید: حذف کاربر چندورودی

با حذف کاربر از یکی از چند ورودی، مصرف و IPهای مشترک تا حذف آخرین ورودی حفظ می‌شوند و بازپرداخت اعتبار نماینده بر اساس مصرف ثبت‌شده محاسبه می‌شود. تنظیمات سرویس پروتکل مربوط هم بازسازی می‌شود. ربات می‌تواند قابلیت پنل را تشخیص دهد، اما باید هر ورودی را جداگانه حذف و نتیجه را بررسی کند؛ در صورت قطع یا خطا، حذف ممکن است ناقص بماند و باید بررسی شود.

## Panel, protocols and presentation

- Xray outbound traffic stays within its column: upload/download use separate lines, column
  widths are balanced, and narrow tables scroll without widening the page. Successful tests
  remain successful when optional exit-IP metadata is unavailable.

- Manage Xray-native VLESS, VMess, Trojan, Shadowsocks, Hysteria2, AnyTLS, TUIC, NaiveProxy and
  native WireGuard, plus OpenVPN, OpenConnect, L2TP, PPTP, SSTP, IKEv2, kernel WireGuard,
  AmneziaWG, GRE, MTProto and the embedded SSH proxy.
- Full binaries carry the patched Xray core, portable backends, ACME client and all six base,
  Iran and Russia geoip/geosite files. OS packages and kernel/DKMS prerequisites remain host requirements.
- IPsec is selectable in central and node Cores dialogs and is a shared L2TP/IKEv2 dependency.
  Shared dependencies stay installed while another selected core needs them. GRE/IPsec changes
  preserve shared L2TP authentication/configuration; GRE peer public IPs can be edited and exported.
- Panel branding updates brand-aware login, Overview and subscription presentation. Modern and
  legacy inbound forms, responsive layouts, scoped menus and graphical Xray configuration remain available.
- External Proxy endpoints/configuration names are consistent between Info, copied links and
  subscription exports. Protocol profiles and device-specific configurations can be downloaded.
  Source-IP, session/device and download/upload speed controls are shown for supported protocols.

- WARP rejects failed or incomplete provider responses without replacing stored credentials or
  recording a failed license change. Requests have a timeout and bounded response size.

- Before a group client is created or a representative is charged, validate required connection fields for every selected managed inbound, including missing passwords, IDs, protocol-specific key formats and manually supplied device keys. Valid per-membership generated keys remain supported.

## Accounts, traffic, renewal and representatives

- Deleting an account by email from one of several inbounds now retains its shared
  traffic and saved IPs until the final membership is removed. The traffic row moves
  to a remaining inbound, so the final reseller refund uses the recorded consumption.
  Email-based deletion also reconciles the affected protocol daemon or WireGuard peers.
  `GET /panel/api/inbounds/multiDeleteCapability` lets bot clients detect this behavior;
  callers must still delete and verify each membership and handle partial failures.


- Users manages one account across several inbounds/locations with a central quota, expiry,
  credentials and subscription. Groups provide reusable assignments while preserving ownership
  and each membership's access switch. Shared Sub IDs may publish distinct accounts together;
  they do not merge those accounts or their separate quotas.
- Creating a listener does not require an existing group and does not create an account. Cipher
  changes, cloning and reused Add forms keep empty account rosters. Deleting and recreating the
  same listener name/port works; explicitly reattach the replacement to its group to restore users.
  Existing account credentials, subscription identity and current/lifetime usage are retained.
- Native restore and upgrade migrations retain shared account traffic even without a legacy
  home inbound, including Shadowsocks and parked accounts. Orphan cleanup preserves rows owned
  by an account. Removing an Xray outbound and rebuilding its configuration retain client usage.
- Overview counts unique accounts. Quota exhaustion and finite time expiry both affect depleted
  status. Subscription pages show effective state, actual quota, upload/download and available
  configurations, including representative-blocked accounts without mutating their records.
- New traffic is attributed to its inbound. Info displays measured inbound shares and any
  historical unattributed remainder separately. Old account-only records cannot reconstruct an
  exact historical split; updating retains those totals rather than inventing source attribution.
- **Renew**, in the client three-dot menu, clears current account/membership upload and download,
  starts the complete recorded package duration from now and enables the account. Traffic-only,
  time-only, combined and unlimited packages are supported. Legacy unknown durations ask for days
  and remember the answer. Quota, access, password, UUID, Sub ID, device keys and tunnel addresses remain.
- **Reset traffic**, also beside quota in the client editor, clears current usage without restarting
  expiry or enabling deliberately disabled access. Freeze/unfreeze preserves remaining time.
  Manual renewal is separate from automatic renewal. Lifetime representative accounting and
  cumulative node/core cursors remain, preventing refunds or double-billing from counter resets.
- Representative roles, own/all scopes, separate update/reset permissions and consumption-based
  limits apply throughout. Renewal requires both update and reset rights in the narrower scope.
  Existing prepaid accounts retain their billing rules. Exhausted representative policy still
  applies when a customer enabled switch is checked. Protected-owner operations remain separate.

## Dedicated location nodes

- A dedicated agent pairs to one central panel using outbound verified HTTPS. Initial installation
  activates no VPN core; install the selected cores and dependencies through the central node card.
  Account credentials, subscriptions and quota remain central. Multi-panel pairing is not included.
- Agent polling and the visible Nodes page refresh every second; host diagnostics normally refresh
  every five seconds separately. Unchanged snapshots avoid rewriting client tables, and changes
  reconcile affected cores. Commands show durable progress and remain pending until acknowledged.
- Central controls include start/stop/restart, core install/remove, runtime state and shared
  graphical/file configuration editing. Scoped node grants do not grant central owner operations.
- Cumulative sequenced reports survive updates and are accepted transactionally without billing
  retries twice. Online reports become stale after 35 seconds. A lost 90-second management lease
  stops the data plane while retaining counters; a fresh valid snapshot restores it.
- `install-node.sh` offers install/update, status, start, stop, restart, logs and confirmed removal.
  Existing pairing/counters survive updates; `--install` retains the direct scripted path.

## Thirteen languages and synchronized guides

English, Persian, Arabic, Spanish, Indonesian, Japanese, Brazilian Portuguese, Russian, Turkish,
Ukrainian, Vietnamese, Simplified Chinese and Traditional Chinese are included in the panel,
subscription browser page and built-in Telegram management bot. The built-in bot uses its configured language. The separate sales bot currently uses Persian. Terminal
installers remain English; the migration wizard supports Persian and English.

This stable update fixes concurrent HTML language mixing, regional-language/cookie fallback and
unnecessary first-page language reloads. Shared dialogs, pagination and calendars follow the web
language. Previously fixed English form explanations, tooltips, GRE instructions and validation
messages now use the thirteen catalogs. Technical enum values, units and configuration syntax remain intact.

There are now **13 complete root READMEs** with the same installation commands and release asset
names. The documentation index, new English/Persian operating guide, API/route reference, node,
offline, migration, renewal, security, architecture and feature guides match the stable source.
Historical proposals and dated test reports remain clearly identified and expandable.

## Installation and update

For a new central panel or an existing standard installation:

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/deploy.sh -o deploy.sh
sudo bash deploy.sh
```

Back up first. Updates retain the database, credentials and settings. Use the exact scheme,
port and web path printed by installation; fresh installs use HTTP until TLS is configured.
Linux amd64/arm64, root, Bash and systemd are required. Ubuntu 24.04 and Debian 12/13 are
recommended targets; check the modules and packages needed by your deployed protocols.

For an existing paired node:

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/install-node.sh -o install-node.sh
sudo bash install-node.sh
```

Choose install/update. A new node must instead use its pairing command from the central panel.
Update the central panel and each existing agent to use all current node controls.

For offline panel installation/update, transfer the matching binary, `install-offline.sh` and
`SHA256SUMS` together, then run:

```bash
sha256sum --ignore-missing -c SHA256SUMS
sudo bash install-offline.sh ./vpn-ui-amd64
# ARM64: sudo bash install-offline.sh ./vpn-ui-arm64
```

The optional apt question defaults to No, including EOF. Yes needs reachable repositories;
package failures are reported and local installation continues. `VPNUI_OFFLINE=1` disables
background downloads, public-IP lookup and geodata updates. OS modules/packages remain separate;
ACME issuance/renewal, WARP and intentional online updates still require internet.

## Downloads

| Asset | Purpose |
| --- | --- |
| `vpn-ui-amd64` | Full Linux x86-64 central panel |
| `vpn-ui-arm64` | Full Linux aarch64 central panel |
| `vpn-ui-node-amd64` | Linux x86-64 location agent |
| `vpn-ui-node-arm64` | Linux aarch64 location agent |
| `install-offline.sh` | Local central installation/update and rollback support |
| `install-node.sh` | Agent installation/update and management menu |
| `vpn-ui-auto-migration.zip` | PasarGuard conversion scripts/configuration |
| `SHA256SUMS` | Checksums for the seven downloadable artifacts above |

The installed central executable retains `/opt/vpn-ui/vpn-ui-amd64` on both architectures for
compatibility. Core filenames follow their real architecture. PasarGuard migration requires a
compatible installed destination with empty VPN accounts/inbounds; it preserves web/TLS settings
and supported identities, ownership, groups and subscription metadata. Source nodes are not imported.

## Verification and practical limits

The release workflow builds both architectures natively and checks accounting, renewal/access
preservation, representative billing/permissions, authentication/sessions, TLS/CA pinning,
node data paths, shared dependencies, offline install/update and rollback. It renders all catalog
messages and configuration literals, tests concurrent HTML locale isolation and mocked Telegram
commands, and exercises real browser UI in all thirteen languages. Go/dependency versions and
vulnerability scans are pinned in the build workflow; published binaries and checksums must
match the released source revision.

This is not certification of every protocol on every VPS/kernel/distribution. The separate
privileged Incus live-protocol matrix needs a prepared host. Node changes propagate asynchronously;
in-flight/concurrent traffic can briefly exceed a quota, and node session/IP limits are local.
A prolonged central outage interrupts node service after the lease expires. Plain GRE is
unencrypted without IPsec; PPTP is legacy; the embedded SSH proxy does not expose a root shell.
Keep backups, subscription tokens, credentials, TLS keys and node databases private.

Documentation: [all guides](https://github.com/admin6501/vpn-ui/blob/main/docs/INDEX.md),
[operating guide](https://github.com/admin6501/vpn-ui/blob/main/docs/PANEL-GUIDE.md),
[renewal](https://github.com/admin6501/vpn-ui/blob/main/docs/CLIENT-RENEWAL.md),
[nodes](https://github.com/admin6501/vpn-ui/blob/main/docs/NODES.md),
[offline setup](https://github.com/admin6501/vpn-ui/blob/main/docs/OFFLINE-INSTALL.md),
[API](https://github.com/admin6501/vpn-ui/blob/main/api-reference.md),
[translations](https://github.com/admin6501/vpn-ui/blob/main/docs/TRANSLATIONS.md).

## توضیح نسخه به فارسی

در جدول خروجی‌های Xray، آپلود و دانلود در دو خط و داخل ستون ترافیک نمایش داده می‌شوند؛
عرض ستون‌ها متعادل شده و جدول در صفحهٔ باریک اسکرول می‌شود. تست موفق بدون اطلاعات اختیاری
IP خروجی، دیگر هم‌زمان برچسب خطا نشان نمی‌دهد.

**این اولین نسخهٔ پایدار این فورک با شمارهٔ v1.0.0 است.** پنل مرکزی، عامل نود، نصب آنلاین/آفلاین
و ابزار مهاجرت همراه راهنماهای هماهنگ منتشر می‌شوند. پنل، ساب و ربات مدیریتی داخلی ۱۳ زبان دارند؛ رابط ربات فروش مستقل فارسی است؛ شش README
جاافتاده اضافه و هر ۱۳ راهنما هم‌ساختار شده‌اند. تداخل زبان درخواست‌های هم‌زمان، تشخیص زبان منطقه‌ای
و متن‌های ثابت فرم‌ها، هشدارها و راهنمای GRE اصلاح شده‌اند. اسکریپت ترمینال انگلیسی و مهاجرت فارسی/انگلیسی است.

ساخت اینباند به وجود گروه نیاز ندارد. تغییر رمزنگاری Shadowsocks، کلون یا فرمِ دوباره‌استفاده‌شده
کاربر تصادفی اضافه نمی‌کند. پس از حذف، ساخت دوباره با همان نام و پورت ممکن است؛ اینباند جدید را
دوباره به گروه قبلی اضافه کنید. حساب، ساب، رمز و مصرف کاربر حفظ می‌شوند.

پاک‌سازی قدیمی هنگام ریستور یا مهاجرت، مصرف حساب‌هایی را که اینباند اصلی نداشتند اشتباهی حذف
می‌کرد؛ این مسیر برای حساب‌های مرکزی، Shadowsocks و حساب‌های بدون عضویت اصلاح شده است.
حذف اوت‌باند و بازسازی تنظیمات Xray مصرف کاربران را حفظ می‌کند. مصرفی که قبلاً حذف شده، برای
بازیابی دقیق به بکاپ معتبر نیاز دارد؛ نصب نسخهٔ اصلاح‌شده به‌تنهایی اعداد گذشته را برنمی‌گرداند.

کاربران و گروه‌ها سهمیه و دسترسی مرکزی دارند. مصرف جدید بر اساس اینباند ثبت می‌شود و باقیماندهٔ
تاریخیِ بدون اطلاعات مبدأ جدا نشان داده می‌شود. تیک فعال به‌تنهایی محدودیت حجم، زمان، نماینده یا
عضویت را لغو نمی‌کند. دو حساب با Sub ID یکسان در ساب کنار هم‌اند ولی هویت و سهمیه‌شان یکی نمی‌شود.

دکمهٔ **تمدید** در منوی سه‌نقطه، مصرف جاری را صفر، مدت کامل بسته را از الان شروع و حساب را فعال
می‌کند؛ رمز، UUID، ساب، حجم بسته، کلید دستگاه، IP و دسترسی حفظ می‌شوند. مدت نامعلومِ قدیمی پرسیده
می‌شود. **ریست ترافیک** فقط مصرف را صفر می‌کند و زمان را از اول شروع نمی‌کند. فریز، روزهای باقی‌مانده
را نگه می‌دارد. شمارندهٔ مادام‌العمر نماینده و نود پاک نمی‌شود و قواعد نمایندگی برقرار می‌مانند.

نودها هر یک ثانیه همگام می‌شوند؛ اطلاعات تشخیصی معمولاً هر پنج ثانیه است. مراحل فرمان تا تأیید
عامل در انتظار می‌ماند. نصب اولیهٔ نود هیچ هسته‌ای را فعال نمی‌کند. IPsec انتخاب مستقل و وابستگی
مشترک L2TP/IKEv2 است. منوی اسکریپت نود نصب/آپدیت، وضعیت، کنترل سرویس، لاگ و حذف دارد.
هر نود به یک پنل متصل است؛ مجوز مدیریتیِ قطع‌شده پس از ۹۰ ثانیه سرویس VPN نود را متوقف می‌کند.

برای آپدیت پنل از فرمان `deploy.sh` بالا و برای نود موجود از `install-node.sh` استفاده کنید.
اول بکاپ بگیرید؛ اطلاعات موجود در آپدیت استاندارد حفظ می‌شوند. فایل مناسب معماری را دانلود و هش‌ها
را بررسی کنید. انتخاب No در سؤال apt نصب را محلی نگه می‌دارد؛ ماژول و بستهٔ سیستم‌عامل جدا لازم‌اند.
نصب موفق، تضمین اجرای همهٔ پروتکل‌ها روی هر میزبان نیست؛ بعد از آپدیت اتصال واقعی و ساب خودتان را تست کنید.

[راهنمای فارسی نصب](https://github.com/admin6501/vpn-ui/blob/main/README_FA.md) ·
[راهنمای فارسی کار با پنل](https://github.com/admin6501/vpn-ui/blob/main/docs/PANEL-GUIDE.fa.md) ·
[راهنمای فارسی نود](https://github.com/admin6501/vpn-ui/blob/main/docs/NODES.fa.md).

اصلاح مدیریت خطای WARP: پاسخ خطا یا ناقص سرویس باعث ذخیرهٔ اطلاعات نامعتبر یا ثبت موفقیت کاذب لایسنس نمی‌شود؛ زمان انتظار و اندازهٔ پاسخ محدود شده‌اند.

در ساخت کاربر گروهی، مشخصات اتصال همهٔ ورودی‌های انتخاب‌شده پیش از ساخت و کسر اعتبار بررسی می‌شوند و در صورت نقص یا مقدار نامعتبر، درخواست با نام ورودی و فیلد رد می‌شود.

</details>

<a id="guide-docs-tls-ca-pin-security-md"></a>
<details>
<summary>TLS certificate pinning security update</summary>

**Stable v1.0.0:** retain the pinned-CA hostname verification fixes and the release workflow's real TLS regressions. A configured CA fingerprint does not justify ignoring the destination name. This guide concerns outbound transport TLS; node pairing additionally uses verified HTTPS and an optional trusted CA file. See [Nodes](#guide-docs-nodes-md) and [security scope](#guide-security-md).

The release build requires Go 1.27.3 to include the crypto/x509 distrust update
for [GO-2026-6809](https://pkg.go.dev/vuln/GO-2026-6809). Both the panel and bundled
Xray build use the toolchain selected by the root go.mod and the core security
dependency patch.

The panel's Xray library is pinned to the first upstream revision fixing
[GO-2026-6651](https://pkg.go.dev/vuln/GO-2026-6651), commit
[64fada32b5b9](https://github.com/XTLS/Xray-core/commit/64fada32b5b9e6ae064a038fa0e4e2b766499bd5).
The separately built custom Xray fork retains its existing features and receives
the same fix through build/core/tls-ca-pin.patch and the Hysteria compatibility
patch. The submodule revision is unchanged.

Pinning a CA certificate must verify the peer's name as well as its chain. Set
serverName or verifyPeerCertByName, or use an outbound destination whose domain/IP
matches the certificate. gRPC and Hysteria now pass the outbound destination into
the shared TLS configuration. Exact leaf-certificate pinning keeps its existing
behavior, and Hysteria keeps its required HTTP/3 ALPN.

The release workflow tests missing/wrong names, matching names, explicit name
overrides, unrelated certificate chains and transport destination handling. Both
panel and embedded-core vulnerability scans remain required. Applying the patches
twice and building from a clean pinned checkout must produce the same fixed code.

</details>

<a id="guide-docs-translations-md"></a>
<details>
<summary>Thirteen-language interface — v1.0.0</summary>

The first stable release ships the same complete catalog in thirteen locales:

| Code | Language | Installation guide |
| --- | --- | --- |
| en-US | English | [README](README.md) |
| fa-IR | فارسی | [راهنما](README_FA.md) |
| ar-EG | العربية | [الدليل](README_AR.md) |
| es-ES | Español | [Guía](README_ES.md) |
| id-ID | Bahasa Indonesia | [Panduan](README_ID.md) |
| ja-JP | 日本語 | [ガイド](README_JA.md) |
| pt-BR | Português (Brasil) | [Guia](README_PT_BR.md) |
| ru-RU | Русский | [Руководство](README_RU.md) |
| tr-TR | Türkçe | [Kılavuz](README_TR.md) |
| uk-UA | Українська | [Посібник](README_UK.md) |
| vi-VN | Tiếng Việt | [Hướng dẫn](README_VI.md) |
| zh-CN | 简体中文 | [指南](README_ZH.md) |
| zh-TW | 繁體中文 | [指南](README_ZH_TW.md) |

## What follows the selected language

Panel pages, subscription browser presentation, forms, explanations, dialogs and shared component
controls use the selected web language. The built-in management Telegram bot uses the language configured in its
settings, not a different automatic language for every chat. Terminal installers/menu output is
English; the migration wizard offers Persian and English. Protocol identifiers, enum values,
configuration examples, file paths, app names, command names and raw backend diagnostics keep their
required technical syntax. Original third-party documentation retains its upstream language.

The middleware resolves a valid language cookie first, then `Accept-Language`; unknown languages
fall back to English. Regional aliases such as `fa_IR`, `pt-PT` and `zh-HK` resolve to supported
locales. Traditional Chinese includes `zh-Hant`, Hong Kong and Macao variants. The browser uses
the canonical server-rendered language and does not reload a correct first page merely to save a
cookie. Changing the selector explicitly reloads the page in the chosen language.

Each production HTML renderer has thirteen bounded template instances with language-specific
translation functions. Concurrent panel and subscription requests cannot change each other's
language through a mutable global localizer. Development templates still reload edited files.
Bot/catalog reloads swap complete localizers rather than exposing a half-loaded catalog.

Ant Design Vue dialogs, empty states, pagination and date/time pickers use the same language.
Component and calendar assets are bundled locally. Registering calendar locales preserves the
existing Moment default so network date formats do not change accidentally. The HTML `lang`
attribute describes the actual selected locale.

## Catalog requirements and checks

Every file in `web/translation` must contain the complete English key set. Add labels, tooltips,
alerts, validation, prompts and bot messages in every language; there is no deferred English-only
key list. Preserve `{{ .Variable }}` names, configuration literals such as `stop=N`/`N=min-max`,
address ranges, units and enum values. Translate a complete sentence rather than concatenating
separately translated grammar fragments. Put human translations in catalogs, not form enum values.

```bash
go test ./web -run 'TestTranslationsAreValidToml|TestTranslationKeyParity|TestAllLocaleMessagesRenderAndPreserveVariables|TestTranslationTemplateReferencesAndConfigurationLiterals|TestComponentLocaleCoverage' -count=1
go test -race ./web/locale ./web/service -run 'TestHTMLLocale|TestRequestLanguage|TestBotLocaleReload|TestTelegramAllLanguages' -count=1
node test_unit/language_selection_test.cjs
python3 test_unit/documentation_test.py
```

The browser checks in the [release workflow](.github/workflows/release.yml) open Overview,
settings, Users, Inbounds, node creation/configuration and subscriptions in all thirteen locales.
They exercise real shipped Vue/components and fail on JavaScript errors. Catalog checks execute
every translated message, compare interpolation variables and detect unresolved translation tokens;
reference checks detect template keys missing from English. Mock Telegram tests send commands only
to a local test server. The thirteen READMEs share executable code blocks, release filenames and
language navigation; their relative links are checked too.

Automated completeness is not proof of perfect prose. Review terminology and technical meaning
when editing translations, especially bits versus bytes, reset versus renewal, disabled access,
TLS warnings and protocol-specific default values. For current operation see the
[panel guide](#guide-docs-panel-guide-md) or [راهنمای فارسی](#guide-docs-panel-guide-md).

The separate [sales bot](#guide-telegram-bot-readme-sales-bot-md) currently has a Persian interface; it does not share the panel bot language selector.

</details>

<a id="guide-docs-connection-lifetimes-fa-md"></a>
<details>
<summary>مهلت اتصال‌ها در هستهٔ فعلی</summary>

**نسخهٔ پایدار v1.0.0:** تنظیمات زمان اتصال را از حجم/روز اشتراک جدا در نظر بگیرید.
تمدید یا ریست ترافیک، timeout شبکه را تغییر نمی‌دهد. مسیر copy بومی ممکن است مهلت داخلی متفاوتی
از policy عمومی داشته باشد؛ پیش‌فرض‌های زیر به معنی تضمین زمان قطع یکسان برای همهٔ پروتکل‌ها نیستند.
نتایج loopback با آزمون واقعی اینترنت و تانل یکسان نیست. [معماری](#guide-docs-architecture-md).

هنگام ساخت کانفیگ Xray، مقادیر زیر فقط برای فیلدهای بدون مقدار اضافه می‌شوند:

| تنظیم                                   | پیش‌فرض           |
| --------------------------------------- | ----------------- |
| `policy.levels.*.connIdle`              | ۱۲۰ ثانیه         |
| `uplinkOnly` / `downlinkOnly`           | ۱ ثانیه           |
| `streamSettings.sockopt.tcpUserTimeout` | ۱۲۰۰۰۰ میلی‌ثانیه |
| `tcpKeepAliveIdle`                      | ۶۰ ثانیه          |
| `tcpKeepAliveInterval`                  | ۱۵ ثانیه          |

مقادیر صریح کانفیگ، از جمله صفر، حفظ می‌شوند. معنای صفر برای هر گزینه طبق Xray است؛ برای مثال صفر در
`tcpUserTimeout` مهلت سوکت را غیرفعال می‌کند، اما صفر در مهلت‌های نشست همان معنا را ندارد. برای
تنظیم مهلت بی‌فعالیتی، قالب کانفیگ Xray را ویرایش کنید. گزینه‌های سوکت ورودی و خروجی در فرم مربوط به
آن‌ها قابل تنظیم‌اند.

پچ کپی بافرشدهٔ آزمایشی به درخواست مالک پروژه حذف شده است و هسته از مسیر مستقیم قبلی استفاده می‌کند.
این مسیر می‌تواند `connIdle` را به ۲۴ ساعت تغییر دهد؛ بنابراین مهلت بی‌فعالیتی ۱۲۰ ثانیه برای همهٔ
مسیرهای TCP تضمین نمی‌شود. مهلت سوکت `tcpUserTimeout` مستقل از این مسیر باقی می‌ماند و برای صف TCP
تأییدنشده/پنجرهٔ بسته کاربرد دارد.

بررسی بی‌فعالیتی Xray دوره‌ای است؛ در مسیرهایی که مهلت تنظیم‌شده را رعایت می‌کنند، پیش‌فرض ۱۲۰ ثانیه
معمولاً حدود ۲ تا ۴ دقیقه طول می‌کشد؛ این زمان برای مسیر مستقیم TCP تضمین نمی‌شود. `tcpUserTimeout`
برای دادهٔ TCP تأییدنشده یا پنجرهٔ دریافت بسته کاربرد دارد؛ پُر بودن لحظه‌ای صف به‌تنهایی باعث بستن
اتصال نمی‌شود.

UDP تأیید دریافت ندارد. نشست بدون فعالیت مهلت می‌گیرد؛ اگر بسته‌ها همچنان مبادله شوند، برای تشخیص
مرده بودن کلاینت باید از heartbeat همان پروتکل استفاده کرد. سوکت شنوندهٔ UDP و حالت TCP `TIME_WAIT`
اتصال کاربرِ قابل‌حذف محسوب نمی‌شوند.

شمارندهٔ TCP صفحهٔ اصلی فقط سوکت‌های `ESTABLISHED` را می‌شمارد. شمارندهٔ UDP تعداد سوکت‌های کل
میزبان را نشان می‌دهد، نه تعداد کاربران یا نشست‌های VPN. سربرگ فایل‌های `/proc` شمرده نمی‌شود.

این تغییرات تنظیمات عمومی `sysctl` میزبان، صف شبکه و هسته‌های مستقل مانند OpenVPN/ocserv را تغییر
نمی‌دهند. تست با هستهٔ واقعی روی loopback انجام شده است: حفظ اتصال فعال TCP/UDP، بسته‌شدن سوکت خروجی
UDP پس از بی‌فعالیتی و آزادشدن صف TCP مقصدی که داده را نمی‌خواند. برای کوتاه‌شدن تست، مهلت‌های
آزمایشی یک ثانیه‌اند. وضعیت سرور واقعی باید پس از به‌روزرسانی بررسی شود.

**منابع:** [سیاست اتصال‌ها](web/service/connection_policy.go)،
`third_party/Xray-core/proxy/proxy.go`،
[آزمایش‌های سیاست اتصال](web/service/connection_policy_test.go).

[فهرست مستندات](#documentation).

</details>

<a id="guide-docs-history-fa-md"></a>
<details>
<summary>تاریخچهٔ توسعه و اولین انتشار پایدار</summary>

`v1.0.0` اولین نسخهٔ پایدار این فورک است؛ شماره‌نسخه‌ها و نتایج قدیمیِ داخل طرح‌ها، انتشار پایدار قبلی این فورک محسوب نمی‌شوند.
مرجع تاریخچهٔ زیر، کامیت `42c92d6a0c8d2349654e3a7338608c1fedb45dcd` پیش از هماهنگ‌سازی مستندات و ترجمه‌های نسخهٔ پایدار است.
تعداد کامیت‌های قابل دسترسی در آن نقطه: **40**. برای وضعیت منتشرشده، [یادداشت نسخه](#guide-docs-release-notes-v1-0-0-md) و [ریلیز GitHub](https://github.com/admin6501/vpn-ui/releases/tag/v1.0.0) مرجع‌اند.

عنوان‌های جدول، پیام واقعی کامیت‌ها هستند و ادعای اجرای دوبارهٔ آزمون‌های تاریخی ندارند. ۱۰۰ کامیت آخر:

| کامیت | تاریخ | تغییر ثبت‌شده |
| --- | --- | --- |
| 42c92d6 | 2026-10-21 | Merge pull request #28 from admin6501/feat/client-renew |
| ce5be79 | 2026-10-21 | Add client renewal preserving quota, credentials and inbound access |
| 466fc1a | 2026-10-21 | Merge pull request #27 from admin6501/fix/go1273-xray-ca-pinning |
| 4bc3e33 | 2026-10-21 | Fix Go certificate distrust and Xray CA pinning release vulnerabilities |
| a2bd114 | 2026-10-21 | Merge pull request #26 from admin6501/fix/node-menu-ci-portability |
| d0c5675 | 2026-10-21 | Keep node menu regression tests portable on release runners |
| 536b851 | 2026-10-21 | Merge pull request #25 from admin6501/fix/node-sync-ipsec-menu |
| 41efe7b | 2026-10-21 | Speed up node synchronization and add IPsec selection and node menu |
| 8ea9ad8 | 2026-10-19 | Merge pull request #24 from admin6501/fix/gre-peer-public-ip-editor |
| 0d0632c | 2026-10-19 | Allow editing GRE peer router public IPs from setup |
| 1277d76 | 2026-10-19 | Merge pull request #23 from admin6501/fix/brand-reset-browser-workflow |
| a7288f0 | 2026-10-19 | Run branding and client reset browser checks with Playwright setup |
| 21249ca | 2026-10-19 | Merge pull request #22 from admin6501/fix/gre-l2tp-client-tools-brand |
| a279a30 | 2026-10-19 | Fix GRE/L2TP coexistence and add edit reset and panel branding |
| fea02c3 | 2026-10-19 | Merge pull request #21 from admin6501/fix/blocked-client-disable |
| f0df53c | 2026-10-19 | Fix manual client disable while representative is blocked |
| 0cb6722 | 2026-10-18 | Merge pull request #20 from admin6501/fix/subscription-browser-page |
| 92d6387 | 2026-10-18 | fix: preserve subscription page data during representative suspension |
| da21a93 | 2026-10-18 | Merge pull request #19 from admin6501/fix/preserve-representative-username-case |
| 0b1f622 | 2026-10-18 | fix: preserve administrator and representative username spelling |
| 4d149ba | 2026-10-16 | Merge pull request #18 from admin6501/fix/expired-includes-exhausted-quota |
| 2390b1c | 2026-10-16 | Count quota-exhausted accounts as expired |
| bb7e673 | 2026-10-16 | Merge pull request #14 from admin6501/fix/first-navigation-and-config-names |
| 0a5a2f4 | 2026-10-16 | Fix initial panel navigation and preserve inbound names in shared configs |
| c4f5db4 | 2026-10-16 | Merge pull request #13 from admin6501/fix/panel-refresh-performance |
| d777831 | 2026-10-16 | Reduce traffic write contention and repair panel refresh lifecycle |
| 5a24db0 | 2026-10-16 | Merge pull request #12 from admin6501/fix/exact-inbound-traffic |
| acc015f | 2026-10-16 | Record exact Xray membership traffic and retain concurrent meters |
| 663ec8c | 2026-10-16 | Merge pull request #11 from admin6501/fix/account-info-shared-traffic |
| c827618 | 2026-10-15 | Run account usage regressions before publishing release assets |
| 2c3a965 | 2026-10-15 | Fix duplicated shared traffic in account info breakdown |
| 95acc0c | 2026-10-15 | Merge pull request #10 from admin6501/fix/repeated-native-backup-restore |
| 262da51 | 2026-10-15 | Complete repeated native restores within the original authorized request |
| dc958ee | 2026-10-15 | Merge pull request #9 from admin6501/fix/representative-role-group-defaults |
| f0dd663 | 2026-10-15 | Preselect allowed representative groups when choosing a role |
| 8655c5c | 2026-10-15 | Merge pull request #8 from admin6501/fix/admin-group-permissions-and-access |
| 83500c2 | 2026-10-15 | Assign administrator groups and delegate independent group permissions |
| a043ac9 | 2026-10-15 | Merge pull request #7 from admin6501/fix/representative-overview-connection-counts |
| f764a80 | 2026-10-15 | Preserve representative Overview TCP and UDP connection counts |
| 5fd5940 | 2026-10-15 | Merge pull request #6 from admin6501/fix/imported-groups-representative-access |

[راهنمای فعلی پنل](#guide-docs-panel-guide-md) · [فهرست مستندات](#documentation)

</details>

<a id="guide-docs-v1-0-0-panel-update-fa-md"></a>
<details>
<summary></summary>

# یادداشت به‌روزرسانی VPN-UI

- مشخصات دستگاه‌ها و مرورگرهای مورد اعتماد در Account Security از رنگ‌های تم پنل استفاده می‌کنند و در حالت روشن و تیره خواناترند.
- فیلدهای سرعت دانلود و آپلود پس از آستانه مصرف منصفانه فضای جداگانه دارند. عنوان‌ها در عرض‌های کوچک و بزرگ خوانا می‌مانند.
- انتخاب واحد سرعت در تنظیمات کلاینت با بخش Limit Speed هماهنگ شده است. هر MB/s معادل ۸ Mbps است. فرم مقدار و واحد انتخاب‌شده را هنگام باز کردن دوباره تنظیمات نمایش می‌دهد.
- رنگ‌بندی بخش‌های Activity، گروه‌ها، Nodeها، تنظیمات پنل، پیکربندی Xray و Balancers با تم پنل هماهنگ‌تر شده است.
- ترجمه‌های رابط پنل و پیام‌های ربات تلگرام تکمیل شده‌اند. تغییرات ربات شامل فهرست کلاینت‌ها، جزئیات اتصال، اعلان‌های تمدید، پیام‌های اتصال تلگرام و راه‌های تماس با پشتیبانی است.

- نام میزبان در گزارش پشتیبان تلگرام یک‌بار نمایش داده می‌شود.

</details>

<a id="guide-flowchart-en-md"></a>
<details>
<summary>How the VPN backends interact with Xray-core</summary>

**v1.0.0 scope:** these diagrams show VPN data/control paths. Account/group authority and per-request localization are described in [architecture](#guide-docs-architecture-md); dedicated location polling, counters and lease behavior are in [Nodes](#guide-docs-nodes-md). Read the [panel guide](#guide-docs-panel-guide-md) for current operation. The diagrams do not certify live connectivity on every host.

The VPN backends don't route traffic themselves. They only **terminate the tunnel** (or, for the
relays, the client's connection) and hand every client's packets to **Xray-core**, which does the
per-account routing, limits and egress. The bridge is an nftables **TPROXY/REDIRECT** hop into a
**dokodemo-door** inbound that the panel writes into the Xray config; the relays use a loopback
**socks** inbound instead.

The diagram illustrates the main daemon, kernel and relay paths rather than a complete protocol
inventory. GRE uses its managed interface and nftables path; see [GRE](web/service/gre.go).

The main branches are:

- **Daemon-backed tunnels** (procmgr children): PPTP, L2TP (RAW), L2TP/IPsec, OpenVPN, OpenConnect,
  SSTP and IKEv2. `pptpd`, `xl2tpd`, `openvpn`, `ocserv`, `accel-ppp` (SSTP) and `charon` (IKEv2
  plus the IPsec leg of L2TP/IPsec) run as panel child processes and bring up a `ppp0`/`tun0`
  interface holding a pool IP.
- **In-kernel, no daemon**: WireGuard (C) on the in-tree `wireguard` module, and AmneziaWG on the
  out-of-tree `amneziawg` module that the panel builds on the host with **DKMS**. The panel programs
  the peers directly and the kernel brings up `wgc0`/`awg0`. Both authenticate by public key, so
  **RBridge** supplies the session record, traffic accounting and User Limit that RADIUS would
  otherwise provide.
- **Userspace relays** (no tunnel, no pool IP): MTProto Proxy (`telemt`) and SSH (a gateway written
  into the binary itself). They terminate the client's connection and re-emit it into Xray's
  loopback **socks** inbound with the account as the socks username, so routing keys on that
  username rather than on a source IP.

```mermaid
flowchart TB
  Client["VPN Client<br/>(L2TP/IPsec · PPTP · OpenVPN · OpenConnect · SSTP · IKEv2)"]
  KClient["Key-based VPN Client<br/>(WireGuard (C) · AmneziaWG)"]
  RClient["Relay Client<br/>(Telegram over MTProto · ssh -D dynamic SOCKS)"]

  subgraph PANEL["vpn-ui panel (root process)"]
    PROC["procmgr<br/>supervises the daemons"]
    RAD["in-binary RADIUS<br/>127.0.0.1:1812 auth · :1813 acct"]
    HOOK["OpenVPN hooks<br/>auth / connect / disconnect / evict"]
    RB["RBridge sweeper<br/>sessions + quota + User Limit<br/>for the key-based protocols"]
    SSHSRV["in-binary SSH gateway<br/>no daemon, no bundle"]
    CONF["writes Xray config:<br/>dokodemo-door inbound +<br/>per-account source-IP routing"]
    STAT["reads Xray stats (gRPC)<br/>enforces traffic / device limits"]
  end

  subgraph DAEMON["Bundled VPN daemons (procmgr children)"]
    D["xl2tpd · pptpd · openvpn · ocserv<br/>accel-ppp (SSTP) · charon (IKEv2 + L2TP/IPsec)"]
    MT["telemt (MTProto Proxy)<br/>userspace relay: no tunnel, no pool IP"]
  end

  subgraph KERNEL["Linux kernel data plane"]
    IFACE["ppp0 / tun0 / wgc0 / awg0<br/>client is assigned a pool IP"]
    NFT["nftables mark:<br/>UDP → TPROXY · TCP → REDIRECT"]
    RULE["ip rule fwmark 1 → table 100"]
  end

  subgraph XRAY["Xray-core (bundled, panel-managed)"]
    DOKO["dokodemo-door inbound<br/>sockopt tproxy, mark 255"]
    SOCKS["socks inbound (loopback)<br/>tag = MTProto / SSH inbound<br/>username = account"]
    ROUTE{"routing:<br/>match source IP → account<br/>or socks username → account"}
    OUT["outbound<br/>freedom / proxy / WARP"]
  end

  NET["Internet"]

  %% control plane
  Client -->|"tunnel + credentials"| D
  KClient -.->|"public-key handshake, in-kernel<br/>wireguard / amneziawg (DKMS), no daemon"| IFACE
  RClient -->|"obfuscated2 / dd / FakeTLS secret"| MT
  RClient -->|"username + password (checked in-process, no RADIUS)"| SSHSRV
  D -.->|"MS-CHAPv2 Access-Request"| RAD
  RAD -.->|"Accept + pool IP"| D
  D -.->|"user-pass / client-connect"| HOOK
  HOOK -.->|"lease per-account IP"| D
  RB -.->|"poll peers, evict over-limit devices"| IFACE
  RB -.->|"reconcile into the session registry"| RAD
  PROC --- D
  PROC --- MT
  CONF --> DOKO
  CONF --> ROUTE

  %% data plane
  D -->|"decapsulated packets"| IFACE
  IFACE --> NFT --> RULE --> DOKO
  DOKO --> ROUTE --> OUT --> NET
  MT -->|"relayed TCP, socks user = account"| SOCKS
  SSHSRV -->|"direct-tcpip → socks CONNECT · udpgw → socks UDP ASSOCIATE<br/>socks user = account"| SOCKS
  SOCKS --> ROUTE

  %% accounting + return
  OUT -.->|"per-account counters"| STAT
  MT -.->|"per-account octets (Prometheus scrape)"| STAT
  SSHSRV -.->|"per-account octets (in-process counters)"| STAT
  STAT -.->|"disconnect over-limit"| RAD
  NET -.->|"replies (symmetric path back)"| OUT
```

## Walkthrough

1. **Connect & authenticate.** How this happens depends on the protocol class. The daemon-backed
   tunnels dial in to their matching bundled daemon (all supervised by the panel's `procmgr`): L2TP,
   PPTP, SSTP, OpenConnect and IKEv2 in its `eap-mschapv2` mode authenticate through the **in-binary
   RADIUS** server (SQLite-backed, keyed by Calling-Station-Id), while OpenVPN goes through the
   panel's `openvpn-auth` hook. WireGuard (C) and AmneziaWG do a public-key handshake in the kernel
   with no daemon and no round-trip at all, as do the IKEv2 `psk` and `eap-tls` modes. The relays
   authenticate on their own terms: MTProto on the proxy secret, SSH on a username and password
   checked in-process.
2. **Address assignment.** On accept, the account gets a **source IP** from the inbound's pool (a
   block of consecutive IPs for multi-device _User Limit_ K), and the client's `ppp0`/`tun0`
   interface comes up with that IP. For WireGuard (C) and AmneziaWG the panel instead hands out one
   config, one keypair and one `wgc0`/`awg0` tunnel IP per device slot. The relays are the
   exception: they never allocate a pool IP, because there is no tunnel to number.
3. **Redirect into Xray.** For everything that owns an interface, nftables intercepts the client's
   traffic there: **UDP via TPROXY, TCP via REDIRECT** (the split avoids the IP_TRANSPARENT-on-IPv6
   bug), marking packets so `ip rule fwmark 1 → table 100` steers them into Xray's **dokodemo-door**
   inbound. The relays skip this hop entirely and speak to Xray's loopback **socks** inbound
   directly.
4. **Route by user.** Each VPN inbound has a paired dokodemo-door inbound that the panel injects
   into the Xray config. Xray **matches the packet's source IP to the account** and applies its
   rule, then picks an outbound (freedom, a proxy, or WARP). For the relays the same decision is
   made from the **socks username**, which carries the account.
5. **Egress & return.** The outbound sends to the internet; replies return symmetrically back
   through Xray, then the daemon or the kernel interface, and finally the client.
6. **Accounting & limits.** The panel polls Xray's **stats API over gRPC** for per-account usage;
   when a quota, expiry or device limit is hit it disconnects the client (via RADIUS or the OpenVPN
   hooks). MTProto is metered from a Prometheus scrape of `telemt` and SSH from in-process counters,
   since neither has traffic on an interface to count.
7. **RBridge, for the key-based protocols.** WireGuard (C), AmneziaWG and the IKEv2 `psk` /
   `eap-tls` modes never make a RADIUS round-trip, so on their own they would have no session
   record, no accounting and no User Limit. Once per traffic tick the **RBridge** sweeper polls
   their live peers and SAs, enforces quota, disable and the per-account **User Limit** K (evicting
   the losers), then reconciles the survivors into the very same RADIUS session registry and
   nftables accounting the RADIUS protocols already use.

[Documentation index](#documentation) · [Host prerequisites](#guide-docs-offline-install-md).

</details>

<a id="guide-gre-plan-md"></a>
<details>
<summary>GRE operation</summary>

## v1.0.0: current behavior

Enter each router peer public IP in the client editor when pinning it. A blank address permits supported dynamic raw-GRE learning; FOU needs a pinned peer. Preserve a host route to the outer server through the original physical gateway before routing the default into GRE. GRE is IP protocol 47, not TCP/UDP port 47. Plain GRE is unencrypted. Optional IPsec shares strongSwan with L2TP/IKEv2; enabling one inbound must preserve other protocols and their authentication configuration.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/gre.go](web/service/gre.go) ·
[web/service/corecatalog.go](web/service/corecatalog.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/gre-plan.md).

</details>

<a id="guide-ikev2-plan-md"></a>
<details>
<summary>IKEv2 and shared IPsec</summary>

## v1.0.0: current behavior

IPsec is a selectable shared engine and a required dependency for IKEv2/L2TP. Choose the authentication mode offered by the current form and use its exported identities/certificates. Do not overwrite the shared strongSwan configuration with a separate generic VPN script. Removal retains dependencies while another installed core needs them. Verify real host UDP/IPsec reachability independently of a running process.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/ikev2.go](web/service/ikev2.go) ·
[web/service/rbridge/rbridge.go](web/service/rbridge/rbridge.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/ikev2-plan.md).

</details>

<a id="guide-inbound-list-plan-md"></a>
<details>
<summary>Inbound and user pages</summary>

## v1.0.0: current behavior

Inbounds manages listeners, location and protocol settings; Users manages accounts across memberships. Overview counts unique accounts. Modern and legacy inbound dialogs remain supported through the panel preference. Client Info, exports and subscription views use current effective access and external endpoint data. The client menu includes Renew; the edit form includes traffic reset beside quota.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/html/inbounds.html](web/html/inbounds.html) ·
[web/assets/js/model/inbound.js](web/assets/js/model/inbound.js) ·
[web/inbound_translation_test.go](web/inbound_translation_test.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/inbound-list-plan.md).

</details>

<a id="guide-ip-limiter-plan-md"></a>
<details>
<summary>Source-IP limiting</summary>

## v1.0.0: current behavior

Enabled account policy is enforced in the data path, with reject-new or evict-oldest behavior. Visible source addresses are counted, so NAT clients share one address. Admission, eviction and policy reload are checked separately. A limit on one node is not a globally atomic session lock across locations. Speed and quota policies remain separate.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/speedlimit.go](web/service/speedlimit.go) ·
`third_party/Xray-core/common/speedlimit/iplimit.go`

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/ip-limiter-plan.md).

</details>

<a id="guide-management-cli-plan-md"></a>
<details>
<summary>Management CLI</summary>

## v1.0.0: current behavior

Run sudo vpn-ui for the panel management menu. Use its installed status, login recovery, update and removal options. Standard online update uses deploy.sh and retains the database. For nodes, running install-node.sh opens install/update, status, start, stop, restart, logs and confirmed removal; --install preserves direct scripted update. Existing pairing and counters survive an update. A fresh node must use the pairing command from the central panel. Terminal menu text is English.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/management-cli-plan.md).

</details>

<a id="guide-migration-install-migration-fa-md"></a>
<details>
<summary>بسته مهاجرت فقط اسکریپت‌ها و پیکربندی پیش‌فرض را دارد؛ هیچ باینری پنل یا ابزار اجرایی داخل آن نیست.</summary>

## سازگاری اولین نسخهٔ پایدار

مقصد `v1.0.0` است؛ پنل/ساب/ربات ۱۳ زبان دارند و خود ابزار مهاجرت فارسی و انگلیسی است.
`install.sh` دانلود آنلاین انجام می‌دهد؛ برای سرور آفلاین، ZIP ریلیز را منتقل و `migrate.sh` را محلی اجرا کنید.
حساب‌ها، گروه‌ها و مالکیت‌های پشتیبانی‌شده منتقل می‌شوند؛ نودهای PasarGuard منتقل نمی‌شوند.
رمزهای هش‌شده قابل بازیابی به متن ساده نیستند. مدت اصلی بستهٔ قدیمی ممکن است معلوم نباشد؛
تمدید دستی در این حالت تعداد روز را می‌پرسد. مصرف تاریخیِ بدون شناسهٔ اینباند قابل بازسازی دقیق نیست.
بکاپ سازگار، مرور کانفیگ و تست پروتکل‌های مورد استفاده بعد از انتقال لازم است.
[راهنمای کاربران و مصرف](#guide-docs-panel-guide-md) و [قواعد تمدید](#guide-docs-client-renewal-md).
نسخه سازگار admin6501/vpn-ui باید از قبل نصب باشد. اسکریپت از ساختار دیتابیس همان پنل استفاده می‌کند
و فایل اجرایی را تغییر نمی‌دهد.

The migration package contains scripts and default configuration only. A compatible admin6501/vpn-ui
panel must already be installed. Migration uses its database schema and leaves the installed binary
untouched.

## نصب و اجرای خودکار / Automatic migration

پنل vpn-ui باید از قبل روی Linux amd64 / arm64 نصب شده و فاقد کاربر و ورودی باشد. با root اجرا کنید:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/migration/install.sh)
```

اسکریپت زبان فارسی یا انگلیسی و مسیر کامل بکاپ را می‌پرسد، بسته آخرین انتشار را دانلود و SHA256 را
بررسی می‌کند. از نصب قبلی بکاپ می‌گیرد و در صورت شکست، آن را بازمی‌گرداند. رمز ورود همان رمز مدیر
اصلی پاسارگارد است.

vpn-ui must already be installed on Linux amd64 / arm64 with no accounts or inbounds. Run the command above
as root, choose Persian or English, then enter the full backup path. The installer downloads and
verifies the release bundle. Migration backs up the existing installation and rolls back on failure.
Sign in using the imported main administrator's existing PasarGuard password.

For unattended use / اجرای بدون پرسش:

```bash
VPNUI_MIGRATION_LANG=en bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/migration/install.sh) /root/backup.zip
```

# مهاجرت خودکار نصب خالی vpn-ui

بستهٔ اسکریپت‌ها را روی سرور مقصد Linux amd64 / arm64 استخراج کنید؛ Python 3 و unzip باید از قبل نصب باشند.
vpn-ui باید قبلاً نصب شده، خالی و دامنه و گواهی‌های پنل و اشتراک آن تنظیم شده باشند. فقط نصب‌های
systemd پشتیبانی می‌شوند. گواهی‌های فعلی در محل خود می‌مانند؛ فایل بکاپ دیتابیس حاوی خود گواهی‌ها
نیست.

```bash
chmod +x migrate.sh
sudo bash migrate.sh --dry-run /path/to/pasarguard-backup.zip
sudo bash migrate.sh /path/to/pasarguard-backup.zip
```

بدون آرگومان، مسیر بکاپ را می‌پرسد. اجرای واقعی سرویس را موقتاً متوقف، از دیتابیس و فایل اجرایی مقصد
بکاپ گرفته و دیتابیس تبدیل‌شده را جایگزین می‌کند؛ باینری نصب‌شده تغییر نمی‌کند. هسته‌ها و فایل‌های
گواهی نصب موجود باقی می‌مانند. در خطای تبدیل یا راه‌اندازی اولیه، برای بازگرداندن دیتابیس و فایل
اجرایی قبلی تلاش می‌کند. محل بکاپ بازگشت و گزارش‌ها چاپ می‌شود. وضعیت active سرویس به‌تنهایی تضمین
صحت اتصال VPN نیست؛ اتصال و لینک اشتراک را بعد از اجرا بررسی کنید.

نام ادمین اصلی در پایان چاپ می‌شود. رمز او همان رمز پاسارگارد است؛ اسکریپت رمز جدید نمی‌سازد و هش را
به رمز تبدیل نمی‌کند. همهٔ حساب‌های مدیران مبدأ، مالکیت کاربران و توکن‌های اشتراک مطابق مبدل منتقل
می‌شوند. دامنهٔ جدید یعنی URL جدید؛ توکن حفظ می‌شود. مسیر اشتراک مقصد را مطابق مسیر مورد استفادهٔ
کاربران تنظیم کنید.

اگر نام سرویس یا مسیرها متفاوت‌اند:

```bash
sudo env VPNUI_SERVICE=my-panel.service \
 VPNUI_BINARY=/opt/vpn-ui/vpn-ui-amd64 \
 VPNUI_DATABASE=/opt/vpn-ui/vpn-ui.db \
 bash migrate.sh /path/to/backup.zip
```

این نسخه آزمایشی است. اجرای dry-run تبدیل نمونه و نحو Bash تست شده؛ نصب و بازگشت واقعی روی سرور
systemd آزمایش نشده است. محدودیت‌های مبدل و عدم هم‌ارزی کامل نمایندگی همچنان برقرارند. از بکاپ تازهٔ
پاسارگارد استفاده کنید.

## اجرای آفلاین / Offline migration

بستهٔ `vpn-ui-auto-migration.zip` را روی دستگاه دارای اینترنت دانلود و به سرور منتقل کنید. پس از نصب
پنل و فراهم کردن Python 3 و unzip، بسته را استخراج و `bash migrate.sh /path/to/backup.zip` را اجرا
کنید. برای حالت آفلاین از `install.sh` استفاده نکنید؛ آن اسکریپت بسته را از اینترنت دانلود می‌کند.

Transfer and unzip the release migration package, then run `bash migrate.sh /path/to/backup.zip`
with the compatible panel, Python 3 and unzip already installed. `install.sh` is the online
downloader, not an offline installer.

## ترمیم شمارنده‌های حذف‌شده پس از مهاجرت

ابتدا پنل را با `deploy.sh` به‌روز کنید. اگر پس از حذف ورودی، حجم کاربران نامحدود
نمایش داده می‌شود و جدول مصرف خالی شده است، ابزار زیر فقط ردیف‌های گمشده را
از اطلاعات اصلی پاسارگارد و مصرف باقی‌ماندهٔ ورودی‌ها بازسازی می‌کند:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/migration/repair.sh)
```

ابزار سرویس را موقتاً متوقف می‌کند، بکاپ خصوصی می‌گیرد و سرویس قبلاً فعال را
دوباره راه‌اندازی می‌کند. حساب‌ها، مالکیت، رمزها، توکن‌ها و شمارنده‌های موجود
تغییر نمی‌کنند. مسیر غیرپیش‌فرض دیتابیس را به‌عنوان آرگومان اول بدهید.
مصرف جدیدی که تنها روی ورودی حذف‌شده ثبت شده بود از این دیتابیس قابل بازیابی
دقیق نیست؛ برای آن بکاپ قبل از حذف لازم است. اجرای مجدد ابزار ردیف موجود را
بازنویسی نمی‌کند. ابزار را هم‌زمان با یک سرویس دیگر که همین دیتابیس را می‌نویسد
اجرا نکنید.

برای کاربران واردشده، پنل توکن سازگار با قالب پاسارگارد نمایش می‌دهد. لینک‌های
قبلاً صادرشده همچنان معتبرند. زمان صدور دقیق لینک قدیمی در بکاپ ذخیره نشده،
بنابراین متن توکن نمایش‌داده‌شده الزاماً با توکن قدیمی یکسان نیست. چرخاندن
توکن کاربر، اعتبار توکن‌های قبلی همان کاربر را لغو می‌کند.

</details>

<a id="guide-multi-inbound-client-plan-md"></a>
<details>
<summary>Accounts and memberships</summary>

## v1.0.0: current behavior

Users is the primary account manager. One account can have multiple inbound memberships with shared period quota and expiry; each membership retains its own access switch. Groups provide reusable assignment. Distinct accounts sharing a Sub ID remain distinct accounts. Renew and traffic reset project every authorized membership without recreating credentials.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/account.go](web/service/account.go) ·
[web/service/accountlist.go](web/service/accountlist.go) ·
[web/service/accountproject.go](web/service/accountproject.go) ·
[accounts-upgrade-guide.md](#guide-accounts-upgrade-guide-md)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/multi-inbound-client-plan.md).

</details>

<a id="guide-openconnect-plan-md"></a>
<details>
<summary>OpenConnect</summary>

## v1.0.0: current behavior

Install ocserv through Cores, configure the inbound certificate/endpoint and use the client account credentials. Embedded RADIUS supplies supported authentication/accounting; it is not an external daemon installation. Host tun/network privileges and reachable VPN ports are required. Check both runtime logs and measured upload/download for the deployed client mode.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/openconnect.go](web/service/openconnect.go) ·
[web/service/radius.go](web/service/radius.go) ·
[web/service/corecatalog.go](web/service/corecatalog.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/openconnect-plan.md).

</details>

<a id="guide-openconnect-remaining-bugs-md"></a>
<details>
<summary>OpenConnect diagnosis reference</summary>

## v1.0.0: current behavior

The diagnosis below records an earlier development state. It is not an outstanding-bugs checklist for v1.0.0. For a current failure, record the current commit, host/kernel, core status, sanitized ocserv/RADIUS logs and a reproducible client attempt. Current installation and node behavior are documented in the linked operational guides.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/openconnect.go](web/service/openconnect.go) ·
[web/service/radius.go](web/service/radius.go) · [test_unit/README.md](#guide-test-unit-readme-md)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/openconnect-remaining-bugs.md).

</details>

<a id="guide-redesign-plan-md"></a>
<details>
<summary>Current interface</summary>

## v1.0.0: current behavior

The shipped panel uses shared theme/components, responsive tables and thirteen web languages. Brand-aware titles and controls read the panel brand setting. Language selection is isolated per request, including subscription pages. The graphical Xray editor is shared between central and node configuration. The historical visual proposals below are not a separate theme installation procedure.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/html/inbounds.html](web/html/inbounds.html) ·
[web/assets/css/tokens.css](web/assets/css/tokens.css) ·
[web/assets/css/components.css](web/assets/css/components.css)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/redesign-plan.md).

</details>

<a id="guide-reseller-plan-md"></a>
<details>
<summary>Representative administration</summary>

## v1.0.0: current behavior

New representative accounts use consumption-based limits and scoped roles; migrated/prepaid accounts keep their applicable billing mode. Update and reset permission are separate; Renew requires both and the narrower scope. Lifetime usage is not erased by traffic reset or renewal. Enforced two-factor enrollment permits only account security/logout until complete. Customer enablement does not bypass exhausted representative policy.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/controller/reseller.go](web/controller/reseller.go) ·
[web/controller/representative.go](web/controller/representative.go) ·
[web/service/accountowner.go](web/service/accountowner.go) ·
[database/model/pasarguard.go](database/model/pasarguard.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/reseller-plan.md).

</details>

<a id="guide-speed-limit-plan-md"></a>
<details>
<summary>Speed and reset behavior</summary>

## v1.0.0: current behavior

Client overrides inherit when empty; zero means unlimited per direction. Storage uses 1024-byte KB/s; MB/s uses 1024-based bytes and Mbps uses decimal bits. Therefore 3 MB/s = 24 Mib/s, approximately 25.17 Mbps. Shared account pacing spans memberships; threshold changes use current-period usage, including central node snapshots. Traffic reset clears current usage without extending expiry or enabling deliberately disabled accounts. Renew additionally restarts the recorded package duration and enables the account; lifetime and node cursors remain.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/speedlimit.go](web/service/speedlimit.go) ·
`third_party/Xray-core/common/speedlimit/speedlimit.go`
· `third_party/Xray-core/common/speedlimit/io.go`

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/speed-limit-plan.md).

</details>

<a id="guide-ssh-plan-md"></a>
<details>
<summary>Built-in SSH proxy</summary>

## v1.0.0: current behavior

This is an embedded account-authenticated forwarding service, not a root shell or a system OpenSSH account manager. Preserve its host key on updates. Export the advertised external endpoint consistently and configure UDP gateway support when required by the client. Outbound SSH host-key pinning accepts the configured fingerprint; a mismatch must fail rather than silently trust a new key.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/ssh_server.go](web/service/ssh_server.go) ·
[web/service/ssh_socks.go](web/service/ssh_socks.go) ·
[web/service/sshoutbound.go](web/service/sshoutbound.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/ssh-plan.md).

</details>

<a id="guide-sstp-plan-md"></a>
<details>
<summary>SSTP</summary>

## v1.0.0: current behavior

SSTP uses its portable backend, TLS material and account authentication/accounting. Install its core, configure reachable endpoints and verify the certificate from the client. Listener availability is distinct from a successful PPP/VPN connection. Host PPP/network prerequisites remain necessary. Location inbounds use the same central account quota and permissions.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/sstp.go](web/service/sstp.go) ·
[web/service/corecatalog.go](web/service/corecatalog.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/sstp-plan.md).

</details>

<a id="guide-table-md"></a>
<details>
<summary>Distribution and architecture reference</summary>

**First stable release: v1.0.0.** This table describes deployment targets and architecture support, not a completed live test matrix. Ubuntu 24.04 and Debian 12/13 are recommended targets. Kernel VPN functionality also depends on the VPS kernel, modules, headers, privileges and reachable repositories. The release builds Linux amd64 and arm64 natively; the panel compatibility executable name is unchanged on ARM64. See [installation](README.md) and [test scope](#guide-test-unit-readme-md).

The published release binary is **Linux amd64 / arm64** and requires a running **systemd** system and root
access. Ubuntu 24.04 and Debian 12/13 are recommended. The table lists upstream target
distributions, not a full test certification of this fork.

| Distribution            | Upstream targets |
| ----------------------- | ---------------- |
| Ubuntu                  | 24.04, 26.04     |
| Debian                  | 12, 13           |
| Fedora                  | 43, 44           |
| AlmaLinux / Rocky Linux | 9, 10            |
| CentOS Stream           | 9, 10            |
| Arch Linux              | Rolling          |

Ubuntu 22.04 is not officially supported upstream. Kernel modules and protocol packages vary between
distributions and kernel flavors; installing the panel is not proof that every VPN backend works on
that host.

The optional apt step in [the offline installer](install-offline.sh) applies to apt-based
distributions. Other distributions use their own package managers. [Installation guide](README.md) ·
[Offline prerequisites](#guide-docs-offline-install-md) · [VM test harness](#guide-test-unit-readme-md).

</details>

<a id="guide-telegram-bot-readme-sales-bot-md"></a>
<details>
<summary>Telegram sales bot: installation and administration</summary>

This guide covers the **standalone VPN-UI sales bot**, not the panel's built-in management bot. The sales bot's current interface is Persian. [راهنمای فارسی](#guide-telegram-bot-readme-sales-bot-md) · [API integration](api-reference.md#representative-and-bot-integration) · [Panel migration](#guide-docs-bot-location-migration-fa-md)

## 1. Requirements

Use Ubuntu or Debian with systemd, root or sudo, x86-64 or ARM64, and network access to Telegram and the panel. The installer downloads prerequisites and a dedicated Node.js runtime. Obtain a BotFather token and the **numeric Telegram ID** of the main bot administrator, not an `@username`. That administrator must open the bot in a private chat and send `/start`.

Have a VPN-UI administrator or representative account with access to the necessary groups, the full panel URL including port and base path, and each panel's subscription base URL. Importing traffic during migration requires a main administrator account on the destination panel. The current sales bot cannot automatically log in to an account with two-factor authentication enabled. HTTP and HTTPS are supported; HTTPS protects credentials in transit.

Fresh installation creates an empty local database; it does not import existing Cloudflare services, orders or wallets. If a previous database or configuration exists, fresh installation stops rather than replacing it. Protect the bot token, panel credentials, subscription links and backups.

## 2. Install and set up your first sale

Run on the server:

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/scripts/install-telegram-bot.sh -o install-telegram-bot.sh && sudo bash install-telegram-bot.sh
```

1. Choose **1, fresh install**, and enter the BotFather token and numeric administrator ID. The installer creates and starts `vpn-ui-telegram-bot`.
2. Send `/start` to the bot in Telegram and open the administration panel, or send `/admin`.
3. Under **bot settings**, choose the panel connection option and enter the complete panel URL, username, password and subscription base URL. Use the separate add-panel option for additional panels.
4. Check connectivity and groups using the panel connection check. Under **category management**, create a category bound to one group on one panel. A group may contain multiple inbounds.
5. Under **plan management**, create a plan with category, traffic allowance, duration and price. Configure card and support details. Verify purchase and renewal with a test account and payment before selling.

Only one bot instance should receive updates for a token. If another instance uses a webhook, server menu option 7 removes the webhook after `YES` confirmation and disconnects that instance; pending updates are retained.

## 3. Server management menu

After installation open the menu from any directory:

```bash
sudo vpn-ui-bot
```

| Option | Purpose |
| --- | --- |
| 1 | Fresh install; stops if previous configuration or database exists. |
| 2 | Service status. |
| 3, 4, 5 | Start, stop and restart the bot. |
| 6 | Show the last 100 log lines. |
| 7 | Move from webhook to server polling, with confirmation. |
| 8 | Create a local bot database backup and show its path. |
| 9 | Download the current main-branch bot, back up and update it. Existing data is preserved; an unrecognized database schema change stops the update. |
| 10 | Uninstall the program. Permanently deleting configuration, database and backups requires a separate `DELETE` confirmation. |
| 11 | Counts in the **bot** database, not the total number of panel users. |
| 12 | Restore a bot database backup from its full path after `RESTORE` confirmation. |
| 13 | Enable or change the automatic Telegram backup interval, disable it, inspect its status or send a test backup; intervals use minutes or hours. |
| 0 | Exit the menu. |

If an older menu fails to update because a runtime module was omitted, run the current updater directly once. The current updater stages runtime files and checks entry-point imports before stopping the service; if a module is missing, preparation fails while the existing service remains running:

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/telegram-bot/manage-server.sh -o /tmp/vpn-ui-bot-update.sh && sudo bash /tmp/vpn-ui-bot-update.sh --update
```

Local snapshots are stored in `/var/lib/vpn-ui-bot/backups`. These are bot database backups, not panel backups. Restore validates the file and backs up the current bot database before replacing it; reconcile pending orders and services with the panel afterwards. Current configuration and token remain; a changed token may require panel credentials to be configured again. Automatic backups go only to the main administrator IDs recorded at installation; each must first send `/start`.

## 4. Customer menu

- **My services:** View each service's live status and subscription link, list individual configurations and request their text or QR, open the subscription page and renew. Configuration availability depends on the subscription output and panel. Customers may confirm deletion of a service, which also deletes it from the panel. Only bot administrators can toggle individual configurations.
- **Buy:** Choose a category, plan and custom or random service name, then pay by wallet or card transfer. A duplicate custom name is rejected and another is required.
- **Wallet:** View balance and history and request a top-up within configured limits. A card-receipt top-up is credited after administrator approval.
- **Trial:** When enabled, the categories selected by the administrator are listed with their panel names; the customer chooses one and then a custom or random name. Each user gets one trial in total, not one per panel.
- **My referral code / enter referral code:** Obtain or register an invitation code according to the administrator's settings. The inviter's reward is a discount on the next purchase, not a wallet deposit.
- **Download apps / support:** View configured applications and download links or contact support.
- **Change location:** When enabled by the administrator, the customer can choose a destination for their service. The new subscription link appears in that service after migration.

## 5. Telegram administrator menu

Open `/admin` or the administrator button:

| Option | Purpose |
| --- | --- |
| Bot settings | Panel connections, trial, card, support, channel, start text, menu image, wallet limits, alerts, automatic deletion and location changes; see the next section. |
| Plan management | Add, change price, traffic, duration and category, or delete a plan. Customers choose category before plan. |
| Category management | Create, rebind or delete categories and select a group on a panel. Identically named groups on different panels are distinct. |
| Administrators | List administrators; only the main administrator can add or remove additional administrators. |
| Sales statistics | View statistics recorded by the bot. |
| User list | Ten users per page; view services, all orders and wallet history, adjust balance, send a private message and block/unblock bot access. Blocking the bot does not disable VPN service. |
| Service search | Search bot-registered service or panel account names, view status, manage configurations and confirm deletion from both bot and panel. The bot ID is the service's internal database number. |
| Broadcast / message status | Preview and confirm text, photo, voice/audio or forwarded broadcasts; inspect sent, failed and uncertain results. Blocked users are excluded and uncertain delivery is not automatically repeated. Private messages from the user page are text. |
| Wallet management / orders needing review | Review and adjust balances with a ledger; the user receives an adjustment notification. Refunded payments with uncertain outcomes remain available for review. |
| Referral reward | Set the inviter's next-purchase discount in toman; zero disables it. |
| Discount codes | Create percentage or fixed codes with total, per-user and day limits; zero for a limit means unlimited. Disable or delete codes as needed. |
| App management | Add, edit, enable, disable or remove an application and its download links. |
| Allow trial again / reset all trials | Re-enable a single user's trial or, after confirmation, reset completed trial eligibility for everyone. Existing services are not deleted and uncertain requests remain protected. |
| Check panel connection | Test connectivity and show accessible groups/inbounds. |
| Customer menu | Return to the customer view. |

Commands are also available: `/settings`, `/set KEY VALUE`, `/plans`, `/setprice KEY PRICE`, `/setplan KEY PRICE GB`, `/delplan KEY`, `/stats`, `/admins`, `/addadmin ID`, `/deladmin ID`, `/resettest ID` and `/panelcheck`. Use the button menu to create a plan and set its category and duration.

## 6. Settings and payments

- **Connected panels:** The main bot administrator can view status/groups and edit the name, address, username, password and subscription base for each panel. Changing its name only changes its display label; it does not transfer the connection or services. A panel with a registered service or pending order cannot be removed. Changing a category's group or panel URL alone does not transfer existing services.
- **Trial:** Enable/disable it and set its traffic in MB, duration in days and select or clear one or more trial categories. The previous single selection is retained after update.
- **Card and support:** Set the card number, cardholder and support ID. After choosing card transfer, the customer sees amount and card details and sends a photo receipt for administrator review. Wallet is a separate payment method.
- **Minimum and maximum wallet top-up:** Set in toman; a maximum of zero means no configured maximum.
- **Required channel membership:** First add the bot to the channel as an administrator, then set the channel username or ID and invite link.
- **Start text and menu image:** `{name}` inserts the user's name. Send `-` to restore the default start text or clear the image URL.
- **Subscription alerts:** Enable/disable and configure days and GB remaining. Zero disables the respective threshold; no alert is sent for an unlimited dimension. The server checks approximately every five minutes, up to 500 panel accounts per pass.
- **Automatic expired-service deletion:** Disabled by default. Set days after expiry; zero means no additional grace period. Only registered services with a real expiry are considered; exhausted traffic alone is insufficient. A pending review or uncertain identity blocks deletion.
- **Customer location change:** Enable or disable customer-initiated migration.

Referral discount is applied first, then a coupon applies to the remaining price. Coupon capacity is reserved during checkout and released on cancellation or incomplete payment according to its deadline; a receipt awaiting review can hold it until resolved. Rejecting a receipt does not automatically refund a bank transfer.

## 7. Renewal and migration

Bot renewal offers plans in the service's category and **edits the existing client**. Existing usage remains; the purchased traffic and time are added to the remaining allowance. An expired deadline starts from renewal time; unlimited quota or time stays unlimited. The panel's own renewal button has different reset semantics. Representative renewals and identities containing `/` require a panel with the guarded edit capability; representative credit and duration policies still apply. Coordinate simultaneous edits made directly in the panel and bot.

For migration connect both panels and create a destination category bound to its group. From **connected panels → bulk service migration**, the administrator can choose one, several or all services of the source panel. When enabled, a customer can migrate their own service. Only services registered in the bot are moved. The destination requires the traffic-import API and a main administrator account; after destination verification, the source service is deleted. Source usage not yet recorded can be missed. Rebinding a category alone does not move services.

When a create, renewal, delete or migration response is uncertain, reconcile the order and service in the bot and panel before retrying; blind retries can apply an operation twice. When a wallet payment has an uncertain panel result, the amount returns to the wallet and the order is held for review. Check both panels before releasing a migration review lock.

## 8. Troubleshooting and files

```bash
sudo systemctl status vpn-ui-telegram-bot --no-pager -l
sudo journalctl -u vpn-ui-telegram-bot -n 100 --no-pager
```

If the bot does not respond, check service status, Telegram connectivity and any webhook used by another instance. If panel connection fails, verify the full URL/base path, credentials, group permissions and the 2FA limitation. “Service not found” can mean the saved identity was not found in the connected panel; also check connectivity. For uncertain payments or operations, reconcile the order, wallet and both sides before retrying.

Application files are under `/opt/vpn-ui-telegram-bot`, configuration under `/etc/vpn-ui-bot`, and the database and backups under `/var/lib/vpn-ui-bot`. Changing the bot token can require encrypted panel connections to be configured again.

</details>

<a id="guide-test-unit-readme-md"></a>
<details>
<summary>vpn-ui test unit</summary>

## First stable release verification

The [release workflow](.github/workflows/release.yml) builds amd64 and arm64 natively and runs accounting, renewal/permission, node data-path, TLS, offline installer/update and browser regressions. Translation checks render every catalog message, preserve variables/configuration literals, resolve regional dialects and exercise concurrent panel/subscription languages. Mocked Telegram commands run locally; they do not send real chat messages. Browser checks cover all thirteen supported locales.

`node test_unit/inbound_create_roster_test.cjs` checks the real model/form handlers for empty
new listeners across protocols and Shadowsocks ciphers. `TestGroupsFreshInboundAndDeleteRecreatePreserveAccount`
uses real controller/database operations for group-free creation and replacement without credential/usage loss.
`TestInboundCreateGroupsBrowserRuntime` runs the same lifecycle with actual cipher selection in modern/legacy
forms, in English and Persian; enable it with `RUN_NODE_UI_BROWSER=1`.

Documentation/link coverage is checked by `python3 test_unit/documentation_test.py`; browser language selection by `node test_unit/language_selection_test.cjs`. The Incus matrix below is a separate privileged live-protocol harness, not evidence that all entries ran in CI. Do not substitute dated results for a current deployment test.

Automated end-to-end test harness for the vpn-ui panel across a matrix of Linux distros, driven over
the panel's real HTTP API and exercised with live VPN clients. Backend: **incus VMs**, **Python**,
**bash**.

> This is the upstream Incus harness, not a report that all distributions/protocols passed for this
> fork. It needs internet and privileged VM infrastructure; it is not an offline installation tool.
> For a release binary, copy `vpn-ui-amd64` to `test_subject/vpn-ui` and make it executable.

## What it tests

Per server distro (own isolated incus bridge, run in parallel):

1. **core-init** — push binary, start panel, run panel-driven provisioning (kernel modules +
   packages + daemons), reboot if required, assert every step ok/warn, modules loaded, cores not in
   error.
2. **server-setup** — create one inbound each for **openvpn / l2tp / pptp** (2 accounts each,
   `clientToClient` + `crossInbound` enabled), add the external **outbound** (non-default, parsed
   from a user-supplied Xray share link — vless/vmess/ss/trojan) and an email-based routing rule for
   `route_domain`, then assert the panel auto-translated `user`→`source-IP`.
3. **per protocol** (openvpn, l2tp, pptp), using 2 Ubuntu-26 client VMs:
   - **connect variants**
     - openvpn: tcp & udp × new & old cipher (server `cipherMode=all`)
     - l2tp: raw & ipsec (PSK)
     - pptp: single
   - **dns-resolve** (per connect variant) — `dig +short` a domain through the tunnel; PASS on an A
     record. Proves tunnel DNS works on every transport/cipher, not just once.
   - **internet** through the tunnel
   - **dns leak** (public bash.ws service; fail if a local-bridge resolver leaks)
   - **xray routing** — `route_domain` exits via the external outbound while `control_domain` uses
     the default; both exit IPs read from Cloudflare's `/cdn-cgi/trace`, a split (routed ≠ direct)
     proves routing. Exit country is not asserted (outbound is user-supplied).
   - **client-to-client** — client A pings client B on the same inbound
   - **cross-inbound** — client A pings a client on the _peer_ protocol's inbound (cross-inbound is
     an IP/inbound-level gate, so cross-protocol exercises it)
4. **awg** (AmneziaWG) - connect, dns-resolve, internet, dns-leak, xray routing, client-to-client
   and per-account usage/termination, the same shape as the `wg-c` phase. AmneziaWG is obfuscated
   WireGuard, so both ends need the out-of-tree `amneziawg` kernel module: the panel DKMS-builds it
   on the server during `core-init`, and this phase DKMS-builds it on the client VM as well
   (idempotent, a fast no-op once present) before it dials the tunnel.
5. **anytls / tuic / naive** - the Xray-**native** protocols. Everything above is served by a
   bundled daemon or an in-binary Go server with xray only downstream of it; here xray _is_ the
   server, so account matching, per-user stats and the limiter all run on the core's own path. The
   client is xray as well: the harness lifts the **server's live core** onto the client VM (the
   panel overwrites `bin/xray-linux-amd64` from its embedded copy on every start, so the file in
   `test_subject/bin/` can easily predate the protocol), runs it with a local socks inbound plus the
   matching outbound, and puts `badvpn-tun2socks` on `tun0` in front of it, the same system-tunnel
   trick `clients/ssh.py` uses. So they run the full shared suite (connect, dns-resolve,
   tunnel-egress, internet, dns-leak, routing, multi-inbound, usage, multiplier, termination)
   **minus** client-to-client and cross-inbound, which need a client tunnel address that a proxy
   never hands out. `routing` is the sharpest per-client proof in the harness for these: xray puts
   the matched account on the session, so the panel's `user` rules split A (freedom) from B
   (blackhole) with no source-IP translation at all. Per protocol, UDP is where each is most likely
   to be quietly broken, so it is asserted separately:
   - **tuic** - both relay carriers (`udpRelayMode` `native` = one QUIC datagram per packet, `quic`
     = UDP over a QUIC stream), dialed separately against one inbound
   - **anytls** - has no UDP transport; UDP is wrapped in the TLS stream (UoT), and DNS is
     deliberately _not_ routed around it so the check is real
   - **naive** - HTTP CONNECT, proxies no UDP at all: its UDP subtests are N/A with that reason, and
     DNS goes over TCP through the proxy (what a real naive deployment must do) rather than leaking
     to the physical route

### Routing test note

The panel auto-translates a routing rule authored by client **email** (`user:[…]`) into a per-client
**source-IP** rule (dokodemo-door carries no per-user identity; each account gets a deterministic
tunnel IP fed to Xray via tproxy+nftables). So the rule is authored by email exactly per spec, and
the harness both asserts the translation (`getConfigJson`) and proves it live.

## Requirements

- **root** (VM launch + provisioning need it)
- a supported host package manager — **apt / dnf / yum / pacman**
- image remotes reachable (`images:`); a missing distro image is **skipped**, not fatal
- outbound internet from the host/VMs (package installs, external outbound, leak service)
- host resources for `concurrency × 3` VMs (1 server + 2 clients per job)

The backend itself — **incus** (installed + `incus admin init`) and **python3 + requests** (the TOML
config is read with the stdlib `tomllib`) — is bootstrapped for you: on every start `run.sh` checks
it and installs/inits anything missing via `setup.sh` before running (see
[Backend setup](#backend-setup)). On a ready host this check is a no-op.

### Firewall

Each test job runs on its own managed incus bridge, which the host firewall must let through. The
harness opens each bridge in whatever firewall is active:

- **firewalld** — bridge added to the `trusted` zone (no polkit dialog: root, desktop agent
  stripped)
- **ufw** — `ufw route allow` in/out on the bridge + input for DHCP/DNS
- **plain nftables / iptables** (or no firewall) — nothing to do; incus manages its own bridge rules

## Backend setup

`run.sh` runs this for you; call it directly only to provision a host ahead of time:

```bash
sudo ./setup.sh          # install + init incus, python3, deps (idempotent)
```

`setup.sh` detects the package manager (apt/dnf/yum/pacman) and installs incus (Zabbly upstream repo
fallback on older host distros like Debian 12; EPEL on RHEL-family), python3 + pip and the python
deps, starts the incus daemon, and runs `incus admin init --minimal` if no storage pool exists.
Re-running is safe.

## Usage

```bash
# place the prebuilt amd64 binary named `vpn-ui` (+ its bin/ dir) in test_subject/
sudo ./run.sh                          # full 13-distro matrix (auto-setup if needed)
sudo ./run.sh --only ubuntu-24,arch    # subset
sudo ./run.sh -c /path/to/other.toml
```

Live output: parallel jobs stream to one terminal, each line tagged with its distro **and phase** —
`04:38:29 ubuntu-24 [PPTP]  -> A connect [✓ pass] …` — so interleaved jobs stay readable. An
apt-style **progress bar** stays pinned to the bottom row (finished/total distros + what each
in-flight distro is doing); it disappears when output isn't a TTY.

**Stopping a run** — press **Ctrl+C** once: the harness stops scheduling new distros, in-flight jobs
unwind at the next checkpoint (polling loops bail immediately) and tear down their own VMs +
bridges + firewall entries, then a safety-net sweep removes anything left by deterministic name. A
second Ctrl+C force-sweeps everything and exits now. Either way no VMs are left behind.

Output per run: `results/<timestamp>/`

- `results.json` — machine-readable full results
- `report.html` — interactive matrix (distro × phase); click a row for the per-subtest drilldown
  with full logs
- `<distro>.log` — per-job log file (phase-tagged, ANSI-stripped)

## Config (`config.toml`)

| key                                               | meaning                                                                                                                                   |
| ------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- |
| `binary`                                          | path to prebuilt vpn-ui panel binary (amd64, static, embedded daemons); default `test_subject/vpn-ui`, pushed with its sibling `bin/` dir |
| `concurrency`                                     | how many distros to test at once (each = 3 VMs on its own bridge)                                                                         |
| `panel.*`                                         | port / creds / base_path / scheme (defaults match the binary)                                                                             |
| `vless_outbound.link`                             | external outbound as an Xray share link (vless/vmess/ss/trojan); `OUTBOUND_LINK` in run.sh overrides it                                   |
| `vless_outbound.tag`                              | tag forced onto the parsed outbound (routing rule references it)                                                                          |
| `vless_outbound.route_domain` / `.control_domain` | routed-vs-direct domains for the trace split                                                                                              |
| `dns_resolve.domain`                              | domain `dig +short`'d through the tunnel per connect variant                                                                              |
| `servers[]`                                       | distro matrix; set `enabled:false` or use `--only` to trim                                                                                |
| `keep_failed_vms`                                 | keep a failed job's VMs for post-mortem instead of deleting                                                                               |

**Outbound link** — set once at the top of `run.sh` (`OUTBOUND_LINK="vless://…"`) or leave empty to
use `vless_outbound.link` in `config.toml`. Any Xray share link works: `vless://` `vmess://` `ss://`
`trojan://`, over tcp/ws/grpc/h2 with none/tls/reality. Parsed by `harness/xraylink.py`.

## Layout

```
run.sh                     root entrypoint (auto-bootstraps backend, then runs)
setup.sh                   host backend installer (apt/dnf/yum/pacman + incus init)
config.toml                everything tunable
test_subject/              the vpn-ui binary under test + its bin/ (xray + geo)
  vpn-ui                   prebuilt panel binary (amd64, static, embedded daemons)
  bin/                     xray core + geo*.dat + config.json (pushed with binary)
harness/
  orchestrator.py          parallel job pool; per-job VM lifecycle + phase-tagged logger
  console.py               bottom-pinned apt-style progress bar + serialized log output
  abort.py                 global Ctrl+C flag; polling loops + phase boundaries check it
  incus.py                 incus CLI wrapper (net + VM, exec/push)
  panel.py                 panel HTTP client (form-encoded, cookie session)
  provision.py             core-init phase
  server_setup.py          inbounds + accounts + outbound + routing
  protocols.py             per-protocol test driver (+ per-variant dns-resolve)
  checks.py                dns-resolve / internet / dns-leak / xray-route / peer-ping
  xraylink.py              parse vless/vmess/ss/trojan share link -> Xray outbound
  probes.py                one-time preflight (external outbound reachability)
  clients/{base,openvpn,l2tp,pptp,openconnect,sstp,ikev2,wgc,awg,mtproto,ssh}.py
                           client VM tooling + connect scripts
  clients/xraytun.py       shared system tunnel for the Xray-native protocols (lifts
                           the server's core to the client, socks + tun2socks on tun0)
  clients/{anytls,tuic,naive}.py
                           their per-protocol outbound + UDP behaviour
  model.py                 result model (JobResult/Phase/SubTest/Status)
report/report.py           results.json + self-contained report.html
```

## Status semantics

`pass` · `fail` (product issue) · `error` (harness/infra) · `skip` (prereq failed / not run) · `na`
(external dependency unavailable, e.g. VLESS down). A distro is "fully passed" only when every phase
is pass.

## Known client-side caveats (tune on real hardware)

- **l2tp/ipsec** uses strongswan's legacy `ipsec.conf` starter (`strongswan-starter`). If a future
  Ubuntu client drops it, the `connect-ipsec` subtest fails while `connect-raw` still validates
  L2TP.
- Package names in `clients/base.py::CLIENT_PKGS_APT` may drift across Ubuntu releases; install is
  best-effort per-package and only hard-fails if `openvpn` is missing.

## Optional apt helper checks (no VM host required)

```bash
bash test_unit/offline_prerequisites_test.sh
```

Run this command from the repository root. It sources the real installer helper and supplies fake
apt executables. It checks Yes/No/EOF handling, invalid answers, missing kernel packages and apt
update/install failures without downloading or installing packages on the test host. Systemd
install/update/rollback checks run separately in the release workflow.

</details>

<a id="guide-tunnel-carrier-plan-md"></a>
<details>
<summary>Tunnel carriers and routes</summary>

## v1.0.0: current behavior

Carrier/outbound policies route selected traffic through the configured next hop. Keep management and the tunnel own outer endpoint reachable outside a default route through that tunnel. Validate the generated route and endpoint reachability before sending all traffic. Panel payload accounting and whole-interface/tunnel meters can measure different legs and overhead; compare the same direction and interval.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/vpnoutcarrier.go](web/service/vpnoutcarrier.go) ·
[web/service/vpnoutvia.go](web/service/vpnoutvia.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/tunnel-carrier-plan.md).

</details>

<a id="guide-wireguard-plan-md"></a>
<details>
<summary>Kernel WireGuard</summary>

## v1.0.0: current behavior

Kernel WireGuard (wg-c) and native Xray WireGuard are separate implementations. Install the corresponding core and host prerequisites. Device slots use individual keys/configurations and tunnel addresses. Download a separate profile per device; copying one profile does not create a new peer. Stable account slots prevent unrelated deletions from shifting addresses.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/wgc.go](web/service/wgc.go) ·
[web/service/rbridge/rbridge.go](web/service/rbridge/rbridge.go) ·
[web/service/corecatalog.go](web/service/corecatalog.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/wireguard-plan.md).

</details>

<a id="panel-options"></a>
<details>
<summary>Panel option reference</summary>


<a id="panel-template-1"></a>
<details>
<summary>activity.html</summary>

[web/html/activity.html](web/html/activity.html)

All · Cancel · Close · Create · Delete · Disabled · Edit · No added balancers. · Enabled · Log In · Log Out · App name · Automatically delete old activity logs · Traffic blocked · Eligible · Last routed connection · No connections routed yet · Manual override · Preferred route · Recently used · Last selection unavailable · Live balancer status unavailable · Changed by · Client owner · Confirm payment · Has the client paid for the latest change? · Date and time · Delete the matching activity records? · Delete this month’s history · Delete through (UTC) · Download URL · Event · Changed fields · Active · No outbound is currently reachable · Refresh · Hide from my history · Filter by account · The latest 60 entries and all entries from the past 24 hours are protected. · Show low quota notices · Show upcoming expiry notices · Month (UTC) · My account · Next · This entry is not hidden · No payments awaiting confirmation · Operating system · Quota or validity extended · New clients, renewals, and quota or validity extensions stay pending until you confirm payment. · Remind me about client payments · Platform · Previous · Record client changes · Remaining quota · Show automatic renewal notifications · Automatic renewals · Restore to history · Keep logs for this many days · Allow this account to view its sign-in and sign-out history · Recycle bin · Set a new traffic quota and validity period when restoring a client. · My clients · Delete permanently · Permanently delete this entry? · Empty recycle bin · Permanently delete all entries in this section? · Administrators and representatives · Restore · Unknown owner · Email · Expiry · Expiry (days) · Renew · Clients · Total Flow · Fallback · Least Load · Least Ping · Random · Round Robin · Days per GB · Outbounds · Failover · Gateway failover · Emergency outbounds · Master outbound · Ordered backup outbounds · Save · Successfully · Unlimited · Update · Username

</details>

<a id="panel-template-2"></a>
<details>
<summary>admins.html</summary>

[web/html/admins.html](web/html/admins.html)

All · Cancel · Confirm · Create · Delete · Disabled · Edit · Enabled · Loading... · Admins · No data. · None · Move this account and its clients to the recycle bin? Their settings, quotas and validity will be preserved. · Add Admin · Custom permissions · Delete Admin · Delete this admin? This cannot be undone. · Edit Admin · Nickname · Panel owner · Permissions · Reassign Inbounds · Move every inbound owned by this admin to another admin. · Assign the administrators to another role before deleting this role. · Delete this administrator role? · Role name · Administrator roles · Super Admin · All permission boxes are active. Ownership-protected operations remain owner-only. · Two-Factor Auth · Username · Groups · Status

</details>

<a id="panel-template-3"></a>
<details>
<summary>client_activity.html</summary>

[web/html/client_activity.html](web/html/client_activity.html)

Cancel · Close · Delete · Disabled · Enabled · No data. · Offline · Online · Client activity · Local connection activity from the past 30 days. Enable recording in the client’s settings. · City · Connections · First observed · Last observed · IP-based location is approximate. · Online IP lookup · When enabled, public IP addresses missing location or operator data are sent to IPWhois over HTTPS when viewing client details. · Province or region · IP and domain details · Refresh · Network operator · Next · No client activity to display · Observed window · Observed domains · Observed IP addresses · Previous · Delete all activity logs · Permanently delete all client activity logs you can access, including those outside the current search? · Delete this client's logs · Permanently delete the selected activity logs for this client? · From (UTC) · Through (UTC) · Leave both dates empty to delete the selected logs for all dates. The range includes both dates and uses the connection start time. · Record connection activity · Duration · Disconnected at · Connection history · Connected at · Total usage · End time unknown · Auto-refresh · Interval · Details · Download · Upload · Minutes · Seconds · Search · Something went wrong

</details>

<a id="panel-template-4"></a>
<details>
<summary>clients.html</summary>

[web/html/clients.html](web/html/clients.html)

Cancel · Comment · Copied · Copy · Delete · Ended · Disabled · Edit · Enabled · Last Online · Loading... · Clients · Offline · Online · Expired clients · Unknown owner · Add Bulk · Change owner · Default · Start After First Use · Freeze · Frozen · Owner / reseller · The account moves to the new owner’s list. Previous usage remains charged to the previous reseller. · Change account owner · Unfreeze · Account Info · Add Client · Automatic renewal · Renewals remaining · days after first use · This client will be deleted from every inbound serving it: · Delete Client · Denser rows · Email · Expiry · Inbounds · Download / upload rate (~10 seconds) · No inbounds · The account keeps its credentials, quota and usage history, but nothing serves it: it cannot connect until an inbound is ticked. · pass · Protocol count · Quota · Renew · Representative permissions and balance rules apply. For a days-per-GB package, renewal purchases the full package. · Package duration (days) · Reset upload and download, restart the package duration from now, and enable the client. Keep the quota, connection details and inbound access unchanged. Lifetime accounting is retained. · The original duration is not recorded. Enter the package duration in days once; future renewals will reuse it. · Roomier rows · Search by email, comment or inbound · selected · Share link · link · shared · This figure includes usage whose source inbound was not recorded. That shared portion is already included in the account total. · Sort by · Days remaining (soonest first) · Name · Newest client · Oldest client · Remaining traffic % (lowest first) · days · Expired · Never · VPN username · user · All-time Traffic · Auto-refresh · Interval · Bulk Operations · Clear · Delete Depleted Clients · All panel clients · My clients only · Delete expired clients in the selected scope? · Export PDF · Export TXT · Info · Reset All Clients Traffic · Reset Traffic · Are you sure you want to reset traffic? · Subscription · Password · Reset · Unlimited

</details>

<a id="panel-template-5"></a>
<details>
<summary>common/client_audit.html</summary>

[web/html/common/client_audit.html](web/html/common/client_audit.html)

Comment · Disabled · Enabled · Inbounds · Client owner · Credentials · Groups · Initial validity · Initial quota · Limits · Remaining quota · Renewal period · Automatic renewals · Current usage reset to zero · Start After First Use · Frozen · Email · All-time Traffic · Reset · Status · Downloaded · Expiry · No expiry · Total quota · Uploaded · Unlimited · Usage

</details>

<a id="panel-template-6"></a>
<details>
<summary>common/device_lock.html</summary>

[web/html/common/device_lock.html](web/html/common/device_lock.html)

Log Out · Current Password · Forgot your PIN? · Panel locked · Reset device PIN · Unlock · Code

</details>

<a id="panel-template-7"></a>
<details>
<summary>common/page.html</summary>

[web/html/common/page.html](web/html/common/page.html)

Close · Subscription app downloads · Balancer status · Client change history · Client activity · Expired clients · Login and logout history · Clients below 1 GB · Clients expiring within 1 day · Pending payments · Automatic renewals · Activity · Recycle bin · Lock panel

</details>

<a id="panel-template-8"></a>
<details>
<summary>component/aPersianDatepicker.html</summary>

[web/html/component/aPersianDatepicker.html](web/html/component/aPersianDatepicker.html)



`date`

</details>

<a id="panel-template-9"></a>
<details>
<summary>component/aSidebar.html</summary>

[web/html/component/aSidebar.html](web/html/component/aSidebar.html)

Admins · Clients · Collapse sidebar · Core Settings · Overview · Expand sidebar · Inbounds · Log Out · Main navigation · Resellers · Panel Settings · Xray Configs · Account security · Groups · Nodes / locations · Telegram Bot

</details>

<a id="panel-template-10"></a>
<details>
<summary>component/aSubBlock.html</summary>

[web/html/component/aSubBlock.html](web/html/component/aSubBlock.html)

Subscription

</details>

<a id="panel-template-11"></a>
<details>
<summary>component/aTableSortable.html</summary>

[web/html/component/aTableSortable.html](web/html/component/aTableSortable.html)

Confirm · No data. · Reset

</details>

<a id="panel-template-12"></a>
<details>
<summary>component/aThemeSwitch.html</summary>

[web/html/component/aThemeSwitch.html](web/html/component/aThemeSwitch.html)

Dark · Theme · Ultra Dark

</details>

<a id="panel-template-13"></a>
<details>
<summary>component/bulkOpsModal.html</summary>

[web/html/component/bulkOpsModal.html](web/html/component/bulkOpsModal.html)

Close · Select all · Add to groups · Destination group · Changes to a group apply to all its users. New inbounds must be added to a group before use. · Move group members · All users in the source group will move to the destination. Their other groups will be kept. · Remove from groups · Source group · Groups · Amount · Apply · Bulk Operations · Selected accounts · days · ETA · An account can only be on one l2tp, pptp or ikev2 inbound at a time. Each of those authenticates through a shared daemon that does not name the inbound, so a second one would silently never be used. · Add days · Add traffic · Delete · Disable · Enable · Freeze · Subtract days · Subtract traffic · Unfreeze · Operation · Skip disabled accounts · Skip start-after-first-use accounts · Skip unlimited accounts

</details>

<a id="panel-template-14"></a>
<details>
<summary>component/clientActionIcons.html</summary>

[web/html/component/clientActionIcons.html](web/html/component/clientActionIcons.html)

Cancel · Delete · More Information · Remove from this inbound · The account keeps working on every other inbound serving it. · Export PDF · Export TXT · AmneziaWG Config · GRE Setup · SSH Config · WireGuard Config · QR Code

</details>

<a id="panel-template-15"></a>
<details>
<summary>component/clientActions.html</summary>

[web/html/component/clientActions.html](web/html/component/clientActions.html)

Cancel · Confirm · Delete · Offline · Online · Freeze · Unfreeze · Online, on one of this account's Xray inbounds. Xray does not report which one. · Affected · Permanently delete %INBOUNDS% inbound(s) and %CLIENTS% account(s)? Deleting an inbound removes all of its accounts. This cannot be undone. · Bulk update applied. · Select at least one inbound. · Bulk Operations · Skipped · Are you sure you want to delete all the depleted clients? · Delete Depleted Clients · Delete Client · Are you sure you want to delete client? · No accounts selected · Served on %COUNT% inbounds · An account can only be on one l2tp, pptp or ikev2 inbound at a time. Each of those authenticates through a shared daemon that does not name the inbound, so a second one would silently never be used. · Are you sure you want to reset the traffic of all clients? · Reset All Clients Traffic · Are you sure you want to reset the traffic of this inbound's clients? · Reset Clients Traffic · Reset Traffic · Are you sure you want to reset traffic? · Export failed · Available · Accounts that will be processed · Not enough traffic for the whole batch. You are short · QR Code · Reset

</details>

<a id="panel-template-16"></a>
<details>
<summary>component/trusted_devices.html</summary>

[web/html/component/trusted_devices.html](web/html/component/trusted_devices.html)

Config saved · Current Password · Save · Admin · Allow users to turn off auto-lock · Apply the trust duration to existing devices · Auto-lock after inactivity · Change device PIN · Confirm PIN · This device · Days remaining · Enable trusted devices · Trust this device · This device is now trusted and its PIN is set. · Expired · Trust expires · First sign-in · Last activity · Maximum idle time (s) · Minimum idle time (s) · Minutes · Turn off auto-lock · Current PIN · Panel owner · Reseller · Reset device PIN · Revoke device · Revoke all for this account · Revoked · Search by account name or ID · Seconds · Trusted devices · Trust validity (days) · Trusted · Trusted since · Code

</details>

<a id="panel-template-17"></a>
<details>
<summary>core.html</summary>

[web/html/core.html](web/html/core.html)

Cancel · Close · Confirm · Download · Loading... · Core Settings · absent · Add Core · Already installed on this host. · These cores are not installed on this host yet: · More cores available · Backend · Built into VPN-UI · Check all · This file is generated. A bad edit stops the core and every client on it goes offline. · File · The core did not come back up with this config. · The panel writes this file from your inbound settings. Saving an edit freezes it: inbounds and clients you add later will not appear in this file, and where the core reads its client list from it they will not be able to connect, until you reset to default. The panel checks what it can and puts the old text back if the core will not start, but a config that starts and then misbehaves is not something it can catch. · This core has no config file. Its state is kernel netlink, or it runs inside the panel binary. · This core has no inbound yet. Add an inbound for it first, then come back to edit its config. · Overridden · Reset to default · Save and apply · Save this override, rewrite the file and restart the core now? · Advanced config editor · setup console · Obfuscated WireGuard, built using DKMS · Router tunnels with optional IPsec · IKEv2/IPsec for native clients · L2TP/IPsec dial-in for native clients · Telegram MTProto proxy · AnyConnect-compatible TLS VPN · OpenVPN over TCP/UDP with .ovpn profiles · Legacy PPTP for older clients · Built-in authentication service · SSH gateway built into the panel · SSTP over HTTPS · Kernel WireGuard · Xray traffic routing engine · disabled · Edit config · enabled · Still used by %d inbound(s). Delete them first. · Hide step log · Inbounds · Initialize Setup · Installed · IP forwarding · iproute2 · Kernel modules · OS kernel · Logs · nftables · No logs available yet. · Install more cores on this host. Anything already installed keeps running untouched. · Add cores · Nothing to show here. · Install selected · Pick the VPN cores this server should run. Only what you choose is installed, and you can add or remove cores later at any time. Xray, RADIUS and SSH are built into the panel and are always available. · Choose the cores to install · Uninstall selected · Remove cores from this host. Requirements shared with a core you keep (IPsec, for instance, is shared by L2TP and IKEv2) are left in place. A core with inbounds cannot be removed until they are deleted. · Uninstall cores · present · Load the required kernel modules and enable IP forwarding. Safe to run repeatedly. · Re-run Setup · Reboot the server now? Every connection will drop for about a minute while it restarts. · Details · Xray, OpenVPN, OpenConnect, SSTP and RADIUS are unaffected and keep running. L2TP and PPTP stay offline until you reboot. · Later · Loads after reboot · Reboot now · Installed package · Reboot required to finish setup · This kernel doesn't ship the PPP/L2TP modules that L2TP and PPTP need. Setup installed a kernel that does and set it as the boot default. Linux only loads brand-new modules from a fresh boot, so one reboot is required to finish. · Server is rebooting · The panel will be unreachable for about a minute, then come back automatically. This page will reconnect on its own. · Refresh · Restart · Run Setup · Setup complete · Setup finished with errors; review the failed steps · Before the VPN cores can run, the host needs a one-time setup. It is safe to run on any Linux distribution and can be repeated at any time. · VPN backend not set up yet · Setting up the VPN backend… · Shares host requirements with · Show step log · Error · Idle (no inbounds) · Not installed · Running · Stopped · Extract bundled daemons · Enable IP forwarding · Set up IPsec (charon) · Load kernel modules · Stop · Status and control of every backend core · System / Provisioning · Uncheck all · uninstall console · Uninstall Core · Cores removed · inbound(s) are served by the cores you are removing. Choose what to do with them: · Delete the inbounds too · The inbounds and their clients are removed along with the core. · Keep the inbounds · They stay in the list but stop working until the core is installed again. · These cores still have inbounds · Kept, because a core you still have needs it · Removing cores... · Version · Locked · Live Log · This panel ships a pinned, patched Xray core bundled into the binary. Changing or updating the core version is not allowed. · Restart All Cores

</details>

<a id="panel-template-18"></a>
<details>
<summary>form/client.html</summary>

[web/html/form/client.html](web/html/form/client.html)

Comment · Host · Start After First Use · Duration · Auto Renew · Auto-renewal after expiration. (0 = disable)(unit: day) · Secret · External Proxy · IP Limit · Disables inbound if the count exceeds the set value. (0 = disable) · IP Log · The IPs history log. (to enable inbound after disabling, clear the log) · Clear The Log · Email · Please provide a unique email address. · Enabled · Leave blank to never expire · = Unlimited. (unit: GB) · Port · Reset Traffic · To find your subscription URL, navigate to the 'Details'. Additionally, you can use the same name for several clients. · Please provide Telegram Chat ID. (use '/id' command in the bot) or (@userinfobot) · Total Flow · Auth Password · blank = dynamic address · Click To Get IPs · Use a relay or CDN address in this account’s exported links. This changes the links, not the server listener. Leave disabled to use the server address. · label (optional), e.g. branch office · MTProto Proxy · Changing the username changes the authentication credentials. · Telegram ChatID · Update the configuration on every device after changing this username. · Public IPv4 address of the customer router. Leave blank for a dynamic address on the shared tunnel. · Optional NaiveProxy authentication username. Leave blank to use the account email. The username must be unique within this inbound. · Days per GB · The smallest account this reseller may create. · Select date · Expired · Subscription · Password · Remark · Reset · Security · Usage · Username

</details>

<a id="panel-template-19"></a>
<details>
<summary>form/inbound.html</summary>

[web/html/form/inbound.html](web/html/form/inbound.html)

Enabled · Listen IP · Accept · Access limits · Accounts · Advertise a different host or port to clients than the one this listens on. · Disabled · External Proxy · How many devices or addresses one account may hold here, and what happens at the cap. · How the bytes move, plus the socket options and final mask that ride with it. · Identity · IKE port (UDP), standard 500. Custom clients can use a different port; each inbound may use its own. · IP Limit · IP Limit Strategy · Listens on · Max simultaneous client IPs per account on this inbound. 0 = no limit. A client's own IP Limit overrides this default. Devices behind one NAT share one IP and count as one, so this caps addresses, not devices. · Most clients use port 1701 · Most clients use port 1723 · Moved · NAT-T Port · NAT-Traversal port (UDP), standard 4500. Used once a NAT is detected between client and server. · Network · New inbound · Not created yet. This is what you are typing. · Port · Protocol · Options specific to · Quota and billing · Reject · Security · Separate Ports · Settings · Sniffing · SSTP tunnels PPP over TLS; the client connects over TLS on this TCP port. Most clients use port 443 (the HTTPS port). · Stored on the inbound row, and the same on every protocol. · TCP and UDP are different transports, so both can bind the same port number. Off (default): they share one port. On: give TCP its own port. · The addresses and resolvers this inbound hands its clients. · The certificate and secrets this protocol authenticates with. · TLS, REALITY and the certificate this inbound presents. · Transport · UDP port this AmneziaWG interface listens on. 51821 is the convention, but each awg inbound is its own interface and needs its OWN port, so additional inbounds must differ. · UDP port this WireGuard interface listens on. 51820 is the convention, but each wg-c inbound is its own interface and needs its OWN port, so additional inbounds must differ. · What the core reads out of a connection to route it. · What this inbound is called and where it listens. · When an account is already at its IP Limit and a new client IP connects: reject the new one, or accept it and disconnect that account's oldest IP (all of its connections). Applies to every account on this inbound. · Duration · Last Reset · Leave blank to never expire · = Unlimited. (unit: GB) · Leave blank to listen on all IPs · Daily · Hourly · Monthly · Never · Weekly · Automatically reset traffic counter at specified intervals · Traffic Reset · Apply After · Throttle each account on this inbound to a fixed rate. The limit is per account: every client gets its own allowance at this rate, it is not a pool shared between them. · Download · Download rate per account, in KB/s. 0 = unlimited. · = Limit from the start. (unit: GB) · Set download and upload rates separately. When off, one rate caps each direction on its own (it is not a combined total). · Separate Directions · Speed Limit · Upload · Upload rate per account, in KB/s. 0 = unlimited. · Rate · Rate per account, in KB/s. Caps download and upload separately, each at this rate. 0 = unlimited. · Total Flow · Count traffic at a higher rate once a client passes a threshold. Traffic below the threshold counts normally. · = Apply to all traffic. (unit: GB) · Traffic Multiplier · Multiplier · How many times traffic past the threshold counts against the client's quota. For example, 2 counts 10 MB of usage as 20 MB. · TCP Port · UDP Port · This server · Server / location · Select date · Remark

</details>

<a id="panel-template-20"></a>
<details>
<summary>form/inbound_legacy.html</summary>

[web/html/form/inbound_legacy.html](web/html/form/inbound_legacy.html)

Enabled · Listen IP · Accept · Disabled · IKE port (UDP), standard 500. Custom clients can use a different port; each inbound may use its own. · IP Limit · IP Limit Strategy · Max simultaneous client IPs per account on this inbound. 0 = no limit. A client's own IP Limit overrides this default. Devices behind one NAT share one IP and count as one, so this caps addresses, not devices. · Most clients use port 1701 · Most clients use port 1723 · NAT-T Port · NAT-Traversal port (UDP), standard 4500. Used once a NAT is detected between client and server. · Port · Reject · Separate Ports · SSTP tunnels PPP over TLS; the client connects over TLS on this TCP port. Most clients use port 443 (the HTTPS port). · TCP and UDP are different transports, so both can bind the same port number. Off (default): they share one port. On: give TCP its own port. · UDP port this AmneziaWG interface listens on. 51821 is the convention, but each awg inbound is its own interface and needs its OWN port, so additional inbounds must differ. · UDP port this WireGuard interface listens on. 51820 is the convention, but each wg-c inbound is its own interface and needs its OWN port, so additional inbounds must differ. · When an account is already at its IP Limit and a new client IP connects: reject the new one, or accept it and disconnect that account's oldest IP (all of its connections). Applies to every account on this inbound. · Duration · Last Reset · Leave blank to never expire · = Unlimited. (unit: GB) · Leave blank to listen on all IPs · Daily · Hourly · Monthly · Never · Weekly · Automatically reset traffic counter at specified intervals · Traffic Reset · Apply After · Throttle each account on this inbound to a fixed rate. The limit is per account: every client gets its own allowance at this rate, it is not a pool shared between them. · Download · Download rate per account, in KB/s. 0 = unlimited. · = Limit from the start. (unit: GB) · Set download and upload rates separately. When off, one rate caps each direction on its own (it is not a combined total). · Separate Directions · Speed Limit · Upload · Upload rate per account, in KB/s. 0 = unlimited. · Rate · Rate per account, in KB/s. Caps download and upload separately, each at this rate. 0 = unlimited. · Total Flow · Count traffic at a higher rate once a client passes a threshold. Traffic below the threshold counts normally. · = Apply to all traffic. (unit: GB) · Traffic Multiplier · Multiplier · How many times traffic past the threshold counts against the client's quota. For example, 2 counts 10 MB of usage as 20 MB. · TCP Port · UDP Port · This server · Server / location · Select date · Protocol · Remark

</details>

<a id="panel-template-21"></a>
<details>
<summary>form/outbound.html</summary>

[web/html/form/outbound.html](web/html/form/outbound.html)

Obfuscation · Clients · Encryption · Host · None · Email · UUID · Version · Flow · Heartbeat · Interface Name · Rand · TCP keepalive idle (seconds) · TCP keepalive interval (seconds) · TCP unacknowledged data timeout (milliseconds) · Type · Address · Interval · Client · Network · Port · Public Key · No gRPC Header · Max Concurrency · Max Connections · Action · Address Port Strategy · TUIC requires a nonempty ALPN. Use h3. · Apply To · Array · Auth Password · Authority · BBR (Auto) · binary data · Brutal download rate · Brutal upload rate · Comma-separated domain rules, e.g. domain:example.com,full:example.com · Concurrency · Congestion · Custom Table · Custom Tables · CWND Multiplier · Debug · Delay · Delay (ms) · Dialer Proxy · Disable Path MTU Dis · Downlink (MB/s) · Download Speed · ECH Config List · Enter SHA256 fingerprints (base64) · Force Brutal · Fragment · Header Custom · Header DNS · Header DTLS 1.2 · Header SRTP · Header uTP · Header WeChat Video · Header WireGuard · Heartbeat Period · Hop Interval (s) · Hop Ports · Idle session timeout, in seconds. Leave blank for 30. The value must exceed 5; the session library replaces smaller values with 30. · Minimum number of idle sessions to keep ready for reuse. Each consumes memory and a connection. Leave blank for the default. · Interval for checking idle sessions, in seconds. Leave blank for 30. The value must exceed 5. This client setting need not match the server. · Idle Check · Idle Timeout · Init Conn Window · Init Connection Receive · Init Stream Receive · Init Stream Window · IPs Blocked · Keep Alive · Keep Alive Period · Keep Alive Period (s) · Keepalive interval, in seconds. Leave blank for the core default of 10. · Length · Max Conn Window · Max Connection Receive · Max Each Post Bytes · Max Idle Timeout (s) · Max Incoming Streams · Max Request Times · Max Reusable Secs · Max Reuse Times · Max Sending Window · Max Split · Max Stream Receive · Max Stream Window · Min Idle · Min Upload Interval (Ms) · mKCP Original · mldsa65 Verify · Mode · Multi Mode · ALPN must match the server. Use h3 unless the server is configured otherwise. A mismatch causes a TLS handshake failure. · The native mode uses QUIC datagrams for UDP. The quic mode carries UDP over reliable QUIC streams; packet loss may delay later packets. · No Kernel Tun · No Reuse · Noise · Noises · Obfuscation password · Optional separate NaiveProxy username. Leave blank to use the account email as the HTTP Basic username. · Open a new session for each connection instead of reusing an idle session. This adds a handshake and can help when a server or network device handles session reuse incorrectly. · Packet · Packets · Padding Max · Padding Min · Peers · Penetrate · Pin the SSH server host key with its SHA256 or legacy MD5 fingerprint. Leave blank to trust the first observed key, which is logged for later pinning. A mismatched pinned key refuses the connection. · pinned Peer Cert Sha256 · QUIC congestion control algorithm. The server must support it; the selected algorithms may differ by direction. · QUIC Params · Rand Range · Redirect · Reserved · Resolvers · Response Type · Route Mark · Rules · Send the first request with the TLS handshake to save one round trip. This first request is replayable. Enable only when the server supports it. · Server Name Indication · Servers · Short ID · Single qtype (e.g. 28) or list/range (e.g. 1,3,23-24) · String · TCP Masks · Account email on the server, used for traffic accounting. It is also the default HTTP Basic username. · UDP Hop · UDP Hop Interval Max (s) · UDP Hop Interval Min (s) · UDP Hop Port · UDP Masks · UDP over TCP · UDP Relay · Uplink (MB/s) · Upload Speed · 0 (BBR mode), e.g., 100 mbps · 0 = default · verify Peer Cert By Name · Vision Pre-Connect · Vision Seed · Client HTTP transport: TCP uses HTTP/2 over TLS; UDP uses HTTP/3 over QUIC and requires working UDP. The server must support the selected transports. This also updates transport and ALPN settings. · Workers · X-Padding Bytes · XHTTP Object · xudp Concurrency · keep the stored one · Mux · Service name · Strategy · Domain · Ignored while a dialer proxy is set: the dialer proxy takes precedence and the interface is never bound. · Link · Send Through · Server · SSH Server Address · Authentication · Private Key · Host Key Pin · Key Passphrase · Password · SSH Port · Status · Username · Tag · Unique Tag · Remove the stored secret · Import From File · Choose a file · Changing the tunnel type replaces this tunnel. Every field has to be entered again, including the keys and passwords, because the stored ones belong to the previous protocol. · Open Core Settings · This outbound is already pinned to the tunnel's device, so leave this empty unless you need a specific source address. It must then be an address the tunnel itself holds; anything else, including a hostname, is ignored and the tunnel is used as it is. · Tunnel Status · Comma-separated items · Allowed IPs · Domain Strategy · Endpoint · PreShared Key · Secret Key · Path · Protocol · Reset · Security · Transmission

</details>

<a id="panel-template-22"></a>
<details>
<summary>form/protocol/anytls.html</summary>

[web/html/form/protocol/anytls.html](web/html/form/protocol/anytls.html)

Number of Clients · Camouflage for the TLS record sizes of the first few records of a session, which is the part a censor can measure without decrypting anything. Each line is one rule: "stop=N" ends padding after the Nth record, and "N=min-max" gives the size range record N is padded into (commas split one record into several). The server's scheme is the authoritative one, so a client connecting with a different scheme is handed this one during the handshake. Leave it empty unless you have a reason: the built-in default is the scheme everyone else uses, and a unique scheme is itself a fingerprint. · One rule per line. Empty is not "no padding": it means the built-in default scheme, which is what most deployments should stay on. · Padding Scheme · Password · Client · Email · AnyTLS requires TLS encryption. A plaintext listener is appropriate only behind a trusted TLS terminator. Exposing it directly to the internet removes encryption and camouflage. · Clash and mihomo do not export this unsupported AnyTLS combination. Use TCP with TLS for those clients. Raw subscriptions remain available for compatible clients. · This inbound is not doing TLS

</details>

<a id="panel-template-23"></a>
<details>
<summary>form/protocol/awg.html</summary>

[web/html/form/protocol/awg.html](web/html/form/protocol/awg.html)

Host · Accept · Allow connected clients to reach each other · Also reach clients of other inbounds (both inbounds must enable this) · Alternate Endpoint(s) (a relay/CDN host:port) written into the generated client config and QR instead of this server's address. Clients dial the first that works. Leave off to use the panel host. · Assigned automatically on save · Auto-managed contiguous block. Grows automatically as clients are added. · Client to Client · Cross Inbound · DPI-obfuscation parameters. These must match on the client, which the generated config and QR embed automatically, so you rarely need to touch them. The magic headers (H1-H4) are minted by the server. · External Proxy · IP Range · Preshared Key · Reject · Server Public Key · User Limit · User Limit Strategy · When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. · Port · Optional extra symmetric protection. The server generates a preshared key per account; no manual key is required. · Device slots per account. Each slot gets its own keys, configuration and tunnel IP. Use a separate configuration on each device; reusing one configuration shares a single slot. · Number of junk packets sent before the AmneziaWG handshake. · Junk data prepended to the initial handshake packet. · Junk data prepended to the handshake response. · Server-generated header for the cookie packet. · Server-generated header for the initial handshake. · Server-generated header for the handshake response. · Server-generated header for transport packets. · Maximum junk packet size, in bytes. · Minimum junk packet size, in bytes. · The server public key is generated automatically when the inbound is saved. · Remark

</details>

<a id="panel-template-24"></a>
<details>
<summary>form/protocol/dokodemo.html</summary>

[web/html/form/protocol/dokodemo.html](web/html/form/protocol/dokodemo.html)

Destination Port · Network · Port · Port Mapping · Target Address · Follow Redirect

</details>

<a id="panel-template-25"></a>
<details>
<summary>form/protocol/gre.html</summary>

[web/html/form/protocol/gre.html](web/html/form/protocol/gre.html)

0 = kernel default · Allow connected clients to reach each other · Allow Unencrypted · Also accept GRE wrapped in UDP (FOU), for peers behind a NAT that cannot pass protocol 47. LINUX AND OPENWRT ONLY: MikroTik, Cisco and Keenetic do not implement FOU, which is why this is separate from the IPsec switch rather than bundled with it. Peers that do not use it are unaffected. Requires the peer's public IP to be filled in on the account: a peer left blank (dynamic) is always served over plain GRE, because UDP-wrapped traffic carries nothing the server can learn a changing address from. · Also reach clients of other inbounds (both inbounds must enable this) · Assigned automatically on save · Auto-managed contiguous block. Grows automatically as clients are added. · Client to Client · Cross Inbound · FOU Port · IP Range · IPsec PSK · Keep accepting tunnels that arrive WITHOUT IPsec. Turn this off to require encryption: bare protocol-47 packets are then dropped, so any router still configured for plain GRE stops working. Leave it on while migrating existing customers over. · Leave at 0 to let the kernel pick, which is almost always right: the correct value differs per mode (1476 for plain GRE, less under FOU or IPsec) and the kernel already knows which one applies. GRE does not negotiate MTU, so set it on the router too if you override it. · Outer TTL of the encapsulated packets. · peer routers · UDP encapsulation · UDP port the FOU listener binds. Must match encap-dport on the peer. · User Limit · Wrap the tunnel in IPsec (ESP transport mode) on the panel's shared strongSwan daemon. On the router this is an IPsec peer plus a policy for protocol GRE with tunnel=no. · Peer routers allowed per account. Each uses one tunnel address. Configure each peer’s public IP on the client account. Zero reserves 16 slots; maximum 64. · Preshared key for router authentication. A key is generated automatically; replace it if you need a different key. · FOU (UDP encapsulation) · IPsec Pre-Shared Key · IPsec

</details>

<a id="panel-template-26"></a>
<details>
<summary>form/protocol/http.html</summary>

[web/html/form/protocol/http.html](web/html/form/protocol/http.html)

Allow Transparent · Password · Username

</details>

<a id="panel-template-27"></a>
<details>
<summary>form/protocol/hysteria.html</summary>

[web/html/form/protocol/hysteria.html](web/html/form/protocol/hysteria.html)

Number of Clients · Auth · Client · Email · Version

</details>

<a id="panel-template-28"></a>
<details>
<summary>form/protocol/ikev2.html</summary>

[web/html/form/protocol/ikev2.html](web/html/form/protocol/ikev2.html)

Host · None · Accept · Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. · Allow connected clients to reach each other · Also reach clients of other inbounds (both inbounds must enable this) · Assigned automatically on save · Authentication Mode · Auto-managed contiguous block (10.6.x). Grows automatically as clients are added. · Certificate Source · Client to Client · Content · Cross Inbound · EAP-MSCHAPv2 (username/password) · External Proxy · Generate · Generate Self-Signed Cert · How clients authenticate. EAP-MSCHAPv2 uses each account's username/password. PSK uses one shared secret for everyone. EAP-TLS requires a client certificate per device. · IP Range · Mutual certificate (EAP-TLS) · Path · PSK (shared secret) · Reject · TLS Certificate · User Limit · User Limit Strategy · When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. · Port · Certificate · auto-detect server IP · Certificate Path · Key Path · Server Address (SAN) · Server Certificate · Server Key · shared secret for all clients · Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. · Use the panel's TLS certificate paths · All devices use the same preshared key. This inbound has one account that owns routing, traffic quota and device limits. Edit that account normally; devices do not enter separate usernames or passwords. · PSK uses one shared key for every device · Expired · Self-signed · Pre-Shared Key · Remark

</details>

<a id="panel-template-29"></a>
<details>
<summary>form/protocol/l2tp.html</summary>

[web/html/form/protocol/l2tp.html](web/html/form/protocol/l2tp.html)

Host · Accept · Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. · Allow clients to connect without IPsec encryption (raw L2TP on port 1701) · Allow connected clients to reach each other · Allow Raw (no PSK) · Also reach clients of other inbounds (both inbounds must enable this) · Client to Client · Cross Inbound · External Proxy · IP Range · IPsec PSK · Reject · User Limit · User Limit Strategy · When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. · Port · Leave blank to assign a range automatically. A new range is added when the current range is full. · Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. · IPsec · Pre-Shared Key · Remark

</details>

<a id="panel-template-30"></a>
<details>
<summary>form/protocol/mtproto.html</summary>

[web/html/form/protocol/mtproto.html](web/html/form/protocol/mtproto.html)

Host · Alternate Endpoint(s) (a relay/CDN host:port) written into every account's tg:// links instead of this server's address. An account with its own External Proxy set uses that instead of this. Leave off to use the panel host. · External Proxy · Port · An ad tag only counts if traffic goes through the Telegram middle-proxy relays, and that path is a property of the proxy process. While it is set, every account on this inbound egresses directly from this server and your outbound routing rules do not apply to any of them. Telegram derives the middle-proxy session key from the outgoing IP and port of this server, so sending that traffic through Xray would change the port and break the handshake. Clear the Ad Tag to route this inbound through Xray. · Ad Tag turns off Xray routing for this inbound · Classic Mode · The original obfuscated transport (no secret prefix). Widely supported but the easiest for DPI to fingerprint. Off means the proxy refuses the plain secret. · Secure Mode (dd) · Random-padding mode (dd secret prefix). Hides packet-length patterns from DPI. · FakeTLS Mode (ee) · FakeTLS (ee secret prefix): traffic looks like an ordinary HTTPS session to the domain below. The most censorship-resistant mode. · FakeTLS Domain · The domain the FakeTLS links impersonate, encoded into every ee secret on this inbound. Pick a real, reachable HTTPS site that is plausible and not itself blocked. Changing it invalidates the ee links already handed out. · User Limit · Max simultaneous client IPs per account, enforced by the proxy itself (the excess connection is refused). The default is 10; 0 is not unlimited, it allows 16. Devices sharing one IP behind NAT count as one. · Remark

</details>

<a id="panel-template-31"></a>
<details>
<summary>form/protocol/naive.html</summary>

[web/html/form/protocol/naive.html](web/html/form/protocol/naive.html)

Number of Clients · 404 Not Found · A directory on this server, served as a static site. It needs an index.html or the root path returns a directory listing, which no real website does. Everything in the directory is publicly readable, so do not point it at anything you would not publish. · Directory · Fixed String · Masquerade · Network · Password · Response Body · Returned verbatim for every path, so the whole site is one page. Fine as a quick placeholder, weak as camouflage: a host that answers every URL with identical bytes is easy to spot. · Reverse Proxy · Static Files · TCP,UDP (both) · The site to relay. Pick one that is plausible for this server's hostname, loads quickly and is not itself blocked where your users are: every unauthenticated request, including a censor's, is fetched live from it. Requests are made from this server, so its address is what the upstream site sees. · Type · Upstream URL · Username · What unauthenticated visitors get. 404 returns a plain Not Found. Static Files serves a directory from this server's disk. Reverse Proxy fetches a real site and relays it, which is the most convincing option and the one to pick if you have a site to point at. Fixed String returns one canned body for every path. · Which HTTP version the listener speaks. TCP serves HTTP/2 over TLS, which is what the naive client uses by default and what blends in everywhere. UDP serves HTTP/3 over QUIC: faster on a lossy path, but some networks throttle or block UDP/443 outright. Serving both lets a client pick and fall back on its own. · Client · Email · NaiveProxy uses HTTP Basic authentication. Base64 encoding is not encryption. A plaintext listener belongs only behind a trusted TLS terminator; exposing it to the internet reveals account passwords. · Without TLS, every account password is sent in the clear

</details>

<a id="panel-template-32"></a>
<details>
<summary>form/protocol/openconnect.html</summary>

[web/html/form/protocol/openconnect.html](web/html/form/protocol/openconnect.html)

Host · None · Accept · Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. · Allow connected clients to reach each other · Also reach clients of other inbounds (both inbounds must enable this) · Assigned automatically on save · Auto-managed contiguous block (10.4.x). Grows automatically as clients are added. · Certificate Source · Client to Client · Content · Cross Inbound · External Proxy · Generate Self-Signed Cert · IP Range · Path · Reject · TLS Certificate · User Limit · User Limit Strategy · When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. · Port · Certificate · Certificate Path · Key Path · Server Certificate · Server Key · Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. · Use the panel's TLS certificate paths · Expired · Self-signed · Remark

</details>

<a id="panel-template-33"></a>
<details>
<summary>form/protocol/openvpn.html</summary>

[web/html/form/protocol/openvpn.html](web/html/form/protocol/openvpn.html)

Host · Accept · AEAD, modern · All Devices · Allow connected clients to reach each other · Also reach clients of other inbounds (both inbounds must enable this) · Assigned automatically on save · CBC, legacy · Certificate Source · Certificates · Client Config · Client to Client · Content · Content: paste or generate PEM stored in the panel. File Paths: point OpenVPN at existing cert files already on the server — nothing is generated or written. · Cross Inbound · Custom · External Proxy · File Paths · Friendly Name · Generate Self-Signed CA · IP Range · Name shown for the imported profile in OpenVPN Connect, written into the .ovpn as `setenv FRIENDLY_NAME`. Leave blank to omit it, and the app falls back to the file name. · New Devices · Old Devices · Reject · TCP Config (.ovpn) · UDP Config (.ovpn) · User Limit · User Limit Strategy · When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. · Wrap the TLS control channel in a pre-shared key, which hides the handshake from probes. Optional: turn it off and no key is needed. Changing this on a live inbound means every client must re-import its profile. · Port · Auto-generated · Auto-generated from CA · Automatically managed address block. UDP uses 10.2.x and TCP uses the corresponding 10.3.x range. The block grows as clients are added. · CA Certificate File · CA Key · Mode · Server Certificate · Server Certificate File · Server Key · Server Key File · Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. · TLS-Crypt Key File · CA Certificate · tls-crypt Key · Remark

</details>

<a id="panel-template-34"></a>
<details>
<summary>form/protocol/pptp.html</summary>

[web/html/form/protocol/pptp.html](web/html/form/protocol/pptp.html)

Host · Accept · Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. · Allow connected clients to reach each other · Also reach clients of other inbounds (both inbounds must enable this) · Client to Client · Cross Inbound · External Proxy · IP Range · Reject · User Limit · User Limit Strategy · When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. · Port · Leave blank to assign a range automatically. A new range is added when the current range is full. · Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. · Remark

</details>

<a id="panel-template-35"></a>
<details>
<summary>form/protocol/shadowsocks.html</summary>

[web/html/form/protocol/shadowsocks.html](web/html/form/protocol/shadowsocks.html)

Encryption · Number of Clients · Password · Client · Email · Network · Reset

</details>

<a id="panel-template-36"></a>
<details>
<summary>form/protocol/socks.html</summary>

[web/html/form/protocol/socks.html](web/html/form/protocol/socks.html)

Enabled · Password · Username

</details>

<a id="panel-template-37"></a>
<details>
<summary>form/protocol/ssh.html</summary>

[web/html/form/protocol/ssh.html](web/html/form/protocol/ssh.html)

Host · Accept · Alternate Endpoint(s) (a relay/CDN host:port) written into the generated client config instead of this server's address. Leave off to use the panel host. · External Proxy · IP Limit · IP Limit Strategy · Reject · When an account is already at its IP limit and a new client IP connects: reject the new one, or accept it and disconnect that account's oldest IP (all of its sessions). · Port · Maximum simultaneous source IPs per account: default 10, maximum 64, zero unlimited. Devices behind one NAT count as one IP. At the limit, reject the new IP or evict the oldest IP. · Remark

</details>

<a id="panel-template-38"></a>
<details>
<summary>form/protocol/sstp.html</summary>

[web/html/form/protocol/sstp.html](web/html/form/protocol/sstp.html)

Host · None · Accept · Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. · Allow connected clients to reach each other · Also reach clients of other inbounds (both inbounds must enable this) · Assigned automatically on save · Auto-managed contiguous block (10.5.x). Grows automatically as clients are added. · Certificate Source · Client to Client · Content · Cross Inbound · External Proxy · Generate Self-Signed Cert · IP Range · Path · Reject · TLS Certificate · User Limit · User Limit Strategy · When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. · Port · Certificate · Certificate Path · Key Path · Server Certificate · Server Key · Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. · Use the panel's TLS certificate paths · Expired · Self-signed · Remark

</details>

<a id="panel-template-39"></a>
<details>
<summary>form/protocol/trojan.html</summary>

[web/html/form/protocol/trojan.html](web/html/form/protocol/trojan.html)

Number of Clients · Password · Client · Email · Fallbacks · Path

</details>

<a id="panel-template-40"></a>
<details>
<summary>form/protocol/tuic.html</summary>

[web/html/form/protocol/tuic.html](web/html/form/protocol/tuic.html)

Number of Clients · UUID · 0-RTT Handshake · Auth Timeout · Congestion Control · Heartbeat · How long a freshly opened connection may stay unauthenticated before the server drops it. Short is good: it is what stops an unauthenticated peer from holding QUIC state open. Raise it only if clients on a very slow path are being disconnected before they finish authenticating. · Interval between keepalive packets on an idle connection. These are what keep a NAT or firewall mapping alive so an idle tunnel does not silently go dead. Lower is more robust behind aggressive NAT and costs a little more battery and traffic. · Password · QUIC congestion controller for this listener. BBR usually wins on a lossy or long-haul path because it paces on measured bandwidth instead of backing off on every lost packet, which is what makes TUIC worth using in the first place. Cubic is the safe, well-understood default and matches what the network's TCP flows do. New Reno is older and gentler, useful mainly when BBR crowds out other traffic on a small link. · seconds · UDP Timeout · Client · Email · Server-side idle timeout for a UDP association. Allow enough time for idle game or voice sessions. · Allow a returning client to send its first request with the opening packet. This saves one round trip, but the first request is replayable. Enable only if the client supports it. · Clients must set ALPN to h3 · TUIC requires h3 in ALPN. Generated links already include it. When entering a profile manually, set this value to avoid a TLS handshake failure.

</details>

<a id="panel-template-41"></a>
<details>
<summary>form/protocol/tun.html</summary>

[web/html/form/protocol/tun.html](web/html/form/protocol/tun.html)

Interface Name · MTU IPv4 · Auto · Auto Outbounds · Auto Routing Table · DNS servers · Gateway · Maximum Transmission Unit. The maximum size of data packets. Default is 1500 · The name of the TUN interface. Default is 'xray0' · User Level · All connections made through this inbound will use this user level. Default is 0

</details>

<a id="panel-template-42"></a>
<details>
<summary>form/protocol/vless.html</summary>

[web/html/form/protocol/vless.html](web/html/form/protocol/vless.html)

Encryption · None · Number of Clients · Clear · Flow · Get New keys · ML-KEM-768 (Post-Quantum) · Rand · Reset · VLESS over TLS or REALITY on a TCP transport wants xtls-rprx-vision. Leave it on None for any other transport. · X25519 (not Post-Quantum) · Client · Client Settings · Protocol settings that apply to every account served on this inbound. · Email · Fallbacks · Vision Seed · Authentication · Path

</details>

<a id="panel-template-43"></a>
<details>
<summary>form/protocol/vmess.html</summary>

[web/html/form/protocol/vmess.html](web/html/form/protocol/vmess.html)

Number of Clients · Client · Email · Security

</details>

<a id="panel-template-44"></a>
<details>
<summary>form/protocol/wgc.html</summary>

[web/html/form/protocol/wgc.html](web/html/form/protocol/wgc.html)

Host · Accept · Allow connected clients to reach each other · Also reach clients of other inbounds (both inbounds must enable this) · Alternate Endpoint(s) (a relay/CDN host:port) written into the generated client config and QR instead of this server's address. Clients dial the first that works. Leave off to use the panel host. · Assigned automatically on save · Auto-managed contiguous block (10.7.x). Grows automatically as clients are added. · Client to Client · Cross Inbound · External Proxy · IP Range · Preshared Key · Reject · Server Public Key · User Limit · User Limit Strategy · When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. · Port · Optional extra symmetric protection. The server generates a preshared key per account; no manual key is required. · Device slots per account. Each slot gets its own keys, configuration and tunnel IP. Use a separate configuration on each device; reusing one configuration shares a single slot. · The server public key is generated automatically when the inbound is saved. · Remark

</details>

<a id="panel-template-45"></a>
<details>
<summary>form/protocol/wireguard.html</summary>

[web/html/form/protocol/wireguard.html](web/html/form/protocol/wireguard.html)

Keep Alive · No Kernel Tun · Peers · Allowed IPs · Client Network · The pool client tunnel addresses come out of. Its first host is this inbound's own address, so a /24 serves 253 devices. · Devices per Client · How many keypairs each account gets. Two WireGuard devices cannot share one, so a customer with a phone and a laptop needs two. · Xray reports no traffic per WireGuard peer, so a client on this inbound accrues no usage: its quota can never trip and it is never shown online. Expiry, the enable switch and deletion all work. · PreShared Key · Public Key · Secret Key · Reset

</details>

<a id="panel-template-46"></a>
<details>
<summary>form/protocol_legacy/awg.html</summary>

[web/html/form/protocol_legacy/awg.html](web/html/form/protocol_legacy/awg.html)

Host · Accept · Allow connected clients to reach each other · Also reach clients of other inbounds (both inbounds must enable this) · Alternate Endpoint(s) (a relay/CDN host:port) written into the generated client config and QR instead of this server's address. Clients dial the first that works. Leave off to use the panel host. · Assigned automatically on save · Auto-managed contiguous block. Grows automatically as clients are added. · Client to Client · Cross Inbound · DPI-obfuscation parameters. These must match on the client, which the generated config and QR embed automatically, so you rarely need to touch them. The magic headers (H1-H4) are minted by the server. · External Proxy · IP Range · Preshared Key · Reject · Server Public Key · User Limit · User Limit Strategy · When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. · Port · Optional extra symmetric protection. The server generates a preshared key per account; no manual key is required. · Device slots per account. Each slot gets its own keys, configuration and tunnel IP. Use a separate configuration on each device; reusing one configuration shares a single slot. · Number of junk packets sent before the AmneziaWG handshake. · Junk data prepended to the initial handshake packet. · Junk data prepended to the handshake response. · Server-generated header for the cookie packet. · Server-generated header for the initial handshake. · Server-generated header for the handshake response. · Server-generated header for transport packets. · Maximum junk packet size, in bytes. · Minimum junk packet size, in bytes. · The server public key is generated automatically when the inbound is saved. · Remark

</details>

<a id="panel-template-47"></a>
<details>
<summary>form/protocol_legacy/gre.html</summary>

[web/html/form/protocol_legacy/gre.html](web/html/form/protocol_legacy/gre.html)

0 = kernel default · Allow connected clients to reach each other · Allow Unencrypted · Also accept GRE wrapped in UDP (FOU), for peers behind a NAT that cannot pass protocol 47. LINUX AND OPENWRT ONLY: MikroTik, Cisco and Keenetic do not implement FOU, which is why this is separate from the IPsec switch rather than bundled with it. Peers that do not use it are unaffected. Requires the peer's public IP to be filled in on the account: a peer left blank (dynamic) is always served over plain GRE, because UDP-wrapped traffic carries nothing the server can learn a changing address from. · Also reach clients of other inbounds (both inbounds must enable this) · Assigned automatically on save · Auto-managed contiguous block. Grows automatically as clients are added. · Client to Client · Cross Inbound · FOU Port · IP Range · IPsec PSK · Keep accepting tunnels that arrive WITHOUT IPsec. Turn this off to require encryption: bare protocol-47 packets are then dropped, so any router still configured for plain GRE stops working. Leave it on while migrating existing customers over. · Leave at 0 to let the kernel pick, which is almost always right: the correct value differs per mode (1476 for plain GRE, less under FOU or IPsec) and the kernel already knows which one applies. GRE does not negotiate MTU, so set it on the router too if you override it. · Outer TTL of the encapsulated packets. · peer routers · UDP encapsulation · UDP port the FOU listener binds. Must match encap-dport on the peer. · User Limit · Wrap the tunnel in IPsec (ESP transport mode) on the panel's shared strongSwan daemon. On the router this is an IPsec peer plus a policy for protocol GRE with tunnel=no. · Peer routers allowed per account. Each uses one tunnel address. Configure each peer’s public IP on the client account. Zero reserves 16 slots; maximum 64. · Preshared key for router authentication. A key is generated automatically; replace it if you need a different key. · FOU (UDP encapsulation) · IPsec Pre-Shared Key · IPsec

</details>

<a id="panel-template-48"></a>
<details>
<summary>form/protocol_legacy/ikev2.html</summary>

[web/html/form/protocol_legacy/ikev2.html](web/html/form/protocol_legacy/ikev2.html)

Host · None · Accept · Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. · Allow connected clients to reach each other · Also reach clients of other inbounds (both inbounds must enable this) · Assigned automatically on save · Authentication Mode · Auto-managed contiguous block (10.6.x). Grows automatically as clients are added. · Certificate Source · Client to Client · Content · Cross Inbound · EAP-MSCHAPv2 (username/password) · External Proxy · Generate · Generate Self-Signed Cert · How clients authenticate. EAP-MSCHAPv2 uses each account's username/password. PSK uses one shared secret for everyone. EAP-TLS requires a client certificate per device. · IP Range · Mutual certificate (EAP-TLS) · Path · PSK (shared secret) · Reject · TLS Certificate · User Limit · User Limit Strategy · When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. · Port · Certificate · auto-detect server IP · Certificate Path · Key Path · Server Address (SAN) · Server Certificate · Server Key · shared secret for all clients · Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. · Use the panel's TLS certificate paths · All devices use the same preshared key. This inbound has one account that owns routing, traffic quota and device limits. Edit that account normally; devices do not enter separate usernames or passwords. · PSK uses one shared key for every device · Expired · Self-signed · Pre-Shared Key · Remark

</details>

<a id="panel-template-49"></a>
<details>
<summary>form/protocol_legacy/l2tp.html</summary>

[web/html/form/protocol_legacy/l2tp.html](web/html/form/protocol_legacy/l2tp.html)

Host · Accept · Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. · Allow clients to connect without IPsec encryption (raw L2TP on port 1701) · Allow connected clients to reach each other · Allow Raw (no PSK) · Also reach clients of other inbounds (both inbounds must enable this) · Client to Client · Cross Inbound · External Proxy · IP Range · IPsec PSK · Reject · User Limit · User Limit Strategy · When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. · Port · Leave blank to assign a range automatically. A new range is added when the current range is full. · Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. · IPsec · Pre-Shared Key · Remark

</details>

<a id="panel-template-50"></a>
<details>
<summary>form/protocol_legacy/mtproto.html</summary>

[web/html/form/protocol_legacy/mtproto.html](web/html/form/protocol_legacy/mtproto.html)

Host · Alternate Endpoint(s) (a relay/CDN host:port) written into every account's tg:// links instead of this server's address. An account with its own External Proxy set uses that instead of this. Leave off to use the panel host. · External Proxy · Port · An ad tag only counts if traffic goes through the Telegram middle-proxy relays, and that path is a property of the proxy process. While it is set, every account on this inbound egresses directly from this server and your outbound routing rules do not apply to any of them. Telegram derives the middle-proxy session key from the outgoing IP and port of this server, so sending that traffic through Xray would change the port and break the handshake. Clear the Ad Tag to route this inbound through Xray. · Ad Tag turns off Xray routing for this inbound · Classic Mode · The original obfuscated transport (no secret prefix). Widely supported but the easiest for DPI to fingerprint. Off means the proxy refuses the plain secret. · Secure Mode (dd) · Random-padding mode (dd secret prefix). Hides packet-length patterns from DPI. · FakeTLS Mode (ee) · FakeTLS (ee secret prefix): traffic looks like an ordinary HTTPS session to the domain below. The most censorship-resistant mode. · FakeTLS Domain · The domain the FakeTLS links impersonate, encoded into every ee secret on this inbound. Pick a real, reachable HTTPS site that is plausible and not itself blocked. Changing it invalidates the ee links already handed out. · User Limit · Max simultaneous client IPs per account, enforced by the proxy itself (the excess connection is refused). The default is 10; 0 is not unlimited, it allows 16. Devices sharing one IP behind NAT count as one. · Remark

</details>

<a id="panel-template-51"></a>
<details>
<summary>form/protocol_legacy/openconnect.html</summary>

[web/html/form/protocol_legacy/openconnect.html](web/html/form/protocol_legacy/openconnect.html)

Host · None · Accept · Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. · Allow connected clients to reach each other · Also reach clients of other inbounds (both inbounds must enable this) · Assigned automatically on save · Auto-managed contiguous block (10.4.x). Grows automatically as clients are added. · Certificate Source · Client to Client · Content · Cross Inbound · External Proxy · Generate Self-Signed Cert · IP Range · Path · Reject · TLS Certificate · User Limit · User Limit Strategy · When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. · Port · Certificate · Certificate Path · Key Path · Server Certificate · Server Key · Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. · Use the panel's TLS certificate paths · Expired · Self-signed · Remark

</details>

<a id="panel-template-52"></a>
<details>
<summary>form/protocol_legacy/openvpn.html</summary>

[web/html/form/protocol_legacy/openvpn.html](web/html/form/protocol_legacy/openvpn.html)

Host · Accept · All Devices · Allow connected clients to reach each other · Also reach clients of other inbounds (both inbounds must enable this) · Assigned automatically on save · Certificate Source · Certificates · Client Config · Client to Client · Content · Content: paste or generate PEM stored in the panel. File Paths: point OpenVPN at existing cert files already on the server — nothing is generated or written. · Cross Inbound · Custom · External Proxy · File Paths · Friendly Name · Generate Self-Signed CA · IP Range · Name shown for the imported profile in OpenVPN Connect, written into the .ovpn as `setenv FRIENDLY_NAME`. Leave blank to omit it, and the app falls back to the file name. · New Devices · Old Devices · Reject · TCP Config (.ovpn) · UDP Config (.ovpn) · User Limit · User Limit Strategy · When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. · Wrap the TLS control channel in a pre-shared key, which hides the handshake from probes. Optional: turn it off and no key is needed. Changing this on a live inbound means every client must re-import its profile. · Port · AEAD — modern · Auto-generated · Auto-generated from CA · Automatically managed address block. UDP uses 10.2.x and TCP uses the corresponding 10.3.x range. The block grows as clients are added. · CA Certificate File · CA Key · CBC — legacy · Mode · Server Certificate · Server Certificate File · Server Key · Server Key File · Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. · TLS-Crypt Key File · CA Certificate · tls-crypt Key · Remark

</details>

<a id="panel-template-53"></a>
<details>
<summary>form/protocol_legacy/pptp.html</summary>

[web/html/form/protocol_legacy/pptp.html](web/html/form/protocol_legacy/pptp.html)

Host · Accept · Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. · Allow connected clients to reach each other · Also reach clients of other inbounds (both inbounds must enable this) · Client to Client · Cross Inbound · External Proxy · IP Range · Reject · User Limit · User Limit Strategy · When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. · Port · Leave blank to assign a range automatically. A new range is added when the current range is full. · Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. · Remark

</details>

<a id="panel-template-54"></a>
<details>
<summary>form/protocol_legacy/ssh.html</summary>

[web/html/form/protocol_legacy/ssh.html](web/html/form/protocol_legacy/ssh.html)

Host · Accept · Alternate Endpoint(s) (a relay/CDN host:port) written into the generated client config instead of this server's address. Leave off to use the panel host. · External Proxy · IP Limit · IP Limit Strategy · Reject · When an account is already at its IP limit and a new client IP connects: reject the new one, or accept it and disconnect that account's oldest IP (all of its sessions). · Port · Maximum simultaneous source IPs per account: default 10, maximum 64, zero unlimited. Devices behind one NAT count as one IP. At the limit, reject the new IP or evict the oldest IP. · Remark

</details>

<a id="panel-template-55"></a>
<details>
<summary>form/protocol_legacy/sstp.html</summary>

[web/html/form/protocol_legacy/sstp.html](web/html/form/protocol_legacy/sstp.html)

Host · None · Accept · Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. · Allow connected clients to reach each other · Also reach clients of other inbounds (both inbounds must enable this) · Assigned automatically on save · Auto-managed contiguous block (10.5.x). Grows automatically as clients are added. · Certificate Source · Client to Client · Content · Cross Inbound · External Proxy · Generate Self-Signed Cert · IP Range · Path · Reject · TLS Certificate · User Limit · User Limit Strategy · When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. · Port · Certificate · Certificate Path · Key Path · Server Certificate · Server Key · Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. · Use the panel's TLS certificate paths · Expired · Self-signed · Remark

</details>

<a id="panel-template-56"></a>
<details>
<summary>form/protocol_legacy/vless.html</summary>

[web/html/form/protocol_legacy/vless.html](web/html/form/protocol_legacy/vless.html)

Encryption · None · Number of Clients · Clear · Flow · Get New keys · ML-KEM-768 (Post-Quantum) · Rand · Reset · VLESS over TLS or REALITY on a TCP transport wants xtls-rprx-vision. Leave it on None for any other transport. · X25519 (not Post-Quantum) · Client · Client Settings · Protocol settings that apply to every account served on this inbound. · Email · Fallbacks · Vision Seed · Authentication · Path

</details>

<a id="panel-template-57"></a>
<details>
<summary>form/protocol_legacy/wgc.html</summary>

[web/html/form/protocol_legacy/wgc.html](web/html/form/protocol_legacy/wgc.html)

Host · Accept · Allow connected clients to reach each other · Also reach clients of other inbounds (both inbounds must enable this) · Alternate Endpoint(s) (a relay/CDN host:port) written into the generated client config and QR instead of this server's address. Clients dial the first that works. Leave off to use the panel host. · Assigned automatically on save · Auto-managed contiguous block (10.7.x). Grows automatically as clients are added. · Client to Client · Cross Inbound · External Proxy · IP Range · Preshared Key · Reject · Server Public Key · User Limit · User Limit Strategy · When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. · Port · Optional extra symmetric protection. The server generates a preshared key per account; no manual key is required. · Device slots per account. Each slot gets its own keys, configuration and tunnel IP. Use a separate configuration on each device; reusing one configuration shares a single slot. · The server public key is generated automatically when the inbound is saved. · Remark

</details>

<a id="panel-template-58"></a>
<details>
<summary>form/reality_settings.html</summary>

[web/html/form/reality_settings.html](web/html/form/reality_settings.html)

Clear · Private Key · Public Key · Get New Cert · Get New Seed · Max Client Ver · Max Time Diff (ms) · Min Client Ver · mldsa65 Verify · Short IDs · Show · Target · Reset

</details>

<a id="panel-template-59"></a>
<details>
<summary>form/sniffing.html</summary>

[web/html/form/sniffing.html](web/html/form/sniffing.html)

Enabled · It is recommended to keep the default · Domains Excluded · IPs Excluded · Metadata Only · Route Only

</details>

<a id="panel-template-60"></a>
<details>
<summary>form/stream/external_proxy.html</summary>

[web/html/form/stream/external_proxy.html](web/html/form/stream/external_proxy.html)

Host · None · External Proxy · Port · Same · Force TLS · Remark

</details>

<a id="panel-template-61"></a>
<details>
<summary>form/stream/stream_finalmask.html</summary>

[web/html/form/stream/stream_finalmask.html](web/html/form/stream/stream_finalmask.html)

Clients · Rand · Client · Array · binary data · Brutal download rate · Brutal upload rate · Congestion · Custom Table · Custom Tables · Debug · Delay · Delay (ms) · Disable Path MTU Dis · Force Brutal · Fragment · Header Custom · Header DNS · Header DTLS 1.2 · Header SRTP · Header uTP · Header WeChat Video · Header WireGuard · Hop Interval (s) · Hop Ports · Init Conn Window · Init Stream Window · Keep Alive Period (s) · Length · Max Conn Window · Max Idle Timeout (s) · Max Incoming Streams · Max Split · Max Stream Window · mKCP Original · Noise · Obfuscation password · Packet · Packets · Padding Max · Padding Min · QUIC Params · Rand Range · Servers · String · TCP Masks · UDP Hop · UDP Masks · 0 = default · Domains · Domain · Server · Type · Password · Reset

</details>

<a id="panel-template-62"></a>
<details>
<summary>form/stream/stream_grpc.html</summary>

[web/html/form/stream/stream_grpc.html](web/html/form/stream/stream_grpc.html)

Authority · Multi Mode · Service name

</details>

<a id="panel-template-63"></a>
<details>
<summary>form/stream/stream_httpupgrade.html</summary>

[web/html/form/stream/stream_httpupgrade.html](web/html/form/stream/stream_httpupgrade.html)

Host · Name · Value · Request Header · Path

</details>

<a id="panel-template-64"></a>
<details>
<summary>form/stream/stream_hysteria.html</summary>

[web/html/form/stream/stream_hysteria.html](web/html/form/stream/stream_hysteria.html)

Directory · Fixed String · Optional Salamander password. Leave empty to disable obfuscation. · Allow insecure TLS · Masquerade · Response Body · Reverse Proxy · Rewrite host · Static Files · HTTP status code · Type · UDP idle timeout (seconds) · Upstream URL · Name · Value · Request Header · Password

</details>

<a id="panel-template-65"></a>
<details>
<summary>form/stream/stream_kcp.html</summary>

[web/html/form/stream/stream_kcp.html](web/html/form/stream/stream_kcp.html)

CWND Multiplier · Downlink (MB/s) · Max Sending Window · Uplink (MB/s)

</details>

<a id="panel-template-66"></a>
<details>
<summary>form/stream/stream_settings.html</summary>

[web/html/form/stream/stream_settings.html](web/html/form/stream/stream_settings.html)

This transport is unsupported by the selected protocol. Choose a compatible transport to change the running configuration. · Transmission

</details>

<a id="panel-template-67"></a>
<details>
<summary>form/stream/stream_sockopt.html</summary>

[web/html/form/stream/stream_sockopt.html](web/html/form/stream/stream_sockopt.html)

Interface Name · TCP keepalive idle (seconds) · TCP keepalive interval (seconds) · TCP unacknowledged data timeout (milliseconds) · Dialer Proxy · Off · Penetrate · Redirect · Route Mark · TCP Congestion · TCP Max Seg · V6 Only · Domain Strategy

</details>

<a id="panel-template-68"></a>
<details>
<summary>form/stream/stream_tcp.html</summary>

[web/html/form/stream/stream_tcp.html](web/html/form/stream/stream_tcp.html)

Obfuscation · Name · Request · Response · Value · Method · Path · Request Header · Response Header · Status · Status Desc · Version

</details>

<a id="panel-template-69"></a>
<details>
<summary>form/stream/stream_ws.html</summary>

[web/html/form/stream/stream_ws.html](web/html/form/stream/stream_ws.html)

Host · Name · Value · Request Header · Heartbeat Period · Path

</details>

<a id="panel-template-70"></a>
<details>
<summary>form/stream/stream_xhttp.html</summary>

[web/html/form/stream/stream_xhttp.html](web/html/form/stream/stream_xhttp.html)

Host · Name · Value · Request Header · Download Settings · Optional stream settings, as JSON, for pulling the downlink over a separate transport. Leave empty to carry both directions over this one. · Invalid JSON, so the inbound cannot be saved: · stream-one mode does not allow Download Settings. Clear it or pick another mode. · A header named host is not allowed here. Use the Host field above. · No gRPC Header · Padding cannot be half off. Give both ends of the range a value above 0, or leave it empty. · Min Post Interval (ms) · Max Header Size (Byte) · This cannot be negative. Use 0 to let the core decide. · This placement works only in packet-up mode, and the mode has changed. Clear it to save. · Only body, header and cookie are supported here. · GET works only in packet-up mode. Pick another method or switch the mode. · XMUX · Max Conn Reuses · Max Connections and Max Concurrency are alternative strategies. Set one and leave the other at 0. · Keep-Alive Period (sec) · Max Requests/Conn · Max Conn Age (sec) · Max Concurrency · Max Connections · body · Default (body) · Default (POST) · Default (path) · Default (queryInHeader) · Default (repeat-x) · GET (packet-up only) · Max Buffered Upload · Max Upload Size (Byte) · Mode · No SSE Header · Padding Bytes · Padding Header · Padding Key · Padding Method · Padding Obfs Mode · Padding Placement · Sequence Key · Sequence Placement · Session Key · Session Placement · Stream-Up Server · Uplink Chunk Size · Uplink Data Key · Uplink Data Placement · Uplink HTTP Method · 0 (unlimited) · x_data · x_session · invalid negative value of maxHeaderBytes · Path · Reset

</details>

<a id="panel-template-71"></a>
<details>
<summary>form/tls_settings.html</summary>

[web/html/form/tls_settings.html](web/html/form/tls_settings.html)

Digital Certificate · None · Clear · File Content · File Path · Private Key · Public Key · Set Cert from Panel · Certificate · Auto · Build Chain · Cipher Suites · Disable System Root · ECH force query · Get New ECH Cert · Min/Max Version · One Time Loading · Reject Unknown SNI · Server Name Indication · Session Resumption · Usage Option · Expired · Self-signed · Security

</details>

<a id="panel-template-72"></a>
<details>
<summary>groups.html</summary>

[web/html/groups.html](web/html/groups.html)

Delete · Disabled · Edit · Inbounds · Add group · Changes to a group apply to all its users. New inbounds must be added to a group before use. · Users · No groups available. Add inbounds to a group first. · Groups · Name · Something went wrong

</details>

<a id="panel-template-73"></a>
<details>
<summary>inbounds.html</summary>

[web/html/inbounds.html](web/html/inbounds.html)

Cancel · Clients · Close · Confirm · Copied · Copy · Create · Delete · Ended · Depleting · Disabled · Edit · More Information · Loading... · Inbounds · No data. · None · Online · Expired · Add Inbound · all time · All Time Total Usage · Auto-refresh · Interval · Clear · Clone · All settings of this inbound, except Port, Listening IP, and Clients, will be applied to the clone. · Delete Inbound · Are you sure you want to delete inbound? · Enabled · Endpoint · Duration · Export All URLs · Export Inbound · General Actions · Healthy · Import · Import an Inbound · Inbound · Total Inbounds · Inbound's Data · Modify Inbound · No limit · Menu · Traffic Reset · Reset All Inbounds Traffic · Are you sure you want to reset the traffic of all inbounds? · Reset Traffic · Are you sure you want to reset traffic? · inbound(s) selected · This protocol needs the VPN backend to be set up first. Open Core Settings and run Initialize Setup, then create the inbound again. · This protocol's core is not installed on this server, either never set up or uninstalled since. Open Core Settings and install it, then create the inbound again. An existing inbound of this protocol can still be turned off or deleted. · Open Core Settings · VPN backend not set up · Total Sent/Received · Total Usage · Traffic · GRE is IP protocol 47 and has no ports · Old inbound modify UI · OpenVPN client config (.ovpn) · Use the legacy inbound add/edit dialog for all administrators. Changing this preference reloads the page. · Invalid port (must be 1-65535) · Invalid TCP port (must be 1-65535) · Invalid UDP port (must be 1-65535) · OpenVPN certificate is required — generate a certificate before saving · OpenVPN requires at least one of TCP/UDP enabled · Available · Unlimited · Subscription · Down · First · Up · QR Code · Remained · Reset · Search · Don't show this again · This connection is not secure. Please avoid entering sensitive information until TLS is activated for data protection. · Security Alert · Update

</details>

<a id="panel-template-74"></a>
<details>
<summary>index.html</summary>

[web/html/index.html](web/html/index.html)

All · Cancel · Clients · Close · Confirm · Disabled · Edit · Loading... · Overview · Manage · Online · Check all · Cores · Error · Idle (no inbounds) · Not installed · Running · Stopped · Uncheck all · Info · Total Users · Backup · Date · Choose the parts of the backup filename. The preview shows the final name. · Domain · Panel name · File name · Time · Backup File Name · Database Backup & Restore · Check for Update · Config · Connection Stats · CPU · Actions · Add · Alias · a-z 0-9 _ - · Delete · Delete this custom geo source? · Update now · Routing (ext:…) · Last updated · Add custom geo · Edit custom geo · Save · In routing rules use the value column as ext:file.dat:tag (replace tag). · Custom GeoSite / GeoIP · Type · URL · Alias may only contain lowercase letters, digits, - and _ · URL must start with http:// or https:// · Installation is in progress, please do not refresh this page · Download · Established TCP · Back Up · Download the panel backup as a .zip file. · Update automatically · Refresh these files once a day. Left off they keep working, but the categories your routing rules name slowly stop matching what you expect. · These databases back the routing rules. Refresh them here for the latest data. Anything not installed is downloaded automatically the first time a rule needs it. · Installed · Restarting Xray · Up to date · The update did not finish · Starting · Do you really want to update the geofile? · This will update the #filename# file. · Geofiles · Update all · This will update all geofiles. · Restore · Select a .zip panel backup to restore. · The database has been successfully imported. · This replaces the current data with the uploaded 3x-ui backup. This panel's address and certificate stay the same, but its accounts and inbounds are replaced, and you will sign in with the imported panel's username and password. Continue? · Bring inbounds, clients and traffic from a 3x-ui backup database. This panel's port, path and certificate are kept; you sign in with the imported panel's login. · Import from 3x-ui · IP Addresses · Live Log · Logs · Manual Update · Install a build you supply yourself instead of the one the panel found. Either way you see both versions and confirm before anything is replaced. · RAM · Uptime · Overall Speed · Panel Location · Error getting location info · Panel Uptime · Received · Restart · Sent · Server Uptime · Stop · Storage · Swap · System Status · Toggle visibility of the IP · UDP sockets · New version available: · Cancel Update · Cancelling... · Checking the binary · A copy of the database from · The panel restarted and is now running · Updated from · Update complete · Going back to an older build can cause problems: settings and the database may already have been migrated by the newer one, and an older panel does not know how to read them. A backup of the database is taken before the swap. · To continue, type the version you are installing: · Replace %FROM% with the older %TO%? · Downgrade anyway · This is a downgrade · Downloading · Update from file · Pick a binary on this computer. Your browser uploads it to the panel. · Update from URL · Give an address and the panel downloads it itself, from the server. Use this when the server can reach the file but you cannot upload it. · The panel downloads this itself, so the address has to be reachable from the server. Give the direct link to the vpn-ui binary, not to a page about it. · Installing · Replaces the running binary and restarts the panel. · Update available · This release ships no notes. · Update Now · Release notes · Restarting · This binary is the same version the panel is already running. · Uploaded, waiting for confirmation · Updating. The panel is restarting, so reload this page in a moment. · This binary's version could not be compared with the running one. · Uploading · Upload · container · No · Yes · Virtualized · VPN Services · This panel ships a pinned, patched Xray core bundled into the binary. Changing or updating the core version is not allowed. · Xray Core Locked · An error occurred while running Xray · Xray · Unknown · Version · Choose carefully, as older versions may not be compatible with current configurations. · Do you really want to change the Xray version? · This will change the Xray version to #version#. · Blocked · Close and don't show again · CPU History · Sampling interval: {{ .Seconds }} seconds; {{ .Points }} data points. · Debug · Direct · This distribution is outside the recommended deployment targets. Host packages or kernel modules required by some protocols may be unavailable. · Filter: · Kernel · Notice · Proxy · Target distributions · Unsupported distribution · Warning · Available · Traffic Balance · Unlimited · Used · Access Log · Don't show this again · This connection is not secure. Please avoid entering sensitive information until TLS is activated for data protection. · Security Alert

</details>

<a id="panel-template-75"></a>
<details>
<summary>login.html</summary>

[web/html/login.html](web/html/login.html)

Log In · Panel Settings · Hello · Hide password · Show password · Welcome · Enter the code from your authenticator app to finish signing in. · Language · Password · Code · Username

</details>

<a id="panel-template-76"></a>
<details>
<summary>modals/account_info_modal.html</summary>

[web/html/modals/account_info_modal.html](web/html/modals/account_info_modal.html)

Copy · Disabled · Download · Enabled · More Information · Inbounds · Online · Changed by · Frozen · Account Info · Attributed inbound usage · Automatic renewal · Older events · No recorded events. Changes before tracking began are unavailable. · Account updated · IP Limit · Last renewal · Download / upload rate (~10 seconds) · No inbounds · Nothing to hand over for this protocol. · Quota · Client renewed. · GRE is not covered by the subscription. · days · Expires · inbounds · Never · Unlimited · Telegram chat ID · Usage with unknown inbound · This usage is already included in the account total. Its inbound is unknown; add it only once to the attributed inbound usage. · Created · Export PDF · Export TXT · Protocol · Logs · Remote ID · Expired · Subscription · Address · Password · Transmission · Username

</details>

<a id="panel-template-77"></a>
<details>
<summary>modals/admin_modal.html</summary>

[web/html/modals/admin_modal.html](web/html/modals/admin_modal.html)

Close · Disabled · Enabled · Client activity · Access Core Settings · Access Inbounds · Access Overview · Access Panel Settings · Access Xray Settings · Bulk Operation · Create Client · Create Inbound · Custom permissions · Delete Client · Delete Inbound · Edit Client · Edit Inbound · Allow freezing client accounts · Keep an active panel owner or promote another super administrator first. · Manage nodes and locations · Manage Overview · Manage Resellers · Nickname · The panel owner retains administrator and role management without super-admin permissions. · Password · Leave blank to keep the current password · Permissions · Permissions are inherited from this role and update when the role changes. · Role name · Select all · Super Admin · All permission boxes are active. Ownership-protected operations remain owner-only. · Username · View groups · Select the groups this administrator can access. Inbound access follows these groups automatically. Permissions separately control which operations are allowed. · Create groups · Delete groups · Edit groups · No groups available. Add inbounds to a group first. · Groups · Sure

</details>

<a id="panel-template-78"></a>
<details>
<summary>modals/awg_config_modal.html</summary>

[web/html/modals/awg_config_modal.html](web/html/modals/awg_config_modal.html)

Copied · Copy · Download · AmneziaWG Config · No AmneziaWG configuration is available for this account yet.

</details>

<a id="panel-template-79"></a>
<details>
<summary>modals/client_bulk_modal.html</summary>

[web/html/modals/client_bulk_modal.html](web/html/modals/client_bulk_modal.html)

Clients · Close · Comment · Number of Clients · Start After First Use · Duration · First · Last · Method · Postfix · Prefix · Added to every account in the batch. · The server mints each account its own credentials. Change them one at a time from the client list. · Pick at least one inbound on the Inbounds tab. · The clock begins when they first connect, not when you save. · Inbounds · taken · of these names already belong to an account. An email has to be unique across every inbound, so the server would refuse the whole batch. · This batch would create nothing. Check the count, or the first and last numbers. · more · Quota · The eight x characters stand for the random name each account is given when it is created. · Traffic resets on this cycle. 0 turns it off. · Renew every · A client cannot be on two l2tp, pptp or ikev2 inbounds at once. Those protocols share one daemon that does not report which inbound a login belongs to, so the client would always be served by the one with the lower id. · Select all · days · Expires · Never · Unlimited · Identity · Preview · Telegram chat ID · Not linked · Use a duration · Pick a date · 0 = never expires · 0 = unlimited (unit: GB) · Changes to a group apply to all its users. New inbounds must be added to a group before use. · No groups available. Add inbounds to a group first. · Groups · Total Flow · Prefix+Num+Postfix · Random · Random+Prefix · Random+Prefix+Num · Random+Prefix+Num+Postfix · Days per GB · Sure

</details>

<a id="panel-template-80"></a>
<details>
<summary>modals/client_membership_modal.html</summary>

[web/html/modals/client_membership_modal.html](web/html/modals/client_membership_modal.html)

Cancel · Close · Comment · Download after threshold · Fair use requires an unlimited data package, a positive threshold, and download and upload rates. · Show fair use on the subscription page · Use the normal speed limits until this cycle reaches the threshold. After that, the lower active limit applies in each direction. · Traffic threshold · Fair use · Unlimited data · Upload after threshold · Record connection activity · Record this client's source IPs and visible destination domains when using the local Xray core. · Start After First Use · Duration · Add Client · This account has already expired. Enter a new number of days to give it a fresh deadline; leaving the box alone keeps the old one. · Auth · Automatic renewal · After saving, the subscription renews automatically when its quota or validity runs out. · Automatic renewal limit · 0 allows unlimited automatic renewals · Leave a field blank to use the current package quota or duration. Enter 0 for no limit. · Renewals remaining · Reset the successful renewal counter · Renewals used · Changing one of these logs the account out of every inbound that uses it, until the subscriber updates their config. · Credentials · One set per account, shared by every inbound serving it. A field is only used by the protocols listed beside it. · The clock begins when they first connect, not when you save. · Edit Client · Off suspends the account on every inbound at once. · Inbounds · Device limit · The device limit can only go lower than the inbound sets. A larger number is capped at the inbound value, because the addresses for each account are laid out in a block of that size. · Simultaneous devices for this account. Empty follows the inbound. · Download limit · Inherits the inbound · IP limit · Concurrent source addresses. 0 follows the inbound. · 0 = unlimited, which on a throttled inbound exempts this account. Leave empty to follow the inbound. Where an account is on several inbounds, the most restrictive limit applies. Speed units: KB/s and MB/s are bytes per second (1024-based); Mbps is megabits per second. · Limits apply only to supported selected protocols. IP limits count simultaneous source addresses, not physical devices behind the same NAT. · Upload limit · Every box here is empty by default, which means this account follows whatever its inbounds set. Fill one in to override the inbound for this account alone. · Naive username · No inbounds · The account keeps its credentials, quota and usage history, but nothing serves it: it cannot connect until an inbound is ticked. · Regenerate · Package duration (days) · Traffic resets on this cycle. 0 turns it off. · Renew every · A client cannot be on two l2tp, pptp or ikev2 inbounds at once. Those protocols share one daemon that does not report which inbound a login belongs to, so the client would always be served by the one with the lower id. · Secret · Select all · A 2022-blake3 inbound holds its own key, minted per membership, and does not use the password above. Open its config or QR to give the customer the right one. · The password is base64 of the key length a shadowsocks-2022 inbound requires. Every other protocol accepts it as an ordinary string. · days · Expired · Expires · inbounds · Left · Months · Never · New client · Fills in as you type. · Unlimited · Used · Years · Identity · Limits · Connected · Telegram Connection · Connection link copied · Copy Connection Link · Select and copy the connection link from the field · Disconnect Telegram · Not Connected · Generate New Link · Telegram chat ID · Link expires · Not linked · Refresh Telegram status · not used by any selected inbound · Use a duration · Pick a date · UUID · VPN username · 0 = never expires · 0 = unlimited (unit: GB) · Changes to a group apply to all its users. New inbounds must be added to a group before use. · No groups available. Add inbounds to a group first. · Groups · Email · Enabled · Reset Traffic · Are you sure you want to reset traffic? · Total Flow · Days per GB · Ad Tag · Setting a tag for this ONE account puts the WHOLE inbound on Telegram middle-proxy relays. Every other account on it egresses directly from this server too, and your Xray routing rules stop applying to any of them. Untag every account here to get that routing back. · Promote a sponsored channel with a tag from @MTProxybot. Read the warning before enabling: it turns Xray routing off for every account on this inbound. · 32 hex characters from @MTProxybot · Password · Save · Subscription ID · Sure

</details>

<a id="panel-template-81"></a>
<details>
<summary>modals/dns_presets_modal.html</summary>

[web/html/modals/dns_presets_modal.html](web/html/modals/dns_presets_modal.html)

Install · Family

</details>

<a id="panel-template-82"></a>
<details>
<summary>modals/gre_config_modal.html</summary>

[web/html/modals/gre_config_modal.html](web/html/modals/gre_config_modal.html)

Copied · Disabled · Router public IPv4 · Enter this customer router’s public IPv4 address. Leave blank for a dynamic address. Save to regenerate the configs. · Download .txt · Gateway (their default route) · its Outbound form, box by box · Linux setup (click to copy) · MikroTik RouterOS setup (click to copy) · Server address (their "remote") · Their tunnel address · No GRE peer slots exist yet. Edit the client account, enter the router’s public IP or leave it blank for a dynamic address, then save. · Use this inbound as an outbound · a /32 out of this account’s block, not a /30 pair · FOU Encapsulation · FOU Port · GRE Setup · IKE Version · IPsec Local ID · IPsec optional: both encrypted and bare GRE are accepted. · IPsec Pre-Shared Key · IPsec Remote ID · IPsec required: bare GRE from this customer will be dropped. · leave blank · leave blank, both sides derive the same value · leave blank on a single-homed host · Local Address · outer TTL is per-side and does not have to match · Peer Tunnel Address · Server Address · the identity THIS panel presents · The remote server’s public address belongs in this account’s Peer IP field. Leave both addresses blank only for dynamic raw GRE; FOU requires a pinned peer. · this inbound accepts any identity from the peer · this inbound accepts either, so on or off both work · this inbound expects bare GRE · this inbound is not using FOU for this peer · this inbound requires IKEv2 · this inbound’s effective MTU · this panel, as the far side reaches it · this peer slot is pinned and wrapped in UDP · Tunnel Address · Unencrypted: this tunnel carries cleartext. · Save

</details>

<a id="panel-template-83"></a>
<details>
<summary>modals/inbound_info_modal.html</summary>

[web/html/modals/inbound_info_modal.html](web/html/modals/inbound_info_modal.html)

Comment · Copied · Copy · Ended · Disabled · Domain Name · Download · Enabled · Encryption · Host · Last Online · None · Day(s) · Frozen · External Proxy · Flow · IP Limit · IP Log · Clear The Log · Address · Client · Created · Destination Port · Details · Email · Duration · Network · Port · Target Address · Total Flow · Updated · Config · URL · Json Link · Keep Alive · Mode · No Kernel Tun · Subscription Link · Subscription URL · Telegram ChatID · Error loading IPs · Link · Authentication · Allowed IPs · PreShared Key · Public Key · Secret Key · Password · Path · Protocol · Remained · Security · Status · Transmission · Usage · Username

</details>

<a id="panel-template-84"></a>
<details>
<summary>modals/inbound_modal.html</summary>

[web/html/modals/inbound_modal.html](web/html/modals/inbound_modal.html)

Cancel · Close · Duration · Access limits · the CA, server certificate and server key paths are all required · a CA certificate and a server certificate are required · enable TCP, UDP or both · External Proxy · Identity · Listener · Network · Policy · the port must be 1 to 65535 · PSK mode needs a pre-shared key · Quota · Security · this protocol will not start without a server certificate and key · Settings · Sniffing · the TCP port must be 1 to 65535 · TLS-Crypt is on, so its key is required · TLS-Crypt is on, so its key path is required · Transport · the UDP port must be 1 to 65535 · this XHTTP combination is one the core refuses outright · Nothing is blocking this. · At least one cipher must be selected · Clash and mihomo clients will not receive this inbound · Generate anyway · Port must be a whole number between 1 and 65535 · Self-signed certificate — IKEv2 client caveat · Self-signed certificate — Windows SSTP caveat · The built-in Windows SSTP client rejects self-signed certificates unless you import the CA into the machine's Trusted Root Certification Authorities store AND set NoCertRevocationCheck=1 in the registry. There is no 'ignore certificate' option in the native Windows client. For real users, prefer a CA-signed certificate bound to a hostname. Generate a self-signed certificate anyway? · The native Windows/iOS/Android IKEv2 clients reject self-signed certificates unless you import the generated CA into the device's trusted roots. Prefer a CA-signed cert bound to a hostname for real users. Generate a self-signed CA + server cert anyway? · Sure

</details>

<a id="panel-template-85"></a>
<details>
<summary>modals/membership_info_modal.html</summary>

[web/html/modals/membership_info_modal.html](web/html/modals/membership_info_modal.html)

Copy · Disabled · Download · Enabled · More Information · Offline · Attributed inbound usage · Nothing to hand over for this protocol. · Expires · Usage with unknown inbound · This usage is already included in the account total. Its inbound is unknown; add it only once to the attributed inbound usage. · Export PDF · Export TXT · Protocol · Remote ID · Address · Password · Transmission · Username

</details>

<a id="panel-template-86"></a>
<details>
<summary>modals/nord_modal.html</summary>

[web/html/modals/nord_modal.html](web/html/modals/nord_modal.html)

Disabled · Enabled · Log In · Log Out · No servers found for the selected country · NordVPN outbound added · NordVPN outbound updated · Access Token · Add Outbound · All Cities · City · Country · Load · Outbound Status · Private Key · Server · Settings · Reset · Save

</details>

<a id="panel-template-87"></a>
<details>
<summary>modals/prompt_modal.html</summary>

[web/html/modals/prompt_modal.html](web/html/modals/prompt_modal.html)

Cancel · Sure

</details>

<a id="panel-template-88"></a>
<details>
<summary>modals/qrcode_modal.html</summary>

[web/html/modals/qrcode_modal.html](web/html/modals/qrcode_modal.html)

Copied · Subscription · Use IPv4 for host

</details>

<a id="panel-template-89"></a>
<details>
<summary>modals/representative_role_modal.html</summary>

[web/html/modals/representative_role_modal.html](web/html/modals/representative_role_modal.html)

Allow all groups · Allowed groups · Representative role · All users · Create · Delete · Disable read access when the quota is exhausted · Disconnect users when the reseller is disabled · Disconnect users when the reseller quota is exhausted · Maximum traffic quota per user (GB) · Maximum users · Minimum traffic quota per user (GB) · Name · Own users · Read · Reset usage · Revoke subscription · Edit · User management permissions

</details>

<a id="panel-template-90"></a>
<details>
<summary>modals/reseller_modal.html</summary>

[web/html/modals/reseller_modal.html](web/html/modals/reseller_modal.html)

Close · Edit · The representative must set up their own authenticator before using the panel. Removing this requirement keeps any existing two-factor authentication enabled. · Require two-factor authentication · Client activity · Allow freezing client accounts · No groups available. Add inbounds to a group first. · Select the representative's groups. Changes to a group's inbounds apply automatically. The representative role limits which groups can be assigned. · Groups · Minimum Top-Up (GB) · Access Overview · The overview page describes the host machine: kernel, CPU, disk, public IP, panel updates. None of it is theirs to act on, so resellers do not get it by default. Turn this on to let this reseller open the overview page and show it in their sidebar. · Manage Overview · Whether the overview is theirs to read only, or may also act. Needs Allow Overview, which is the page these controls live on. Note that every one of them (renaming the panel, the Xray buttons, the geo files) also needs a permission the reseller role does not carry, so on its own this switch reveals nothing a reseller can currently use. It is here so the grant already exists the day one of those actions becomes theirs. · Enabled · Nickname · Password · Leave blank to keep the current password · Add GB to this reseller's balance. The amount goes straight to what they have available to sell. · Representative role · Select all · Traffic Balance · The balance in GB this reseller creates accounts out of. Creating a 10 GB account spends 10 GB of it. Deleting an account, or deducting its traffic, credits back only the part the customer never used. · Unlimited · Skips the balance check. Spending is still counted, so turning a limit on later accounts for what they have already sold. · Username · Add role · No roles yet. Add a role first. · Select a role · Something went wrong · Sure

</details>

<a id="panel-template-91"></a>
<details>
<summary>modals/ssh_config_modal.html</summary>

[web/html/modals/ssh_config_modal.html](web/html/modals/ssh_config_modal.html)

Copied · Copy · Download · Connection details · No SSH configuration is available for this account yet. · Share link (scan or import) · sing-box outbound · SSH Config

</details>

<a id="panel-template-92"></a>
<details>
<summary>modals/text_modal.html</summary>

[web/html/modals/text_modal.html](web/html/modals/text_modal.html)

Copied · Copy

</details>

<a id="panel-template-93"></a>
<details>
<summary>modals/two_factor_modal.html</summary>

[web/html/modals/two_factor_modal.html](web/html/modals/two_factor_modal.html)

Cancel · Confirm · Copied · Current Password · 1. Scan this QR code in the app for authentication or copy the token near the QR code and paste it into the app · 2. Enter the code from the app · To set up two-factor authentication, perform a few steps:

</details>

<a id="panel-template-94"></a>
<details>
<summary>modals/warp_modal.html</summary>

[web/html/modals/warp_modal.html](web/html/modals/warp_modal.html)

Create · Delete · Disabled · Enabled · More Information · Quota · Private Key · Account Type · Device Enabled · Device ID · Device Model · Device Name · Key · License Key · Role · WARP+ Data · WARP/WARP+ License Key · Access Token · Account Information · Add Outbound · Outbound Status · Settings · Reset · Update · Usage

</details>

<a id="panel-template-95"></a>
<details>
<summary>modals/warp_socks_modal.html</summary>

[web/html/modals/warp_socks_modal.html](web/html/modals/warp_socks_modal.html)

Close · Choose how to route through Cloudflare WARP: · WARP Socks (Official WARP-CLI) · Add SOCKS Outbound · SOCKS outbound added. Xray now routes through the local WARP proxy. · Installs the official Cloudflare warp-cli on the server and runs it in SOCKS5 proxy mode on the chosen port. Then add the outbound to route Xray through 127.0.0.1:&lt;port&gt;. · Install & Connect · SOCKS5 Port · Reinstall · Uninstall · WARP WireGuard · Successfully

</details>

<a id="panel-template-96"></a>
<details>
<summary>modals/wgc_config_modal.html</summary>

[web/html/modals/wgc_config_modal.html](web/html/modals/wgc_config_modal.html)

Copied · Copy · Download · No WireGuard configuration is available for this account yet. · WireGuard Config

</details>

<a id="panel-template-97"></a>
<details>
<summary>modals/xray_balancer_modal.html</summary>

[web/html/modals/xray_balancer_modal.html](web/html/modals/xray_balancer_modal.html)

Close · Fallback · Least Load · Least Ping · Random · Round Robin · Selectors · Strategy · Failover · Backup outbounds · Uses the primary while it is healthy and selects the lowest-latency healthy backup if it fails. · Primary outbound · Gateway failover · Normal probes per round · Emergency outbounds · Emergency probes per round · Emergency probe interval · Normal probe interval · Latency limit (ms) · Master outbound · Minutes · Seconds · Ordered backup outbounds · Tag · Unique Tag · Sure

</details>

<a id="panel-template-98"></a>
<details>
<summary>modals/xray_dns_modal.html</summary>

[web/html/modals/xray_dns_modal.html](web/html/modals/xray_dns_modal.html)

Close · Confirm · Port · Final Query · Skip Fallback · Disable cache · Domains · Expect IPs · Query Strategy · Unexpect IPs · Address

</details>

<a id="panel-template-99"></a>
<details>
<summary>modals/xray_fakedns_modal.html</summary>

[web/html/modals/xray_fakedns_modal.html](web/html/modals/xray_fakedns_modal.html)

Close · Confirm · IP Pool Subnet · Pool Size

</details>

<a id="panel-template-100"></a>
<details>
<summary>modals/xray_outbound_modal.html</summary>

[web/html/modals/xray_outbound_modal.html](web/html/modals/xray_outbound_modal.html)

Close · IPsec Pre-Shared Key · Link imported successfully... · Wrong Link! · XHTTP Object must be a JSON object · Reconnecting · Connected · Auth Group · Authentication Mode · PPP Authentication · Set all four headers or none: they replace the four packet types together, so a partial set breaks half of them. · CA Certificate · CA Certificate Path · Client Certificate · Client Certificate Path · Down · Endpoint · Extra Directives · Directives appended verbatim. Never paste an inline key, tls-auth or tls-crypt block here: this field is not treated as a secret, so it is readable by anyone who can list the outbounds. Use the fields above. · FOU Encapsulation · FOU Port · IKE Version · Imported into the form. Nothing is saved until you confirm. · That file is empty. · Keys the tunnel form has no field for, left out: · Not in the file, so the stored value is kept: · Not a WireGuard configuration: expected a section or a key = value pair on line · Not a WireGuard configuration: it carries neither an [Interface] PrivateKey nor a [Peer] PublicKey. · That file could not be read. · Skip Certificate Check · IPsec · IPsec Local ID · The key is the switch: leave it blank for a plain tunnel with no IPsec. · IPsec Remote ID · Leave blank to keep the stored secret · Keepalive (seconds) · Client Key · Client Key Path · Client Key Password · Local Address · Local ID · MPPE Encryption · PPTP without MPPE is a cleartext tunnel. It is also the only setting in which PAP or CHAP work, because the MPPE keys come from the MS-CHAP exchange. · This build has no driver for it. · Disable DTLS (TLS only) · Client Protocol · Password · Peer Tunnel Address · Peer Public Key · Port · Preshared Key · Private Key · OpenVPN Profile (.ovpn) · Transport · HTTP Proxy · Pre-Shared Key · Require Server Certificate EKU · Remote Traffic Selector · Server Address · Server Certificate Pin · Expected Server ID · SOCKS5 Proxy · Dial the VPN server through this proxy. Only the outer connection is proxied; the exit address stays the VPN's. A UDP profile needs the proxy to allow UDP ASSOCIATE - if it does not, use the provider's TCP profile. · Proxy Password · Proxy Port · Proxy Username · tls-auth Key · tls-crypt Key · Certificates From Files · TOTP Secret · Tunnel Address · Up · Username · Will be removed when you save · Sure

</details>

<a id="panel-template-101"></a>
<details>
<summary>modals/xray_reverse_modal.html</summary>

[web/html/modals/xray_reverse_modal.html](web/html/modals/xray_reverse_modal.html)

Close · Bridge · Domain · Interconnection · Portal · Tag · Type · Inbound · Outbound · Sure

</details>

<a id="panel-template-102"></a>
<details>
<summary>modals/xray_rule_modal.html</summary>

[web/html/modals/xray_rule_modal.html](web/html/modals/xray_rule_modal.html)

Close · user · Network · Port · Name · Value · Attributes · Balancer Tag · e.g. email address · Inbound tags · Outbound Tag · Source IPs · Source Port · VLESS Route · It is not possible to use balancerTag and outboundTag at the same time. If used at the same time, only outboundTag will work. · Domain · Comma-separated items · Protocol · Sure

</details>

<a id="panel-template-103"></a>
<details>
<summary>nodes.html</summary>

[web/html/nodes.html](web/html/nodes.html)

Cancel · Confirm · Delete · Edit · Enabled · Overridden · Save this override, rewrite the file and restart the core now? · Reboot required to finish setup · This kernel doesn't ship the PPP/L2TP modules that L2TP and PPTP need. Setup installed a kernel that does and set it as the boot default. Linux only loads brand-new modules from a fresh boot, so one reboot is required to finish. · Show step log · Add node · Public domain or IP of the node · Update the node agent to enable runtime controls and configuration editing. · Changes apply on the selected node. Full file overrides replace generated settings; new users may require resetting the override. Stop keeps the management agent connected. · Core configuration · Command copied · Copy command · Select only the cores needed on this node. Xray is installed as the routing/accounting dependency when a VPN core needs it. Required kernel packages may need network access. · Manage cores · Delete this node? Remove its inbounds first. · No nodes connected · Error · Add a node, run its installation command on the remote server, then install the required cores here. Assign inbounds to that node and add them to the same customer account. · Open the central panel with HTTPS before connecting nodes. For a private certificate, use the installer CA-file option. · Installed, no active inbound · Node installation command · Installation failed · Install selected cores · Installed cores · Installing · Location name · Germany / Frankfurt · No inbound or configuration file exists for this core yet. Create an inbound first. · Not installed · Disconnected / disabled · Connected · Run this command as root on the remote server. The single-use pairing code expires in 15 minutes. No VPN core is installed until you request one here. · Waiting for the node to receive the request · A kernel dependency requires a manual reboot on this node. · Reconnect · Restart · Running · Save and apply · Select all · Select and copy the command · Shared dependencies may serve other cores. Stop dependent cores before stopping a shared dependency; remove dependent cores before removing Xray. RADIUS and SSH are built into the agent: removal disables their feature. · Start · Stop · Stopped · Nodes / locations · Remove core · Remove this core? Its inbounds, users and counters will be kept; affected VPN connections will stop. · Reset

</details>

<a id="panel-template-104"></a>
<details>
<summary>resellers.html</summary>

[web/html/resellers.html](web/html/resellers.html)

Cancel · Close · Confirm · Delete · Disabled · Edit · Enabled · Loading... · No data. · Awaiting setup · Require two-factor authentication · Move this account and its clients to the recycle bin? Their settings, quotas and validity will be preserved. · Two-Factor Auth · Groups · Accounts · Add Reseller · Access Overview · Manage Overview · Available · Delete Reseller · Remove the reseller and delete its accounts · Delete this reseller? This cannot be undone. · account(s) will be affected. Choose what to do with them: · Remove the reseller, keep the accounts · The accounts keep working and move to the admin. They stop counting against any reseller balance. · Edit Reseller · Recharge · Amount (GB) · Add GB to this reseller's balance. The amount goes straight to what they have available to sell. · Recharge Traffic Balance · Resellers · Unlimited · Used · Username · Add role · Delete this unused role? · No roles yet. Add a role first. · Representative roles

</details>

<a id="panel-template-105"></a>
<details>
<summary>security.html</summary>

[web/html/security.html](web/html/security.html)

Disabled · Edit · Enabled · Require two-factor authentication · Your administrator requires two-factor authentication. Set it up before using the panel. Once enabled, it cannot be disabled while this requirement is active. · Open Telegram and confirm the connection · Disconnect · Generate Telegram link · Not connected · Telegram · Account security · Copy Connection Link · Config saved · Telegram Bot · Current Password · New Password · Two-factor authentication · Adds an additional layer of authentication to provide more security. · Disable two-factor authentication · Enter the code from the application to remove two-factor authentication. · Enable two-factor authentication · Brand Advertisement · Brand Name · Contact support · Save · 🔄 Refresh · Code

</details>

<a id="panel-template-106"></a>
<details>
<summary>settings/panel/general.html</summary>

[web/html/settings/panel/general.html](web/html/settings/panel/general.html)

Auto create clients · Auto delete clients · Comma-separated; default: true,1,yes,on · cron-like string, e.g. @every 1m · Default expiry (days) · Default Limit IP · Default total (GB) · Enable LDAP sync · Enable when attribute means disabled (e.g., shadowInactive) · Generic flag attribute (optional) · If set, overrides VLESS flag; e.g. shadowInactive · Inbound tags · Invert flag · LDAP Host · LDAP Port · No inbounds found. Please create one in Inbounds. · Select inbounds to manage (auto create/delete) · Sync schedule · Truthy values · Use TLS (LDAPS) · User attribute (username/email) · User filter · VLESS flag attribute · Brand name · Shown on the login page, panel pages and browser titles. Leave empty to use the default name. · Certificaties · Date and Time · Calendar Type · Scheduled tasks will run based on this calendar. · Expiration Date Notification · Get notified about expiration date when reaching this threshold. (unit: day) · External Traffic · External Traffic Inform · Inform external API on every traffic update. · External Traffic Inform URI · Traffic updates are sent to this URI. · Language · Notifications · Pagination Size · Define page size for inbounds table. (0 = disable) · Listen Domain · The domain name for the web panel. (leave blank to listen on all domains and IPs) · Listen IP · The IP address for the web panel. (leave blank to listen on all IPs) · Listen Port · The port number for the web panel. (must be an unused port) · URI Path · The URI path for the web panel. (begins with ‘/‘ and concludes with ‘/‘) · Private Key Path · The private key file path for the web panel. (begins with ‘/‘) · Public Key Path · The public key file path for the web panel. (begins with ‘/‘) · Remark Model & Separation Character · Sample Remark · Session Duration · The duration for which you can stay logged in. (unit: minute) · Time Zone · Scheduled tasks will run based on this time zone. · Traffic Cap Notification · Get notified about traffic cap when reaching this threshold. (unit: GB) · General · Password

</details>

<a id="panel-template-107"></a>
<details>
<summary>settings/panel/security.html</summary>

[web/html/settings/panel/security.html](web/html/settings/panel/security.html)

Confirm · Current Password · New Password · New Username · Current Username · Admin credentials · Two-factor authentication · Enable 2FA · Adds an additional layer of authentication to provide more security.

</details>

<a id="panel-template-108"></a>
<details>
<summary>settings/panel/service.html</summary>

[web/html/settings/panel/service.html](web/html/settings/panel/service.html)

Running · Stopped · Apply · Auto-refresh · Start on boot · Enable the service so the panel starts automatically after a reboot. · installed · Service status · Live output of systemctl status and the unit's journal. · Load default · Service name · The systemd unit name for the panel (without .service). Default: vpn-ui. · No status yet. · This host doesn't have systemctl (not a systemd system), so the service can't be managed here. · on boot · Run now · Start the service immediately. If the panel is currently running manually on the same port, stop that instance first (or reboot) so the service can take over. · Status · Current state of the unit. · Service unit file · The systemd unit written to /etc/systemd/system/&lt;name&gt;.service. Edit if you need custom options, then Apply. · Systemd Service

</details>

<a id="panel-template-109"></a>
<details>
<summary>settings/panel/ssl.html</summary>

[web/html/settings/panel/ssl.html](web/html/settings/panel/ssl.html)

Cancel · These services read their certificate only when they start, so restarting is the only way they can pick up a new one. Left off, they keep serving the old certificate until they next restart on their own. · Before you spend an attempt · Cloudflare API token · Needs Zone:DNS:Edit on this zone plus Zone:Zone:Read. It is passed to acme.sh through the environment, is never stored in a setting, and is never sent back to this page. · (leaf only, no issuer) · Auto renew · Issued by · Life left · Name · Nickname · Copy · Delete this certificate · Managed outside this panel · Get SSL · Type the address people use to reach this server. We work out how to prove it is yours, and say so before contacting Let's Encrypt. · Default · What kind of key the next certificate carries. It is fixed when the certificate is issued and cannot be changed afterwards without getting a new one. · The private key does not match · A renewal keeps whatever the certificate was issued with, so this only affects new certificates. · Your own label for this certificate. It is shown beside the names the certificate covers, never instead of them. · This server is reached over plain HTTP, so browsers warn about it. Type the address people use to reach it and we will get a free certificate from Let's Encrypt. · No certificate yet · Renew · Self-signed · Staging certificate, trusted by nothing · Panel · Subscription · It covers one level only: app.example.com is covered, api.app.example.com is not. · A wildcard can only be proved through a DNS record, so it needs a Cloudflare API token. There is no way to do it over port 80. · About wildcard certificates · The token needs Zone:DNS:Edit on this zone plus Zone:Zone:Read, and the zone has to be active in Cloudflare, meaning its nameservers point there.

</details>

<a id="panel-template-110"></a>
<details>
<summary>settings/panel/subscription/general.html</summary>

[web/html/settings/panel/subscription/general.html](web/html/settings/panel/subscription/general.html)

Clash / Mihomo Subscription · Enable direct Clash and Mihomo YAML subscriptions. · JSON Subscription · Certificaties · Information · Intervals · Announce · The text of the announce displayed in the VPN client · Public Key Path · The public key file path for the subscription service. (begins with ‘/‘) · Listen Domain · The domain name for the subscription service. (leave blank to listen on all domains and IPs) · Subscription Service · Enable/Disable the subscription service. · Enable routing · Global setting to enable routing in the VPN client. (Only for Happ) · Encode · The returned content of subscription service will be Base64 encoded. · Enable/Disable the JSON subscription endpoint independently. · Private Key Path · The private key file path for the subscription service. (begins with ‘/‘) · Listen IP · The IP address for the subscription service. (leave blank to listen on all IPs) · URI Path · The URI path for the subscription service. (begins with ‘/‘ and concludes with ‘/‘) · Listen Port · The port number for the subscription service. (must be an unused port) · Profile URL · A link to your website displayed in the VPN client · Routing rules · Global routing rules for the VPN client. (Only for Happ) · Show Usage Info · The remaining traffic and date will be displayed in the client apps. · Support URL · Technical support link shown in the VPN client · Subscription Title · Title shown in VPN client · Reverse Proxy URI · The URI path of the subscription URL for use behind proxies. · Update Intervals · The update intervals of the subscription URL in the client apps. (unit: hour) · Advanced · Basics · General

</details>

<a id="panel-template-111"></a>
<details>
<summary>settings/panel/subscription/json.html</summary>

[web/html/settings/panel/subscription/json.html](web/html/settings/panel/subscription/json.html)

Type · Interval · Add Noise · Concurrency · Delay (ms) · Length · Noises · Packet · Packets · Remove · xudp Concurrency · Direct Connection · Directly establishes connections with domains or IP ranges of a specific country. · Fragmentation · Enable fragmentation for TLS hello packet. · Fragmentation Settings · Mux · Transmit multiple independent data streams within an established data stream. · Mux Settings · Enable Noises. · URI Path · The URI path for the subscription service. (begins with ‘/‘ and concludes with ‘/‘) · Reverse Proxy URI · The URI path of the subscription URL for use behind proxies. · Direct Domains · Direct IPs · General

</details>

<a id="panel-template-112"></a>
<details>
<summary>settings/panel/subscription/subpage.html</summary>

[web/html/settings/panel/subscription/subpage.html](web/html/settings/panel/subscription/subpage.html)

Copy · Reduced speed active · Download after threshold · Threshold not reached · Traffic threshold · Fair use · Upload after threshold · Host · Last Online · Panel Settings · Subscription app downloads · Credentials · Native VPN connection details · Automatic renewal · Automatic renewal limit · Renewals used · Package duration (days) · Port · Language · Subscription · Password · Remained · Active · Config files · Downloaded · Expiry · Inactive · No expiry · Status · Subscription ID · Subscription info · Total quota · Unlimited · Uploaded · Usage · Username

</details>

<a id="panel-template-113"></a>
<details>
<summary>settings/panel/telegram.html</summary>

[web/html/settings/panel/telegram.html](web/html/settings/panel/telegram.html)

Message delivery reports · Generate Telegram link · Send bulk messages · Send individual messages · Permissions · Notifications · Proxy and Server · Telegram API Server · The Telegram API server to use. Leave blank to use the default server. · Enable Telegram Bot · Enables the Telegram bot. · Telegram Bot Language · Admin Chat ID · The Telegram Admin Chat ID(s). (comma-separated)(get it here @userinfobot) or (use '/id' command in the bot) · Report and backup schedule · When to send periodic reports and enabled automatic backups. Presets use the panel time zone. · Xray outbound · SOCKS Proxy · Connect to Telegram through a SOCKS5 proxy or a selected Xray outbound. Restart the panel after saving. · Advanced crontab · Daily at midnight · Set a daily time (panel time zone) · Every hour · Monthly on day 1 at midnight · Every 6 hours · Every 12 hours · Weekly on Sunday at midnight · Telegram Token · The Telegram bot token obtained from '@BotFather'. · Brand Advertisement · Brand Name · Remaining validity warning (days) · Database Backup · Send a database backup file with a report. · CPU Load Notification · Get notified if CPU load exceeds this threshold. (unit: %) · Login Notification · Get notified about the username, IP address, and time whenever someone attempts to log into your web panel. · Remaining volume warning (GB) · Contact support · Telegram username customers should contact. Leave empty to hide it from messages. · General

</details>

<a id="panel-template-114"></a>
<details>
<summary>settings/xray/advanced.html</summary>

[web/html/settings/xray/advanced.html](web/html/settings/xray/advanced.html)

Inbounds · Outbounds · Routing Rules · Advanced Xray Configuration Template · The final Xray config file will be generated based on this template. · All · Final node configuration · Read-only runtime configuration, including the node’s inbounds. Edit settings using the template and inbound forms. · The runtime file is unavailable or exceeds the display limit. Update the node agent and refresh after Xray starts.

</details>

<a id="panel-template-115"></a>
<details>
<summary>settings/xray/balancers.html</summary>

[web/html/settings/xray/balancers.html](web/html/settings/xray/balancers.html)

Confirm · Delete · Edit · No added balancers. · Burst Observatory · Least Load · Least Ping · Observatory · Random · Round Robin · Add Balancer · Failover · Gateway failover · Reset

</details>

<a id="panel-template-116"></a>
<details>
<summary>settings/xray/basics.html</summary>

[web/html/settings/xray/basics.html](web/html/settings/xray/basics.html)

Empty · Reset to Default · Freedom Protocol Strategy · Set the output strategy for the network in the Freedom Protocol. · Overall Routing Strategy · Set the overall traffic routing strategy for resolving all requests. · Block BitTorrent Protocol · Access Log · The file path for the access log. The special value 'none' disabled access logs · Basic Routing · These options will block traffic based on specific requested protocols and websites. · These options will block traffic based on the specific requested country. · Block Domains · Block IPs · A direct connection ensures that specific traffic is not routed through another server. · Direct Domains · Direct IPs · DNS Log · Whether to enable DNS query logs · Error Log · The file path for the error log. The special value 'none' disabled error logs · General · These options will determine general adjustments. · IPv4 Routing · These options will route traffic based on a specific destination via IPv4. · Log · Logs may affect your server's efficiency. It is recommended to enable it wisely only in case of your needs · Log Level · The log level for error logs, indicating the information that needs to be recorded. · Mask Address · IP address mask, when enabled, will automatically replace the IP address that appears in the log. · NordVPN Routing · NordVPN · Outbound Test URL · URL used when testing outbound connectivity. · Statistics · Inbound Download Statistics · Enables the statistics collection for downstream traffic of all inbound proxies. · Inbound Upload Statistics · Enables the statistics collection for upstream traffic of all inbound proxies. · Outbound Download Statistics · Enables the statistics collection for downstream traffic of all outbound proxies. · Locked on because a VPN tunnel outbound is up: the tunnels need these counters, so the panel enables both in the config it builds. The counters are global, so 'direct' and every hand-written outbound is counted too. Delete the tunnels to get this setting back. · Outbound Upload Statistics · Enables the statistics collection for upstream traffic of all outbound proxies. · WARP Routing · These options will route traffic based on a specific destination via WARP.

</details>

<a id="panel-template-117"></a>
<details>
<summary>settings/xray/dns.html</summary>

[web/html/settings/xray/dns.html](web/html/settings/xray/dns.html)

Confirm · Delete · Edit · No added DNS servers. · No added Fake DNS servers. · Add Server · Client IP · Used to notify the server of the specified IP location during DNS queries · Disable cache · Disables DNS caching · Disable Fallback · Disables fallback DNS queries · Disable Fallback If Match · Disables fallback DNS queries when the matching domain list of the DNS server is hit · Enable DNS · Enable built-in DNS server · Enable Parallel Query · Enable parallel DNS queries to multiple servers for faster resolution · Query Strategy · Overall strategy to resolve domain names · DNS Inbound Tag · This tag will be available as an Inbound tag in routing rules. · Use System Hosts · Use the hosts file from an installed system · Add Fake DNS · General · Reset

</details>

<a id="panel-template-118"></a>
<details>
<summary>settings/xray/outbounds.html</summary>

[web/html/settings/xray/outbounds.html](web/html/settings/xray/outbounds.html)

Cancel · Confirm · Delete · Edit · Failed · Reset Traffic · Are you sure you want to reset traffic? · Outbounds · Add Outbound · NordVPN · Test · No traffic figure exists for this outbound: the Outbound Upload and Download Statistics switches on the Basics tab are both off, so the core is not counting outbound bytes at all. This is not a measurement of zero. · Down · Up · First · Reset

</details>

<a id="panel-template-119"></a>
<details>
<summary>settings/xray/reverse.html</summary>

[web/html/settings/xray/reverse.html](web/html/settings/xray/reverse.html)

Confirm · Delete · Edit · No added reverse proxies. · Add Reverse · Reset

</details>

<a id="panel-template-120"></a>
<details>
<summary>settings/xray/routing.html</summary>

[web/html/settings/xray/routing.html](web/html/settings/xray/routing.html)

Delete · Edit · Network · Port · Balancer Tag · Source IP · Source Port · VLESS Route · Domain · Add Rule · Down · First · Last · Up · Protocol

</details>

<a id="panel-template-121"></a>
<details>
<summary>settings.html</summary>

[web/html/settings.html](web/html/settings.html)

Cancel · Copied · Loading... · Panel Settings · Hide step log · Show step log · Telegram Bot · Every change made here needs to be saved. Please restart the panel to apply changes. · General · Restart Panel · Are you sure you want to restart the panel? If you cannot access the panel after restarting, please view the panel log info on the server. · Save · Enter the code from the application to change administrator credentials. · Change credentials · Disable two-factor authentication · Enter the code from the application to remove two-factor authentication. · Enable two-factor authentication · Authentication · Systemd Service · Also restart, disconnecting everyone using: · +{n} more names · Progress · Delete the certificate {name} and every version stored under it? This cannot be undone. · Removes it and every stored version. Refused while anything still serves it. · Expired · Get SSL · Expires in {days} days · Expires today · Expires tomorrow · Valid for {days} more days · Let's Encrypt allows 5 certificates per 7 days for this exact set of names, and a failed attempt counts too. · Smaller and faster than RSA. Every current client handles it; very old ones may not. · A larger curve than P-256. Slower, and supported by fewer clients. · Works with everything, including the old Windows clients that use SSTP and IKEv2. Choose this unless you have a reason not to. · The same compatibility as RSA 2048, with slower handshakes and no practical security gain today. · Key algorithm · What happened · Hostname or IP address · Add a nickname · Change the nickname · Anything that helps you recognise it · Nickname · Renew · A renewal is coordinated with Let's Encrypt and exempt from every rate limit, so this costs nothing. · Renew now · This replaces the certificate using the same method it was first issued with, so there is nothing to choose again. · Done · It did not work · Getting your certificate · Renewing your certificate · Show the log · Nothing has been logged yet · Preparing the certificate client · Checking how many certificates are left this week · Checking the Cloudflare token · Checking this server's clock · Asking Let's Encrypt for the certificate · Checking what this server needs · Looking at the certificate you already have · Checking recent attempts · Writing the certificate to disk · Checking that port 80 is free · Checking that {name} points at this server · Checking the names you asked for · Panel · Subscription · The new certificate is now being served. · Stop serving this certificate on {target}? · That listener falls back to plain HTTP after the next restart, and browsers will warn about it. Nothing is disconnected now. · Add {apex} as well · {apex} itself is NOT covered. A wildcard matches one label, so it covers app.{apex} but not {apex}. · {apex} is on the list too, so the bare name and its subdomains are both covered. · SSL Manager · Certain settings are vulnerable to attacks. It is recommended to reinforce security protocols to prevent potential breaches. · Panel default port is vulnerable. Please configure a random or specific port. · Panel default URI path is insecure. Please configure a complex URI path. · Panel lacks secure connection. Please install TLS certificate for data protection. · Subscription JSON default URI path is insecure. Please configure a complex URI path. · Subscription default URI path is insecure. Please configure a complex URI path. · Security Alert · Sure · Trusted devices

</details>

<a id="panel-template-122"></a>
<details>
<summary>xray.html</summary>

[web/html/xray.html](web/html/xray.html)

Loading... · Xray Configs · Refresh · Client · Network · Port · Traffic · (custom) · An error occurred while running Xray · Ads All · Private IPs · VLESS Route · Core configuration · No inbound or configuration file exists for this core yet. Create an inbound first. · Disconnected / disabled · Waiting for the node to receive the request · Nodes / locations · Every change made here needs to be saved. Please restart the panel to apply changes. · Balancers · Outbounds · Routing Rules · Advanced · Add Balancer · Selectors · Strategy · Edit Balancer · Remove this outbound from its gateway before deleting it. · Tag · Basics · Add Server · DNS Presets · Domains · Edit Server · Expect IPs · Add Fake DNS · Edit Fake DNS · IP Pool Subnet · Pool Size · Add Outbound · Add Reverse · Address · Domain · Edit Outbound · Edit Reverse · Reverse · Test · Failed to test outbound · Test failed · Test Result · Test successful · Not counted · Type · Restart Xray · Add Rule · Balancer · Destination · Edit Rule · Inbound · Info · Outbound · Source · Save · Protocol · Don't show this again · This connection is not secure. Please avoid entering sensitive information until TLS is activated for data protection. · Security Alert · Something went wrong · Sure

</details>

</details>
