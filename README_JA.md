# VPN-UI v1.0.0 — 最初の安定版リリース

[English](README.md) | [فارسی](README_FA.md) | [العربية](README_AR.md) | [Español](README_ES.md) | [Bahasa Indonesia](README_ID.md) | [日本語](README_JA.md) | [Português (Brasil)](README_PT_BR.md) | [Русский](README_RU.md) | [Türkçe](README_TR.md) | [Українська](README_UK.md) | [Tiếng Việt](README_VI.md) | [简体中文](README_ZH.md) | [繁體中文](README_ZH_TW.md)

[**パネル設定リファレンス**](#panel-options)

VPN-UI は、マルチプロトコル VPN 管理パネルです。 **v1.0.0 は、このフォークの最初の安定リリースです。** ソース、インストーラー、およびアップデートは、[Sir-MmD/vpn-ui](https://github.com/admin6501/vpn-ui) および [3X-UI](https://github.com/Sir-MmD/vpn-ui) に基づいて、[admin6501/vpn-ui](https://github.com/MHSanaei/3x-ui) から提供されます。

## 13の言語

パネル、サブスクリプション ブラウザ ページ、内蔵 Telegram ボット、共有 UI コントロールは、英語、ペルシア語、アラビア語、スペイン語、インドネシア語、日本語、ポルトガル語 (ブラジル)、ロシア語、トルコ語、ウクライナ語、ベトナム語、中国語 (簡体字)、中国語 (繁体字) をサポートしています。言語セレクターで Web 言語を選択します。 Telegram 設定でボット言語を構成します。ボットは、Telegram チャットごとに個別の自動設定ではなく、構成された言語を使用します。

Web リクエストは、同時パネルおよびサブスクリプションリクエストを含め、独自の言語を保持します。地域のバリエーションは、サポートされているロケールに解決されます。ダイアログ、カレンダー、ページネーションでは、選択した言語が使用されます。プロトコル識別子、構成キー、コマンド名、および診断出力は、元の構文を保持します。ターミナルのインストーラは英語を使用します。移行ウィザードではペルシア語と英語が提供されます。 [docs/TRANSLATIONS.md](#guide-docs-translations-md) を参照してください。

## プロトコルとコア

| ランタイム | プロトコルと実装 |
| --- | --- |
| バンドルされた X 線 | VLESS, VMess, Trojan, Shadowsocks, Hysteria2, AnyTLS, TUIC, NaiveProxy, WireGuard |
| ポータブル VPN バックエンド | OpenVPN (TCP/UDP)、OpenConnect (ocserv)、L2TP、PPTP、SSTP、IKEv2 |
| カーネルトンネル | WireGuard (`wg-c`)、AmneziaWG (`awg`)、および GRE、サポートされている場合はオプションの IPsec または FOU |
| 内蔵リレー | MTProto プロキシとアカウントごとの認証を備えた SSH プロキシ |

IPsec はコア インストールで選択可能で、L2TP/IKEv2 の共有依存関係でもあります。必要な依存関係は、インストールされている別のコアがそれらを必要とする間も保持されます。カーネル WireGuard とネイティブ Xray WireGuard は異なる実装です。組み込みの SSH 機能は VPN トラフィックを転送します。ルートシェルは提供されません。

完全なバイナリには、ポータブル バックエンド、パッチ適用された Xray コア、ACME クライアント、および 6 つの地理データ ファイル (ベース、イラン、ロシアの geoip/geosite) が含まれています。 OS パッケージ、カーネル モジュール、カーネル ヘッダー、および DKMS は引き続きホスト要件です。 [コア] ページには、インストールの進行状況、不足している前提条件、および実際のサービス ステータスが表示されます。 IPsec が有効になっていない限り、プレーン GRE は暗号化されません。 PPTP はレガシー プロトコルです。 [docs/ARCHITECTURE.md](#guide-docs-architecture-md) を参照してください。

## ユーザー、グループ、サブスクリプション

**ユーザー**で顧客を管理し、**受信**でインフラストラクチャを管理し、**グループ**で再利用可能な受信割り当てを管理します。 1 つのアカウントで、共有クォータとサブスクリプションを使用して、互換性のある複数の受信とロケーションを使用できます。グループを変更すると、アカウントの資格情報を置き換えることなく割り当てが更新されます。個々のメンバーシップの切り替えとグローバル アカウントの切り替えは分離されたままになります。

API フィールド名が `totalGB` であるにもかかわらず、トラフィック制限はバイト単位で保存されます。トラフィック制限がゼロのアカウントのトラフィックは無制限です。有効期限がゼロの場合は、期限が無制限であることを意味します。遅延開始プランは、最初の使用時に開始されます。概要の合計では、メンバーシップごとに 1 人のユーザーではなく、一意のアカウントの数がカウントされます。異なるアカウント間でサブスクリプション ID を共有すると、それらの構成が一緒に公開されます。アイデンティティを統合したり、個別の制限を 1 つの共有アカウント クォータに変換したりすることはありません。

バンドルされたコアは、新しい使用法をそのソース インバウンドに帰属させます。アカウント情報には、測定された株式と過去の未帰属残余が個別に表示されます。アップグレードすると、既存の使用状況が維持されます。古いアカウントのみのレコードは、履歴分割を再作成できません。外部プロキシ エンドポイントは、アカウント/構成のエクスポートで一貫して使用されます。 OpenVPN プロファイルと WireGuard ピア ファイルは、対応する構成ビューからダウンロードできます。

### 更新、トラフィックのリセット、フリーズ

**ユーザー → クライアントの 3 点メニュー → 更新** により、メンバーシップ全体で現在のアップロード/ダウンロードがクリアされ、今から全パッケージ期間が開始され、アカウントが有効になります。トラフィックのみ、時間のみ、組み合わせたプラン、および完全に無制限のプランがサポートされています。クォータ、パスワード、UUID、サブスクリプション ID、デバイス キー、ピア アドレス、および受信アクセスは変更されません。不明なレガシー期間では、日数を一度尋ねて記憶します。

**トラフィックのリセット** は、有効期限を再開したり、手動で無効にしたアカウントを有効にしたりせずに、現在の使用量をクリアします。 **凍結**は残りの日数を一時停止します。解凍すると残りが復元されます。更新では、代わりに録画されたパッケージの全期間が使用されます。生涯アカウンティングと累積ノードカウンターは保存されます。代表者の制限と障害のあるメンバーシップは引き続き適用されます。 [docs/CLIENT-RENEWAL.md](#guide-docs-client-renewal-md) および [docs/PANEL-GUIDE.md](#guide-docs-panel-guide-md) を参照してください。

### 速度とアクセス制限

ダウンロード/アップロードのオーバーライドは、KB/秒、MB/秒、または Mbps を受け入れます。空の場合は受信設定を継承します。ゼロは、その方向に無制限を意味します。ストレージは 1024 バイト KB/秒を使用しますが、Mbps は 10 進数のメガビットを意味します。 UI の MB/秒は 1024 ベースのバイトを使用します。**3 MB/s = 24 Mib/s ≈ 25.17 Mbps** に相当します。速度値は、正の場合は少なくとも 1 KB/秒に丸められます。

ソース IP の制限では、1 つの NAT の背後にある物理デバイスではなく、目に見えるアドレスがカウントされます。セッションとピアの制限はプロトコルによって異なります。 WireGuard/AmneziaWG は個別のデバイス構成を発行します。サポートされる制限は各形式に示されています。ノードのセッション/IP 制限は各ノードに対してローカルです。

## 管理者および代表者

初期管理者は、保護されたパネルの所有者です。管理者の役割とカスタム権限によって操作が決まります。グループ/インバウンド割り当てによって範囲が決まります。所有者に依存したデータベース、認証、実行可能操作は個別に保護されます。明示的なパネル設定許可により、テレグラム、LDAP、証明書、サービス設定を含む完全な許可設定ページが開きます。

新しい代表アカウントは、消費ベースの会計と範囲指定されたロールを使用します。既存のプリペイド アカウントは独自の請求ルールを保持します。更新、削除、および使用量のリセットの許可は別のものです。手動更新には、より狭い範囲での更新とリセットの両方の権限が必要です。所有権の譲渡では顧客の資格情報が保持され、対象となる所有者に制限されます。許可を使い果たした代表者には、設定された切断ポリシーが引き続き適用されます。

サインインしているすべてのアカウントは、**アカウント セキュリティ**で独自の認証システムを管理できます。登録には、現在のパスワードと有効なワンタイム コードが必要です。マネージャーは、代表者に 2 要素登録を要求できます。保留中の登録では、アカウントのセキュリティとログアウトのみが許可されます。シークレットとサブスクリプション リンクは資格情報として扱う必要があります。

## 複数の場所にあるノード

1 つの中央パネルが、アウトバウンドの検証済み HTTPS を介して専用のロケーション エージェントを管理します。ノードは 1 つのパネルとペアになります。エージェントを別のロケーション サーバーにインストールし、ノードの [コア] ダイアログで必要なコアを選択します。最初のエージェントのインストールでは、VPN コアはアクティブになりません。 **ノードと場所の管理** を使用してノード管理を委任します。代表者はこのインフラ補助金を受け取ることはできません。

エージェントのポーリングと表示される「ノード」ページは毎秒更新されます。ホスト診断は、通常は 5 秒ごとに個別に更新されます。スナップショットを変更しないと、クライアント テーブルの書き換えが回避されます。変更された構成により、影響を受けるコアが調整されます。コアのインストール/削除、ランタイム制御、構成編集では、継続的な進行状況と確認応答が表示されます。

アカウントは、複数の場所にわたって 1 つの中央クォータとサブスクリプションを保持します。承認された累積レポートは二重に請求されることはありません。変更は非同期的に伝播します。機内トラフィックと同時ロケーションにより、一時的に割り当てを超える場合があります。オンライン ノードのデータは 35 秒後に古くなります。 90 秒間管理リースを失うと、カウンタを保持したまま VPN データ プレーンが停止します。新しい有効なスナップショット復元サービス。 [docs/NODES.md](#guide-docs-nodes-md) および [docs/NODES.fa.md](#guide-docs-nodes-md) を参照してください。

## システム要件

Linux amd64 (x86-64) または arm64 (aarch64)、root アクセス、Bash、および実行中の systemd システムが必要です。 Ubuntu 24.04 および Debian 12/13 が推奨される展開ターゲットです。ホストのネットワーク権限とプロトコル固有のモジュールは引き続き必要です。パネルのインストールが成功しても、すべてのディストリビューション、カーネル、または VPS 上のすべてのプロトコルが認定されるわけではありません。 [table.md](#guide-table-md) を参照してください。

標準のインストールディレクトリは`/opt/vpn-ui`です。インストールされた実行可能ファイルは、両方のアーキテクチャで互換性名 `/opt/vpn-ui/vpn-ui-amd64` を保持します。バンドルされたコア ファイル名は、実際のアーキテクチャに従います。ノードは `/opt/vpn-ui-node` と独自の systemd サービスを使用します。

## オンラインでインストールまたはアップデートする

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/deploy.sh -o deploy.sh
sudo bash deploy.sh
```

同じコマンドは、データベースとログイン設定を保持したまま、既存の標準インストールを更新します。まずバックアップしてください。新規インストールでは、ランダムな認証情報、ポート、Web パスが出力されます。出力された HTTP/HTTPS スキームを含む正確な URL を開き、`0.0.0.0` などのリッスン アドレスをサーバーの到達可能なアドレスに置き換えます。新規インストールでは、TLS が設定されるまで HTTP を使用します。

既存のペアリングされたノードの場合は、そのインストーラーをダウンロードして実行します。メニューからインストール/アップデートを選択します。既存のペアリングとカウンターは保持されます。

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/install-node.sh -o install-node.sh
sudo bash install-node.sh
```

新しいノードは、中央パネルで生成されたペアリング コマンドを使用する必要があります。ノード メニューには、ステータス、開始、停止、再起動、最近のログ、確認された削除も表示されます。 `--install` は、メニュー以外の直接更新パスを保持します。 [management-cli-plan.md](#guide-management-cli-plan-md) を参照してください。

## オフラインでのインストールとアップデート

アーキテクチャに一致するバイナリ `install-offline.sh` および `SHA256SUMS` を [安定版リリース](https://github.com/admin6501/vpn-ui/releases/tag/v1.0.0) からダウンロードします。これらをまとめて転送し、インストール前に利用可能なファイルを確認します。

```bash
sha256sum --ignore-missing -c SHA256SUMS
sudo bash install-offline.sh ./vpn-ui-amd64
# ARM64: sudo bash install-offline.sh ./vpn-ui-arm64
```

オプションの適切な前提条件の質問は、EOF を含めてデフォルトで **No** になります。いいえ、パネルのインストールはローカルに維持されます。はいには、到達可能な apt リポジトリが必要です。 apt エラーが報告され、ローカル インストールが続行されます。必要な OS パッケージとカーネル モジュールを個別にプレインストールまたは転送します。更新により、データベース、認証情報、TLS 設定が保存され、プライベート ロールバック バックアップが保持されます。

インストーラーは `VPNUI_OFFLINE=1` を記録し、パッケージの自動ダウンロード、パブリック IP ルックアップ、および地理データの更新を無効にします。 VPN トラフィックは引き続き機能します。手動アップデート、WARP および ACME の発行/更新には引き続きインターネットが必要です。オフライン ノードのインストールには、一致するノード バイナリと `install-node.sh` をそのペアリング オプションとともに使用します。 [docs/OFFLINE-INSTALL.md](#guide-docs-offline-install-md) を参照してください。

## PasarGuard バックアップの移行

まず互換性のある行先パネルを取り付けてください。 VPN アカウントと受信は空である必要があります。既存のパネルの Web/TLS 設定は保持されます。実行:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/migration/install.sh)
```

ペルシア語または英語を選択し、絶対バックアップ ZIP パスを指定します。移行パッケージには、別のパネル バイナリではなく、スクリプトと構成が含まれています。 Python 3 と解凍が必要です。オフライン変換の場合は、`vpn-ui-auto-migration.zip` を転送して抽出し、その `migrate.sh` をバックアップ パスで直接実行します。

サポートされているアカウント ID、管理者の所有権、グループ/割り当て、ホスト、パスワード ハッシュ、およびサブスクリプション互換性メタデータがインポートされます。以前の管理者パスワードを使用します。ハッシュでは平文のパスワードを明らかにすることはできません。 PasarGuard ノードはインポートされません。ドメイン/IP を変更するには、サブスクリプションのベース アドレスを更新し、エクスポートされたエンドポイントを確認する必要があります。変換された構成を確認し、実際に使用するプロトコルをテストします。 [migration/INSTALL-MIGRATION.fa.md](#guide-migration-install-migration-fa-md) を参照してください。

## 運用、バックアップ、リカバリ

```bash
sudo vpn-ui
systemctl status vpn-ui --no-pager
journalctl -u vpn-ui -n 100 --no-pager
```

印刷されたプライベート ログインの詳細または管理メニューを使用して、アクセスを回復します。 SQLite ファイルをコピーする前にサービスを停止し、WAL/SHM サイドカーを保持するか、一貫した SQLite バックアップを作成します。 TLS マテリアル、サービス オーバーライド、ノード データベースを安全に保存します。トラフィックのリセットまたは更新はデータベースの復元ではありません。アンインストールするとデータが削除されます。続行する前に確認を調べてください。 [accounts-upgrade-guide.md](#guide-accounts-upgrade-guide-md) および [SECURITY.md](#guide-security-md) を参照してください。

## アセットをリリースする

| ファイル | 目的 |
| --- | --- |
| `vpn-ui-amd64` | Linux x86-64 用の完全な中央パネル |
| `vpn-ui-arm64` | Linux aarch64 用の完全な中央パネル |
| `vpn-ui-node-amd64` | Linux x86-64 専用のロケーション エージェント |
| `vpn-ui-node-arm64` | Linux aarch64 専用のロケーション エージェント |
| `install-offline.sh` | ロールバックをサポートするローカル パネル インストーラー/アップデート |
| `install-node.sh` | ノードのインストール、更新、管理メニュー |
| `vpn-ui-auto-migration.zip` | PasarGuard 変換スクリプトと構成 |
| `SHA256SUMS` | 上記の 7 つのダウンロード可能なアーティファクトの SHA-256 チェックサム |

## ビルド、テスト、ドキュメント化

```bash
git clone --recurse-submodules https://github.com/admin6501/vpn-ui.git
cd vpn-ui
./build.sh --help
./build.sh
```

`go.mod` の Go ツールチェーンと固定されたサブモジュール/セキュリティ パッチを使用します。完全なリリースでは、コア、バックエンド、およびすべての地理データを構築する必要があります。スキップされたバンドルは開発バイナリを生成します。ビルドには、オンラインの依存関係、C ツールチェーン、および必要に応じて Docker を含むバックエンド ビルド ツールが必要です。 ACME には、クライアントがバンドルされている場合でもインターネットが必要です。

リリース ワークフローでは、サポートされている言語でのネイティブ アーキテクチャ、重点的なアカウンティングと権限の動作、実際の Xray/ノード データ パス、オフライン インストール/更新、およびブラウザの動作の両方を検証します。個別の Incus プロトコル/配布マトリックスには、準備された特権付き VM ホストとインターネットが必要です。その存在は、すべてのマトリックス エントリが再実行されたという証拠ではありません。 [test_unit/README.md](#guide-test-unit-readme-md)、[docs/INDEX.md](#documentation)、[api-reference.md](api-reference.md)、および [.github/workflows/release.yml](.github/workflows/release.yml) を参照してください。

## ライセンス

[GPL-3.0](LICENSE)。元のプロジェクトとサードパーティの通知はそのまま残ります。ベンダー/サブモジュールの README では、独自のコンポーネントについて説明しています。パネルの取り付けと操作にはこのフォークのガイドを使用してください。


## Telegram 販売ボット

Ubuntu または Debian 向けに、ウォレット付きの VPN-UI 販売・サービス管理用 Telegram ボットを用意しています。新規インストールはローカルデータベースを作成し、Cloudflare のデータは移行しません。[ボットの手順](#guide-telegram-bot-readme-sales-bot-md)。

独立した販売ボットの表示言語はペルシア語です。複数パネル、カテゴリ、残量を引き継ぐ更新、任意の移行をサポートします。[API](api-reference.md#representative-and-bot-integration)・[移行ガイド](#guide-docs-bot-location-migration-fa-md)。

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/scripts/install-telegram-bot.sh -o install-telegram-bot.sh && sudo bash install-telegram-bot.sh
```

<!-- embedded-guides -->
<a id="documentation"></a>
## ドキュメントと操作ガイド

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
<summary>パネル設定リファレンス</summary>


<a id="panel-template-1"></a>
<details>
<summary>activity.html</summary>

[web/html/activity.html](web/html/activity.html)

すべて · キャンセル · 閉じる · 作成 · 削除 · 無効 · 編集 · 追加されたバランサーはありません。 · 有効 · ログイン · ログアウト · アプリ名 · 古いアクティビティログを自動削除 · 通信をブロックしました · 選択候補 · 最後にルーティングした接続 · まだ接続はルーティングされていません · 手動指定 · 優先ルート · 最近使用 · 最後の選択を取得できません · バランサーの現在の状態を取得できません · 変更したユーザー · クライアントの所有者 · 支払いを確認 · このクライアントの最新の変更分の支払いを受け取りましたか？ · 日時 · 該当するアクティビティ履歴を削除しますか？ · 今月の履歴を削除 · 指定日まで削除 (UTC) · ダウンロードURL · イベント · 変更された項目 · 使用中 · 利用可能なアウトバウンドがありません · 更新 · 自分の履歴から非表示にする · アカウントで絞り込む · 最新の60件と過去24時間のすべての記録は削除できません。 · 残量不足の通知を表示 · 期限切れが近いクライアントの通知を表示 · 月 (UTC) · 自分のアカウント · 次へ · This entry is not hidden · 確認待ちの支払いはありません · オペレーティングシステム · 通信量または有効期間を追加 · クライアントの新規作成、更新、通信量の追加、有効期間の延長は、支払いを確認するまで保留になります。 · クライアントの支払いを通知 · プラットフォーム · 前へ · クライアントの変更を記録 · 残り容量 · 自動更新の通知を表示 · 自動更新 · Restore to history · 保存日数 · このアカウントに自身のログイン・ログアウト履歴の表示を許可する · ごみ箱 · クライアントを復元するときは、新しい通信容量と有効期間を設定してください。 · 自分のクライアント · 完全に削除 · この項目を完全に削除しますか？ · ごみ箱を空にする · このセクションのすべての項目を完全に削除しますか？ · 管理者と再販業者 · 復元 · 所有者不明 · メールアドレス · 有効期限 · 有効期限 (日数) · クライアント · 総トラフィック · フォールバック · 最小負荷 · 最低Ping · ランダム · ラウンドロビン · 1GBあたりの日数 · アウトバウンドルール · フェイルオーバー · ゲートウェイのフェイルオーバー · 緊急アウトバウンド · 主アウトバウンド · 順序付き予備アウトバウンド · 保存 · 成功 · 無制限 · ユーザー名

</details>

<a id="panel-template-2"></a>
<details>
<summary>admins.html</summary>

[web/html/admins.html](web/html/admins.html)

すべて · キャンセル · 確認 · 作成 · 削除 · 無効 · 編集 · 有効 · 読み込み中... · 管理者 · データなし。 · なし · このアカウントとそのクライアントをごみ箱に移動しますか？ 設定、容量、有効期限は保持されます。 · 管理者を追加 · 個別の権限 · 管理者を削除 · この管理者を削除しますか？この操作は元に戻せません。 · 管理者を編集 · ニックネーム · パネル所有者 · 権限 · インバウンドを再割り当て · この管理者が所有するすべてのインバウンドを別の管理者に移動します。 · 削除する前に管理者を別のロールに割り当ててください。 · この管理者ロールを削除しますか？ · ロール名 · 管理者ロール · スーパー管理者 · すべての権限が有効です。所有権で保護された操作は所有者専用です。 · 二段階認証 · ユーザー名 · グループ · ステータス

</details>

<a id="panel-template-3"></a>
<details>
<summary>client_activity.html</summary>

[web/html/client_activity.html](web/html/client_activity.html)

キャンセル · 閉じる · 削除 · 無効 · 有効 · データなし。 · オフライン · オンライン · クライアントのアクティビティ · 過去30日間のローカル接続アクティビティです。クライアント設定で記録を有効にしてください。 · 市区町村 · 接続数 · 初回観測 · 最終観測 · IP による位置は概算です。 · オンライン IP 検索 · 有効にすると、クライアントの詳細を表示したとき、位置または事業者データがない公開 IP を HTTPS で IPWhois に送信します。 · 都道府県または地域 · IP とドメインの詳細 · 更新 · ネットワーク事業者 · 次へ · 表示できるクライアントアクティビティはありません · 観測期間 · 観測したドメイン · 観測した IP アドレス · 前へ · すべてのアクティビティログを削除 · 現在の検索対象外も含め、アクセスできるすべてのクライアントのアクティビティログを完全に削除しますか？ · このクライアントのログを削除 · このクライアントの選択したアクティビティログを完全に削除しますか？ · 開始日（UTC） · 終了日（UTC） · 両方の日付を空欄にすると、選択した種類のログを全期間削除します。指定した両日を含み、接続開始時刻を基準とします。 · 接続アクティビティを記録 · 接続時間 · 切断時刻 · 接続履歴 · 接続時刻 · 総使用量 · 終了時刻不明 · 自動更新 · 間隔 · 詳細情報 · ダウンロード · アップロード · 分 · 秒 · 検索 · エラーが発生しました

</details>

<a id="panel-template-4"></a>
<details>
<summary>clients.html</summary>

[web/html/clients.html](web/html/clients.html)

キャンセル · コメント · コピー済み · コピー · 削除 · 消耗済み · 無効 · 編集 · 有効 · 最終オンライン · 読み込み中... · クライアント · オフライン · オンライン · 期限切れのクライアント · 所有者不明 · 一括作成 · 所有者の変更 · 既定 · 初回使用後に開始 · フリーズ · 冷凍 · 所有者 / 再販業者 · アカウントは新しい所有者のリストに移動します。以前の使用量は、以前の再販業者に請求されたままになります。 · アカウント所有者の変更 · 凍結解除 · アカウント情報 · クライアント追加 · 自動更新 · 残りの更新回数 · 日 (初回使用後) · このクライアントは、提供中のすべてのインバウンドから削除されます: · クライアントを削除 · 行間を詰める · メールアドレス · 有効期限 · インバウンド · ダウンロード・アップロード速度（約10秒） · インバウンドなし · アカウントは認証情報・データ量・利用履歴をそのまま保持しますが、提供するインバウンドがないため、選択するまで接続できません。 · パス · プロトコル数 · 総トラフィック · 更新 · 代理店の権限と残高規則が適用されます。GBあたり日数のプランでは更新時にプラン全体を購入します。 · 契約期間（日） · 送受信量をゼロにし、今から契約期間を再開して利用者を有効にします。容量上限、接続情報、アクセス権と累計履歴は保持します。 · 元の期間は未記録です。日数を一度入力すると次回以降の更新に使われます。 · 行間を広げる · メールアドレス、コメント、インバウンドで検索 · 件選択中 · 共有リンク · リンク · 共有 · この値には入バウンドの記録がない使用量が含まれています。その共有部分はアカウントの合計に含まれています。 · 並び替え · 残り日数（少ない順） · 名前 · 新しいクライアント順 · 古いクライアント順 · 残り通信量の割合（少ない順） · 日 · 期限切れ · なし · VPN ユーザー名 · ユーザー · 間隔 · 一括操作 · クリア · トラフィックが尽きたクライアントを削除 · パネル内の全クライアント · 自分のクライアントのみ · 選択した範囲の期限切れクライアントを削除しますか？ · 有効化 · PDF のエクスポート · TXT のエクスポート · 情報 · すべてのクライアントトラフィックをリセット · トラフィックリセット · トラフィックをリセットしてもよろしいですか？ · サブスクリプション設定 · パスワード · リセット · 無制限

</details>

<a id="panel-template-5"></a>
<details>
<summary>common/client_audit.html</summary>

[web/html/common/client_audit.html](web/html/common/client_audit.html)

コメント · 無効 · 有効化 · 有効 · インバウンド一覧 · クライアントの所有者 · 認証情報 · グループ · 初回の有効期間 · 初期容量 · 制限 · 残り容量 · 更新期間 · 自動更新 · 現在の使用量をゼロにリセットしました · 初回使用後に開始 · 冷凍 · メールアドレス · 総トラフィック · リセット · ステータス · ダウンロード · 有効期限 · 期限なし · 合計クォータ · アップロード · 無制限 · 利用状況

</details>

<a id="panel-template-6"></a>
<details>
<summary>common/device_lock.html</summary>

[web/html/common/device_lock.html](web/html/common/device_lock.html)

ログアウト · 旧パスワード · PINをお忘れですか？ · パネルはロックされています · デバイスのPINを再設定する · ロックを解除 · コード

</details>

<a id="panel-template-7"></a>
<details>
<summary>common/page.html</summary>

[web/html/common/page.html](web/html/common/page.html)

閉じる · サブスクリプション用アプリのダウンロード · バランサーの状態 · クライアントの変更履歴 · クライアントのアクティビティ · 期限切れのクライアント · ログイン・ログアウト履歴 · 残量が 1 GB 未満のクライアント · 1日以内に期限切れになるクライアント · 支払い確認待ち · 自動更新 · アクティビティ · ごみ箱 · パネルをロック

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

管理者 · クライアント · サイドバーを折りたたむ · コア設定 · ダッシュボード · サイドバーを展開 · インバウンド一覧 · ログアウト · メインナビゲーション · リセラー · パネル設定 · Xray設定 · アカウントのセキュリティ · グループ · ノードとロケーション · Telegramボット設定

</details>

<a id="panel-template-10"></a>
<details>
<summary>component/aSubBlock.html</summary>

[web/html/component/aSubBlock.html](web/html/component/aSubBlock.html)

サブスクリプション設定

</details>

<a id="panel-template-11"></a>
<details>
<summary>component/aTableSortable.html</summary>

[web/html/component/aTableSortable.html](web/html/component/aTableSortable.html)

確認 · データなし。 · リセット

</details>

<a id="panel-template-12"></a>
<details>
<summary>component/aThemeSwitch.html</summary>

[web/html/component/aThemeSwitch.html](web/html/component/aThemeSwitch.html)

ダーク · テーマ · ウルトラダーク

</details>

<a id="panel-template-13"></a>
<details>
<summary>component/bulkOpsModal.html</summary>

[web/html/component/bulkOpsModal.html](web/html/component/bulkOpsModal.html)

閉じる · すべて選択 · グループに追加 · 移動先グループ · グループの変更は全メンバーに適用されます。新しいインバウンドは使用前にグループに追加してください。 · グループメンバーを移動 · 移動元グループの全ユーザーが移動先グループに移り、他のグループへの所属は維持されます。 · グループから削除 · 移動元グループ · グループ · 金額 · 適用する · 一括操作 · 選択されたアカウント · 日 · 到着予定時刻 · アカウントは、一度に 1 つの l2tp、pptp、または ikev2 受信のみに使用できます。これらはそれぞれ、受信に名前を付けない共有デーモンを通じて認証されるため、2 番目のデーモンが暗黙的に使用されることはありません。 · 日を追加 · トラフィックを追加 · 削除 · 無効にする · 有効にする · フリーズ · 日数を減算します。 · トラフィックの減算 · 凍結解除 · 操作 · 無効なアカウントをスキップします · 初回使用後の開始アカウントをスキップする · 無制限のアカウントをスキップします

</details>

<a id="panel-template-14"></a>
<details>
<summary>component/clientActionIcons.html</summary>

[web/html/component/clientActionIcons.html](web/html/component/clientActionIcons.html)

キャンセル · 削除 · 詳細情報 · このインバウンドから外す · このアカウントは、ほかに提供中のインバウンドではそのまま利用できます。 · PDF のエクスポート · TXT のエクスポート · AmneziaWG 構成 · GRE セットアップ · SSH 構成 · WireGuard 構成 · QRコード

</details>

<a id="panel-template-15"></a>
<details>
<summary>component/clientActions.html</summary>

[web/html/component/clientActions.html](web/html/component/clientActions.html)

キャンセル · 確認 · 削除 · オフライン · オンライン · フリーズ · 凍結解除 · オンライン。このアカウントのいずれかの Xray インバウンドですが、Xray はどれかを報告しません。 · 影響を受けています · %INBOUNDS% インバウンド アカウントと %CLIENTS% アカウントを完全に削除しますか?受信を削除すると、そのアカウントがすべて削除されます。これを元に戻すことはできません。 · Bulk update applied / skipped · 少なくとも 1 つの受信を選択します。 · 一括操作 · スキップされました · トラフィックが尽きたすべてのクライアントを削除してもよろしいですか？ · トラフィックが尽きたクライアントを削除 · クライアント削除 · クライアントを削除してもよろしいですか？ · アカウントが選択されていません · %COUNT% 件の受信で配信されました · アカウントは、一度に 1 つの l2tp、pptp、または ikev2 受信のみに使用できます。これらはそれぞれ、受信に名前を付けない共有デーモンを通じて認証されるため、2 番目のデーモンが暗黙的に使用されることはありません。 · すべてのクライアントのトラフィックをリセットしてもよろしいですか？ · すべてのクライアントトラフィックをリセット · このインバウンドクライアントのすべてのトラフィックをリセットしてもよろしいですか？ · トラフィックリセット · トラフィックをリセットしてもよろしいですか？ · エクスポートに失敗しました · 利用可能 · 処理されるアカウント · 一括処理に必要な通信量が足りません。不足分 · QRコード · リセット

</details>

<a id="panel-template-16"></a>
<details>
<summary>component/trusted_devices.html</summary>

[web/html/component/trusted_devices.html](web/html/component/trusted_devices.html)

設定を保存しました · 旧パスワード · 保存 · 管理者 · 自動ロックの無効化を許可する · 既存のデバイスにも有効期間を適用する · 無操作時の自動ロック · デバイスのPINを変更する · PINを確認 · このデバイス · 残り日数 · 信頼済みデバイスを有効にする · このデバイスを信頼する · このデバイスを信頼済みに設定し、PINを登録しました。 · 期限切れ · 信頼の有効期限 · 初回ログイン · 最終操作 · 最長アイドル時間（秒） · 最短アイドル時間（秒） · 分 · 自動ロックを無効にする · 現在のPIN · パネル所有者 · 販売代理店 · デバイスのPINを再設定する · デバイスの信頼を取り消す · このアカウントの全デバイスの信頼を取り消す · 取り消し済み · アカウント名またはIDで検索 · 秒 · 信頼済みデバイス · 信頼の有効期間（日） · 信頼済み · 信頼の開始日時 · コード

</details>

<a id="panel-template-17"></a>
<details>
<summary>core.html</summary>

[web/html/core.html](web/html/core.html)

キャンセル · 閉じる · 確認 · ダウンロード · 読み込み中... · コア設定 · 不在 · コアの追加 · このホストにはすでにインストールされています。 · これらのコアはこのホストにまだインストールされていません: · より多くのコアが利用可能 · バックエンド · VPN-UIに内蔵 · すべてチェックしてください · このファイルは自動生成されます。誤った編集はコアを停止させ、そのコアのクライアントはすべて接続できなくなります。 · ファイル · この設定ではコアが起動しませんでした。 · このファイルはインバウンド設定からパネルが生成します。編集を保存するとこのファイルは固定されます。以降に追加したインバウンドやクライアントはこのファイルに現れず、クライアント一覧をこのファイルから読み込むコアでは接続できません。この状態は既定に戻すまで続きます。パネルは可能な範囲で検査し、コアが起動しない場合は元の内容に戻しますが、起動した上で誤動作する設定は検出できません。 · このコアに設定ファイルはありません。状態はカーネルの netlink にあるか、パネル本体の中で動作しています。 · このコアにはまだインバウンドがありません。先にインバウンドを追加してから、設定を編集してください。 · 上書きあり · 既定に戻す · 保存して適用 · この上書きを保存し、ファイルを書き直してコアを再起動しますか? · 高度な設定エディタ · セットアップコンソール · 難読化された WireGuard、DKMS を使用して構築 · オプションの IPsec を備えたルーター トンネル · ネイティブ クライアントの場合は IKEv2/IPsec · ネイティブ クライアントの L2TP/IPsec ダイヤルイン · テレグラム MTProto プロキシ · AnyConnect 互換の TLS VPN · .ovpn プロファイルを使用した TCP/UDP 上の OpenVPN · 古いクライアント用のレガシー PPTP · 組み込み認証サービス · パネルに組み込まれた SSH ゲートウェイ · SSTP より HTTPS · カーネル WireGuard · Xray トラフィック ルーティング エンジン · 無効 · 構成の編集 · 有効 · %d の受信でまだ使用されています。まずそれらを削除してください。 · ステップログを非表示にする · インバウンド · セットアップの初期化 · インストール済み · IP 転送 · iproute2 · カーネルモジュール · OSカーネル · ログ · nftables · 利用可能なログはまだありません。 · このホストにさらにコアをインストールします。すでにインストールされているものはそのまま実行され続けます。 · ここには何も表示されません。 · インストールが選択されました · このサーバーで実行する VPN コアを選択してください。選択したものだけがインストールされ、後でいつでもコアを追加または削除できます。 Xray、RADIUS、および SSH はパネルに組み込まれており、いつでも使用できます。 · インストールするコアを選択してください · アンインストールが選択されました · このホストからコアを削除します。保持するコアと共有される要件 (たとえば、IPsec は L2TP と IKEv2 によって共有されます) はそのまま残ります。インバウンドのあるコアは、削除されるまで削除できません。 · コアをアンインストールします · 現在 · 必要なカーネル モジュールをロードし、IP 転送を有効にします。繰り返し実行しても安全です。 · セットアップを再実行します · 今すぐサーバーを再起動しますか?すべての接続は、再起動中に約 1 分間切断されます。 · 詳細情報 · Xray、OpenVPN、OpenConnect、SSTP、および RADIUS は影響を受けず、実行を続けます。 L2TP と PPTP は、再起動するまでオフラインのままです。 · 後で · 再起動後にロードされます · 今すぐ再起動してください · インストールされたパッケージ · セットアップを完了するには再起動が必要です · このカーネルには、L2TP および PPTP に必要な PPP/L2TP モジュールが同梱されていません。セットアップは、これを行うカーネルをインストールし、それをブート デフォルトとして設定しました。 Linux は新規ブートからのみ新しいモジュールをロードするため、完了するには 1 回の再起動が必要です。 · サーバーが再起動中です · パネルは約 1 分間アクセスできなくなりますが、その後自動的に戻ります。このページは自動的に再接続されます。 · 更新 · 再起動 · セットアップの実行 · セットアップが完了しました · セットアップはエラーで終了しました。失敗した手順を確認する · VPN コアを実行する前に、ホストは 1 回限りのセットアップが必要です。どの Linux ディストリビューションでも安全に実行でき、いつでも繰り返すことができます。 · VPN バックエンドがまだセットアップされていません · VPN バックエンドをセットアップしています… · ホスト要件を共有します · ステップログを表示 · エラー · アイドル状態 (受信なし) · 未インストール · 実行中 · 停止しました · バンドルされたデーモンの抽出 · IP 転送を有効にする · IPsec (charon) のセットアップ · カーネル モジュールをロードします · 停止 · すべてのバックエンド コアのステータスと制御 · システム / プロビジョニング · すべてのチェックを外します · アンインストールコンソール · コアのアンインストール · コアが削除されました · 受信は、削除しているコアによって提供されます。それらをどうするかを選択してください: · インバウンドも削除します · インバウンドとそのクライアントはコアとともに削除されます。 · インバウンドを保持します · これらはリストに残りますが、コアが再度インストールされるまで動作を停止します。 · これらのコアにはまだインバウンドがあります · 保持します。まだ所有しているコアが必要としているためです。 · コアを削除しています... · バージョン · ロックされました · ライブログ · このパネルには、固定され、パッチが適用された Xray コアがバイナリにバンドルされて出荷されます。コアバージョンの変更または更新は許可されていません。 · すべてのコアを再起動します

</details>

<a id="panel-template-18"></a>
<details>
<summary>form/client.html</summary>

[web/html/form/client.html](web/html/form/client.html)

コメント · ホスト · 初回使用後に開始 · 期間 · 自動更新 · 期限が切れた後に自動更新。（0 = 無効）（単位：日） · 秘密 · 外部プロキシ · IP制限 · 設定値を超えるとインバウンドトラフィックが無効になります。（0 = 無効） · IPログ · IP履歴ログ（無効なインバウンドトラフィックを有効にするには、ログをクリアしてください） · ログをクリア · メールアドレス · メールアドレスは一意でなければなりません · 有効化 · 有効期限 · 空白にすると期限なし · = 無制限（単位：GB） · ポート · トラフィックリセット · サブスクリプションURLを見つけるには、“詳細情報”に移動してください。また、複数のクライアントに同じ名前を使用することができます。 · TelegramチャットIDを提供してください。（ボットで'/id'コマンドを使用）または（@userinfobot） · 総トラフィック · 認証パスワード · 空白 = 動的アドレス · クリックしてIPを取得 · このアカウントのエクスポートされたリンクでリレーまたは CDN アドレスを使用します。これにより、サーバー リスナーではなくリンクが変更されます。サーバーアドレスを使用するには、無効のままにしておきます。 · ラベル (オプション)、例:支店 · MTProto プロキシ · ユーザー名を変更すると、認証資格情報も変更されます。 · Telegram チャットID · このユーザー名を変更した後、すべてのデバイスの構成を更新します。 · 顧客ルーターのパブリック IPv4 アドレス。共有トンネルの動的アドレスの場合は空白のままにします。 · オプションの NaiveProxy 認証ユーザー名。アカウントのメールアドレスを使用する場合は空白のままにします。ユーザー名は、この受信内で一意である必要があります。 · 1GBあたりの日数 · このリセラーが作成できる最小のアカウント容量です。 · 日付を選択 · 期限切れ · サブスクリプション · パスワード · 備考 · リセット · セキュリティ · 利用状況 · ユーザー名

</details>

<a id="panel-template-19"></a>
<details>
<summary>form/inbound.html</summary>

[web/html/form/inbound.html](web/html/form/inbound.html)

有効化 · 監視 · 受け入れる · アクセス制限 · アカウント · これがリッスンしているホストまたはポートとは異なるホストまたはポートをクライアントにアドバタイズします。 · 無効 · 外部プロキシ · 1 つのアカウントが保持できるデバイスまたはアドレスの数と、その上限に達した場合に何が起こるか。 · バイトの移動方法、それに伴うソケット オプションと最終マスク。 · アイデンティティ · IKE ポート (UDP)、標準 500。カスタム クライアントは別のポートを使用できます。各インバウンドは独自のものを使用できます。 · IP制限 · IP 制限戦略 · リッスンします · この受信のアカウントごとの最大同時クライアント IP 数。 0 = 制限なし。クライアント独自の IP 制限は、このデフォルトをオーバーライドします。 1 つの NAT の背後にあるデバイスは 1 つの IP を共有し、1 つとしてカウントされるため、これによりデバイスではなくアドレスが制限されます。 · ほとんどのクライアントはポート 1701 を使用します · ほとんどのクライアントはポート 1723 を使用します · 移動しました · NAT-T ポート · NAT トラバーサル ポート (UDP)、標準 4500。クライアントとサーバーの間で NAT が検出されると使用されます。 · ネットワーク · 新規受信 · まだ作成されていません。これはあなたが入力しているものです。 · ポート · プロトコル · に固有のオプション · クォータと請求 · 拒否 · セキュリティ · 個別のポート · 設定 · スニッフィング · SSTP は TLS を介して PPP をトンネルします。クライアントは、TLS を介してこの TCP ポートに接続します。ほとんどのクライアントはポート 443 (HTTPS ポート) を使用します。 · 受信行に保存され、すべてのプロトコルで同じです。 · TCP と UDP は異なるトランスポートであるため、両方とも同じポート番号をバインドできます。オフ (デフォルト): 1 つのポートを共有します。オン: TCP に独自のポートを与えます。 · この受信は、アドレスとリゾルバーによってクライアントに渡されます。 · このプロトコルが認証に使用する証明書とシークレット。 · TLS、REALITY、およびこの受信が提示する証明書。 · トランスポート設定 · この AmneziaWG インターフェイスがリッスンする UDP ポート。 51821 が規則ですが、各 awg インバウンドは独自のインターフェイスであり、独自のポートが必要であるため、追加のインバウンドは異なる必要があります。 · この WireGuard インターフェイスがリッスンする UDP ポート。 51820 が規則ですが、各 wg-c インバウンドは独自のインターフェイスであり、独自のポートが必要であるため、追加のインバウンドは異なる必要があります。 · ルーティングするためにコアが接続から読み取るもの。 · この受信の名前と受信場所。 · アカウントがすでに IP 制限に達しており、新しいクライアント IP が接続している場合: 新しい IP を拒否するか、受け入れてそのアカウントの最も古い IP (すべての接続) を切断します。この受信のすべてのアカウントに適用されます。 · 有効期限 · 最後のリセット · 空白にすると期限なし · = 無制限（単位：GB） · 空白にするとすべてのIPを監視 · 毎日 · 毎時 · 毎月 · なし · 毎週 · 指定された間隔でトラフィックカウンタを自動的にリセット · トラフィックリセット · 適用開始 · このインバウンドの各アカウントを一定の速度に制限します。制限はアカウントごとです。各クライアントがこの速度をそれぞれ利用でき、共有の上限ではありません。 · ダウンロード · アカウントごとのダウンロード速度 (単位: KB/s)。0 = 無制限。 · = 最初から制限。(単位: GB) · ダウンロードとアップロードの速度を個別に設定します。オフの場合、1 つの速度が各方向をそれぞれ制限します (合計ではありません)。 · 方向ごとに設定 · 速度制限 · アップロード · アカウントごとのアップロード速度 (単位: KB/s)。0 = 無制限。 · 速度 · アカウントごとの速度 (単位: KB/s)。ダウンロードとアップロードをそれぞれこの速度で制限します。0 = 無制限。 · 総トラフィック · クライアントがしきい値を超えた後のトラフィックを高い倍率で計上します。しきい値以下のトラフィックは通常どおり計上されます。 · = すべてのトラフィックに適用。(単位: GB) · トラフィック倍率 · 倍率 · しきい値を超えたトラフィックをクライアントの割り当てから何倍で差し引くか。例えば 2 の場合、10 MB の使用量が 20 MB として計上されます。 · TCP ポート · UDPポート · このサーバー · サーバー / 場所 · 日付を選択 · 備考

</details>

<a id="panel-template-20"></a>
<details>
<summary>form/inbound_legacy.html</summary>

[web/html/form/inbound_legacy.html](web/html/form/inbound_legacy.html)

有効化 · 監視 · 受け入れる · 無効 · IKE ポート (UDP)、標準 500。カスタム クライアントは別のポートを使用できます。各インバウンドは独自のものを使用できます。 · IP制限 · IP 制限戦略 · この受信のアカウントごとの最大同時クライアント IP 数。 0 = 制限なし。クライアント独自の IP 制限は、このデフォルトをオーバーライドします。 1 つの NAT の背後にあるデバイスは 1 つの IP を共有し、1 つとしてカウントされるため、これによりデバイスではなくアドレスが制限されます。 · ほとんどのクライアントはポート 1701 を使用します · ほとんどのクライアントはポート 1723 を使用します · NAT-T ポート · NAT トラバーサル ポート (UDP)、標準 4500。クライアントとサーバーの間で NAT が検出されると使用されます。 · ポート · 拒否 · 個別のポート · SSTP は TLS を介して PPP をトンネルします。クライアントは、TLS を介してこの TCP ポートに接続します。ほとんどのクライアントはポート 443 (HTTPS ポート) を使用します。 · TCP と UDP は異なるトランスポートであるため、両方とも同じポート番号をバインドできます。オフ (デフォルト): 1 つのポートを共有します。オン: TCP に独自のポートを与えます。 · この AmneziaWG インターフェイスがリッスンする UDP ポート。 51821 が規則ですが、各 awg インバウンドは独自のインターフェイスであり、独自のポートが必要であるため、追加のインバウンドは異なる必要があります。 · この WireGuard インターフェイスがリッスンする UDP ポート。 51820 が規則ですが、各 wg-c インバウンドは独自のインターフェイスであり、独自のポートが必要であるため、追加のインバウンドは異なる必要があります。 · アカウントがすでに IP 制限に達しており、新しいクライアント IP が接続している場合: 新しい IP を拒否するか、受け入れてそのアカウントの最も古い IP (すべての接続) を切断します。この受信のすべてのアカウントに適用されます。 · 有効期限 · 最後のリセット · 空白にすると期限なし · = 無制限（単位：GB） · 空白にするとすべてのIPを監視 · 毎日 · 毎時 · 毎月 · なし · 毎週 · 指定された間隔でトラフィックカウンタを自動的にリセット · トラフィックリセット · 適用開始 · このインバウンドの各アカウントを一定の速度に制限します。制限はアカウントごとです。各クライアントがこの速度をそれぞれ利用でき、共有の上限ではありません。 · ダウンロード · アカウントごとのダウンロード速度 (単位: KB/s)。0 = 無制限。 · = 最初から制限。(単位: GB) · ダウンロードとアップロードの速度を個別に設定します。オフの場合、1 つの速度が各方向をそれぞれ制限します (合計ではありません)。 · 方向ごとに設定 · 速度制限 · アップロード · アカウントごとのアップロード速度 (単位: KB/s)。0 = 無制限。 · 速度 · アカウントごとの速度 (単位: KB/s)。ダウンロードとアップロードをそれぞれこの速度で制限します。0 = 無制限。 · 総トラフィック · クライアントがしきい値を超えた後のトラフィックを高い倍率で計上します。しきい値以下のトラフィックは通常どおり計上されます。 · = すべてのトラフィックに適用。(単位: GB) · トラフィック倍率 · 倍率 · しきい値を超えたトラフィックをクライアントの割り当てから何倍で差し引くか。例えば 2 の場合、10 MB の使用量が 20 MB として計上されます。 · TCP ポート · UDPポート · このサーバー · サーバー / 場所 · 日付を選択 · プロトコル · 備考

</details>

<a id="panel-template-21"></a>
<details>
<summary>form/outbound.html</summary>

[web/html/form/outbound.html](web/html/form/outbound.html)

偽装 · クライアント · 暗号化 · ホスト · なし · メールアドレス · UUID · バージョン · フロー · ハートビート · インターフェース名 · ランダム · TCP キープアライブ アイドル (秒) · TCP キープアライブ間隔 (秒) · TCP 未確認データのタイムアウト (ミリ秒) · 種類 · アドレス · 間隔 · ネットワーク · ポート · 公開鍵 · gRPC ヘッダーなし · 最大同時実行数 · 最大接続数 · アクション · アドレスポート戦略 · TUIC には空ではない ALPN が必要です。 h3を使用します。 · 適用先 · 配列 · 認証パスワード · 権威 · BBR (自動) · バイナリデータ · Brutal ダウンロード速度 · Brutal アップロード速度 · カンマ区切りのドメイン ルール。例:ドメイン:example.com、フル:example.com · 同時実行性 · 渋滞 · カスタムテーブル · CWND乗数 · デバッグ · 遅延 · 遅延 (ミリ秒) · ダイヤラプロキシ · パス MTU Dis を無効にする · ダウンリンク (MB/s) · ダウンロード速度 · ECH 構成リスト · SHA256 フィンガープリント (base64) を入力します。 · Brutal を強制 · フラグメント · ヘッダーのカスタム · ヘッダー DNS · ヘッダー DTLS 1.2 · ヘッダー SRTP · ヘッダー uTP · ヘッダー WeChat ビデオ · ヘッダー WireGuard · 心拍周期 · ホップ間隔 (秒) · ホップポート · アイドル セッションのタイムアウト (秒単位)。 30 の場合は空白のままにします。値は 5 を超える必要があります。セッション ライブラリは、より小さい値を 30 に置き換えます。 · 再利用の準備をしておくアイドル セッションの最小数。それぞれがメモリと接続を消費します。デフォルトでは空白のままにします。 · アイドル状態のセッションをチェックする間隔 (秒単位)。 30 は空白のままにします。値は 5 を超える必要があります。このクライアント設定はサーバーと一致する必要はありません。 · アイドルチェック · アイドルタイムアウト · 接続ウィンドウの初期化 · 初期接続受信 · 初期ストリーム受信 · ストリームの初期化ウィンドウ · ブロックされた IP · キープアライブ · キープアライブ期間 · キープアライブ期間 (秒) · キープアライブ間隔 (秒単位)。コアのデフォルト値 10 の場合は空白のままにします。 · 長さ · マックスコンウィンドウ · 最大接続受信数 · 各ポストの最大バイト数 · 最大アイドルタイムアウト(秒) · 最大受信ストリーム数 · 最大リクエスト時間 · 再利用可能な最大秒数 · 最大再利用回数 · 最大送信ウィンドウ · 最大分割 · 最大ストリーム受信数 · 最大ストリームウィンドウ · 最小アイドル状態 · 最小アップロード間隔 (ミリ秒) · mKCP オリジナル · mldsa65 検証 · モード · マルチモード · ALPN はサーバーと一致する必要があります。サーバーが別の構成になっていない限り、h3 を使用してください。不一致があると、TLS ハンドシェイクが失敗します。 · ネイティブ モードでは、UDP に QUIC データグラムを使用します。 quic モードは、信頼性の高い QUIC ストリームを介して UDP を伝送します。パケット損失により、後のパケットが遅延する可能性があります。 · カーネル タンなし · 再利用禁止 · 騒音 · 難読化パスワード · オプションの別の NaiveProxy ユーザー名。アカウントの電子メールを HTTP 基本ユーザー名として使用する場合は、空白のままにします。 · アイドル状態のセッションを再利用するのではなく、接続ごとに新しいセッションを開きます。これによりハンドシェイクが追加され、サーバーまたはネットワーク デバイスがセッションの再利用を正しく処理しない場合に役立ちます。 · パケット · パディング最大値 · パディングの最小値 · ピア · 浸透する · SSH サーバーのホスト キーを SHA256 または従来の MD5 フィンガープリントで固定します。最初に観察されたキーを信頼するには、空白のままにしておきます。このキーは、後で固定するために記録されます。ピン留めされたキーが一致しないと、接続が拒否されます。 · 固定ピア証明書 Sha256 · QUIC輻輳制御アルゴリズム。サーバーはそれをサポートする必要があります。選択されたアルゴリズムは方向によって異なる場合があります。 · QUIC パラメータ · ランド範囲 · リダイレクト · 予約済み · リゾルバー · 応答タイプ · ルートマーク · ルール · TLS ハンドシェイクを使用して最初のリクエストを送信すると、往復が 1 回節約されます。この最初のリクエストは再実行可能です。サーバーがサポートしている場合にのみ有効にします。 · サーバー名の表示 · サーバー · 短い ID · 単一の qtype (例: 28) または list/range (例: 1、3、23-24) · 文字列 · TCP マスク · サーバー上のアカウント電子メール。トラフィック アカウンティングに使用されます。これは、デフォルトの HTTP Basic ユーザー名でもあります。 · UDP ホップ · UDP 最大ホップ間隔 (秒) · UDP ホップ間隔の最小値 (秒) · UDP ホップポート · UDP マスク · UDP より TCP · UDP リレー · アップリンク (MB/s) · アップロード速度 · 0 (BBR モード)、例: 100 mbps · 0 = デフォルト · ピア証明書を名前で検証する · Vision プリコネクト · Vision シード · クライアント HTTP トランスポート: TCP は TLS 上の HTTP/2 を使用します。 UDP は QUIC 経由で HTTP/3 を使用するため、動作する UDP が必要です。サーバーは、選択したトランスポートをサポートする必要があります。これにより、トランスポートと ALPN 設定も更新されます。 · 労働者 · X-パディングバイト · XHTTP オブジェクト · xudp 同時実行性 · 保存したものを保管しておく · マルチプレクサ · サービス名 · 戦略 · ドメイン · ダイヤラ プロキシが設定されている間は無視されます。ダイヤラ プロキシが優先され、インターフェイスはバインドされません。 · リンク · 送信経路 · SSH サーバーアドレス · セキュリティ設定 · 秘密鍵 · ホスト キー ピン · キーのパスフレーズ · パスワード · SSH ポート · ステータス · ユーザー名 · タグ · 一意のタグ · タイプ · 保存されたシークレットを削除します · ファイルからインポート · ファイルを選択してください · トンネル タイプを変更すると、このトンネルが置き換えられます。保存されたフィールドは以前のプロトコルに属しているため、キーとパスワードを含むすべてのフィールドを再度入力する必要があります。 · オープンコア設定 · このアウトバウンドはすでにトンネルのデバイスに固定されているため、特定の送信元アドレスが必要でない限り、これを空のままにしておきます。これは、トンネル自体が保持するアドレスでなければなりません。ホスト名を含め、それ以外は無視され、トンネルはそのまま使用されます。 · トンネルのステータス · カンマ区切りの項目 · 許可されたIP · ドメイン戦略 · エンドポイント · 共有キー · シークレットキー · パス · プロトコル · リセット · セキュリティ · 伝送

</details>

<a id="panel-template-22"></a>
<details>
<summary>form/protocol/anytls.html</summary>

[web/html/form/protocol/anytls.html](web/html/form/protocol/anytls.html)

クライアント数 · セッションの最初の数レコードの TLS レコード サイズのカモフラージュ。検閲官が何も復号化せずに測定できる部分です。各行は 1 つのルールです。「stop=N」は N 番目のレコードの後のパディングを終了し、「N=min-max」はレコード N がパディングされるサイズ範囲を示します (カンマは 1 つのレコードを複数に分割します)。サーバーのスキームは権限のあるスキームであるため、別のスキームで接続しているクライアントにはハンドシェイク中にこのスキームが渡されます。理由がない限り、空のままにしておきます。組み込みのデフォルトは他の人が使用するスキームであり、固有のスキーム自体がフィンガープリントです。 · 1 行に 1 つのルール。空は「パディングなし」ではありません。これは、組み込みのデフォルト スキームを意味し、ほとんどのデプロイメントではそのままにしておく必要があります。 · パディング スキーム · パスワード · クライアント · メールアドレス · AnyTLS には TLS 暗号化が必要です。 A プレーンテキスト リスナーは、信頼された TLS ターミネータの背後でのみ適切です。インターネットに直接公開すると、暗号化と偽装が解除されます。 · Clash と mihomo は、このサポートされていない AnyTLS の組み合わせをエクスポートしません。これらのクライアントには、TCP を TLS とともに使用します。互換性のあるクライアントでは、未加工のサブスクリプションを引き続き利用できます。 · この受信では TLS が実行されていません

</details>

<a id="panel-template-23"></a>
<details>
<summary>form/protocol/awg.html</summary>

[web/html/form/protocol/awg.html](web/html/form/protocol/awg.html)

ホスト · 受け入れる · 接続されたクライアントの相互接続を許可します · 他の受信のクライアントにも到達します (両方の受信でこれを有効にする必要があります) · このサーバーのアドレスの代わりに、生成されたクライアント構成と QR に代替エンドポイント (リレー/CDN ホスト:ポート) が書き込まれます。クライアントは最初に機能する番号にダイヤルします。パネルホストを使用する場合はオフのままにします。 · 保存時に自動的に割り当てられます · 自動管理される連続ブロック。クライアントが追加されると自動的に拡張されます。 · クライアント間 · クロスインバウンド · DPI 難読化パラメータ。これらはクライアント上で一致する必要があり、生成された構成と QR によって自動的に埋め込まれるため、ほとんど変更する必要はありません。マジック ヘッダー (H1 ～ H4) はサーバーによって作成されます。 · 外部プロキシ · IP 範囲 · 事前共有キー · 拒否 · サーバー公開キー · ユーザー制限 · ユーザー制限戦略 · アカウントがすでにデバイス制限に達しており、別のデバイスが接続している場合: 新しいデバイスを拒否するか、受け入れてそのアカウントの最も古いデバイスを切断します。 · ポート · オプションの追加の対称保護。サーバーはアカウントごとに事前共有キーを生成します。手動キーは必要ありません。 · アカウントごとのデバイス スロット。各スロットは独自のキー、設定、およびトンネル IP を取得します。各デバイスで個別の構成を使用します。 1 つの構成を再利用すると、1 つのスロットが共有されます。 · AmneziaWG ハンドシェイクの前に送信されたジャンク パケットの数。 · 最初のハンドシェイク パケットの先頭に付加されるジャンク データ。 · ハンドシェイク応答の前に付加されるジャンク データ。 · サーバーが生成した Cookie パケットのヘッダー。 · 初期ハンドシェイク用にサーバーが生成したヘッダー。 · サーバーが生成したハンドシェイク応答のヘッダー。 · サーバーが生成するトランスポート パケットのヘッダー。 · 最大ジャンク パケット サイズ (バイト単位)。 · ジャンク パケットの最小サイズ (バイト単位)。 · サーバー公開キーは、受信メッセージが保存されるときに自動的に生成されます。 · 備考

</details>

<a id="panel-template-24"></a>
<details>
<summary>form/protocol/dokodemo.html</summary>

[web/html/form/protocol/dokodemo.html](web/html/form/protocol/dokodemo.html)

宛先ポート · ネットワーク · ポート · ポートマッピング · 宛先アドレス · リダイレクトをフォローする

</details>

<a id="panel-template-25"></a>
<details>
<summary>form/protocol/gre.html</summary>

[web/html/form/protocol/gre.html](web/html/form/protocol/gre.html)

0 = カーネルのデフォルト · 接続されたクライアントの相互接続を許可します · 暗号化されていないものを許可 · プロトコル 47 を通過できない NAT の背後にあるピア用に、UDP (FOU) でラップされた GRE も受け入れます。 LINUX および OPENWRT のみ: MikroTik、Cisco、および Keenetic は FOU を実装していないため、これは IPsec スイッチにバンドルされているのではなく、別個にされています。これを使用しないピアには影響はありません。アカウントにピアのパブリック IP を入力する必要があります。UDP でラップされたトラフィックはサーバーがアドレスの変化を学習できるものを何も伝送しないため、空白のままにしたピア (動的) は常にプレーン GRE 経由で提供されます。 · 他の受信のクライアントにも到達します (両方の受信でこれを有効にする必要があります) · 保存時に自動的に割り当てられます · 自動管理される連続ブロック。クライアントが追加されると自動的に拡張されます。 · クライアント間 · クロスインバウンド · FOU ポート · IP 範囲 · IPsec PSK · IPsec なしで到着するトンネルを受け入れ続けます。暗号化を要求するには、これをオフにします。その後、裸のプロトコル 47 パケットがドロップされるため、プレーン GRE 用に設定されたルータは動作を停止します。既存の顧客を移行する間はオンのままにしてください。 · カーネルに選択させるには 0 のままにします。これはほとんどの場合正しいです。正しい値はモードごとに異なり (プレーン GRE の場合は 1476、FOU または IPsec ではそれ以下)、カーネルはどちらが適用されるかをすでに知っています。 GRE は MTU をネゴシエートしないため、上書きする場合はルーターにも設定します。 · カプセル化されたパケットの外側 TTL。 · ピアルーター · UDP カプセル化 · FOU リスナーがバインドする UDP ポート。ピアの encap-dport と一致する必要があります。 · ユーザー制限 · パネルの共有 strongSwan デーモンで、トンネルを IPsec (ESP トランスポート モード) でラップします。ルーター上では、これは IPsec ピアと、トンネル = no のプロトコル GRE のポリシーです。 · アカウントごとに許可されるピアルーター。それぞれが 1 つのトンネル アドレスを使用します。クライアント アカウントで各ピアのパブリック IP を構成します。ゼロは 16 スロットを予約します。最大64。 · ルーター認証用の事前共有キー。キーは自動的に生成されます。別のキーが必要な場合は交換してください。 · FOU (UDP カプセル化) · IPsec 事前共有キー · IPsec

</details>

<a id="panel-template-26"></a>
<details>
<summary>form/protocol/http.html</summary>

[web/html/form/protocol/http.html](web/html/form/protocol/http.html)

透明を許可する · パスワード · ユーザー名

</details>

<a id="panel-template-27"></a>
<details>
<summary>form/protocol/hysteria.html</summary>

[web/html/form/protocol/hysteria.html](web/html/form/protocol/hysteria.html)

クライアント数 · 認証 · クライアント · メールアドレス · バージョン

</details>

<a id="panel-template-28"></a>
<details>
<summary>form/protocol/ikev2.html</summary>

[web/html/form/protocol/ikev2.html](web/html/form/protocol/ikev2.html)

ホスト · なし · 受け入れる · パネル ホストの代わりに、エクスポートされた資格情報とアカウント情報で代替サーバー アドレス (リレー/ポート転送ホスト) をアドバタイズします。エンドポイントごとに 1 つのエントリを追加します。 · 接続されたクライアントの相互接続を許可します · 他の受信のクライアントにも到達します (両方の受信でこれを有効にする必要があります) · 保存時に自動的に割り当てられます · 認証モード · 自動管理される連続ブロック (10.6.x)。クライアントが追加されると自動的に拡張されます。 · 証明書ソース · クライアント間 · コンテンツ · クロスインバウンド · EAP-MSCHAPv2 (ユーザー名/パスワード) · 外部プロキシ · 生成 · 自己署名証明書の生成 · クライアントの認証方法。 EAP-MSCHAPv2 は、各アカウントのユーザー名/パスワードを使用します。 PSK は全員に 1 つの共有秘密を使用します。 EAP-TLS では、デバイスごとにクライアント証明書が必要です。 · IP 範囲 · 相互証明書 (EAP-TLS) · パス · PSK (共有秘密) · 拒否 · TLS 証明書 · ユーザー制限 · ユーザー制限戦略 · アカウントがすでにデバイス制限に達しており、別のデバイスが接続している場合: 新しいデバイスを拒否するか、受け入れてそのアカウントの最も古いデバイスを切断します。 · ポート · 証明書 · サーバーの自動検出 IP · 証明書のパス · キーパス · サーバーアドレス (SAN) · サーバー証明書 · サーバーキー · すべてのクライアントの共有秘密 · アカウントごとの同時デバイスの最大数。それぞれに独自のトンネル IP が割り当てられます。デフォルトは 10、最大は 64。ゼロはアカウントごとに 16 個の IP アドレスを予約しますが、無制限を意味するわけではありません。 · パネルの TLS 証明書パスを使用します。 · すべてのデバイスは同じ事前共有キーを使用します。この受信には、ルーティング、トラフィック クォータ、およびデバイス制限を所有する 1 つのアカウントがあります。そのアカウントを通常どおり編集します。デバイスは個別のユーザー名やパスワードを入力しません。 · PSK はデバイスごとに 1 つの共有キーを使用します · 期限切れ · 自己署名 · 事前共有キー · 備考

</details>

<a id="panel-template-29"></a>
<details>
<summary>form/protocol/l2tp.html</summary>

[web/html/form/protocol/l2tp.html](web/html/form/protocol/l2tp.html)

ホスト · 受け入れる · パネル ホストの代わりに、エクスポートされた資格情報とアカウント情報で代替サーバー アドレス (リレー/ポート転送ホスト) をアドバタイズします。エンドポイントごとに 1 つのエントリを追加します。 · クライアントが IPsec 暗号化なしで接続できるようにします (ポート 1701 の生の L2TP) · 接続されたクライアントの相互接続を許可します · Raw を許可します (PSK なし) · 他の受信のクライアントにも到達します (両方の受信でこれを有効にする必要があります) · クライアント間 · クロスインバウンド · 外部プロキシ · IP 範囲 · IPsec PSK · 拒否 · ユーザー制限 · ユーザー制限戦略 · アカウントがすでにデバイス制限に達しており、別のデバイスが接続している場合: 新しいデバイスを拒否するか、受け入れてそのアカウントの最も古いデバイスを切断します。 · ポート · 範囲を自動的に割り当てるには、空白のままにします。現在の範囲がいっぱいになると、新しい範囲が追加されます。 · アカウントごとの同時デバイスの最大数。それぞれに独自のトンネル IP が割り当てられます。デフォルトは 10、最大は 64。ゼロはアカウントごとに 16 個の IP アドレスを予約しますが、無制限を意味するわけではありません。 · IPsec · 事前共有キー · 備考

</details>

<a id="panel-template-30"></a>
<details>
<summary>form/protocol/mtproto.html</summary>

[web/html/form/protocol/mtproto.html](web/html/form/protocol/mtproto.html)

ホスト · このサーバーのアドレスの代わりに、すべてのアカウントの tg:// リンクに代替エンドポイント (リレー/CDN ホスト:ポート) が書き込まれます。独自の外部プロキシ セットを持つアカウントは、これの代わりにそれを使用します。パネルホストを使用する場合はオフのままにします。 · 外部プロキシ · ポート · 広告タグは通信が Telegram の中間プロキシ中継を経由した場合にのみ計上され、その経路はプロキシプロセス自体の性質です。タグが設定されている間、このインバウンドのすべてのアカウントはこのサーバーから直接外に出るため、送信ルーティングのルールはどれにも適用されません。Telegram は中間プロキシのセッション鍵をこのサーバーの送信元 IP とポートから導出するので、その通信を Xray 経由にするとポートが変わりハンドシェイクが壊れます。このインバウンドを Xray 経由でルーティングするには広告タグを消してください。 · 広告タグはこのインバウンドの Xray ルーティングを無効にします · クラシックモード · 最初の難読化トランスポート（シークレットに接頭辞なし）。対応環境は広い一方で、DPI に最も見破られやすい方式です。オフにすると、プロキシは素のシークレットを拒否します。 · セキュアモード (dd) · ランダムパディングモード（シークレットの dd 接頭辞）。パケット長のパターンを DPI から隠します。 · FakeTLS モード (ee) · FakeTLS（シークレットの ee 接頭辞）: 通信が下のドメインへの通常の HTTPS セッションのように見えます。最も検閲に強いモードです。 · FakeTLS ドメイン · FakeTLS リンクが偽装するドメインで、このインバウンドのすべての ee シークレットに符号化されます。実在してアクセスでき、不自然でなく、それ自体がブロックされていない HTTPS サイトを選んでください。変更すると、配布済みの ee リンクは無効になります。 · ユーザー制限 · アカウントごとの同時クライアント IP 数の上限で、プロキシ自身が適用します（超過した接続は拒否されます）。既定値は 10 です。0 は無制限ではなく 16 になります。NAT の内側で 1 つの IP を共有する端末は 1 つとして数えます。 · 備考

</details>

<a id="panel-template-31"></a>
<details>
<summary>form/protocol/naive.html</summary>

[web/html/form/protocol/naive.html](web/html/form/protocol/naive.html)

クライアント数 · 404 が見つかりません · このサーバー上のディレクトリ。静的サイトとして機能します。これには、index.html が必要です。そうでない場合、ルート パスはディレクトリ リストを返しますが、実際の Web サイトはこれを行いません。ディレクトリ内のすべての内容は公的に読み取り可能であるため、公開しないものにはディレクトリを指定しないでください。 · ディレクトリ · 固定文字列 · マスカレード · ネットワーク · パスワード · 応答本文 · すべてのパスがそのまま返されるため、サイト全体が 1 ページになります。簡単なプレースホルダとしては優れていますが、カモフラージュとしては弱いです。すべての URL に同一のバイトで応答するホストは、簡単に見分けられます。 · リバース プロキシ · 静的ファイル · TCP、UDP (両方) · 中継するサイト。このサーバーのホスト名として妥当で、読み込みが速く、ユーザーがいる場所でそれ自体がブロックされないものを選択してください。検閲者を含むすべての未認証リクエストはライブでフェッチされます。リクエストはこのサーバーから行われるため、そのアドレスが上流サイトに表示されます。 · 種類 · アップストリーム URL · ユーザー名 · 認証されていない訪問者が取得するもの。 404 は、単純な Not Found を返します。静的ファイルは、このサーバーのディスクからディレクトリを提供します。リバース プロキシは実際のサイトを取得して中継します。これは最も説得力のあるオプションであり、参照するサイトがある場合に選択するオプションです。固定文字列は、パスごとに 1 つの缶詰ボディを返します。 · リスナーが話す HTTP バージョン。 TCP は、TLS ではなく HTTP/2 を提供します。これは、単純なクライアントがデフォルトで使用するものであり、どこにでも溶け込むものです。 UDP は、QUIC よりも HTTP/3 を提供します。損失の多いパスでは高速ですが、一部のネットワークは UDP/443 を完全にスロットルまたはブロックします。両方を提供すると、クライアントは独自に選択してフォールバックできるようになります。 · クライアント · メールアドレス · NaiveProxy は、HTTP 基本認証を使用します。 Base64 エンコードは暗号化ではありません。 A プレーンテキスト リスナーは、信頼できる TLS ターミネータの背後にのみ属します。インターネットに公開すると、アカウントのパスワードが明らかになります。 · TLS を使用しない場合、すべてのアカウントのパスワードは平文で送信されます。

</details>

<a id="panel-template-32"></a>
<details>
<summary>form/protocol/openconnect.html</summary>

[web/html/form/protocol/openconnect.html](web/html/form/protocol/openconnect.html)

ホスト · なし · 受け入れる · パネル ホストの代わりに、エクスポートされた資格情報とアカウント情報で代替サーバー アドレス (リレー/ポート転送ホスト) をアドバタイズします。エンドポイントごとに 1 つのエントリを追加します。 · 接続されたクライアントの相互接続を許可します · 他の受信のクライアントにも到達します (両方の受信でこれを有効にする必要があります) · 保存時に自動的に割り当てられます · 自動管理される連続ブロック (10.4.x)。クライアントが追加されると自動的に拡張されます。 · 証明書ソース · クライアント間 · コンテンツ · クロスインバウンド · 外部プロキシ · 自己署名証明書の生成 · IP 範囲 · パス · 拒否 · TLS 証明書 · ユーザー制限 · ユーザー制限戦略 · アカウントがすでにデバイス制限に達しており、別のデバイスが接続している場合: 新しいデバイスを拒否するか、受け入れてそのアカウントの最も古いデバイスを切断します。 · ポート · 証明書 · 証明書のパス · キーパス · サーバー証明書 · サーバーキー · アカウントごとの同時デバイスの最大数。それぞれに独自のトンネル IP が割り当てられます。デフォルトは 10、最大は 64。ゼロはアカウントごとに 16 個の IP アドレスを予約しますが、無制限を意味するわけではありません。 · パネルの TLS 証明書パスを使用します。 · 期限切れ · 自己署名 · 備考

</details>

<a id="panel-template-33"></a>
<details>
<summary>form/protocol/openvpn.html</summary>

[web/html/form/protocol/openvpn.html](web/html/form/protocol/openvpn.html)

ホスト · 受け入れる · AEAD、モダン · すべてのデバイス · 接続されたクライアントの相互接続を許可します · 他の受信のクライアントにも到達します (両方の受信でこれを有効にする必要があります) · 保存時に自動的に割り当てられます · CBC、レガシー · 証明書ソース · 証明書 · クライアント構成 · クライアント間 · コンテンツ · コンテンツ: パネルに保存されている PEM を貼り付けるか生成します。ファイル パス: OpenVPN は、すでにサーバー上にある既存の証明書ファイルを指します。何も生成されず、書き込まれません。 · クロスインバウンド · カスタム · 外部プロキシ · ファイル パス · フレンドリ名 · 自己署名 CA の生成 · IP 範囲 · OpenVPN Connect にインポートされたプロファイルに表示される名前。`setenv FRIENDLY_NAME` として .ovpn に書き込まれます。省略するには空白のままにすると、アプリはファイル名に戻ります。 · 新しいデバイス · 古いデバイス · 拒否 · TCP 構成 (.ovpn) · UDP 構成 (.ovpn) · ユーザー制限 · ユーザー制限戦略 · アカウントがすでにデバイス制限に達しており、別のデバイスが接続している場合: 新しいデバイスを拒否するか、受け入れてそのアカウントの最も古いデバイスを切断します。 · TLS 制御チャネルを事前共有キーでラップし、プローブからハンドシェイクを隠します。オプション: オフにするとキーは必要ありません。ライブ インバウンドでこれを変更すると、すべてのクライアントがプロファイルを再インポートする必要があります。 · ポート · 自動生成 · CAから自動生成 · 自動的に管理されるアドレスブロック。 UDP は 10.2.x を使用し、TCP は対応する 10.3.x 範囲を使用します。クライアントが追加されると、ブロックは拡大します。 · CA 証明書ファイル · CA キー · モード · サーバー証明書 · サーバー証明書ファイル · サーバーキー · サーバーキーファイル · アカウントごとの同時デバイスの最大数。それぞれに独自のトンネル IP が割り当てられます。デフォルトは 10、最大は 64。ゼロはアカウントごとに 16 個の IP アドレスを予約しますが、無制限を意味するわけではありません。 · TLS-暗号鍵ファイル · CA 証明書 · tls-crypt キー · 備考

</details>

<a id="panel-template-34"></a>
<details>
<summary>form/protocol/pptp.html</summary>

[web/html/form/protocol/pptp.html](web/html/form/protocol/pptp.html)

ホスト · 受け入れる · パネル ホストの代わりに、エクスポートされた資格情報とアカウント情報で代替サーバー アドレス (リレー/ポート転送ホスト) をアドバタイズします。エンドポイントごとに 1 つのエントリを追加します。 · 接続されたクライアントの相互接続を許可します · 他の受信のクライアントにも到達します (両方の受信でこれを有効にする必要があります) · クライアント間 · クロスインバウンド · 外部プロキシ · IP 範囲 · 拒否 · ユーザー制限 · ユーザー制限戦略 · アカウントがすでにデバイス制限に達しており、別のデバイスが接続している場合: 新しいデバイスを拒否するか、受け入れてそのアカウントの最も古いデバイスを切断します。 · ポート · 範囲を自動的に割り当てるには、空白のままにします。現在の範囲がいっぱいになると、新しい範囲が追加されます。 · アカウントごとの同時デバイスの最大数。それぞれに独自のトンネル IP が割り当てられます。デフォルトは 10、最大は 64。ゼロはアカウントごとに 16 個の IP アドレスを予約しますが、無制限を意味するわけではありません。 · 備考

</details>

<a id="panel-template-35"></a>
<details>
<summary>form/protocol/shadowsocks.html</summary>

[web/html/form/protocol/shadowsocks.html](web/html/form/protocol/shadowsocks.html)

暗号化 · クライアント数 · パスワード · クライアント · メールアドレス · ネットワーク · リセット

</details>

<a id="panel-template-36"></a>
<details>
<summary>form/protocol/socks.html</summary>

[web/html/form/protocol/socks.html](web/html/form/protocol/socks.html)

有効化 · パスワード · ユーザー名

</details>

<a id="panel-template-37"></a>
<details>
<summary>form/protocol/ssh.html</summary>

[web/html/form/protocol/ssh.html](web/html/form/protocol/ssh.html)

ホスト · 受け入れる · このサーバーのアドレスの代わりに、生成されたクライアント構成に代替エンドポイント (リレー/CDN ホスト:ポート) が書き込まれます。パネルホストを使用する場合はオフのままにします。 · 外部プロキシ · IP制限 · IP 制限戦略 · 拒否 · アカウントがすでに IP 制限に達しており、新しいクライアント IP が接続している場合: 新しい IP を拒否するか、受け入れてそのアカウントの最も古い IP (すべてのセッション) を切断します。 · ポート · アカウントあたりの同時ソース IP の最大数: デフォルトは 10、最大は 64、ゼロは無制限。 1 つの NAT の背後にあるデバイスは 1 つの IP としてカウントされます。制限に達すると、新しい IP を拒否するか、最も古い IP を削除します。 · 備考

</details>

<a id="panel-template-38"></a>
<details>
<summary>form/protocol/sstp.html</summary>

[web/html/form/protocol/sstp.html](web/html/form/protocol/sstp.html)

ホスト · なし · 受け入れる · パネル ホストの代わりに、エクスポートされた資格情報とアカウント情報で代替サーバー アドレス (リレー/ポート転送ホスト) をアドバタイズします。エンドポイントごとに 1 つのエントリを追加します。 · 接続されたクライアントの相互接続を許可します · 他の受信のクライアントにも到達します (両方の受信でこれを有効にする必要があります) · 保存時に自動的に割り当てられます · 自動管理される連続ブロック (10.5.x)。クライアントが追加されると自動的に拡張されます。 · 証明書ソース · クライアント間 · コンテンツ · クロスインバウンド · 外部プロキシ · 自己署名証明書の生成 · IP 範囲 · パス · 拒否 · TLS 証明書 · ユーザー制限 · ユーザー制限戦略 · アカウントがすでにデバイス制限に達しており、別のデバイスが接続している場合: 新しいデバイスを拒否するか、受け入れてそのアカウントの最も古いデバイスを切断します。 · ポート · 証明書 · 証明書のパス · キーパス · サーバー証明書 · サーバーキー · アカウントごとの同時デバイスの最大数。それぞれに独自のトンネル IP が割り当てられます。デフォルトは 10、最大は 64。ゼロはアカウントごとに 16 個の IP アドレスを予約しますが、無制限を意味するわけではありません。 · パネルの TLS 証明書パスを使用します。 · 期限切れ · 自己署名 · 備考

</details>

<a id="panel-template-39"></a>
<details>
<summary>form/protocol/trojan.html</summary>

[web/html/form/protocol/trojan.html](web/html/form/protocol/trojan.html)

クライアント数 · パスワード · クライアント · メールアドレス · フォールバック · パス

</details>

<a id="panel-template-40"></a>
<details>
<summary>form/protocol/tuic.html</summary>

[web/html/form/protocol/tuic.html](web/html/form/protocol/tuic.html)

クライアント数 · UUID · 0-RTT ハンドシェイク · 認証タイムアウト · 輻輳制御 · ハートビート · 新たに開いた接続が、サーバーによって切断されるまで認証されないままになる期間。短いことは良いことです。これにより、認証されていないピアが QUIC 状態を開いたままにしないようになります。非常に遅いパス上のクライアントが認証を完了する前に切断される場合にのみ、この値を上げます。 · アイドル接続でのキープアライブ パケット間の間隔。これらは、NAT またはファイアウォール マッピングを維持し、アイドル状態のトンネルが黙って停止しないようにするものです。低いほど、アグレッシブな NAT の背後でより堅牢になり、バッテリーとトラフィックのコストが若干増加します。 · パスワード · このリスナーの QUIC 輻輳コントローラー。 BBR は通常、失われたパケットごとに後退するのではなく、測定された帯域幅に基づいて調整するため、損失の多いパスや長距離パスで効果を発揮します。これが、TUIC を使用する価値のある理由です。 Cubic は安全でよく理解されているデフォルトであり、ネットワークの TCP フローの動作と一致します。新しい Reno は古くてより穏やかで、主に BBR が小さなリンク上の他のトラフィックを排除する場合に役立ちます。 · 秒 · UDP タイムアウト · クライアント · メールアドレス · UDP アソシエーションのサーバー側のアイドル タイムアウト。アイドル状態のゲームや音声セッションのために十分な時間を確保してください。 · 戻ってきたクライアントが最初のリクエストを開始パケットで送信できるようにします。これにより 1 往復が節約されますが、最初のリクエストは再実行可能です。クライアントがサポートしている場合にのみ有効にします。 · クライアントは ALPN を h3 に設定する必要があります · TUIC には、ALPN に h3 が必要です。生成されたリンクにはすでにそれが含まれています。プロファイルを手動で入力する場合は、TLS ハンドシェイクの失敗を避けるためにこの値を設定します。

</details>

<a id="panel-template-41"></a>
<details>
<summary>form/protocol/tun.html</summary>

[web/html/form/protocol/tun.html](web/html/form/protocol/tun.html)

インターフェース名 · MTU IPv4 · 自動 · 自動アウトバウンド · 自動ルーティングテーブル · DNS サーバー · ゲートウェイ · 最大伝送単位。データパケットの最大サイズ。デフォルトは 1500 です · TUN インターフェースの名前。デフォルトは 'xray0' です · ユーザーレベル · このインバウンドを通じて確立されたすべての接続は、このユーザーレベルを使用します。デフォルトは 0 です

</details>

<a id="panel-template-42"></a>
<details>
<summary>form/protocol/vless.html</summary>

[web/html/form/protocol/vless.html](web/html/form/protocol/vless.html)

暗号化 · なし · クライアント数 · クリア · フロー · 新しいキーを取得する · ML-KEM-768 (ポスト量子) · ランダム · リセット · TLS 上の VLESS、または TCP トランスポート上の REALITY は、xtls-rprx-vision を必要としています。他のトランスポートの場合は、None のままにしておきます。 · X25519 (ポスト量子ではありません) · クライアント · クライアント設定 · このインバウンドで提供されるすべてのアカウントに適用されるプロトコル設定です。 · メールアドレス · フォールバック · Vision シード · セキュリティ設定 · パス

</details>

<a id="panel-template-43"></a>
<details>
<summary>form/protocol/vmess.html</summary>

[web/html/form/protocol/vmess.html](web/html/form/protocol/vmess.html)

クライアント数 · クライアント · メールアドレス · セキュリティ

</details>

<a id="panel-template-44"></a>
<details>
<summary>form/protocol/wgc.html</summary>

[web/html/form/protocol/wgc.html](web/html/form/protocol/wgc.html)

ホスト · 受け入れる · 接続されたクライアントの相互接続を許可します · 他の受信のクライアントにも到達します (両方の受信でこれを有効にする必要があります) · このサーバーのアドレスの代わりに、生成されたクライアント構成と QR に代替エンドポイント (リレー/CDN ホスト:ポート) が書き込まれます。クライアントは最初に機能する番号にダイヤルします。パネルホストを使用する場合はオフのままにします。 · 保存時に自動的に割り当てられます · 自動管理される連続ブロック (10.7.x)。クライアントが追加されると自動的に拡張されます。 · クライアント間 · クロスインバウンド · 外部プロキシ · IP 範囲 · 事前共有キー · 拒否 · サーバー公開キー · ユーザー制限 · ユーザー制限戦略 · アカウントがすでにデバイス制限に達しており、別のデバイスが接続している場合: 新しいデバイスを拒否するか、受け入れてそのアカウントの最も古いデバイスを切断します。 · ポート · オプションの追加の対称保護。サーバーはアカウントごとに事前共有キーを生成します。手動キーは必要ありません。 · アカウントごとのデバイス スロット。各スロットは独自のキー、設定、およびトンネル IP を取得します。各デバイスで個別の構成を使用します。 1 つの構成を再利用すると、1 つのスロットが共有されます。 · サーバー公開キーは、受信メッセージが保存されるときに自動的に生成されます。 · 備考

</details>

<a id="panel-template-45"></a>
<details>
<summary>form/protocol/wireguard.html</summary>

[web/html/form/protocol/wireguard.html](web/html/form/protocol/wireguard.html)

キープアライブ · カーネル タンなし · ピア · 許可されたIP · クライアントネットワーク · クライアントのトンネルアドレスを割り当てるプール。先頭のアドレスはこのインバウンド自身のものなので、/24 で 253 台に対応します。 · クライアントあたりの端末数 · 各アカウントが受け取る鍵ペアの数。WireGuard の端末どうしは鍵ペアを共有できません。 · Xray は WireGuard の peer ごとのトラフィックを報告しないため、このインバウンドのクライアントには使用量が積み上がりません。割り当て量は尽きず、オンライン表示もされません。有効期限、有効化スイッチ、削除はいずれも機能します。 · 共有キー · 公開鍵 · シークレットキー · リセット

</details>

<a id="panel-template-46"></a>
<details>
<summary>form/protocol_legacy/awg.html</summary>

[web/html/form/protocol_legacy/awg.html](web/html/form/protocol_legacy/awg.html)

ホスト · 受け入れる · 接続されたクライアントの相互接続を許可します · 他の受信のクライアントにも到達します (両方の受信でこれを有効にする必要があります) · このサーバーのアドレスの代わりに、生成されたクライアント構成と QR に代替エンドポイント (リレー/CDN ホスト:ポート) が書き込まれます。クライアントは最初に機能する番号にダイヤルします。パネルホストを使用する場合はオフのままにします。 · 保存時に自動的に割り当てられます · 自動管理される連続ブロック。クライアントが追加されると自動的に拡張されます。 · クライアント間 · クロスインバウンド · DPI 難読化パラメータ。これらはクライアント上で一致する必要があり、生成された構成と QR によって自動的に埋め込まれるため、ほとんど変更する必要はありません。マジック ヘッダー (H1 ～ H4) はサーバーによって作成されます。 · 外部プロキシ · IP 範囲 · 事前共有キー · 拒否 · サーバー公開キー · ユーザー制限 · ユーザー制限戦略 · アカウントがすでにデバイス制限に達しており、別のデバイスが接続している場合: 新しいデバイスを拒否するか、受け入れてそのアカウントの最も古いデバイスを切断します。 · ポート · オプションの追加の対称保護。サーバーはアカウントごとに事前共有キーを生成します。手動キーは必要ありません。 · アカウントごとのデバイス スロット。各スロットは独自のキー、設定、およびトンネル IP を取得します。各デバイスで個別の構成を使用します。 1 つの構成を再利用すると、1 つのスロットが共有されます。 · AmneziaWG ハンドシェイクの前に送信されたジャンク パケットの数。 · 最初のハンドシェイク パケットの先頭に付加されるジャンク データ。 · ハンドシェイク応答の前に付加されるジャンク データ。 · サーバーが生成した Cookie パケットのヘッダー。 · 初期ハンドシェイク用にサーバーが生成したヘッダー。 · サーバーが生成したハンドシェイク応答のヘッダー。 · サーバーが生成するトランスポート パケットのヘッダー。 · 最大ジャンク パケット サイズ (バイト単位)。 · ジャンク パケットの最小サイズ (バイト単位)。 · サーバー公開キーは、受信メッセージが保存されるときに自動的に生成されます。 · 備考

</details>

<a id="panel-template-47"></a>
<details>
<summary>form/protocol_legacy/gre.html</summary>

[web/html/form/protocol_legacy/gre.html](web/html/form/protocol_legacy/gre.html)

0 = カーネルのデフォルト · 接続されたクライアントの相互接続を許可します · 暗号化されていないものを許可 · プロトコル 47 を通過できない NAT の背後にあるピア用に、UDP (FOU) でラップされた GRE も受け入れます。 LINUX および OPENWRT のみ: MikroTik、Cisco、および Keenetic は FOU を実装していないため、これは IPsec スイッチにバンドルされているのではなく、別個にされています。これを使用しないピアには影響はありません。アカウントにピアのパブリック IP を入力する必要があります。UDP でラップされたトラフィックはサーバーがアドレスの変化を学習できるものを何も伝送しないため、空白のままにしたピア (動的) は常にプレーン GRE 経由で提供されます。 · 他の受信のクライアントにも到達します (両方の受信でこれを有効にする必要があります) · 保存時に自動的に割り当てられます · 自動管理される連続ブロック。クライアントが追加されると自動的に拡張されます。 · クライアント間 · クロスインバウンド · FOU ポート · IP 範囲 · IPsec PSK · IPsec なしで到着するトンネルを受け入れ続けます。暗号化を要求するには、これをオフにします。その後、裸のプロトコル 47 パケットがドロップされるため、プレーン GRE 用に設定されたルータは動作を停止します。既存の顧客を移行する間はオンのままにしてください。 · カーネルに選択させるには 0 のままにします。これはほとんどの場合正しいです。正しい値はモードごとに異なり (プレーン GRE の場合は 1476、FOU または IPsec ではそれ以下)、カーネルはどちらが適用されるかをすでに知っています。 GRE は MTU をネゴシエートしないため、上書きする場合はルーターにも設定します。 · カプセル化されたパケットの外側 TTL。 · ピアルーター · UDP カプセル化 · FOU リスナーがバインドする UDP ポート。ピアの encap-dport と一致する必要があります。 · ユーザー制限 · パネルの共有 strongSwan デーモンで、トンネルを IPsec (ESP トランスポート モード) でラップします。ルーター上では、これは IPsec ピアと、トンネル = no のプロトコル GRE のポリシーです。 · アカウントごとに許可されるピアルーター。それぞれが 1 つのトンネル アドレスを使用します。クライアント アカウントで各ピアのパブリック IP を構成します。ゼロは 16 スロットを予約します。最大64。 · ルーター認証用の事前共有キー。キーは自動的に生成されます。別のキーが必要な場合は交換してください。 · FOU (UDP カプセル化) · IPsec 事前共有キー · IPsec

</details>

<a id="panel-template-48"></a>
<details>
<summary>form/protocol_legacy/ikev2.html</summary>

[web/html/form/protocol_legacy/ikev2.html](web/html/form/protocol_legacy/ikev2.html)

ホスト · なし · 受け入れる · パネル ホストの代わりに、エクスポートされた資格情報とアカウント情報で代替サーバー アドレス (リレー/ポート転送ホスト) をアドバタイズします。エンドポイントごとに 1 つのエントリを追加します。 · 接続されたクライアントの相互接続を許可します · 他の受信のクライアントにも到達します (両方の受信でこれを有効にする必要があります) · 保存時に自動的に割り当てられます · 認証モード · 自動管理される連続ブロック (10.6.x)。クライアントが追加されると自動的に拡張されます。 · 証明書ソース · クライアント間 · コンテンツ · クロスインバウンド · EAP-MSCHAPv2 (ユーザー名/パスワード) · 外部プロキシ · 生成 · 自己署名証明書の生成 · クライアントの認証方法。 EAP-MSCHAPv2 は、各アカウントのユーザー名/パスワードを使用します。 PSK は全員に 1 つの共有秘密を使用します。 EAP-TLS では、デバイスごとにクライアント証明書が必要です。 · IP 範囲 · 相互証明書 (EAP-TLS) · パス · PSK (共有秘密) · 拒否 · TLS 証明書 · ユーザー制限 · ユーザー制限戦略 · アカウントがすでにデバイス制限に達しており、別のデバイスが接続している場合: 新しいデバイスを拒否するか、受け入れてそのアカウントの最も古いデバイスを切断します。 · ポート · 証明書 · サーバーの自動検出 IP · 証明書のパス · キーパス · サーバーアドレス (SAN) · サーバー証明書 · サーバーキー · すべてのクライアントの共有秘密 · アカウントごとの同時デバイスの最大数。それぞれに独自のトンネル IP が割り当てられます。デフォルトは 10、最大は 64。ゼロはアカウントごとに 16 個の IP アドレスを予約しますが、無制限を意味するわけではありません。 · パネルの TLS 証明書パスを使用します。 · すべてのデバイスは同じ事前共有キーを使用します。この受信には、ルーティング、トラフィック クォータ、およびデバイス制限を所有する 1 つのアカウントがあります。そのアカウントを通常どおり編集します。デバイスは個別のユーザー名やパスワードを入力しません。 · PSK はデバイスごとに 1 つの共有キーを使用します · 期限切れ · 自己署名 · 事前共有キー · 備考

</details>

<a id="panel-template-49"></a>
<details>
<summary>form/protocol_legacy/l2tp.html</summary>

[web/html/form/protocol_legacy/l2tp.html](web/html/form/protocol_legacy/l2tp.html)

ホスト · 受け入れる · パネル ホストの代わりに、エクスポートされた資格情報とアカウント情報で代替サーバー アドレス (リレー/ポート転送ホスト) をアドバタイズします。エンドポイントごとに 1 つのエントリを追加します。 · クライアントが IPsec 暗号化なしで接続できるようにします (ポート 1701 の生の L2TP) · 接続されたクライアントの相互接続を許可します · Raw を許可します (PSK なし) · 他の受信のクライアントにも到達します (両方の受信でこれを有効にする必要があります) · クライアント間 · クロスインバウンド · 外部プロキシ · IP 範囲 · IPsec PSK · 拒否 · ユーザー制限 · ユーザー制限戦略 · アカウントがすでにデバイス制限に達しており、別のデバイスが接続している場合: 新しいデバイスを拒否するか、受け入れてそのアカウントの最も古いデバイスを切断します。 · ポート · 範囲を自動的に割り当てるには、空白のままにします。現在の範囲がいっぱいになると、新しい範囲が追加されます。 · アカウントごとの同時デバイスの最大数。それぞれに独自のトンネル IP が割り当てられます。デフォルトは 10、最大は 64。ゼロはアカウントごとに 16 個の IP アドレスを予約しますが、無制限を意味するわけではありません。 · IPsec · 事前共有キー · 備考

</details>

<a id="panel-template-50"></a>
<details>
<summary>form/protocol_legacy/mtproto.html</summary>

[web/html/form/protocol_legacy/mtproto.html](web/html/form/protocol_legacy/mtproto.html)

ホスト · このサーバーのアドレスの代わりに、すべてのアカウントの tg:// リンクに代替エンドポイント (リレー/CDN ホスト:ポート) が書き込まれます。独自の外部プロキシ セットを持つアカウントは、これの代わりにそれを使用します。パネルホストを使用する場合はオフのままにします。 · 外部プロキシ · ポート · 広告タグは通信が Telegram の中間プロキシ中継を経由した場合にのみ計上され、その経路はプロキシプロセス自体の性質です。タグが設定されている間、このインバウンドのすべてのアカウントはこのサーバーから直接外に出るため、送信ルーティングのルールはどれにも適用されません。Telegram は中間プロキシのセッション鍵をこのサーバーの送信元 IP とポートから導出するので、その通信を Xray 経由にするとポートが変わりハンドシェイクが壊れます。このインバウンドを Xray 経由でルーティングするには広告タグを消してください。 · 広告タグはこのインバウンドの Xray ルーティングを無効にします · クラシックモード · 最初の難読化トランスポート（シークレットに接頭辞なし）。対応環境は広い一方で、DPI に最も見破られやすい方式です。オフにすると、プロキシは素のシークレットを拒否します。 · セキュアモード (dd) · ランダムパディングモード（シークレットの dd 接頭辞）。パケット長のパターンを DPI から隠します。 · FakeTLS モード (ee) · FakeTLS（シークレットの ee 接頭辞）: 通信が下のドメインへの通常の HTTPS セッションのように見えます。最も検閲に強いモードです。 · FakeTLS ドメイン · FakeTLS リンクが偽装するドメインで、このインバウンドのすべての ee シークレットに符号化されます。実在してアクセスでき、不自然でなく、それ自体がブロックされていない HTTPS サイトを選んでください。変更すると、配布済みの ee リンクは無効になります。 · ユーザー制限 · アカウントごとの同時クライアント IP 数の上限で、プロキシ自身が適用します（超過した接続は拒否されます）。既定値は 10 です。0 は無制限ではなく 16 になります。NAT の内側で 1 つの IP を共有する端末は 1 つとして数えます。 · 備考

</details>

<a id="panel-template-51"></a>
<details>
<summary>form/protocol_legacy/openconnect.html</summary>

[web/html/form/protocol_legacy/openconnect.html](web/html/form/protocol_legacy/openconnect.html)

ホスト · なし · 受け入れる · パネル ホストの代わりに、エクスポートされた資格情報とアカウント情報で代替サーバー アドレス (リレー/ポート転送ホスト) をアドバタイズします。エンドポイントごとに 1 つのエントリを追加します。 · 接続されたクライアントの相互接続を許可します · 他の受信のクライアントにも到達します (両方の受信でこれを有効にする必要があります) · 保存時に自動的に割り当てられます · 自動管理される連続ブロック (10.4.x)。クライアントが追加されると自動的に拡張されます。 · 証明書ソース · クライアント間 · コンテンツ · クロスインバウンド · 外部プロキシ · 自己署名証明書の生成 · IP 範囲 · パス · 拒否 · TLS 証明書 · ユーザー制限 · ユーザー制限戦略 · アカウントがすでにデバイス制限に達しており、別のデバイスが接続している場合: 新しいデバイスを拒否するか、受け入れてそのアカウントの最も古いデバイスを切断します。 · ポート · 証明書 · 証明書のパス · キーパス · サーバー証明書 · サーバーキー · アカウントごとの同時デバイスの最大数。それぞれに独自のトンネル IP が割り当てられます。デフォルトは 10、最大は 64。ゼロはアカウントごとに 16 個の IP アドレスを予約しますが、無制限を意味するわけではありません。 · パネルの TLS 証明書パスを使用します。 · 期限切れ · 自己署名 · 備考

</details>

<a id="panel-template-52"></a>
<details>
<summary>form/protocol_legacy/openvpn.html</summary>

[web/html/form/protocol_legacy/openvpn.html](web/html/form/protocol_legacy/openvpn.html)

ホスト · 受け入れる · すべてのデバイス · 接続されたクライアントの相互接続を許可します · 他の受信のクライアントにも到達します (両方の受信でこれを有効にする必要があります) · 保存時に自動的に割り当てられます · 証明書ソース · 証明書 · クライアント構成 · クライアント間 · コンテンツ · コンテンツ: パネルに保存されている PEM を貼り付けるか生成します。ファイル パス: OpenVPN は、すでにサーバー上にある既存の証明書ファイルを指します。何も生成されず、書き込まれません。 · クロスインバウンド · カスタム · 外部プロキシ · ファイル パス · フレンドリ名 · 自己署名 CA の生成 · IP 範囲 · OpenVPN Connect にインポートされたプロファイルに表示される名前。`setenv FRIENDLY_NAME` として .ovpn に書き込まれます。省略するには空白のままにすると、アプリはファイル名に戻ります。 · 新しいデバイス · 古いデバイス · 拒否 · TCP 構成 (.ovpn) · UDP 構成 (.ovpn) · ユーザー制限 · ユーザー制限戦略 · アカウントがすでにデバイス制限に達しており、別のデバイスが接続している場合: 新しいデバイスを拒否するか、受け入れてそのアカウントの最も古いデバイスを切断します。 · TLS 制御チャネルを事前共有キーでラップし、プローブからハンドシェイクを隠します。オプション: オフにするとキーは必要ありません。ライブ インバウンドでこれを変更すると、すべてのクライアントがプロファイルを再インポートする必要があります。 · ポート · AEAD — モダン · 自動生成 · CAから自動生成 · 自動的に管理されるアドレスブロック。 UDP は 10.2.x を使用し、TCP は対応する 10.3.x 範囲を使用します。クライアントが追加されると、ブロックは拡大します。 · CA 証明書ファイル · CA キー · CBC — レガシー · モード · サーバー証明書 · サーバー証明書ファイル · サーバーキー · サーバーキーファイル · アカウントごとの同時デバイスの最大数。それぞれに独自のトンネル IP が割り当てられます。デフォルトは 10、最大は 64。ゼロはアカウントごとに 16 個の IP アドレスを予約しますが、無制限を意味するわけではありません。 · TLS-暗号鍵ファイル · CA 証明書 · tls-crypt キー · 備考

</details>

<a id="panel-template-53"></a>
<details>
<summary>form/protocol_legacy/pptp.html</summary>

[web/html/form/protocol_legacy/pptp.html](web/html/form/protocol_legacy/pptp.html)

ホスト · 受け入れる · パネル ホストの代わりに、エクスポートされた資格情報とアカウント情報で代替サーバー アドレス (リレー/ポート転送ホスト) をアドバタイズします。エンドポイントごとに 1 つのエントリを追加します。 · 接続されたクライアントの相互接続を許可します · 他の受信のクライアントにも到達します (両方の受信でこれを有効にする必要があります) · クライアント間 · クロスインバウンド · 外部プロキシ · IP 範囲 · 拒否 · ユーザー制限 · ユーザー制限戦略 · アカウントがすでにデバイス制限に達しており、別のデバイスが接続している場合: 新しいデバイスを拒否するか、受け入れてそのアカウントの最も古いデバイスを切断します。 · ポート · 範囲を自動的に割り当てるには、空白のままにします。現在の範囲がいっぱいになると、新しい範囲が追加されます。 · アカウントごとの同時デバイスの最大数。それぞれに独自のトンネル IP が割り当てられます。デフォルトは 10、最大は 64。ゼロはアカウントごとに 16 個の IP アドレスを予約しますが、無制限を意味するわけではありません。 · 備考

</details>

<a id="panel-template-54"></a>
<details>
<summary>form/protocol_legacy/ssh.html</summary>

[web/html/form/protocol_legacy/ssh.html](web/html/form/protocol_legacy/ssh.html)

ホスト · 受け入れる · このサーバーのアドレスの代わりに、生成されたクライアント構成に代替エンドポイント (リレー/CDN ホスト:ポート) が書き込まれます。パネルホストを使用する場合はオフのままにします。 · 外部プロキシ · IP制限 · IP 制限戦略 · 拒否 · アカウントがすでに IP 制限に達しており、新しいクライアント IP が接続している場合: 新しい IP を拒否するか、受け入れてそのアカウントの最も古い IP (すべてのセッション) を切断します。 · ポート · アカウントあたりの同時ソース IP の最大数: デフォルトは 10、最大は 64、ゼロは無制限。 1 つの NAT の背後にあるデバイスは 1 つの IP としてカウントされます。制限に達すると、新しい IP を拒否するか、最も古い IP を削除します。 · 備考

</details>

<a id="panel-template-55"></a>
<details>
<summary>form/protocol_legacy/sstp.html</summary>

[web/html/form/protocol_legacy/sstp.html](web/html/form/protocol_legacy/sstp.html)

ホスト · なし · 受け入れる · パネル ホストの代わりに、エクスポートされた資格情報とアカウント情報で代替サーバー アドレス (リレー/ポート転送ホスト) をアドバタイズします。エンドポイントごとに 1 つのエントリを追加します。 · 接続されたクライアントの相互接続を許可します · 他の受信のクライアントにも到達します (両方の受信でこれを有効にする必要があります) · 保存時に自動的に割り当てられます · 自動管理される連続ブロック (10.5.x)。クライアントが追加されると自動的に拡張されます。 · 証明書ソース · クライアント間 · コンテンツ · クロスインバウンド · 外部プロキシ · 自己署名証明書の生成 · IP 範囲 · パス · 拒否 · TLS 証明書 · ユーザー制限 · ユーザー制限戦略 · アカウントがすでにデバイス制限に達しており、別のデバイスが接続している場合: 新しいデバイスを拒否するか、受け入れてそのアカウントの最も古いデバイスを切断します。 · ポート · 証明書 · 証明書のパス · キーパス · サーバー証明書 · サーバーキー · アカウントごとの同時デバイスの最大数。それぞれに独自のトンネル IP が割り当てられます。デフォルトは 10、最大は 64。ゼロはアカウントごとに 16 個の IP アドレスを予約しますが、無制限を意味するわけではありません。 · パネルの TLS 証明書パスを使用します。 · 期限切れ · 自己署名 · 備考

</details>

<a id="panel-template-56"></a>
<details>
<summary>form/protocol_legacy/vless.html</summary>

[web/html/form/protocol_legacy/vless.html](web/html/form/protocol_legacy/vless.html)

暗号化 · なし · クライアント数 · クリア · フロー · 新しいキーを取得する · ML-KEM-768 (ポスト量子) · ランダム · リセット · TLS 上の VLESS、または TCP トランスポート上の REALITY は、xtls-rprx-vision を必要としています。他のトランスポートの場合は、None のままにしておきます。 · X25519 (ポスト量子ではありません) · クライアント · クライアント設定 · このインバウンドで提供されるすべてのアカウントに適用されるプロトコル設定です。 · メールアドレス · フォールバック · Vision シード · セキュリティ設定 · パス

</details>

<a id="panel-template-57"></a>
<details>
<summary>form/protocol_legacy/wgc.html</summary>

[web/html/form/protocol_legacy/wgc.html](web/html/form/protocol_legacy/wgc.html)

ホスト · 受け入れる · 接続されたクライアントの相互接続を許可します · 他の受信のクライアントにも到達します (両方の受信でこれを有効にする必要があります) · このサーバーのアドレスの代わりに、生成されたクライアント構成と QR に代替エンドポイント (リレー/CDN ホスト:ポート) が書き込まれます。クライアントは最初に機能する番号にダイヤルします。パネルホストを使用する場合はオフのままにします。 · 保存時に自動的に割り当てられます · 自動管理される連続ブロック (10.7.x)。クライアントが追加されると自動的に拡張されます。 · クライアント間 · クロスインバウンド · 外部プロキシ · IP 範囲 · 事前共有キー · 拒否 · サーバー公開キー · ユーザー制限 · ユーザー制限戦略 · アカウントがすでにデバイス制限に達しており、別のデバイスが接続している場合: 新しいデバイスを拒否するか、受け入れてそのアカウントの最も古いデバイスを切断します。 · ポート · オプションの追加の対称保護。サーバーはアカウントごとに事前共有キーを生成します。手動キーは必要ありません。 · アカウントごとのデバイス スロット。各スロットは独自のキー、設定、およびトンネル IP を取得します。各デバイスで個別の構成を使用します。 1 つの構成を再利用すると、1 つのスロットが共有されます。 · サーバー公開キーは、受信メッセージが保存されるときに自動的に生成されます。 · 備考

</details>

<a id="panel-template-58"></a>
<details>
<summary>form/reality_settings.html</summary>

[web/html/form/reality_settings.html](web/html/form/reality_settings.html)

クリア · 秘密鍵 · 公開鍵 · 新しい証明書を取得する · 新しいシードを入手 · 最大クライアントバージョン · 最大時間差 (ミリ秒) · 最小クライアントバージョン · mldsa65 検証 · 短縮ID · 表示する · ターゲット · リセット

</details>

<a id="panel-template-59"></a>
<details>
<summary>form/sniffing.html</summary>

[web/html/form/sniffing.html](web/html/form/sniffing.html)

有効 · デフォルト値を保持することをお勧めします · 除外されるドメイン · 除外される IP · メタデータのみ · ルートのみ

</details>

<a id="panel-template-60"></a>
<details>
<summary>form/stream/external_proxy.html</summary>

[web/html/form/stream/external_proxy.html](web/html/form/stream/external_proxy.html)

ホスト · なし · 外部プロキシ · ポート · 同じ · 力 TLS · 備考

</details>

<a id="panel-template-61"></a>
<details>
<summary>form/stream/stream_finalmask.html</summary>

[web/html/form/stream/stream_finalmask.html](web/html/form/stream/stream_finalmask.html)

クライアント · ランダム · 配列 · バイナリデータ · Brutal ダウンロード速度 · Brutal アップロード速度 · 渋滞 · カスタムテーブル · デバッグ · 遅延 · 遅延 (ミリ秒) · パス MTU Dis を無効にする · Brutal を強制 · フラグメント · ヘッダーのカスタム · ヘッダー DNS · ヘッダー DTLS 1.2 · ヘッダー SRTP · ヘッダー uTP · ヘッダー WeChat ビデオ · ヘッダー WireGuard · ホップ間隔 (秒) · ホップポート · 接続ウィンドウの初期化 · ストリームの初期化ウィンドウ · キープアライブ期間 (秒) · 長さ · マックスコンウィンドウ · 最大アイドルタイムアウト(秒) · 最大受信ストリーム数 · 最大分割 · 最大ストリームウィンドウ · mKCP オリジナル · 騒音 · 難読化パスワード · パケット · パディング最大値 · パディングの最小値 · QUIC パラメータ · ランド範囲 · サーバー · 文字列 · TCP マスク · UDP ホップ · UDP マスク · 0 = デフォルト · ドメイン · タイプ · パスワード · リセット

</details>

<a id="panel-template-62"></a>
<details>
<summary>form/stream/stream_grpc.html</summary>

[web/html/form/stream/stream_grpc.html](web/html/form/stream/stream_grpc.html)

権威 · マルチモード · サービス名

</details>

<a id="panel-template-63"></a>
<details>
<summary>form/stream/stream_httpupgrade.html</summary>

[web/html/form/stream/stream_httpupgrade.html](web/html/form/stream/stream_httpupgrade.html)

ホスト · 名前 · 値 · リクエストヘッダー · パス

</details>

<a id="panel-template-64"></a>
<details>
<summary>form/stream/stream_hysteria.html</summary>

[web/html/form/stream/stream_hysteria.html](web/html/form/stream/stream_hysteria.html)

ディレクトリ · 固定文字列 · Salamander のパスワード（任意）。空欄にすると難読化を無効にします。 · 安全でないTLSを許可 · マスカレード · 応答本文 · リバース プロキシ · ホストを書き換え · 静的ファイル · HTTPステータスコード · 種類 · UDP無通信タイムアウト（秒） · アップストリーム URL · 名前 · 値 · リクエストヘッダー · パスワード

</details>

<a id="panel-template-65"></a>
<details>
<summary>form/stream/stream_kcp.html</summary>

[web/html/form/stream/stream_kcp.html](web/html/form/stream/stream_kcp.html)

CWND乗数 · ダウンリンク (MB/s) · 最大送信ウィンドウ · アップリンク (MB/s)

</details>

<a id="panel-template-66"></a>
<details>
<summary>form/stream/stream_settings.html</summary>

[web/html/form/stream/stream_settings.html](web/html/form/stream/stream_settings.html)

このトランスポートは、選択したプロトコルではサポートされていません。互換性のあるトランスポートを選択して、実行コンフィギュレーションを変更します。 · 伝送

</details>

<a id="panel-template-67"></a>
<details>
<summary>form/stream/stream_sockopt.html</summary>

[web/html/form/stream/stream_sockopt.html](web/html/form/stream/stream_sockopt.html)

インターフェース名 · TCP キープアライブ アイドル (秒) · TCP キープアライブ間隔 (秒) · TCP 未確認データのタイムアウト (ミリ秒) · ダイヤラプロキシ · オフ · 浸透する · リダイレクト · ルートマーク · TCP 渋滞 · TCP 最大セグメント · V6のみ · ドメイン戦略

</details>

<a id="panel-template-68"></a>
<details>
<summary>form/stream/stream_tcp.html</summary>

[web/html/form/stream/stream_tcp.html](web/html/form/stream/stream_tcp.html)

偽装 · 名前 · リクエスト · レスポンス · 値 · 方法 · パス · リクエストヘッダー · レスポンスヘッダー · ステータス · ステータス説明 · バージョン

</details>

<a id="panel-template-69"></a>
<details>
<summary>form/stream/stream_ws.html</summary>

[web/html/form/stream/stream_ws.html](web/html/form/stream/stream_ws.html)

ホスト · 名前 · 値 · リクエストヘッダー · 心拍周期 · パス

</details>

<a id="panel-template-70"></a>
<details>
<summary>form/stream/stream_xhttp.html</summary>

[web/html/form/stream/stream_xhttp.html](web/html/form/stream/stream_xhttp.html)

ホスト · 名前 · 値 · リクエストヘッダー · ダウンロード設定 · 下り方向を別のトランスポートで受け取るための JSON 形式の任意設定です。空欄にすると上下とも現在のトランスポートを使います。 · JSON が不正なため、このインバウンドは保存できません: · stream-one モードではダウンロード設定を使えません。内容を消すか、別のモードを選んでください。 · host という名前のヘッダーはここでは使えません。上の Host 欄を使ってください。 · gRPC ヘッダーなし · パディングを半分だけ無効にはできません。範囲の両端を 0 より大きくするか、空欄にしてください。 · 最小送信間隔 (ミリ秒) · 最大ヘッダーサイズ (バイト) · この値に負数は指定できません。0 にするとコアの既定値になります。 · この配置は packet-up モード専用ですが、モードが変更されています。保存するには消してください。 · ここで使えるのは body、header、cookie だけです。 · GET は packet-up モードでのみ使えます。別のメソッドを選ぶかモードを変えてください。 · XMUX · 接続の最大再利用回数 · 最大接続数と最大同時実行数は排他的な方式です。どちらか一方だけを設定し、もう一方は 0 のままにしてください。 · キープアライブ間隔 (秒) · 接続あたり最大要求数 · 接続の最大有効時間 (秒) · 最大同時実行数 · 最大接続数 · 体 · 既定 (body) · 既定 (POST) · 既定 (path) · 既定 (queryInHeader) · 既定 (repeat-x) · GET (packet-up のみ) · 最大バッファーアップロード · 最大アップロード サイズ (バイト) · モード · SSE ヘッダーがありません · パディングバイト · パディングヘッダー · パディングキー · パディング方法 · パディングオブジェクトモード · パディングの配置 · シーケンスキー · シーケンスの配置 · セッションキー · セッションの配置 · ストリームアップサーバー · アップリンクのチャンクサイズ · アップリンクデータキー · アップリンクデータの配置 · アップリンク HTTP メソッド · 0 (無制限) · x_data · x_セッション · maxHeaderBytes の負の値が無効です · パス · リセット

</details>

<a id="panel-template-71"></a>
<details>
<summary>form/tls_settings.html</summary>

[web/html/form/tls_settings.html](web/html/form/tls_settings.html)

証明書 · なし · クリア · ファイル内容 · ファイルパス · 秘密鍵 · 公開鍵 · パネル設定から証明書を設定 · 自動 · ビルドチェーン · サイファースイート · システムルートを無効にする · ECH 強制クエリ · 新しい ECH 証明書を取得する · Min/Max バージョン · ワンタイムロード · 不明な SNI を拒否 · サーバー名の表示 · セッションの再開 · 利用オプション · 期限切れ · 自己署名 · セキュリティ

</details>

<a id="panel-template-72"></a>
<details>
<summary>groups.html</summary>

[web/html/groups.html](web/html/groups.html)

削除 · 無効 · 編集 · インバウンド · グループを追加 · グループの変更は全メンバーに適用されます。新しいインバウンドは使用前にグループに追加してください。 · ユーザー · 利用可能なグループがありません。先にインバウンドをグループに追加してください。 · グループ · 名前 · エラーが発生しました

</details>

<a id="panel-template-73"></a>
<details>
<summary>inbounds.html</summary>

[web/html/inbounds.html](web/html/inbounds.html)

キャンセル · クライアント · 閉じる · 確認 · コピー済み · コピー · 作成 · 削除 · 消耗済み · 間もなく消耗 · 無効 · 編集 · 詳細情報 · 読み込み中... · インバウンド一覧 · データなし。 · なし · オンライン · 期限切れ · インバウンド追加 · 累計 · これまでの総使用量 · 自動更新 · 間隔 · クリア · 複製 · このインバウンドルールは、ポート（Port）、リスニングIP（Listening IP）、クライアント（Clients）を除くすべての設定がクローンされます · クローン作成 · インバウンド削除 · インバウンドを削除してもよろしいですか？ · 有効化 · 接続先 · 有効期限 · リンクエクスポート · インバウンドルールをエクスポート · 一般操作 · 正常 · インポート · インバウンドルールをインポート · インバウンド · インバウンド数 · インバウンドデータ · インバウンド修正 · 制限なし · メニュー · トラフィックリセット · すべてのインバウンドトラフィックをリセット · すべてのインバウンドトラフィックをリセットしてもよろしいですか？ · トラフィックをリセットしてもよろしいですか？ · インバウンドが選択されました · このプロトコルでは、最初に VPN バックエンドをセットアップする必要があります。 「コア設定」を開いて「セットアップの初期化」を実行し、受信を再度作成します。 · このプロトコルのコアはこのサーバーにインストールされていません。セットアップされていないか、それ以来アンインストールされています。 「コア設定」を開いてインストールし、受信を再度作成します。このプロトコルの既存の受信は引き続きオフにしたり、削除したりできます。 · オープンコア設定 · VPN バックエンドがセットアップされていません · 総アップロード / ダウンロード · 総使用量 · トラフィック · GRE は IP プロトコル 47 であり、ポートがありません · 古い受信変更 UI · OpenVPN クライアント構成 (.ovpn) · すべての管理者に対して従来の受信追加/編集ダイアログを使用します。この設定を変更すると、ページがリロードされます。 · 無効なポート (1 ～ 65535 である必要があります) · 無効な TCP ポート (1 ～ 65535 である必要があります) · 無効な UDP ポート (1 ～ 65535 である必要があります) · OpenVPN 証明書が必要です - 保存する前に証明書を生成してください · OpenVPN には少なくとも 1 つの TCP/UDP が有効になっている必要があります · 利用可能 · 無制限 · サブスクリプション設定 · 下へ · 最初 · 上へ · QRコード · 残り · リセット · 検索 · 今後表示しない · この接続は安全ではありません。TLSを有効にしてデータ保護を行うまで、機密情報を入力しないでください。 · セキュリティアラート · 更新

</details>

<a id="panel-template-74"></a>
<details>
<summary>index.html</summary>

[web/html/index.html](web/html/index.html)

すべて · キャンセル · クライアント · 閉じる · 確認 · 無効 · 編集 · 読み込み中... · ダッシュボード · リンク管理 · オンライン · すべてチェックしてください · コア · エラー · アイドル状態 (受信なし) · 未インストール · 実行中 · 停止しました · すべてのチェックを外します · 情報 · ユーザー総数 · バックアップ · 日付 · バックアップのファイル名に含める項目を選択します。最終的な名前はプレビューに表示されます。 · ドメイン · パネル名 · ファイル名 · 時刻 · バックアップのファイル名 · データベースのバックアップと復元 · アップデートの確認 · 設定 · 接続数 · CPU · 操作 · 追加 · エイリアス · a-z 0-9 _ - · 削除 · このカスタム geo ソースを削除しますか？ · 今すぐ更新 · ルーティング (ext:…) · 最終更新 · カスタム geo を追加 · カスタム geo を編集 · 保存 · ルーティングでは値を ext:ファイル.dat:タグ（タグを置換）として使います。 · カスタム GeoSite / GeoIP · 種類 · URL · エイリアスは小文字・数字・- と _ のみ使用できます · URL は http:// または https:// で始めてください · インストール中、このページをリロードしないでください · ダウンロード · TCP を確立しました · パネルのバックアップを .zip ファイルとしてダウンロードします。 · 自動的に更新します · これらのファイルを 1 日に 1 回更新します。放置したままでも機能し続けますが、ルーティング ルールで指定したカテゴリが、期待したものと徐々に一致しなくなります。 · これらのデータベースはルーティングルールの土台になります。最新のデータにするには、ここで更新してください。インストールされていないものは、ルールが最初に必要としたときに自動でダウンロードされます。 · インストール済み · Xray を再起動します · 最新です · アップデートが完了しませんでした · 開始中 · ジオファイルを本当に更新しますか？ · これにより#filename#ファイルが更新されます。 · ジオファイル · すべて更新 · これにより、すべてのファイルが更新されます。 · 復元 · 復元する .zip バックアップファイルを選択します。 · データベースのインポートに成功しました · これにより、現在のデータがアップロードされた 3x-ui バックアップに置き換えられます。このパネルのアドレスと証明書は変わりませんが、アカウントと受信は置き換えられ、インポートされたパネルのユーザー名とパスワードを使用してサインインします。続く？ · 3x-ui バックアップ データベースから受信、クライアント、トラフィックを取得します。このパネルのポート、パス、証明書は保持されます。インポートされたパネルのログインを使用してサインインします。 · 3x-ui からインポート · IPアドレス · ライブログ · ログ · 手動アップデート · パネルが見つけたビルドの代わりに、自分で提供したビルドをインストールします。いずれの方法でも、両方のバージョンを表示して、何かが置き換えられる前に確認します。 · RAM · システム稼働時間 · 全体の速度 · パネルの位置 · 位置情報の取得中にエラーが発生しました · パネル稼働時間 · 受信 · 再起動 · 送信 · サーバー稼働時間 · 停止 · ストレージ · スワップ · システム状態 · IPの表示を切り替える · UDP ソケット · 新しいバージョンが利用可能: · アップデートのキャンセル · キャンセル中... · バイナリをチェックしています · 更新前のデータベースのコピーを保存しました。バージョン · パネルを再起動しました。現在のバージョンは · 更新前のバージョン · 更新が完了しました · 古いビルドに戻すと問題が発生する可能性があります。設定とデータベースがすでに新しいものに移行されている可能性があり、古いパネルではそれらを読み取る方法がわかりません。スワップの前にデータベースのバックアップが作成されます。 · 続行するには、インストールするバージョンを入力してください: · %FROM% を古い %TO% に置き換えますか? · とにかくダウングレードします · これはダウングレードです · ダウンロード中 · ファイルから更新 · このコンピューター上のバイナリを選択してください。ブラウザはそれをパネルにアップロードします。 · URL から更新 · アドレスを指定すると、パネル自体がサーバーからアドレスをダウンロードします。サーバーはファイルにアクセスできるがアップロードできない場合にこれを使用します。 · パネル自体がこれをダウンロードするため、アドレスはサーバーから到達可能である必要があります。 vpn-ui バイナリに関するページではなく、バイナリへの直接リンクを指定します。 · インストール中 · 実行中のバイナリを置き換え、パネルを再起動します。 · アップデートが利用可能です · このリリースにはノートは付属しません。 · 今すぐ更新してください · リリースノート · 再起動中 · このバイナリは、パネルがすでに実行されているのと同じバージョンです。 · アップロードされました、確認を待っています · 更新中です。パネルが再起動中です。すぐにこのページをリロードしてください。 · このバイナリのバージョンは、実行中のバージョンと比較できませんでした。 · アップロード中 · アップロード · コンテナ · いいえ · はい · 仮想化 · VPN サービス · このパネルには、固定され、パッチが適用された Xray コアがバイナリにバンドルされて出荷されます。コアバージョンの変更または更新は許可されていません。 · Xray コアがロックされました · Xrayの実行中にエラーが発生しました · Xray · 不明 · バージョン · 慎重に選択してください。古いバージョンは現在の設定と互換性がない可能性があります。 · Xrayのバージョンを本当に変更しますか？ · Xrayのバージョンが#version#に変更されます。 · ブロックされました · 閉じて二度と表示しない · CPU 履歴 · サンプリング間隔: {{ .Seconds }} 秒; {{ .Points }} データポイント。 · デバッグ · 直接 · このディストリビューションは、推奨される展開ターゲットの範囲外です。一部のプロトコルで必要なホスト パッケージまたはカーネル モジュールが利用できない場合があります。 · フィルター: · カーネル · お知らせ · プロキシ · 対象ディストリビューション · サポートされていない配布 · 警告 · 利用可能 · トラフィック残高 · 無制限 · 使用済み · アクセスログ · 今後表示しない · この接続は安全ではありません。TLSを有効にしてデータ保護を行うまで、機密情報を入力しないでください。 · セキュリティアラート

</details>

<a id="panel-template-75"></a>
<details>
<summary>login.html</summary>

[web/html/login.html](web/html/login.html)

ログイン · パネル設定 · こんにちは · パスワードを非表示 · パスワードを表示 · ようこそ · サインインを完了するには、認証アプリのコードを入力してください。 · 言語 · パスワード · コード · ユーザー名

</details>

<a id="panel-template-76"></a>
<details>
<summary>modals/account_info_modal.html</summary>

[web/html/modals/account_info_modal.html](web/html/modals/account_info_modal.html)

コピー · 無効 · ダウンロード · 有効化 · 詳細情報 · インバウンド一覧 · オンライン · 変更したユーザー · 冷凍 · アカウント情報 · インバウンド別の確定使用量 · 自動更新 · 過去のイベント · 記録されたイベントはありません。記録開始前の変更は表示できません。 · アカウントを更新しました · IP制限 · 最終更新日 · ダウンロード・アップロード速度（約10秒） · インバウンドなし · このプロトコルでは提供できるものがありません。 · 総トラフィック · 利用者を更新しました。 · GREはサブスクリプションに含まれません。 · 日 · 期限切れ · インバウンド · なし · 無制限 · テレグラムチャットID · インバウンド不明の使用量 · この使用量はアカウントの合計に含まれています。インバウンドが不明なため、確定したインバウンド別使用量に一度だけ加算します。 · 作成 · PDF のエクスポート · TXT のエクスポート · プロトコル · ログ · リモート ID · サブスクリプション設定 · アドレス · パスワード · 伝送 · ユーザー名

</details>

<a id="panel-template-77"></a>
<details>
<summary>modals/admin_modal.html</summary>

[web/html/modals/admin_modal.html](web/html/modals/admin_modal.html)

閉じる · 無効 · 有効化 · クライアントのアクティビティ · コア設定へのアクセス · インバウンドへのアクセス · ダッシュボードを許可 · パネル設定へのアクセス · Xray設定へのアクセス · 一括操作 · クライアントの作成 · インバウンドの作成 · 個別の権限 · クライアントの削除 · インバウンドの削除 · クライアントの編集 · インバウンドの編集 · クライアントアカウントの凍結を許可 · 先に有効なパネル所有者を維持するか、別のスーパー管理者を指定してください。 · ノードとロケーションの管理 · 管理の概要 · リセラーの管理 · ニックネーム · パネル所有者はスーパー管理者権限がなくても管理者とロールを管理できます。 · パスワード · 現在のパスワードを維持する場合は空欄のままにしてください · 権限 · 権限はこのロールから継承され、ロールの変更時に更新されます。 · ロール名 · すべて選択 · スーパー管理者 · すべての権限が有効です。所有権で保護された操作は所有者専用です。 · ユーザー名 · グループの表示 · 管理者がアクセスできるグループを選択します。インバウンドへのアクセスはグループから自動的に決まります。実行できる操作は権限で個別に制御します。 · グループの作成 · グループの削除 · グループの編集 · 利用可能なグループがありません。先にインバウンドをグループに追加してください。 · グループ · 確定

</details>

<a id="panel-template-78"></a>
<details>
<summary>modals/awg_config_modal.html</summary>

[web/html/modals/awg_config_modal.html](web/html/modals/awg_config_modal.html)

コピー済み · コピー · ダウンロード · AmneziaWG 構成 · このアカウントではまだ AmneziaWG 構成を使用できません。

</details>

<a id="panel-template-79"></a>
<details>
<summary>modals/client_bulk_modal.html</summary>

[web/html/modals/client_bulk_modal.html](web/html/modals/client_bulk_modal.html)

クライアント · 閉じる · コメント · クライアント数 · 初回使用後に開始 · 期間 · 最初 · 最後 · 方法 · サフィックス · プレフィックス · バッチ内のすべてのアカウントに追加されます。 · サーバーは各アカウントに独自の資格情報を作成します。クライアント リストから一度に 1 つずつ変更します。 · 「インバウンド」タブでインバウンドを1つ以上選択してください。 · 時計は保存時ではなく、最初に接続したときに開始されます。 · インバウンド · 撮影されました · これらの名前のうち、すでにアカウントに属しています。電子メールはすべての受信で一意である必要があるため、サーバーはバッチ全体を拒否します。 · このバッチでは何も作成されません。カウント、または最初と最後の番号を確認してください。 · 詳細 · 総トラフィック · 8 つの x 文字は、各アカウントの作成時に付けられるランダムな名前を表します。 · このサイクルでトラフィックがリセットされます。 0 はオフになります。 · 更新ごとに · 1つのクライアントを l2tp、pptp、ikev2 のうち同じ種類のインバウンド2つに同時に登録することはできません。これらは1つのデーモンを共有しており、ログインがどのインバウンド宛てかを判別できないため、常に id の小さいインバウンドが処理します。 · すべて選択 · 日 · 期限切れ · なし · 無制限 · アイデンティティ · プレビュー · テレグラムチャットID · リンクされていません · 期間を使用します · 日付を選択してください · 0 = 無期限 · 0 = 無制限 (単位: GB) · グループの変更は全メンバーに適用されます。新しいインバウンドは使用前にグループに追加してください。 · 利用可能なグループがありません。先にインバウンドをグループに追加してください。 · グループ · 接頭辞+数字+接尾辞 · ランダム · ランダム+プレフィックス · ランダム+プレフィックス+数値 · ランダム+プレフィックス+数字+ポストフィックス · 1GBあたりの日数 · 確定

</details>

<a id="panel-template-80"></a>
<details>
<summary>modals/client_membership_modal.html</summary>

[web/html/modals/client_membership_modal.html](web/html/modals/client_membership_modal.html)

キャンセル · 閉じる · コメント · しきい値到達後のダウンロード · データ無制限のプラン、正のしきい値、ダウンロード速度とアップロード速度を指定してください。 · 契約ページに公平利用を表示する · 今期の使用量がしきい値に達するまでは通常の速度制限が適用されます。到達後は方向ごとに低い方の上限が適用されます。 · 通信量のしきい値 · 公平利用 · データ無制限 · しきい値到達後のアップロード · 接続アクティビティを記録 · このクライアントがローカル Xray を使用するときの送信元 IP と確認できる宛先ドメインを記録します。 · 初回使用後に開始 · 期間 · クライアント追加 · このアカウントはすでに期限切れです。新しい日数を入力すると期限を設定し直せます。欄をそのままにすると以前の期限が保持されます。 · 認証 · 自動更新 · 保存すると、容量を使い切ったときや有効期限が切れたときにサブスクリプションが自動で更新されます。 · 自動更新回数の上限 · 0 は自動更新回数の制限なし · 空欄の場合は現在のプランの容量または有効期間を使用します。0 は無制限です。 · 残りの更新回数 · 更新成功回数をリセット · 実行済みの更新回数 · これらのいずれかを変更すると、サブスクライバーが設定を更新するまで、そのアカウントを使用するすべての受信からアカウントがログアウトされます。 · 資格情報 · アカウントごとに 1 セット、サービスを提供するすべてのインバウンドで共有されます。フィールドは、その横にリストされているプロトコルによってのみ使用されます。 · 時計は保存時ではなく、最初に接続したときに開始されます。 · クライアント編集 · オフは、受信ごとに一度にアカウントを一時停止します。 · インバウンド · 端末数の制限 · 端末数の制限はインバウンドの値より小さくしか設定できません。大きい値はインバウンドの値まで抑えられます。各アカウントのアドレスは、その数のブロックとして割り当てられるためです。 · このアカウントで同時に使える端末数。空の場合はインバウンドに従います。 · ダウンロード制限 · インバウンドに従う · IP制限 · 同時に接続できる送信元アドレス数。0 はインバウンドに従います。 · 0 = 無制限で、速度制限のあるインバウンドではこのアカウントだけ制限が外れます。空のままにするとインバウンドに従います。アカウントが複数のインバウンドに所属する場合は、最も厳しい制限が適用されます。 KB/s と MB/s は毎秒のバイト数（1024基準）、Mbps は毎秒のメガビット数です。 · 制限は対応する選択済みプロトコルにのみ適用されます。IP制限は同時接続元アドレスを数え、同じNAT配下の物理端末は識別しません。 · アップロード制限 · ここの入力欄は既定ではすべて空で、このアカウントは所属するインバウンドの設定に従います。いずれかを入力すると、このアカウントだけインバウンドの設定を上書きします。 · Naive ユーザー名 · インバウンドなし · アカウントは認証情報・データ量・利用履歴をそのまま保持しますが、提供するインバウンドがないため、選択するまで接続できません。 · 再生成 · 契約期間（日） · このサイクルでトラフィックがリセットされます。 0 はオフになります。 · 更新ごとに · 1つのクライアントを l2tp、pptp、ikev2 のうち同じ種類のインバウンド2つに同時に登録することはできません。これらは1つのデーモンを共有しており、ログインがどのインバウンド宛てかを判別できないため、常に id の小さいインバウンドが処理します。 · 秘密 · すべて選択 · 2022-blake3 のインバウンドはメンバーシップごとに生成された独自の鍵を持ち、上のパスワードは使いません。正しい値を顧客に渡すには、その設定または QR を開いてください。 · パス​​ワードは、shadowsocks-2022 インバウンドに必要なキーの長さの Base64 です。他のすべてのプロトコルは、これを通常の文字列として受け入れます。 · 日 · 期限切れ · 左 · か月 · なし · 新しいクライアント · 入力すると入力されます。 · 無制限 · 使用済み · 年 · アイデンティティ · 制限 · 接続済み · Telegram 連携 · 接続リンクをコピーしました · 接続リンクをコピー · 欄内の接続リンクを選択してコピーしてください · Telegram の連携を解除 · 未接続 · 新しいリンクを生成 · テレグラムチャットID · リンクの有効期限 · リンクされていません · Telegram の状態を更新 · 選択された受信では使用されていません · 期間を使用します · 日付を選択してください · UUID · VPN ユーザー名 · 0 = 無期限 · 0 = 無制限 (単位: GB) · グループの変更は全メンバーに適用されます。新しいインバウンドは使用前にグループに追加してください。 · 利用可能なグループがありません。先にインバウンドをグループに追加してください。 · グループ · メールアドレス · 有効化 · トラフィックリセット · トラフィックをリセットしてもよろしいですか？ · 総トラフィック · 1GBあたりの日数 · 広告タグ · この 1 つのアカウントにタグを設定すると、インバウンド全体が Telegram の中間プロキシ中継を経由します。同じインバウンド上の他のアカウントもこのサーバーから直接出ていき、Xray のルーティングルールはどれにも適用されなくなります。ルーティングを戻すには、ここのすべてのアカウントのタグを外してください。 · @MTProxybot が発行するタグでスポンサーチャンネルを宣伝します。有効にする前に警告を読んでください: このインバウンドのすべてのアカウントで Xray ルーティングが無効になります。 · @MTProxybot が発行する 32 桁の 16 進文字 · パスワード · 保存 · サブスクリプションID · 確定

</details>

<a id="panel-template-81"></a>
<details>
<summary>modals/dns_presets_modal.html</summary>

[web/html/modals/dns_presets_modal.html](web/html/modals/dns_presets_modal.html)

インストール · ファミリー

</details>

<a id="panel-template-82"></a>
<details>
<summary>modals/gre_config_modal.html</summary>

[web/html/modals/gre_config_modal.html](web/html/modals/gre_config_modal.html)

コピー済み · 無効 · ルーターのパブリックIPv4 · この顧客のルーターのパブリックIPv4を入力してください。動的アドレスの場合は空欄にし、保存して設定を再生成します。 · .txtをダウンロード · ゲートウェイ (デフォルト ルート) · アウトバウンドフォーム、ボックスごとに · Linux セットアップ (クリックしてコピー) · MikroTik RouterOS セットアップ (クリックしてコピー) · サーバーアドレス (「リモート」) · トンネルアドレス · GRE ピア スロットはまだ存在しません。クライアント アカウントを編集し、ルーターのパブリック IP を入力するか、動的アドレスの場合は空白のままにして保存します。 · このインバウンドをアウトバウンドとして使用します · /30 ペアではなく、このアカウントのブロックからの /32 · FOUのカプセル化 · FOUポート · GREのセットアップ · IKE バージョン · IPsec ローカル ID · IPsec オプション: 暗号化された GRE とベア GRE の両方が受け入れられます。 · IPsec 事前共有キー · IPsec リモート ID · IPsec が必要です: この顧客からのベア GRE はドロップされます。 · 空白のままにしておきます · 空白のままにすると、両側が同じ値になります · シングルホームホストでは空白のままにします · ローカルアドレス · 外側の TTL はサイドごとであり、一致する必要はありません · ピアトンネルアドレス · サーバーアドレス · このパネルが示すアイデンティティ · リモート サーバーのパブリック アドレスは、このアカウントのピア IP フィールドに属します。動的生の GRE の場合のみ、両方のアドレスを空白のままにしておきます。 FOU には固定ピアが必要です。 · この受信はピアからのあらゆる ID を受け入れます · このインバウンドはどちらかを受け入れます。つまり、両方の動作がオンまたはオフになります。 · このインバウンドはベア GRE を想定しています · この受信はこのピアに FOU を使用していません · この受信にはIKEv2が必要です · このインバウンドの実効 MTU · このパネル、向こう側がそれに達するまで · このピア スロットは固定され、UDP でラップされています · 非暗号化: このトンネルは平文を伝送します。 · 保存

</details>

<a id="panel-template-83"></a>
<details>
<summary>modals/inbound_info_modal.html</summary>

[web/html/modals/inbound_info_modal.html](web/html/modals/inbound_info_modal.html)

コメント · コピー済み · コピー · 消耗済み · 無効 · ドメイン名 · ダウンロード · 有効 · 暗号化 · ホスト · 最終オンライン · なし · 日 · 冷凍 · 外部プロキシ · フロー · IP制限 · IPログ · ログをクリア · アドレス · クライアント · 作成 · 宛先ポート · 詳細情報 · メールアドレス · 有効化 · 有効期限 · ネットワーク · ポート · 宛先アドレス · 総トラフィック · 更新 · 設定 · URL · ジェイソンリンク · キープアライブ · モード · カーネル タンなし · 購読リンク · サブスクリプション URL · Telegram チャットID · IPの読み込みエラー · リンク · セキュリティ設定 · 許可されたIP · 共有キー · 公開鍵 · シークレットキー · パスワード · パス · プロトコル · 残り · セキュリティ · ステータス · 伝送 · 利用状況 · ユーザー名

</details>

<a id="panel-template-84"></a>
<details>
<summary>modals/inbound_modal.html</summary>

[web/html/modals/inbound_modal.html](web/html/modals/inbound_modal.html)

キャンセル · 閉じる · 期間 · アクセス制限 · CA、サーバー証明書、サーバーキーのパスはすべて必須です · CA 証明書とサーバー証明書が必要です · TCP、UDP、または両方を有効にします · 外部プロキシ · アイデンティティ · リスナー · ネットワーク · ポリシー · ポートは 1 ～ 65535 である必要があります · PSK モードには事前共有キーが必要です · 総トラフィック · セキュリティ · このプロトコルはサーバー証明書とキーがないと開始されません · 設定 · スニッフィング · TCP ポートは 1 ～ 65535 である必要があります · TLS-Crypt がオンになっているため、そのキーが必要です · TLS-Crypt がオンになっているため、そのキー パスが必要です · トランスポート設定 · UDP ポートは 1 ～ 65535 である必要があります · この XHTTP の組み合わせはコアが完全に拒否するものです · これを妨げるものは何もありません。 · 少なくとも 1 つの暗号を選択する必要があります · Clash および mihomo クライアントはこの受信を受信しません · とにかく生成する · ポートは 1 ～ 65535 の整数である必要があります · 自己署名証明書 — IKEv2 クライアントの警告 · 自己署名証明書 — Windows SSTP の警告 · CA をマシンの信頼されたルート証明機関ストアにインポートし、レジストリで NoCertRevocationCheck=1 を設定しない限り、組み込みの Windows SSTP クライアントは自己署名証明書を拒否します。ネイティブ Windows クライアントには「証明書を無視する」オプションはありません。実際のユーザーの場合は、ホスト名にバインドされた CA 署名証明書を推奨します。とにかく自己署名証明書を生成しますか? · ネイティブ Windows/iOS/Android IKEv2 クライアントは、生成された CA をデバイスの信頼されたルートにインポートしない限り、自己署名証明書を拒否します。実際のユーザーのホスト名にバインドされた CA 署名証明書を優先します。とにかく自己署名 CA + サーバー証明書を生成しますか? · 確定

</details>

<a id="panel-template-85"></a>
<details>
<summary>modals/membership_info_modal.html</summary>

[web/html/modals/membership_info_modal.html](web/html/modals/membership_info_modal.html)

コピー · 無効 · ダウンロード · 有効化 · 詳細情報 · オフライン · インバウンド別の確定使用量 · このプロトコルでは提供できるものがありません。 · 期限切れ · インバウンド不明の使用量 · この使用量はアカウントの合計に含まれています。インバウンドが不明なため、確定したインバウンド別使用量に一度だけ加算します。 · PDF のエクスポート · TXT のエクスポート · プロトコル · リモート ID · アドレス · パスワード · 伝送 · ユーザー名

</details>

<a id="panel-template-86"></a>
<details>
<summary>modals/nord_modal.html</summary>

[web/html/modals/nord_modal.html](web/html/modals/nord_modal.html)

無効 · 有効 · ログイン · ログアウト · 選択した国のサーバーが見つかりませんでした · NordVPN アウトバウンドが追加されました · NordVPN アウトバウンドが更新されました · アクセストークン · アウトバウンド追加 · すべての都市 · 都市 · 国 · 負荷 · アウトバウンドステータス · 秘密鍵 · サーバー · 設定 · リセット · 保存

</details>

<a id="panel-template-87"></a>
<details>
<summary>modals/prompt_modal.html</summary>

[web/html/modals/prompt_modal.html](web/html/modals/prompt_modal.html)

キャンセル · 確定

</details>

<a id="panel-template-88"></a>
<details>
<summary>modals/qrcode_modal.html</summary>

[web/html/modals/qrcode_modal.html](web/html/modals/qrcode_modal.html)

コピー済み · サブスクリプション設定 · ホストにIPv4を使用

</details>

<a id="panel-template-89"></a>
<details>
<summary>modals/representative_role_modal.html</summary>

[web/html/modals/representative_role_modal.html](web/html/modals/representative_role_modal.html)

すべてのグループを許可 · 許可されたグループ · 代表者の役割 · すべてのユーザー · 作成 · 削除 · 通信量上限に達したら閲覧権限を無効にする · 再販業者を無効にしたらユーザーを切断する · 再販業者の通信量上限に達したらユーザーを切断する · ユーザーごとの最大通信量上限（GB） · 最大ユーザー数 · ユーザーごとの最小通信量上限（GB） · 名前 · 自身のユーザー · 閲覧 · 使用量をリセット · サブスクリプションを取り消します · 編集 · ユーザー管理の権限

</details>

<a id="panel-template-90"></a>
<details>
<summary>modals/reseller_modal.html</summary>

[web/html/modals/reseller_modal.html](web/html/modals/reseller_modal.html)

閉じる · 編集 · 代理店はパネルの使用前に自分の認証アプリを設定する必要があります。この要件を解除しても、設定済みの二要素認証は有効なままです。 · 二要素認証を必須にする · クライアントのアクティビティ · クライアントアカウントの凍結を許可 · 利用可能なグループがありません。先にインバウンドをグループに追加してください。 · 代理店のグループを選択します。グループのインバウンドの変更は自動的に反映されます。割り当て可能なグループは代理店のロールで制限されます。 · グループ · 最小トップアップ (GB) · ダッシュボードを許可 · ダッシュボードはホストマシンの状態を示すページで、カーネル、CPU、ディスク、パブリックIP、パネルの更新などが並びます。いずれもリセラーが扱う情報ではないため、既定では表示されません。これを有効にすると、このリセラーがダッシュボードを開けるようになり、サイドバーにも表示されます。 · 管理の概要 · 概要が読み取り専用であるか、または機能することもできるかどうか。これらのコントロールが存在するページである「概要」を許可する必要があります。それらのすべて (パネル、Xray ボタン、地域ファイルの名前変更) には、再販業者の役割が持たない権限も必要であるため、このスイッチ単独では、再販業者が現在使用できるものは何も表示されないことに注意してください。それはここにあるので、これらのアクションのいずれかが彼らのものになった日に助成金はすでに存在します。 · 有効化 · ニックネーム · パスワード · 現在のパスワードを維持する場合は空欄のままにしてください · このリセラーの残高にGBを追加します。追加分はそのまま販売可能なトラフィックになります。 · 代表者の役割 · すべて選択 · トラフィック残高 · このリセラーがアカウントを作成する元になるGB単位の残高です。10GBのアカウントを作成すると残高から10GB減ります。アカウントを削除したり、そのトラフィックを減らしたりしても、顧客が使わなかった分だけが払い戻されます。 · 無制限 · 残高チェックを行いません。消費量は引き続き記録されるため、後から上限を設定すると、それまでに販売した分も計上されます。 · ユーザー名 · ロールを追加 · まだ役割がありません。まず役割を追加します。 · ロールを選択 · エラーが発生しました · 確定

</details>

<a id="panel-template-91"></a>
<details>
<summary>modals/ssh_config_modal.html</summary>

[web/html/modals/ssh_config_modal.html](web/html/modals/ssh_config_modal.html)

コピー済み · コピー · ダウンロード · 接続の詳細 · このアカウントではまだ SSH 構成を使用できません。 · リンクを共有（スキャンまたはインポート） · sing-box アウトバウンド · SSH 構成 · SSH構成

</details>

<a id="panel-template-92"></a>
<details>
<summary>modals/text_modal.html</summary>

[web/html/modals/text_modal.html](web/html/modals/text_modal.html)

コピー済み · コピー

</details>

<a id="panel-template-93"></a>
<details>
<summary>modals/two_factor_modal.html</summary>

[web/html/modals/two_factor_modal.html](web/html/modals/two_factor_modal.html)

キャンセル · 確認 · コピー済み · 旧パスワード · 1. 認証アプリでこのQRコードをスキャンするか、QRコード近くのトークンをコピーしてアプリに貼り付けます · 2. アプリからコードを入力してください · 二段階認証を設定するには、次の手順を実行してください:

</details>

<a id="panel-template-94"></a>
<details>
<summary>modals/warp_modal.html</summary>

[web/html/modals/warp_modal.html](web/html/modals/warp_modal.html)

作成 · 削除 · 無効 · 有効 · 詳細情報 · 総トラフィック · 秘密鍵 · アカウントの種類 · デバイスが有効です · デバイス ID · デバイスモデル · デバイス名 · キー · ライセンスキー · 役割 · WARP+ データ · WARP/WARP+ ライセンスキー · アクセストークン · アカウント情報 · アウトバウンド追加 · アウトバウンドステータス · 設定 · リセット · 更新 · 利用状況

</details>

<a id="panel-template-95"></a>
<details>
<summary>modals/warp_socks_modal.html</summary>

[web/html/modals/warp_socks_modal.html](web/html/modals/warp_socks_modal.html)

閉じる · Cloudflare WARP を経由するルーティング方法を選択します: · WARP ソックス (公式 WARP-CLI) · SOCKS アウトバウンドを追加 · SOCKS outbound added — Xray now routes through the local WARP proxy. · 公式の Cloudflare warp-cli をサーバーにインストールし、選択したポートで SOCKS5 プロキシ モードで実行します。次に、127.0.0.1:&lt;port&gt; を経由して Xray をルーティングするアウトバウンドを追加します。 · インストールと接続 · SOCKS5 ポート · 再インストール · アンインストール · WARP WireGuard · 成功

</details>

<a id="panel-template-96"></a>
<details>
<summary>modals/wgc_config_modal.html</summary>

[web/html/modals/wgc_config_modal.html](web/html/modals/wgc_config_modal.html)

コピー済み · コピー · ダウンロード · このアカウントではまだ WireGuard 構成を使用できません。 · WireGuard 構成

</details>

<a id="panel-template-97"></a>
<details>
<summary>modals/xray_balancer_modal.html</summary>

[web/html/modals/xray_balancer_modal.html](web/html/modals/xray_balancer_modal.html)

閉じる · フォールバック · 最小負荷 · 最低Ping · ランダム · ラウンドロビン · セレクター · 戦略 · フェイルオーバー · バックアップアウトバウンド · プライマリが正常な間は優先し、障害時は正常なバックアップのうち遅延が最も小さいものを選びます。 · プライマリアウトバウンド · ゲートウェイのフェイルオーバー · 通常の測定回数 · 緊急アウトバウンド · 緊急時の測定回数 · 緊急時の測定間隔 · 通常の測定間隔 · 遅延上限 (ms) · 主アウトバウンド · 分 · 秒 · 順序付き予備アウトバウンド · タグ · 一意のタグ · 確定

</details>

<a id="panel-template-98"></a>
<details>
<summary>modals/xray_dns_modal.html</summary>

[web/html/modals/xray_dns_modal.html](web/html/modals/xray_dns_modal.html)

閉じる · 確認 · ポート · 最終的な質問 · フォールバックをスキップ · キャッシュを無効にする · ドメイン · 期待されるIP · クエリ戦略 · 予期しないIP · アドレス

</details>

<a id="panel-template-99"></a>
<details>
<summary>modals/xray_fakedns_modal.html</summary>

[web/html/modals/xray_fakedns_modal.html](web/html/modals/xray_fakedns_modal.html)

閉じる · 確認 · IPプールサブネット · プールサイズ

</details>

<a id="panel-template-100"></a>
<details>
<summary>modals/xray_outbound_modal.html</summary>

[web/html/modals/xray_outbound_modal.html](web/html/modals/xray_outbound_modal.html)

閉じる · IPsec 事前共有キー · リンクは正常にインポートされました... · リンクが間違っています! · XHTTP オブジェクトは JSON オブジェクトである必要があります · 再接続中 · 接続されました · 認証グループ · 認証モード · PPP 認証 · 4 つのヘッダーをすべて設定するか、何も設定しません。これらは 4 つのパケット タイプをまとめて置き換えるので、部分的なセットはヘッダーの半分を分割します。 · CA 証明書 · CA 証明書のパス · クライアント証明書 · クライアント証明書のパス · 下へ · 接続先 · 追加のディレクティブ · ディレクティブがそのまま追加されました。ここにはインライン キー、tls-auth、または tls-crypt ブロックを決して貼り付けないでください。このフィールドはシークレットとして扱われないため、アウトバウンドをリストできる人なら誰でも読み取ることができます。上記のフィールドを使用します。 · FOU カプセル化 · FOU ポート · IKE バージョン · フォームにインポートされました。確認するまで何も保存されません。 · そのファイルは空です。 · トンネル フォームにフィールドがないため省略されたキー: · ファイルにないため、保存された値が保持されます。 · WireGuard 構成ではありません: オンラインのセクションまたはキー = 値のペアが必要です · WireGuard 構成ではありません。[インターフェイス] PrivateKey も [Peer] PublicKey も持ちません。 · そのファイルを読み取れませんでした。 · 証明書チェックをスキップ · IPsec · IPsec ローカル ID · 鍵となるのはスイッチです。IPsec のないプレーン トンネルの場合は空白のままにします。 · IPsec リモート ID · 保存された秘密を保持するには空白のままにします · キープアライブ (秒) · クライアントキー · クライアントキーのパス · クライアント キーのパスワード · ローカルアドレス · ローカル ID · MPPE 暗号化 · MPPE なしの PPTP はクリアテキスト トンネルです。 MPPE キーは MS-CHAP 交換から取得されるため、これは PAP または CHAP が機能する唯一の設定でもあります。 · このビルドにはドライバーがありません。 · DTLS を無効にする (TLS のみ) · クライアント プロトコル · パスワード · ピア トンネル アドレス · ピア公開鍵 · ポート · 事前共有キー · 秘密鍵 · OpenVPN プロファイル (.ovpn) · トランスポート設定 · HTTP プロキシ · サーバー証明書 EKU が必要です · リモート トラフィック セレクター · サーバーアドレス · サーバー証明書 PIN · 予想されるサーバー ID · SOCKS5 プロキシ · このプロキシ経由で VPN サーバーにダイヤルします。外部接続のみがプロキシされます。出口アドレスは VPN のままです。 UDP プロファイルには、UDP ASSOCIATE を許可するプロキシが必要です。そうでない場合は、プロバイダーの TCP プロファイルを使用します。 · プロキシパスワード · プロキシ ポート · プロキシ ユーザー名 · tls-auth キー · tls-crypt キー · ファイルからの証明書 · TOTP シークレット · トンネルアドレス · 上へ · ユーザー名 · 保存すると削除されます · 確定

</details>

<a id="panel-template-101"></a>
<details>
<summary>modals/xray_reverse_modal.html</summary>

[web/html/modals/xray_reverse_modal.html](web/html/modals/xray_reverse_modal.html)

閉じる · ブリッジ · ドメイン · インターコネクション · ポータル · タグ · タイプ · インバウンド · アウトバウンド · 確定

</details>

<a id="panel-template-102"></a>
<details>
<summary>modals/xray_rule_modal.html</summary>

[web/html/modals/xray_rule_modal.html](web/html/modals/xray_rule_modal.html)

閉じる · ユーザー · ネットワーク · ポート · 名前 · 値 · 属性 · バランサータグ · 例:メールアドレス · インバウンドタグ · アウトバウンドタグ · ソースIP · 送信元ポート · VLESS ルート · balancerTagとoutboundTagは同時に使用できません。同時に使用された場合、outboundTagのみが有効になります。 · ドメイン · カンマ区切りの項目 · プロトコル · 確定

</details>

<a id="panel-template-103"></a>
<details>
<summary>nodes.html</summary>

[web/html/nodes.html](web/html/nodes.html)

キャンセル · 確認 · 削除 · 編集 · 有効化 · 上書きあり · この上書きを保存し、ファイルを書き直してコアを再起動しますか? · セットアップを完了するには再起動が必要です · このカーネルには、L2TP および PPTP に必要な PPP/L2TP モジュールが同梱されていません。セットアップは、これを行うカーネルをインストールし、それをブート デフォルトとして設定しました。 Linux は新規ブートからのみ新しいモジュールをロードするため、完了するには 1 回の再起動が必要です。 · ステップログを表示 · ノードの追加 · ノードのパブリック ドメインまたは IP · ノード エージェントを更新して、ランタイム制御と構成編集を有効にします。 · 変更は選択したノードに適用されます。ファイル全体の上書きは自動生成された設定を置き換えるため、ユーザー追加時に上書きのリセットが必要になる場合があります。VPNサービスを停止しても、管理エージェントの接続は維持されます。 · コア設定 · コマンドがコピーされました · コピーコマンド · このノードで必要なコアのみを選択します。 Xray は、VPN コアが必要とする場合、ルーティング/アカウントの依存関係としてインストールされます。必要なカーネル パッケージにはネットワーク アクセスが必要な場合があります。 · コアの管理 · このノードを削除しますか?まずそのインバウンドを削除します。 · ノードが接続されていません · エラー · ノードを追加し、リモート サーバー上でそのインストール コマンドを実行して、必要なコアをここにインストールします。インバウンドをそのノードに割り当て、同じ顧客アカウントに追加します。 · ノードを接続する前に、HTTPS で中央パネルを開きます。プライベート証明書の場合は、インストーラーの CA ファイル オプションを使用します。 · インストールされていますが、アクティブな受信はありません · ノードのインストールコマンド · インストールに失敗しました · 選択したコアをインストールします · インストールされているコア · インストール中 · 場所の名前 · ドイツ / フランクフルト · このコアの受信ファイルまたは構成ファイルはまだ存在しません。まずインバウンドを作成します。 · 未インストール · 切断/無効化 · 接続されました · リモート サーバー上で root としてこのコマンドを実行します。使い捨てペアリング コードの有効期限は 15 分です。ここでリクエストするまで、VPN コアはインストールされません。 · ノードがリクエストを受信するのを待っています · カーネルの依存関係により、このノードで手動で再起動する必要があります。 · 再接続 · 再起動 · 実行中 · 保存して適用 · すべて選択 · コマンドを選択してコピーします · 共有依存関係は他のコアにサービスを提供する可能性があります。共有依存関係を停止する前に、依存コアを停止してください。 Xray を削除する前に、依存コアを削除してください。 RADIUS および SSH はエージェントに組み込まれています。削除すると、それらの機能が無効になります。 · 開始 · 停止 · 停止しました · ノードとロケーション · コアをアンインストール · このコアを削除しますか?その受信、ユーザー、カウンターは保持されます。影響を受ける VPN 接続は停止します。 · リセット

</details>

<a id="panel-template-104"></a>
<details>
<summary>resellers.html</summary>

[web/html/resellers.html](web/html/resellers.html)

キャンセル · 閉じる · 確認 · 削除 · 無効 · 編集 · 有効 · 読み込み中... · データなし。 · 設定待ち · 二要素認証を必須にする · このアカウントとそのクライアントをごみ箱に移動しますか？ 設定、容量、有効期限は保持されます。 · 二段階認証 · グループ · アカウント · リセラーを追加 · ダッシュボードを許可 · 管理の概要 · 利用可能 · リセラーを削除 · リセラーを削除し、そのアカウントを削除します · このリセラーを削除しますか？この操作は元に戻せません。 · アカウントが影響を受けます。それらをどうするかを選択してください: · リセラーを削除し、アカウントは保持します · アカウントは引き続き機能し、管理者に移動します。再販業者の残高に対してカウントを停止します。 · リセラーを編集 · チャージ · 数量 (GB) · このリセラーの残高にGBを追加します。追加分はそのまま販売可能なトラフィックになります。 · トラフィック残高のチャージ · リセラー · 無制限 · 使用済み · ユーザー名 · ロールを追加 · この未使用のロールを削除しますか? · まだ役割がありません。まず役割を追加します。 · 再販業者のロール

</details>

<a id="panel-template-105"></a>
<details>
<summary>security.html</summary>

[web/html/security.html](web/html/security.html)

無効 · 編集 · 有効 · 二要素認証を必須にする · 管理者により二要素認証が必須になっています。パネルを使用する前に設定してください。必須の間は無効にできません。 · Telegramを開いて連携を確認 · 連携を解除 · Telegram連携リンクを作成 · 未連携 · Telegram · アカウントのセキュリティ · 接続リンクをコピー · 設定を保存しました · Telegramボット設定 · 旧パスワード · 新しいパスワード · 二段階認証 · セキュリティを強化するために追加の認証層を追加します。 · 二段階認証を無効にする · 二段階認証を削除するには、アプリからコードを入力してください。 · 二段階認証を有効にする · ブランド広告 · ブランド名 · サポートに連絡 · 保存 · 🔄 更新 · コード

</details>

<a id="panel-template-106"></a>
<details>
<summary>settings/panel/general.html</summary>

[web/html/settings/panel/general.html](web/html/settings/panel/general.html)

クライアントの自動作成 · クライアントの自動削除 · カンマ区切り。デフォルト: true、1、はい、オン · cron のような文字列、例: @every 1m · デフォルトの有効期限 (日) · デフォルトの制限 IP · デフォルトの合計 (GB) · LDAP 同期を有効にする · 属性が無効を意味する場合に有効にします (例: shadowInactive) · 汎用フラグ属性 (オプション) · 設定されている場合、VLESS フラグをオーバーライドします。例えばshadowInactive · インバウンドタグ · フラグを反転する · LDAP ホスト · LDAP ポート · インバウンドは見つかりませんでした。インバウンドで作成してください。 · 管理するインバウンドを選択してください (/delete を自動作成) · 同期スケジュール · 真実の価値観 · TLS (LDAPS) を使用します。 · ユーザー属性 (ユーザー名/email) · ユーザーフィルター · VLESS フラグ属性 · ブランド名 · ログイン画面、パネル、ブラウザーのタイトルに表示します。空欄の場合は既定の名前を使用します。 · 証明書 · 日付と時刻 · 日付ピッカー · 日付選択カレンダーで有効期限を指定する · 有効期限通知のしきい値 · このしきい値に達した場合、有効期限に関する通知を受け取る（単位：日） · 外部トラフィック · 外部トラフィック情報 · トラフィックの更新ごとに外部 API に通知します。 · 外部トラフィック通知 URI · 言語 · 通知 · ページサイズ · インバウンドテーブルのページサイズを定義します。0を設定すると無効化されます · パネル監視ドメイン · デフォルトで空白の場合、すべてのドメインとIPアドレスを監視する · パネル監視IP · デフォルトではすべてのIPを監視する · パネル監視ポート · 再起動で有効 · パネルURLルートパス · '/'で始まり、'/'で終わる必要があります · パネル証明書秘密鍵ファイルパス · '/'で始まる絶対パスを入力 · パネル証明書公開鍵ファイルパス · 備考モデルと区切り記号 · 備考の例 · セッション期間 · ログイン状態を保持する期間（単位：分） · タイムゾーン · 定時タスクはこのタイムゾーンの時間に従って実行される · トラフィック消耗しきい値 · このしきい値に達した場合、トラフィック消耗に関する通知を受け取る（単位：GB） · 一般設定 · パスワード

</details>

<a id="panel-template-107"></a>
<details>
<summary>settings/panel/security.html</summary>

[web/html/settings/panel/security.html](web/html/settings/panel/security.html)

確認 · 旧パスワード · 新しいパスワード · 新しいユーザー名 · 旧ユーザー名 · 管理者の資格情報 · 二段階認証 · 2FAを有効化 · セキュリティを強化するために追加の認証層を追加します。

</details>

<a id="panel-template-108"></a>
<details>
<summary>settings/panel/service.html</summary>

[web/html/settings/panel/service.html](web/html/settings/panel/service.html)

実行中 · 停止しました · 適用する · 自動更新 · ブート時に開始 · 再起動後にパネルが自動的に開始されるようにサービスを有効にします。 · インストール済み · サービスステータス · systemctl ステータスとユニットのジャーナルのライブ出力。 · デフォルトをロード · サービス名 · パネルの systemd ユニット名 (.service なし)。デフォルト: vpn-ui。 · まだステータスがありません。 · このホストには systemctl (systemd システムではない) がないため、サービスをここで管理できません。 · 起動時 · 今すぐ実行 · サービスをすぐに開始します。現在パネルが同じポート上で手動で実行されている場合は、サービスが引き継ぐことができるように、最初にそのインスタンスを停止 (または再起動) してください。 · ステータス · ユニットの現在の状態。 · サービスユニットファイル · systemd ユニットは /etc/systemd/system/&lt;name&gt;.service に書き込まれます。カスタム オプションが必要な場合は編集し、適用します。 · Systemd サービス

</details>

<a id="panel-template-109"></a>
<details>
<summary>settings/panel/ssl.html</summary>

[web/html/settings/panel/ssl.html](web/html/settings/panel/ssl.html)

キャンセル · これらのサービスは起動時にしか証明書を読まないため、新しいものは再起動でしか反映できません。オフのままなら、自分で次に再起動するまで以前の証明書を使い続けます。 · 試行を消費する前に · Cloudflare API トークン · このゾーンに対する Zone:DNS:Edit と Zone:Zone:Read が必要です。トークンは環境変数として acme.sh に渡され、設定には保存されず、このページに返されることもありません。 · (リーフのみ、発行者なし) · 自動更新 · 発行者 · 残り期間 · 名前 · ニックネーム · コピー · この証明書を削除 · このパネルの外部で管理 · SSL を取得 · 利用者がこのサーバーに接続するアドレスを入力してください。所有の証明方法はこちらで判断し、Let's Encrypt に問い合わせる前にお伝えします。 · 既定 · 次に取得する証明書がどの種類の鍵を持つかです。発行時に決まり、あとから変えるには証明書を取り直すしかありません。 · 秘密鍵がこの証明書と一致しません · 更新では発行時の鍵の種類がそのまま引き継がれるため、この設定が効くのは新しい証明書だけです。 · この証明書に付ける自分用の名前です。証明書が対象とする名前の横に表示されるだけで、それらの代わりになることはありません。 · このサーバーは平文 HTTP で接続されるため、ブラウザーが警告を出します。接続に使うアドレスを入力すれば、Let's Encrypt から無料の証明書を取得します。 · 証明書はまだありません · 更新 · 自己署名 · ステージング証明書。どのクライアントも信頼しません · パネル · サブスクリプション · 対象は 1 階層だけです。app.example.com は対象ですが、api.app.example.com は対象外です。 · ワイルドカードは DNS レコードでしか証明できないため、Cloudflare API トークンが必要です。ポート 80 で行う方法はありません。 · ワイルドカード証明書について · トークンにはこのゾーンに対する Zone:DNS:Edit と Zone:Zone:Read が必要です。さらに、ゾーンが Cloudflare で有効、つまりネームサーバーが Cloudflare を指している必要があります。

</details>

<a id="panel-template-110"></a>
<details>
<summary>settings/panel/subscription/general.html</summary>

[web/html/settings/panel/subscription/general.html](web/html/settings/panel/subscription/general.html)

Clash / Mihomo サブスクリプション · 直接 Clash および Mihomo YAML サブスクリプションを有効にします。 · JSON サブスクリプション · 証明書 · 情報 · 間隔 · お知らせ · VPNクライアントに表示されるお知らせのテキスト · 公開鍵パス · サブスクリプションサービスで使用する公開鍵ファイルのパス（'/'で始まる） · 監視ドメイン · サブスクリプションサービスが監視するドメイン（空白にするとすべてのドメインとIPを監視） · サブスクリプションサービスを有効にする · サブスクリプションサービス機能を有効にする · ルーティングを有効化 · VPNクライアントでルーティングを有効にするためのグローバル設定。(Happのみ) · エンコード · サブスクリプションサービスが返す内容をBase64エンコードする · JSON サブスクリプションのエンドポイントを個別に有効/無効にする。 · 秘密鍵パス · サブスクリプションサービスで使用する秘密鍵ファイルのパス（'/'で始まる） · 監視IP · サブスクリプションサービスが監視するIPアドレス（空白にするとすべてのIPを監視） · URIパス · サブスクリプションサービスで使用するURIパス（'/'で始まり、'/'で終わる） · 監視ポート · サブスクリプションサービスが監視するポート番号（使用されていないポートである必要があります） · プロフィールURL · VPNクライアントに表示されるWebサイトへのリンク · ルーティングルール · VPNクライアントのグローバルルーティングルール。(Happのみ) · 利用情報を表示 · クライアントアプリで残りのトラフィックと日付情報を表示する · サポートURL · VPNクライアントに表示されるテクニカルサポートへのリンク · サブスクリプションタイトル · VPNクライアントに表示されるタイトル · リバースプロキシURI · プロキシ後ろのサブスクリプションURLのURIパスに使用する · 更新間隔 · クライアントアプリケーションでサブスクリプションURLの更新間隔（単位：時間） · 高度な設定 · 基本設定 · 一般設定

</details>

<a id="panel-template-111"></a>
<details>
<summary>settings/panel/subscription/json.html</summary>

[web/html/settings/panel/subscription/json.html](web/html/settings/panel/subscription/json.html)

種類 · 間隔 · ノイズを追加する · 同時実行性 · 遅延 (ミリ秒) · 長さ · 騒音 · パケット · 削除 · xudp 同時実行性 · 直接接続 · 特定の国のドメインまたはIP範囲に直接接続する · フラグメント · TLS helloパケットのフラグメントを有効にする · 設定 · マルチプレクサ · 確立されたストリーム内で複数の独立したストリームを伝送する · マルチプレクサ設定 · Noisesを有効にする · URIパス · サブスクリプションサービスで使用するURIパス（'/'で始まり、'/'で終わる） · リバースプロキシURI · プロキシ後ろのサブスクリプションURLのURIパスに使用する · 直接ドメイン · 直接IP · 一般設定

</details>

<a id="panel-template-112"></a>
<details>
<summary>settings/panel/subscription/subpage.html</summary>

[web/html/settings/panel/subscription/subpage.html](web/html/settings/panel/subscription/subpage.html)

コピー · 速度制限が有効 · しきい値到達後のダウンロード · しきい値に未到達 · 通信量のしきい値 · 公平利用 · しきい値到達後のアップロード · ホスト · 最終オンライン · パネル設定 · サブスクリプション用アプリのダウンロード · 認証情報 · ネイティブVPNの接続情報 · 自動更新 · 自動更新回数の上限 · 実行済みの更新回数 · 契約期間（日） · ポート · 言語 · サブスクリプション設定 · パスワード · 残り · 有効 · 設定ファイル · ダウンロード · 有効期限 · 無効 · 期限なし · ステータス · サブスクリプションID · サブスクリプション情報 · 合計クォータ · 無制限 · アップロード · 利用状況 · ユーザー名

</details>

<a id="panel-template-113"></a>
<details>
<summary>settings/panel/telegram.html</summary>

[web/html/settings/panel/telegram.html](web/html/settings/panel/telegram.html)

メッセージ配信レポート · Telegram連携リンクを作成 · メッセージの一斉送信 · 個別メッセージの送信 · 権限 · 通知 · プロキシとサーバー · Telegram APIサーバー · 使用するTelegram APIサーバー。空白の場合はデフォルトサーバーを使用する · Telegramボットを有効にする · Telegramボット機能を有効にする · Telegram Botの言語 · 管理者チャットID · Telegram管理者チャットID（複数の場合はカンマで区切る）@userinfobotで取得するか、ボットで'/id'コマンドを使用して取得する · 通知時間 · 定期的なTelegramボット通知時間を設定する（crontab時間形式を使用） · Xray アウトバウンド · SOCKS5プロキシ · SOCKS5 プロキシまたは選択した Xray アウトバウンド経由で Telegram に接続します。保存後にパネルを再起動してください。 · crontab の詳細設定 · 毎日午前0時 · 毎日の時刻を指定（パネルのタイムゾーン） · 毎時 · 毎月1日の午前0時 · 6時間ごと · 12時間ごと · 毎週日曜日の午前0時 · Telegramボットトークン · '@BotFather'から取得したTelegramボットトークン · ブランド広告 · ブランド名 · 残り有効期間の警告（日） · データベースバックアップ · レポート付きのデータベースバックアップファイルを送信 · CPU負荷通知しきい値 · CPU負荷がこのしきい値を超えた場合、通知を受け取る（単位：%） · ログイン通知 · 誰かがパネルにログインしようとしたときに、ユーザー名、IPアドレス、時間を表示する · 残り通信量の警告（GB） · サポートに連絡 · 顧客の連絡先となる Telegram ユーザー名です。空欄にするとメッセージに表示されません。 · 一般設定

</details>

<a id="panel-template-114"></a>
<details>
<summary>settings/xray/advanced.html</summary>

[web/html/settings/xray/advanced.html](web/html/settings/xray/advanced.html)

インバウンドルール · アウトバウンドルール · ルーティングルール · 高度なXray設定テンプレート · 最終的なXray設定ファイルはこのテンプレートに基づいて生成されます · すべて · ノードの最終設定 · ノードのインバウンドを含む実行時設定は読み取り専用です。設定はテンプレートとインバウンドのフォームで編集してください。 · 実行時ファイルがないか、表示上限を超えています。ノードエージェントを更新し、Xrayの起動後に再読み込みしてください。

</details>

<a id="panel-template-115"></a>
<details>
<summary>settings/xray/balancers.html</summary>

[web/html/settings/xray/balancers.html](web/html/settings/xray/balancers.html)

確認 · 削除 · 編集 · 追加されたバランサーはありません。 · バースト天文台 · 最小負荷 · 最低Ping · 天文台 · ランダム · ラウンドロビン · 負荷分散追加 · フェイルオーバー · ゲートウェイのフェイルオーバー · リセット

</details>

<a id="panel-template-116"></a>
<details>
<summary>settings/xray/basics.html</summary>

[web/html/settings/xray/basics.html](web/html/settings/xray/basics.html)

空の · デフォルト設定にリセット · Freedom プロトコル戦略 · Freedomプロトコル内のネットワークの出力戦略を設定する · ルーティングドメイン戦略設定 · DNS解決の全体的なルーティング戦略を設定する · BitTorrent プロトコルをブロック · アクセスログ · アクセスログのファイルパス。特殊値 'none' はアクセスログを無効にします · 基本ルーティング · これらのオプションは、特定のプロトコルやウェブサイトへのユーザー接続をブロックします · これらのオプションにより、特定のリクエスト元の国に基づいてトラフィックをブロックします。 · ドメインをブロック · IPをブロック · 直接接続により、特定のトラフィックが他のサーバーを経由しないようにします。 · 直接ドメイン · 直接IP · DNS ログ · DNSクエリのログを有効にするかどうか · エラーログ · エラーログのファイルパス。特殊値 'none' はエラーログを無効にします · 一般設定 · これらのオプションは一般設定を決定します · IPv4 ルーティング · このオプションはIPv4のみを介してターゲットドメインへルーティングします · ログ · ログはサーバーのパフォーマンスに影響を与える可能性があるため、必要な場合にのみ有効にすることをお勧めします · ログレベル · エラーログのレベルを指定し、記録する情報を示します · アドレスをマスク · IPアドレスをマスクし、有効にするとログに表示されるIPアドレスを自動的に置き換えます · NordVPN ルーティング · NordVPN · アウトバウンドテスト URL · アウトバウンド接続テストに使用する URL。既定値 · 統計 · インバウンドダウンロード統計 · すべてのインバウンドプロキシのダウンストリームトラフィックの統計収集を有効にします。 · インバウンドアップロード統計 · すべてのインバウンドプロキシのアップストリームトラフィックの統計収集を有効にします。 · アウトバウンドダウンロード統計 · すべてのアウトバウンドプロキシのダウンストリームトラフィックの統計収集を有効にします。 · VPN トンネルの送信がアップしているため、ロックオンされています: トンネルにはこれらのカウンターが必要なので、パネルは構築する構成で両方を有効にします。カウンタはグローバルであるため、「直接」およびすべての手書きのアウトバウンドもカウントされます。この設定を元に戻すには、トンネルを削除します。 · アウトバウンドアップロード統計 · すべてのアウトバウンドプロキシのアップストリームトラフィックの統計収集を有効にします。 · WARP ルーティング · 注意：これらのオプションを使用する前に、パネルのGitHubの手順に従って、サーバーにsocks5プロキシモードでWARPをインストールしてください。WARPはCloudflareサーバー経由でトラフィックをウェブサイトにルーティングします。

</details>

<a id="panel-template-117"></a>
<details>
<summary>settings/xray/dns.html</summary>

[web/html/settings/xray/dns.html](web/html/settings/xray/dns.html)

確認 · 削除 · 編集 · 追加されたDNSサーバーはありません。 · 追加されたFake DNSサーバーはありません。 · サーバー追加 · クライアントIP · DNSクエリ中に指定されたIPの位置をサーバーに通知するために使用されます · キャッシュを無効にする · DNSキャッシュを無効にします · フォールバックを無効にする · フォールバックDNSクエリを無効にします · 一致した場合にフォールバックを無効にする · DNSサーバーの一致するドメインリストにヒットした場合、フォールバックDNSクエリを無効にします · DNSを有効にする · 組み込みDNSサーバーを有効にする · 並列クエリを有効にする · 複数のサーバーへの並列DNSクエリを有効にして、より高速な解決を実現 · クエリ戦略 · ドメイン名解決の全体的な戦略 · DNSインバウンドタグ · このタグはルーティングルールでインバウンドタグとして使用できます · システムのHostsを使用 · インストール済みシステムのhostsファイルを使用する · フェイクDNS追加 · 一般設定 · リセット

</details>

<a id="panel-template-118"></a>
<details>
<summary>settings/xray/outbounds.html</summary>

[web/html/settings/xray/outbounds.html](web/html/settings/xray/outbounds.html)

キャンセル · 確認 · 削除 · 編集 · 失敗 · トラフィックリセット · トラフィックをリセットしてもよろしいですか？ · アウトバウンドルール · アウトバウンド追加 · NordVPN · テスト · このアウトバウンドのトラフィック数値は存在しません。[基本] タブの [アウトバウンド アップロード] スイッチと [ダウンロード統計] スイッチが両方ともオフになっているため、コアはアウトバウンド バイトをまったくカウントしません。これはゼロの測定値ではありません。 · 下へ · 上へ · 最初 · リセット

</details>

<a id="panel-template-119"></a>
<details>
<summary>settings/xray/reverse.html</summary>

[web/html/settings/xray/reverse.html](web/html/settings/xray/reverse.html)

確認 · 削除 · 編集 · 追加されたリバースプロキシはありません。 · リバース追加 · リセット

</details>

<a id="panel-template-120"></a>
<details>
<summary>settings/xray/routing.html</summary>

[web/html/settings/xray/routing.html](web/html/settings/xray/routing.html)

削除 · 編集 · ネットワーク · ポート · バランサータグ · ソース IP · 送信元ポート · VLESS ルート · ドメイン · ルール追加 · 下へ · 最初 · 最後 · 上へ · プロトコル

</details>

<a id="panel-template-121"></a>
<details>
<summary>settings.html</summary>

[web/html/settings.html](web/html/settings.html)

キャンセル · コピー済み · 読み込み中... · パネル設定 · ステップログを非表示にする · ステップログを表示 · Telegramボット設定 · ここでのすべての変更は、保存してパネルを再起動する必要があります · 一般 · パネル再起動 · パネルを再起動してもよろしいですか？再起動後にパネルにアクセスできない場合は、サーバーでパネルログを確認してください · 保存 · 管理者の認証情報を変更するには、アプリケーションからコードを入力してください。 · 認証情報の変更 · 二段階認証を無効にする · 二段階認証を削除するには、アプリからコードを入力してください。 · 二段階認証を有効にする · セキュリティ設定 · Systemd サービス · 次のサービスも再起動する (接続中の利用者は切断されます): · 他 {n} 件の名前 · 進行状況 · 証明書 {name} と、その下に保存されたすべてのバージョンを削除しますか？元に戻せません。 · 保存されている全バージョンごと削除します。まだ使われている間は拒否されます。 · 期限切れ · SSL を取得 · あと{days}日で期限切れです · 今日で期限切れです · 明日で期限切れです · あと{days}日有効です · Let's Encrypt は同一の名前の組み合わせについて 7 日あたり 5 枚までしか発行できず、失敗した試行も数に入ります。 · RSA より小さく高速です。現行のクライアントはすべて扱えますが、非常に古いものは扱えないことがあります。 · P-256 より大きい曲線です。遅く、対応するクライアントも少なくなります。 · SSTP や IKEv2 を使う古い Windows クライアントを含め、すべてで動作します。特に理由がなければこれを選んでください。 · 互換性は RSA 2048 と同じですが、ハンドシェイクが遅くなり、現在のところ実質的な安全性の向上はありません。 · 鍵アルゴリズム · 処理の記録 · ホスト名または IP アドレス · ニックネームを追加 · ニックネームを変更 · 見分けるのに役立つものなら何でも · ニックネーム · 更新 · 更新は Let's Encrypt と協調して行われ、すべての制限が免除されるため、何も消費しません。 · 今すぐ更新 · 最初に発行したときと同じ方法で証明書を置き換えるため、選び直すものはありません。 · 完了しました · うまくいきませんでした · 証明書を取得しています · 証明書を更新しています · ログを表示 · まだ記録はありません · 証明書クライアントを準備中 · 今週の残り発行枚数を確認中 · Cloudflare トークンを確認中 · このサーバーの時刻を確認中 · Let's Encrypt に証明書を要求中 · このサーバーに必要なものを確認中 · 既存の証明書を確認中 · 最近の試行を確認中 · 証明書をディスクに書き込み中 · ポート 80 が空いているか確認中 · {name} がこのサーバーを指しているか確認中 · 指定された名前を確認中 · パネル · サブスクリプション · 新しい証明書の提供を開始しました。 · {target} でこの証明書の提供を停止しますか？ · 次回の再起動後、そのリスナーは平文 HTTP に戻り、ブラウザーが警告を出します。今すぐ切断されるものはありません。 · {apex} も追加する · {apex} 自体は対象に含まれません。ワイルドカードはラベル 1 つ分にしか一致しないため、app.{apex} は対象ですが {apex} は対象外です。 · {apex} も一覧に含まれているため、そのままの名前とサブドメインの両方が対象です。 · SSL マネージャー · サブスクリプション設定 · 一部の設定は脆弱です。潜在的な脆弱性を防ぐために、セキュリティプロトコルを強化することをお勧めします。 · デフォルトのポートにはセキュリティリスクがあります。ランダムなポートまたは特定のポートを設定してください。 · デフォルトのURIパスは安全ではありません。複雑なURIパスを設定してください。 · セキュアな接続がありません。データ保護のためにTLS証明書をインストールしてください。 · JSONサブスクリプションのデフォルトURIパスは安全ではありません。複雑なURIパスを設定してください。 · サブスクリプションのデフォルトURIパスは安全ではありません。複雑なURIパスを設定してください。 · セキュリティアラート · 確定 · 信頼済みデバイス

</details>

<a id="panel-template-122"></a>
<details>
<summary>xray.html</summary>

[web/html/xray.html](web/html/xray.html)

読み込み中... · Xray設定 · 更新 · クライアント · ネットワーク · ポート · トラフィック · （カスタム） · Xrayの実行中にエラーが発生しました · すべての広告 · プライベートIP · VLESSルート · コア設定 · このコアの受信ファイルまたは構成ファイルはまだ存在しません。まずインバウンドを作成します。 · 切断/無効化 · ノードがリクエストを受信するのを待っています · ノードとロケーション · ここでのすべての変更は、保存してパネルを再起動する必要があります · 負荷分散 · アウトバウンドルール · ルーティングルール · 高度な設定 · 負荷分散追加 · セレクター · 戦略 · 負荷分散編集 · 削除する前に、このアウトバウンドをゲートウェイから外してください。 · タグ · 基本設定 · サーバー追加 · DNSテンプレート · ドメイン · サーバー編集 · 期待されるIP · フェイクDNS追加 · フェイクDNS編集 · IPプールサブネット · プールサイズ · アウトバウンド追加 · リバース追加 · アドレス · アウトバウンド編集 · リバース編集 · リバース · テスト · アウトバウンドのテストに失敗しました · テスト失敗 · テスト結果 · テスト成功 · カウントされません · タイプ · Xray 再起動 · ルール追加 · 宛先アドレス · ルール編集 · インバウンド · 情報 · アウトバウンド · ソース · 保存 · プロトコル · 今後表示しない · この接続は安全ではありません。TLSを有効にしてデータ保護を行うまで、機密情報を入力しないでください。 · セキュリティアラート · エラーが発生しました · 確定

</details>

</details>
