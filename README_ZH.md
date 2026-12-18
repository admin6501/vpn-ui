# VPN-UI v1.0.0 — 第一个稳定版本

[English](README.md) | [فارسی](README_FA.md) | [العربية](README_AR.md) | [Español](README_ES.md) | [Bahasa Indonesia](README_ID.md) | [日本語](README_JA.md) | [Português (Brasil)](README_PT_BR.md) | [Русский](README_RU.md) | [Türkçe](README_TR.md) | [Українська](README_UK.md) | [Tiếng Việt](README_VI.md) | [简体中文](README_ZH.md) | [繁體中文](README_ZH_TW.md)

[**面板选项参考**](#panel-options)

VPN-UI 是一个多协议 VPN 管理面板。 **v1.0.0 是该分支的第一个稳定版本。** 源、安装程序和更新来自 [admin6501/vpn-ui](https://github.com/admin6501/vpn-ui)，基于 [Sir-MmD/vpn-ui](https://github.com/Sir-MmD/vpn-ui) 和 [3X-UI](https://github.com/MHSanaei/3x-ui)。

## 十三种语言

面板、订阅浏览器页面、内置 Telegram 机器人和共享 UI 控件支持英语、波斯语、阿拉伯语、西班牙语、印度尼西亚语、日语、巴西葡萄牙语、俄语、土耳其语、乌克兰语、越南语、简体中文和繁体中文。在语言选择器中选择网络语言；在 Telegram 设置中配置机器人语言。该机器人使用配置的语言，而不是每个 Telegram 聊天的单独自动首选项。

Web 请求保留自己的语言，包括并发面板和订阅请求。区域变体解析为受支持的区域设置。对话框、日历和分页使用所选语言。协议标识符、配置键、命令名称和诊断输出保留其原始语法。终端安装程序使用英语；迁移向导提供波斯语和英语。请参阅 [docs/TRANSLATIONS.md](#guide-docs-translations-md)。

## 协议和核心

| 运行时 | 协议和实现 |
| --- | --- |
| 捆绑式 X 射线 | VLESS, VMess, Trojan, Shadowsocks, Hysteria2, AnyTLS, TUIC, NaiveProxy, WireGuard |
| 便携式 VPN 后端 | OpenVPN (TCP/UDP)、OpenConnect (ocserv)、L2TP、PPTP、SSTP 和 IKEv2 |
| 内核隧道 | WireGuard (`wg-c`)、AmneziaWG (`awg`) 和 GRE，在支持的情况下具有可选的 IPsec 或 FOU |
| 内置继电器 | 具有按帐户身份验证的 MTProto 代理和 SSH 代理 |

IPsec 可以在核心安装中选择，也是 L2TP/IKEv2 的共享依赖项。当另一个已安装的核心需要它们时，所需的依赖项将被保留。内核 WireGuard 和本机 Xray WireGuard 是不同的实现。内置SSH功能转发VPN流量；它不提供 root shell。

完整的二进制文件包括便携式后端、修补的 Xray 核心、ACME 客户端和六个地理数据文件：base、伊朗和俄罗斯 geoip/geosite。操作系统包、内​​核模块、内核头和 DKMS 仍然是主机要求。 “核心”页面显示安装进度、缺少的先决条件和实际服务状态。除非启用 IPsec，否则普通 GRE 不会加密； PPTP 是一个遗留协议。请参阅 [docs/ARCHITECTURE.md](#guide-docs-architecture-md)。

## 用户、组和订阅

在**用户**中管理客户，在**入站**中管理基础架构，在**组**中管理可重复使用的入站分配。一个帐户可以使用多个具有共享配额和订阅的兼容入站和位置。组更改更新分配而不替换帐户凭据。个人会员资格切换和全局帐户切换保持独立。

尽管 API 字段名称为 `totalGB`，但流量限制仍以字节为单位存储。零流量限制的账户，流量不受限制；到期时间为零意味着无限的时间。延迟启动计划从首次使用时开始。概览总计计算的是唯一帐户，而不是每个会员对应一个用户。在不同帐户之间共享订阅 ID 可以一起发布其配置；它不会合并他们的身份或将他们单独的限制转变为一个共享帐户配额。

捆绑核心将新用途归因于其源入站。帐户信息分别显示测量的份额和任何历史未归属的剩余部分。升级保留现有用途；旧的仅帐户记录无法重新创建历史拆分。外部代理端点在帐户/配置导出中一致使用。 OpenVPN 配置文件和 WireGuard 对等文件可以从相应的配置视图下载。

### 更新、重置流量并冻结

**用户 → 客户端的三点菜单 → 续订** 清除其会员当前的上传/下载，从现在开始开始完整的套餐持续时间并启用帐户。支持仅流量、仅时间、组合和完全无限的计划。配额、密码、UUID、订阅 ID、设备密钥、对等地址和入站访问保持不变。未知的遗留持续时间询问一次天数并记住它。

**重置流量**清除当前使用情况，无需重新启动到期或启用手动禁用的帐户。 **冻结** 暂停剩余天数；解冻可恢复剩余部分。续订则使用完整记录的套餐持续时间。保留生命周期记账和累积节点计数器。代表限制和残疾人会员资格仍然适用。请参阅 [docs/CLIENT-RENEWAL.md](#guide-docs-client-renewal-md) 和 [docs/PANEL-GUIDE.md](#guide-docs-panel-guide-md)。

### 速度和访问限制

下载/上传覆盖接受 KB/s、MB/s 或 Mbps。空继承入站设置；零意味着在该方向上没有限制。存储使用 1024 字节 KB/s，而 Mbps 表示十进制兆位。 UI 的 MB/s 使用基于 1024 的字节：**3 MB/s = 24 Mib/s ≈ 25.17 Mbps**。当速度值为正数时，速度值至少四舍五入为 1 KB/s。

源 IP 限制计数可见地址，而不是一个 NAT 后面的物理设备。会话和对等限制取决于协议。 WireGuard/AmneziaWG 发布单独的设备配置。支持的限制显示在每种表格中；节点会话/IP 限制是每个节点的本地限制。

## 管理员和代表

初始管理员是受保护面板的所有者。管理员角色和自定义授权决定操作；小组/入站分配决定了其范围。所有者敏感的数据库、身份验证和可执行操作保留单独的保护。明确的面板设置授权会打开其完整的允许设置页面，包括 Telegram、LDAP、证书和服务设置。

新的代表账户使用基于消费的会计和范围角色。现有的预付费帐户保留自己的计费规则。更新、删除和使用重置授权是分开的。手动续订需要更新和重置权限，范围较窄。所有权转让保留了客户凭证，并且仅限于符合资格的所有者。配额用完的代表仍受配置的断开连接政策的约束。

每个登录帐户都可以在**帐户安全**中管理自己的身份验证器。注册需要当前密码和有效的一次性代码。经理可以要求代表进行两步注册；待注册仅允许帐户安全和注销。机密和订阅链接必须被视为凭证。

## 多位置节点

一个中央面板通过出站验证的 HTTPS 管理专用位置代理。一个节点与一个面板配对。在单独的位置服务器上安装代理，然后在节点的“核心”对话框中选择所需的核心；初始代理安装不会激活任何 VPN 核心。使用 **管理节点和位置** 委派节点管理。代表无法获得此基础设施拨款。

代理轮询和可见节点页面每秒刷新一次。主机诊断单独刷新，通常每五秒刷新一次。不变的快照避免重写客户端表；更改的配置会协调受影响的核心。核心安装/删除、运行时控制和配置编辑显示持续的进度和确认。

帐户保留一个集中配额并跨地点订阅。接受的累积报告不会重复计费。更改异步传播；飞行中的流量和同步位置可能会短暂超出配额。在线节点数据在 35 秒后就会失效。失去管理租约 90 秒会停止 VPN 数据平面，同时保留计数器；一个新的有效快照恢复服务。请参阅 [docs/NODES.md](#guide-docs-nodes-md) 和 [docs/NODES.fa.md](#guide-docs-nodes-md)。

## 系统要求

需要 Linux amd64 (x86-64) 或 arm64 (aarch64)、root 访问权限、Bash 和正在运行的 systemd 系统。 Ubuntu 24.04 和 Debian 12/13 是推荐的部署目标。主机网络权限和特定于协议的模块仍然是必要的。成功的面板安装并不能证明每个发行版、内核或 VPS 上的每个协议。请参阅[表.md](#guide-table-md)。

标准安装目录为`/opt/vpn-ui`。安装的可执行文件在两种体系结构上均保留兼容性名称 `/opt/vpn-ui/vpn-ui-amd64`。捆绑的核心文件名遵循其实际架构。该节点使用 `/opt/vpn-ui-node` 及其自己的 systemd 服务。

## 在线安装或更新

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/deploy.sh -o deploy.sh
sudo bash deploy.sh
```

同一命令更新现有标准安装，同时保留其数据库和登录设置。先备份一下。全新安装会打印随机凭据、端口和 Web 路径。使用打印的 HTTP/HTTPS 方案打开确切的 URL，并将侦听地址（例如 `0.0.0.0`）替换为服务器的可访问地址。全新安装使用 HTTP，直到配置 TLS。

对于现有的配对节点，下载并运行其安装程序；从菜单中选择安装/更新。现有的配对和计数器将被保留：

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/install-node.sh -o install-node.sh
sudo bash install-node.sh
```

新节点必须使用中央面板中生成的配对命令。节点菜单还提供状态、启动、停止、重新启动、最近日志和确认删除。 `--install` 保留直接非菜单更新路径。请参阅[management-cli-plan.md](#guide-management-cli-plan-md)。

## 离线安装和更新

从[稳定版本](https://github.com/admin6501/vpn-ui/releases/tag/v1.0.0)下载架构匹配的二进制文件`install-offline.sh`和`SHA256SUMS`。将它们一起传输并在安装前验证可用文件：

```bash
sha256sum --ignore-missing -c SHA256SUMS
sudo bash install-offline.sh ./vpn-ui-amd64
# ARM64: sudo bash install-offline.sh ./vpn-ui-arm64
```

可选的 apt 先决条件问题默认为 **否**，包括 EOF。否将面板安装保持在本地；是的，需要可访问的 apt 存储库。报告 apt 失败并继续本地安装。分别预安装或传输所需的操作系统包和内核模块。更新会保留数据库、凭据和 TLS 设置并保留私有回滚备份。

安装程序会记录 `VPNUI_OFFLINE=1`，禁用自动包下载、公共 IP 查找和地理数据更新。 VPN 流量仍然有效；手动更新、WARP 和 ACME 发行/更新仍然需要互联网。对于离线节点安装，请使用匹配的节点二进制文件和 `install-node.sh` 及其配对选项。请参阅[docs/OFFLINE-INSTALL.md](#guide-docs-offline-install-md)。

## PasarGuard 备份迁移

首先安装兼容的目标面板。其 VPN 帐户和入站必须为空；现有的面板 Web/TLS 设置将被保留。运行：

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/migration/install.sh)
```

选择波斯语或英语并提供绝对备份 ZIP 路径。迁移包包含脚本和配置，而不是另一个面板二进制文件。需要 Python 3 并解压。对于离线转换，传输并提取`vpn-ui-auto-migration.zip`，然后直接使用备份路径运行其`migrate.sh`。

导入支持的帐户身份、管理员所有权、组/分配、主机、密码哈希和订阅兼容性元数据。使用之前的管理员密码；哈希值无法泄露明文密码。 PasarGuard 节点未导入。更改的域/IP 需要更新订阅基地址并检查导出的端点。查看转换后的配置并测试您实际使用的协议。请参阅[迁移/INSTALL-MIGRATION.fa.md](#guide-migration-install-migration-fa-md)。

## 操作、备份和恢复

```bash
sudo vpn-ui
systemctl status vpn-ui --no-pager
journalctl -u vpn-ui -n 100 --no-pager
```

使用打印的私人登录详细信息或管理菜单来恢复访问权限。在复制 SQLite 文件之前停止服务并保留 WAL/SHM sidecar，或进行一致的 SQLite 备份。安全地保存 TLS 材料、服务覆盖和节点数据库。流量重置或更新不是数据库恢复。卸载会删除数据；在继续之前检查其确认。请参阅 [accounts-upgrade-guide.md](#guide-accounts-upgrade-guide-md) 和 [SECURITY.md](#guide-security-md)。

## 释放资产

| 文件 | 目的 |
| --- | --- |
| `vpn-ui-amd64` | 适用于 Linux x86-64 的完整中央面板 |
| `vpn-ui-arm64` | Linux aarch64 的完整中央面板 |
| `vpn-ui-node-amd64` | 适用于 Linux x86-64 的专用位置代理 |
| `vpn-ui-node-arm64` | Linux aarch64 的专用位置代理 |
| `install-offline.sh` | 具有回滚支持的本地面板安装程序/更新 |
| `install-node.sh` | 节点安装、更新和管理菜单 |
| `vpn-ui-auto-migration.zip` | PasarGuard 转换脚本和配置 |
| `SHA256SUMS` | 上述七个可下载工件的 SHA-256 校验和 |

## 构建、测试和文档

```bash
git clone --recurse-submodules https://github.com/admin6501/vpn-ui.git
cd vpn-ui
./build.sh --help
./build.sh
```

使用 `go.mod` 中的 Go 工具链和固定的子模块/安全补丁。完整版本必须构建其核心、后端和所有地理数据；跳过的捆绑包会生成开发二进制文件。构建需要在线依赖项、C 工具链和后端构建工具，包括需要时的 Docker。即使客户端捆绑了，ACME 也需要互联网。

发布工作流程以受支持的语言验证本机架构、重点记账和权限行为、真实 Xray/节点数据路径、离线安装/更新以及浏览器行为。单独的Incus协议/分发矩阵需要准备好的特权VM主机和互联网；它的存在并不能证明每个矩阵条目都已重新运行。请参阅 [test_unit/README.md](#guide-test-unit-readme-md)、[docs/INDEX.md](#documentation)、[api-reference.md](api-reference.md) 和 [.github/workflows/release.yml](.github/workflows/release.yml)。

## 许可证

[GPL-3.0](LICENSE)。项目和第三方的原始署名及许可声明保持不变。子模块和第三方组件的 README 描述各自组件；安装和运行本面板请使用本分支的指南。


## Telegram 销售机器人

可在 Ubuntu 或 Debian 上安装可选的 VPN-UI Telegram 销售和服务管理机器人，支持钱包。全新安装会创建本地数据库，不会导入 Cloudflare 数据。[机器人指南](#guide-telegram-bot-readme-sales-bot-md)。

独立销售机器人使用波斯语，支持多个面板、分类、累加续费和可选迁移。[API](api-reference.md#representative-and-bot-integration) · [迁移指南](#guide-docs-bot-location-migration-fa-md)。

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/scripts/install-telegram-bot.sh -o install-telegram-bot.sh && sudo bash install-telegram-bot.sh
```

<!-- embedded-guides -->
<a id="documentation"></a>
## 文档与操作指南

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
<summary>面板选项参考</summary>


<a id="panel-template-1"></a>
<details>
<summary>activity.html</summary>

[web/html/activity.html](web/html/activity.html)

全部 · 取消 · 关闭 · 创建 · 删除 · 编辑 · 未添加负载均衡器。 · 开启 · 登录 · 登出 · 应用名称 · 自动删除旧活动日志 · 流量已阻止 · 可选 · 最近一次路由的连接 · 尚未路由任何连接 · 手动指定 · 首选路由 · 最近使用 · 无法获取最近一次选择 · 无法获取负载均衡器实时状态 · 操作人 · 客户端所有者 · 确认收款 · 是否已收到该客户为最近一次变更支付的款项？ · 日期和时间 · 删除符合条件的活动记录？ · 删除该月记录 · 删除截至日期 (UTC) · 下载链接 · 事件 · 变更字段 · 使用中 · 当前没有可用的出站 · 刷新 · 从我的历史记录中隐藏 · 按账户筛选 · 最近 60 条记录及过去 24 小时内的所有记录均受保护。 · 显示流量不足通知 · 显示即将到期的通知 · 月份 (UTC) · 我的账户 · 下一页 · This entry is not hidden · 没有待确认的付款 · 操作系统 · 流量或有效期已增加 · 新增客户、续期或增加流量及有效期后，提醒会保留，直到你确认收到付款。 · 提醒我核对客户付款 · 平台 · 上一页 · 记录客户端变更 · 剩余配额 · 显示自动续期通知 · 自动续订 · Restore to history · 保留天数 · 允许此账号查看自己的登录和退出记录 · 回收站 · 恢复客户端时，请设置新的流量配额和有效期。 · 我的客户端 · 永久删除 · 要永久删除此条目吗？ · 清空回收站 · 要永久删除此分区中的所有条目吗？ · 管理员和代理商 · 恢复 · 归属未知 · 电子邮件 · 到期时间 · 到期时间（天） · 续期 · 客户端 · 总流量 · 回退 · 最小负载 · 最少 Ping · 随机 · 循环赛 · 每 GB 天数 · 出站规则 · 故障转移 · 网关故障转移 · 紧急出站 · 主出站 · 按顺序排列的备用出站 · 保存 · 成功 · 无限制 · 更新 · 用户名

</details>

<a id="panel-template-2"></a>
<details>
<summary>admins.html</summary>

[web/html/admins.html](web/html/admins.html)

全部 · 取消 · 确定 · 创建 · 删除 · 关闭 · 编辑 · 开启 · 加载中... · 管理员 · 无数据。 · 无 · 要将此账户及其客户端移入回收站吗？设置、流量配额和有效期会保留。 · 添加管理员 · 自定义权限 · 删除管理员 · 确定删除此管理员？此操作无法撤销。 · 编辑管理员 · 昵称 · 面板所有者 · 权限 · 转移入站 · 将此管理员拥有的所有入站转移给另一个管理员。 · 删除此角色前，请将管理员分配到其他角色。 · 删除此管理员角色？ · 角色名称 · 管理员角色 · 超级管理员 · 所有权限均已启用。受所有权保护的操作仍仅限面板所有者。 · 双重验证 · 用户名 · 分组 · 状态

</details>

<a id="panel-template-3"></a>
<details>
<summary>client_activity.html</summary>

[web/html/client_activity.html](web/html/client_activity.html)

取消 · 关闭 · 删除 · 开启 · 无数据。 · 离线 · 在线 · 客户端活动 · 最近 30 天的本地连接活动。请在客户端设置中启用记录。 · 城市 · 连接数 · 首次观测 · 最后观测 · 根据 IP 获取的位置为估算值。 · 在线 IP 查询 · 启用后，查看客户端详情时，缺少位置或运营商信息的公网 IP 会通过 HTTPS 发送给 IPWhois。 · 省份或地区 · IP 和域名详情 · 刷新 · 网络运营商 · 下一页 · 暂无客户端活动 · 观测时段 · 观察到的域名 · 观察到的 IP 地址 · 上一页 · 删除全部活动日志 · 永久删除所有您可访问的客户端活动日志，包括当前搜索范围外的日志？ · 删除此客户端的日志 · 永久删除此客户端所选的活动日志？ · 开始日期（UTC） · 截至日期（UTC） · 两个日期都留空时，删除所选类型的全部日志。日期范围包含起止日期，并以连接开始时间为准。 · 记录连接活动 · 持续时间 · 断开时间 · 连接历史 · 连接时间 · 总用量 · 断开时间未知 · 自动刷新 · 间隔 · 详细信息 · 下载 · 上传 · 分钟 · 秒 · 搜索 · 出了点问题

</details>

<a id="panel-template-4"></a>
<details>
<summary>clients.html</summary>

[web/html/clients.html](web/html/clients.html)

取消 · 评论 · 已复制 · 复制 · 删除 · 耗尽 · 关闭 · 编辑 · 开启 · 上次在线 · 加载中... · 客户端 · 离线 · 在线 · 已到期的客户端 · 归属未知 · 批量创建 · 更改所有者 · 默认 · 首次使用后开始 · 冻结 · 所有者 / 代理商 · 帐户移至新所有者列表。之前的使用费用仍由之前的经销商收取。 · 更改帐户所有者 · 解冻 · 账户信息 · 添加客户端 · 自动续期 · 剩余续订次数 · 天（首次使用后） · 该客户端将从所有为其提供服务的入站中删除： · 删除客户端 · 更紧凑的行 · 电子邮件 · 到期时间 · 入站 · 下载和上传速率（约 10 秒） · 无入站 · 账号会保留凭据、流量配额和使用记录，但没有任何入站为它服务：勾选一个入站之前无法连接。 · 密码 · 协议数量 · 总流量 · 续期 · 遵循代理权限和余额规则。按每GB天数计费的套餐，续期需购买完整套餐。 · 套餐期限（天） · 清零上传和下载，从现在重新计算套餐期限并启用用户。保留流量上限、连接信息、入站权限及累计记录。 · 未记录原套餐期限。请首次输入套餐天数，后续续期将沿用此期限。 · 更宽松的行 · 按邮箱、备注或入站搜索 · 项已选择 · 分享链接 · 链接 · 共享 · 此数值包含未记录入站来源的用量。这部分共享用量已包含在账户总用量中。 · 排序 · 剩余天数（从少到多） · 名称 · 最新客户端 · 最早客户端 · 剩余流量百分比（从低到高） · 天 · 已过期 · 从不 · VPN用户名 · 用户 · 累计总流量 · 自动刷新 · 间隔 · 批量操作 · 清除 · 删除流量耗尽的客户端 · 面板中的所有客户端 · 仅我的客户端 · 删除所选范围内已过期的客户端？ · 启用 · 导出PDF · 导出TXT · 信息 · 重置所有客户端流量 · 重置流量 · 确定要重置流量吗？ · 订阅设置 · 重置 · 无限制

</details>

<a id="panel-template-5"></a>
<details>
<summary>common/client_audit.html</summary>

[web/html/common/client_audit.html](web/html/common/client_audit.html)

评论 · 关闭 · 启用 · 开启 · 入站列表 · 客户端所有者 · 凭据 · 分组 · 初始有效期 · 初始配额 · 限制 · 剩余配额 · 续期时长 · 自动续订 · 当前用量已清零 · 首次使用后开始 · 冻结 · 电子邮件 · 累计总流量 · 重置 · 状态 · 已下载 · 到期 · 无到期 · 总配额 · 已上传 · 无限制 · 使用情况

</details>

<a id="panel-template-6"></a>
<details>
<summary>common/device_lock.html</summary>

[web/html/common/device_lock.html](web/html/common/device_lock.html)

退出登录 · 原密码 · 忘记 PIN？ · 面板已锁定 · 重置设备 PIN · 解锁 · 代码

</details>

<a id="panel-template-7"></a>
<details>
<summary>common/page.html</summary>

[web/html/common/page.html](web/html/common/page.html)

关闭 · 订阅应用下载 · 负载均衡器状态 · 客户端变更记录 · 客户端活动 · 已到期的客户端 · 登录与退出记录 · 剩余流量不足 1 GB 的客户端 · 1 天内到期的客户端 · 待确认付款 · 自动续订 · 活动 · 回收站 · 锁定面板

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

管理员 · 客户端 · 收起侧边栏 · 核心设置 · 系统状态 · 展开侧边栏 · 入站列表 · 退出登录 · 主导航 · 分销商 · 面板设置 · Xray 设置 · 账户安全 · 分组 · 节点与位置 · Telegram 机器人配置

</details>

<a id="panel-template-10"></a>
<details>
<summary>component/aSubBlock.html</summary>

[web/html/component/aSubBlock.html](web/html/component/aSubBlock.html)

订阅设置

</details>

<a id="panel-template-11"></a>
<details>
<summary>component/aTableSortable.html</summary>

[web/html/component/aTableSortable.html](web/html/component/aTableSortable.html)

确定 · 无数据。 · 重置

</details>

<a id="panel-template-12"></a>
<details>
<summary>component/aThemeSwitch.html</summary>

[web/html/component/aThemeSwitch.html](web/html/component/aThemeSwitch.html)

暗色 · 主题 · 超暗色

</details>

<a id="panel-template-13"></a>
<details>
<summary>component/bulkOpsModal.html</summary>

[web/html/component/bulkOpsModal.html](web/html/component/bulkOpsModal.html)

关闭 · 全选 · 加入分组 · 目标组 · 分组变更会应用于所有成员。新入站必须先加入分组才能使用。 · 移动组成员 · 源组中的所有用户都将移至目标组，并保留在其他组中的成员身份。 · 移出分组 · 源组 · 分组 · 金额 · 申请 · 批量操作 · 所选帐户 · 天 · 预计到达时间 · 一个账户一次只能有一个l2tp、pptp或ikev2入站。其中每一个都通过一个共享守护进程进行身份验证，该守护进程不会命名入站，因此第二个守护进程将永远不会被静默使用。 · 添加天数 · 添加流量 · 删除 · 禁用 · 启用 · 冻结 · 减去天数 · 减去流量 · 解冻 · 操作 · 跳过禁用的帐户 · 跳过首次使用帐户后启动 · 跳过无限帐户

</details>

<a id="panel-template-14"></a>
<details>
<summary>component/clientActionIcons.html</summary>

[web/html/component/clientActionIcons.html](web/html/component/clientActionIcons.html)

取消 · 删除 · 更多信息 · 从该入站移除 · 该账户在其他为其提供服务的入站上仍可正常使用。 · 导出PDF · 导出TXT · AmneziaWG 配置 · GRE 设置 · SSH 配置 · WireGuard 配置 · 二维码

</details>

<a id="panel-template-15"></a>
<details>
<summary>component/clientActions.html</summary>

[web/html/component/clientActions.html](web/html/component/clientActions.html)

取消 · 确定 · 删除 · 离线 · 在线 · 冻结 · 解冻 · 在线，位于该账号的某个 Xray 入站上。Xray 不会报告具体是哪一个。 · 受影响 · 永久删除 %INBOUNDS% 入站帐户和 %CLIENTS% 帐户吗？删除入站会删除其所有帐户。此操作无法撤消。 · Bulk update applied / skipped · 至少选择一个入站。 · 批量操作 · 已跳过 · 确定要删除所有流量耗尽的客户端吗？ · 删除流量耗尽的客户端 · 删除客户端 · 确定要删除客户端吗？ · 未选择帐户 · 在 %COUNT% 个入站中投放 · 一个账户一次只能有一个l2tp、pptp或ikev2入站。其中每一个都通过一个共享守护进程进行身份验证，该守护进程不会命名入站，因此第二个守护进程将永远不会被静默使用。 · 确定要重置所有客户端的所有流量吗？ · 重置所有客户端流量 · 确定要重置此入站客户端的所有流量吗？ · 重置流量 · 确定要重置流量吗？ · 导出失败 · 可用 · 将要处理的账号 · 流量不足以完成整批操作。还差 · 二维码 · 重置

</details>

<a id="panel-template-16"></a>
<details>
<summary>component/trusted_devices.html</summary>

[web/html/component/trusted_devices.html](web/html/component/trusted_devices.html)

配置已保存 · 原密码 · 保存 · 管理员 · 允许关闭自动锁定 · 将有效期应用到现有设备 · 空闲后自动锁定 · 更改设备 PIN · 确认 PIN · 此设备 · 剩余天数 · 启用受信任的设备 · 信任此设备 · 已信任此设备并设置了 PIN。 · 已过期 · 信任到期时间 · 首次登录 · 最后活动时间 · 最长空闲时间（秒） · 最短空闲时间（秒） · 分钟 · 关闭自动锁定 · 当前 PIN · 面板所有者 · 代理商 · 重置设备 PIN · 撤销设备信任 · 撤销此账户的所有设备信任 · 已撤销 · 按账户名称或 ID 搜索 · 秒 · 受信任的设备 · 信任有效期（天） · 已信任 · 信任开始时间 · 代码

</details>

<a id="panel-template-17"></a>
<details>
<summary>core.html</summary>

[web/html/core.html](web/html/core.html)

取消 · 关闭 · 确定 · 下载 · 加载中... · 核心设置 · 不存在 · 添加核心 · 已安装在此主机上。 · 该主机上尚未安装这些内核： · 更多可用内核 · 后端 · 内置于VPN-UI · 全部勾选 · 该文件由面板生成。错误的修改会导致核心停止运行，其上所有客户端断线。 · 文件 · 核心未能以该配置启动。 · 面板根据入站设置生成该文件。保存修改会将该文件固定下来：此后新增的入站和客户端都不会出现在文件中，对于从该文件读取客户端列表的核心，这些客户端将无法连接，直到您恢复为默认设置为止。面板会尽力检查，并在核心无法启动时恢复原有内容，但能够启动却运行异常的配置是无法识别的。 · 该核心没有配置文件。它的状态通过内核 netlink 维护，或直接运行在面板程序内部。 · 该核心还没有入站。请先为它添加一个入站，然后再回来编辑配置。 · 已覆盖 · 恢复为默认 · 保存并应用 · 保存此覆盖，重写文件并立即重启核心？ · 高级配置编辑器 · 设置控制台 · 混淆的 WireGuard，使用 DKMS 构建 · 具有可选 IPsec 的路由器隧道 · 适用于本机客户端的 IKEv2/IPsec · 本机客户端的 L2TP/IPsec 拨入 · 电报 MTProto 代理 · AnyConnect兼容TLS VPN · OpenVPN 通过 TCP/UDP，具有 .ovpn 配置文件 · 针对旧客户端的旧版 PPTP · 内置认证服务 · 面板内置SSH网关 · SSTP 超过 HTTPS · 内核WireGuard · Xray流量路由引擎 · 已禁用 · 编辑配置 · 已启用 · 仍由 %d 入站使用。先删除它们。 · 隐藏步骤日志 · 入站 · 初始化设置 · 已安装 · IP转发 · iproute2 · 内核模块 · 系统内核 · 日志 · nftables · 尚无可用日志。 · 在此主机上安装更多内核。任何已安装的东西都保持运行不变。 · 这里没有什么可显示的。 · 安装选定的 · 选择该服务器应运行的 VPN 核心。仅安装您选择的核心，并且您可以稍后随时添加或删除核心。 Xray、RADIUS 和 SSH 内置于面板中且始终可用。 · 选择要安装的核心 · 卸载选定的 · 从此主机中删除核心。与您保留的核心共享的要求（例如，IPsec 由 L2TP 和 IKEv2 共享）保留在原处。具有入站的核心在被删除之前无法删除。 · 卸载核心 · 存在 · 加载所需的内核模块并启用IP转发。可以安全地反复运行。 · 重新运行安装程序 · 现在重新启动服务器吗？每个连接在重新启动时都会断开大约一分钟。 · 详细信息 · Xray、OpenVPN、OpenConnect、SSTP和RADIUS不受影响并继续运行。 L2TP 和 PPTP 保持离线状态，直到您重新启动。 · 稍后 · 重启后加载 · 立即重新启动 · 已安装的包 · 需要重新启动才能完成设置 · 此内核不提供 L2TP 和 PPTP 所需的 PPP/L2TP 模块。安装程序安装了一个内核，并将其设置为启动默认值。 Linux 仅在全新启动时加载全新模块，因此需要重新启动才能完成。 · 服务器正在重新启动 · 面板将无法访问约一分钟，然后自动返回。该页面将自行重新连接。 · 刷新 · 重启 · 运行设置 · 设置完成 · 安装完成，但有错误；检查失败的步骤 · 在 VPN 核心运行之前，主机需要进行一次性设置。它可以安全地在任何 Linux 发行版上运行，并且可以随时重复。 · VPN 后端尚未设置 · 设置 VPN 后端... · 与以下人员共享主机要求 · 显示步骤日志 · 错误 · 空闲（无入站） · 未安装 · 运行中 · 已停止 · 提取捆绑的守护进程 · 启用IP转发 · 设置IPsec（卡戎） · 加载内核模块 · 停止 · 各后端核心的状态和控制 · 系统/配置 · 全部取消勾选 · 卸载控制台 · 已移除核心 · 入站由您要删除的核心提供服务。选择如何处理它们： · 也删除入站 · 入站及其客户端与核心一起删除。 · 保留界内球 · 它们保留在列表中，但停止工作，直到再次安装核心。 · 这些核心仍然有入站 · 保留，因为你仍然拥有的核心需要它 · 正在删除核心... · 版本 · 已锁定 · 实时日志 · 该面板附带了一个捆绑到二进制文件中的固定、修补的 Xray 核心。不允许更改或更新核心版本。 · 重新启动所有核心

</details>

<a id="panel-template-18"></a>
<details>
<summary>form/client.html</summary>

[web/html/form/client.html](web/html/form/client.html)

评论 · 主机 · 首次使用后开始 · 期间 · 自动续订 · 到期后自动续订。(0 = 禁用)(单位: 天) · 秘密 · 外部代理 · IP 限制 · 如果数量超过设置值，则禁用入站流量。（0 = 禁用） · IP 日志 · IP 历史日志（要启用被禁用的入站流量，请清除日志） · 清除日志 · 电子邮件 · 电子邮件必须完全唯一 · 启用 · 到期时间 · 留空表示永不过期 · = 无限制（单位：GB) · 端口 · 重置流量 · 要找到你的订阅 URL，请导航到“详细信息”。此外，你可以为多个客户端使用相同的名称。 · 请提供Telegram聊天ID。（在机器人中使用'/id'命令）或（@userinfobot · 总流量 · 验证密码 · 空白 = 动态地址 · 点击获取IP · 在此帐户的导出链接中使用中继或 CDN 地址。这会更改链接，而不是服务器侦听器。保持禁用状态以使用服务器地址。 · 标签（可选），例如分公司 · MTProto代理 · 更改用户名会更改身份验证凭据。 · Telegram 聊天ID · 更改此用户名后更新每台设备上的配置。 · 客户路由器的公共 IPv4 地址。对于共享隧道上的动态地址，将其留空。 · 可选的 NaiveProxy 身份验证用户名。留空以使用帐户电子邮件。用户名在此入站中必须是唯一的。 · 每 GB 天数 · 此分销商可以创建的最小账户流量。 · 选择日期 · 已过期 · 订阅 · 密码 · 备注 · 重置 · 安全 · 使用情况 · 用户名

</details>

<a id="panel-template-19"></a>
<details>
<summary>form/inbound.html</summary>

[web/html/form/inbound.html](web/html/form/inbound.html)

启用 · 监听 · 接受 · 访问限制 · 账户 · 向客户端通告与侦听的主机或端口不同的主机或端口。 · 关闭 · 外部代理 · 一个账户可以在这里拥有多少个设备或地址，以及达到上限时会发生什么。 · 字节如何移动，以及随之而来的套接字选项和最终掩码。 · 身份 · IKE端口（UDP），标准500。自定义客户端可以使用不同的端口；每个入站可以使用自己的。 · IP 限制 · IP限制策略 · 正在收听 · 此入站的每个帐户的最大同时客户端 IP 数。 0 = 无限制。客户端自己的 IP 限制会覆盖此默认值。一个 NAT 后面的设备共享一个 IP 并计为 1，因此这限制了地址而不是设备。 · 大多数客户端使用端口1701 · 大多数客户端使用端口1723 · 已移动 · NAT-T端口 · NAT 穿越端口 (UDP)，标准 4500。在客户端和服务器之间检测到 NAT 后使用。 · 网络 · 新入站 · 尚未创建。这就是您正在输入的内容。 · 端口 · 协议 · 特定于的选项 · 配额和计费 · 拒绝 · 安全 · 独立端口 · 设置 · 嗅探 · SSTP 通过 TLS 建立 PPP 隧道；客户端通过 TLS 在此 TCP 端口上进行连接。大多数客户端使用端口 443（HTTPS 端口）。 · 存储在入站行，并且在每个协议上都相同。 · TCP和UDP是不同的传输，因此两者可以绑定相同的端口号。关（默认）：它们共享一个端口。 On：为TCP提供自己的端口。 · 此入站的地址和解析器将交给其客户端。 · 该协议用于进行身份验证的证书和机密。 · TLS，REALITY 以及此入站提供的证书。 · 传输配置 · UDP 此 AmneziaWG 接口侦听的端口。 51821 是约定，但每个 awg 入站都是其自己的接口，并且需要其自己的端口，因此其他入站必须不同。 · UDP 此 WireGuard 接口侦听的端口。 51820 是约定，但每个 wg-c 入站都是其自己的接口，并且需要其自己的端口，因此其他入站必须不同。 · 内核从连接中读取的内容来路由它。 · 这个入站的名称以及监听位置。 · 当帐户已达到其 IP 限制并且新的客户端 IP 连接时：拒绝新的客户端 IP，或接受它并断开该帐户最旧的 IP（其所有连接）。适用于此入站的每个帐户。 · 到期时间 · 上次重置 · 留空表示永不过期 · = 无限制（单位：GB) · 留空表示监听所有 IP · 每日 · 每小时 · 每月 · 从不 · 每周 · 按指定间隔自动重置流量计数器 · 流量重置 · 生效阈值 · 将此入站的每个账户限制到固定速率。限制按账户生效：每个客户各自享有该速率，而不是共享一个总额。 · 下载 · 每个账户的下载速率，单位 KB/s。0 = 不限制。 · = 从一开始就限制。(单位: GB) · 分别设置下载和上传速率。关闭时，同一速率分别限制每个方向 (不是合计总量)。 · 分别设置方向 · 速度限制 · 上传 · 每个账户的上传速率，单位 KB/s。0 = 不限制。 · 速率 · 每个账户的速率，单位 KB/s。下载和上传分别按此速率限制。0 = 不限制。 · 总流量 · 客户超过阈值后，流量按更高倍率计算。阈值以内的流量按正常计算。 · = 对全部流量生效。(单位: GB) · 流量倍率 · 倍率 · 超过阈值的流量按几倍计入客户配额。例如，2 表示 10 MB 用量按 20 MB 计算。 · TCP端口 · UDP端口 · 该服务器 · 服务器/位置 · 选择日期 · 备注

</details>

<a id="panel-template-20"></a>
<details>
<summary>form/inbound_legacy.html</summary>

[web/html/form/inbound_legacy.html](web/html/form/inbound_legacy.html)

启用 · 监听 · 接受 · 关闭 · IKE端口（UDP），标准500。自定义客户端可以使用不同的端口；每个入站可以使用自己的。 · IP 限制 · IP限制策略 · 此入站的每个帐户的最大同时客户端 IP 数。 0 = 无限制。客户端自己的 IP 限制会覆盖此默认值。一个 NAT 后面的设备共享一个 IP 并计为 1，因此这限制了地址而不是设备。 · 大多数客户端使用端口1701 · 大多数客户端使用端口1723 · NAT-T端口 · NAT 穿越端口 (UDP)，标准 4500。在客户端和服务器之间检测到 NAT 后使用。 · 端口 · 拒绝 · 独立端口 · SSTP 通过 TLS 建立 PPP 隧道；客户端通过 TLS 在此 TCP 端口上进行连接。大多数客户端使用端口 443（HTTPS 端口）。 · TCP和UDP是不同的传输，因此两者可以绑定相同的端口号。关（默认）：它们共享一个端口。 On：为TCP提供自己的端口。 · UDP 此 AmneziaWG 接口侦听的端口。 51821 是约定，但每个 awg 入站都是其自己的接口，并且需要其自己的端口，因此其他入站必须不同。 · UDP 此 WireGuard 接口侦听的端口。 51820 是约定，但每个 wg-c 入站都是其自己的接口，并且需要其自己的端口，因此其他入站必须不同。 · 当帐户已达到其 IP 限制并且新的客户端 IP 连接时：拒绝新的客户端 IP，或接受它并断开该帐户最旧的 IP（其所有连接）。适用于此入站的每个帐户。 · 到期时间 · 上次重置 · 留空表示永不过期 · = 无限制（单位：GB) · 留空表示监听所有 IP · 每日 · 每小时 · 每月 · 从不 · 每周 · 按指定间隔自动重置流量计数器 · 流量重置 · 生效阈值 · 将此入站的每个账户限制到固定速率。限制按账户生效：每个客户各自享有该速率，而不是共享一个总额。 · 下载 · 每个账户的下载速率，单位 KB/s。0 = 不限制。 · = 从一开始就限制。(单位: GB) · 分别设置下载和上传速率。关闭时，同一速率分别限制每个方向 (不是合计总量)。 · 分别设置方向 · 速度限制 · 上传 · 每个账户的上传速率，单位 KB/s。0 = 不限制。 · 速率 · 每个账户的速率，单位 KB/s。下载和上传分别按此速率限制。0 = 不限制。 · 总流量 · 客户超过阈值后，流量按更高倍率计算。阈值以内的流量按正常计算。 · = 对全部流量生效。(单位: GB) · 流量倍率 · 倍率 · 超过阈值的流量按几倍计入客户配额。例如，2 表示 10 MB 用量按 20 MB 计算。 · TCP端口 · UDP端口 · 该服务器 · 服务器/位置 · 选择日期 · 协议 · 备注

</details>

<a id="panel-template-21"></a>
<details>
<summary>form/outbound.html</summary>

[web/html/form/outbound.html](web/html/form/outbound.html)

伪装 · 客户端 · 加密 · 主机 · 无 · 电子邮件 · UUID · 版本 · 流量 · 心跳 · 接口名称 · 随机 · TCP keepalive空闲（秒） · TCP 保活间隔（秒） · TCP未确认数据超时（毫秒） · 类型 · 地址 · 间隔 · 客户 · 网络 · 端口 · 公钥 · 不使用 gRPC 头 · 最大并发数 · 最大连接数 · 行动 · 地址端口策略 · TUIC 需要一个非空 ALPN。使用h3。 · 适用于 · 数组 · 验证密码 · 权威 · BBR（自动） · 二进制数据 · Brutal 下载速度 · Brutal 上传速度 · 以逗号分隔的域规则，例如域名：example.com，完整：example.com · 并发性 · 拥堵 · 定制桌子 · CWND乘数 · 调试 · 延迟 · 延迟（毫秒） · 拨号器代理 · 禁用路径 MTU 禁用 · 下行（MB/s） · 下载速度 · ECH 配置列表 · 输入SHA256指纹（base64） · 强制使用 Brutal · 片段 · 标头定制 · 标头 DNS · 标头 DTLS 1.2 · 标头 SRTP · 标头 uTP · 标题微信视频 · 标头 WireGuard · 心跳期 · 跳跃间隔（秒） · 跳端口 · 空闲会话超时，以秒为单位。 30留空。该值必须大于5；会话库将较小的值替换为 30。 · 保持可供重用的最小空闲会话数。每个都消耗内存和连接。将默认值留空。 · 检查空闲会话的时间间隔，以秒为单位。将 30 留空。该值必须超过 5。此客户端设置不需要与服务器匹配。 · 空闲检查 · 空闲超时 · 初始化连接窗口 · 初始化连接接收 · 初始化流接收 · 初始化流窗口 · IP 被阻止 · 保持活力 · 保持生存期 · 保持存活期 · 保活间隔，以秒为单位。将核心默认值 10 留空。 · 长度 · 最大连接窗口 · 最大连接接收 · 每个帖子的最大字节数 · 最大空闲超时（秒） · 最大传入流 · 最大请求次数 · 最大可重复使用秒数 · 最大重复使用次数 · 最大发送窗口 · 最大分裂 · 最大码流接收 · 最大码流窗口 · 最小空闲时间 · 最小上传间隔（毫秒） · 原始 mKCP · mldsa65 验证 · 模式 · 多模式 · ALPN 必须与服务器匹配。除非服务器另有配置，否则使用 h3。不匹配会导致 TLS 握手失败。 · 本机模式使用 UDP 的 QUIC 数据报。 quic模式通过可靠的QUIC流承载UDP；数据包丢失可能会延迟后面的数据包。 · 无内核屯 · 不可重复使用 · 噪音 · 混淆密码 · 可选的单独的 NaiveProxy 用户名。留空以使用帐户电子邮件作为 HTTP 基本用户名。 · 为每个连接打开一个新会话，而不是重复使用空闲会话。这增加了握手，并且可以在服务器或网络设备错误地处理会话重用时提供帮助。 · 数据包 · 最大填充量 · 最小填充量 · 同行 · 渗透 · 使用 SHA256 或旧版 MD5 指纹固定 SSH 服务器主机密钥。留空以信任第一个观察到的密钥，该密钥将被记录以供以后固定。不匹配的固定密钥会拒绝连接。 · 固定的同行证书 Sha256 · QUIC拥塞控制算法。服务器必须支持；所选算法可能因方向而异。 · QUIC 参数 · 兰德范围 · 重定向 · 保留 · 旋转变压器 · 响应类型 · 路线标记 · 规则 · 使用 TLS 握手发送第一个请求以节省一次往返。第一个请求是可重播的。仅当服务器支持时才启用。 · 服务器名称指示 · 服务器 · 短ID · 单个 qtype（例如 28）或列表 /range（例如 1、3、23-24） · 字符串 · TCP 口罩 · 服务器上的账号邮箱，用于流量统计。它也是默认的 HTTP Basic 用户名。 · UDP 跳 · UDP 最大跳数间隔 · UDP 跳频间隔最小值（秒） · UDP 跳端口 · UDP 口罩 · UDP 超过 TCP · UDP继电器 · 上行链路（MB/s） · 上传速度 · 0（BBR 模式），例如 100 mbps · 0 = 默认 · 按名称验证对等证书 · Vision 预连接 · Vision 种子 · 客户端 HTTP 传输：TCP 使用 HTTP/2 over TLS； UDP 使用基于 QUIC 的 HTTP/3，并且需要有效的 UDP。服务器必须支持所选的传输。这还会更新传输和 ALPN 设置。 · 工人 · X-填充字节 · XHTTP 对象 · xudp并发 · 保留已存储的一个 · 多路复用器 · 服务名称 · 策略 · 域名 · 设置拨号器代理时忽略：拨号器代理优先并且接口从不绑定。 · 链接 · 发送通过 · SSH 服务器地址 · 安全设定 · 私钥 · 主机密钥引脚 · 密钥密码 · 密码 · SSH 端口 · 状态 · 用户名 · 标签 · 唯一标签 · 删除存储的秘密 · 从文件导入 · 选择一个文件 · 更改隧道类型会替换该隧道。每个字段都必须重新输入，包括密钥和密码，因为存储的属于以前的协议。 · 打开核心设置 · 此出站已固定到隧道的设备，因此除非您需要特定的源地址，否则请将其留空。那么它必须是隧道本身拥有的地址；其他任何内容（包括主机名）都将被忽略，隧道将按原样使用。 · 隧道状态 · 逗号分隔的项目 · 允许的 IP · 域策略 · 端点 · 共享密钥 · 密钥 · 路径 · 协议 · 重置 · 安全 · 传输

</details>

<a id="panel-template-22"></a>
<details>
<summary>form/protocol/anytls.html</summary>

[web/html/form/protocol/anytls.html](web/html/form/protocol/anytls.html)

客户端数量 · 伪装会话前几条记录的 TLS 记录大小，这是审查员无需解密任何内容即可测量的部分。每一行都是一个规则：“stop=N”在第 N 条记录之后结束填充，“N=min-max”给出记录 N 填充的大小范围（逗号将一条记录分成几条）。服务器的方案是权威方案，因此使用不同方案连接的客户端在握手期间将获得该方案。除非有原因，否则请将其留空：内置默认值是其他人使用的方案，而唯一的方案本身就是指纹。 · 每行一条规则。空并不是“无填充”：它意味着内置的默认方案，这是大多数部署应该保留的。 · 填充方案 · 密码 · 客户 · 电子邮件 · AnyTLS 需要 TLS 加密。 A 明文侦听器仅适用于受信任的 TLS 终止符后面。将其直接暴露在互联网上可以消除加密和伪装。 · Clash 和 mihomo 不会导出此不受支持的 AnyTLS 组合。对于这些客户端，将 TCP 与 TLS 结合使用。兼容的客户端仍然可以使用原始订阅。 · 此入站未执行 TLS

</details>

<a id="panel-template-23"></a>
<details>
<summary>form/protocol/awg.html</summary>

[web/html/form/protocol/awg.html](web/html/form/protocol/awg.html)

主机 · 接受 · 允许连接的客户端相互访问 · 同时到达其他入站的客户端（两个入站都必须启用此功能） · 备用端点（中继/CDN 主机：端口）写入生成的客户端配置和 QR，而不是该服务器的地址。客户拨打第一个有效的电话。停止使用面板主机。 · 保存时自动分配 · 自动管理的连续块。随着客户的添加而自动增长。 · 客户端到客户端 · 交叉入站 · DPI 混淆参数。这些必须在客户端上匹配，生成的配置和 QR 会自动嵌入客户端，因此您很少需要接触它们。魔术标头 (H1-H4) 由服务器铸造。 · 外部代理 · IP范围 · 预共享密钥 · 拒绝 · 服务器公钥 · 用户限制 · 用户限制策略 · 当帐户已达到其设备限制并且另一台设备连接时：拒绝新设备，或接受它并断开该帐户最旧的设备的连接。 · 端口 · 可选的额外对称保护。服务器为每个帐户生成一个预共享密钥；无需手动钥匙。 · 每个帐户的设备插槽。每个插槽都有自己的密钥、配置和隧道 IP。在每个设备上使用单独的配置；重用一个配置共享一个插槽。 · AmneziaWG 握手之前发送的垃圾数据包数量。 · 初始握手数据包中添加了垃圾数据。 · 握手响应中添加了垃圾数据。 · 服务器生成的 cookie 数据包标头。 · 服务器生成的用于初始握手的标头。 · 服务器生成的握手响应标头。 · 服务器生成的传输数据包标头。 · 最大垃圾数据包大小（以字节为单位）。 · 最小垃圾数据包大小（以字节为单位）。 · 服务器公钥是在保存入站时自动生成的。 · 备注

</details>

<a id="panel-template-24"></a>
<details>
<summary>form/protocol/dokodemo.html</summary>

[web/html/form/protocol/dokodemo.html](web/html/form/protocol/dokodemo.html)

目标端口 · 网络 · 端口 · 端口映射 · 目标地址 · 跟随重定向

</details>

<a id="panel-template-25"></a>
<details>
<summary>form/protocol/gre.html</summary>

[web/html/form/protocol/gre.html](web/html/form/protocol/gre.html)

0 = 内核默认值 · 允许连接的客户端相互访问 · 允许未加密 · 还接受封装在 UDP (FOU) 中的 GRE，适用于 NAT 后面无法通过协议 47 的对等点。仅限 LINUX 和 OPENWRT：MikroTik、Cisco 和 Keenetic 不实现 FOU，这就是为什么它与 IPsec 交换机分开而不是与其捆绑在一起的原因。不使用它的对等点不受影响。要求在帐户中填写对等方的公共 IP：留空的对等方（动态）始终通过普通 GRE 提供服务，因为 UDP 包装的流量不携带服务器可以从中获悉不断变化的地址的任何内容。 · 同时到达其他入站的客户端（两个入站都必须启用此功能） · 保存时自动分配 · 自动管理的连续块。随着客户的添加而自动增长。 · 客户端到客户端 · 交叉入站 · FOU端口 · IP范围 · IPsec PSK · 继续接受没有 IPsec 到达的隧道。关闭此功能以要求加密：然后丢弃裸协议 47 数据包，因此任何仍配置为普通 GRE 的路由器都会停止工作。在迁移现有客户时将其保留。 · 保留为 0 让内核选择，这几乎总是正确的：正确的值因模式而异（对于普通 GRE 为 1476，在 FOU 或 IPsec 下较少）并且内核已经知道适用哪一个。 GRE 不协商 MTU，因此如果您覆盖它，也要在路由器上设置它。 · 封装报文的外层TTL。 · 对等路由器 · UDP封装 · FOU侦听器绑定的UDP端口。必须与对等方上的 encap-dport 匹配。 · 用户限制 · 在面板的共享 strongSwan 守护进程上将隧道包装在 IPsec（ESP 传输模式）中。在路由器上，这是一个 IPsec 对等点以及隧道=no 的 GRE 协议策略。 · 每个帐户允许的对等路由器。每一个都使用一个隧道地址。在客户端帐户上配置每个对等点的公共 IP。零预留16个槽位；最多 64。 · 用于路由器身份验证的预共享密钥。自动生成密钥；如果您需要不同的密钥，请更换它。 · FOU（UDP封装） · IPsec 预共享密钥 · IPsec

</details>

<a id="panel-template-26"></a>
<details>
<summary>form/protocol/http.html</summary>

[web/html/form/protocol/http.html](web/html/form/protocol/http.html)

允许透明 · 密码 · 用户名

</details>

<a id="panel-template-27"></a>
<details>
<summary>form/protocol/hysteria.html</summary>

[web/html/form/protocol/hysteria.html](web/html/form/protocol/hysteria.html)

客户端数量 · 授权 · 客户 · 电子邮件 · 版本

</details>

<a id="panel-template-28"></a>
<details>
<summary>form/protocol/ikev2.html</summary>

[web/html/form/protocol/ikev2.html](web/html/form/protocol/ikev2.html)

主机 · 无 · 接受 · 在导出的凭据和帐户信息中通告备用服务器地址（中继/端口转发主机），而不是面板主机。每个端点添加一个条目。 · 允许连接的客户端相互访问 · 同时到达其他入站的客户端（两个入站都必须启用此功能） · 保存时自动分配 · 认证方式 · 自动管理的连续块（​​10.6.x）。随着客户的添加而自动增长。 · 证书来源 · 客户端到客户端 · 内容 · 交叉入站 · EAP-MSCHAPv2（用户名/密码） · 外部代理 · 生成 · 生成自签名证书 · 客户端如何进行身份验证。 EAP-MSCHAPv2 使用每个帐户的用户名/密码。 PSK 对每个人使用一个共享秘密。 EAP-TLS 需要每个设备都有一个客户端证书。 · IP范围 · 相互证书（EAP-TLS） · 路径 · PSK（共享密钥） · 拒绝 · TLS 证书 · 用户限制 · 用户限制策略 · 当帐户已达到其设备限制并且另一台设备连接时：拒绝新设备，或接受它并断开该帐户最旧的设备的连接。 · 端口 · 证书 · 自动检测服务器 IP · 证书路径 · 关键路径 · 服务器地址（SAN） · 服务器证书 · 服务器密钥 · 所有客户的共享秘密 · 每个帐户的最大同时设备数，每个都有自己的隧道 IP。默认 10 个，最多 64 个。零为每个帐户保留 16 个 IP 地址，并不意味着无限制。 · 使用面板的 TLS 证书路径 · 所有设备都使用相同的预共享密钥。此入站有一个帐户拥有路由、流量配额和设备限制。正常编辑该帐户；设备不输入单独的用户名或密码。 · PSK 对每台设备使用一个共享密钥 · 已过期 · 自签名 · 预共享密钥 · 备注

</details>

<a id="panel-template-29"></a>
<details>
<summary>form/protocol/l2tp.html</summary>

[web/html/form/protocol/l2tp.html](web/html/form/protocol/l2tp.html)

主机 · 接受 · 在导出的凭据和帐户信息中通告备用服务器地址（中继/端口转发主机），而不是面板主机。每个端点添加一个条目。 · 允许客户端在没有 IPsec 加密的情况下进行连接（端口 1701 上的原始 L2TP） · 允许连接的客户端相互访问 · 允许原始（无 PSK） · 同时到达其他入站的客户端（两个入站都必须启用此功能） · 客户端到客户端 · 交叉入站 · 外部代理 · IP范围 · IPsec PSK · 拒绝 · 用户限制 · 用户限制策略 · 当帐户已达到其设备限制并且另一台设备连接时：拒绝新设备，或接受它并断开该帐户最旧的设备的连接。 · 端口 · 留空以自动分配范围。当当前范围已满时，将添加新范围。 · 每个帐户的最大同时设备数，每个都有自己的隧道 IP。默认 10 个，最多 64 个。零为每个帐户保留 16 个 IP 地址，并不意味着无限制。 · IPsec · 预共享密钥 · 备注

</details>

<a id="panel-template-30"></a>
<details>
<summary>form/protocol/mtproto.html</summary>

[web/html/form/protocol/mtproto.html](web/html/form/protocol/mtproto.html)

主机 · 备用端点（中继/CDN 主机：端口）写入每个帐户的 tg:// 链接，而不是该服务器的地址。拥有自己的外部代理集的帐户使用该代理而不是该代理。停止使用面板主机。 · 外部代理 · 端口 · 只有流量经过 Telegram 中间代理中继，广告标签才会计数，而这条路径属于代理进程本身。只要设置了标签，该入站上的所有账户都会直接从本服务器出站，你的出站路由规则对它们全部无效。Telegram 会用本服务器的出站 IP 和端口派生中间代理会话密钥，因此把这些流量送进 Xray 会改变端口并导致握手失败。清空广告标签即可让该入站经由 Xray 路由。 · 广告标签会关闭该入站的 Xray 路由 · 经典模式 · 最初的混淆传输（密钥无前缀）。兼容性最好，但也最容易被 DPI 识别。关闭后代理将拒绝普通密钥。 · 安全模式 (dd) · 随机填充模式（密钥 dd 前缀）。隐藏数据包长度特征，规避 DPI。 · 伪装 TLS 模式 (ee) · 伪装 TLS（密钥 ee 前缀）：流量看起来像访问下方域名的普通 HTTPS 会话，是抗封锁能力最强的模式。 · 伪装 TLS 域名 · 伪装 TLS 链接所模仿的域名，会编码进该入站的每个 ee 密钥。请选择一个真实可访问、看起来合理且未被封锁的 HTTPS 站点。修改它会使已经发出的 ee 链接失效。 · 用户限制 · 每个账户同时在线的客户端 IP 上限，由代理自身执行（超出的连接会被拒绝）。默认值为 10；0 并非不限制，而是允许 16 个。NAT 后共用同一 IP 的多台设备算作一个。 · 备注

</details>

<a id="panel-template-31"></a>
<details>
<summary>form/protocol/naive.html</summary>

[web/html/form/protocol/naive.html](web/html/form/protocol/naive.html)

客户端数量 · 404未找到 · 此服务器上的目录，用作静态站点。它需要一个index.html，或者根路径返回一个目录列表，而真正的网站不会这样做。目录中的所有内容都是公开可读的，因此请勿将其指向您不会发布的任何内容。 · 目录 · 固定字符串 · 化装舞会 · 网络 · 密码 · 响应正文 · 逐字返回每个路径，因此整个站点是一页。作为快速占位符很好，但作为伪装很弱：用相同字节回答每个 URL 的主机很容易被发现。 · 反向代理 · 静态文件 · TCP、UDP（两者） · 要中继的站点。选择一个适合该服务器的主机名、加载速度快并且本身不会在您的用户所在位置被阻止的选项：每个未经身份验证的请求（包括审查员的请求）都会从中实时获取。请求是从该服务器发出的，因此其地址就是上游站点看到的地址。 · 类型 · 上游URL · 用户名 · 未经身份验证的访问者会得到什么。 404 返回简单的 Not Found。静态文件提供该服务器磁盘上的目录。反向代理获取真实站点并转发它，这是最有说服力的选项，如果您有要指向的站点，也是可以选择的选项。固定字符串为每条路径返回一个固定体。 · 听者说的是哪个 HTTP 版本。 TCP 通过 TLS 为 HTTP/2 提供服务，这是天真的客户端默认使用的内容，并且可以在任何地方混合使用。 UDP 比 QUIC 为 HTTP/3 提供服务：在有损路径上速度更快，但某些网络会直接限制或阻止 UDP/443。两者都提供服务可以让客户自行选择。 · 客户 · 电子邮件 · NaiveProxy 使用 HTTP 基本身份验证。 Base64 编码不是加密。 A 明文监听器仅属于受信任的 TLS 终止符之后；将其暴露在互联网上会泄露帐户密码。 · 如果没有 TLS，每个帐户密码都会以明文形式发送

</details>

<a id="panel-template-32"></a>
<details>
<summary>form/protocol/openconnect.html</summary>

[web/html/form/protocol/openconnect.html](web/html/form/protocol/openconnect.html)

主机 · 无 · 接受 · 在导出的凭据和帐户信息中通告备用服务器地址（中继/端口转发主机），而不是面板主机。每个端点添加一个条目。 · 允许连接的客户端相互访问 · 同时到达其他入站的客户端（两个入站都必须启用此功能） · 保存时自动分配 · 自动管理的连续块（​​10.4.x）。随着客户的添加而自动增长。 · 证书来源 · 客户端到客户端 · 内容 · 交叉入站 · 外部代理 · 生成自签名证书 · IP范围 · 路径 · 拒绝 · TLS 证书 · 用户限制 · 用户限制策略 · 当帐户已达到其设备限制并且另一台设备连接时：拒绝新设备，或接受它并断开该帐户最旧的设备的连接。 · 端口 · 证书 · 证书路径 · 关键路径 · 服务器证书 · 服务器密钥 · 每个帐户的最大同时设备数，每个都有自己的隧道 IP。默认 10 个，最多 64 个。零为每个帐户保留 16 个 IP 地址，并不意味着无限制。 · 使用面板的 TLS 证书路径 · 已过期 · 自签名 · 备注

</details>

<a id="panel-template-33"></a>
<details>
<summary>form/protocol/openvpn.html</summary>

[web/html/form/protocol/openvpn.html](web/html/form/protocol/openvpn.html)

主机 · 接受 · AEAD，现代 · 所有设备 · 允许连接的客户端相互访问 · 同时到达其他入站的客户端（两个入站都必须启用此功能） · 保存时自动分配 · CBC，旧版 · 证书来源 · 证书 · 客户端配置 · 客户端到客户端 · 内容 · 内容：粘贴或生成面板中存储的PEM。文件路径：将 OpenVPN 指向服务器上已有的现有证书文件 - 不会生成或写入任何内容。 · 交叉入站 · 定制 · 外部代理 · 文件路径 · 友好名称 · 生成自签名CA · IP范围 · OpenVPN Connect 中导入的配置文件显示的名称，以 `setenv FRIENDLY_NAME` 形式写入 .ovpn。留空以忽略它，应用程序将回退到文件名。 · 新设备 · 旧设备 · 拒绝 · TCP 配置（.ovpn） · UDP 配置（.ovpn） · 用户限制 · 用户限制策略 · 当帐户已达到其设备限制并且另一台设备连接时：拒绝新设备，或接受它并断开该帐户最旧的设备的连接。 · 将 TLS 控制通道封装在预共享密钥中，从而对探测器隐藏握手。可选：将其关闭，无需钥匙。在实时入站中更改此设置意味着每个客户端都必须重新导入其配置文件。 · 端口 · 自动生成 · 从 CA 自动生成 · 自动管理的地址块。 UDP 使用 10.2.x，TCP 使用相应的 10.3.x 范围。该块随着客户端的添加而增长。 · CA 证书文件 · CA 密钥 · 模式 · 服务器证书 · 服务器证书文件 · 服务器密钥 · 服务器密钥文件 · 每个帐户的最大同时设备数，每个都有自己的隧道 IP。默认 10 个，最多 64 个。零为每个帐户保留 16 个 IP 地址，并不意味着无限制。 · TLS-加密密钥文件 · CA证书 · tls-crypt 密钥 · 备注

</details>

<a id="panel-template-34"></a>
<details>
<summary>form/protocol/pptp.html</summary>

[web/html/form/protocol/pptp.html](web/html/form/protocol/pptp.html)

主机 · 接受 · 在导出的凭据和帐户信息中通告备用服务器地址（中继/端口转发主机），而不是面板主机。每个端点添加一个条目。 · 允许连接的客户端相互访问 · 同时到达其他入站的客户端（两个入站都必须启用此功能） · 客户端到客户端 · 交叉入站 · 外部代理 · IP范围 · 拒绝 · 用户限制 · 用户限制策略 · 当帐户已达到其设备限制并且另一台设备连接时：拒绝新设备，或接受它并断开该帐户最旧的设备的连接。 · 端口 · 留空以自动分配范围。当当前范围已满时，将添加新范围。 · 每个帐户的最大同时设备数，每个都有自己的隧道 IP。默认 10 个，最多 64 个。零为每个帐户保留 16 个 IP 地址，并不意味着无限制。 · 备注

</details>

<a id="panel-template-35"></a>
<details>
<summary>form/protocol/shadowsocks.html</summary>

[web/html/form/protocol/shadowsocks.html](web/html/form/protocol/shadowsocks.html)

加密 · 客户端数量 · 密码 · 客户 · 电子邮件 · 网络 · 重置

</details>

<a id="panel-template-36"></a>
<details>
<summary>form/protocol/socks.html</summary>

[web/html/form/protocol/socks.html](web/html/form/protocol/socks.html)

启用 · 密码 · 用户名

</details>

<a id="panel-template-37"></a>
<details>
<summary>form/protocol/ssh.html</summary>

[web/html/form/protocol/ssh.html](web/html/form/protocol/ssh.html)

主机 · 接受 · 替代端点（中继/CDN 主机：端口）写入生成的客户端配置而不是该服务器的地址。停止使用面板主机。 · 外部代理 · IP 限制 · IP限制策略 · 拒绝 · 当帐户已达到其 IP 限制并且新的客户端 IP 连接时：拒绝新的客户端 IP，或接受它并断开该帐户最旧的 IP（其所有会话）的连接。 · 端口 · 每个帐户最大同时源 IP：默认 10，最大 64，零无限制。一个 NAT 后面的设备算作一个 IP。在限制时，拒绝新的 IP 或驱逐最旧的 IP。 · 备注

</details>

<a id="panel-template-38"></a>
<details>
<summary>form/protocol/sstp.html</summary>

[web/html/form/protocol/sstp.html](web/html/form/protocol/sstp.html)

主机 · 无 · 接受 · 在导出的凭据和帐户信息中通告备用服务器地址（中继/端口转发主机），而不是面板主机。每个端点添加一个条目。 · 允许连接的客户端相互访问 · 同时到达其他入站的客户端（两个入站都必须启用此功能） · 保存时自动分配 · 自动管理的连续块（10.5.x）。随着客户的添加而自动增长。 · 证书来源 · 客户端到客户端 · 内容 · 交叉入站 · 外部代理 · 生成自签名证书 · IP范围 · 路径 · 拒绝 · TLS 证书 · 用户限制 · 用户限制策略 · 当帐户已达到其设备限制并且另一台设备连接时：拒绝新设备，或接受它并断开该帐户最旧的设备的连接。 · 端口 · 证书 · 证书路径 · 关键路径 · 服务器证书 · 服务器密钥 · 每个帐户的最大同时设备数，每个都有自己的隧道 IP。默认 10 个，最多 64 个。零为每个帐户保留 16 个 IP 地址，并不意味着无限制。 · 使用面板的 TLS 证书路径 · 已过期 · 自签名 · 备注

</details>

<a id="panel-template-39"></a>
<details>
<summary>form/protocol/trojan.html</summary>

[web/html/form/protocol/trojan.html](web/html/form/protocol/trojan.html)

客户端数量 · 密码 · 客户 · 电子邮件 · 后备措施 · 路径

</details>

<a id="panel-template-40"></a>
<details>
<summary>form/protocol/tuic.html</summary>

[web/html/form/protocol/tuic.html](web/html/form/protocol/tuic.html)

客户端数量 · UUID · 0-RTT握手 · 认证超时 · 拥塞控制 · 心跳 · 新打开的连接在服务器丢弃它之前可以保持未经身份验证的时间多长时间。简短是好的：它可以阻止未经身份验证的对等方保持 QUIC 状态打开。仅当非常慢路径上的客户端在完成身份验证之前断开连接时才提高该值。 · 空闲连接上keepalive数据包之间的时间间隔。这些可以使 NAT 或防火墙映射保持活动状态，这样空闲的隧道就不会悄无声息地消失。较低的值在激进的 NAT 后面更加稳健，并且会花费更多的电池和流量。 · 密码 · 此侦听器的 QUIC 拥塞控制器。 BBR 通常会在有损或长距离路径上获胜，因为它会根据测量的带宽进行调整，而不是在每个丢失的数据包上进行回退，这就是 TUIC 值得使用的首要原因。 Cubic 是安全的、易于理解的默认值，并且与网络的 TCP 流的功能相匹配。新的 Reno 更旧、更温和，主要在 BBR 挤占小链路上的其他流量时有用。 · 秒 · UDP 超时 · 客户 · 电子邮件 · UDP 关联的服务器端空闲超时。留出足够的时间进行空闲游戏或语音会话。 · 允许返回的客户端使用打开数据包发送其第一个请求。这节省了一次往返，但第一个请求是可重播的。仅当客户端支持时才启用。 · 客户端必须将 ALPN 设置为 h3 · TUIC 需要 ALPN 中的 h3。生成的链接已经包含它。手动输入配置文件时，设置此值以避免 TLS 握手失败。

</details>

<a id="panel-template-41"></a>
<details>
<summary>form/protocol/tun.html</summary>

[web/html/form/protocol/tun.html](web/html/form/protocol/tun.html)

接口名称 · MTU IPv4 · 汽车 · 自动出站 · 自动路由表 · DNS服务器 · 网关 · 最大传输单元。数据包的最大大小。默认值为 1500 · TUN 接口的名称。默认值为 'xray0' · 用户级别 · 通过此入站的所有连接都将使用此用户级别。默认值为 0

</details>

<a id="panel-template-42"></a>
<details>
<summary>form/protocol/vless.html</summary>

[web/html/form/protocol/vless.html](web/html/form/protocol/vless.html)

加密 · 无 · 客户端数量 · 清除 · 流量 · 获取新密钥 · ML-KEM-768（后量子） · 随机 · 重置 · VLESS over TLS 或 TCP 传输上的 REALITY 需要 xtls-rprx-vision。对于任何其他传输，请将其保留为“无”。 · X25519（非后量子） · 客户 · 客户设置 · 适用于该入站上所有账户的协议设置。 · 电子邮件 · 后备措施 · Vision 种子 · 安全设定 · 路径

</details>

<a id="panel-template-43"></a>
<details>
<summary>form/protocol/vmess.html</summary>

[web/html/form/protocol/vmess.html](web/html/form/protocol/vmess.html)

客户端数量 · 客户 · 电子邮件 · 安全

</details>

<a id="panel-template-44"></a>
<details>
<summary>form/protocol/wgc.html</summary>

[web/html/form/protocol/wgc.html](web/html/form/protocol/wgc.html)

主机 · 接受 · 允许连接的客户端相互访问 · 同时到达其他入站的客户端（两个入站都必须启用此功能） · 备用端点（中继/CDN 主机：端口）写入生成的客户端配置和 QR，而不是该服务器的地址。客户拨打第一个有效的电话。停止使用面板主机。 · 保存时自动分配 · 自动管理的连续块（​​10.7.x）。随着客户的添加而自动增长。 · 客户端到客户端 · 交叉入站 · 外部代理 · IP范围 · 预共享密钥 · 拒绝 · 服务器公钥 · 用户限制 · 用户限制策略 · 当帐户已达到其设备限制并且另一台设备连接时：拒绝新设备，或接受它并断开该帐户最旧的设备的连接。 · 端口 · 可选的额外对称保护。服务器为每个帐户生成一个预共享密钥；无需手动钥匙。 · 每个帐户的设备插槽。每个插槽都有自己的密钥、配置和隧道 IP。在每个设备上使用单独的配置；重用一个配置共享一个插槽。 · 服务器公钥是在保存入站时自动生成的。 · 备注

</details>

<a id="panel-template-45"></a>
<details>
<summary>form/protocol/wireguard.html</summary>

[web/html/form/protocol/wireguard.html](web/html/form/protocol/wireguard.html)

保持活力 · 无内核屯 · 同行 · 允许的 IP · 客户端网络 · 客户端隧道地址所在的地址池。其首个地址属于该入站本身，因此一个 /24 可服务 253 台设备。 · 每客户端设备数 · 每个账号获得多少组密钥对。两台 WireGuard 设备无法共用一组。 · Xray 不会按 WireGuard peer 报告流量，因此该入站上的客户端不会累计用量：配额永远不会用完，也永远不会显示在线。到期、启用开关和删除均可正常工作。 · 共享密钥 · 公钥 · 密钥 · 重置

</details>

<a id="panel-template-46"></a>
<details>
<summary>form/protocol_legacy/awg.html</summary>

[web/html/form/protocol_legacy/awg.html](web/html/form/protocol_legacy/awg.html)

主机 · 接受 · 允许连接的客户端相互访问 · 同时到达其他入站的客户端（两个入站都必须启用此功能） · 备用端点（中继/CDN 主机：端口）写入生成的客户端配置和 QR，而不是该服务器的地址。客户拨打第一个有效的电话。停止使用面板主机。 · 保存时自动分配 · 自动管理的连续块。随着客户的添加而自动增长。 · 客户端到客户端 · 交叉入站 · DPI 混淆参数。这些必须在客户端上匹配，生成的配置和 QR 会自动嵌入客户端，因此您很少需要接触它们。魔术标头 (H1-H4) 由服务器铸造。 · 外部代理 · IP范围 · 预共享密钥 · 拒绝 · 服务器公钥 · 用户限制 · 用户限制策略 · 当帐户已达到其设备限制并且另一台设备连接时：拒绝新设备，或接受它并断开该帐户最旧的设备的连接。 · 端口 · 可选的额外对称保护。服务器为每个帐户生成一个预共享密钥；无需手动钥匙。 · 每个帐户的设备插槽。每个插槽都有自己的密钥、配置和隧道 IP。在每个设备上使用单独的配置；重用一个配置共享一个插槽。 · AmneziaWG 握手之前发送的垃圾数据包数量。 · 初始握手数据包中添加了垃圾数据。 · 握手响应中添加了垃圾数据。 · 服务器生成的 cookie 数据包标头。 · 服务器生成的用于初始握手的标头。 · 服务器生成的握手响应标头。 · 服务器生成的传输数据包标头。 · 最大垃圾数据包大小（以字节为单位）。 · 最小垃圾数据包大小（以字节为单位）。 · 服务器公钥是在保存入站时自动生成的。 · 备注

</details>

<a id="panel-template-47"></a>
<details>
<summary>form/protocol_legacy/gre.html</summary>

[web/html/form/protocol_legacy/gre.html](web/html/form/protocol_legacy/gre.html)

0 = 内核默认值 · 允许连接的客户端相互访问 · 允许未加密 · 还接受封装在 UDP (FOU) 中的 GRE，适用于 NAT 后面无法通过协议 47 的对等点。仅限 LINUX 和 OPENWRT：MikroTik、Cisco 和 Keenetic 不实现 FOU，这就是为什么它与 IPsec 交换机分开而不是与其捆绑在一起的原因。不使用它的对等点不受影响。要求在帐户中填写对等方的公共 IP：留空的对等方（动态）始终通过普通 GRE 提供服务，因为 UDP 包装的流量不携带服务器可以从中获悉不断变化的地址的任何内容。 · 同时到达其他入站的客户端（两个入站都必须启用此功能） · 保存时自动分配 · 自动管理的连续块。随着客户的添加而自动增长。 · 客户端到客户端 · 交叉入站 · FOU端口 · IP范围 · IPsec PSK · 继续接受没有 IPsec 到达的隧道。关闭此功能以要求加密：然后丢弃裸协议 47 数据包，因此任何仍配置为普通 GRE 的路由器都会停止工作。在迁移现有客户时将其保留。 · 保留为 0 让内核选择，这几乎总是正确的：正确的值因模式而异（对于普通 GRE 为 1476，在 FOU 或 IPsec 下较少）并且内核已经知道适用哪一个。 GRE 不协商 MTU，因此如果您覆盖它，也要在路由器上设置它。 · 封装报文的外层TTL。 · 对等路由器 · UDP封装 · FOU侦听器绑定的UDP端口。必须与对等方上的 encap-dport 匹配。 · 用户限制 · 在面板的共享 strongSwan 守护进程上将隧道包装在 IPsec（ESP 传输模式）中。在路由器上，这是一个 IPsec 对等点以及隧道=no 的 GRE 协议策略。 · 每个帐户允许的对等路由器。每一个都使用一个隧道地址。在客户端帐户上配置每个对等点的公共 IP。零预留16个槽位；最多 64。 · 用于路由器身份验证的预共享密钥。自动生成密钥；如果您需要不同的密钥，请更换它。 · FOU（UDP封装） · IPsec 预共享密钥 · IPsec

</details>

<a id="panel-template-48"></a>
<details>
<summary>form/protocol_legacy/ikev2.html</summary>

[web/html/form/protocol_legacy/ikev2.html](web/html/form/protocol_legacy/ikev2.html)

主机 · 无 · 接受 · 在导出的凭据和帐户信息中通告备用服务器地址（中继/端口转发主机），而不是面板主机。每个端点添加一个条目。 · 允许连接的客户端相互访问 · 同时到达其他入站的客户端（两个入站都必须启用此功能） · 保存时自动分配 · 认证方式 · 自动管理的连续块（​​10.6.x）。随着客户的添加而自动增长。 · 证书来源 · 客户端到客户端 · 内容 · 交叉入站 · EAP-MSCHAPv2（用户名/密码） · 外部代理 · 生成 · 生成自签名证书 · 客户端如何进行身份验证。 EAP-MSCHAPv2 使用每个帐户的用户名/密码。 PSK 对每个人使用一个共享秘密。 EAP-TLS 需要每个设备都有一个客户端证书。 · IP范围 · 相互证书（EAP-TLS） · 路径 · PSK（共享密钥） · 拒绝 · TLS 证书 · 用户限制 · 用户限制策略 · 当帐户已达到其设备限制并且另一台设备连接时：拒绝新设备，或接受它并断开该帐户最旧的设备的连接。 · 端口 · 证书 · 自动检测服务器 IP · 证书路径 · 关键路径 · 服务器地址（SAN） · 服务器证书 · 服务器密钥 · 所有客户的共享秘密 · 每个帐户的最大同时设备数，每个都有自己的隧道 IP。默认 10 个，最多 64 个。零为每个帐户保留 16 个 IP 地址，并不意味着无限制。 · 使用面板的 TLS 证书路径 · 所有设备都使用相同的预共享密钥。此入站有一个帐户拥有路由、流量配额和设备限制。正常编辑该帐户；设备不输入单独的用户名或密码。 · PSK 对每台设备使用一个共享密钥 · 已过期 · 自签名 · 预共享密钥 · 备注

</details>

<a id="panel-template-49"></a>
<details>
<summary>form/protocol_legacy/l2tp.html</summary>

[web/html/form/protocol_legacy/l2tp.html](web/html/form/protocol_legacy/l2tp.html)

主机 · 接受 · 在导出的凭据和帐户信息中通告备用服务器地址（中继/端口转发主机），而不是面板主机。每个端点添加一个条目。 · 允许客户端在没有 IPsec 加密的情况下进行连接（端口 1701 上的原始 L2TP） · 允许连接的客户端相互访问 · 允许原始（无 PSK） · 同时到达其他入站的客户端（两个入站都必须启用此功能） · 客户端到客户端 · 交叉入站 · 外部代理 · IP范围 · IPsec PSK · 拒绝 · 用户限制 · 用户限制策略 · 当帐户已达到其设备限制并且另一台设备连接时：拒绝新设备，或接受它并断开该帐户最旧的设备的连接。 · 端口 · 留空以自动分配范围。当当前范围已满时，将添加新范围。 · 每个帐户的最大同时设备数，每个都有自己的隧道 IP。默认 10 个，最多 64 个。零为每个帐户保留 16 个 IP 地址，并不意味着无限制。 · IPsec · 预共享密钥 · 备注

</details>

<a id="panel-template-50"></a>
<details>
<summary>form/protocol_legacy/mtproto.html</summary>

[web/html/form/protocol_legacy/mtproto.html](web/html/form/protocol_legacy/mtproto.html)

主机 · 备用端点（中继/CDN 主机：端口）写入每个帐户的 tg:// 链接，而不是该服务器的地址。拥有自己的外部代理集的帐户使用该代理而不是该代理。停止使用面板主机。 · 外部代理 · 端口 · 只有流量经过 Telegram 中间代理中继，广告标签才会计数，而这条路径属于代理进程本身。只要设置了标签，该入站上的所有账户都会直接从本服务器出站，你的出站路由规则对它们全部无效。Telegram 会用本服务器的出站 IP 和端口派生中间代理会话密钥，因此把这些流量送进 Xray 会改变端口并导致握手失败。清空广告标签即可让该入站经由 Xray 路由。 · 广告标签会关闭该入站的 Xray 路由 · 经典模式 · 最初的混淆传输（密钥无前缀）。兼容性最好，但也最容易被 DPI 识别。关闭后代理将拒绝普通密钥。 · 安全模式 (dd) · 随机填充模式（密钥 dd 前缀）。隐藏数据包长度特征，规避 DPI。 · 伪装 TLS 模式 (ee) · 伪装 TLS（密钥 ee 前缀）：流量看起来像访问下方域名的普通 HTTPS 会话，是抗封锁能力最强的模式。 · 伪装 TLS 域名 · 伪装 TLS 链接所模仿的域名，会编码进该入站的每个 ee 密钥。请选择一个真实可访问、看起来合理且未被封锁的 HTTPS 站点。修改它会使已经发出的 ee 链接失效。 · 用户限制 · 每个账户同时在线的客户端 IP 上限，由代理自身执行（超出的连接会被拒绝）。默认值为 10；0 并非不限制，而是允许 16 个。NAT 后共用同一 IP 的多台设备算作一个。 · 备注

</details>

<a id="panel-template-51"></a>
<details>
<summary>form/protocol_legacy/openconnect.html</summary>

[web/html/form/protocol_legacy/openconnect.html](web/html/form/protocol_legacy/openconnect.html)

主机 · 无 · 接受 · 在导出的凭据和帐户信息中通告备用服务器地址（中继/端口转发主机），而不是面板主机。每个端点添加一个条目。 · 允许连接的客户端相互访问 · 同时到达其他入站的客户端（两个入站都必须启用此功能） · 保存时自动分配 · 自动管理的连续块（​​10.4.x）。随着客户的添加而自动增长。 · 证书来源 · 客户端到客户端 · 内容 · 交叉入站 · 外部代理 · 生成自签名证书 · IP范围 · 路径 · 拒绝 · TLS 证书 · 用户限制 · 用户限制策略 · 当帐户已达到其设备限制并且另一台设备连接时：拒绝新设备，或接受它并断开该帐户最旧的设备的连接。 · 端口 · 证书 · 证书路径 · 关键路径 · 服务器证书 · 服务器密钥 · 每个帐户的最大同时设备数，每个都有自己的隧道 IP。默认 10 个，最多 64 个。零为每个帐户保留 16 个 IP 地址，并不意味着无限制。 · 使用面板的 TLS 证书路径 · 已过期 · 自签名 · 备注

</details>

<a id="panel-template-52"></a>
<details>
<summary>form/protocol_legacy/openvpn.html</summary>

[web/html/form/protocol_legacy/openvpn.html](web/html/form/protocol_legacy/openvpn.html)

主机 · 接受 · 所有设备 · 允许连接的客户端相互访问 · 同时到达其他入站的客户端（两个入站都必须启用此功能） · 保存时自动分配 · 证书来源 · 证书 · 客户端配置 · 客户端到客户端 · 内容 · 内容：粘贴或生成面板中存储的PEM。文件路径：将 OpenVPN 指向服务器上已有的现有证书文件 - 不会生成或写入任何内容。 · 交叉入站 · 定制 · 外部代理 · 文件路径 · 友好名称 · 生成自签名CA · IP范围 · OpenVPN Connect 中导入的配置文件显示的名称，以 `setenv FRIENDLY_NAME` 形式写入 .ovpn。留空以忽略它，应用程序将回退到文件名。 · 新设备 · 旧设备 · 拒绝 · TCP 配置（.ovpn） · UDP 配置（.ovpn） · 用户限制 · 用户限制策略 · 当帐户已达到其设备限制并且另一台设备连接时：拒绝新设备，或接受它并断开该帐户最旧的设备的连接。 · 将 TLS 控制通道封装在预共享密钥中，从而对探测器隐藏握手。可选：将其关闭，无需钥匙。在实时入站中更改此设置意味着每个客户端都必须重新导入其配置文件。 · 端口 · AEAD — 现代 · 自动生成 · 从 CA 自动生成 · 自动管理的地址块。 UDP 使用 10.2.x，TCP 使用相应的 10.3.x 范围。该块随着客户端的添加而增长。 · CA 证书文件 · CA 密钥 · CBC — 旧版 · 模式 · 服务器证书 · 服务器证书文件 · 服务器密钥 · 服务器密钥文件 · 每个帐户的最大同时设备数，每个都有自己的隧道 IP。默认 10 个，最多 64 个。零为每个帐户保留 16 个 IP 地址，并不意味着无限制。 · TLS-加密密钥文件 · CA证书 · tls-crypt 密钥 · 备注

</details>

<a id="panel-template-53"></a>
<details>
<summary>form/protocol_legacy/pptp.html</summary>

[web/html/form/protocol_legacy/pptp.html](web/html/form/protocol_legacy/pptp.html)

主机 · 接受 · 在导出的凭据和帐户信息中通告备用服务器地址（中继/端口转发主机），而不是面板主机。每个端点添加一个条目。 · 允许连接的客户端相互访问 · 同时到达其他入站的客户端（两个入站都必须启用此功能） · 客户端到客户端 · 交叉入站 · 外部代理 · IP范围 · 拒绝 · 用户限制 · 用户限制策略 · 当帐户已达到其设备限制并且另一台设备连接时：拒绝新设备，或接受它并断开该帐户最旧的设备的连接。 · 端口 · 留空以自动分配范围。当当前范围已满时，将添加新范围。 · 每个帐户的最大同时设备数，每个都有自己的隧道 IP。默认 10 个，最多 64 个。零为每个帐户保留 16 个 IP 地址，并不意味着无限制。 · 备注

</details>

<a id="panel-template-54"></a>
<details>
<summary>form/protocol_legacy/ssh.html</summary>

[web/html/form/protocol_legacy/ssh.html](web/html/form/protocol_legacy/ssh.html)

主机 · 接受 · 替代端点（中继/CDN 主机：端口）写入生成的客户端配置而不是该服务器的地址。停止使用面板主机。 · 外部代理 · IP 限制 · IP限制策略 · 拒绝 · 当帐户已达到其 IP 限制并且新的客户端 IP 连接时：拒绝新的客户端 IP，或接受它并断开该帐户最旧的 IP（其所有会话）的连接。 · 端口 · 每个帐户最大同时源 IP：默认 10，最大 64，零无限制。一个 NAT 后面的设备算作一个 IP。在限制时，拒绝新的 IP 或驱逐最旧的 IP。 · 备注

</details>

<a id="panel-template-55"></a>
<details>
<summary>form/protocol_legacy/sstp.html</summary>

[web/html/form/protocol_legacy/sstp.html](web/html/form/protocol_legacy/sstp.html)

主机 · 无 · 接受 · 在导出的凭据和帐户信息中通告备用服务器地址（中继/端口转发主机），而不是面板主机。每个端点添加一个条目。 · 允许连接的客户端相互访问 · 同时到达其他入站的客户端（两个入站都必须启用此功能） · 保存时自动分配 · 自动管理的连续块（10.5.x）。随着客户的添加而自动增长。 · 证书来源 · 客户端到客户端 · 内容 · 交叉入站 · 外部代理 · 生成自签名证书 · IP范围 · 路径 · 拒绝 · TLS 证书 · 用户限制 · 用户限制策略 · 当帐户已达到其设备限制并且另一台设备连接时：拒绝新设备，或接受它并断开该帐户最旧的设备的连接。 · 端口 · 证书 · 证书路径 · 关键路径 · 服务器证书 · 服务器密钥 · 每个帐户的最大同时设备数，每个都有自己的隧道 IP。默认 10 个，最多 64 个。零为每个帐户保留 16 个 IP 地址，并不意味着无限制。 · 使用面板的 TLS 证书路径 · 已过期 · 自签名 · 备注

</details>

<a id="panel-template-56"></a>
<details>
<summary>form/protocol_legacy/vless.html</summary>

[web/html/form/protocol_legacy/vless.html](web/html/form/protocol_legacy/vless.html)

加密 · 无 · 客户端数量 · 清除 · 流量 · 获取新密钥 · ML-KEM-768（后量子） · 随机 · 重置 · VLESS over TLS 或 TCP 传输上的 REALITY 需要 xtls-rprx-vision。对于任何其他传输，请将其保留为“无”。 · X25519（非后量子） · 客户 · 客户设置 · 适用于该入站上所有账户的协议设置。 · 电子邮件 · 后备措施 · Vision 种子 · 安全设定 · 路径

</details>

<a id="panel-template-57"></a>
<details>
<summary>form/protocol_legacy/wgc.html</summary>

[web/html/form/protocol_legacy/wgc.html](web/html/form/protocol_legacy/wgc.html)

主机 · 接受 · 允许连接的客户端相互访问 · 同时到达其他入站的客户端（两个入站都必须启用此功能） · 备用端点（中继/CDN 主机：端口）写入生成的客户端配置和 QR，而不是该服务器的地址。客户拨打第一个有效的电话。停止使用面板主机。 · 保存时自动分配 · 自动管理的连续块（​​10.7.x）。随着客户的添加而自动增长。 · 客户端到客户端 · 交叉入站 · 外部代理 · IP范围 · 预共享密钥 · 拒绝 · 服务器公钥 · 用户限制 · 用户限制策略 · 当帐户已达到其设备限制并且另一台设备连接时：拒绝新设备，或接受它并断开该帐户最旧的设备的连接。 · 端口 · 可选的额外对称保护。服务器为每个帐户生成一个预共享密钥；无需手动钥匙。 · 每个帐户的设备插槽。每个插槽都有自己的密钥、配置和隧道 IP。在每个设备上使用单独的配置；重用一个配置共享一个插槽。 · 服务器公钥是在保存入站时自动生成的。 · 备注

</details>

<a id="panel-template-58"></a>
<details>
<summary>form/reality_settings.html</summary>

[web/html/form/reality_settings.html](web/html/form/reality_settings.html)

清除 · 私钥 · 公钥 · 获取新证书 · 获取新种子 · 最大客户端版本 · 最大时间差（毫秒） · 最低客户端版本 · mldsa65 验证 · 短 ID · 显示 · 目标 · 重置

</details>

<a id="panel-template-59"></a>
<details>
<summary>form/sniffing.html</summary>

[web/html/form/sniffing.html](web/html/form/sniffing.html)

开启 · 建议保留默认值 · 排除的域 · 排除的 IP · 仅元数据 · 仅路线

</details>

<a id="panel-template-60"></a>
<details>
<summary>form/stream/external_proxy.html</summary>

[web/html/form/stream/external_proxy.html](web/html/form/stream/external_proxy.html)

主机 · 无 · 外部代理 · 端口 · 相同 · 力TLS · 备注

</details>

<a id="panel-template-61"></a>
<details>
<summary>form/stream/stream_finalmask.html</summary>

[web/html/form/stream/stream_finalmask.html](web/html/form/stream/stream_finalmask.html)

客户端 · 随机 · 客户 · 数组 · 二进制数据 · Brutal 下载速度 · Brutal 上传速度 · 拥堵 · 定制桌子 · 调试 · 延迟 · 延迟（毫秒） · 禁用路径 MTU 禁用 · 强制使用 Brutal · 片段 · 标头定制 · 标头 DNS · 标头 DTLS 1.2 · 标头 SRTP · 标头 uTP · 标题微信视频 · 标头 WireGuard · 跳跃间隔（秒） · 跳端口 · 初始化连接窗口 · 初始化流窗口 · 保持存活期 · 长度 · 最大连接窗口 · 最大空闲超时（秒） · 最大传入流 · 最大分裂 · 最大码流窗口 · 原始 mKCP · 噪音 · 混淆密码 · 数据包 · 最大填充量 · 最小填充量 · QUIC 参数 · 兰德范围 · 服务器 · 字符串 · TCP 口罩 · UDP 跳 · UDP 口罩 · 0 = 默认 · 域 · 域名 · 类型 · 密码 · 重置

</details>

<a id="panel-template-62"></a>
<details>
<summary>form/stream/stream_grpc.html</summary>

[web/html/form/stream/stream_grpc.html](web/html/form/stream/stream_grpc.html)

权威 · 多模式 · 服务名称

</details>

<a id="panel-template-63"></a>
<details>
<summary>form/stream/stream_httpupgrade.html</summary>

[web/html/form/stream/stream_httpupgrade.html](web/html/form/stream/stream_httpupgrade.html)

主机 · 名称 · 值 · 请求头 · 路径

</details>

<a id="panel-template-64"></a>
<details>
<summary>form/stream/stream_hysteria.html</summary>

[web/html/form/stream/stream_hysteria.html](web/html/form/stream/stream_hysteria.html)

目录 · 固定字符串 · 可选的 Salamander 密码。留空可禁用流量混淆。 · 允许不安全的TLS · 化装舞会 · 响应正文 · 反向代理 · 重写主机 · 静态文件 · HTTP状态码 · 类型 · UDP空闲超时（秒） · 上游URL · 名称 · 值 · 请求头 · 密码

</details>

<a id="panel-template-65"></a>
<details>
<summary>form/stream/stream_kcp.html</summary>

[web/html/form/stream/stream_kcp.html](web/html/form/stream/stream_kcp.html)

CWND乘数 · 下行（MB/s） · 最大发送窗口 · 上行链路（MB/s）

</details>

<a id="panel-template-66"></a>
<details>
<summary>form/stream/stream_settings.html</summary>

[web/html/form/stream/stream_settings.html](web/html/form/stream/stream_settings.html)

所选协议不支持此传输。选择兼容的传输来更改运行配置。 · 传输

</details>

<a id="panel-template-67"></a>
<details>
<summary>form/stream/stream_sockopt.html</summary>

[web/html/form/stream/stream_sockopt.html](web/html/form/stream/stream_sockopt.html)

接口名称 · TCP keepalive空闲（秒） · TCP 保活间隔（秒） · TCP未确认数据超时（毫秒） · 拨号器代理 · 关闭 · 渗透 · 重定向 · 路线标记 · TCP 拥塞 · TCP 最大段 · 仅V6 · 域策略

</details>

<a id="panel-template-68"></a>
<details>
<summary>form/stream/stream_tcp.html</summary>

[web/html/form/stream/stream_tcp.html](web/html/form/stream/stream_tcp.html)

伪装 · 名称 · 请求 · 响应 · 值 · 方法 · 路径 · 请求头 · 响应头 · 状态 · 状态说明 · 版本

</details>

<a id="panel-template-69"></a>
<details>
<summary>form/stream/stream_ws.html</summary>

[web/html/form/stream/stream_ws.html](web/html/form/stream/stream_ws.html)

主机 · 名称 · 值 · 请求头 · 心跳期 · 路径

</details>

<a id="panel-template-70"></a>
<details>
<summary>form/stream/stream_xhttp.html</summary>

[web/html/form/stream/stream_xhttp.html](web/html/form/stream/stream_xhttp.html)

主机 · 名称 · 值 · 请求头 · 下载设置 · 可选的 JSON 传输设置，用于让下行走另一条传输链路。留空则上下行共用当前传输方式。 · JSON 格式错误，无法保存此入站： · stream-one 模式不支持下载设置。请清空该项或改用其他模式。 · 这里不允许名为 host 的请求头，请使用上方的 Host 字段。 · 不使用 gRPC 头 · 填充不能只关一半。范围两端都要大于 0，或者干脆留空。 · 最小上传间隔 (毫秒) · 最大请求头大小 (字节) · 该值不能为负数。填 0 表示交由内核决定。 · 该放置方式仅在 packet-up 模式下可用，而模式已被更改。请清除后再保存。 · 这里只支持 body、header 和 cookie。 · GET 仅在 packet-up 模式下可用。请换一个方法或切换模式。 · XMUX · 连接最大复用次数 · 最大连接数与最大并发数是两种互斥的策略。请只设置其中一个，另一个保持为 0。 · 保活周期 (秒) · 每连接最大请求数 · 连接最长存活 (秒) · 最大并发数 · 最大连接数 · 身体 · 默认 (body) · 默认 (POST) · 默认 (path) · 默认 (queryInHeader) · 默认 (repeat-x) · GET（仅限packet-up） · 最大缓冲上传 · 最大上传大小（字节） · 模式 · 无 SSE 标头 · 填充字节 · 填充标头 · 填充键 · 填充方式 · 填充 Obfs 模式 · 衬垫放置 · 顺序键 · 序列放置 · 会话密钥 · 课程安排 · 串流服务器 · 上行链路块大小 · 上行数据密钥 · 上行链路数据放置 · 上行HTTP方式 · 0（不限） · x_数据 · x_会话 · maxHeaderBytes 的负值无效 · 路径 · 重置

</details>

<a id="panel-template-71"></a>
<details>
<summary>form/tls_settings.html</summary>

[web/html/form/tls_settings.html](web/html/form/tls_settings.html)

数字证书 · 无 · 清除 · 文件内容 · 文件路径 · 私钥 · 公钥 · 从面板设置证书 · 证书 · 汽车 · 建链 · 密码套房酒店 · 禁用系统根目录 · ECH强制查询 · 获取新的 ECH 证书 · Min/Max 版本 · 一次性加载 · 拒绝未知 SNI · 服务器名称指示 · 会话恢复 · 使用选项 · 已过期 · 自签名 · 安全

</details>

<a id="panel-template-72"></a>
<details>
<summary>groups.html</summary>

[web/html/groups.html](web/html/groups.html)

删除 · 关闭 · 编辑 · 入站 · 添加分组 · 分组变更会应用于所有成员。新入站必须先加入分组才能使用。 · 用户 · 暂无可用分组，请先将入站添加到分组。 · 分组 · 名称 · 出了点问题

</details>

<a id="panel-template-73"></a>
<details>
<summary>inbounds.html</summary>

[web/html/inbounds.html](web/html/inbounds.html)

取消 · 客户端 · 关闭 · 确定 · 已复制 · 复制 · 创建 · 删除 · 耗尽 · 即将耗尽 · 编辑 · 更多信息 · 加载中... · 入站列表 · 无数据。 · 无 · 在线 · 已过期 · 添加入站 · 累计 · 所有时间总使用量 · 自动刷新 · 间隔 · 清除 · 克隆 · 此入站规则除端口（Port）、监听 IP（Listening IP）和客户端（Clients）以外的所有配置都将应用于克隆 · 创建克隆 · 删除入站 · 确定要删除入站吗？ · 启用 · 接入地址 · 到期时间 · 导出链接 · 导出入站规则 · 通用操作 · 正常 · 导入 · 导入入站规则 · 入站 · 入站数量 · 入站数据 · 修改入站 · 无限制 · 菜单 · 流量重置 · 重置所有入站流量 · 确定要重置所有入站流量吗？ · 重置流量 · 确定要重置流量吗？ · 已选择入站 · 该协议需要先设置VPN后端。打开核心设置并运行初始化设置，然后再次创建入站。 · 该协议的核心未安装在此服务器上，从那时起从未安装或卸载。打开 Core Settings 并安装它，然后再次创建入站。仍可以关闭或删除此协议的现有入站。 · 打开核心设置 · VPN 后端未设置 · 总上传 / 下载 · 总用量 · 流量 · GRE 是 IP 协议 47 并且没有端口 · 旧入库修改UI · OpenVPN 客户端配置 (.ovpn) · 为所有管理员使用旧的入站添加/编辑对话框。更改此首选项会重新加载页面。 · 端口无效（必须是 1-65535） · TCP 端口无效（必须为 1-65535） · UDP 端口无效（必须为 1-65535） · 需要 OpenVPN 证书 — 保存前生成证书 · OpenVPN 至少需要启用 TCP/UDP 之一 · 可用 · 订阅设置 · 向下 · 置顶 · 向上 · 二维码 · 剩余 · 重置 · 搜索 · 不再显示 · 此连接不安全。在激活 TLS 进行数据保护之前，请勿输入敏感信息。 · 安全警报 · 更新

</details>

<a id="panel-template-74"></a>
<details>
<summary>index.html</summary>

[web/html/index.html](web/html/index.html)

全部 · 取消 · 客户端 · 关闭 · 确定 · 编辑 · 加载中... · 系统状态 · 管理 · 在线 · 全部勾选 · 核心 · 错误 · 空闲（无入站） · 未安装 · 运行中 · 已停止 · 全部取消勾选 · 信息 · 用户总数 · 备份 · 日期 · 选择备份文件名的组成部分。预览会显示最终文件名。 · 域名 · 面板名称 · 文件名 · 时间 · 备份文件名 · 备份和恢复数据库 · 检查更新 · 配置 · 连接数 · CPU · 操作 · 添加 · 别名 · a-z 0-9 _ - · 删除 · 删除此自定义 geo 源？ · 立即更新 · 路由 (ext:…) · 上次更新 · 添加自定义 geo · 编辑自定义 geo · 保存 · 在路由规则中将值列写为 ext:文件.dat:标签（替换标签）。 · 自定义 GeoSite / GeoIP · 类型 · 网址 · 别名只能包含小写字母、数字、- 和 _ · URL 必须以 http:// 或 https:// 开头 · 安装中，请勿刷新此页面 · 下载 · 成立TCP · 将面板备份下载为 .zip 文件。 · 自动更新 · 每天刷新这些文件一次。停止后它们会继续工作，但是您的路由规则名称的类别慢慢地不再符合您的期望。 · 路由规则依赖这些数据库。可在此处刷新以获取最新数据。未安装的文件会在规则首次需要时自动下载。 · 已安装 · 正在重启Xray · 已更新 · 更新未完成 · 正在启动 · 您确定要更新地理文件吗？ · 这将更新 #filename# 文件。 · 地理文件 · 全部更新 · 这将更新所有文件。 · 恢复 · 选择 .zip 面板备份文件进行恢复。 · 数据库导入成功 · 这会将当前数据替换为上传的 3x-ui 备份。该面板的地址和证书保持不变，但其帐户和入站已替换，您将使用导入的面板的用户名和密码登录。继续？ · 从 3x-ui 备份数据库引入入站、客户端和流量。保留该面板的端口、路径和证书；您使用导入面板的登录名登录。 · 从 3x-ui 导入 · IP地址 · 实时日志 · 日志 · 手动更新 · 安装您自己提供的版本，而不是面板找到的版本。无论哪种方式，您都会看到两个版本并在替换任何内容之前进行确认。 · 内存 · 系统正常运行时间 · 整体速度 · 面板位置 · 获取位置信息时出错 · 面板运行时间 · 已接收 · 重启 · 已发送 · 服务器运行时间 · 停止 · 存储 · 交换分区 · 切换IP可见性 · UDP 插座 · 新版本可用： · 取消更新 · 正在取消... · 检查二进制文件 · 已保留数据库副本，版本 · 面板已重启，当前运行版本 · 更新自 · 更新完成 · 返回到旧版本可能会导致问题：设置和数据库可能已经被新版本迁移，而旧面板不知道如何读取它们。在交换之前对数据库进行备份。 · 要继续，请键入您要安装的版本： · 将 %FROM% 替换为旧的 %TO%？ · 无论如何降级 · 这是降级 · 正在下载 · 从文件更新 · 在此计算机上选择一个二进制文件。您的浏览器将其上传到面板。 · 从 URL 更新 · 给出一个地址，面板会从服务器自行下载。当服务器可以访问该文件但您无法上传该文件时，请使用此选项。 · 主机自行下载，因此必须可以从服务器访问该地址。提供 vpn-ui 二进制文件的直接链接，而不是有关它的页面。 · 正在安装 · 替换正在运行的二进制文件并重新启动面板。 · 有更新 · 此版本没有附带任何注释。 · 发行说明 · 正在重启 · 此二进制文件与面板已运行的版本相同。 · 已上传，等待确认 · 正在更新。面板正在重新启动，因此请稍后重新加载此页面。 · 此二进制文件的版本无法与正在运行的版本进行比较。 · 正在上传 · 上传 · 容器 · 无 · 是 · 虚拟化 · VPN 服务 · 该面板附带了一个捆绑到二进制文件中的固定、修补的 Xray 核心。不允许更改或更新核心版本。 · Xray 核心锁定 · 运行Xray时发生错误 · Xray · 未知 · 版本 · 请谨慎选择，因为较旧版本可能与当前配置不兼容 · 您确定要更改Xray版本吗？ · 这将把Xray版本更改为#version#。 · 被阻止 · 关闭并不再显示 · CPU 历史记录 · 采样间隔：{{ .Seconds }}秒； {{ .Points }} 数据点。 · 调试 · 直接 · 此分布超出了建议的部署目标。某些协议所需的主机包或内核模块可能不可用。 · 过滤器： · 内核 · 通知 · 代理 · 目标分布 · 不支持的分发 · 警告 · 可用 · 流量余额 · 无限制 · 已用 · 访问日志 · 不再显示 · 此连接不安全。在激活 TLS 进行数据保护之前，请勿输入敏感信息。 · 安全警报

</details>

<a id="panel-template-75"></a>
<details>
<summary>login.html</summary>

[web/html/login.html](web/html/login.html)

登录 · 面板设置 · 你好 · 隐藏密码 · 显示密码 · 欢迎 · 请输入验证器应用中的验证码以完成登录。 · 语言 · 密码 · 代码 · 用户名

</details>

<a id="panel-template-76"></a>
<details>
<summary>modals/account_info_modal.html</summary>

[web/html/modals/account_info_modal.html](web/html/modals/account_info_modal.html)

复制 · 关闭 · 下载 · 启用 · 更多信息 · 入站列表 · 在线 · 操作人 · 冻结 · 账户信息 · 已归属的入站用量 · 自动续期 · 更早的事件 · 暂无已记录事件。开始记录前的更改无法显示。 · 账户已更新 · IP 限制 · 最近续期 · 下载和上传速率（约 10 秒） · 无入站 · 该协议没有可提供给客户的内容。 · 总流量 · 用户已续期。 · GRE 未包含在订阅中。 · 天 · 过期 · 界内 · 从不 · 无限制 · 电报聊天ID · 入站来源未知的用量 · 此用量已包含在账户总用量中。入站来源未知；与已归属的入站用量相加时只计算一次。 · 创建时间 · 导出PDF · 导出TXT · 协议 · 日志 · 远程 ID · 已过期 · 订阅设置 · 地址 · 密码 · 传输 · 用户名

</details>

<a id="panel-template-77"></a>
<details>
<summary>modals/admin_modal.html</summary>

[web/html/modals/admin_modal.html](web/html/modals/admin_modal.html)

关闭 · 启用 · 客户端活动 · 访问核心设置 · 访问入站 · 允许系统状态 · 访问面板设置 · 访问 Xray 设置 · 批量操作 · 创建客户 · 创建入站 · 自定义权限 · 删除客户 · 删除入站 · 编辑客户 · 编辑入站 · 允许冻结客户端账户 · 请先保留一名活跃的面板所有者或指定另一名超级管理员。 · 管理节点和位置 · 管理概述 · 管理分销商 · 昵称 · 面板所有者在没有超级管理员权限时仍可管理管理员和角色。 · 密码 · 留空则保持当前密码不变 · 权限 · 权限继承自此角色，并随角色修改而更新。 · 角色名称 · 全选 · 超级管理员 · 所有权限均已启用。受所有权保护的操作仍仅限面板所有者。 · 用户名 · 查看组 · 选择管理员可访问的组。入站访问权限会自动跟随这些组，操作权限则单独控制允许执行的操作。 · 创建组 · 删除组 · 编辑组 · 暂无可用分组，请先将入站添加到分组。 · 分组 · 确定

</details>

<a id="panel-template-78"></a>
<details>
<summary>modals/awg_config_modal.html</summary>

[web/html/modals/awg_config_modal.html](web/html/modals/awg_config_modal.html)

已复制 · 复制 · 下载 · AmneziaWG 配置 · 此帐户尚无可用的 AmneziaWG 配置。

</details>

<a id="panel-template-79"></a>
<details>
<summary>modals/client_bulk_modal.html</summary>

[web/html/modals/client_bulk_modal.html](web/html/modals/client_bulk_modal.html)

客户端 · 关闭 · 评论 · 客户端数量 · 首次使用后开始 · 期间 · 置顶 · 置底 · 方法 · 后缀 · 前缀 · 添加到批次中的每个帐户。 · 服务器为每个帐户创建自己的凭据。从客户列表中一次更改一个。 · 请在“入站”标签页中至少选择一个入站。 · 时钟在他们第一次连接时开始，而不是在您保存时开始。 · 入站 · 已拍摄 · 这些名称已属于一个帐户。电子邮件在每个入站中都必须是唯一的，因此服务器会拒绝整批电子邮件。 · 该批次不会创建任何内容。检查计数或第一个和最后一个数字。 · 更多 · 总流量 · 八个 x 字符代表每个帐户在创建时指定的随机名称。 · 本周期流量重置。 0 将其关闭。 · 更新间隔 · 同一个客户端不能同时位于两个 l2tp、pptp 或 ikev2 入站中。这些协议共用一个守护进程，无法区分登录属于哪个入站，因此该客户端将始终由 id 较小的入站提供服务。 · 全选 · 天 · 过期 · 从不 · 无限制 · 身份 · 预览 · 电报聊天ID · 未链接 · 使用持续时间 · 选择日期 · 0 = 永不过期 · 0 = 无限制（单位：GB） · 分组变更会应用于所有成员。新入站必须先加入分组才能使用。 · 暂无可用分组，请先将入站添加到分组。 · 分组 · 前缀+数字+后缀 · 随机 · 随机+前缀 · 随机+前缀+数字 · 随机+前缀+数字+后缀 · 每 GB 天数 · 确定

</details>

<a id="panel-template-80"></a>
<details>
<summary>modals/client_membership_modal.html</summary>

[web/html/modals/client_membership_modal.html](web/html/modals/client_membership_modal.html)

取消 · 关闭 · 评论 · 超过阈值后的下载速度 · 公平使用需要不限流量的套餐、正数阈值和下载、上传速率。 · 在订阅页面显示公平使用 · 本周期达到流量阈值前使用正常限速，之后各方向分别采用较低的限速。 · 流量阈值 · 公平使用 · 不限流量 · 超过阈值后的上传速度 · 记录连接活动 · 记录此客户端使用本地 Xray 时的源 IP 和可见的目标域名。 · 首次使用后开始 · 期间 · 添加客户端 · 该账户已过期。输入新的天数即可设置新的到期时间；不修改此项则保留原有到期时间。 · 授权 · 自动续期 · 保存后，流量用完或有效期结束时将自动续订。 · 自动续订次数上限 · 0 表示自动续订次数不限 · 留空则沿用当前套餐的流量或有效期。输入 0 表示不限。 · 剩余续订次数 · 重置成功续期次数 · 已续订次数 · 更改其中一项会将帐户从使用它的每个入站中记录下来，直到订阅者更新其配置。 · 凭证 · 每个帐户一组，由为其提供服务的每个入站共享。字段仅由其旁边列出的协议使用。 · 时钟在他们第一次连接时开始，而不是在您保存时开始。 · 编辑客户端 · 关闭会在每次入站时立即暂停帐户。 · 入站 · 设备限制 · 设备限制只能小于入站的值。更大的数字会被压到入站的值，因为每个账户的地址是按该数量成块分配的。 · 该账户可同时使用的设备数。留空表示跟随入站。 · 下载限制 · 继承入站 · IP 限制 · 同时在线的来源地址数。0 表示跟随入站。 · 0 = 不限制，在有限速的入站上会让该账户免于限速。留空则跟随入站。若账户位于多个入站，取其中最严格的限制。 KB/s 和 MB/s 表示每秒字节数（以 1024 为基数）；Mbps 表示每秒兆比特。 · 限制仅适用于支持该功能的已选协议。IP限制统计同时连接的来源地址，不是同一NAT后的物理设备数量。 · 上传限制 · 这里的每个输入框默认都是空的，表示该账户遵循其所在入站的设置。填写其中之一，即可仅针对该账户覆盖入站的设置。 · Naive 用户名 · 无入站 · 账号会保留凭据、流量配额和使用记录，但没有任何入站为它服务：勾选一个入站之前无法连接。 · 再生 · 套餐期限（天） · 本周期流量重置。 0 将其关闭。 · 更新间隔 · 同一个客户端不能同时位于两个 l2tp、pptp 或 ikev2 入站中。这些协议共用一个守护进程，无法区分登录属于哪个入站，因此该客户端将始终由 id 较小的入站提供服务。 · 秘密 · 全选 · 2022-blake3 入站持有为该成员单独生成的密钥，不使用上面的密码。请打开它的配置或二维码，把正确的值交给客户。 · 密码是shadowsocks-2022入站所需密钥长度的base64。所有其他协议都将其视为普通字符串。 · 天 · 已过期 · 过期 · 界内 · 左 · 月 · 从不 · 新客户端 · 键入时填写。 · 无限制 · 已用 · 年 · 身份 · 限制 · 已连接 · Telegram 连接 · 已复制连接链接 · 复制连接链接 · 请在输入框中选中并复制连接链接 · 断开 Telegram 连接 · 未连接 · 生成新链接 · 电报聊天ID · 链接过期时间 · 未链接 · 刷新 Telegram 状态 · 未被任何选定的入站使用 · 使用持续时间 · 选择日期 · UUID · VPN用户名 · 0 = 永不过期 · 0 = 无限制（单位：GB） · 分组变更会应用于所有成员。新入站必须先加入分组才能使用。 · 暂无可用分组，请先将入站添加到分组。 · 分组 · 电子邮件 · 启用 · 重置流量 · 确定要重置流量吗？ · 总流量 · 每 GB 天数 · 广告标签 · 只为这一个账户设置标签，会把整个入站都送上 Telegram 中间代理中继。该入站上的其他账户也会直接从本服务器出站，你的 Xray 路由规则对它们全部失效。清除这里所有账户的标签才能恢复路由。 · 使用来自 @MTProxybot 的标签推广赞助频道。启用前请阅读警告：它会关闭该入站上所有账户的 Xray 路由。 · 来自 @MTProxybot 的 32 位十六进制字符 · 密码 · 保存 · 订阅 ID · 确定

</details>

<a id="panel-template-81"></a>
<details>
<summary>modals/dns_presets_modal.html</summary>

[web/html/modals/dns_presets_modal.html](web/html/modals/dns_presets_modal.html)

安装 · 家庭

</details>

<a id="panel-template-82"></a>
<details>
<summary>modals/gre_config_modal.html</summary>

[web/html/modals/gre_config_modal.html](web/html/modals/gre_config_modal.html)

已复制 · 关闭 · 路由器公网 IPv4 · 输入此客户路由器的公网 IPv4 地址。动态地址请留空。保存后重新生成配置。 · 下载.txt · 网关（他们的默认路由） · 其出库表格，逐箱 · Linux设置（点击复制） · MikroTik RouterOS 设置（点击复制） · 服务器地址（他们的“远程”） · 他们的隧道地址 · 尚不存在 GRE 对等插槽。编辑客户帐户，输入路由器的公共 IP 或将其留空以获取动态地址，然后保存。 · 使用此入站作为出站 · 该帐户块中的 /32，而不是 /30 对 · FOU封装 · FOU端口 · GRE设置 · IKE版本 · IPsec 本地标识 · IPsec 可选：加密和裸 GRE 均可接受。 · IPsec 预共享密钥 · IPsec 远端标识 · 需要 IPsec：来自该客户的裸 GRE 将被丢弃。 · 留空 · 留空，双方得出相同的值 · 在单宿主主机上留空 · 本地地址 · 外部 TTL 是每侧的，不必匹配 · 对等隧道地址 · 服务器地址 · 该面板呈现的身份 · 远程服务器的公共地址属于该帐户的 Peer IP 字段。仅对于动态原始 GRE 将两个地址留空； FOU 需要固定对等点。 · 此入站接受来自对等方的任何身份 · 此入站接受其中之一，因此无论是否工作 · 此入境要求仅提供 GRE 成绩 · 此入站未对该对等方使用 FOU · 此入站需要 IKEv2 · 此入站的有效 MTU · 这个面板，当远端到达它时 · 该对等插槽被固定并封装在 UDP 中 · 隧道地址 · 未加密：该隧道携带明文。 · 保存

</details>

<a id="panel-template-83"></a>
<details>
<summary>modals/inbound_info_modal.html</summary>

[web/html/modals/inbound_info_modal.html](web/html/modals/inbound_info_modal.html)

评论 · 已复制 · 复制 · 耗尽 · 关闭 · 域名 · 下载 · 开启 · 加密 · 主机 · 上次在线 · 无 · 天 · 冻结 · 外部代理 · 流量 · IP 限制 · IP 日志 · 清除日志 · 地址 · 客户 · 创建时间 · 目标端口 · 详细信息 · 电子邮件 · 启用 · 到期时间 · 网络 · 端口 · 目标地址 · 总流量 · 更新时间 · 配置 · 网址 · 杰森链接 · 保持活力 · 模式 · 无内核屯 · 订阅链接 · 订阅 URL · Telegram 聊天ID · 加载 IP 时出错 · 链接 · 安全设定 · 允许的 IP · 共享密钥 · 公钥 · 密钥 · 密码 · 路径 · 协议 · 剩余 · 安全 · 状态 · 传输 · 使用情况 · 用户名

</details>

<a id="panel-template-84"></a>
<details>
<summary>modals/inbound_modal.html</summary>

[web/html/modals/inbound_modal.html](web/html/modals/inbound_modal.html)

取消 · 关闭 · 期间 · 访问限制 · CA、服务器证书和服务器密钥路径都是必需的 · 需要CA证书和服务器证书 · 启用 TCP、UDP 或两者 · 外部代理 · 身份 · 监听器 · 网络 · 政策 · 端口必须是1到65535 · PSK模式需要预共享密钥 · 总流量 · 安全 · 如果没有服务器证书和密钥，该协议将无法启动 · 设置 · 嗅探 · TCP 端口必须为 1 到 65535 · TLS-Crypt已打开，因此需要其密钥 · TLS-Crypt已打开，因此需要其密钥路径 · 传输配置 · UDP端口必须是1到65535 · 这个XHTTP组合是核心拒绝的组合之一 · 没有什么可以阻止这一点。 · 必须至少选择一种密码 · Clash 和 mihomo 客户端将不会收到此入站 · 无论如何生成 · 端口必须是 1 到 65535 之间的整数 · 自签名证书 — IKEv2 客户端警告 · 自签名证书 — Windows SSTP 警告 · 内置 Windows SSTP 客户端会拒绝自签名证书，除非您将 CA 导入到计算机的受信任根证书颁发机构存储中并在注册表中设置 NoCertReplicationCheck=1。本机 Windows 客户端中没有“忽略证书”选项。对于真正的用户，更喜欢绑定到主机名的 CA 签名证书。无论如何生成自签名证书？ · 本机 Windows/iOS/Android IKEv2 客户端拒绝自签名证书，除非您将生成的 CA 导入到设备的受信任根中。对于真实用户，首选将 CA 签名的证书绑定到主机名。无论如何生成自签名 CA + 服务器证书？ · 确定

</details>

<a id="panel-template-85"></a>
<details>
<summary>modals/membership_info_modal.html</summary>

[web/html/modals/membership_info_modal.html](web/html/modals/membership_info_modal.html)

复制 · 关闭 · 下载 · 启用 · 更多信息 · 离线 · 已归属的入站用量 · 该协议没有可提供给客户的内容。 · 过期 · 入站来源未知的用量 · 此用量已包含在账户总用量中。入站来源未知；与已归属的入站用量相加时只计算一次。 · 导出PDF · 导出TXT · 协议 · 远程 ID · 地址 · 密码 · 传输 · 用户名

</details>

<a id="panel-template-86"></a>
<details>
<summary>modals/nord_modal.html</summary>

[web/html/modals/nord_modal.html](web/html/modals/nord_modal.html)

关闭 · 开启 · 登录 · 登出 · 未找到所选国家/地区的服务器 · 添加 NordVPN 出站 · NordVPN 出站更新 · 访问令牌 · 添加出站 · 所有城市 · 城市 · 国家 · 负载 · 出站状态 · 私钥 · 服务器 · 设置 · 重置 · 保存

</details>

<a id="panel-template-87"></a>
<details>
<summary>modals/prompt_modal.html</summary>

[web/html/modals/prompt_modal.html](web/html/modals/prompt_modal.html)

取消 · 确定

</details>

<a id="panel-template-88"></a>
<details>
<summary>modals/qrcode_modal.html</summary>

[web/html/modals/qrcode_modal.html](web/html/modals/qrcode_modal.html)

已复制 · 订阅设置 · 使用 IPv4 连接主机

</details>

<a id="panel-template-89"></a>
<details>
<summary>modals/representative_role_modal.html</summary>

[web/html/modals/representative_role_modal.html](web/html/modals/representative_role_modal.html)

允许所有分组 · 允许的分组 · 代表角色 · 所有用户 · 创建 · 删除 · 流量额度耗尽时禁用查看权限 · 代理商被禁用时断开用户连接 · 代理商流量额度耗尽时断开用户连接 · 每位用户的最高流量额度（GB） · 最大用户数 · 每位用户的最低流量额度（GB） · 名称 · 自己的用户 · 查看 · 重置使用情况 · 撤销订阅 · 编辑 · 用户管理权限

</details>

<a id="panel-template-90"></a>
<details>
<summary>modals/reseller_modal.html</summary>

[web/html/modals/reseller_modal.html](web/html/modals/reseller_modal.html)

关闭 · 编辑 · 代理必须在使用面板前设置自己的身份验证器。取消此要求不会关闭已启用的双重认证。 · 强制启用双重认证 · 客户端活动 · 允许冻结客户端账户 · 暂无可用分组，请先将入站添加到分组。 · 选择代理的组。组内入站的变更会自动生效。代理角色限制可分配的组。 · 分组 · 最低充值 (GB) · 允许系统状态 · 系统状态页面描述的是主机本身：内核、CPU、磁盘、公网 IP、面板更新。这些都不归分销商管，因此默认不开放给他。开启后，此分销商可以打开系统状态页面，侧边栏中也会显示该页面。 · 管理概述 · 概述是否是他们只读的，或者也可以执行。需要允许概述，这是这些控件所在的页面。请注意，其中每一个（重命名面板、Xray 按钮、地理文件）还需要经销商角色不具备的权限，因此该开关本身不显示经销商当前可以使用的任何内容。正是在这里，所以在这些行动之一成为他们的那一天，赠款就已经存在了。 · 启用 · 昵称 · 密码 · 留空则保持当前密码不变 · 为此分销商的余额增加流量（GB）。增加的额度会直接计入其可销售的流量。 · 代表角色 · 全选 · 流量余额 · 此分销商创建账户时所消耗的余额，单位 GB。创建一个 10 GB 的账户会扣掉其中的 10 GB。删除账户或扣减其流量时，只会退回客户从未用掉的那部分。 · 无限制 · 跳过余额检查。消耗仍会记录，因此以后再开启限额时，之前已经卖出的部分也会一并计入。 · 用户名 · 添加角色 · 还没有角色。先添加角色。 · 选择角色 · 出了点问题 · 确定

</details>

<a id="panel-template-91"></a>
<details>
<summary>modals/ssh_config_modal.html</summary>

[web/html/modals/ssh_config_modal.html](web/html/modals/ssh_config_modal.html)

已复制 · 复制 · 下载 · 连接详情 · 此帐户尚无可用的 SSH 配置。 · 分享链接（扫描或导入） · sing-box 出站 · SSH 配置

</details>

<a id="panel-template-92"></a>
<details>
<summary>modals/text_modal.html</summary>

[web/html/modals/text_modal.html](web/html/modals/text_modal.html)

已复制 · 复制

</details>

<a id="panel-template-93"></a>
<details>
<summary>modals/two_factor_modal.html</summary>

[web/html/modals/two_factor_modal.html](web/html/modals/two_factor_modal.html)

取消 · 确定 · 已复制 · 原密码 · 1. 在认证应用程序中扫描此QR码，或复制QR码附近的令牌并粘贴到应用程序中 · 2. 输入应用程序中的验证码 · 要设定双重认证，请执行以下步骤：

</details>

<a id="panel-template-94"></a>
<details>
<summary>modals/warp_modal.html</summary>

[web/html/modals/warp_modal.html](web/html/modals/warp_modal.html)

创建 · 删除 · 关闭 · 开启 · 更多信息 · 总流量 · 私钥 · 账户类型 · 设备已启用 · 设备 ID · 设备型号 · 设备名称 · 钥匙 · 许可证密钥 · 角色 · WARP+数据 · WARP/WARP+ 许可证密钥 · 访问令牌 · 帐户信息 · 添加出站 · 出站状态 · 设置 · 重置 · 更新 · 使用情况

</details>

<a id="panel-template-95"></a>
<details>
<summary>modals/warp_socks_modal.html</summary>

[web/html/modals/warp_socks_modal.html](web/html/modals/warp_socks_modal.html)

关闭 · 选择如何通过 Cloudflare WARP 进行路由： · WARP 袜子（官方 WARP-CLI） · 添加SOCKS出站 · SOCKS outbound added — Xray now routes through the local WARP proxy. · 在服务器上安装官方的 Cloudflare warp-cli 并在所选端口上以 SOCKS5 代理模式运行它。然后通过127.0.0.1:&lt;port&gt;添加出站路由Xray。 · 安装和连接 · SOCKS5 端口 · 重新安装 · 卸载 · WARP WireGuard · 成功

</details>

<a id="panel-template-96"></a>
<details>
<summary>modals/wgc_config_modal.html</summary>

[web/html/modals/wgc_config_modal.html](web/html/modals/wgc_config_modal.html)

已复制 · 复制 · 下载 · 此帐户尚无可用的 WireGuard 配置。 · WireGuard 配置

</details>

<a id="panel-template-97"></a>
<details>
<summary>modals/xray_balancer_modal.html</summary>

[web/html/modals/xray_balancer_modal.html](web/html/modals/xray_balancer_modal.html)

关闭 · 回退 · 最小负载 · 最少 Ping · 随机 · 循环赛 · 选择器 · 策略 · 故障转移 · 备用出站 · 主出站正常时优先使用。主出站故障时，选择可用且延迟最低的备用出站。 · 主出站 · 网关故障转移 · 每轮常规探测次数 · 紧急出站 · 每轮紧急探测次数 · 紧急探测间隔 · 常规探测间隔 · 延迟上限（毫秒） · 分钟 · 秒 · 按顺序排列的备用出站 · 标签 · 唯一标签 · 确定

</details>

<a id="panel-template-98"></a>
<details>
<summary>modals/xray_dns_modal.html</summary>

[web/html/modals/xray_dns_modal.html](web/html/modals/xray_dns_modal.html)

关闭 · 确定 · 端口 · 最终查询 · 跳过回退 · 禁用缓存 · 域 · 预期 IP · 查询策略 · 意外IP · 地址

</details>

<a id="panel-template-99"></a>
<details>
<summary>modals/xray_fakedns_modal.html</summary>

[web/html/modals/xray_fakedns_modal.html](web/html/modals/xray_fakedns_modal.html)

关闭 · 确定 · IP 池子网 · 池大小

</details>

<a id="panel-template-100"></a>
<details>
<summary>modals/xray_outbound_modal.html</summary>

[web/html/modals/xray_outbound_modal.html](web/html/modals/xray_outbound_modal.html)

关闭 · IPsec 预共享密钥 · 链接导入成功... · 链接错误！ · XHTTP 对象必须是 JSON 对象 · 正在重新连接 · 已连接 · 授权组 · 认证方式 · PPP认证 · 设置所有四个标头或不设置：它们将四种数据包类型一起替换，因此部分设置会破坏其中的一半。 · CA证书 · CA证书路径 · 客户端证书 · 客户端证书路径 · 向下 · 接入地址 · 额外指令 · 逐字附加指令。切勿在此处粘贴内联密钥、tls-auth 或 tls-crypt 块：此字段不被视为秘密，因此任何可以列出出站的人都可以读取它。使用上面的字段。 · FOU封装 · FOU端口 · IKE版本 · 导入到表单中。在您确认之前，不会保存任何内容。 · 该文件是空的。 · 隧道表单中没有字段的键，省略： · 不在文件中，因此保留存储的值： · 不是 WireGuard 配置：需要在线部分或键 = 值对 · 不是 WireGuard 配置：它既不携带 [Interface] PrivateKey，也不携带 [Peer] PublicKey。 · 无法读取该文件。 · 跳过证书检查 · IPsec · IPsec 本地 ID · 关键是开关：对于没有 IPsec 的普通隧道，请将其留空。 · IPsec 远程 ID · 留空以保留存储的秘密 · 保活（秒） · 客户端密钥 · 客户端密钥路径 · 客户端密钥密码 · 本地地址 · 本地ID · MPPE加密 · 不带 MPPE 的 PPTP 是明文隧道。这也是 PAP 或 CHAP 工作的唯一设置，因为 MPPE 密钥来自 MS-CHAP 交换。 · 此版本没有驱动程序。 · 禁用 DTLS（仅限 TLS） · 客户端协议 · 密码 · 对等隧道地址 · 对等公钥 · 端口 · 预共享密钥 · 私钥 · OpenVPN 配置文件 (.ovpn) · 传输配置 · HTTP 代理 · 需要服务器证书 EKU · 远程流量选择器 · 服务器地址 · 服务器证书密码 · 期望的服务器 ID · SOCKS5 代理 · 通过该代理拨打VPN服务器。仅代理外部连接；退出地址保留 VPN 的地址。 UDP 配置文件需要代理来允许 UDP ASSOCIATE - 如果没有，请使用提供商的 TCP 配置文件。 · 代理密码 · 代理端口 · 代理用户名 · tls-auth 密钥 · tls-crypt 密钥 · 文件中的证书 · TOTP秘密 · 隧道地址 · 向上 · 用户名 · 保存时会被删除 · 确定

</details>

<a id="panel-template-101"></a>
<details>
<summary>modals/xray_reverse_modal.html</summary>

[web/html/modals/xray_reverse_modal.html](web/html/modals/xray_reverse_modal.html)

关闭 · 桥 · 域名 · 互连 · 门户 · 标签 · 类型 · 入站 · 出站 · 确定

</details>

<a id="panel-template-102"></a>
<details>
<summary>modals/xray_rule_modal.html</summary>

[web/html/modals/xray_rule_modal.html](web/html/modals/xray_rule_modal.html)

关闭 · 用户 · 网络 · 端口 · 名称 · 值 · 属性 · 平衡器标签 · 例如电子邮件地址 · 入站标签 · 出站标签 · 源IP · 源端口 · VLESS航线 · 无法同时使用 balancerTag 和 outboundTag。如果同时使用，则只有 outboundTag 会生效。 · 域名 · 逗号分隔的项目 · 协议 · 确定

</details>

<a id="panel-template-103"></a>
<details>
<summary>nodes.html</summary>

[web/html/nodes.html](web/html/nodes.html)

取消 · 确定 · 删除 · 编辑 · 启用 · 已覆盖 · 保存此覆盖，重写文件并立即重启核心？ · 需要重新启动才能完成设置 · 此内核不提供 L2TP 和 PPTP 所需的 PPP/L2TP 模块。安装程序安装了一个内核，并将其设置为启动默认值。 Linux 仅在全新启动时加载全新模块，因此需要重新启动才能完成。 · 显示步骤日志 · 添加节点 · 节点的公共域名或IP · 更新节点代理以启用运行时控制和配置编辑。 · 更改仅应用于选定节点。完整文件覆盖会替换自动生成的配置；添加用户后，可能需要重置覆盖配置。停止VPN服务不会断开管理代理的连接。 · 核心配置 · 命令已复制 · 复制命令 · 仅选择该节点上所需的内核。当 VPN 核心需要时，Xray 作为路由/计费依赖项安装。所需的内核包可能需要网络访问。 · 管理核心 · 删除该节点？首先移除其入界。 · 无节点连接 · 错误 · 添加一个节点，在远程服务器上运行其安装命令，然后在此处安装所需的核心。将入站分配给该节点并将它们添加到同一客户帐户。 · 在连接节点之前打开带有HTTPS的中央面板。对于私有证书，请使用安装程序 CA 文件选项。 · 已安装，无活动入站 · 节点安装命令 · 安装失败 · 安装选定的核心 · 已安装的核心 · 正在安装 · 位置名称 · 德国/法兰克福 · 此核心尚不存在入站或配置文件。首先创建一个入站。 · 未安装 · 已断开/已禁用 · 已连接 · 在远程服务器上以 root 身份运行此命令。一次性配对码将在 15 分钟后过期。除非您在此处请求一个 VPN 核心，否则不会安装任何 VPN 核心。 · 等待节点接收请求 · 内核依赖性需要在此节点上手动重新启动。 · 重新连接 · 重启 · 运行中 · 保存并应用 · 全选 · 选择并复制命令 · 共享依赖项可能服务于其他核心。在停止共享依赖之前停止依赖核心；在删除 Xray 之前删除相关核心。 RADIUS 和 SSH 内置于代理中：删除会禁用其功能。 · 开始 · 停止 · 已停止 · 节点与位置 · 卸载核心 · 删除这个核心？其入站、用户、柜台将被保留；受影响的 VPN 连接将停止。 · 重置

</details>

<a id="panel-template-104"></a>
<details>
<summary>resellers.html</summary>

[web/html/resellers.html](web/html/resellers.html)

取消 · 关闭 · 确定 · 删除 · 编辑 · 开启 · 加载中... · 无数据。 · 等待设置 · 强制启用双重认证 · 要将此账户及其客户端移入回收站吗？设置、流量配额和有效期会保留。 · 双重验证 · 分组 · 账户 · 添加分销商 · 允许系统状态 · 管理概述 · 可用 · 删除分销商 · 删除经销商并删除其帐户 · 确定删除此分销商？此操作无法撤销。 · 账户将受到影响。选择如何处理它们： · 删除经销商，保留帐户 · 帐户继续工作并移至管理员。他们不再计算任何经销商余额。 · 编辑分销商 · 充值 · 数量（GB） · 为此分销商的余额增加流量（GB）。增加的额度会直接计入其可销售的流量。 · 充值流量余额 · 分销商 · 无限制 · 已用 · 用户名 · 添加角色 · 删除这个未使用的角色？ · 还没有角色。先添加角色。 · 代理商角色

</details>

<a id="panel-template-105"></a>
<details>
<summary>security.html</summary>

[web/html/security.html](web/html/security.html)

关闭 · 编辑 · 开启 · 强制启用双重认证 · 管理员要求启用双重认证。请在使用面板前完成设置。此要求生效期间无法关闭双重认证。 · 打开 Telegram 并确认连接 · 断开连接 · 生成 Telegram 连接链接 · 未连接 · Telegram · 账户安全 · 复制连接链接 · 配置已保存 · Telegram 机器人配置 · 原密码 · 新密码 · 双重验证 · 增加额外的验证层以提高安全性。 · 停用双重认证 · 输入应用程序中的验证码以移除双重认证。 · 启用双重认证 · 品牌广告 · 品牌名称 · 联系支持 · 保存 · 🔄 刷新 · 代码

</details>

<a id="panel-template-106"></a>
<details>
<summary>settings/panel/general.html</summary>

[web/html/settings/panel/general.html](web/html/settings/panel/general.html)

自动创建客户 · 自动删除客户 · 以逗号分隔；默认值：true，1，是，打开 · 类似于 cron 的字符串，例如@every 1m · 默认有效期（天） · 默认限额 IP · 默认总计（GB） · 启用LDAP同步 · 当属性表示禁用时启用（例如，shadowInactive） · 通用标志属性（可选） · 如果设置，则覆盖 VLESS 标志；例如shadowInactive · 入站标签 · 反转标志 · LDAP主机 · LDAP端口 · 未发现入站。请在入站中创建一个。 · 选择要管理的入站（自动创建/delete） · 同步日程 · 真实的价值观 · 使用TLS（LDAPS） · 用户属性（用户名/email） · 用户过滤器 · VLESS标志属性 · 品牌名称 · 显示在登录页、面板和浏览器标题中。留空以使用默认名称。 · 证书 · 日期和时间 · 日期选择器 · 选择器日历类型指定到期日期 · 到期通知阈值 · 达到此阈值时，将收到有关到期时间的通知（单位：天） · 外部流量 · 外部交通通知 · 每次流量更新时通知外部 API · 外部流量通知 URI · 流量更新将发送到此 URI · 语言 · 通知 · 分页大小 · 定义入站表的页面大小。设置 0 表示禁用 · 面板监听域名 · 默认情况下留空以监视所有域名和 IP 地址 · 面板监听 IP · 默认留空监听所有 IP · 面板监听端口 · 重启面板生效 · 面板 url 根路径 · 必须以 '/' 开头，以 '/' 结尾 · 面板证书密钥文件路径 · 填写一个 '/' 开头的绝对路径 · 面板证书公钥文件路径 · 备注模型和分隔符 · 备注示例 · 会话时长 · 保持登录状态的时长（单位：分钟） · 时区 · 定时任务将按照该时区的时间运行 · 流量耗尽阈值 · 达到此阈值时，将收到有关流量耗尽的通知（单位：GB） · 常规配置 · 密码

</details>

<a id="panel-template-107"></a>
<details>
<summary>settings/panel/security.html</summary>

[web/html/settings/panel/security.html](web/html/settings/panel/security.html)

确定 · 原密码 · 新密码 · 新用户名 · 原用户名 · 管理员凭据 · 双重验证 · 启用2FA · 增加额外的验证层以提高安全性。

</details>

<a id="panel-template-108"></a>
<details>
<summary>settings/panel/service.html</summary>

[web/html/settings/panel/service.html](web/html/settings/panel/service.html)

运行中 · 已停止 · 申请 · 自动刷新 · 开机启动 · 启用该服务，以便面板在重新启动后自动启动。 · 已安装 · 服务状态 · systemctl状态和设备日志的实时输出。 · 加载默认值 · 服务名称 · 面板的 systemd 单元名称（不带 .service）。默认值：vpn-ui。 · 尚无状态。 · 该主机没有systemctl（不是systemd系统），因此无法在此处管理服务。 · 启动时 · 立即运行 · 立即启动服务。如果面板当前在同一端口上手动运行，请先停止该实例（或重新启动），以便服务可以接管。 · 状态 · 设备的当前状态。 · 服务单位文件 · 写入/etc/systemd/system/&lt;name&gt;.service的systemd单元。如果需要自定义选项，请进行编辑，然后应用。 · 系统服务

</details>

<a id="panel-template-109"></a>
<details>
<summary>settings/panel/ssl.html</summary>

[web/html/settings/panel/ssl.html](web/html/settings/panel/ssl.html)

取消 · 这些服务只在启动时读取证书，因此只有重启才能换用新证书。保持关闭时，它们会继续使用旧证书，直到自己下次重启。 · 在消耗一次尝试之前 · Cloudflare API 令牌 · 需要本区域的 Zone:DNS:Edit 权限以及 Zone:Zone:Read。令牌通过环境变量传给 acme.sh，不会写入任何设置，也永远不会回传到本页面。 · （仅终端证书，缺签发者） · 自动续期 · 颁发者 · 剩余有效期 · 名称 · 备注 · 复制 · 删除此证书 · 由面板外部管理 · 获取 SSL · 输入用户访问本服务器所用的地址。我们会自行判断如何证明该地址归你所有，并在联系 Let's Encrypt 之前告知你。 · 默认 · 下一张证书使用哪种密钥。它在证书签发时即已确定，之后除非重新签发一张，否则无法更改。 · 私钥与该证书不匹配 · 续期会沿用证书签发时所用的算法，因此这里只影响新签发的证书。 · 你为这张证书自定的标签。它会显示在证书所覆盖的名称旁边，而不会取代它们。 · 本服务器目前通过普通 HTTP 访问，浏览器会发出警告。输入用户访问它所用的地址，我们将从 Let's Encrypt 获取一张免费证书。 · 还没有证书 · 续期 · 自签名 · 测试环境证书，任何客户端都不信任 · 面板 · 订阅 · 只覆盖一级：app.example.com 会被覆盖，api.app.example.com 不会。 · 通配符只能通过 DNS 记录验证，因此需要一个 Cloudflare API 令牌，无法通过 80 端口完成。 · 关于通配符证书 · 该令牌需要本区域的 Zone:DNS:Edit 权限以及 Zone:Zone:Read，并且该区域在 Cloudflare 中必须处于生效状态，也就是其域名服务器已指向 Cloudflare。

</details>

<a id="panel-template-110"></a>
<details>
<summary>settings/panel/subscription/general.html</summary>

[web/html/settings/panel/subscription/general.html](web/html/settings/panel/subscription/general.html)

Clash / Mihomo 订阅 · 启用直接 Clash 和 Mihomo YAML 订阅。 · JSON 订阅 · 证书 · 信息 · 间隔 · 公告 · VPN 客户端中显示的公告文本 · 公钥路径 · 订阅服务使用的公钥文件路径（以 '/' 开头） · 监听域名 · 订阅服务监听的域名（留空表示监听所有域名和 IP） · 启用订阅服务 · 启用订阅服务功能 · 启用路由 · 在 VPN 客户端中启用路由的全局设置。（僅限 Happ） · 编码 · 订阅服务返回的内容将采用 Base64 编码 · 单独启用/禁用 JSON 订阅端点。 · 私钥路径 · 订阅服务使用的私钥文件路径（以 '/' 开头） · 监听 IP · 订阅服务监听的 IP 地址（留空表示监听所有 IP） · URI 路径 · 订阅服务使用的 URI 路径（以 '/' 开头，以 '/' 结尾） · 监听端口 · 订阅服务监听的端口号（必须是未使用的端口） · 个人资料链接 · VPN 客户端中显示的网站链接 · 路由規則 · VPN 用戶端的全域路由規則。（僅限 Happ） · 显示使用信息 · 客户端应用中将显示剩余流量和日期信息 · 支持链接 · VPN 客户端中显示的技术支持链接 · 订阅标题 · 在VPN客户端中显示的标题 · 反向代理 URI · 用于代理后面的订阅 URL 的 URI 路径 · 更新间隔 · 客户端应用中订阅 URL 的更新间隔（单位：小时） · 高级配置 · 基础配置 · 常规配置

</details>

<a id="panel-template-111"></a>
<details>
<summary>settings/panel/subscription/json.html</summary>

[web/html/settings/panel/subscription/json.html](web/html/settings/panel/subscription/json.html)

类型 · 间隔 · 添加噪音 · 并发性 · 延迟（毫秒） · 长度 · 噪音 · 数据包 · 删除 · xudp并发 · 直接连接 · 直接与特定国家的域或IP范围建立连接 · 分片 · 启用 TLS hello 数据包分片 · 设置 · 多路复用器 · 在已建立的数据流内传输多个独立的数据流 · 复用器设置 · 启用 Noises. · URI 路径 · 订阅服务使用的 URI 路径（以 '/' 开头，以 '/' 结尾） · 反向代理 URI · 用于代理后面的订阅 URL 的 URI 路径 · 直接域名 · 直接IP · 常规配置

</details>

<a id="panel-template-112"></a>
<details>
<summary>settings/panel/subscription/subpage.html</summary>

[web/html/settings/panel/subscription/subpage.html](web/html/settings/panel/subscription/subpage.html)

复制 · 已启用降速 · 超过阈值后的下载速度 · 尚未达到阈值 · 流量阈值 · 公平使用 · 超过阈值后的上传速度 · 主机 · 上次在线 · 面板设置 · 订阅应用下载 · 凭据 · 原生 VPN 连接信息 · 自动续期 · 自动续订次数上限 · 已续订次数 · 套餐期限（天） · 端口 · 语言 · 订阅设置 · 密码 · 剩余 · 启用 · 配置文件 · 已下载 · 到期 · 停用 · 无到期 · 状态 · 订阅 ID · 订阅信息 · 总配额 · 无限制 · 已上传 · 使用情况 · 用户名

</details>

<a id="panel-template-113"></a>
<details>
<summary>settings/panel/telegram.html</summary>

[web/html/settings/panel/telegram.html](web/html/settings/panel/telegram.html)

消息送达报告 · 生成 Telegram 连接链接 · 群发消息 · 发送单条消息 · 权限 · 通知 · 代理和服务器 · 电报 API 服务器 · 要使用的 Telegram API 服务器。留空以使用默认服务器。 · 启用 Telegram 机器人 · 启用 Telegram 机器人功能 · Telegram 机器人语言 · 管理员聊天 ID · Telegram 管理员聊天 ID (多个以逗号分隔)（可通过 @userinfobot 获取，或在机器人中使用 '/id' 命令获取） · 通知时间 · 设置周期性的 Telegram 机器人通知时间（使用 crontab 时间格式） · Xray 出站 · SOCKS5 Proxy · 通过 SOCKS5 代理或选定的 Xray 出站连接 Telegram。保存后请重启面板。 · 高级 crontab 设置 · 每天零点 · 设置每日时间（面板时区） · 每小时 · 每月 1 日零点 · 每 6 小时 · 每 12 小时 · 每周日零点 · Telegram 机器人令牌（token） · 从 '@BotFather' 获取的 Telegram 机器人令牌 · 品牌广告 · 品牌名称 · 剩余有效期提醒（天） · 数据库备份 · 发送带有报告的数据库备份文件 · CPU 负载通知阈值 · CPU 负载超过此阈值时，将收到通知（单位：%） · 登录通知 · 当有人试图登录你的面板时显示用户名、IP 地址和时间 · 剩余流量提醒（GB） · 联系支持 · 供客户联系的 Telegram 用户名。留空则不在消息中显示。 · 常规配置

</details>

<a id="panel-template-114"></a>
<details>
<summary>settings/xray/advanced.html</summary>

[web/html/settings/xray/advanced.html](web/html/settings/xray/advanced.html)

入站规则 · 出站规则 · 路由规则 · 高级 Xray 配置模板 · 最终的 Xray 配置文件将基于此模板生成 · 全部 · 节点最终配置 · 包含节点入站的运行配置仅供查看。请通过模板和入站表单修改设置。 · 运行文件不可用或超过显示限制。请更新节点代理，并在 Xray 启动后刷新。

</details>

<a id="panel-template-115"></a>
<details>
<summary>settings/xray/balancers.html</summary>

[web/html/settings/xray/balancers.html](web/html/settings/xray/balancers.html)

确定 · 删除 · 编辑 · 未添加负载均衡器。 · 爆发天文台 · 最小负载 · 最少 Ping · 天文台 · 随机 · 循环赛 · 添加负载均衡 · 故障转移 · 网关故障转移 · 重置

</details>

<a id="panel-template-116"></a>
<details>
<summary>settings/xray/basics.html</summary>

[web/html/settings/xray/basics.html](web/html/settings/xray/basics.html)

空 · 重置为默认配置 · Freedom 协议策略 · 设置 Freedom 协议中网络的输出策略 · 配置路由域策略 · 设置 DNS 解析的整体路由策略 · 屏蔽 BitTorrent 协议 · 访问日志 · 访问日志的文件路径。特殊值 'none' 禁用访问日志 · 基本路由 · 这些选项将阻止用户连接到特定协议和网站 · 这些选项将根据特定的请求国家阻止流量。 · 阻止域名 · 阻止IP · 直接连接确保特定的流量不会通过其他服务器路由。 · 直接域名 · 直接IP · DNS 日志 · 是否启用 DNS 查询日志 · 错误日志 · 错误日志的文件路径。特殊值 'none' 禁用错误日志 · 常规配置 · 这些选项将决定常规配置 · IPv4 路由 · 此选项将仅通过 IPv4 路由到目标域 · 日志 · 日志可能会影响服务器的性能，建议仅在需要时启用 · 日志级别 · 错误日志的日志级别，用于指示需要记录的信息 · 隐藏地址 · IP 地址掩码，启用时会自动替换日志中出现的 IP 地址。 · NordVPN 路由 · NordVPN · 出站测试 URL · 测试出站连接时使用的 URL · 统计 · 入站下载统计 · 启用所有入站代理的下行流量统计收集。 · 入站上传统计 · 启用所有入站代理的上行流量统计收集。 · 出站下载统计 · 启用所有出站代理的下行流量统计收集。 · 锁定，因为 VPN 隧道出站已启动：隧道需要这些计数器，因此面板在其构建的配置中启用这两个计数器。计数器是全球性的，因此是“直接”的，每个手写的出站也会被计算在内。删除隧道即可恢复此设置。 · 出站上传统计 · 启用所有出站代理的上行流量统计收集。 · WARP 路由 · 注意：在使用这些选项之前，请按照面板 GitHub 上的步骤在你的服务器上以 socks5 代理模式安装 WARP。WARP 将通过 Cloudflare 服务器将流量路由到网站。

</details>

<a id="panel-template-117"></a>
<details>
<summary>settings/xray/dns.html</summary>

[web/html/settings/xray/dns.html](web/html/settings/xray/dns.html)

确定 · 删除 · 编辑 · 未添加DNS服务器。 · 未添加Fake DNS服务器。 · 添加服务器 · 客户端IP · 用于在DNS查询期间通知服务器指定的IP位置 · 禁用缓存 · 禁用DNS缓存 · 禁用回退 · 禁用回退DNS查询 · 匹配时禁用回退 · 当DNS服务器的匹配域名列表命中时，禁用回退DNS查询 · 启用 DNS · 启用内置 DNS 服务器 · 启用并行查询 · 启用并行DNS查询到多个服务器以实现更快的解析 · 查询策略 · 解析域名的总体策略 · DNS 入站标签 · 此标签将在路由规则中可用作入站标签 · 使用系统Hosts · 使用已安装系统的hosts文件 · 添加假 DNS · 常规配置 · 重置

</details>

<a id="panel-template-118"></a>
<details>
<summary>settings/xray/outbounds.html</summary>

[web/html/settings/xray/outbounds.html](web/html/settings/xray/outbounds.html)

取消 · 确定 · 删除 · 编辑 · 失败 · 重置流量 · 确定要重置流量吗？ · 出站规则 · 添加出站 · NordVPN · 测试 · 此出站不存在流量数据：“基本”选项卡上的出站上传和下载统计开关均已关闭，因此核心根本不计算出站字节数。这不是零测量。 · 向下 · 向上 · 置顶 · 重置

</details>

<a id="panel-template-119"></a>
<details>
<summary>settings/xray/reverse.html</summary>

[web/html/settings/xray/reverse.html](web/html/settings/xray/reverse.html)

确定 · 删除 · 编辑 · 未添加反向代理。 · 添加反向 · 重置

</details>

<a id="panel-template-120"></a>
<details>
<summary>settings/xray/routing.html</summary>

[web/html/settings/xray/routing.html](web/html/settings/xray/routing.html)

删除 · 编辑 · 网络 · 端口 · 平衡器标签 · 来源 IP · 源端口 · VLESS航线 · 域名 · 添加规则 · 向下 · 置顶 · 置底 · 向上 · 协议

</details>

<a id="panel-template-121"></a>
<details>
<summary>settings.html</summary>

[web/html/settings.html](web/html/settings.html)

取消 · 已复制 · 加载中... · 面板设置 · 隐藏步骤日志 · 显示步骤日志 · Telegram 机器人配置 · 此处的所有更改都需要保存并重启面板才能生效 · 常规 · 重启面板 · 确定要重启面板吗？若重启后无法访问面板，请前往服务器查看面板日志信息 · 保存 · 输入应用程序中的代码以更改管理员凭据。 · 更改凭据 · 停用双重认证 · 输入应用程序中的验证码以移除双重认证。 · 启用双重认证 · 安全设定 · 系统服务 · 同时重启以下服务，其在线用户会被断开： · 另有 {n} 个名称 · 进度 · 删除证书 {name} 及其下保存的所有版本？此操作无法撤销。 · 连同其所有已保存版本一并删除。仍有服务在使用时会被拒绝。 · 已过期 · 获取 SSL · {days} 天后过期 · 今天过期 · 明天过期 · 还有 {days} 天有效 · 对于完全相同的一组名称，Let's Encrypt 每 7 天只允许签发 5 张证书，失败的尝试同样计入。 · 比 RSA 更小、更快。当前的客户端都能处理，非常老旧的可能不行。 · 比 P-256 更大的曲线。速度更慢，支持的客户端也更少。 · 兼容一切，包括使用 SSTP 和 IKEv2 的旧版 Windows 客户端。除非有特别的理由，否则就选它。 · 兼容性与 RSA 2048 相同，但握手更慢，就目前而言也没有实际的安全收益。 · 密钥算法 · 运行记录 · 主机名或 IP 地址 · 添加备注 · 修改备注 · 任何方便你认出它的内容 · 备注 · 续期 · 续期会与 Let's Encrypt 协调进行，不受任何速率限制，因此不消耗配额。 · 立即续期 · 将沿用首次签发时的验证方式替换证书，无需重新选择任何内容。 · 已完成 · 未能成功 · 正在获取证书 · 正在续期证书 · 显示日志 · 还没有任何日志 · 准备证书客户端 · 检查本周剩余的签发次数 · 检查 Cloudflare 令牌 · 检查本服务器的时钟 · 向 Let's Encrypt 申请证书 · 检查本服务器所需的组件 · 查看现有证书 · 检查最近的尝试记录 · 将证书写入磁盘 · 检查 80 端口是否空闲 · 检查 {name} 是否解析到本服务器 · 检查你填写的名称 · 面板 · 订阅 · 新证书已投入使用。 · 停止在{target}上提供此证书？ · 该监听端将在下次重启后回退为普通 HTTP，浏览器会因此发出警告。当前连接不会被断开。 · 同时添加 {apex} · {apex} 本身不在覆盖范围内。通配符只匹配一级标签，因此它覆盖 app.{apex}，但不覆盖 {apex}。 · {apex} 也在名称列表中，因此裸域名及其子域名都会被覆盖。 · SSL 管理器 · 订阅设置 · 某些设置易受攻击。建议加强安全协议以防止潜在漏洞。 · 面板默认端口存在安全风险。请配置随机端口或特定端口。 · 面板默认 URI 路径不安全。请配置复杂的 URI 路径。 · 面板缺少安全连接。请安装 TLS 证书以保护数据安全。 · 订阅 JSON 默认 URI 路径不安全。请配置复杂的 URI 路径。 · 订阅默认 URI 路径不安全。请配置复杂的 URI 路径。 · 安全警报 · 确定 · 受信任的设备

</details>

<a id="panel-template-122"></a>
<details>
<summary>xray.html</summary>

[web/html/xray.html](web/html/xray.html)

加载中... · Xray 设置 · 刷新 · 客户 · 网络 · 端口 · 流量 · （自定义） · 运行Xray时发生错误 · 全部广告 · 私有IP · VLESS路线 · 核心配置 · 此核心尚不存在入站或配置文件。首先创建一个入站。 · 已断开/已禁用 · 等待节点接收请求 · 节点与位置 · 此处的所有更改都需要保存并重启面板才能生效 · 负载均衡 · 出站规则 · 路由规则 · 高级配置 · 添加负载均衡 · 选择器 · 策略 · 编辑负载均衡 · 删除此前请先从网关移除此出站。 · 标签 · 基础配置 · 添加服务器 · DNS模板 · 域 · 编辑服务器 · 预期 IP · 添加假 DNS · 编辑假 DNS · IP 池子网 · 池大小 · 添加出站 · 添加反向 · 地址 · 域名 · 编辑出站 · 编辑反向 · 反向 · 测试 · 测试出站失败 · 测试失败 · 测试结果 · 测试成功 · 未统计 · 类型 · 重新启动 Xray · 添加规则 · 目的地址 · 编辑规则 · 入站 · 信息 · 出站 · 来源 · 保存 · 协议 · 不再显示 · 此连接不安全。在激活 TLS 进行数据保护之前，请勿输入敏感信息。 · 安全警报 · 出了点问题 · 确定

</details>

</details>
