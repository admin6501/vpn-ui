# VPN-UI v1.0.0 — 第一款穩定版本

[English](README.md) | [فارسی](README_FA.md) | [العربية](README_AR.md) | [Español](README_ES.md) | [Bahasa Indonesia](README_ID.md) | [日本語](README_JA.md) | [Português (Brasil)](README_PT_BR.md) | [Русский](README_RU.md) | [Türkçe](README_TR.md) | [Українська](README_UK.md) | [Tiếng Việt](README_VI.md) | [简体中文](README_ZH.md) | [繁體中文](README_ZH_TW.md)

[**面板選項參考**](#panel-options)

VPN-UI 是一個多協定 VPN 管理面板。 **v1.0.0 是該分支的第一個穩定版本。 ** 來源、安裝程式和更新來自 [admin6501/vpn-ui](https://github.com/admin6501/vpn-ui)，基於 [Sir-MmD/vpn-ui](https://github.com/Sir-MmD/vpn-ui) 和 [3X-UI](https://github.com/MHSanaei/3x-ui)。

## 十三種語言

面板、訂閱瀏覽器頁面、內建 Telegram 機器人和共享 UI 控制支援英語、波斯語、阿拉伯語、西班牙語、印尼語、日語、巴西葡萄牙語、俄語、土耳其語、烏克蘭語、越南語、簡體中文和繁體中文。在語言選擇器中選擇網路語言；在 Telegram 設定中配置機器人語言。該機器人使用配置的語言，而不是每個 Telegram 聊天的單獨自動首選項。

Web 要求保留自己的語言，包括並發面板和訂閱請求。區域變體解析為受支援的區域設定。對話方塊、日曆和分頁使用所選語言。協定標識符、配置鍵、命令名稱和診斷輸出保留其原始語法。終端安裝程式使用英語；遷移精靈提供波斯語和英語。請參閱 [docs/TRANSLATIONS.md](#guide-docs-translations-md)。

## 協議和核心

| 運行時 | 協議和實現 |
| --- | --- |
| 捆綁式 X 射線 | VLESS, VMess, Trojan, Shadowsocks, Hysteria2, AnyTLS, TUIC, NaiveProxy, WireGuard |
| 便攜式 VPN 後端 | OpenVPN (TCP/UDP)、OpenConnect (ocserv)、L2TP、PPTP、SSTP 與 IKEv2 |
| 內核隧道 | WireGuard (`wg-c`)、AmneziaWG (`awg`) 和 GRE，在支援的情況下具有可選的 IPsec 或 FOU |
| 內建繼電器 | 具有按帳戶驗證的 MTProto 代理程式和 SSH 代理 |

IPsec 可以在核心安裝中選擇，也是 L2TP/IKEv2 的共用依賴項。當另一個已安裝的核心需要它們時，所需的依賴項將被保留。核心 WireGuard 和本機 Xray WireGuard 是不同的實作。內建SSH功能轉送VPN流量；它不提供 root shell。

完整的二進位檔案包括便攜式後端、修補的 Xray 核心、ACME 用戶端和六個地理資料檔案：base、伊朗和俄羅斯 geoip/geosite。作業系統包、核心模組、核心頭和 DKMS 仍然是主機需求。 「核心」頁面顯示安裝進度、缺少的先決條件和實際服務狀態。除非啟用 IPsec，否則普通 GRE 不會加密； PPTP 是遺留協定。請參閱 [docs/ARCHITECTURE.md](#guide-docs-architecture-md)。

## 使用者、群組和訂閱

在**使用者**中管理客戶，在**入站**中管理基礎架構，在**群組**中管理可重複使用的入站分配。一個帳戶可以使用多個具有共用配額和訂閱的相容入站和位置。群組更改更新分配而不替換帳戶憑證。個人會員資格切換和全域帳戶切換保持獨立。

儘管 API 欄位名稱為 `totalGB`，但流量限制仍以位元組為單位儲存。零流量限制的帳戶，流量不受限制；到期時間為零意味著無限的時間。延遲啟動計劃從首次使用時開始。概覽總計計算的是唯一帳戶，而不是每個會員對應一個使用者。在不同帳戶之間共用訂閱 ID 可以一起發布其配置；它不會合併他們的身份或將他們單獨的限制轉變為一個共享帳戶配額。

捆綁核心將新用途歸因於其來源入站。帳戶資訊分別顯示測量的份額和任何歷史未歸屬的剩餘部分。升級保留現有用途；舊的僅帳戶記錄無法重新建立歷史分割。外部代理端點在帳戶/設定匯出中一致使用。 OpenVPN 設定檔和 WireGuard 對等檔案可以從對應的設定視圖下載。

### 更新、重置流量並凍結

**使用者 → 用戶端的三點選單 → 續約** 清除其會員目前的上傳/下載，從現在開始開始完整的套餐持續時間並啟用帳戶。支援僅流量、僅時間、組合和完全無限的計劃。配額、密碼、UUID、訂閱 ID、裝置金鑰、對等位址和入站存取保持不變。未知的遺留持續時間詢問一次天數並記住它。

**重置流量**清除目前使用情況，無需重新啟動到期或啟用手動停用的帳戶。 **凍結** 暫停剩餘天數；解凍可恢復剩餘部分。續訂則使用完整記錄的套餐持續時間。保留生命週期記帳和累積節點計數器。代表限制和殘疾人會員資格仍然適用。請參閱 [docs/CLIENT-RENEWAL.md](#guide-docs-client-renewal-md) 和 [docs/PANEL-GUIDE.md](#guide-docs-panel-guide-md)。

### 速度和存取限制

下載/上傳覆蓋接受 KB/s、MB/s 或 Mbps。空繼承入站設定；零意味著在該方向上沒有限制。儲存使用 1024 位元組 KB/s，而 Mbps 表示十進位兆位元。 UI 的 MB/s 使用基於 1024 的位元組：**3 MB/s = 24 Mib/s ≈ 25.17 Mbps**。當速度值為正數時，速度值至少會四捨五入為 1 KB/s。

來源 IP 限制計數可見位址，而不是一個 NAT 後面的實體設備。會話和對等限制取決於協定。 WireGuard/AmneziaWG 發佈單獨的裝置配置。支援的限制顯示在每種表格中；節點會話/IP 限制是每個節點的本地限制。

## 管理員和代表

初始管理員是受保護面板的擁有者。管理員角色和自訂授權決定操作；小組/入站分配決定了其範圍。擁有者敏感的資料庫、身份驗證和可執行操作保留單獨的保護。明確的面板設定授權會開啟其完整的允許設定頁面，包括 Telegram、LDAP、憑證和服務設定。

新的代表帳戶使用基於消費的會計和範圍角色。現有的預付費帳戶保留自己的計費規則。更新、刪除和使用重置授權是分開的。手動續訂需要更新重置權限，範圍較窄。所有權轉讓保留了客戶憑證，並且僅限於符合資格的所有者。配額用完的代表仍受配置的斷線政策的約束。

每個登入帳戶都可以在**帳戶安全性**中管理自己的身份驗證器。註冊需要當前密碼和有效的一次性代碼。經理可以要求代表進行兩步驟註冊；待註冊僅允許帳戶安全和註銷。機密和訂閱連結必須被視為憑證。

## 多位置節點

一個中央面板透過出站驗證的 HTTPS 管理專用位置代理。一個節點與一個面板配對。在單獨的位置伺服器上安裝代理，然後在節點的「核心」對話方塊中選擇所需的核心；初始代理安裝不會啟動任何 VPN 核心。使用 **管理節點和位置** 委派節點管理。代表無法獲得此基礎設施撥款。

代理程式輪詢和可見節點頁面每秒刷新一次。主機診斷單獨刷新，通常每五秒刷新一次。不變的快照避免重寫客戶端表；更改的配置會協調受影響的核心。核心安裝/刪除、運行時控制和配置編輯顯示持續的進度和確認。

帳戶保留一個集中配額並跨地點訂閱。接受的累積報告不會重複計費。更改非同步傳播；飛行中的流量和同步位置可能會短暫超出配額。線上節點資料在 35 秒後就會失效。失去管理租約 90 秒會停止 VPN 資料平面，同時保留計數器；一個新的有效快照復原服務。請參閱 [docs/NODES.md](#guide-docs-nodes-md) 和 [docs/NODES.fa.md](#guide-docs-nodes-md)。

## 系統需求

需要 Linux amd64 (x86-64) 或 arm64 (aarch64)、root 存取權、Bash 和正在執行的 systemd 系統。 Ubuntu 24.04 和 Debian 12/13 是建議的部署目標。主機網路權限和特定於協定的模組仍然是必要的。成功的面板安裝並不能證明每個發行版、核心或 VPS 上的每個協定。請參閱[表.md](#guide-table-md)。

標準安裝目錄為`/opt/vpn-ui`。安裝的可執行檔在兩種體系結構上保留相容性名稱 `/opt/vpn-ui/vpn-ui-amd64`。捆綁的核心檔案名稱遵循其實際架構。該節點使用 `/opt/vpn-ui-node` 及其自己的 systemd 服務。

## 線上安裝或更新

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/deploy.sh -o deploy.sh
sudo bash deploy.sh
```

同一指令更新現有標準安裝，同時保留其資料庫和登入設定。先備份一下。全新安裝會列印隨機憑證、連接埠和 Web 路徑。使用列印的 HTTP/HTTPS 方案開啟確切的 URL，並將偵聽位址（例如 `0.0.0.0`）替換為伺服器的可存取位址。全新安裝使用 HTTP，直到設定 TLS。

對於現有的配對節點，下載並執行其安裝程式；從選單中選擇安裝/更新。現有的配對和計數器將被保留：

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/install-node.sh -o install-node.sh
sudo bash install-node.sh
```

新節點必須使用中央面板中產生的配對命令。節點選單還提供狀態、啟動、停止、重新啟動、最近日誌和確認刪除。 `--install` 保留直接非選單更新路徑。請參閱[management-cli-plan.md](#guide-management-cli-plan-md)。

## 離線安裝和更新

從[穩定版本](https://github.com/admin6501/vpn-ui/releases/tag/v1.0.0)下載架構匹配的二進位檔案`install-offline.sh`和`SHA256SUMS`。將它們一起傳輸並在安裝前驗證可用檔案：

```bash
sha256sum --ignore-missing -c SHA256SUMS
sudo bash install-offline.sh ./vpn-ui-amd64
# ARM64: sudo bash install-offline.sh ./vpn-ui-arm64
```

可選的 apt 先決條件問題預設為 **否**，包括 EOF。否將面板安裝保持在本地；是的，需要可存取的 apt 儲存庫。報告 apt 失敗並繼續本地安裝。分別預先安裝或傳輸所需的作業系統套件和核心模組。更新會保留資料庫、憑證和 TLS 設定並保留私有回滾備份。

安裝程式會記錄 `VPNUI_OFFLINE=1`，停用自動包下載、公共 IP 查找和地理資料更新。 VPN 流量仍然有效；手動更新、WARP 和 ACME 發行/更新仍然需要網路。對於離線節點安裝，請使用相符的節點二進位和 `install-node.sh` 及其配對選項。請參閱[docs/OFFLINE-INSTALL.md](#guide-docs-offline-install-md)。

## PasarGuard 備份遷移

首先安裝相容的目標面板。其 VPN 帳戶和入站必須為空；現有的面板 Web/TLS 設定將保留。運行：

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/migration/install.sh)
```

選擇波斯語或英語並提供絕對備份 ZIP 路徑。遷移包包含腳本和配置，而不是另一個面板二進位。需要 Python 3 並解壓縮。對於離線轉換，傳輸並提取`vpn-ui-auto-migration.zip`，然後直接使用備份路徑運行其`migrate.sh`。

匯入支援的帳戶身分、管理員所有權、群組/分配、主機、密碼雜湊和訂閱相容性元資料。使用之前的管理員密碼；雜湊值無法洩漏明文密碼。 PasarGuard 節點未導入。變更的網域/IP 需要更新訂閱基底位址並檢查匯出的端點。查看轉換後的配置並測試您實際使用的協定。請參閱[遷移/INSTALL-MIGRATION.fa.md](#guide-migration-install-migration-fa-md)。

## 操作、備份和恢復

```bash
sudo vpn-ui
systemctl status vpn-ui --no-pager
journalctl -u vpn-ui -n 100 --no-pager
```

使用列印的私人登入詳細資訊或管理選單來恢復存取權限。在複製 SQLite 檔案之前停止服務並保留 WAL/SHM sidecar，或進行一致的 SQLite 備份。安全地保存 TLS 材料、服務覆蓋和節點資料庫。流量重置或更新不是資料庫恢復。卸載會刪除資料；在繼續之前檢查其確認。請參閱 [accounts-upgrade-guide.md](#guide-accounts-upgrade-guide-md) 和 [SECURITY.md](#guide-security-md)。

## 釋放資產

| 文件 | 目的 |
| --- | --- |
| `vpn-ui-amd64` | 適用於 Linux x86-64 的完整中央面板 |
| `vpn-ui-arm64` | Linux aarch64 的完整中央面板 |
| `vpn-ui-node-amd64` | 適用於 Linux x86-64 的專用位置代理 |
| `vpn-ui-node-arm64` | Linux aarch64 的專用位置代理 |
| `install-offline.sh` | 具有回滾支援的本機面板安裝程式/更新 |
| `install-node.sh` | 節點安裝、更新與管理選單 |
| `vpn-ui-auto-migration.zip` | PasarGuard 轉換腳本和配置 |
| `SHA256SUMS` | 上述七個可下載工件的 SHA-256 校驗和 |

## 建置、測試和文檔

```bash
git clone --recurse-submodules https://github.com/admin6501/vpn-ui.git
cd vpn-ui
./build.sh --help
./build.sh
```

使用 `go.mod` 中的 Go 工具鏈和固定的子模組/安全性修補程式。完整版本必須建立其核心、後端和所有地理資料；跳過的捆綁包會產生開發二進位檔案。建置需要線上相依性、C 工具鍊和後端建置工具，包括需要時的 Docker。即使客戶端捆綁了，ACME 也需要網路。

發布工作流程會在 amd64 與 arm64 原生環境檢查記帳、權限、Xray/節點資料傳輸、離線安裝與更新，以及各語言的瀏覽器操作。獨立的 Incus 協定與發行版測試矩陣需要準備好的特權 VM 主機和網路；不能把測試工具的存在當成所有項目已重新測試。請參閱 [測試指南](#guide-test-unit-readme-md)、[文件索引](#documentation)、[API](api-reference.md) 及 [發布工作流程](.github/workflows/release.yml)。

## 許可證

[GPL-3.0](LICENSE)。保留原專案及第三方的署名和授權聲明。子模組與第三方元件的 README 描述各自元件；安裝及操作本面板請使用此分支的指南。


## Telegram 銷售機器人

可在 Ubuntu 或 Debian 上安裝選用的 VPN-UI Telegram 銷售與服務管理機器人，支援錢包。全新安裝會建立本機資料庫，不會匯入 Cloudflare 資料。[機器人指南](#guide-telegram-bot-readme-sales-bot-md)。

獨立銷售機器人使用波斯語，支援多個面板、分類、累加續費及選用遷移。[API](api-reference.md#representative-and-bot-integration) · [遷移指南](#guide-docs-bot-location-migration-fa-md)。

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/scripts/install-telegram-bot.sh -o install-telegram-bot.sh && sudo bash install-telegram-bot.sh
```

<!-- embedded-guides -->
<a id="documentation"></a>
## 文件與操作指南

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
<summary>面板選項參考</summary>


<a id="panel-template-1"></a>
<details>
<summary>activity.html</summary>

[web/html/activity.html](web/html/activity.html)

全部 · 取消 · 關閉 · 建立 · 刪除 · 編輯 · 未添加負載平衡器。 · 開啟 · 登入 · 登出 · 應用程式名稱 · 自動刪除舊活動紀錄 · 流量已封鎖 · 可選 · 最近一次路由的連線 · 尚未路由任何連線 · 手動指定 · 優先路由 · 最近使用 · 無法取得最近一次選擇 · 無法取得負載平衡器即時狀態 · 操作人員 · 用戶端擁有者 · 確認收款 · 是否已收到該客戶為最近一次變更支付的款項？ · 日期與時間 · 刪除符合條件的活動紀錄？ · 刪除該月記錄 · 刪除截至日期 (UTC) · 下載連結 · 事件 · 變更欄位 · 使用中 · 目前沒有可用的出站 · 重新整理 · 從我的歷史紀錄中隱藏 · 依帳戶篩選 · 最近 60 筆記錄及過去 24 小時內的所有記錄均受保護。 · 顯示低流量通知 · 顯示即將到期的通知 · 月份 (UTC) · 我的帳戶 · 下一頁 · This entry is not hidden · 沒有待確認的付款 · 作業系統 · 流量或有效期已增加 · 新增客戶、續期或增加流量及有效期後，提醒會保留，直到你確認收到付款。 · 提醒我核對客戶付款 · 平台 · 上一頁 · 記錄用戶端變更 · 剩餘配額 · 顯示自動續期通知 · 自動續訂 · Restore to history · 保留天數 · 允許此帳號查看自己的登入和登出紀錄 · 資源回收筒 · 還原用戶端時，請設定新的流量配額和有效期限。 · 我的用戶端 · 永久刪除 · 要永久刪除此項目嗎？ · 清空資源回收筒 · 要永久刪除此區段中的所有項目嗎？ · 管理員與代理商 · 還原 · 擁有者不明 · 電子郵件 · 到期時間 · 到期時間（天） · 續期 · 客戶端 · 總流量 · 回退 · 最小負載 · 最少 Ping · 隨機 · 循環賽 · 每 GB 天數 · 出站規則 · 容錯移轉 · 閘道容錯移轉 · 緊急出站 · 主出站 · 依順序排列的備援出站 · 儲存 · 成功 · 無限制 · 更新 · 使用者名稱

</details>

<a id="panel-template-2"></a>
<details>
<summary>admins.html</summary>

[web/html/admins.html](web/html/admins.html)

全部 · 取消 · 確定 · 建立 · 刪除 · 關閉 · 編輯 · 開啟 · 載入中... · 管理員 · 無數據。 · 無 · 要將此帳戶及其用戶端移入資源回收筒嗎？設定、流量配額和有效期限會保留。 · 新增管理員 · 自訂權限 · 刪除管理員 · 確定刪除此管理員？此操作無法復原。 · 編輯管理員 · 暱稱 · 面板擁有者 · 權限 · 轉移入站 · 將此管理員擁有的所有入站轉移給另一個管理員。 · 刪除此角色前，請將管理員指派至其他角色。 · 刪除此管理員角色？ · 角色名稱 · 管理員角色 · 超級管理員 · 所有權限均已啟用。受擁有權保護的操作仍僅限面板擁有者。 · 雙重驗證 · 用戶名 · 群組 · 狀態

</details>

<a id="panel-template-3"></a>
<details>
<summary>client_activity.html</summary>

[web/html/client_activity.html](web/html/client_activity.html)

取消 · 關閉 · 刪除 · 開啟 · 無數據。 · 離線 · 線上 · 用戶端活動 · 過去 30 天的本機連線活動。請在用戶端設定中啟用記錄。 · 城市 · 連線數 · 首次觀測 · 最近觀測 · 根據 IP 取得的位置為近似值。 · 線上 IP 查詢 · 啟用後，檢視用戶端詳細資料時，缺少位置或網路業者資訊的公用 IP 會透過 HTTPS 傳送至 IPWhois。 · 省份或地區 · IP 與網域詳細資料 · 重新整理 · 網路業者 · 下一頁 · 沒有可顯示的用戶端活動 · 觀測時段 · 觀察到的網域 · 觀察到的 IP 位址 · 上一頁 · 刪除所有活動記錄 · 永久刪除所有您有權存取的用戶端活動記錄，包括目前搜尋範圍以外的記錄？ · 刪除此用戶端的記錄 · 永久刪除此用戶端所選的活動記錄？ · 開始日期（UTC） · 截至日期（UTC） · 兩個日期皆留空時，刪除所選類型的全部記錄。日期範圍包含起訖日期，並以連線開始時間為準。 · 記錄連線活動 · 持續時間 · 中斷時間 · 連線歷史 · 連線時間 · 總用量 · 中斷時間未知 · 自動刷新 · 間隔 · 詳細資訊 · 下載 · 上傳 · 分鐘 · 秒 · 搜尋 · 發生錯誤

</details>

<a id="panel-template-4"></a>
<details>
<summary>clients.html</summary>

[web/html/clients.html](web/html/clients.html)

取消 · 評論 · 已複製 · 複製 · 刪除 · 耗盡 · 關閉 · 編輯 · 開啟 · 上次上線 · 載入中... · 客戶端 · 離線 · 線上 · 已到期的用戶端 · 擁有者不明 · 批量建立 · 更改擁有者 · 預設 · 首次使用後開始 · 凍結 · 擁有者 / 代理商 · 帳號移至新擁有者清單。之前的使用費用仍由之前的經銷商收取。 · 更改帳戶擁有者 · 解凍 · 帳戶資訊 · 新增客戶端 · 自動續期 · 剩餘續訂次數 · 天（首次使用後） · 此客戶端將從所有為其提供服務的入站中刪除： · 刪除客戶端 · 更緊湊的列 · 電子郵件 · 到期時間 · 入站 · 下載與上傳速率（約 10 秒） · 無入站 · 帳號會保留憑證、流量配額與使用紀錄，但沒有任何入站為它服務：勾選一個入站之前無法連線。 · 密碼 · 協定數量 · 總流量 · 續期 · 遵循代理權限和餘額規則。按每GB天數計費的方案，續期需購買完整方案。 · 方案期限（天） · 清零上傳和下載，從現在重新計算方案期限並啟用使用者。保留流量上限、連線資訊、入站權限及累計記錄。 · 未記錄原方案期限。請首次輸入方案天數，後續續期將沿用此期限。 · 更寬鬆的列 · 以郵箱、備註或入站搜尋 · 項已選取 · 分享連結 · 連結 · 共享 · 此數值包含未記錄入站來源的用量。這部分共享用量已包含在帳戶總用量中。 · 排序 · 剩餘天數（由少至多） · 名稱 · 最新客戶端 · 最早客戶端 · 剩餘流量百分比（由低至高） · 天 · 已過期 · 從不 · VPN用戶名 · 使用者 · 累計總流量 · 自動刷新 · 間隔 · 批次操作 · 清除 · 刪除流量耗盡的客戶端 · 面板中的所有用戶端 · 僅限我的用戶端 · 刪除所選範圍內已過期的用戶端？ · 啟用 · 匯出PDF · 匯出TXT · 資訊 · 重置所有客戶端流量 · 重置流量 · 確定要重置流量嗎？ · 訂閱設定 · 重置 · 無限制

</details>

<a id="panel-template-5"></a>
<details>
<summary>common/client_audit.html</summary>

[web/html/common/client_audit.html](web/html/common/client_audit.html)

評論 · 關閉 · 啟用 · 開啟 · 入站列表 · 用戶端擁有者 · 認證資訊 · 群組 · 初始有效期 · 初始配額 · 限制 · 剩餘配額 · 續約期間 · 自動續訂 · 目前用量已歸零 · 首次使用後開始 · 凍結 · 電子郵件 · 累計總流量 · 重置 · 狀態 · 已下載 · 到期 · 無到期 · 總配額 · 已上傳 · 無限制 · 使用情況

</details>

<a id="panel-template-6"></a>
<details>
<summary>common/device_lock.html</summary>

[web/html/common/device_lock.html](web/html/common/device_lock.html)

退出登入 · 原密碼 · 忘記 PIN？ · 控制台已鎖定 · 重設裝置 PIN · 解鎖 · 代碼

</details>

<a id="panel-template-7"></a>
<details>
<summary>common/page.html</summary>

[web/html/common/page.html](web/html/common/page.html)

關閉 · 訂閱應用程式下載 · 負載平衡器狀態 · 用戶端變更記錄 · 用戶端活動 · 已到期的用戶端 · 登入與登出記錄 · 剩餘流量低於 1 GB 的用戶端 · 1 天內到期的用戶端 · 待確認付款 · 自動續訂 · 活動 · 資源回收筒 · 鎖定控制台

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

管理員 · 客戶端 · 收合側邊欄 · 核心設定 · 系統狀態 · 展開側邊欄 · 入站列表 · 退出登入 · 主導覽 · 經銷商 · 面板設定 · Xray 設定 · 帳戶安全 · 群組 · 節點與位置 · Telegram 機器人配置

</details>

<a id="panel-template-10"></a>
<details>
<summary>component/aSubBlock.html</summary>

[web/html/component/aSubBlock.html](web/html/component/aSubBlock.html)

訂閱設定

</details>

<a id="panel-template-11"></a>
<details>
<summary>component/aTableSortable.html</summary>

[web/html/component/aTableSortable.html](web/html/component/aTableSortable.html)

確定 · 無數據。 · 重置

</details>

<a id="panel-template-12"></a>
<details>
<summary>component/aThemeSwitch.html</summary>

[web/html/component/aThemeSwitch.html](web/html/component/aThemeSwitch.html)

深色 · 主題 · 超深色

</details>

<a id="panel-template-13"></a>
<details>
<summary>component/bulkOpsModal.html</summary>

[web/html/component/bulkOpsModal.html](web/html/component/bulkOpsModal.html)

關閉 · 全選 · 加入群組 · 目標群組 · 群組變更會套用至所有成員。新入站必須先加入群組才能使用。 · 移動群組成員 · 來源群組中的所有使用者都會移至目標群組，並保留其他群組的成員資格。 · 移出群組 · 來源群組 · 群組 · 金額 · 申請 · 批次操作 · 所選帳戶 · 天 · 預計抵達時間 · 一個帳戶一次只能有一個l2tp、pptp或ikev2入站。其中每一個都通過一個共享守護程序進行身份驗證，該守護程序不會命名入站，因此第二個守護程序將永遠不會被靜默使用。 · 新增天數 · 新增流量 · 刪除 · 停用 · 啟用 · 凍結 · 減去天數 · 減去流量 · 解凍 · 操作 · 跳過已停用的帳戶 · 跳過首次使用帳號後啟動 · 跳過無限帳戶

</details>

<a id="panel-template-14"></a>
<details>
<summary>component/clientActionIcons.html</summary>

[web/html/component/clientActionIcons.html](web/html/component/clientActionIcons.html)

取消 · 刪除 · 更多資訊 · 從該入站移除 · 該帳戶在其他為其提供服務的入站上仍可正常使用。 · 匯出PDF · 匯出TXT · AmneziaWG 配置 · GRE 設定 · SSH 配置 · WireGuard 配置 · 二維碼

</details>

<a id="panel-template-15"></a>
<details>
<summary>component/clientActions.html</summary>

[web/html/component/clientActions.html](web/html/component/clientActions.html)

取消 · 確定 · 刪除 · 離線 · 線上 · 凍結 · 解凍 · 線上，位於該帳號的某個 Xray 入站上。Xray 不會回報具體是哪一個。 · 受影響 · 永久刪除 %INBOUNDS% 入站帳戶和 %CLIENTS% 帳戶嗎？刪除入站會刪除其所有帳戶。此操作無法撤銷。 · Bulk update applied / skipped · 至少選擇一個入站。 · 批次操作 · 已跳過 · 確定要刪除所有流量耗盡的客戶端嗎？ · 刪除流量耗盡的客戶端 · 刪除客戶端 · 確定要刪除客戶端嗎？ · 未選擇帳戶 · 在 %COUNT% 個入站中投放 · 一個帳戶一次只能有一個l2tp、pptp或ikev2入站。其中每一個都通過一個共享守護程序進行身份驗證，該守護程序不會命名入站，因此第二個守護程序將永遠不會被靜默使用。 · 確定要重置所有客戶端的所有流量嗎？ · 重置所有客戶端流量 · 確定要重置此入站客戶端的所有流量嗎？ · 重置流量 · 確定要重置流量嗎？ · 匯出失敗 · 可用 · 將要處理的帳號 · 流量不足以完成整批操作。還差 · 二維碼 · 重置

</details>

<a id="panel-template-16"></a>
<details>
<summary>component/trusted_devices.html</summary>

[web/html/component/trusted_devices.html](web/html/component/trusted_devices.html)

設定已儲存 · 原密碼 · 儲存 · 管理員 · 允許關閉自動鎖定 · 將有效期套用至現有裝置 · 閒置後自動鎖定 · 變更裝置 PIN · 確認 PIN · 此裝置 · 剩餘天數 · 啟用受信任的裝置 · 信任此裝置 · 已信任此裝置並設定 PIN。 · 已到期 · 信任到期時間 · 首次登入 · 最後活動時間 · 最長閒置時間（秒） · 最短閒置時間（秒） · 分鐘 · 關閉自動鎖定 · 目前的 PIN · 控制台擁有者 · 經銷商 · 重設裝置 PIN · 撤銷裝置信任 · 撤銷此帳戶的所有裝置信任 · 已撤銷 · 依帳戶名稱或 ID 搜尋 · 秒 · 受信任的裝置 · 信任有效期（天） · 已信任 · 信任開始時間 · 代碼

</details>

<a id="panel-template-17"></a>
<details>
<summary>core.html</summary>

[web/html/core.html](web/html/core.html)

取消 · 關閉 · 確定 · 下載 · 載入中... · 核心設定 · 不存在 · 新增核心 · 已安裝在此主機上。 · 該主機上尚未安裝這些核心： · 更多可用內核 · 後端 · 內建於VPN-UI · 全部勾選 · 這個檔案是自動產生的。錯誤的修改會讓核心停止運作，其上所有用戶端都會斷線。 · 檔案 · 核心無法以這個設定重新啟動。 · 面板依照入站設定產生這個檔案。儲存修改會讓這個檔案固定下來：之後新增的入站與用戶端都不會出現在檔案裡，對於從這個檔案讀取用戶端清單的核心，這些用戶端將無法連線，直到你回復為預設值為止。面板會盡可能檢查，並在核心無法啟動時還原原本的內容，但能啟動卻運作不正常的設定它無法察覺。 · 這個核心沒有設定檔。它的狀態存在核心的 netlink 中，或直接在面板程式內部執行。 · 這個核心還沒有入站。請先為它新增一個入站，再回來編輯設定。 · 已覆寫 · 回復為預設值 · 儲存並套用 · 儲存這個覆寫、重寫檔案並立即重新啟動核心？ · 進階設定編輯器 · 設定控制台 · 混淆的 WireGuard，使用 DKMS 構建 · 具有選購 IPsec 的路由器隧道 · 適用於本機用戶端的 IKEv2/IPsec · 本機客戶端的 L2TP/IPsec 撥入 · 電報 MTProto 代理 · AnyConnect相容於TLS VPN · OpenVPN 透過 TCP/UDP，具有 .ovpn 設定檔 · 針對舊客戶端的舊版 PPTP · 內建認證服務 · 面板內建SSH網關 · SSTP 超過 HTTPS · 核心WireGuard · Xray流量路由引擎 · 已停用 · 編輯配置 · 已啟用 · 仍由 %d 入站使用。先刪除它們。 · 隱藏步驟日誌 · 入站 · 初始化設定 · 已安裝 · IP轉發 · iproute2 · 核心模組 · 系統核心 · 日誌 · nftables · 尚無可用日誌。 · 在此主機上安裝更多核心。任何已安裝的東西都保持運作不變。 · 這裡沒有什麼好顯示的。 · 安裝選定的 · 選擇該伺服器應執行的 VPN 核心。僅安裝您選擇的核心，並且您可以稍後隨時新增或刪除核心。 Xray、RADIUS 和 SSH 內建於面板中且始終可用。 · 選擇要安裝的核心 · 卸載選定的 · 從此主機中刪除核心。與您保留的核心共享的要求（例如，IPsec 由 L2TP 和 IKEv2 共享）保留在原處。具有入站的核心在刪除之前無法刪除。 · 卸載核心 · 存在 · 載入所需的核心模組並啟用IP轉送。可以安全地重複運行。 · 重新運行安裝程序 · 現在重新啟動伺服器嗎？每個連線在重新啟動時都會斷開約一分鐘。 · 詳細資訊 · Xray、OpenVPN、OpenConnect、SSTP和RADIUS不受影響並持續運作。 L2TP 和 PPTP 保持離線狀態，直到您重新啟動。 · 稍後 · 重新啟動後載入 · 立即重新啟動 · 已安裝的套件 · 需要重新啟動才能完成設定 · 此核心不提供 L2TP 和 PPTP 所需的 PPP/L2TP 模組。安裝程式安裝了一個內核，並將其設定為啟動預設值。 Linux 僅在全新啟動時載入全新模組，因此需要重新啟動才能完成。 · 伺服器正在重新啟動 · 面板將無法存取約一分鐘，然後自動返回。該頁面將自行重新連線。 · 刷新 · 重啟 · 運行設置 · 設定完成 · 安裝完成，但有錯誤；檢查失敗的步驟 · 在 VPN 核心運作之前，主機需要進行一次性設定。它可以安全地在任何 Linux 發行版上運行，並且可以隨時重複。 · VPN 後端尚未設定 · 設定 VPN 後端... · 與下列人員分享主機需求 · 顯示步驟日誌 · 錯誤 · 空閒（無入境） · 未安裝 · 運行中 · 已停止 · 提取捆綁的守護程式 · 啟用IP轉發 · 設定IPsec（卡戎） · 載入核心模組 · 停止 · 各後端核心的狀態與控制 · 系統/配置 · 全部取消勾選 · 卸載控制台 · 已移除核心 · 入站由您要刪除的核心提供服務。選擇如何處理它們： · 也刪除入站 · 入站及其客戶端與核心一起刪除。 · 保留界內球 · 它們保留在清單中，但停止工作，直到再次安裝核心。 · 這些核心仍然有入站 · 保留，因為你仍然擁有的核心需要它 · 正在刪除核心... · 版本 · 已鎖定 · 即時日誌 · 此面板附帶了一個捆綁到二進位檔案中的固定、修補的 Xray 核心。不允許更改或更新核心版本。 · 重新啟動所有核心

</details>

<a id="panel-template-18"></a>
<details>
<summary>form/client.html</summary>

[web/html/form/client.html](web/html/form/client.html)

評論 · 主機 · 首次使用後開始 · 期間 · 自動續訂 · 到期後自動續訂。(0 = 禁用)(單位: 天) · 秘密 · 外部代理 · IP 限制 · 如果數量超過設定值，則禁用入站流量。（0 = 禁用） · IP 日誌 · IP 歷史日誌（要啟用被禁用的入站流量，請清除日誌） · 清除日誌 · 電子郵件 · 電子郵件必須完全唯一 · 啟用 · 到期時間 · 留空表示永不過期 · = 無限制（單位：GB) · 埠 · 重置流量 · 要找到你的訂閱 URL，請導航到“詳細資訊”。此外，你可以為多個客戶端使用相同的名稱。 · 請提供Telegram聊天ID。（在機器人中使用'/id'命令）或（@userinfobot · 總流量 · 驗證密碼 · 空白 = 動態位址 · 點選取得IP · 在此帳戶的匯出連結中使用中繼或 CDN 位址。這會更改鏈接，而不是伺服器偵聽器。保持停用狀態以使用伺服器位址。 · 標籤（可選），例如分公司 · MTProto代理 · 更改使用者名稱會更改身份驗證憑證。 · Telegram 聊天ID · 變更此使用者名稱後更新每台裝置上的配置。 · 客戶路由器的公共 IPv4 位址。對於共用隧道上的動態位址，將其留空。 · 可選的 NaiveProxy 身份驗證使用者名稱。留空以使用帳戶電子郵件。使用者名稱在此入站中必須是唯一的。 · 每 GB 天數 · 此經銷商可以建立的最小帳戶流量。 · 選擇日期 · 已過期 · 訂閱 · 密碼 · 備註 · 重置 · 安全 · 使用情況 · 使用者名稱

</details>

<a id="panel-template-19"></a>
<details>
<summary>form/inbound.html</summary>

[web/html/form/inbound.html](web/html/form/inbound.html)

啟用 · 監聽 · 接受 · 存取限制 · 帳戶 · 向用戶端通告與偵聽的主機或連接埠不同的主機或連接埠。 · 關閉 · 外部代理 · 一個帳戶可以在這裡擁有多少個設備或地址，以及達到上限時會發生什麼。 · 位元組如何移動，以及隨之而來的套接字選項和最終遮罩。 · 身份 · IKE埠（UDP），標準500。自訂客戶端可以使用不同的連接埠；每個入站可以使用自己的。 · IP 限制 · IP限制策略 · 正在收聽 · 此入站的每個帳戶的最大同時客戶端 IP 數。 0 = 無限制。用戶端自己的 IP 限制會覆寫此預設值。一個 NAT 後面的裝置共用一個 IP 併計為 1，因此這限制了位址而不是裝置。 · 大多數客戶端使用連接埠1701 · 大多數客戶端使用連接埠1723 · 已移動 · NAT-T端口 · NAT 穿越連接埠 (UDP)，標準 4500。在客戶端和伺服器之間偵測到 NAT 後使用。 · 網路 · 新入站 · 尚未建立。這就是您正在輸入的內容。 · 埠 · 協議 · 特定的選項 · 配額和計費 · 拒絕 · 安全 · 獨立埠 · 設定 · 嗅探 · SSTP 透過 TLS 建立 PPP 隧道；用戶端透過 TLS 在此 TCP 連接埠上進行連線。大多數客戶端使用連接埠 443（HTTPS 連接埠）。 · 儲存在入站行，並且在每個協定上都相同。 · TCP和UDP是不同的傳輸，因此兩者可以綁定相同的連接埠號碼。關（預設）：它們共用一個連接埠。 On：為TCP提供自己的連接埠。 · 此入站的位址和解析器將交給其用戶端。 · 此協定用於進行身份驗證的憑證和機密。 · TLS，REALITY 以及此入站提供的證書。 · 傳輸配置 · UDP 此 AmneziaWG 介面偵聽的連接埠。 51821 是約定，但每個 awg 入站都是其自己的接口，並且需要其自己的端口，因此其他入站必須不同。 · UDP 此 WireGuard 介面偵聽的連接埠。 51820 是約定，但每個 wg-c 入站都是其自己的接口，並且需要其自己的端口，因此其他入站必須不同。 · 核心從連接中讀取的內容來路由它。 · 這個入站的名稱以及監聽位置。 · 當帳戶已達到其 IP 限制且新的客戶端 IP 連線時：拒絕新的用戶端 IP，或接受它並中斷該帳戶最舊的 IP（其所有連線）。適用於此入站的每個帳戶。 · 到期時間 · 上次重置 · 留空表示永不過期 · = 無限制（單位：GB) · 留空表示監聽所有 IP · 每日 · 每小時 · 每月 · 從不 · 每週 · 按指定間隔自動重置流量計數器 · 流量重置 · 生效閾值 · 將此入站的每個帳戶限制在固定速率。限制以帳戶為單位：每個客戶各自享有該速率，而不是共用一個總額。 · 下載 · 每個帳戶的下載速率，單位 KB/s。0 = 不限制。 · = 從一開始就限制。(單位: GB) · 分別設定下載和上傳速率。關閉時，同一速率分別限制每個方向 (不是合計總量)。 · 分別設定方向 · 速度限制 · 上傳 · 每個帳戶的上傳速率，單位 KB/s。0 = 不限制。 · 速率 · 每個帳戶的速率，單位 KB/s。下載和上傳分別以此速率限制。0 = 不限制。 · 總流量 · 客戶超過閾值後，流量以更高倍率計算。閾值以內的流量按正常計算。 · = 對全部流量生效。(單位: GB) · 流量倍率 · 倍率 · 超過閾值的流量以幾倍計入客戶配額。例如，2 表示 10 MB 用量以 20 MB 計算。 · TCP端口 · UDP埠 · 此伺服器 · 伺服器/位置 · 選擇日期 · 備註

</details>

<a id="panel-template-20"></a>
<details>
<summary>form/inbound_legacy.html</summary>

[web/html/form/inbound_legacy.html](web/html/form/inbound_legacy.html)

啟用 · 監聽 · 接受 · 關閉 · IKE埠（UDP），標準500。自訂客戶端可以使用不同的連接埠；每個入站可以使用自己的。 · IP 限制 · IP限制策略 · 此入站的每個帳戶的最大同時客戶端 IP 數。 0 = 無限制。用戶端自己的 IP 限制會覆寫此預設值。一個 NAT 後面的裝置共用一個 IP 併計為 1，因此這限制了位址而不是裝置。 · 大多數客戶端使用連接埠1701 · 大多數客戶端使用連接埠1723 · NAT-T端口 · NAT 穿越連接埠 (UDP)，標準 4500。在客戶端和伺服器之間偵測到 NAT 後使用。 · 埠 · 拒絕 · 獨立埠 · SSTP 透過 TLS 建立 PPP 隧道；用戶端透過 TLS 在此 TCP 連接埠上進行連線。大多數客戶端使用連接埠 443（HTTPS 連接埠）。 · TCP和UDP是不同的傳輸，因此兩者可以綁定相同的連接埠號碼。關（預設）：它們共用一個連接埠。 On：為TCP提供自己的連接埠。 · UDP 此 AmneziaWG 介面偵聽的連接埠。 51821 是約定，但每個 awg 入站都是其自己的接口，並且需要其自己的端口，因此其他入站必須不同。 · UDP 此 WireGuard 介面偵聽的連接埠。 51820 是約定，但每個 wg-c 入站都是其自己的接口，並且需要其自己的端口，因此其他入站必須不同。 · 當帳戶已達到其 IP 限制且新的客戶端 IP 連線時：拒絕新的用戶端 IP，或接受它並中斷該帳戶最舊的 IP（其所有連線）。適用於此入站的每個帳戶。 · 到期時間 · 上次重置 · 留空表示永不過期 · = 無限制（單位：GB) · 留空表示監聽所有 IP · 每日 · 每小時 · 每月 · 從不 · 每週 · 按指定間隔自動重置流量計數器 · 流量重置 · 生效閾值 · 將此入站的每個帳戶限制在固定速率。限制以帳戶為單位：每個客戶各自享有該速率，而不是共用一個總額。 · 下載 · 每個帳戶的下載速率，單位 KB/s。0 = 不限制。 · = 從一開始就限制。(單位: GB) · 分別設定下載和上傳速率。關閉時，同一速率分別限制每個方向 (不是合計總量)。 · 分別設定方向 · 速度限制 · 上傳 · 每個帳戶的上傳速率，單位 KB/s。0 = 不限制。 · 速率 · 每個帳戶的速率，單位 KB/s。下載和上傳分別以此速率限制。0 = 不限制。 · 總流量 · 客戶超過閾值後，流量以更高倍率計算。閾值以內的流量按正常計算。 · = 對全部流量生效。(單位: GB) · 流量倍率 · 倍率 · 超過閾值的流量以幾倍計入客戶配額。例如，2 表示 10 MB 用量以 20 MB 計算。 · TCP端口 · UDP埠 · 此伺服器 · 伺服器/位置 · 選擇日期 · 協議 · 備註

</details>

<a id="panel-template-21"></a>
<details>
<summary>form/outbound.html</summary>

[web/html/form/outbound.html](web/html/form/outbound.html)

偽裝 · 客戶端 · 加密 · 主機 · 無 · 電子郵件 · UUID · 版本 · 流量 · 心跳 · 介面名稱 · 隨機 · TCP keepalive空閒（秒） · TCP 保活間隔（秒） · TCP未確認資料逾時（毫秒） · 類型 · 地址 · 間隔 · 客戶 · 網路 · 埠 · 公鑰 · 不使用 gRPC 標頭 · 最大並行數 · 最大連線數 · 行動 · 位址連接埠策略 · TUIC 需要一個非空 ALPN。使用h3。 · 適用於 · 陣列 · 驗證密碼 · 權威 · BBR（自动） · 二進位數據 · Brutal 下載速度 · Brutal 上傳速度 · 以逗號分隔的網域規則，例如網域名稱：example.com，完整：example.com · 並發性 · 擁擠 · 訂製桌子 · CWND乘數 · 偵錯 · 延遲 · 延迟（毫秒） · 撥號器代理 · 禁用路径 MTU 禁用 · 下行（MB/s） · 下載速度 · ECH 配置列表 · 输入SHA256指纹（base64） · 強制使用 Brutal · 片段 · 標頭定制 · 標頭 DNS · 标头 DTLS 1.2 · 标头 SRTP · 標頭 uTP · 标题微信视频 · 标头 WireGuard · 心跳期 · 跳躍間隔（秒） · 跳埠 · 空閒會話超時，以秒為單位。 30留空。該值必須大於5；會話庫將較小的值替換為 30。 · 保持可供重複使用的最小空閒會話數。每個都消耗記憶體和連接。將預設值留空。 · 檢查空閒會話的時間間隔，以秒為單位。將 30 留空。該值必須超過 5。此客戶端設定不需要與伺服器相符。 · 空閒檢查 · 空閒超時 · 初始化連線視窗 · 初始化连接接收 · 初始化流接收 · 初始化流視窗 · IP 被阻止 · 保持活力 · 保持生存期 · 保持存活期 · 保活間隔，以秒為單位。將核心預設值 10 留空。 · 長度 · 最大連線視窗 · 最大连接接收 · 每个帖子的最大字节数 · 最大空闲超时（秒） · 最大傳入流 · 最大請求次數 · 最大可重复使用秒数 · 最大重复使用次数 · 最大發送視窗 · 最大分裂 · 最大碼流接收 · 最大码流窗口 · 最小空閒時間 · 最小上传间隔（毫秒） · 原始 mKCP · mldsa65 验证 · 模式 · 多模式 · ALPN 必須與伺服器相符。除非伺服器另有配置，否則使用 h3。不匹配會導致 TLS 握手失敗。 · 本機模式使用 UDP 的 QUIC 資料報。 quic模式透過可靠的QUIC流承載UDP；封包遺失可能會延遲後面的封包。 · 無內核屯 · 不可重複使用 · 噪音 · 混淆密碼 · 可選的單獨的 NaiveProxy 使用者名稱。留空以使用帳戶電子郵件作為 HTTP 基本使用者名稱。 · 為每個連線開啟一個新會話，而不是重複使用空閒會話。這增加了握手，並且可以在伺服器或網路設備錯誤地處理會話重複使用時提供協助。 · 數據包 · 最大填充量 · 最小填充量 · 同行 · 滲透 · 使用 SHA256 或舊版 MD5 指紋固定 SSH 伺服器主機金鑰。留空以信任第一個觀察到的密鑰，該密鑰將被記錄以供以後固定。不符的固定密鑰會拒絕連線。 · 固定的同行证书 Sha256 · QUIC擁塞控制演算法。伺服器必須支援；所選演算法可能因方向而異。 · QUIC 參數 · 蘭德範圍 · 重定向 · 保留 · 旋轉變壓器 · 回應類型 · 路線標記 · 規則 · 使用 TLS 握手發送第一個請求以節省一次往返。第一個請求是可重播的。僅當伺服器支援時才啟用。 · 伺服器名稱指示 · 伺服器 · 短ID · 單一 qtype（例如 28）或清單 /range（例如 1、3、23-24） · 字串 · TCP 口罩 · 伺服器上的帳號信箱，用於流量統計。它也是預設的 HTTP Basic 使用者名稱。 · UDP 跳 · UDP 最大跳数间隔 · UDP 跳频间隔最小值（秒） · UDP 跳埠 · UDP 口罩 · UDP 超過 TCP · UDP繼電器 · 上行鏈路（MB/s） · 上传速度 · 0（BBR 模式），例如 100 mbps · 0 = 默认 · 按名称验证对等证书 · Vision 預連接 · Vision 種子 · 撥號端使用的 HTTP 版本。TCP 使用 TLS 上的 HTTP/2；UDP 使用 QUIC 上的 HTTP/3，在封包遺失較多的網路通常較快，但無法用於封鎖 UDP 的網路。無論選擇一種或兩種，伺服器都必須啟用對應的監聽。變更此設定也會更新下方的傳輸方式與 ALPN。 · 勞工 · X-填充字节 · XHTTP 對象 · xudp并发 · 保留已儲存的一個 · 多路複用器 · 服務名稱 · 策略 · 域名 · 設定撥號器代理程式時忽略：撥號器代理程式優先且介面從不綁定。 · 連結 · 傳送通過 · SSH 伺服器位址 · 安全設定 · 私鑰 · 主機金鑰引腳 · 金鑰密碼 · 密碼 · SSH 端口 · 狀態 · 用戶名 · 標籤 · 唯一標籤 · 刪除儲存的秘密 · 從檔案匯入 · 選擇一個文件 · 更改隧道類型會取代此隧道。每個欄位都必須重新輸入，包括金鑰和密碼，因為儲存的屬於先前的協定。 · 開啟核心設置 · 此出站已固定到隧道的設備，因此除非您需要特定的來源位址，否則請將其留空。那麼它必須是隧道本身擁有的位址；其他任何內容（包括主機名稱）都將被忽略，隧道將按原樣使用。 · 隧道狀態 · 逗號分隔的項目 · 允許的 IP · 域策略 · 端點 · 共享金鑰 · 金鑰 · 路徑 · 協議 · 重置 · 安全 · 傳輸 · 使用者名稱

</details>

<a id="panel-template-22"></a>
<details>
<summary>form/protocol/anytls.html</summary>

[web/html/form/protocol/anytls.html](web/html/form/protocol/anytls.html)

客戶端數量 · 偽裝會話前幾筆記錄的 TLS 記錄大小，這是審查員無需解密任何內容即可測量的部分。每一行都是規則：「stop=N」在第 N 筆記錄之後結束填充，「N=min-max」給出記錄 N 填充的大小範圍（逗號將一筆記錄分成幾筆）。伺服器的方案是權威方案，因此使用不同方案連接的用戶端在握手期間將獲得該方案。除非有原因，否則請將其留空：內建預設值是其他人使用的方案，而唯一的方案本身就是指紋。 · 每行一條規則。空並不是「無填充」：它意味著內建的預設方案，這是大多數部署應該保留的。 · 填充方案 · 密碼 · 客戶 · 電子郵件 · AnyTLS 需要 TLS 加密。 A 明文偵聽器僅適用於受信任的 TLS 終止符後面。將其直接暴露在互聯網上可以消除加密和偽裝。 · Clash 和 mihomo 不會匯出此不支援的 AnyTLS 組合。對於這些客戶端，將 TCP 與 TLS 結合使用。相容的客戶端仍然可以使用原始訂閱。 · 此入站未執行 TLS

</details>

<a id="panel-template-23"></a>
<details>
<summary>form/protocol/awg.html</summary>

[web/html/form/protocol/awg.html](web/html/form/protocol/awg.html)

主機 · 接受 · 允許連線的客戶端相互存取 · 同時到達其他入站的用戶端（兩個入站都必須啟用此功能） · 備用端點（中繼/CDN 主機：連接埠）寫入產生的用戶端設定和 QR，而不是該伺服器的位址。客戶撥打第一個有效的電話。停止使用面板主機。 · 儲存時自動分配 · 自動管理的連續區塊。隨著客戶的添加而自動增長。 · 客戶端到客戶端 · 交叉入站 · DPI 混淆參數。這些必須在客戶端上匹配，生成的配置和 QR 會自動嵌入客戶端，因此您很少需要接觸它們。魔術標頭 (H1-H4) 由服務器鑄造。 · 外部代理 · IP範圍 · 預共享金鑰 · 拒絕 · 伺服器公鑰 · 使用者限制 · 使用者限制策略 · 當帳戶已達到其設備限制並且另一台設備連接時：拒絕新設備，或接受它並斷開該帳戶最舊的設備的連接。 · 埠 · 可選的額外對稱保護。伺服器為每個帳戶產生一個預先共用金鑰；無需手動鑰匙。 · 每個帳戶的設備插槽。每個插槽都有自己的金鑰、設定和隧道 IP。在每個設備上使用單獨的配置；重複使用一個配置共享一個插槽。 · AmneziaWG 握手之前發送的垃圾資料包數量。 · 初始握手資料包中新增了垃圾資料。 · 握手回應中新增了垃圾資料。 · 伺服器產生的 cookie 封包標頭。 · 伺服器產生的用於初始握手的標頭。 · 伺服器產生的握手回應標頭。 · 伺服器產生的傳輸資料包標頭。 · 最大垃圾資料包大小（以位元組為單位）。 · 最小垃圾資料包大小（以位元組為單位）。 · 伺服器公鑰是在儲存入站時自動產生的。 · 備註

</details>

<a id="panel-template-24"></a>
<details>
<summary>form/protocol/dokodemo.html</summary>

[web/html/form/protocol/dokodemo.html](web/html/form/protocol/dokodemo.html)

目標埠 · 網路 · 埠 · 埠映射 · 目標地址 · 跟隨重定向

</details>

<a id="panel-template-25"></a>
<details>
<summary>form/protocol/gre.html</summary>

[web/html/form/protocol/gre.html](web/html/form/protocol/gre.html)

0 = 内核默认值 · 允許連線的客戶端相互存取 · 允许未加密 · 也接受封裝在 UDP (FOU) 中的 GRE，適用於 NAT 後面無法通過協議 47 的對等點。僅限 LINUX 和 OPENWRT：MikroTik、Cisco 和 Keenetic 不實現 FOU，這就是為什麼它與 IPsec 交換器分開而不是與其捆綁在一起的原因。不使用它的對等點不受影響。要求在帳戶中填寫對等方的公共 IP：留空的對等方（動態）始終透過普通 GRE 提供服務，因為 UDP 包裝的流量不攜帶伺服器可以從中獲悉不斷變化的位址的任何內容。 · 同時到達其他入站的用戶端（兩個入站都必須啟用此功能） · 儲存時自動分配 · 自動管理的連續區塊。隨著客戶的添加而自動增長。 · 客戶端到客戶端 · 交叉入站 · FOU端口 · IP範圍 · IPsec PSK · 繼續接受沒有 IPsec 到達的隧道。關閉此功能以要求加密：然後丟棄裸協定 47 資料包，因此任何仍配置為普通 GRE 的路由器都會停止運作。在迁移现有客户时将其保留。 · 保留为 0 让内核选择，这几乎总是正确的：正确的值因模式而异（对于普通 GRE 为 1476，在 FOU 或 IPsec 下较少）并且内核已经知道适用哪一个。 GRE 不協商 MTU，因此如果您覆寫它，也要在路由器上設定它。 · 封装报文的外层TTL。 · 对等路由器 · UDP封裝 · FOU偵聽器綁定的UDP連接埠。必須與對等方上的 encap-dport 相符。 · 使用者限制 · 在面板的共用 strongSwan 守護程式上將隧道包裝在 IPsec（ESP 傳輸模式）中。在路由器上，這是一個 IPsec 對等點以及隧道=no 的 GRE 協定策略。 · 每個帳戶允許的對等路由器。每一個都使用一個隧道位址。在用戶端帳戶上設定每個對等點的公用 IP。零預留16個插槽；最多 64。 · 用於路由器身份驗證的預先共用金鑰。自動產生密鑰；如果您需要不同的密鑰，請更換它。 · FOU（UDP封裝） · IPsec 預共用金鑰 · IPsec

</details>

<a id="panel-template-26"></a>
<details>
<summary>form/protocol/http.html</summary>

[web/html/form/protocol/http.html](web/html/form/protocol/http.html)

允許透明 · 密碼 · 使用者名稱

</details>

<a id="panel-template-27"></a>
<details>
<summary>form/protocol/hysteria.html</summary>

[web/html/form/protocol/hysteria.html](web/html/form/protocol/hysteria.html)

客戶端數量 · 授權 · 客戶 · 電子郵件 · 版本

</details>

<a id="panel-template-28"></a>
<details>
<summary>form/protocol/ikev2.html</summary>

[web/html/form/protocol/ikev2.html](web/html/form/protocol/ikev2.html)

主機 · 無 · 接受 · 在匯出的憑證和帳戶資訊中通告備用伺服器位址（中繼/連接埠轉送主機），而不是面板主機。每個端點新增一個條目。 · 允許連線的客戶端相互存取 · 同時到達其他入站的用戶端（兩個入站都必須啟用此功能） · 儲存時自動分配 · 認證方式 · 自動管理的連續區塊（10.6.x）。隨著客戶的添加而自動增長。 · 證書來源 · 客戶端到客戶端 · 內容 · 交叉入站 · EAP-MSCHAPv2（使用者名稱/密碼） · 外部代理 · 生成 · 產生自簽名證書 · 客戶端如何進行身份驗證。 EAP-MSCHAPv2 使用每個帳戶的使用者名稱/密碼。 PSK 對每個人使用一個共享秘密。 EAP-TLS 需要每個裝置都有一個用戶端憑證。 · IP範圍 · 相互證書（EAP-TLS） · 路徑 · PSK（共享金鑰） · 拒絕 · TLS 證書 · 使用者限制 · 使用者限制策略 · 當帳戶已達到其設備限制並且另一台設備連接時：拒絕新設備，或接受它並斷開該帳戶最舊的設備的連接。 · 埠 · 憑證 · 自動偵測伺服器 IP · 證書路徑 · 關鍵路徑 · 伺服器位址（SAN） · 伺服器憑證 · 伺服器金鑰 · 所有客戶的共享秘密 · 每個帳戶的最大同時設備數，每個都有自己的隧道 IP。預設 10 個，最多 64 個。零為每個帳戶保留 16 個 IP 位址，並不意味著無限制。 · 使用面板的 TLS 證書路徑 · 所有裝置都使用相同的預共用金鑰。此入站有一個帳戶擁有路由、流量配額和設備限制。正常編輯該帳戶；設備不輸入單獨的使用者名稱或密碼。 · PSK 對每台裝置使用共享金鑰 · 已過期 · 自簽 · 預共享金鑰 · 備註

</details>

<a id="panel-template-29"></a>
<details>
<summary>form/protocol/l2tp.html</summary>

[web/html/form/protocol/l2tp.html](web/html/form/protocol/l2tp.html)

主機 · 接受 · 在匯出的憑證和帳戶資訊中通告備用伺服器位址（中繼/連接埠轉送主機），而不是面板主機。每個端點新增一個條目。 · 允許客戶端在沒有 IPsec 加密的情況下進行連線（連接埠 1701 上的原始 L2TP） · 允許連線的客戶端相互存取 · 允許原始（無 PSK） · 同時到達其他入站的用戶端（兩個入站都必須啟用此功能） · 客戶端到客戶端 · 交叉入站 · 外部代理 · IP範圍 · IPsec PSK · 拒絕 · 使用者限制 · 使用者限制策略 · 當帳戶已達到其設備限制並且另一台設備連接時：拒絕新設備，或接受它並斷開該帳戶最舊的設備的連接。 · 埠 · 留空以自動分配範圍。當目前範圍已滿時，將會新增範圍。 · 每個帳戶的最大同時設備數，每個都有自己的隧道 IP。預設 10 個，最多 64 個。零為每個帳戶保留 16 個 IP 位址，並不意味著無限制。 · IPsec · 預共享金鑰 · 備註

</details>

<a id="panel-template-30"></a>
<details>
<summary>form/protocol/mtproto.html</summary>

[web/html/form/protocol/mtproto.html](web/html/form/protocol/mtproto.html)

主機 · 備用端點（中繼/CDN 主機：連接埠）寫入每個帳戶的 tg:// 鏈接，而不是該伺服器的位址。擁有自己的外部代理程式集的帳戶使用該代理程式而不是該代理程式。停止使用面板主機。 · 外部代理 · 埠 · 只有流量經過 Telegram 中間代理中繼，廣告標籤才會計數，而這條路徑屬於代理行程本身。只要設定了標籤，該入站上的所有帳戶都會直接從本伺服器出站，你的出站路由規則對它們全部無效。Telegram 會用本伺服器的出站 IP 與連接埠推導中間代理工作階段金鑰，因此把這些流量送進 Xray 會改變連接埠並導致交握失敗。清空廣告標籤即可讓該入站經由 Xray 路由。 · 廣告標籤會關閉該入站的 Xray 路由 · 經典模式 · 最初的混淆傳輸（金鑰無前綴）。相容性最好，但也最容易被 DPI 識別。關閉後代理將拒絕普通金鑰。 · 安全模式 (dd) · 隨機填充模式（金鑰 dd 前綴）。隱藏封包長度特徵，規避 DPI。 · 偽裝 TLS 模式 (ee) · 偽裝 TLS（金鑰 ee 前綴）：流量看起來像存取下方網域的普通 HTTPS 工作階段，是抗封鎖能力最強的模式。 · 偽裝 TLS 網域 · 偽裝 TLS 連結所模仿的網域，會編碼進該入站的每個 ee 金鑰。請選擇一個真實可存取、看起來合理且未被封鎖的 HTTPS 網站。修改它會使已經發出的 ee 連結失效。 · 使用者限制 · 每個帳戶同時在線的用戶端 IP 上限，由代理自身執行（超出的連線會被拒絕）。預設值為 10；0 並非不限制，而是允許 16 個。NAT 後共用同一 IP 的多台裝置算作一個。 · 備註

</details>

<a id="panel-template-31"></a>
<details>
<summary>form/protocol/naive.html</summary>

[web/html/form/protocol/naive.html](web/html/form/protocol/naive.html)

客戶端數量 · 404未找到 · 此伺服器上的目錄，用作靜態網站。它需要一個index.html，或根路徑傳回一個目錄列表，而真正的網站不會這樣做。目錄中的所有內容都是公開可讀的，因此請勿將其指向您不會發布的任何內容。 · 目錄 · 固定字串 · 化裝舞會 · 網路 · 密碼 · 回應正文 · 逐字返回每個路徑，因此整個網站是一頁。作為快速佔位符很好，但作為偽裝很弱：用相同位元組回答每個 URL 的主機很容易被發現。 · 反向代理 · 靜態文件 · TCP、UDP（兩者） · 要中繼的站點。選擇一個適合該伺服器的主機名稱、載入速度快且本身不會在您的使用者所在位置被封鎖的選項：每個未經身份驗證的請求（包括審查員的請求）都會從中即時取得。請求是從該伺服器發出的，因此其位址就是上游站點看到的位址。 · 類型 · 上游URL · 用戶名 · 未經身份驗證的訪客會得到什麼。 404 傳回簡單的 Not Found。靜態檔案提供該伺服器磁碟上的目錄。反向代理獲取真實站點並轉發它，這是最有說服力的選項，如果您有要指向的站點，也是可以選擇的選項。固定字串為每條路徑傳回一個固定體。 · 聽者說的是哪個 HTTP 版本。 TCP 透過 TLS 為 HTTP/2 提供服務，這是天真的客戶端預設使用的內容，並且可以在任何地方混合使用。 UDP 比 QUIC 為 HTTP/3 提供服務：在有損路徑上速度更快，但某些網路會直接限製或阻止 UDP/443。兩者都提供服務可以讓客戶自行選擇。 · 客戶 · 電子郵件 · NaiveProxy 使用 HTTP 基本驗證。 Base64 編碼不是加密。 A 明文監聽器僅屬於受信任的 TLS 終止符之後；將其暴露在網際網路上會洩露帳戶密碼。 · 如果沒有 TLS，每個帳戶密碼都會以明文形式發送

</details>

<a id="panel-template-32"></a>
<details>
<summary>form/protocol/openconnect.html</summary>

[web/html/form/protocol/openconnect.html](web/html/form/protocol/openconnect.html)

主機 · 無 · 接受 · 在匯出的憑證和帳戶資訊中通告備用伺服器位址（中繼/連接埠轉送主機），而不是面板主機。每個端點新增一個條目。 · 允許連線的客戶端相互存取 · 同時到達其他入站的用戶端（兩個入站都必須啟用此功能） · 儲存時自動分配 · 自動管理的連續區塊（10.4.x）。隨著客戶的添加而自動增長。 · 證書來源 · 客戶端到客戶端 · 內容 · 交叉入站 · 外部代理 · 產生自簽名證書 · IP範圍 · 路徑 · 拒絕 · TLS 證書 · 使用者限制 · 使用者限制策略 · 當帳戶已達到其設備限制並且另一台設備連接時：拒絕新設備，或接受它並斷開該帳戶最舊的設備的連接。 · 埠 · 憑證 · 證書路徑 · 關鍵路徑 · 伺服器憑證 · 伺服器金鑰 · 每個帳戶的最大同時設備數，每個都有自己的隧道 IP。預設 10 個，最多 64 個。零為每個帳戶保留 16 個 IP 位址，並不意味著無限制。 · 使用面板的 TLS 證書路徑 · 已過期 · 自簽 · 備註

</details>

<a id="panel-template-33"></a>
<details>
<summary>form/protocol/openvpn.html</summary>

[web/html/form/protocol/openvpn.html](web/html/form/protocol/openvpn.html)

主機 · 接受 · AEAD，現代 · 所有設備 · 允許連線的客戶端相互存取 · 同時到達其他入站的用戶端（兩個入站都必須啟用此功能） · 儲存時自動分配 · CBC，舊版 · 證書來源 · 證書 · 客戶端配置 · 客戶端到客戶端 · 內容 · 內容：貼上或產生面板中儲存的PEM。檔案路徑：將 OpenVPN 指向伺服器上已有的現有憑證檔案 - 不會產生或寫入任何內容。 · 交叉入站 · 定制 · 外部代理 · 檔案路徑 · 友善名稱 · 產生自簽名CA · IP範圍 · OpenVPN Connect 中匯入的設定檔顯示的名稱，以 `setenv FRIENDLY_NAME` 形式寫入 .ovpn。留空以忽略它，應用程式將回退到檔案名稱。 · 新設備 · 舊設備 · 拒絕 · TCP 配置（.ovpn） · UDP 配置（.ovpn） · 使用者限制 · 使用者限制策略 · 當帳戶已達到其設備限制並且另一台設備連接時：拒絕新設備，或接受它並斷開該帳戶最舊的設備的連接。 · 將 TLS 控制通道封裝在預先共用金鑰中，從而對偵測器隱藏握手。可選：將其關閉，無需鑰匙。在即時入站中變更此設定意味著每個客戶端都必須重新匯入其設定檔。 · 埠 · 自動生成 · 從 CA 自動生成 · 自動管理的地址區塊。 UDP 使用 10.2.x，TCP 使用對應的 10.3.x 範圍。該區塊隨著客戶端的添加而增長。 · CA 證書文件 · CA 金鑰 · 模式 · 伺服器憑證 · 伺服器證書文件 · 伺服器金鑰 · 伺服器密鑰文件 · 每個帳戶的最大同時設備數，每個都有自己的隧道 IP。預設 10 個，最多 64 個。零為每個帳戶保留 16 個 IP 位址，並不意味著無限制。 · TLS-加密金鑰文件 · CA證書 · tls-crypt 金鑰 · 備註

</details>

<a id="panel-template-34"></a>
<details>
<summary>form/protocol/pptp.html</summary>

[web/html/form/protocol/pptp.html](web/html/form/protocol/pptp.html)

主機 · 接受 · 在匯出的憑證和帳戶資訊中通告備用伺服器位址（中繼/連接埠轉送主機），而不是面板主機。每個端點新增一個條目。 · 允許連線的客戶端相互存取 · 同時到達其他入站的用戶端（兩個入站都必須啟用此功能） · 客戶端到客戶端 · 交叉入站 · 外部代理 · IP範圍 · 拒絕 · 使用者限制 · 使用者限制策略 · 當帳戶已達到其設備限制並且另一台設備連接時：拒絕新設備，或接受它並斷開該帳戶最舊的設備的連接。 · 埠 · 留空以自動分配範圍。當目前範圍已滿時，將會新增範圍。 · 每個帳戶的最大同時設備數，每個都有自己的隧道 IP。預設 10 個，最多 64 個。零為每個帳戶保留 16 個 IP 位址，並不意味著無限制。 · 備註

</details>

<a id="panel-template-35"></a>
<details>
<summary>form/protocol/shadowsocks.html</summary>

[web/html/form/protocol/shadowsocks.html](web/html/form/protocol/shadowsocks.html)

加密 · 客戶端數量 · 密碼 · 客戶 · 電子郵件 · 網路 · 重置

</details>

<a id="panel-template-36"></a>
<details>
<summary>form/protocol/socks.html</summary>

[web/html/form/protocol/socks.html](web/html/form/protocol/socks.html)

啟用 · 密碼 · 使用者名稱

</details>

<a id="panel-template-37"></a>
<details>
<summary>form/protocol/ssh.html</summary>

[web/html/form/protocol/ssh.html](web/html/form/protocol/ssh.html)

主機 · 接受 · 替代端點（中繼/CDN 主機：連接埠）寫入產生的用戶端配置而不是該伺服器的位址。停止使用面板主機。 · 外部代理 · IP 限制 · IP限制策略 · 拒絕 · 當帳戶已達到其 IP 限制且新的用戶端 IP 連線時：拒絕新的用戶端 IP，或接受它並中斷該帳戶最舊的 IP（其所有會話）的連線。 · 埠 · 每個帳戶最大同時來源 IP：預設 10，最大 64，零無限制。一個 NAT 後面的設備算一個 IP。在限制時，拒絕新的 IP 或驅逐最舊的 IP。 · 備註

</details>

<a id="panel-template-38"></a>
<details>
<summary>form/protocol/sstp.html</summary>

[web/html/form/protocol/sstp.html](web/html/form/protocol/sstp.html)

主機 · 無 · 接受 · 在匯出的憑證和帳戶資訊中通告備用伺服器位址（中繼/連接埠轉送主機），而不是面板主機。每個端點新增一個條目。 · 允許連線的客戶端相互存取 · 同時到達其他入站的用戶端（兩個入站都必須啟用此功能） · 儲存時自動分配 · 自動管理的連續區塊（10.5.x）。隨著客戶的添加而自動增長。 · 證書來源 · 客戶端到客戶端 · 內容 · 交叉入站 · 外部代理 · 產生自簽名證書 · IP範圍 · 路徑 · 拒絕 · TLS 證書 · 使用者限制 · 使用者限制策略 · 當帳戶已達到其設備限制並且另一台設備連接時：拒絕新設備，或接受它並斷開該帳戶最舊的設備的連接。 · 埠 · 憑證 · 證書路徑 · 關鍵路徑 · 伺服器憑證 · 伺服器金鑰 · 每個帳戶的最大同時設備數，每個都有自己的隧道 IP。預設 10 個，最多 64 個。零為每個帳戶保留 16 個 IP 位址，並不意味著無限制。 · 使用面板的 TLS 證書路徑 · 已過期 · 自簽 · 備註

</details>

<a id="panel-template-39"></a>
<details>
<summary>form/protocol/trojan.html</summary>

[web/html/form/protocol/trojan.html](web/html/form/protocol/trojan.html)

客戶端數量 · 密碼 · 客戶 · 電子郵件 · 後備措施 · 路徑

</details>

<a id="panel-template-40"></a>
<details>
<summary>form/protocol/tuic.html</summary>

[web/html/form/protocol/tuic.html](web/html/form/protocol/tuic.html)

客戶端數量 · UUID · 0-RTT握手 · 认证超时 · 拥塞控制 · 心跳 · 新開啟的連線在伺服器丟棄它之前可以保持未經身份驗證的時間多長時間。簡短是好的：它可以阻止未經身份驗證的對等方保持 QUIC 狀態打開。僅當非常慢路徑上的用戶端在完成身份驗證之前斷開連線時才提高該值。 · 空閒連線上keepalive資料包之間的時間間隔。這些可以使 NAT 或防火牆映射保持活動狀態，這樣空閒的隧道就不會悄無聲息地消失。較低的值在激進的 NAT 後面更加穩健，並且會花費更多的電池和流量。 · 密碼 · 此偵聽器的 QUIC 擁塞控制器。 BBR 通常会在有损或长距离路径上获胜，因为它会根据测量的带宽进行调整，而不是在每个丢失的数据包上进行回退，这就是 TUIC 值得使用的首要原因。 Cubic 是安全的、易於理解的預設值，並且與網路的 TCP 流的功能相符。新的 Reno 較舊、溫和，主要在 BBR 擠佔小鏈路上的其他流量時有用。 · 秒 · UDP 超时 · 客戶 · 電子郵件 · UDP 關聯的伺服器端空閒逾時。留出足夠的時間進行空閒遊戲或語音會話。 · 允許傳回的客戶端使用開啟資料包發送其第一個請求。這節省了一次往返，但第一個請求是可重播的。僅當客戶端支援時才啟用。 · 用戶端必須將 ALPN 設定為 h3 · TUIC 需要 ALPN 中的 h3。產生的連結已經包含它。手動輸入設定檔時，設定此值以避免 TLS 握手失敗。

</details>

<a id="panel-template-41"></a>
<details>
<summary>form/protocol/tun.html</summary>

[web/html/form/protocol/tun.html](web/html/form/protocol/tun.html)

介面名稱 · MTU IPv4 · 汽車 · 自動出站 · 自動路由表 · DNS伺服器 · 閘道 · 最大傳輸單元。資料包的最大大小。預設值為 1500 · TUN 介面的名稱。預設值為 'xray0' · 用戶級別 · 通過此入站的所有連接都將使用此用戶級別。預設值為 0

</details>

<a id="panel-template-42"></a>
<details>
<summary>form/protocol/vless.html</summary>

[web/html/form/protocol/vless.html](web/html/form/protocol/vless.html)

加密 · 無 · 客戶端數量 · 清除 · 流量 · 取得新金鑰 · ML-KEM-768（後量子） · 隨機 · 重置 · VLESS over TLS 或 TCP 傳輸上的 REALITY 需要 xtls-rprx-vision。對於任何其他傳輸，請將其保留為“無”。 · X25519（非後量子） · 客戶 · 客戶設定 · 適用於該入站上所有帳戶的協議設定。 · 電子郵件 · 後備措施 · Vision 種子 · 安全設定 · 路徑

</details>

<a id="panel-template-43"></a>
<details>
<summary>form/protocol/vmess.html</summary>

[web/html/form/protocol/vmess.html](web/html/form/protocol/vmess.html)

客戶端數量 · 客戶 · 電子郵件 · 安全

</details>

<a id="panel-template-44"></a>
<details>
<summary>form/protocol/wgc.html</summary>

[web/html/form/protocol/wgc.html](web/html/form/protocol/wgc.html)

主機 · 接受 · 允許連線的客戶端相互存取 · 同時到達其他入站的用戶端（兩個入站都必須啟用此功能） · 備用端點（中繼/CDN 主機：連接埠）寫入產生的用戶端設定和 QR，而不是該伺服器的位址。客戶撥打第一個有效的電話。停止使用面板主機。 · 儲存時自動分配 · 自動管理的連續區塊（10.7.x）。隨著客戶的添加而自動增長。 · 客戶端到客戶端 · 交叉入站 · 外部代理 · IP範圍 · 預共享金鑰 · 拒絕 · 伺服器公鑰 · 使用者限制 · 使用者限制策略 · 當帳戶已達到其設備限制並且另一台設備連接時：拒絕新設備，或接受它並斷開該帳戶最舊的設備的連接。 · 埠 · 可選的額外對稱保護。伺服器為每個帳戶產生一個預先共用金鑰；無需手動鑰匙。 · 每個帳戶的設備插槽。每個插槽都有自己的金鑰、設定和隧道 IP。在每個設備上使用單獨的配置；重複使用一個配置共享一個插槽。 · 伺服器公鑰是在儲存入站時自動產生的。 · 備註

</details>

<a id="panel-template-45"></a>
<details>
<summary>form/protocol/wireguard.html</summary>

[web/html/form/protocol/wireguard.html](web/html/form/protocol/wireguard.html)

保持活力 · 無內核屯 · 同行 · 允許的 IP · 用戶端網路 · 用戶端隧道位址所在的位址池。其首個位址屬於該入站本身，因此一個 /24 可服務 253 台裝置。 · 每用戶端裝置數 · 每個帳號獲得多少組金鑰對。兩台 WireGuard 裝置無法共用一組。 · Xray 不會依 WireGuard peer 回報流量，因此該入站上的用戶端不會累計用量：配額永遠不會用完，也永遠不會顯示在線。到期、啟用開關與刪除均可正常運作。 · 共享金鑰 · 公鑰 · 金鑰 · 重置

</details>

<a id="panel-template-46"></a>
<details>
<summary>form/protocol_legacy/awg.html</summary>

[web/html/form/protocol_legacy/awg.html](web/html/form/protocol_legacy/awg.html)

主機 · 接受 · 允許連線的客戶端相互存取 · 同時到達其他入站的用戶端（兩個入站都必須啟用此功能） · 備用端點（中繼/CDN 主機：連接埠）寫入產生的用戶端設定和 QR，而不是該伺服器的位址。客戶撥打第一個有效的電話。停止使用面板主機。 · 儲存時自動分配 · 自動管理的連續區塊。隨著客戶的添加而自動增長。 · 客戶端到客戶端 · 交叉入站 · DPI 混淆參數。這些必須在客戶端上匹配，生成的配置和 QR 會自動嵌入客戶端，因此您很少需要接觸它們。魔術標頭 (H1-H4) 由服務器鑄造。 · 外部代理 · IP範圍 · 預共享金鑰 · 拒絕 · 伺服器公鑰 · 使用者限制 · 使用者限制策略 · 當帳戶已達到其設備限制並且另一台設備連接時：拒絕新設備，或接受它並斷開該帳戶最舊的設備的連接。 · 埠 · 可選的額外對稱保護。伺服器為每個帳戶產生一個預先共用金鑰；無需手動鑰匙。 · 每個帳戶的設備插槽。每個插槽都有自己的金鑰、設定和隧道 IP。在每個設備上使用單獨的配置；重複使用一個配置共享一個插槽。 · AmneziaWG 握手之前發送的垃圾資料包數量。 · 初始握手資料包中新增了垃圾資料。 · 握手回應中新增了垃圾資料。 · 伺服器產生的 cookie 封包標頭。 · 伺服器產生的用於初始握手的標頭。 · 伺服器產生的握手回應標頭。 · 伺服器產生的傳輸資料包標頭。 · 最大垃圾資料包大小（以位元組為單位）。 · 最小垃圾資料包大小（以位元組為單位）。 · 伺服器公鑰是在儲存入站時自動產生的。 · 備註

</details>

<a id="panel-template-47"></a>
<details>
<summary>form/protocol_legacy/gre.html</summary>

[web/html/form/protocol_legacy/gre.html](web/html/form/protocol_legacy/gre.html)

0 = 内核默认值 · 允許連線的客戶端相互存取 · 允许未加密 · 也接受封裝在 UDP (FOU) 中的 GRE，適用於 NAT 後面無法通過協議 47 的對等點。僅限 LINUX 和 OPENWRT：MikroTik、Cisco 和 Keenetic 不實現 FOU，這就是為什麼它與 IPsec 交換器分開而不是與其捆綁在一起的原因。不使用它的對等點不受影響。要求在帳戶中填寫對等方的公共 IP：留空的對等方（動態）始終透過普通 GRE 提供服務，因為 UDP 包裝的流量不攜帶伺服器可以從中獲悉不斷變化的位址的任何內容。 · 同時到達其他入站的用戶端（兩個入站都必須啟用此功能） · 儲存時自動分配 · 自動管理的連續區塊。隨著客戶的添加而自動增長。 · 客戶端到客戶端 · 交叉入站 · FOU端口 · IP範圍 · IPsec PSK · 繼續接受沒有 IPsec 到達的隧道。關閉此功能以要求加密：然後丟棄裸協定 47 資料包，因此任何仍配置為普通 GRE 的路由器都會停止運作。在迁移现有客户时将其保留。 · 保留为 0 让内核选择，这几乎总是正确的：正确的值因模式而异（对于普通 GRE 为 1476，在 FOU 或 IPsec 下较少）并且内核已经知道适用哪一个。 GRE 不協商 MTU，因此如果您覆寫它，也要在路由器上設定它。 · 封装报文的外层TTL。 · 对等路由器 · UDP封裝 · FOU偵聽器綁定的UDP連接埠。必須與對等方上的 encap-dport 相符。 · 使用者限制 · 在面板的共用 strongSwan 守護程式上將隧道包裝在 IPsec（ESP 傳輸模式）中。在路由器上，這是一個 IPsec 對等點以及隧道=no 的 GRE 協定策略。 · 每個帳戶允許的對等路由器。每一個都使用一個隧道位址。在用戶端帳戶上設定每個對等點的公用 IP。零預留16個插槽；最多 64。 · 用於路由器身份驗證的預先共用金鑰。自動產生密鑰；如果您需要不同的密鑰，請更換它。 · FOU（UDP封裝） · IPsec 預共用金鑰 · IPsec

</details>

<a id="panel-template-48"></a>
<details>
<summary>form/protocol_legacy/ikev2.html</summary>

[web/html/form/protocol_legacy/ikev2.html](web/html/form/protocol_legacy/ikev2.html)

主機 · 無 · 接受 · 在匯出的憑證和帳戶資訊中通告備用伺服器位址（中繼/連接埠轉送主機），而不是面板主機。每個端點新增一個條目。 · 允許連線的客戶端相互存取 · 同時到達其他入站的用戶端（兩個入站都必須啟用此功能） · 儲存時自動分配 · 認證方式 · 自動管理的連續區塊（10.6.x）。隨著客戶的添加而自動增長。 · 證書來源 · 客戶端到客戶端 · 內容 · 交叉入站 · EAP-MSCHAPv2（使用者名稱/密碼） · 外部代理 · 生成 · 產生自簽名證書 · 客戶端如何進行身份驗證。 EAP-MSCHAPv2 使用每個帳戶的使用者名稱/密碼。 PSK 對每個人使用一個共享秘密。 EAP-TLS 需要每個裝置都有一個用戶端憑證。 · IP範圍 · 相互證書（EAP-TLS） · 路徑 · PSK（共享金鑰） · 拒絕 · TLS 證書 · 使用者限制 · 使用者限制策略 · 當帳戶已達到其設備限制並且另一台設備連接時：拒絕新設備，或接受它並斷開該帳戶最舊的設備的連接。 · 埠 · 憑證 · 自動偵測伺服器 IP · 證書路徑 · 關鍵路徑 · 伺服器位址（SAN） · 伺服器憑證 · 伺服器金鑰 · 所有客戶的共享秘密 · 每個帳戶的最大同時設備數，每個都有自己的隧道 IP。預設 10 個，最多 64 個。零為每個帳戶保留 16 個 IP 位址，並不意味著無限制。 · 使用面板的 TLS 證書路徑 · 所有裝置都使用相同的預共用金鑰。此入站有一個帳戶擁有路由、流量配額和設備限制。正常編輯該帳戶；設備不輸入單獨的使用者名稱或密碼。 · PSK 對每台裝置使用共享金鑰 · 已過期 · 自簽 · 預共享金鑰 · 備註

</details>

<a id="panel-template-49"></a>
<details>
<summary>form/protocol_legacy/l2tp.html</summary>

[web/html/form/protocol_legacy/l2tp.html](web/html/form/protocol_legacy/l2tp.html)

主機 · 接受 · 在匯出的憑證和帳戶資訊中通告備用伺服器位址（中繼/連接埠轉送主機），而不是面板主機。每個端點新增一個條目。 · 允許客戶端在沒有 IPsec 加密的情況下進行連線（連接埠 1701 上的原始 L2TP） · 允許連線的客戶端相互存取 · 允許原始（無 PSK） · 同時到達其他入站的用戶端（兩個入站都必須啟用此功能） · 客戶端到客戶端 · 交叉入站 · 外部代理 · IP範圍 · IPsec PSK · 拒絕 · 使用者限制 · 使用者限制策略 · 當帳戶已達到其設備限制並且另一台設備連接時：拒絕新設備，或接受它並斷開該帳戶最舊的設備的連接。 · 埠 · 留空以自動分配範圍。當目前範圍已滿時，將會新增範圍。 · 每個帳戶的最大同時設備數，每個都有自己的隧道 IP。預設 10 個，最多 64 個。零為每個帳戶保留 16 個 IP 位址，並不意味著無限制。 · IPsec · 預共享金鑰 · 備註

</details>

<a id="panel-template-50"></a>
<details>
<summary>form/protocol_legacy/mtproto.html</summary>

[web/html/form/protocol_legacy/mtproto.html](web/html/form/protocol_legacy/mtproto.html)

主機 · 備用端點（中繼/CDN 主機：連接埠）寫入每個帳戶的 tg:// 鏈接，而不是該伺服器的位址。擁有自己的外部代理程式集的帳戶使用該代理程式而不是該代理程式。停止使用面板主機。 · 外部代理 · 埠 · 只有流量經過 Telegram 中間代理中繼，廣告標籤才會計數，而這條路徑屬於代理行程本身。只要設定了標籤，該入站上的所有帳戶都會直接從本伺服器出站，你的出站路由規則對它們全部無效。Telegram 會用本伺服器的出站 IP 與連接埠推導中間代理工作階段金鑰，因此把這些流量送進 Xray 會改變連接埠並導致交握失敗。清空廣告標籤即可讓該入站經由 Xray 路由。 · 廣告標籤會關閉該入站的 Xray 路由 · 經典模式 · 最初的混淆傳輸（金鑰無前綴）。相容性最好，但也最容易被 DPI 識別。關閉後代理將拒絕普通金鑰。 · 安全模式 (dd) · 隨機填充模式（金鑰 dd 前綴）。隱藏封包長度特徵，規避 DPI。 · 偽裝 TLS 模式 (ee) · 偽裝 TLS（金鑰 ee 前綴）：流量看起來像存取下方網域的普通 HTTPS 工作階段，是抗封鎖能力最強的模式。 · 偽裝 TLS 網域 · 偽裝 TLS 連結所模仿的網域，會編碼進該入站的每個 ee 金鑰。請選擇一個真實可存取、看起來合理且未被封鎖的 HTTPS 網站。修改它會使已經發出的 ee 連結失效。 · 使用者限制 · 每個帳戶同時在線的用戶端 IP 上限，由代理自身執行（超出的連線會被拒絕）。預設值為 10；0 並非不限制，而是允許 16 個。NAT 後共用同一 IP 的多台裝置算作一個。 · 備註

</details>

<a id="panel-template-51"></a>
<details>
<summary>form/protocol_legacy/openconnect.html</summary>

[web/html/form/protocol_legacy/openconnect.html](web/html/form/protocol_legacy/openconnect.html)

主機 · 無 · 接受 · 在匯出的憑證和帳戶資訊中通告備用伺服器位址（中繼/連接埠轉送主機），而不是面板主機。每個端點新增一個條目。 · 允許連線的客戶端相互存取 · 同時到達其他入站的用戶端（兩個入站都必須啟用此功能） · 儲存時自動分配 · 自動管理的連續區塊（10.4.x）。隨著客戶的添加而自動增長。 · 證書來源 · 客戶端到客戶端 · 內容 · 交叉入站 · 外部代理 · 產生自簽名證書 · IP範圍 · 路徑 · 拒絕 · TLS 證書 · 使用者限制 · 使用者限制策略 · 當帳戶已達到其設備限制並且另一台設備連接時：拒絕新設備，或接受它並斷開該帳戶最舊的設備的連接。 · 埠 · 憑證 · 證書路徑 · 關鍵路徑 · 伺服器憑證 · 伺服器金鑰 · 每個帳戶的最大同時設備數，每個都有自己的隧道 IP。預設 10 個，最多 64 個。零為每個帳戶保留 16 個 IP 位址，並不意味著無限制。 · 使用面板的 TLS 證書路徑 · 已過期 · 自簽 · 備註

</details>

<a id="panel-template-52"></a>
<details>
<summary>form/protocol_legacy/openvpn.html</summary>

[web/html/form/protocol_legacy/openvpn.html](web/html/form/protocol_legacy/openvpn.html)

主機 · 接受 · 所有設備 · 允許連線的客戶端相互存取 · 同時到達其他入站的用戶端（兩個入站都必須啟用此功能） · 儲存時自動分配 · 證書來源 · 證書 · 客戶端配置 · 客戶端到客戶端 · 內容 · 內容：貼上或產生面板中儲存的PEM。檔案路徑：將 OpenVPN 指向伺服器上已有的現有憑證檔案 - 不會產生或寫入任何內容。 · 交叉入站 · 定制 · 外部代理 · 檔案路徑 · 友善名稱 · 產生自簽名CA · IP範圍 · OpenVPN Connect 中匯入的設定檔顯示的名稱，以 `setenv FRIENDLY_NAME` 形式寫入 .ovpn。留空以忽略它，應用程式將回退到檔案名稱。 · 新設備 · 舊設備 · 拒絕 · TCP 配置（.ovpn） · UDP 配置（.ovpn） · 使用者限制 · 使用者限制策略 · 當帳戶已達到其設備限制並且另一台設備連接時：拒絕新設備，或接受它並斷開該帳戶最舊的設備的連接。 · 將 TLS 控制通道封裝在預先共用金鑰中，從而對偵測器隱藏握手。可選：將其關閉，無需鑰匙。在即時入站中變更此設定意味著每個客戶端都必須重新匯入其設定檔。 · 埠 · AEAD — 現代 · 自動生成 · 從 CA 自動生成 · 自動管理的地址區塊。 UDP 使用 10.2.x，TCP 使用對應的 10.3.x 範圍。該區塊隨著客戶端的添加而增長。 · CA 證書文件 · CA 金鑰 · CBC — 舊版 · 模式 · 伺服器憑證 · 伺服器證書文件 · 伺服器金鑰 · 伺服器密鑰文件 · 每個帳戶的最大同時設備數，每個都有自己的隧道 IP。預設 10 個，最多 64 個。零為每個帳戶保留 16 個 IP 位址，並不意味著無限制。 · TLS-加密金鑰文件 · CA證書 · tls-crypt 金鑰 · 備註

</details>

<a id="panel-template-53"></a>
<details>
<summary>form/protocol_legacy/pptp.html</summary>

[web/html/form/protocol_legacy/pptp.html](web/html/form/protocol_legacy/pptp.html)

主機 · 接受 · 在匯出的憑證和帳戶資訊中通告備用伺服器位址（中繼/連接埠轉送主機），而不是面板主機。每個端點新增一個條目。 · 允許連線的客戶端相互存取 · 同時到達其他入站的用戶端（兩個入站都必須啟用此功能） · 客戶端到客戶端 · 交叉入站 · 外部代理 · IP範圍 · 拒絕 · 使用者限制 · 使用者限制策略 · 當帳戶已達到其設備限制並且另一台設備連接時：拒絕新設備，或接受它並斷開該帳戶最舊的設備的連接。 · 埠 · 留空以自動分配範圍。當目前範圍已滿時，將會新增範圍。 · 每個帳戶的最大同時設備數，每個都有自己的隧道 IP。預設 10 個，最多 64 個。零為每個帳戶保留 16 個 IP 位址，並不意味著無限制。 · 備註

</details>

<a id="panel-template-54"></a>
<details>
<summary>form/protocol_legacy/ssh.html</summary>

[web/html/form/protocol_legacy/ssh.html](web/html/form/protocol_legacy/ssh.html)

主機 · 接受 · 替代端點（中繼/CDN 主機：連接埠）寫入產生的用戶端配置而不是該伺服器的位址。停止使用面板主機。 · 外部代理 · IP 限制 · IP限制策略 · 拒絕 · 當帳戶已達到其 IP 限制且新的用戶端 IP 連線時：拒絕新的用戶端 IP，或接受它並中斷該帳戶最舊的 IP（其所有會話）的連線。 · 埠 · 每個帳戶最大同時來源 IP：預設 10，最大 64，零無限制。一個 NAT 後面的設備算一個 IP。在限制時，拒絕新的 IP 或驅逐最舊的 IP。 · 備註

</details>

<a id="panel-template-55"></a>
<details>
<summary>form/protocol_legacy/sstp.html</summary>

[web/html/form/protocol_legacy/sstp.html](web/html/form/protocol_legacy/sstp.html)

主機 · 無 · 接受 · 在匯出的憑證和帳戶資訊中通告備用伺服器位址（中繼/連接埠轉送主機），而不是面板主機。每個端點新增一個條目。 · 允許連線的客戶端相互存取 · 同時到達其他入站的用戶端（兩個入站都必須啟用此功能） · 儲存時自動分配 · 自動管理的連續區塊（10.5.x）。隨著客戶的添加而自動增長。 · 證書來源 · 客戶端到客戶端 · 內容 · 交叉入站 · 外部代理 · 產生自簽名證書 · IP範圍 · 路徑 · 拒絕 · TLS 證書 · 使用者限制 · 使用者限制策略 · 當帳戶已達到其設備限制並且另一台設備連接時：拒絕新設備，或接受它並斷開該帳戶最舊的設備的連接。 · 埠 · 憑證 · 證書路徑 · 關鍵路徑 · 伺服器憑證 · 伺服器金鑰 · 每個帳戶的最大同時設備數，每個都有自己的隧道 IP。預設 10 個，最多 64 個。零為每個帳戶保留 16 個 IP 位址，並不意味著無限制。 · 使用面板的 TLS 證書路徑 · 已過期 · 自簽 · 備註

</details>

<a id="panel-template-56"></a>
<details>
<summary>form/protocol_legacy/vless.html</summary>

[web/html/form/protocol_legacy/vless.html](web/html/form/protocol_legacy/vless.html)

加密 · 無 · 客戶端數量 · 清除 · 流量 · 取得新金鑰 · ML-KEM-768（後量子） · 隨機 · 重置 · VLESS over TLS 或 TCP 傳輸上的 REALITY 需要 xtls-rprx-vision。對於任何其他傳輸，請將其保留為“無”。 · X25519（非後量子） · 客戶 · 客戶設定 · 適用於該入站上所有帳戶的協議設定。 · 電子郵件 · 後備措施 · Vision 種子 · 安全設定 · 路徑

</details>

<a id="panel-template-57"></a>
<details>
<summary>form/protocol_legacy/wgc.html</summary>

[web/html/form/protocol_legacy/wgc.html](web/html/form/protocol_legacy/wgc.html)

主機 · 接受 · 允許連線的客戶端相互存取 · 同時到達其他入站的用戶端（兩個入站都必須啟用此功能） · 備用端點（中繼/CDN 主機：連接埠）寫入產生的用戶端設定和 QR，而不是該伺服器的位址。客戶撥打第一個有效的電話。停止使用面板主機。 · 儲存時自動分配 · 自動管理的連續區塊（10.7.x）。隨著客戶的添加而自動增長。 · 客戶端到客戶端 · 交叉入站 · 外部代理 · IP範圍 · 預共享金鑰 · 拒絕 · 伺服器公鑰 · 使用者限制 · 使用者限制策略 · 當帳戶已達到其設備限制並且另一台設備連接時：拒絕新設備，或接受它並斷開該帳戶最舊的設備的連接。 · 埠 · 可選的額外對稱保護。伺服器為每個帳戶產生一個預先共用金鑰；無需手動鑰匙。 · 每個帳戶的設備插槽。每個插槽都有自己的金鑰、設定和隧道 IP。在每個設備上使用單獨的配置；重複使用一個配置共享一個插槽。 · 伺服器公鑰是在儲存入站時自動產生的。 · 備註

</details>

<a id="panel-template-58"></a>
<details>
<summary>form/reality_settings.html</summary>

[web/html/form/reality_settings.html](web/html/form/reality_settings.html)

清除 · 私鑰 · 公鑰 · 取得新證書 · 取得新種子 · 最大客戶端版本 · 最大時間差（毫秒） · 最低客戶端版本 · mldsa65 验证 · 短 ID · 顯示 · 目標 · 重置

</details>

<a id="panel-template-59"></a>
<details>
<summary>form/sniffing.html</summary>

[web/html/form/sniffing.html](web/html/form/sniffing.html)

開啟 · 建議保留預設值 · 排除的域 · 排除的 IP · 僅元數據 · 僅路線

</details>

<a id="panel-template-60"></a>
<details>
<summary>form/stream/external_proxy.html</summary>

[web/html/form/stream/external_proxy.html](web/html/form/stream/external_proxy.html)

主機 · 無 · 外部代理 · 埠 · 相同 · 力TLS · 備註

</details>

<a id="panel-template-61"></a>
<details>
<summary>form/stream/stream_finalmask.html</summary>

[web/html/form/stream/stream_finalmask.html](web/html/form/stream/stream_finalmask.html)

客戶端 · 隨機 · 客戶 · 陣列 · 二進位數據 · Brutal 下載速度 · Brutal 上傳速度 · 擁擠 · 訂製桌子 · 偵錯 · 延遲 · 延迟（毫秒） · 禁用路径 MTU 禁用 · 強制使用 Brutal · 片段 · 標頭定制 · 標頭 DNS · 标头 DTLS 1.2 · 标头 SRTP · 標頭 uTP · 标题微信视频 · 标头 WireGuard · 跳躍間隔（秒） · 跳埠 · 初始化連線視窗 · 初始化流視窗 · 保持存活期 · 長度 · 最大連線視窗 · 最大空闲超时（秒） · 最大傳入流 · 最大分裂 · 最大码流窗口 · 原始 mKCP · 噪音 · 混淆密碼 · 數據包 · 最大填充量 · 最小填充量 · QUIC 參數 · 蘭德範圍 · 伺服器 · 字串 · TCP 口罩 · UDP 跳 · UDP 口罩 · 0 = 默认 · 域 · 域名 · 類型 · 密碼 · 重置

</details>

<a id="panel-template-62"></a>
<details>
<summary>form/stream/stream_grpc.html</summary>

[web/html/form/stream/stream_grpc.html](web/html/form/stream/stream_grpc.html)

權威 · 多模式 · 服務名稱

</details>

<a id="panel-template-63"></a>
<details>
<summary>form/stream/stream_httpupgrade.html</summary>

[web/html/form/stream/stream_httpupgrade.html](web/html/form/stream/stream_httpupgrade.html)

主機 · 名稱 · 值 · 請求頭 · 路徑

</details>

<a id="panel-template-64"></a>
<details>
<summary>form/stream/stream_hysteria.html</summary>

[web/html/form/stream/stream_hysteria.html](web/html/form/stream/stream_hysteria.html)

目錄 · 固定字串 · 選填 Salamander 密碼。留空即可停用流量混淆。 · 允許不安全的TLS · 化裝舞會 · 回應正文 · 反向代理 · 重寫主機 · 靜態文件 · HTTP狀態碼 · 類型 · UDP閒置逾時（秒） · 上游URL · 名稱 · 值 · 請求頭 · 密碼

</details>

<a id="panel-template-65"></a>
<details>
<summary>form/stream/stream_kcp.html</summary>

[web/html/form/stream/stream_kcp.html](web/html/form/stream/stream_kcp.html)

CWND乘數 · 下行（MB/s） · 最大發送視窗 · 上行鏈路（MB/s）

</details>

<a id="panel-template-66"></a>
<details>
<summary>form/stream/stream_settings.html</summary>

[web/html/form/stream/stream_settings.html](web/html/form/stream/stream_settings.html)

所選協定不支援此傳輸。選擇相容的傳輸來變更運行配置。 · 傳輸

</details>

<a id="panel-template-67"></a>
<details>
<summary>form/stream/stream_sockopt.html</summary>

[web/html/form/stream/stream_sockopt.html](web/html/form/stream/stream_sockopt.html)

介面名稱 · TCP keepalive空閒（秒） · TCP 保活間隔（秒） · TCP未確認資料逾時（毫秒） · 撥號器代理 · 關閉 · 滲透 · 重定向 · 路線標記 · TCP 擁塞 · TCP 最大段 · 僅V6 · 域策略

</details>

<a id="panel-template-68"></a>
<details>
<summary>form/stream/stream_tcp.html</summary>

[web/html/form/stream/stream_tcp.html](web/html/form/stream/stream_tcp.html)

偽裝 · 名稱 · 請求 · 響應 · 值 · 方法 · 路徑 · 請求頭 · 響應頭 · 狀態 · 狀態說明 · 版本

</details>

<a id="panel-template-69"></a>
<details>
<summary>form/stream/stream_ws.html</summary>

[web/html/form/stream/stream_ws.html](web/html/form/stream/stream_ws.html)

主機 · 名稱 · 值 · 請求頭 · 心跳期 · 路徑

</details>

<a id="panel-template-70"></a>
<details>
<summary>form/stream/stream_xhttp.html</summary>

[web/html/form/stream/stream_xhttp.html](web/html/form/stream/stream_xhttp.html)

主機 · 名稱 · 值 · 請求頭 · 下載設定 · 選填的 JSON 傳輸設定，讓下行走另一條傳輸通道。留空則上下行共用目前的傳輸方式。 · JSON 格式錯誤，無法儲存此入站： · stream-one 模式不支援下載設定。請清除該欄位或改用其他模式。 · 這裡不允許名為 host 的標頭，請改用上方的 Host 欄位。 · 不使用 gRPC 標頭 · 填充不能只關一半。範圍兩端都要大於 0，或者直接留空。 · 最小上傳間隔 (毫秒) · 最大請求標頭大小 (位元組) · 此值不能為負數。填 0 表示交由核心決定。 · 該放置方式僅在 packet-up 模式下可用，而模式已被更改。請清除後再儲存。 · 這裡只支援 body、header 與 cookie。 · GET 僅在 packet-up 模式下可用。請換一個方法或切換模式。 · XMUX · 連線最大重用次數 · 最大連線數與最大並行數是兩種互斥的策略。請只設定其中一個，另一個保持為 0。 · 保活週期 (秒) · 每連線最大請求數 · 連線最長存活 (秒) · 最大並行數 · 最大連線數 · 身體 · 預設 (body) · 預設 (POST) · 預設 (path) · 預設 (queryInHeader) · 預設 (repeat-x) · GET（僅限packet-up） · 最大緩衝上傳 · 最大上傳大小（位元組） · 模式 · 無 SSE 標頭 · 填充位元組 · 填充標頭 · 填滿鍵 · 填充方式 · 填充 Obfs 模式 · 襯墊放置 · 順序鍵 · 序列放置 · 會話金鑰 · 課程安排 · 串流伺服器 · 上行鏈路區塊大小 · 上行資料金鑰 · 上行鏈路資料放置 · 上行HTTP方式 · 0（不限） · x_數據 · x_會話 · maxHeaderBytes 的負值無效 · 路徑 · 重置

</details>

<a id="panel-template-71"></a>
<details>
<summary>form/tls_settings.html</summary>

[web/html/form/tls_settings.html](web/html/form/tls_settings.html)

憑證 · 無 · 清除 · 檔案內容 · 檔案路徑 · 私鑰 · 公鑰 · 從面板設定證書 · 汽車 · 建鏈 · 密碼套房飯店 · 禁用系統根目錄 · ECH強制查詢 · 取得新的 ECH 證書 · Min/Max 版本 · 一次性加載 · 拒絕未知 SNI · 伺服器名稱指示 · 會話恢復 · 使用選項 · 已過期 · 自簽 · 安全

</details>

<a id="panel-template-72"></a>
<details>
<summary>groups.html</summary>

[web/html/groups.html](web/html/groups.html)

刪除 · 關閉 · 編輯 · 入站 · 新增群組 · 群組變更會套用至所有成員。新入站必須先加入群組才能使用。 · 使用者 · 尚無可用群組，請先將入站加入群組。 · 群組 · 名稱 · 發生錯誤

</details>

<a id="panel-template-73"></a>
<details>
<summary>inbounds.html</summary>

[web/html/inbounds.html](web/html/inbounds.html)

取消 · 客戶端 · 關閉 · 確定 · 已複製 · 複製 · 建立 · 刪除 · 耗盡 · 即將耗盡 · 編輯 · 更多資訊 · 載入中... · 入站列表 · 無數據。 · 無 · 線上 · 已過期 · 新增入站 · 累計 · 所有时间总使用量 · 自動刷新 · 間隔 · 清除 · 此入站規則除埠（Port）、監聽 IP（Listening IP）和客戶端（Clients）以外的所有配置都將應用於克隆 · 建立克隆 · 刪除入站 · 確定要刪除入站嗎？ · 啟用 · 接入位址 · 到期時間 · 匯出連結 · 匯出入站規則 · 通用操作 · 正常 · 匯入 · 匯入入站規則 · 入站 · 入站數量 · 入站資料 · 修改入站 · 無限制 · 選單 · 流量重置 · 重置所有入站流量 · 確定要重置所有入站流量嗎？ · 重置流量 · 確定要重置流量嗎？ · 已選擇入站 · 該協定需要先設定VPN後端。打開核心設置並運行初始化設置，然後再次建立入站。 · 該協定的核心未安裝在此伺服器上，從那時起從未安裝或卸載。打開 Core Settings 並安裝它，然後再次建立入站。仍可以關閉或刪除此協定的現有入站。 · 開啟核心設置 · VPN 後端未設定 · 總上傳 / 下載 · 總用量 · 流量 · GRE 是 IP 協定 47 且沒有端口 · 舊入庫修改UI · OpenVPN 用戶端設定 (.ovpn) · 為所有管理員使用舊的入站新增/編輯對話框。更改此首選項會重新載入頁面。 · 連接埠無效（必須是 1-65535） · TCP 連接埠無效（必須為 1-65535） · UDP 連接埠無效（必須為 1-65535） · 需要 OpenVPN 憑證 — 儲存前產生憑證 · OpenVPN 至少需要啟用 TCP/UDP 之一 · 可用 · 訂閱設定 · 向下 · 置頂 · 向上 · 二維碼 · 剩餘 · 重置 · 搜尋 · 不再顯示 · 此連線不安全。在啟用 TLS 進行資料保護之前，請勿輸入敏感資訊。 · 安全警報 · 更新

</details>

<a id="panel-template-74"></a>
<details>
<summary>index.html</summary>

[web/html/index.html](web/html/index.html)

全部 · 取消 · 客戶端 · 關閉 · 確定 · 編輯 · 載入中... · 系統狀態 · 管理 · 線上 · 全部勾選 · 核心 · 錯誤 · 空閒（無入境） · 未安裝 · 運行中 · 已停止 · 全部取消勾選 · 資訊 · 使用者總數 · 備份和恢復 · 日期 · 選擇備份檔名的組成部分。預覽會顯示最終檔名。 · 網域 · 面板名稱 · 檔案名稱 · 時間 · 備份檔案名稱 · 備份和恢復資料庫 · 檢查更新 · 配置 · 連線數 · CPU · 操作 · 新增 · 別名 · a-z 0-9 _ - · 刪除 · 刪除此自訂 geo 來源？ · 立即更新 · 路由 (ext:…) · 上次更新 · 新增自訂 geo · 編輯自訂 geo · 儲存 · 在路由規則中將值欄寫為 ext:檔案.dat:標籤（替換標籤）。 · 自訂 GeoSite / GeoIP · 類型 · 網址 · 別名只能包含小寫字母、數字、- 和 _ · URL 必須以 http:// 或 https:// 開頭 · 安裝中，請勿重新整理此頁面 · 下載 · 成立TCP · 備份 · 將面板備份下載為 .zip 檔案。 · 自動更新 · 每天刷新這些檔案一次。停止後它們會繼續工作，但是您的路由規則名稱的類別慢慢地不再符合您的期望。 · 路由規則依賴這些資料庫。可在此處重新整理以取得最新資料。未安裝的檔案會在規則首次需要時自動下載。 · 已安裝 · 正在重啟Xray · 已更新 · 更新未完成 · 正在啟動 · 您確定要更新地理檔案嗎？ · 這將更新 #filename# 檔案。 · 地理文件 · 全部更新 · 這將更新所有文件。 · 恢復 · 選擇 .zip 面板備份檔案進行還原。 · 資料庫匯入成功 · 這會將目前資料替換為上傳的 3x-ui 備份。此面板的位址和憑證保持不變，但其帳戶和入站已替換，您將使用匯入的面板的使用者名稱和密碼登入。繼續？ · 從 3x-ui 備份資料庫引入入站、客戶端和流量。保留該面板的連接埠、路徑和憑證；您使用匯入面板的登入名稱登入。 · 從 3x-ui 匯入 · IP地址 · 即時日誌 · 日誌 · 手動更新 · 安裝您自己提供的版本，而不是面板找到的版本。無論哪種方式，您都會看到兩個版本並在替換任何內容之前進行確認。 · 記憶體 · 系統正常執行時間 · 整體速度 · 面板位置 · 取得位置資訊時發生錯誤 · 面板執行時間 · 已接收 · 重啟 · 還原 · 已發送 · 伺服器執行時間 · 停止 · 交換空間 · 切換IP可見性 · UDP 插座 · 新版本可用： · 取消更新 · 正在取消... · 檢查二進位文件 · 已保留資料庫副本，版本 · 面板已重新啟動，目前執行版本 · 更新自 · 更新完成 · 返回舊版本可能會導致問題：設定和資料庫可能已經被新版本遷移，而舊面板不知道如何讀取它們。在交換之前對資料庫進行備份。 · 若要繼續，請鍵入您要安裝的版本： · 將 %FROM% 替換為舊的 %TO%？ · 無論如何降級 · 這是降級 · 正在下載 · 從檔案更新 · 在此電腦上選擇一個二進位。您的瀏覽器將其上傳到面板。 · 從 URL 更新 · 給一個位址，面板會從伺服器自行下載。當伺服器可以存取該檔案但您無法上傳該檔案時，請使用此選項。 · 主機自行下載，因此必須可以從伺服器存取該位址。提供 vpn-ui 二進位檔案的直接鏈接，而不是有關它的頁面。 · 正在安裝 · 取代正在執行的二進位檔案並重新啟動面板。 · 有更新 · 此版本沒有附帶任何註解。 · 發行說明 · 正在重啟 · 此二進位與面板已運行的版本相同。 · 已上傳，等待確認 · 正在更新。面板正在重新啟動，因此請稍後重新載入此頁面。 · 此二進位檔案的版本無法與正在執行的版本進行比較。 · 正在上傳 · 上傳 · 容器 · 無 · 是 · 虛擬化 · VPN 服務 · 此面板附帶了一個捆綁到二進位檔案中的固定、修補的 Xray 核心。不允許更改或更新核心版本。 · Xray 核心鎖定 · 執行Xray時發生錯誤 · Xray · 未知 · 版本 · 請謹慎選擇，因為較舊版本可能與當前配置不相容 · 您確定要變更Xray版本嗎？ · 這將會把Xray版本變更為#version#。 · 被阻止 · 關閉並不再顯示 · CPU 歷史記錄 · 取樣間隔：{{ .Seconds }}秒； {{ .Points }} 資料點。 · 偵錯 · 直接 · 此分佈超出了建議的部署目標。某些協定所需的主機包或核心模組可能不可用。 · 過濾器： · 通知 · 代理商 · 目標分佈 · 不支援的分發 · 警告 · 可用 · 流量餘額 · 無限制 · 已用 · 訪問日誌 · 不再顯示 · 此連線不安全。在啟用 TLS 進行資料保護之前，請勿輸入敏感資訊。 · 安全警報

</details>

<a id="panel-template-75"></a>
<details>
<summary>login.html</summary>

[web/html/login.html](web/html/login.html)

登入 · 面板設定 · 你好 · 隱藏密碼 · 顯示密碼 · 歡迎 · 請輸入驗證器應用程式中的驗證碼以完成登入。 · 語言 · 密碼 · 代碼 · 使用者名稱

</details>

<a id="panel-template-76"></a>
<details>
<summary>modals/account_info_modal.html</summary>

[web/html/modals/account_info_modal.html](web/html/modals/account_info_modal.html)

複製 · 關閉 · 下載 · 啟用 · 更多資訊 · 入站列表 · 線上 · 操作人員 · 凍結 · 帳戶資訊 · 已歸屬的入站用量 · 自動續期 · 較早的事件 · 沒有已記錄的事件。開始記錄前的變更無法顯示。 · 帳戶已更新 · IP 限制 · 上次續期 · 下載與上傳速率（約 10 秒） · 無入站 · 該協議沒有可提供給客戶的內容。 · 總流量 · 使用者已續期。 · GRE 未包含在訂閱中。 · 天 · 過期 · 界內 · 從不 · 無限制 · 電報聊天ID · 入站來源未知的用量 · 此用量已包含在帳戶總用量中。入站來源未知；與已歸屬的入站用量相加時只計算一次。 · 建立時間 · 匯出PDF · 匯出TXT · 協議 · 日誌 · 遠端 ID · 已過期 · 訂閱設定 · 地址 · 密碼 · 傳輸 · 使用者名稱

</details>

<a id="panel-template-77"></a>
<details>
<summary>modals/admin_modal.html</summary>

[web/html/modals/admin_modal.html](web/html/modals/admin_modal.html)

關閉 · 啟用 · 用戶端活動 · 存取核心設定 · 存取入站 · 允許系統狀態 · 存取面板設定 · 存取 Xray 設定 · 批次操作 · 建立客戶 · 建立入站 · 自訂權限 · 刪除客戶 · 刪除入站 · 編輯客戶 · 編輯入站 · 允許凍結用戶端帳戶 · 請先保留一名活躍的面板擁有者或指定另一名超級管理員。 · 管理節點和位置 · 管理概述 · 管理經銷商 · 暱稱 · 面板擁有者在沒有超級管理員權限時仍可管理管理員和角色。 · 密碼 · 留空則保持目前密碼不變 · 權限 · 權限繼承自此角色，並隨角色修改而更新。 · 角色名稱 · 全選 · 超級管理員 · 所有權限均已啟用。受擁有權保護的操作仍僅限面板擁有者。 · 用戶名 · 檢視群組 · 選擇管理員可存取的群組。入站存取權限會自動跟隨這些群組，操作權限則個別控制允許執行的操作。 · 建立群組 · 刪除群組 · 編輯群組 · 尚無可用群組，請先將入站加入群組。 · 群組 · 確定

</details>

<a id="panel-template-78"></a>
<details>
<summary>modals/awg_config_modal.html</summary>

[web/html/modals/awg_config_modal.html](web/html/modals/awg_config_modal.html)

已複製 · 複製 · 下載 · AmneziaWG 配置 · 此帳戶尚無可用的 AmneziaWG 設定。

</details>

<a id="panel-template-79"></a>
<details>
<summary>modals/client_bulk_modal.html</summary>

[web/html/modals/client_bulk_modal.html](web/html/modals/client_bulk_modal.html)

客戶端 · 關閉 · 評論 · 客戶端數量 · 首次使用後開始 · 期間 · 置頂 · 置底 · 方法 · 字尾 · 字首 · 新增到批次中的每個帳戶。 · 伺服器為每個帳戶建立自己的憑證。從客戶清單中一次更改一個。 · 請在「入站」標籤頁中至少選擇一個入站。 · 時鐘在他們第一次連接時開始，而不是在您儲存時開始。 · 入站 · 已拍攝 · 這些名稱已屬於一個帳戶。電子郵件在每個入站中都必須是唯一的，因此伺服器會拒絕整批電子郵件。 · 此批次不會建立任何內容。檢查計數或第一個和最後一個數字。 · 更多 · 總流量 · 八個 x 字元代表每個帳戶在建立時指定的隨機名稱。 · 本週期流量重設。 0 將其關閉。 · 更新間隔 · 同一個客戶端不能同時位於兩個 l2tp、pptp 或 ikev2 入站中。這些協議共用一個守護行程，無法分辨登入屬於哪個入站，因此該客戶端將永遠由 id 較小的入站提供服務。 · 全選 · 天 · 過期 · 從不 · 無限制 · 身份 · 預覽 · 電報聊天ID · 未連結 · 使用持續時間 · 選擇日期 · 0 = 永不過期 · 0 = 無限制（單位：GB） · 群組變更會套用至所有成員。新入站必須先加入群組才能使用。 · 尚無可用群組，請先將入站加入群組。 · 群組 · 前綴+數字+後綴 · 隨機 · 隨機+前綴 · 隨機+前綴+數字 · 隨機+前綴+數字+後綴 · 每 GB 天數 · 確定

</details>

<a id="panel-template-80"></a>
<details>
<summary>modals/client_membership_modal.html</summary>

[web/html/modals/client_membership_modal.html](web/html/modals/client_membership_modal.html)

取消 · 關閉 · 評論 · 達到門檻後的下載速度 · 公平使用需要流量無上限的方案、正數門檻與下載、上傳速率。 · 在訂閱頁面顯示公平使用 · 本週期達到流量門檻前使用一般限速，之後各方向分別採用較低的限速。 · 流量門檻 · 公平使用 · 流量無上限 · 達到門檻後的上傳速度 · 記錄連線活動 · 記錄此用戶端使用本機 Xray 時的來源 IP 與可見的目的網域。 · 首次使用後開始 · 期間 · 新增客戶端 · 該帳戶已過期。輸入新的天數即可設定新的到期時間；不修改此項則保留原有到期時間。 · 授權 · 自動續期 · 儲存後，用完流量或有效期限屆滿時將自動續訂。 · 自動續訂次數上限 · 0 表示自動續訂次數無上限 · 留空即沿用目前方案的流量或有效期限。輸入 0 表示不限。 · 剩餘續訂次數 · 重設成功續期次數 · 已續訂次數 · 更改其中一項會將帳戶從使用它的每個入站中記錄下來，直到訂閱者更新其配置。 · 憑證 · 每個帳戶一組，由為其提供服務的每個入站共用。字段僅由其旁邊列出的協定使用。 · 時鐘在他們第一次連接時開始，而不是在您儲存時開始。 · 編輯客戶端 · 關閉會在每次入站時立即暫停帳戶。 · 入站 · 裝置限制 · 裝置限制只能小於入站的值。更大的數字會被壓到入站的值，因為每個帳戶的位址是按該數量成塊配置的。 · 該帳戶可同時使用的裝置數。留空表示跟隨入站。 · 下載限制 · 繼承入站 · IP 限制 · 同時在線的來源位址數。0 表示跟隨入站。 · 0 = 不限制，在有限速的入站上會讓該帳戶免於限速。留空則跟隨入站。若帳戶位於多個入站，取其中最嚴格的限制。 KB/s 和 MB/s 表示每秒位元組數（以 1024 為基數）；Mbps 表示每秒百萬位元。 · 限制僅適用於支援該功能的已選協定。IP限制統計同時連線的來源位址，而不是同一NAT後的實體裝置數量。 · 上傳限制 · 這裡的每個輸入框預設都是空的，表示該帳戶遵循其所在入站的設定。填寫其中之一，即可僅針對該帳戶覆寫入站的設定。 · Naive 用戶名 · 無入站 · 帳號會保留憑證、流量配額與使用紀錄，但沒有任何入站為它服務：勾選一個入站之前無法連線。 · 再生 · 方案期限（天） · 本週期流量重設。 0 將其關閉。 · 更新間隔 · 同一個客戶端不能同時位於兩個 l2tp、pptp 或 ikev2 入站中。這些協議共用一個守護行程，無法分辨登入屬於哪個入站，因此該客戶端將永遠由 id 較小的入站提供服務。 · 秘密 · 全選 · 2022-blake3 入站持有為該成員單獨產生的金鑰，不使用上面的密碼。請開啟它的設定或 QR 碼，把正確的值交給客戶。 · 密碼是shadowsocks-2022入站所需密鑰長度的base64。所有其他協議都將其視為普通字串。 · 天 · 已過期 · 過期 · 界內 · 左 · 月 · 從不 · 新客戶端 · 鍵入時填寫。 · 無限制 · 已用 · 年 · 身份 · 限制 · 已連線 · Telegram 連線 · 已複製連線連結 · 複製連線連結 · 請在欄位中選取並複製連線連結 · 中斷 Telegram 連線 · 未連線 · 產生新連結 · 電報聊天ID · 連結到期時間 · 未連結 · 更新 Telegram 狀態 · 未被任何選定的入站使用 · 使用持續時間 · 選擇日期 · UUID · VPN用戶名 · 0 = 永不過期 · 0 = 無限制（單位：GB） · 群組變更會套用至所有成員。新入站必須先加入群組才能使用。 · 尚無可用群組，請先將入站加入群組。 · 群組 · 電子郵件 · 啟用 · 重置流量 · 確定要重置流量嗎？ · 總流量 · 每 GB 天數 · 廣告標籤 · 只為這一個帳戶設定標籤，會把整個入站都送上 Telegram 中間代理中繼。該入站上的其他帳戶也會直接從本伺服器出站，你的 Xray 路由規則對它們全部失效。清除這裡所有帳戶的標籤才能恢復路由。 · 使用來自 @MTProxybot 的標籤推廣贊助頻道。啟用前請閱讀警告：它會關閉該入站上所有帳戶的 Xray 路由。 · 來自 @MTProxybot 的 32 位十六進位字元 · 密碼 · 儲存 · 訂閱 ID · 確定

</details>

<a id="panel-template-81"></a>
<details>
<summary>modals/dns_presets_modal.html</summary>

[web/html/modals/dns_presets_modal.html](web/html/modals/dns_presets_modal.html)

安裝 · 家庭

</details>

<a id="panel-template-82"></a>
<details>
<summary>modals/gre_config_modal.html</summary>

[web/html/modals/gre_config_modal.html](web/html/modals/gre_config_modal.html)

已複製 · 關閉 · 路由器公用 IPv4 · 輸入此客戶路由器的公用 IPv4 位址。動態位址請留空。儲存後重新產生設定。 · 下載.txt · 網關（他們的預設路由） · 其出庫表格，逐箱 · Linux設定（點擊複製） · MikroTik RouterOS 設定（點選複製） · 伺服器位址（他們的“遠端”） · 他們的隧道位址 · 尚不存在 GRE 對等插槽。編輯客戶帳戶，輸入路由器的公共 IP 或將其留空以取得動態位址，然後儲存。 · 使用此入站作為出站 · 該帳戶區塊中的 /32，而不是 /30 對 · FOU封裝 · FOU連接埠 · GRE設定 · IKE版本 · IPsec 本機識別碼 · IPsec 可選：加密和裸 GRE 均可接受。 · IPsec 預共用金鑰 · IPsec 遠端識別碼 · 需要 IPsec：來自該客戶的裸 GRE 將被丟棄。 · 留空 · 留空，雙方得到相同的值 · 在單宿主主機上留空 · 本地地址 · 外部 TTL 是每側的，不必匹配 · 對等隧道位址 · 伺服器位址 · 此面板呈現的身份 · 遠端伺服器的公共位址屬於該帳戶的 Peer IP 欄位。僅對於動態原始 GRE 將兩個位址留空； FOU 需要固定對等點。 · 此入站接受來自對等方的任何身份 · 此入站接受其中之一，因此無論是否工作 · 此入境要求僅提供 GRE 成績 · 此入站未對該對等方使用 FOU · 此入站需要 IKEv2 · 此入站的有效 MTU · 這個面板，當遠端到達它時 · 該對等插槽被固定並封裝在 UDP 中 · 隧道位址 · 未加密：此隧道攜帶明文。 · IPsec 預先共用金鑰 · 儲存

</details>

<a id="panel-template-83"></a>
<details>
<summary>modals/inbound_info_modal.html</summary>

[web/html/modals/inbound_info_modal.html](web/html/modals/inbound_info_modal.html)

評論 · 已複製 · 複製 · 耗盡 · 關閉 · 域名 · 下載 · 開啟 · 加密 · 主機 · 上次上線 · 無 · 天 · 凍結 · 外部代理 · 流量 · IP 限制 · IP 日誌 · 清除日誌 · 地址 · 客戶 · 建立時間 · 目標埠 · 詳細資訊 · 電子郵件 · 啟用 · 到期時間 · 網路 · 埠 · 目標地址 · 總流量 · 更新時間 · 配置 · 網址 · 傑森連結 · 保持活力 · 模式 · 無內核屯 · 訂閱連結 · 訂閱 URL · Telegram 聊天ID · 載入 IP 時出錯 · 連結 · 安全設定 · 允許的 IP · 共享金鑰 · 公鑰 · 金鑰 · 密碼 · 路徑 · 協議 · 剩餘 · 安全 · 狀態 · 傳輸 · 使用情況 · 使用者名稱

</details>

<a id="panel-template-84"></a>
<details>
<summary>modals/inbound_modal.html</summary>

[web/html/modals/inbound_modal.html](web/html/modals/inbound_modal.html)

取消 · 關閉 · 期間 · 存取限制 · CA、伺服器憑證和伺服器金鑰路徑都是必要的 · 需要CA憑證和伺服器憑證 · 啟用 TCP、UDP 或兩者 · 外部代理 · 身份 · 監聽器 · 網路 · 政策 · 連接埠必須是1到65535 · PSK模式需要預先共用金鑰 · 總流量 · 安全 · 如果沒有伺服器憑證和金鑰，該協定將無法啟動 · 設定 · 嗅探 · TCP 連接埠必須為 1 到 65535 · TLS-Crypt已打開，因此需要其金鑰 · TLS-Crypt已打開，因此需要其金鑰路徑 · 傳輸配置 · UDP埠必須是1到65535 · 這個XHTTP組合是核心拒絕的組合之一 · 沒有什麼可以阻止這一點。 · 必須至少選擇一種密碼 · Clash 和 mihomo 用戶端將不會收到此入站 · 無論如何生成 · 連接埠必須是 1 到 65535 之間的整數 · 自簽名憑證 — IKEv2 用戶端警告 · 自簽章憑證 — Windows SSTP 警告 · 內建 Windows SSTP 用戶端會拒絕自簽章證書，除非您將 CA 匯入到電腦的受信任根憑證授權單位儲存體並在登錄中設定 NoCertReplicationCheck=1。本機 Windows 用戶端中沒有「忽略憑證」選項。對於真正的用戶，更喜歡綁定到主機名稱的 CA 簽名憑證。無論如何產生自簽名憑證？ · 本機 Windows/iOS/Android IKEv2 用戶端拒絕自簽章證書，除非您將產生的 CA 匯入到裝置的受信任根。對於真實用戶，首選將 CA 簽署的憑證綁定到主機名稱。無論如何產生自簽名 CA + 伺服器憑證？ · 確定

</details>

<a id="panel-template-85"></a>
<details>
<summary>modals/membership_info_modal.html</summary>

[web/html/modals/membership_info_modal.html](web/html/modals/membership_info_modal.html)

複製 · 關閉 · 下載 · 啟用 · 更多資訊 · 離線 · 已歸屬的入站用量 · 該協議沒有可提供給客戶的內容。 · 過期 · 入站來源未知的用量 · 此用量已包含在帳戶總用量中。入站來源未知；與已歸屬的入站用量相加時只計算一次。 · 匯出PDF · 匯出TXT · 協議 · 遠端 ID · 地址 · 密碼 · 傳輸 · 使用者名稱

</details>

<a id="panel-template-86"></a>
<details>
<summary>modals/nord_modal.html</summary>

[web/html/modals/nord_modal.html](web/html/modals/nord_modal.html)

關閉 · 開啟 · 登入 · 登出 · 未找到所選國家的伺服器 · 新增 NordVPN 出站 · NordVPN 出站更新 · 訪問令牌 · 新增出站 · 所有城市 · 城市 · 國家 · 負載 · 出站狀態 · 私密金鑰 · 伺服器 · 設定 · 重置 · 儲存

</details>

<a id="panel-template-87"></a>
<details>
<summary>modals/prompt_modal.html</summary>

[web/html/modals/prompt_modal.html](web/html/modals/prompt_modal.html)

取消 · 確定

</details>

<a id="panel-template-88"></a>
<details>
<summary>modals/qrcode_modal.html</summary>

[web/html/modals/qrcode_modal.html](web/html/modals/qrcode_modal.html)

已複製 · 訂閱設定 · 使用 IPv4 連接主機

</details>

<a id="panel-template-89"></a>
<details>
<summary>modals/representative_role_modal.html</summary>

[web/html/modals/representative_role_modal.html](web/html/modals/representative_role_modal.html)

允許所有群組 · 允許的群組 · 代表角色 · 所有用戶 · 建立 · 刪除 · 流量額度用盡時停用檢視權限 · 代理商停用時中斷使用者連線 · 代理商流量額度用盡時中斷使用者連線 · 每位使用者的最高流量額度（GB） · 最大用戶數 · 每位使用者的最低流量額度（GB） · 名稱 · 自己的用戶 · 檢視 · 重置使用情況 · 撤銷訂閱 · 編輯 · 使用者管理權限

</details>

<a id="panel-template-90"></a>
<details>
<summary>modals/reseller_modal.html</summary>

[web/html/modals/reseller_modal.html](web/html/modals/reseller_modal.html)

關閉 · 編輯 · 代理必須在使用面板前設定自己的驗證器。取消此要求不會關閉已啟用的雙重驗證。 · 強制啟用雙重驗證 · 用戶端活動 · 允許凍結用戶端帳戶 · 尚無可用群組，請先將入站加入群組。 · 選擇代理的群組。群組內入站的變更會自動生效。代理角色限制可指派的群組。 · 群組 · 最低儲值 (GB) · 允許系統狀態 · 系統狀態頁面描述的是主機本身：系統核心、CPU、磁碟、公網 IP、面板更新。這些都不歸經銷商管，因此預設不開放給他。開啟後，此經銷商可以開啟系統狀態頁面，側邊欄中也會顯示該頁面。 · 管理概述 · 概述是否是他們只讀的，或者也可以執行。需要允許概述，這是這些控制項所在的頁面。请注意，其中每一个（重命名面板、Xray 按钮、地理文件）还需要经销商角色不具备的权限，因此该开关本身不显示经销商当前可以使用的任何内容。正是在這裡，所以在這些行動之一成為他們的那一天，贈款就已經存在了。 · 啟用 · 暱稱 · 密碼 · 留空則保持目前密碼不變 · 為此經銷商的餘額增加流量（GB）。增加的額度會直接計入其可銷售的流量。 · 代表角色 · 全選 · 流量餘額 · 此經銷商建立帳戶時所扣除的餘額，單位 GB。建立一個 10 GB 的帳戶會扣掉其中的 10 GB。刪除帳戶或扣減其流量時，只會退回客戶從未用掉的那部分。 · 無限制 · 略過餘額檢查。消耗仍會記錄，因此日後再開啟額度限制時，先前已經賣出的部分也會一併計入。 · 用戶名 · 新增角色 · 還沒有角色。先加入角色。 · 選擇角色 · 發生錯誤 · 確定

</details>

<a id="panel-template-91"></a>
<details>
<summary>modals/ssh_config_modal.html</summary>

[web/html/modals/ssh_config_modal.html](web/html/modals/ssh_config_modal.html)

已複製 · 複製 · 下載 · 連線詳情 · 此帳戶尚無可用的 SSH 設定。 · 分享連結（掃描或導入） · sing-box 出站 · SSH 配置

</details>

<a id="panel-template-92"></a>
<details>
<summary>modals/text_modal.html</summary>

[web/html/modals/text_modal.html](web/html/modals/text_modal.html)

已複製 · 複製

</details>

<a id="panel-template-93"></a>
<details>
<summary>modals/two_factor_modal.html</summary>

[web/html/modals/two_factor_modal.html](web/html/modals/two_factor_modal.html)

取消 · 確定 · 已複製 · 原密碼 · 1. 在認證應用程式中掃描此QR碼，或複製QR碼附近的令牌並貼到應用程式中 · 2. 輸入應用程式中的驗證碼 · 要設定雙重認證，請執行以下步驟：

</details>

<a id="panel-template-94"></a>
<details>
<summary>modals/warp_modal.html</summary>

[web/html/modals/warp_modal.html](web/html/modals/warp_modal.html)

建立 · 刪除 · 關閉 · 開啟 · 更多資訊 · 總流量 · 私鑰 · 帳戶類型 · 設備已啟用 · 設備 ID · 設備型號 · 設備名稱 · 鑰匙 · 許可證密鑰 · 角色 · WARP+數據 · WARP/WARP+ 許可證金鑰 · 訪問令牌 · 帳戶資訊 · 新增出站 · 出站狀態 · 設定 · 重置 · 更新 · 使用情況

</details>

<a id="panel-template-95"></a>
<details>
<summary>modals/warp_socks_modal.html</summary>

[web/html/modals/warp_socks_modal.html](web/html/modals/warp_socks_modal.html)

關閉 · 選擇如何透過 Cloudflare WARP 進行路由： · WARP 襪子（官方 WARP-CLI） · 新增SOCKS出站 · SOCKS outbound added — Xray now routes through the local WARP proxy. · 在伺服器上安裝官方的 Cloudflare warp-cli 並在所選連接埠上以 SOCKS5 代理模式運行它。再透過127.0.0.1:&lt;port&gt;加入出站路由Xray。 · 安裝與連接 · SOCKS5 端口 · 重新安裝 · 卸載 · WARP WireGuard · 成功

</details>

<a id="panel-template-96"></a>
<details>
<summary>modals/wgc_config_modal.html</summary>

[web/html/modals/wgc_config_modal.html](web/html/modals/wgc_config_modal.html)

已複製 · 複製 · 下載 · 此帳戶尚無可用的 WireGuard 設定。 · WireGuard 配置

</details>

<a id="panel-template-97"></a>
<details>
<summary>modals/xray_balancer_modal.html</summary>

[web/html/modals/xray_balancer_modal.html](web/html/modals/xray_balancer_modal.html)

關閉 · 回退 · 最小負載 · 最少 Ping · 隨機 · 循環賽 · 選擇器 · 策略 · 容錯移轉 · 備援出站 · 主要出站正常時優先使用。主要出站故障時，選擇可用且延遲最低的備援出站。 · 主要出站 · 閘道容錯移轉 · 每輪一般探測次數 · 緊急出站 · 每輪緊急探測次數 · 緊急探測間隔 · 一般探測間隔 · 延遲上限（毫秒） · 主出站 · 分鐘 · 秒 · 依順序排列的備援出站 · 標籤 · 唯一標籤 · 確定

</details>

<a id="panel-template-98"></a>
<details>
<summary>modals/xray_dns_modal.html</summary>

[web/html/modals/xray_dns_modal.html](web/html/modals/xray_dns_modal.html)

關閉 · 確定 · 埠 · 最終查詢 · 跳過回退 · 禁用快取 · 域 · 預期 IP · 查詢策略 · 意外IP · 地址

</details>

<a id="panel-template-99"></a>
<details>
<summary>modals/xray_fakedns_modal.html</summary>

[web/html/modals/xray_fakedns_modal.html](web/html/modals/xray_fakedns_modal.html)

關閉 · 確定 · IP 池子網 · 池大小

</details>

<a id="panel-template-100"></a>
<details>
<summary>modals/xray_outbound_modal.html</summary>

[web/html/modals/xray_outbound_modal.html](web/html/modals/xray_outbound_modal.html)

關閉 · IPsec 預共用金鑰 · 連結導入成功... · 連結錯誤！ · XHTTP 物件必須是 JSON 對象 · 正在重新連接 · 已連接 · 授權組 · 認證方式 · PPP認證 · 設定所有四個標頭或不設定：它們將四種資料包類型一起替換，因此部分設定會破壞其中的一半。 · CA證書 · CA憑證路徑 · 客戶端證書 · 客戶端憑證路徑 · 向下 · 接入位址 · 額外指令 · 逐字附加指令。切勿在此處貼上內聯金鑰、tls-auth 或 tls-crypt 區塊：此欄位不被視為秘密，因此任何可以列出出站的人都可以讀取它。使用上面的字段。 · FOU封裝 · FOU端口 · IKE版本 · 匯入到表單中。在您確認之前，不會儲存任何內容。 · 該檔案是空的。 · 隧道表單中沒有欄位的鍵，省略： · 不在檔案中，因此保留儲存的值： · 不是 WireGuard 配置：需要線上部分或鍵 = 值對 · 不是 WireGuard 配置：它既不攜帶 [Interface] PrivateKey，也不攜帶 [Peer] PublicKey。 · 無法讀取該檔案。 · 跳過憑證檢查 · IPsec · IPsec 本機 ID · IPsec 預先共用金鑰 · 關鍵是開關：對於沒有 IPsec 的普通隧道，請將其留空。 · IPsec 遠端 ID · 留空保留儲存的秘密 · 保活（秒） · 客戶端金鑰 · 客戶端金鑰路徑 · 客戶端金鑰密碼 · 本地位址 · 本地ID · MPPE加密 · 不含 MPPE 的 PPTP 是明文隧道。這也是 PAP 或 CHAP 工作的唯一設置，因為 MPPE 金鑰來自 MS-CHAP 交換。 · 此版本沒有驅動程式。 · 停用 DTLS（僅限 TLS） · 客戶端協議 · 密碼 · 對等隧道位址 · 對等公鑰 · 埠 · 預共享金鑰 · 私鑰 · OpenVPN 設定檔 (.ovpn) · 傳輸配置 · HTTP 代理 · 需要伺服器憑證 EKU · 遠端流量選擇器 · 伺服器位址 · 伺服器憑證密碼 · 期望的伺服器 ID · SOCKS5 代理 · 透過該代理程式撥打VPN伺服器。僅代理外部連線；退出地址保留 VPN 的地址。 UDP 設定檔需要代理程式來允許 UDP ASSOCIATE - 如果沒有，請使用提供者的 TCP 設定檔。 · 代理密碼 · 代理端口 · 代理用戶名 · tls-auth 金鑰 · tls-crypt 金鑰 · 文件中的證書 · TOTP秘密 · 隧道位址 · 向上 · 用戶名 · 儲存時會被刪除 · 確定

</details>

<a id="panel-template-101"></a>
<details>
<summary>modals/xray_reverse_modal.html</summary>

[web/html/modals/xray_reverse_modal.html](web/html/modals/xray_reverse_modal.html)

關閉 · 橋 · 域名 · 互連 · 門戶 · 標籤 · 類型 · 入站 · 出站 · 確定

</details>

<a id="panel-template-102"></a>
<details>
<summary>modals/xray_rule_modal.html</summary>

[web/html/modals/xray_rule_modal.html](web/html/modals/xray_rule_modal.html)

關閉 · 使用者 · 網路 · 埠 · 名稱 · 值 · 屬性 · 平衡器標籤 · 例如電子郵件地址 · 入站標籤 · 出站標籤 · 來源IP · 來源連接埠 · VLESS航線 · 無法同時使用 balancerTag 和 outboundTag。如果同時使用，則只有 outboundTag 會生效。 · 域名 · 逗號分隔的項目 · 協議 · 確定

</details>

<a id="panel-template-103"></a>
<details>
<summary>nodes.html</summary>

[web/html/nodes.html](web/html/nodes.html)

取消 · 確定 · 刪除 · 編輯 · 啟用 · 已覆寫 · 儲存這個覆寫、重寫檔案並立即重新啟動核心？ · 需要重新啟動才能完成設定 · 此核心不提供 L2TP 和 PPTP 所需的 PPP/L2TP 模組。安裝程式安裝了一個內核，並將其設定為啟動預設值。 Linux 僅在全新啟動時載入全新模組，因此需要重新啟動才能完成。 · 顯示步驟日誌 · 新增節點 · 節點的公共網域或IP · 更新節點代理程式以啟用執行時間控制和設定編輯。 · 變更僅套用至選定節點。完整檔案覆寫會取代自動產生的設定；新增使用者後，可能需要重設覆寫設定。停止VPN服務不會中斷管理代理的連線。 · 核心設定 · 指令已複製 · 複製指令 · 仅选择该节点上所需的内核。当 VPN 核心需要时，Xray 作为路由/计费依赖项安装。所需的核心包可能需要網路存取。 · 管理核心 · 刪除該節點？首先移除其入界。 · 無節點連接 · 錯誤 · 新增一個節點，在遠端伺服器上執行其安裝命令，然後在此處安裝所需的核心。將入站分配給該節點並將它們新增至相同客戶帳戶。 · 在连接节点之前打开带有HTTPS的中央面板。对于私有证书，请使用安装程序 CA 文件选项。 · 已安裝，無活動入站 · 節點安裝指令 · 安裝失敗 · 安裝選定的核心 · 已安裝的核心 · 正在安裝 · 位置名稱 · 德國/法蘭克福 · 此核心尚不存在入站或配置文件。首先建立一個入站。 · 未安裝 · 已斷開/已停用 · 已連接 · 在远程服务器上以 root 身份运行此命令。一次性配對碼將在 15 分鐘後過期。除非您在此处请求一个 VPN 核心，否则不会安装任何 VPN 核心。 · 等待節點接收請求 · 内核依赖性需要在此节点上手动重新启动。 · 重新連線 · 重啟 · 運行中 · 儲存並套用 · 全選 · 選擇並複製指令 · 共享依赖项可能服务于其他核心。在停止共享依赖之前停止依赖核心；在删除 Xray 之前删除相关核心。 RADIUS 和 SSH 內建於代理程式中：刪除會停用其功能。 · 開始 · 停止 · 已停止 · 節點與位置 · 解除安裝核心 · 刪除這個核心？其入站、用户、柜台将被保留；受影响的 VPN 连接将停止。 · 重置

</details>

<a id="panel-template-104"></a>
<details>
<summary>resellers.html</summary>

[web/html/resellers.html](web/html/resellers.html)

取消 · 關閉 · 確定 · 刪除 · 編輯 · 開啟 · 載入中... · 無數據。 · 等待設定 · 強制啟用雙重驗證 · 要將此帳戶及其用戶端移入資源回收筒嗎？設定、流量配額和有效期限會保留。 · 雙重驗證 · 群組 · 帳戶 · 新增經銷商 · 允許系統狀態 · 管理概述 · 可用 · 刪除經銷商 · 刪除經銷商並刪除其帳戶 · 確定刪除此經銷商？此操作無法復原。 · 帳戶將會受到影響。選擇如何處理它們： · 刪除經銷商，保留帳戶 · 帳號繼續運作並移至管理員。他們不再計算任何經銷商餘額。 · 編輯經銷商 · 儲值 · 數量（GB） · 為此經銷商的餘額增加流量（GB）。增加的額度會直接計入其可銷售的流量。 · 儲值流量餘額 · 經銷商 · 無限制 · 已用 · 用戶名 · 新增角色 · 刪除這個未使用的角色？ · 還沒有角色。先加入角色。 · 代理商角色

</details>

<a id="panel-template-105"></a>
<details>
<summary>security.html</summary>

[web/html/security.html](web/html/security.html)

關閉 · 編輯 · 開啟 · 強制啟用雙重驗證 · 管理員要求啟用雙重驗證。請在使用面板前完成設定。此要求生效期間無法關閉雙重驗證。 · 開啟 Telegram 並確認連線 · 中斷連線 · 產生 Telegram 連線連結 · 未連線 · Telegram · 帳戶安全 · 複製連線連結 · 設定已儲存 · Telegram 機器人配置 · 原密碼 · 新密碼 · 雙重驗證 · 增加額外的驗證層以提高安全性。 · 停用雙重認證 · 輸入應用程式中的驗證碼以移除雙重認證。 · 啟用雙重認證 · 品牌廣告 · 品牌名稱 · 聯絡支援 · 儲存 · 🔄 重新整理 · 代碼

</details>

<a id="panel-template-106"></a>
<details>
<summary>settings/panel/general.html</summary>

[web/html/settings/panel/general.html](web/html/settings/panel/general.html)

自動建立客戶 · 自動刪除客戶 · 以逗號分隔；預設值：true，1，是，打開 · 類似 cron 的字串，例如@every 1m · 預設有效期限（天） · 預設限額 IP · 預設總計（GB） · 啟用LDAP同步 · 當屬性表示停用時啟用（例如，shadowInactive） · 通用標誌屬性（可選） · 如果設置，則覆蓋 VLESS 標誌；例如shadowInactive · 入站標籤 · 反轉標誌 · LDAP主機 · LDAP端口 · 未發現入站。請在入站中建立一個。 · 選擇要管理的入站（自動建立/delete） · 同步日程 · 真實的價值觀 · 使用TLS（LDAPS） · 用戶屬性（用戶名/email） · 用戶過濾器 · VLESS標誌屬性 · 品牌名稱 · 顯示於登入頁、面板及瀏覽器標題。留空以使用預設名稱。 · 證書 · 日期和時間 · 日期選擇器 · 選擇器日曆類型指定到期日期 · 到期通知閾值 · 達到此閾值時，將收到有關到期時間的通知（單位：天） · 外部流量 · 外部交通通知 · 每次流量更新時通知外部 API · 外部流量通知 URI · 流量更新將會傳送到此 URI · 語言 · 通知 · 分頁大小 · 定義入站表的頁面大小。設定 0 表示禁用 · 面板監聽域名 · 預設情況下留空以監視所有域名和 IP 地址 · 面板監聽 IP · 預設留空監聽所有 IP · 面板監聽埠 · 重啟面板生效 · 面板 url 根路徑 · 必須以 '/' 開頭，以 '/' 結尾 · 面板證書金鑰檔案路徑 · 填寫一個 '/' 開頭的絕對路徑 · 面板證書公鑰檔案路徑 · 備註模型和分隔符 · 備註示例 · 會話時長 · 保持登入狀態的時長（單位：分鐘） · 時區 · 定時任務將按照該時區的時間執行 · 流量耗盡閾值 · 達到此閾值時，將收到有關流量耗盡的通知（單位：GB） · 常規配置 · 密碼

</details>

<a id="panel-template-107"></a>
<details>
<summary>settings/panel/security.html</summary>

[web/html/settings/panel/security.html](web/html/settings/panel/security.html)

確定 · 原密碼 · 新密碼 · 新使用者名稱 · 原使用者名稱 · 管理員憑證 · 雙重驗證 · 啟用2FA · 增加額外的驗證層以提高安全性。

</details>

<a id="panel-template-108"></a>
<details>
<summary>settings/panel/service.html</summary>

[web/html/settings/panel/service.html](web/html/settings/panel/service.html)

運行中 · 已停止 · 申請 · 自動刷新 · 開機啟動 · 啟用此服務，以便麵板在重新啟動後自動啟動。 · 已安裝 · 服務狀態 · systemctl狀態和設備日誌的即時輸出。 · 載入預設值 · 服務名稱 · 面板的 systemd 單元名稱（不含 .service）。預設值：vpn-ui。 · 尚無狀態。 · 該主機沒有systemctl（不是systemd系統），因此無法在此管理服務。 · 啟動時 · 立即運行 · 立即啟動服務。如果面板目前在同一連接埠上手動執行，請先停止該執行個體（或重新啟動），以便服務可以接管。 · 狀態 · 設備的目前狀態。 · 服務單位文件 · 寫入/etc/systemd/system/&lt;name&gt;.service的systemd單元。如果需要自訂選項，請進行編輯，然後套用。 · 系統服務

</details>

<a id="panel-template-109"></a>
<details>
<summary>settings/panel/ssl.html</summary>

[web/html/settings/panel/ssl.html](web/html/settings/panel/ssl.html)

取消 · 這些服務只在啟動時讀取憑證，因此只有重啟才能換用新憑證。保持關閉時，它們會繼續使用舊憑證，直到自己下次重啟。 · 在耗用一次嘗試之前 · Cloudflare API 權杖 · 需要本區域的 Zone:DNS:Edit 權限以及 Zone:Zone:Read。權杖透過環境變數傳給 acme.sh，不會寫入任何設定，也永遠不會回傳到本頁面。 · （僅終端憑證，缺簽發者） · 自動續期 · 簽發者 · 剩餘效期 · 名稱 · 暱稱 · 複製 · 刪除此憑證 · 由面板外部管理 · 取得 SSL · 輸入使用者連到本伺服器所用的位址。我們會自行判斷如何證明該位址屬於你，並在聯絡 Let's Encrypt 之前告知你。 · 預設 · 下一張憑證要使用哪一種金鑰。它在憑證簽發時就已固定，之後除非重新取得一張憑證，否則無法更改。 · 私密金鑰與此憑證不相符 · 續期會沿用憑證簽發時所用的設定，因此這裡只影響新的憑證。 · 你為這張憑證自訂的標籤。它會顯示在憑證涵蓋的名稱旁邊，絕不會取代那些名稱。 · 本伺服器目前透過普通 HTTP 連線，瀏覽器會發出警告。輸入使用者連到它所用的位址，我們將向 Let's Encrypt 取得一張免費憑證。 · 還沒有憑證 · 續期 · 自簽 · 測試環境憑證，任何用戶端都不信任 · 面板 · 訂閱 · 只涵蓋一層：app.example.com 有涵蓋，api.app.example.com 沒有。 · 萬用字元只能透過 DNS 記錄驗證，因此需要 Cloudflare API 權杖。沒有辦法改用 80 連接埠完成。 · 關於萬用字元憑證 · 權杖需要本區域的 Zone:DNS:Edit 權限以及 Zone:Zone:Read，且該區域必須在 Cloudflare 中處於啟用狀態，也就是其名稱伺服器指向 Cloudflare。

</details>

<a id="panel-template-110"></a>
<details>
<summary>settings/panel/subscription/general.html</summary>

[web/html/settings/panel/subscription/general.html](web/html/settings/panel/subscription/general.html)

Clash / Mihomo 訂閱 · 啟用直接 Clash 和 Mihomo YAML 訂閱。 · JSON 訂閱 · 證書 · 資訊 · 間隔 · 公告 · VPN 用戶端中顯示的公告文字 · 公鑰路徑 · 訂閱服務使用的公鑰檔案路徑（以 '/' 開頭） · 監聽域名 · 訂閱服務監聽的域名（留空表示監聽所有域名和 IP） · 啟用訂閱服務 · 啟用訂閱服務功能 · 啟用路由 · 在 VPN 用戶端中啟用路由的全域設定。（僅限 Happ） · 編碼 · 訂閱服務返回的內容將採用 Base64 編碼 · 獨立啟用/停用 JSON 訂閱端點。 · 私鑰路徑 · 訂閱服務使用的私鑰檔案路徑（以 '/' 開頭） · 監聽 IP · 訂閱服務監聽的 IP 地址（留空表示監聽所有 IP） · URI 路徑 · 訂閱服務使用的 URI 路徑（以 '/' 開頭，以 '/' 結尾） · 監聽埠 · 訂閱服務監聽的埠號（必須是未使用的埠） · 個人資料連結 · VPN 用戶端中顯示的網站連結 · 路由規則 · VPN 用戶端的全域路由規則。（僅限 Happ） · 顯示使用資訊 · 客戶端應用中將顯示剩餘流量和日期資訊 · 支援連結 · VPN 用戶端中顯示的技術支援連結 · 訂閱標題 · 在VPN客戶端中顯示的標題 · 反向代理 URI · 用於代理後面的訂閱 URL 的 URI 路徑 · 更新間隔 · 客戶端應用中訂閱 URL 的更新間隔（單位：小時） · 高階配置 · 基礎配置 · 常規配置

</details>

<a id="panel-template-111"></a>
<details>
<summary>settings/panel/subscription/json.html</summary>

[web/html/settings/panel/subscription/json.html](web/html/settings/panel/subscription/json.html)

類型 · 間隔 · 添加噪音 · 並發性 · 延迟（毫秒） · 長度 · 噪音 · 數據包 · 刪除 · xudp并发 · 直接連線 · 直接與特定國家的域或IP範圍建立連線 · 分片 · 啟用 TLS hello 資料包分片 · 設定 · 多路複用器 · 在已建立的資料流內傳輸多個獨立的資料流 · 複用器設定 · 啟用 Noises. · URI 路徑 · 訂閱服務使用的 URI 路徑（以 '/' 開頭，以 '/' 結尾） · 反向代理 URI · 用於代理後面的訂閱 URL 的 URI 路徑 · 直接域名 · 直接IP · 常規配置

</details>

<a id="panel-template-112"></a>
<details>
<summary>settings/panel/subscription/subpage.html</summary>

[web/html/settings/panel/subscription/subpage.html](web/html/settings/panel/subscription/subpage.html)

複製 · 已啟用降速 · 達到門檻後的下載速度 · 尚未達到門檻 · 流量門檻 · 公平使用 · 達到門檻後的上傳速度 · 主機 · 上次上線 · 面板設定 · 訂閱應用程式下載 · 認證資訊 · 原生 VPN 連線資訊 · 自動續期 · 自動續訂次數上限 · 已續訂次數 · 方案期限（天） · 埠 · 語言 · 訂閱設定 · 密碼 · 剩餘 · 啟用 · 設定檔 · 已下載 · 到期 · 停用 · 無到期 · 狀態 · 訂閱 ID · 訂閱資訊 · 總配額 · 無限制 · 已上傳 · 使用情況 · 使用者名稱

</details>

<a id="panel-template-113"></a>
<details>
<summary>settings/panel/telegram.html</summary>

[web/html/settings/panel/telegram.html](web/html/settings/panel/telegram.html)

訊息傳送報告 · 產生 Telegram 連線連結 · 群發訊息 · 傳送個別訊息 · 權限 · 通知 · 代理和伺服器 · 電報 API 伺服器 · 要使用的 Telegram API 伺服器。留空以使用預設伺服器。 · 啟用 Telegram 機器人 · 啟用 Telegram 機器人功能 · Telegram 機器人語言 · 管理員聊天 ID · Telegram 管理員聊天 ID (多個以逗號分隔)（可通過 @userinfobot 獲取，或在機器人中使用 '/id' 命令獲取） · 通知時間 · 設定週期性的 Telegram 機器人通知時間（使用 crontab 時間格式） · Xray 出站 · SOCKS5 Proxy · 透過 SOCKS5 代理或選取的 Xray 出站連線至 Telegram。儲存後請重新啟動面板。 · 進階 crontab 設定 · 每天凌晨零時 · 設定每日時間（面板時區） · 每小時 · 每月 1 日凌晨零時 · 每 6 小時 · 每 12 小時 · 每週日凌晨零時 · Telegram 機器人令牌（token） · 從 '@BotFather' 獲取的 Telegram 機器人令牌 · 品牌廣告 · 品牌名稱 · 剩餘有效期限提醒（天） · 資料庫備份 · 傳送帶有報告的資料庫備份檔案 · CPU 負載通知閾值 · CPU 負載超過此閾值時，將收到通知（單位：%） · 登入通知 · 當有人試圖登入你的面板時顯示使用者名稱、IP 地址和時間 · 剩餘流量提醒（GB） · 聯絡支援 · 供客戶聯絡的 Telegram 使用者名稱。留空則不在訊息中顯示。 · 常規配置

</details>

<a id="panel-template-114"></a>
<details>
<summary>settings/xray/advanced.html</summary>

[web/html/settings/xray/advanced.html](web/html/settings/xray/advanced.html)

入站規則 · 出站規則 · 路由規則 · 高階 Xray 配置模板 · 最終的 Xray 配置檔案將基於此模板生成 · 全部 · 節點最終設定 · 包含節點入站的執行設定僅供檢視。請透過範本和入站表單修改設定。 · 執行檔案不可用或超過顯示限制。請更新節點代理，並在 Xray 啟動後重新整理。

</details>

<a id="panel-template-115"></a>
<details>
<summary>settings/xray/balancers.html</summary>

[web/html/settings/xray/balancers.html](web/html/settings/xray/balancers.html)

確定 · 刪除 · 編輯 · 未添加負載平衡器。 · 爆發天文台 · 最小負載 · 最少 Ping · 天文台 · 隨機 · 循環賽 · 新增負載均衡 · 容錯移轉 · 閘道容錯移轉 · 重置

</details>

<a id="panel-template-116"></a>
<details>
<summary>settings/xray/basics.html</summary>

[web/html/settings/xray/basics.html](web/html/settings/xray/basics.html)

空 · 重置為預設配置 · Freedom 協議策略 · 設定 Freedom 協議中網路的輸出策略 · 配置路由域策略 · 設定 DNS 解析的整體路由策略 · 遮蔽 BitTorrent 協議 · 訪問日誌 · 訪問日誌的檔案路徑。特殊值 'none' 禁用訪問日誌 · 基本路由 · 這些選項將阻止使用者連線到特定協議和網站 · 這些選項將根據特定的請求國家阻止流量。 · 阻止域名 · 阻止IP · 直接連線確保特定的流量不會通過其他伺服器路由。 · 直接域名 · 直接IP · DNS 日誌 · 是否啟用 DNS 查詢日誌 · 錯誤日誌 · 錯誤日誌的檔案路徑。特殊值 'none' 禁用錯誤日誌 · 常規配置 · 這些選項將決定常規配置 · IPv4 路由 · 此選項將僅通過 IPv4 路由到目標域 · 日誌 · 日誌可能會影響伺服器的效能，建議僅在需要時啟用 · 日誌級別 · 錯誤日誌的日誌級別，用於指示需要記錄的資訊 · 隱藏地址 · IP 地址掩碼，啟用時會自動替換日誌中出現的 IP 地址。 · NordVPN 路由 · NordVPN · 出站測試 URL · 測試出站連線時使用的 URL · 統計 · 入站下載統計 · 啟用所有入站代理的下行流量統計收集。 · 入站上傳統計 · 啟用所有入站代理的上行流量統計收集。 · 出站下載統計 · 啟用所有出站代理的下行流量統計收集。 · 鎖定，因為 VPN 隧道出站已啟動：隧道需要這些計數器，因此面板在其建置的配置中啟用這兩個計數器。計數器是全球性的，因此是「直接」的，每個手寫的出站也會被計算在內。刪除隧道即可恢復此設定。 · 出站上傳統計 · 啟用所有出站代理的上行流量統計收集。 · WARP 路由 · 注意：在使用這些選項之前，請按照面板 GitHub 上的步驟在你的伺服器上以 socks5 代理模式安裝 WARP。WARP 將通過 Cloudflare 伺服器將流量路由到網站。

</details>

<a id="panel-template-117"></a>
<details>
<summary>settings/xray/dns.html</summary>

[web/html/settings/xray/dns.html](web/html/settings/xray/dns.html)

確定 · 刪除 · 編輯 · 未添加DNS伺服器。 · 未添加Fake DNS伺服器。 · 新增伺服器 · 客戶端IP · 用於在DNS查詢期間通知伺服器指定的IP位置 · 禁用快取 · 禁用DNS快取 · 禁用回退 · 禁用回退DNS查詢 · 匹配時禁用回退 · 當DNS伺服器的匹配域名列表命中時，禁用回退DNS查詢 · 啟用 DNS · 啟用內建 DNS 伺服器 · 啟用並行查詢 · 啟用並行DNS查詢到多個伺服器以實現更快的解析 · 查詢策略 · 解析域名的總體策略 · DNS 入站標籤 · 此標籤將在路由規則中可用作入站標籤 · 使用系統Hosts · 使用已安裝系統的hosts檔案 · 新增假 DNS · 常規配置 · 重置

</details>

<a id="panel-template-118"></a>
<details>
<summary>settings/xray/outbounds.html</summary>

[web/html/settings/xray/outbounds.html](web/html/settings/xray/outbounds.html)

取消 · 確定 · 刪除 · 編輯 · 失敗 · 重置流量 · 確定要重置流量嗎？ · 出站規則 · 新增出站 · NordVPN · 測試 · 此出站不存在流量資料：「基本」標籤上的出站上傳和下載統計開關都已關閉，因此核心根本不計算出站位元組數。這不是零測量。 · 向下 · 向上 · 置頂 · 重置

</details>

<a id="panel-template-119"></a>
<details>
<summary>settings/xray/reverse.html</summary>

[web/html/settings/xray/reverse.html](web/html/settings/xray/reverse.html)

確定 · 刪除 · 編輯 · 未添加反向代理。 · 新增反向 · 重置

</details>

<a id="panel-template-120"></a>
<details>
<summary>settings/xray/routing.html</summary>

[web/html/settings/xray/routing.html](web/html/settings/xray/routing.html)

刪除 · 編輯 · 網路 · 埠 · 平衡器標籤 · 來源 IP · 來源連接埠 · VLESS航線 · 域名 · 新增規則 · 向下 · 置頂 · 置底 · 向上 · 協議

</details>

<a id="panel-template-121"></a>
<details>
<summary>settings.html</summary>

[web/html/settings.html](web/html/settings.html)

取消 · 已複製 · 載入中... · 面板設定 · 隱藏步驟日誌 · 顯示步驟日誌 · Telegram 機器人配置 · 此處的所有更改都需要儲存並重啟面板才能生效 · 常規 · 重啟面板 · 確定要重啟面板嗎？若重啟後無法訪問面板，請前往伺服器檢視面板日誌資訊 · 儲存 · 輸入應用程式中的代碼以更改管理員憑證。 · 更改憑證 · 停用雙重認證 · 輸入應用程式中的驗證碼以移除雙重認證。 · 啟用雙重認證 · 安全設定 · 系統服務 · 同時重啟以下服務，其線上使用者會被中斷： · 另有 {n} 個名稱 · 進度 · 刪除憑證 {name} 及其下儲存的所有版本？此操作無法復原。 · 連同其所有已儲存版本一併刪除。仍有服務在使用時會被拒絕。 · 已過期 · 取得 SSL · {days} 天後到期 · 今天到期 · 明天到期 · 還有 {days} 天有效 · 對於完全相同的一組名稱，Let's Encrypt 每 7 天只允許簽發 5 張憑證，失敗的嘗試同樣計入。 · 比 RSA 更小也更快。目前的用戶端全都支援，非常舊的則可能不支援。 · 比 P-256 更大的曲線。速度較慢，支援的用戶端也較少。 · 所有用戶端都能使用，包含使用 SSTP 與 IKEv2 的舊版 Windows 用戶端。除非有特別理由，否則請選這個。 · 相容性與 RSA 2048 相同，但交握較慢，而且在今天並不會帶來實際的安全性提升。 · 金鑰演算法 · 過程記錄 · 主機名稱或 IP 位址 · 新增暱稱 · 修改暱稱 · 任何能幫你認出它的內容 · 暱稱 · 續期 · 續期會與 Let's Encrypt 協調進行，不受任何速率限制，因此不耗用配額。 · 立即續期 · 將沿用首次簽發時的驗證方式替換憑證，不需重新選擇任何項目。 · 完成 · 未能完成 · 正在取得憑證 · 正在續期憑證 · 顯示日誌 · 目前還沒有任何日誌 · 準備憑證用戶端 · 檢查本週還剩多少憑證額度 · 檢查 Cloudflare 權杖 · 檢查本伺服器的時鐘 · 向 Let's Encrypt 索取憑證 · 檢查本伺服器所需的元件 · 查看你現有的憑證 · 檢查近期的嘗試 · 將憑證寫入磁碟 · 檢查 80 連接埠是否空閒 · 檢查 {name} 是否指向本伺服器 · 檢查你要求的名稱 · 面板 · 訂閱 · 新憑證已開始提供。 · 停止在{target}上提供此憑證？ · 該監聽端會在下次重啟後回復為普通 HTTP，瀏覽器將因此發出警告。目前的連線不會中斷。 · 一併加入 {apex} · {apex} 本身並未涵蓋。萬用字元只匹配一層標籤，因此它涵蓋 app.{apex}，但不涵蓋 {apex}。 · {apex} 也在清單中，因此裸網域與其子網域都會涵蓋。 · SSL 管理 · 訂閱設定 · 某些設定易受攻擊。建議加強安全協議以防止潛在漏洞。 · 面板預設埠存在安全風險。請配置隨機埠或特定埠。 · 面板預設 URI 路徑不安全。請配置複雜的 URI 路徑。 · 面板缺少安全連線。請安裝 TLS 證書以保護資料安全。 · 訂閱 JSON 預設 URI 路徑不安全。請配置複雜的 URI 路徑。 · 訂閱預設 URI 路徑不安全。請配置複雜的 URI 路徑。 · 安全警報 · 確定 · 受信任的裝置

</details>

<a id="panel-template-122"></a>
<details>
<summary>xray.html</summary>

[web/html/xray.html](web/html/xray.html)

載入中... · Xray 設定 · 刷新 · 客戶 · 網路 · 埠 · 流量 · （自訂） · 執行Xray時發生錯誤 · 全部廣告 · 私有IP · VLESS路線 · 核心設定 · 此核心尚不存在入站或配置文件。首先建立一個入站。 · 已斷開/已停用 · 等待節點接收請求 · 節點與位置 · 此處的所有更改都需要儲存並重啟面板才能生效 · 負載均衡 · 出站規則 · 路由規則 · 高階配置 · 新增負載均衡 · 選擇器 · 策略 · 編輯負載均衡 · 刪除前請先從閘道移除此出站。 · 標籤 · 基礎配置 · 新增伺服器 · DNS範本 · 域 · 編輯伺服器 · 預期 IP · 新增假 DNS · 編輯假 DNS · IP 池子網 · 池大小 · 新增出站 · 新增反向 · 地址 · 域名 · 編輯出站 · 編輯反向 · 反向 · 測試 · 測試出站失敗 · 測試失敗 · 測試結果 · 測試成功 · 未統計 · 類型 · 重新啟動 Xray · 新增規則 · 目的地址 · 編輯規則 · 入站 · 資訊 · 出站 · 來源 · 儲存 · 協議 · 不再顯示 · 此連線不安全。在啟用 TLS 進行資料保護之前，請勿輸入敏感資訊。 · 安全警報 · 發生錯誤 · 確定

</details>

</details>
