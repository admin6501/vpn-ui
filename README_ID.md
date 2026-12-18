# VPN-UI v1.0.0 — Rilis stabil pertama

[English](README.md) | [فارسی](README_FA.md) | [العربية](README_AR.md) | [Español](README_ES.md) | [Bahasa Indonesia](README_ID.md) | [日本語](README_JA.md) | [Português (Brasil)](README_PT_BR.md) | [Русский](README_RU.md) | [Türkçe](README_TR.md) | [Українська](README_UK.md) | [Tiếng Việt](README_VI.md) | [简体中文](README_ZH.md) | [繁體中文](README_ZH_TW.md)

[**Referensi opsi panel**](#panel-options)

VPN-UI adalah panel manajemen VPN multi-protokol. **v1.0.0 adalah rilis stabil pertama dari fork ini.** Sumber, penginstal, dan pembaruan berasal dari [admin6501/vpn-ui](https://github.com/admin6501/vpn-ui), berdasarkan [Sir-MmD/vpn-ui](https://github.com/Sir-MmD/vpn-ui) dan [3X-UI](https://github.com/MHSanaei/3x-ui).

## Tiga belas bahasa

Panel, halaman browser berlangganan, bot Telegram bawaan, dan kontrol UI bersama mendukung bahasa Inggris, Persia, Arab, Spanyol, Indonesia, Jepang, Portugis Brasil, Rusia, Turki, Ukraina, Vietnam, China Sederhana, dan China Tradisional. Pilih bahasa web di pemilih bahasa; konfigurasikan bahasa bot di pengaturan Telegram. Bot menggunakan bahasa yang dikonfigurasi, bukan preferensi otomatis terpisah untuk setiap obrolan Telegram.

Permintaan web mempertahankan bahasanya sendiri, termasuk panel bersamaan dan permintaan berlangganan. Varian regional menentukan lokal yang didukung. Dialog, kalender, dan penomoran halaman menggunakan bahasa yang dipilih. Pengidentifikasi protokol, kunci konfigurasi, nama perintah, dan keluaran diagnostik mempertahankan sintaksis aslinya. Pemasang terminal menggunakan bahasa Inggris; wizard migrasi menawarkan bahasa Persia dan Inggris. Lihat [docs/TRANSLATIONS.md](#guide-docs-translations-md).

## Protokol dan inti

| Waktu proses | Protokol dan implementasi |
| --- | --- |
| X-ray yang dibundel | VLESS, VMess, Trojan, Shadowsocks, Hysteria2, AnyTLS, TUIC, NaiveProxy, WireGuard |
| Backend VPN portabel | OpenVPN (TCP/UDP), OpenConnect (ocserv), L2TP, PPTP, SSTP dan IKEv2 |
| Terowongan kernel | WireGuard (`wg-c`), AmneziaWG (`awg`) dan GRE, dengan IPsec atau FOU opsional jika didukung |
| Relai bawaan | Proksi MTProto dan proksi SSH dengan otentikasi per akun |

IPsec dapat dipilih dalam instalasi inti dan juga merupakan ketergantungan bersama dari L2TP/IKEv2. Ketergantungan yang diperlukan dipertahankan sementara inti lain yang terinstal membutuhkannya. Kernel WireGuard dan Xray WireGuard asli adalah implementasi yang berbeda. Fitur SSH bawaan meneruskan lalu lintas VPN; itu tidak menyediakan shell root.

Biner lengkap mencakup backend portabel, inti Xray yang ditambal, klien ACME dan enam file geodata: base, geoip/geosite Iran dan Rusia. Paket OS, modul kernel, header kernel, dan DKMS tetap menjadi persyaratan host. Halaman Inti menunjukkan kemajuan instalasi, prasyarat yang hilang, dan status layanan sebenarnya. GRE biasa tidak terenkripsi kecuali IPsec diaktifkan; PPTP adalah protokol lama. Lihat [docs/ARCHITECTURE.md](#guide-docs-architecture-md).

## Pengguna, grup, dan langganan

Kelola pelanggan di **Pengguna**, infrastruktur di **Masuk**, dan tugas masuk yang dapat digunakan kembali di **Grup**. Satu akun dapat menggunakan beberapa inbound dan lokasi yang kompatibel dengan kuota dan langganan bersama. Perubahan grup memperbarui tugas tanpa mengganti kredensial akun. Peralihan keanggotaan individual dan peralihan akun global tetap terpisah.

Batas lalu lintas disimpan dalam byte meskipun nama bidang API `totalGB`. Akun dengan batas lalu lintas nol tidak terbatas dalam lalu lintas; berakhirnya angka nol berarti waktu yang tidak terbatas. Rencana mulai tertunda dimulai pada penggunaan pertama. Total ikhtisar menghitung akun unik, bukan satu pengguna untuk setiap keanggotaan. Berbagi ID langganan antar akun yang berbeda akan memublikasikan konfigurasinya bersama-sama; itu tidak menggabungkan identitas mereka atau mengubah batasan terpisah menjadi satu kuota akun bersama.

Inti yang dibundel mengatribusikan penggunaan baru ke sumbernya yang masuk. Info Akun menunjukkan saham terukur dan sisa historis yang tidak diatribusikan secara terpisah. Peningkatan versi mempertahankan penggunaan yang sudah ada; catatan lama yang hanya berisi akun tidak dapat membuat ulang pemisahan historis. Titik akhir Proksi Eksternal digunakan secara konsisten dalam ekspor akun/konfigurasi. Profil OpenVPN dan file rekan WireGuard dapat diunduh dari tampilan konfigurasi yang sesuai.

### Perbarui, setel ulang lalu lintas, dan bekukan

**Pengguna → menu tiga titik klien → Perpanjang** menghapus unggahan/unduhan saat ini di seluruh keanggotaannya, memulai durasi paket penuh dari sekarang dan mengaktifkan akun. Paket khusus lalu lintas, hanya waktu, gabungan, dan tidak terbatas didukung. Kuota, kata sandi, UUID, ID langganan, kunci perangkat, alamat rekan, dan akses masuk tetap tidak berubah. Durasi warisan yang tidak diketahui menanyakan jumlah hari sekali dan mengingatnya.

**Setel ulang lalu lintas** menghapus penggunaan saat ini tanpa memulai ulang masa berlakunya atau mengaktifkan akun yang dinonaktifkan secara manual. **Bekukan** menjeda hari-hari yang tersisa; pencairan akan mengembalikan sisanya. Perpanjangan menggunakan durasi paket penuh yang tercatat. Penghitungan seumur hidup dan penghitung node kumulatif dipertahankan. Batasan perwakilan dan keanggotaan penyandang disabilitas masih berlaku. Lihat [docs/CLIENT-RENEWAL.md](#guide-docs-client-renewal-md) dan [docs/PANEL-GUIDE.md](#guide-docs-panel-guide-md).

### Batas kecepatan dan akses

Pengabaian unduh/unggah menerima KB/dtk, MB/dtk, atau Mbps. Kosong mewarisi pengaturan masuk; nol berarti tidak terbatas ke arah itu. Penyimpanan menggunakan 1024-byte KB/s, sedangkan Mbps berarti megabit desimal. MB/dtk UI menggunakan byte berbasis 1024: **3 MB/s = 24 Mib/s ≈ 25.17 Mbps**. Nilai kecepatan dibulatkan menjadi setidaknya 1 KB/s bila positif.

Batas IP Sumber menghitung alamat yang terlihat, bukan perangkat fisik di balik satu NAT. Batas sesi dan rekan bergantung pada protokol. WireGuard/AmneziaWG mengeluarkan konfigurasi perangkat terpisah. Batasan yang didukung ditampilkan di setiap formulir; batas sesi/IP node bersifat lokal untuk setiap node.

## Pengurus dan perwakilan

Administrator awal adalah pemilik panel yang dilindungi. Peran administrator dan hibah khusus menentukan operasi; tugas grup/masuk menentukan cakupannya. Basis data yang sensitif terhadap pemilik, autentikasi, dan operasi yang dapat dieksekusi mempertahankan perlindungan terpisah. Hibah pengaturan panel eksplisit membuka halaman lengkap pengaturan yang diizinkan, termasuk Telegram, LDAP, sertifikat, dan pengaturan layanan.

Akun perwakilan baru menggunakan akuntansi berbasis konsumsi dan peran tercakup. Akun prabayar yang ada mempertahankan aturan penagihannya sendiri. Hibah pembaruan, penghapusan, dan pengaturan ulang penggunaan bersifat terpisah. Perpanjangan manual memerlukan izin pembaruan dan pengaturan ulang dengan cakupan yang lebih sempit. Transfer kepemilikan mempertahankan kredensial pelanggan dan dibatasi untuk pemilik yang memenuhi syarat. Perwakilan yang jatahnya habis tetap tunduk pada kebijakan pemutusan yang dikonfigurasi.

Setiap akun yang masuk dapat mengelola pengautentikasinya sendiri di **Keamanan akun**. Pendaftaran memerlukan kata sandi saat ini dan kode satu kali yang valid. Manajer dapat mewajibkan pendaftaran dua faktor untuk perwakilan; pendaftaran yang tertunda hanya mengizinkan keamanan akun dan logout. Rahasia dan tautan berlangganan harus diperlakukan sebagai kredensial.

## Node multi-lokasi

Satu panel pusat mengelola agen lokasi khusus melalui HTTPS terverifikasi keluar. Sebuah node dipasangkan dengan satu panel. Instal agen pada server lokasi terpisah, lalu pilih inti yang diperlukan dalam dialog Inti simpul; instalasi agen awal tidak mengaktifkan inti VPN. Delegasikan pengelolaan node dengan **Kelola node dan lokasi**. Perwakilan tidak dapat memperoleh hibah infrastruktur ini.

Jajak pendapat agen dan halaman Node yang terlihat disegarkan setiap detik. Diagnostik host diperbarui secara terpisah, biasanya setiap lima detik. Snapshot yang tidak diubah menghindari penulisan ulang tabel klien; konfigurasi yang diubah merekonsiliasi inti yang terpengaruh. Instalasi/penghapusan inti, kontrol runtime dan pengeditan konfigurasi menunjukkan kemajuan dan pengakuan yang terus-menerus.

Akun mempertahankan satu kuota pusat dan langganan di seluruh lokasi. Laporan kumulatif yang diterima tidak ditagih dua kali. Perubahan menyebar secara asinkron; lalu lintas dalam penerbangan dan lokasi simultan dapat melebihi kuota untuk sementara waktu. Data node online menjadi basi setelah 35 detik. Kehilangan sewa pengelolaan selama 90 detik menghentikan bidang data VPN sambil mempertahankan penghitung; layanan pemulihan snapshot baru yang valid. Lihat [docs/NODES.md](#guide-docs-nodes-md) dan [docs/NODES.fa.md](#guide-docs-nodes-md).

## Persyaratan sistem

Linux amd64 (x86-64) atau arm64 (aarch64), akses root, Bash, dan sistem systemd yang sedang berjalan diperlukan. Ubuntu 24.04 dan Debian 12/13 adalah target penerapan yang direkomendasikan. Hak istimewa jaringan host dan modul khusus protokol masih diperlukan. Instalasi panel yang berhasil tidak mensertifikasi setiap protokol di setiap distribusi, kernel, atau VPS. Lihat [tabel.md](#guide-table-md).

Direktori instalasi standar adalah `/opt/vpn-ui`. Eksekusi yang diinstal menyimpan nama kompatibilitas `/opt/vpn-ui/vpn-ui-amd64` pada kedua arsitektur. Nama file inti yang dibundel mengikuti arsitektur sebenarnya. Node menggunakan `/opt/vpn-ui-node` dan layanan systemd miliknya sendiri.

## Instal atau perbarui secara online

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/deploy.sh -o deploy.sh
sudo bash deploy.sh
```

Perintah yang sama memperbarui instalasi standar yang ada sambil mempertahankan database dan pengaturan loginnya. Cadangkan dulu. Instalasi baru mencetak kredensial acak, port dan jalur web. Buka URL yang tepat dengan skema HTTP/HTTPS yang dicetak dan ganti alamat pendengar seperti `0.0.0.0` dengan alamat server yang dapat dijangkau. Instalasi baru menggunakan HTTP hingga TLS dikonfigurasi.

Untuk node berpasangan yang sudah ada, unduh dan jalankan penginstalnya; pilih instal/perbarui dari menu. Pasangan dan penghitung yang ada dipertahankan:

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/install-node.sh -o install-node.sh
sudo bash install-node.sh
```

Node baru harus menggunakan perintah pemasangan yang dihasilkan di panel pusat. Menu simpul juga menyediakan status, mulai, berhenti, mulai ulang, log terkini, dan penghapusan yang dikonfirmasi. `--install` mempertahankan jalur pembaruan non-menu langsung. Lihat [manajemen-cli-plan.md](#guide-management-cli-plan-md).

## Instalasi dan pembaruan offline

Unduh biner yang cocok dengan arsitektur, `install-offline.sh` dan `SHA256SUMS` dari [rilis stabil](https://github.com/admin6501/vpn-ui/releases/tag/v1.0.0). Transfer bersama-sama dan verifikasi file yang tersedia sebelum instalasi:

```bash
sha256sum --ignore-missing -c SHA256SUMS
sudo bash install-offline.sh ./vpn-ui-amd64
# ARM64: sudo bash install-offline.sh ./vpn-ui-arm64
```

Pertanyaan prasyarat opsional yang tepat defaultnya adalah **Tidak**, termasuk EOF. Tidak ada instalasi panel yang tetap lokal; Ya, memerlukan repositori apt yang dapat dijangkau. kegagalan apt dilaporkan dan instalasi lokal dilanjutkan. Pra-instal atau transfer paket OS dan modul kernel yang diperlukan secara terpisah. Pembaruan mempertahankan database, kredensial, dan pengaturan TLS serta menyimpan cadangan rollback pribadi.

Penginstal mencatat `VPNUI_OFFLINE=1`, menonaktifkan pengunduhan paket otomatis, pencarian IP publik, dan pembaruan geodata. Lalu lintas VPN masih berfungsi; pembaruan manual, penerbitan/perpanjangan WARP dan ACME masih membutuhkan internet. Untuk instalasi node offline gunakan biner node yang cocok dan `install-node.sh` dengan opsi pemasangannya. Lihat [docs/OFFLINE-INSTALL.md](#guide-docs-offline-install-md).

## Migrasi cadangan PasarGuard

Instal panel tujuan yang kompatibel terlebih dahulu. Akun VPN dan masuknya harus kosong; pengaturan panel web/TLS yang ada dipertahankan. Jalankan:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/migration/install.sh)
```

Pilih bahasa Persia atau Inggris dan berikan jalur ZIP cadangan absolut. Paket migrasi berisi skrip dan konfigurasi, bukan biner panel lainnya. Python 3 dan unzip diperlukan. Untuk konversi offline, transfer dan ekstrak `vpn-ui-auto-migration.zip`, lalu jalankan `migrate.sh` langsung dengan jalur cadangan.

Identitas akun yang didukung, kepemilikan administrator, grup/penugasan, host, hash kata sandi, dan metadata kompatibilitas langganan diimpor. Gunakan kata sandi administrator sebelumnya; hash tidak dapat mengungkapkan kata sandi teks biasa. Node PasarGuard tidak diimpor. Domain/IP yang diubah memerlukan pembaruan alamat basis langganan dan pemeriksaan titik akhir yang diekspor. Tinjau konfigurasi yang dikonversi dan uji protokol yang sebenarnya Anda gunakan. Lihat [migration/INSTALL-MIGRATION.fa.md](#guide-migration-install-migration-fa-md).

## Operasi, pencadangan, dan pemulihan

```bash
sudo vpn-ui
systemctl status vpn-ui --no-pager
journalctl -u vpn-ui -n 100 --no-pager
```

Gunakan detail login pribadi yang dicetak atau menu manajemen untuk memulihkan akses. Hentikan layanan sebelum menyalin file SQLite dan pertahankan sidecar WAL/SHM, atau buat cadangan SQLite yang konsisten. Pertahankan materi TLS, penggantian layanan, dan database node dengan aman. Penyetelan ulang atau pembaruan lalu lintas bukanlah pemulihan basis data. Copot pemasangan menghapus data; periksa konfirmasinya sebelum melanjutkan. Lihat [accounts-upgrade-guide.md](#guide-accounts-upgrade-guide-md) dan [SECURITY.md](#guide-security-md).

## Lepaskan aset

| Mengajukan | Tujuan |
| --- | --- |
| `vpn-ui-amd64` | Panel tengah penuh untuk Linux x86-64 |
| `vpn-ui-arm64` | Panel pusat penuh untuk Linux aarch64 |
| `vpn-ui-node-amd64` | Agen lokasi khusus untuk Linux x86-64 |
| `vpn-ui-node-arm64` | Agen lokasi khusus untuk Linux aarch64 |
| `install-offline.sh` | Penginstal/pembaruan panel lokal dengan dukungan rollback |
| `install-node.sh` | Menu instalasi, pembaruan, dan manajemen node |
| `vpn-ui-auto-migration.zip` | Skrip dan konfigurasi konversi PasarGuard |
| `SHA256SUMS` | Checksum SHA-256 untuk tujuh artefak yang dapat diunduh di atas |

## Pembuatan, pengujian, dan dokumentasi

```bash
git clone --recurse-submodules https://github.com/admin6501/vpn-ui.git
cd vpn-ui
./build.sh --help
./build.sh
```

Gunakan rantai alat Go dari `go.mod` dan submodul/patch keamanan yang disematkan. Rilis penuh harus membangun inti, backend, dan semua geodatanya; bundel yang dilewati menghasilkan biner pengembangan. Pembangunan memerlukan dependensi online, rantai alat C, dan alat pembangunan backend, termasuk Docker jika diperlukan. ACME membutuhkan internet bahkan dengan kliennya yang dibundel.

Alur kerja rilis memvalidasi arsitektur asli, akuntansi terfokus dan perilaku izin, jalur data Xray/node nyata, penginstalan/pembaruan offline, dan perilaku browser dalam bahasa yang didukung. Protokol/matriks distribusi Incus yang terpisah memerlukan host VM dan internet istimewa yang telah disiapkan; kehadirannya bukanlah bukti bahwa setiap entri matriks diputar ulang. Lihat [test_unit/README.md](#guide-test-unit-readme-md), [docs/INDEX.md](#documentation), [api-reference.md](api-reference.md) dan [.github/workflows/release.yml](.github/workflows/release.yml).

## Lisensi

[GPL-3.0](LICENSE). Proyek asli dan pemberitahuan pihak ketiga tetap utuh. README yang divendorkan/submodul menjelaskan komponennya sendiri; gunakan panduan garpu ini untuk pemasangan dan pengoperasian panel.


## Bot penjualan Telegram

Bot Telegram opsional untuk penjualan dan pengelolaan layanan VPN-UI dengan dompet tersedia untuk Ubuntu atau Debian. Instalasi baru membuat database lokal dan tidak mengimpor data Cloudflare. [Panduan bot](#guide-telegram-bot-readme-sales-bot-md).

Bot penjualan terpisah menggunakan bahasa Persia dan mendukung beberapa panel, kategori, perpanjangan akumulatif, dan migrasi opsional. [API](api-reference.md#representative-and-bot-integration) dan [migrasi](#guide-docs-bot-location-migration-fa-md).

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/scripts/install-telegram-bot.sh -o install-telegram-bot.sh && sudo bash install-telegram-bot.sh
```

<!-- embedded-guides -->
<a id="documentation"></a>
## Dokumentasi dan panduan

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
<summary>Referensi opsi panel</summary>


<a id="panel-template-1"></a>
<details>
<summary>activity.html</summary>

[web/html/activity.html](web/html/activity.html)

Semua · Batal · Tutup · Buat · Hapus · Nonaktif · Sunting · Tidak ada penyeimbang yang ditambahkan. · Aktif · Masuk · Keluar · Nama aplikasi · Hapus otomatis log aktivitas lama · Lalu lintas diblokir · Layak dipilih · Koneksi terakhir yang dirutekan · Belum ada koneksi yang dirutekan · Pilihan manual · Rute pilihan · Baru digunakan · Pilihan terakhir tidak tersedia · Status langsung penyeimbang tidak tersedia · Diubah oleh · Pemilik klien · Konfirmasi pembayaran · Apakah klien sudah membayar perubahan terakhir? · Tanggal dan waktu · Hapus catatan aktivitas yang cocok? · Hapus riwayat bulan ini · Hapus hingga (UTC) · URL unduhan · Peristiwa · Kolom yang berubah · Tidak ada outbound yang dapat dijangkau · Muat ulang · Sembunyikan dari riwayat saya · Filter berdasarkan akun · 60 entri terbaru dan semua entri dari 24 jam terakhir dilindungi. · Tampilkan pemberitahuan kuota rendah · Tampilkan pemberitahuan menjelang kedaluwarsa · Bulan (UTC) · Akun saya · Berikutnya · This entry is not hidden · Tidak ada pembayaran yang menunggu konfirmasi · Sistem operasi · Kuota atau masa aktif ditambah · Klien baru, perpanjangan, dan penambahan kuota atau masa aktif tetap tertunda sampai pembayaran dikonfirmasi. · Ingatkan saya tentang pembayaran klien · Platform · Sebelumnya · Catat perubahan klien · Sisa kuota · Tampilkan notifikasi perpanjangan otomatis · Perpanjangan otomatis · Restore to history · Masa penyimpanan dalam hari · Izinkan akun ini melihat riwayat masuk dan keluarnya · Tong sampah · Tentukan kuota lalu lintas dan masa berlaku baru saat memulihkan klien. · Klien saya · Hapus permanen · Hapus permanen entri ini? · Kosongkan tong sampah · Hapus permanen semua entri di bagian ini? · Administrator dan reseller · Pulihkan · Pemilik tidak diketahui · Surel · Kedaluwarsa · Kedaluwarsa (hari) · Perpanjang · Klien · Total Aliran · Penggantian · Beban Paling Sedikit · Ping Paling Sedikit · Acak · Robin Bulat · Hari per GB · Failover · Pengalihan gateway · Outbound darurat · Outbound utama · Outbound cadangan berurutan · Simpan · Berhasil · Tanpa Batas · Perbarui · Nama Pengguna

</details>

<a id="panel-template-2"></a>
<details>
<summary>admins.html</summary>

[web/html/admins.html](web/html/admins.html)

Semua · Batal · Konfirmasi · Buat · Hapus · Nonaktif · Sunting · Aktif · Memuat... · Admin · Tidak ada data. · Tidak ada · Pindahkan akun ini dan kliennya ke tong sampah? Pengaturan, kuota, dan masa berlaku akan disimpan. · Tambah Admin · Izin khusus · Hapus Admin · Hapus admin ini? Tindakan ini tidak dapat dibatalkan. · Ubah Admin · Nama Panggilan · Pemilik panel · Izin · Alihkan Masuk · Pindahkan semua masuk milik admin ini ke admin lain. · Tetapkan administrator ke peran lain sebelum menghapus peran ini. · Hapus peran administrator ini? · Nama peran · Peran administrator · Admin Super · Semua izin aktif. Operasi yang dilindungi tetap khusus untuk pemilik. · Autentikasi dua faktor · Nama Pengguna · Grup · Status

</details>

<a id="panel-template-3"></a>
<details>
<summary>client_activity.html</summary>

[web/html/client_activity.html](web/html/client_activity.html)

Batal · Tutup · Hapus · Nonaktif · Aktif · Tidak ada data. · Luring · Daring · Aktivitas klien · Aktivitas koneksi lokal selama 30 hari terakhir. Aktifkan perekaman di pengaturan klien. · Kota · Koneksi · Pertama teramati · Terakhir teramati · Lokasi berdasarkan IP bersifat perkiraan. · Pencarian IP daring · Jika diaktifkan, IP publik tanpa data lokasi atau operator dikirim ke IPWhois melalui HTTPS saat rincian klien dibuka. · Provinsi atau wilayah · Rincian IP dan domain · Muat ulang · Operator jaringan · Berikutnya · Tidak ada aktivitas klien untuk ditampilkan · Rentang teramati · Domain yang teramati · Alamat IP yang teramati · Sebelumnya · Hapus semua log aktivitas · Hapus permanen semua log aktivitas klien yang dapat Anda akses, termasuk yang di luar pencarian ini? · Hapus log klien ini · Hapus permanen log aktivitas yang dipilih untuk klien ini? · Dari (UTC) · Sampai (UTC) · Kosongkan kedua tanggal untuk menghapus log terpilih dari semua tanggal. Rentang mencakup kedua tanggal dan memakai waktu mulai koneksi. · Rekam aktivitas koneksi · Durasi · Waktu terputus · Riwayat koneksi · Waktu terhubung · Total penggunaan · Waktu putus tidak diketahui · Pembaruan otomatis · Interval · Rincian · Unduh · Unggah · Menit · Detik · Cari · Terjadi kesalahan

</details>

<a id="panel-template-4"></a>
<details>
<summary>clients.html</summary>

[web/html/clients.html](web/html/clients.html)

Batal · Komentar · Tersalin · Salin · Hapus · Habis · Nonaktif · Sunting · Aktif · Terakhir online · Memuat... · Klien · Luring · Daring · Klien kedaluwarsa · Pemilik tidak diketahui · Tambahkan Massal · Ganti pemilik · Bawaan · Mulai Awal · Bekukan · Beku · Pemilik / reseller · Akun berpindah ke daftar pemilik baru. Pemakaian sebelumnya tetap dibebankan ke reseller sebelumnya. · Ubah pemilik akun · Mencairkan · Informasi Akun · Tambah Klien · Perpanjangan otomatis · Sisa perpanjangan · hari setelah penggunaan pertama · Klien ini akan dihapus dari setiap inbound yang melayaninya: · Hapus Klien · Baris lebih rapat · Surel · Kedaluwarsa · Inbound · Kecepatan unduh dan unggah (~10 detik) · Tidak ada inbound · Akun tetap menyimpan kredensial, kuota, dan riwayat pemakaiannya, tetapi tidak ada yang melayaninya: tidak bisa terhubung sampai sebuah inbound dicentang. · sandi · Jumlah protokol · Kuota Trafik · Perpanjang · Izin dan saldo perwakilan tetap berlaku. Paket hari per GB dibeli penuh saat perpanjangan. · Durasi paket (hari) · Nolkan unggahan dan unduhan, mulai ulang masa paket sekarang, dan aktifkan klien. Kuota, koneksi, akses dan riwayat total tetap. · Durasi awal belum tersimpan. Masukkan jumlah hari sekali untuk perpanjangan berikutnya. · Baris lebih lega · Cari berdasarkan email, komentar atau inbound · dipilih · Tautan bagikan · tautan · bersama · Angka ini mencakup penggunaan yang inbound asalnya tidak tercatat. Bagian bersama tersebut sudah termasuk dalam total akun. · Urutkan · Sisa hari (paling sedikit dahulu) · Nama · Klien terbaru · Klien terlama · Persentase trafik tersisa (terendah dahulu) · hari · Tidak Pernah · nama pengguna VPN · pengguna · Total Lalu Lintas · Pembaruan otomatis · Interval · Operasi Massal · Jelas · Hapus Klien Habis · Semua klien panel · Hanya klien saya · Hapus klien yang kedaluwarsa dalam cakupan yang dipilih? · Aktifkan · Ekspor PDF · Ekspor TXT · Info · Reset Traffic Semua Klien · Atur Ulang Lalu Lintas · Apakah Anda yakin ingin mereset traffic? · Langganan · Kata Sandi · Setel ulang · Tanpa Batas

</details>

<a id="panel-template-5"></a>
<details>
<summary>common/client_audit.html</summary>

[web/html/common/client_audit.html](web/html/common/client_audit.html)

Komentar · Nonaktif · Aktifkan · Aktif · Masuk · Pemilik klien · Kredensial · Grup · Masa berlaku awal · Kuota awal · Batas · Sisa kuota · Periode perpanjangan · Perpanjangan otomatis · Pemakaian saat ini diatur ulang ke nol · Mulai Awal · Beku · Surel · Total Lalu Lintas · Setel ulang · Status · Diunduh · Kedaluwarsa · Tanpa kedaluwarsa · Kuota total · Diunggah · Tanpa Batas · Penggunaan

</details>

<a id="panel-template-6"></a>
<details>
<summary>common/device_lock.html</summary>

[web/html/common/device_lock.html](web/html/common/device_lock.html)

Keluar · Kata Sandi Saat Ini · Lupa PIN? · Panel terkunci · Reset PIN perangkat · Buka kunci · Kode

</details>

<a id="panel-template-7"></a>
<details>
<summary>common/page.html</summary>

[web/html/common/page.html](web/html/common/page.html)

Tutup · Unduhan aplikasi langganan · Status penyeimbang · Riwayat perubahan klien · Aktivitas klien · Klien kedaluwarsa · Riwayat masuk dan keluar · Klien di bawah 1 GB · Klien yang kedaluwarsa dalam 1 hari · Pembayaran menunggu konfirmasi · Perpanjangan otomatis · Aktivitas · Tong sampah · Kunci panel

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

Admin · Klien · Ciutkan bilah sisi · Pengaturan Inti · Ikhtisar · Perluas bilah sisi · Masuk · Keluar · Navigasi utama · Reseller · Pengaturan Panel · Konfigurasi Xray · Keamanan akun · Grup · Node dan lokasi · Bot Telegram

</details>

<a id="panel-template-10"></a>
<details>
<summary>component/aSubBlock.html</summary>

[web/html/component/aSubBlock.html](web/html/component/aSubBlock.html)

Langganan

</details>

<a id="panel-template-11"></a>
<details>
<summary>component/aTableSortable.html</summary>

[web/html/component/aTableSortable.html](web/html/component/aTableSortable.html)

Konfirmasi · Tidak ada data. · Setel ulang

</details>

<a id="panel-template-12"></a>
<details>
<summary>component/aThemeSwitch.html</summary>

[web/html/component/aThemeSwitch.html](web/html/component/aThemeSwitch.html)

Gelap · Tema · Sangat Gelap

</details>

<a id="panel-template-13"></a>
<details>
<summary>component/bulkOpsModal.html</summary>

[web/html/component/bulkOpsModal.html](web/html/component/bulkOpsModal.html)

Tutup · Pilih semua · Tambah ke grup · Grup tujuan · Perubahan grup berlaku untuk semua anggotanya. Tambahkan inbound baru ke grup sebelum digunakan. · Pindahkan anggota grup · Semua pengguna di grup asal akan dipindahkan ke grup tujuan dan tetap menjadi anggota grup lainnya. · Hapus dari grup · Grup asal · Grup · Jumlah · Terapkan · Operasi Massal · Akun yang dipilih · hari · ETA · Sebuah akun hanya dapat berada di satu l2tp, pptp, atau ikev2 masuk dalam satu waktu. Masing-masing daemon tersebut diautentikasi melalui daemon bersama yang tidak menyebutkan nama yang masuk, sehingga daemon kedua tidak akan pernah digunakan secara diam-diam. · Tambahkan hari · Tambahkan lalu lintas · Hapus · Nonaktifkan · Aktifkan · Bekukan · Kurangi hari · Kurangi lalu lintas · Mencairkan · Operasi · Lewati akun yang dinonaktifkan · Lewati akun mulai setelah penggunaan pertama · Lewati akun tanpa batas

</details>

<a id="panel-template-14"></a>
<details>
<summary>component/clientActionIcons.html</summary>

[web/html/component/clientActionIcons.html](web/html/component/clientActionIcons.html)

Batal · Hapus · Informasi Lebih Lanjut · Hapus dari inbound ini · Akun tetap berfungsi pada semua inbound lain yang melayaninya. · Ekspor PDF · Ekspor TXT · Konfigurasi AmneziaWG · Pengaturan GRE · Konfigurasi SSH · Konfigurasi WireGuard · Kode QR

</details>

<a id="panel-template-15"></a>
<details>
<summary>component/clientActions.html</summary>

[web/html/component/clientActions.html](web/html/component/clientActions.html)

Batal · Konfirmasi · Hapus · Luring · Daring · Bekukan · Mencairkan · Online, pada salah satu inbound Xray akun ini. Xray tidak melaporkan yang mana. · Terkena Dampak · Hapus %INBOUNDS% akun masuk dan %CLIENTS% akun secara permanen? Menghapus akun masuk akan menghapus semua akunnya. Hal ini tidak dapat dibatalkan. · Bulk update applied / skipped · Pilih setidaknya satu masuk. · Operasi Massal · Dilewati · Apakah Anda yakin ingin menghapus semua klien yang habis? · Hapus Klien Habis · Hapus Klien · Apakah Anda yakin ingin menghapus klien? · Tidak ada akun yang dipilih · Ditayangkan pada %COUNT% masuk · Sebuah akun hanya dapat berada di satu l2tp, pptp, atau ikev2 masuk dalam satu waktu. Masing-masing daemon tersebut diautentikasi melalui daemon bersama yang tidak menyebutkan nama yang masuk, sehingga daemon kedua tidak akan pernah digunakan secara diam-diam. · Apakah Anda yakin ingin mereset traffic semua klien? · Reset Traffic Semua Klien · Apakah Anda yakin ingin mereset traffic klien masuk ini? · Reset Traffic Klien Masuk · Atur Ulang Lalu Lintas · Apakah Anda yakin ingin mereset traffic? · Ekspor gagal · Tersedia · Akun yang akan diproses · Kuota tidak cukup untuk seluruh batch. Anda kurang · Kode QR · Setel ulang

</details>

<a id="panel-template-16"></a>
<details>
<summary>component/trusted_devices.html</summary>

[web/html/component/trusted_devices.html](web/html/component/trusted_devices.html)

Konfigurasi disimpan · Kata Sandi Saat Ini · Simpan · Admin · Izinkan pengguna menonaktifkan kunci otomatis · Terapkan masa berlaku pada perangkat yang sudah ada · Kunci otomatis saat tidak aktif · Ubah PIN perangkat · Konfirmasi PIN · Perangkat ini · Sisa hari · Aktifkan perangkat tepercaya · Percayai perangkat ini · Perangkat ini kini tepercaya dan PIN-nya telah ditetapkan. · Kedaluwarsa · Kepercayaan berakhir · Login pertama · Aktivitas terakhir · Waktu diam maksimum (dtk) · Waktu diam minimum (dtk) · Menit · Nonaktifkan kunci otomatis · PIN saat ini · Pemilik panel · Reseller · Reset PIN perangkat · Cabut kepercayaan perangkat · Cabut semua perangkat akun ini · Dicabut · Cari berdasarkan nama atau ID akun · Detik · Perangkat tepercaya · Masa berlaku kepercayaan (hari) · Tepercaya · Tepercaya sejak · Kode

</details>

<a id="panel-template-17"></a>
<details>
<summary>core.html</summary>

[web/html/core.html](web/html/core.html)

Batal · Tutup · Konfirmasi · Unduh · Memuat... · Pengaturan Inti · tidak ada · Tambahkan Inti · Sudah terinstal di host ini. · Core ini belum diinstal pada host ini: · Lebih banyak core tersedia · Bagian Belakang · Terintegrasi dalam VPN-UI · Centang semua · Berkas ini dihasilkan otomatis. Suntingan yang salah menghentikan core dan semua kliennya terputus. · Berkas · Core tidak berhasil hidup kembali dengan konfigurasi ini. · Panel menulis berkas ini dari pengaturan inbound. Menyimpan suntingan akan membekukan berkas ini: inbound dan klien yang Anda tambahkan setelahnya tidak akan muncul di dalamnya, dan pada core yang membaca daftar kliennya dari berkas ini mereka tidak dapat terhubung, sampai Anda mengembalikannya ke bawaan. Panel memeriksa sebisanya dan mengembalikan teks lama jika core tidak mau berjalan, tetapi konfigurasi yang berjalan lalu bertingkah aneh tidak dapat dideteksi. · Core ini tidak punya berkas konfigurasi. Statusnya ada di netlink kernel, atau berjalan di dalam program panel. · Core ini belum punya inbound. Tambahkan inbound untuk core ini terlebih dahulu, lalu kembali untuk mengedit konfigurasinya. · Diganti · Kembalikan ke bawaan · Simpan dan terapkan · Simpan penggantian ini, tulis ulang berkas, dan mulai ulang core sekarang? · Editor konfigurasi lanjutan · konsol pengaturan · WireGuard yang dikaburkan, dibuat menggunakan DKMS · Terowongan router dengan IPsec opsional · IKEv2/IPsec untuk klien asli · panggilan masuk L2TP/IPsec untuk klien asli · Proksi Telegram MTProto · VPN TLS yang kompatibel dengan AnyConnect · OpenVPN melalui TCP/UDP dengan profil .ovpn · PPTP lama untuk klien lama · Layanan otentikasi bawaan · Gerbang SSH terpasang di panel · SSTP di atas HTTPS · WireGuard kernel · Mesin perutean lalu lintas Xray · dinonaktifkan · Edit konfigurasi · diaktifkan · Masih digunakan oleh %d masuk. Hapus terlebih dahulu. · Sembunyikan log langkah · Masuk · Inisialisasi Pengaturan · Terpasang · penerusan IP · iproute2 · Modul kernel · Kernel sistem operasi · Log · nftables · Belum ada log yang tersedia. · Instal lebih banyak inti di host ini. Apa pun yang sudah terinstal tetap berjalan tanpa tersentuh. · Tambahkan inti · Tidak ada yang ditampilkan di sini. · Instal dipilih · Pilih inti VPN yang harus dijalankan server ini. Hanya yang Anda pilih yang diinstal, dan Anda dapat menambah atau menghapus inti kapan saja. Xray, RADIUS dan SSH terpasang di panel dan selalu tersedia. · Pilih inti yang akan diinstal · Copot pemasangan yang dipilih · Hapus inti dari host ini. Persyaratan yang dibagikan dengan inti yang Anda simpan (IPsec, misalnya, dibagikan oleh L2TP dan IKEv2) tetap ada. Inti dengan inbounds tidak dapat dihapus sampai dihapus. · Copot pemasangan inti · sekarang · Muat modul kernel yang diperlukan dan aktifkan penerusan IP. Aman untuk dijalankan berulang kali. · Jalankan kembali Pengaturan · Nyalakan ulang server sekarang? Setiap koneksi akan terputus sekitar satu menit saat dimulai ulang. · Rincian · Xray, OpenVPN, OpenConnect, SSTP dan RADIUS tidak terpengaruh dan tetap berjalan. L2TP dan PPTP tetap offline hingga Anda melakukan boot ulang. · Nanti · Dimuat setelah reboot · Mulai ulang sekarang · Paket terinstal · Reboot diperlukan untuk menyelesaikan pengaturan · Kernel ini tidak mengirimkan modul PPP/L2TP yang dibutuhkan L2TP dan PPTP. Setup menginstal kernel yang berfungsi dan menetapkannya sebagai boot default. Linux hanya memuat modul baru dari boot baru, jadi diperlukan satu kali reboot untuk menyelesaikannya. · Server sedang melakukan boot ulang · Panel tidak dapat dijangkau selama sekitar satu menit, lalu kembali secara otomatis. Halaman ini akan terhubung kembali dengan sendirinya. · Segarkan · Mulai ulang · Jalankan Pengaturan · Penyiapan selesai · Pengaturan selesai dengan kesalahan; meninjau langkah-langkah yang gagal · Sebelum inti VPN dapat berjalan, host memerlukan pengaturan satu kali. Aman untuk dijalankan di distribusi Linux apa pun dan dapat diulang kapan saja. · Backend VPN belum disiapkan · Menyiapkan backend VPN… · Membagikan persyaratan host dengan · Tampilkan log langkah · Kesalahan · Idle (tidak ada masuk) · Belum terpasang · Berjalan · Berhenti · Ekstrak daemon yang dibundel · Aktifkan penerusan IP · Siapkan IPsec (charon) · Memuat modul kernel · Status dan kontrol setiap inti backend · Sistem / Penyediaan · Pengaturan inti · Hapus centang semua · hapus instalan konsol · Copot Inti · Inti dihapus · masuk dilayani oleh inti yang Anda hapus. Pilih apa yang harus dilakukan terhadapnya: · Hapus juga yang masuk · Yang masuk dan kliennya dihapus bersama dengan intinya. · Pertahankan inbounds · Mereka tetap dalam daftar tetapi berhenti bekerja sampai inti diinstal kembali. · Core ini masih memiliki inbound · Disimpan, karena inti yang Anda masih membutuhkannya · Menghapus inti... · Versi · Terkunci · Log Langsung · Panel ini mengirimkan inti Xray yang disematkan dan dipatch yang dibundel ke dalam biner. Mengubah atau memperbarui versi inti tidak diperbolehkan. · Mulai ulang Semua Inti

</details>

<a id="panel-template-18"></a>
<details>
<summary>form/client.html</summary>

[web/html/form/client.html](web/html/form/client.html)

Komentar · Tuan rumah · Mulai Awal · Durasi · Perpanjang Otomatis · Perpanjangan otomatis setelah kedaluwarsa. (0 = nonaktif)(unit: hari) · Rahasia · Proksi Eksternal · Batas IP · Menonaktifkan masuk jika jumlah melebihi nilai yang ditetapkan. (0 = nonaktif) · Log IP · Log histori IP. (untuk mengaktifkan masuk setelah menonaktifkan, hapus log) · Hapus Log · Surel · Harap berikan alamat email yang unik. · Aktifkan · Biarkan kosong untuk tidak pernah kedaluwarsa · = Tidak terbatas. (satuan: GB) · Pelabuhan · Atur Ulang Lalu Lintas · Untuk menemukan URL langganan Anda, buka 'Rincian'. Selain itu, Anda dapat menggunakan nama yang sama untuk beberapa klien. · Harap berikan ID Obrolan Telegram. (gunakan perintah '/id' di bot) atau (@userinfobot) · Total Aliran · Kata Sandi Otentikasi · kosong = alamat dinamis · Klik Untuk Mendapatkan IP · Gunakan alamat relay atau CDN di tautan yang diekspor akun ini. Ini mengubah tautan, bukan pendengar server. Biarkan dinonaktifkan untuk menggunakan alamat server. · label (opsional), mis. kantor cabang · Proksi MTProto · Mengubah nama pengguna akan mengubah kredensial autentikasi. · Telegram ID Obrolan · Perbarui konfigurasi di setiap perangkat setelah mengubah nama pengguna ini. · Alamat IPv4 publik dari router pelanggan. Biarkan kosong untuk alamat dinamis di terowongan bersama. · Nama pengguna autentikasi NaiveProxy opsional. Biarkan kosong untuk menggunakan email akun. Nama pengguna harus unik dalam inbound ini. · Hari per GB · Akun terkecil yang boleh dibuat reseller ini. · Pilih tanggal · Kedaluwarsa · Langganan · Kata Sandi · Catatan · Setel ulang · Keamanan · Penggunaan · Nama Pengguna

</details>

<a id="panel-template-19"></a>
<details>
<summary>form/inbound.html</summary>

[web/html/form/inbound.html](web/html/form/inbound.html)

Aktifkan · IP Pemantauan · Terima · Batas akses · Akun · Iklankan host atau port yang berbeda ke klien daripada yang didengarkan. · Nonaktif · Proksi Eksternal · Berapa banyak perangkat atau alamat yang dapat ditampung oleh satu akun di sini, dan apa yang terjadi pada batasnya. · Bagaimana byte bergerak, ditambah opsi soket dan masker akhir yang menyertainya. · Identitas · port IKE (UDP), standar 500. Klien khusus dapat menggunakan port yang berbeda; setiap masuk dapat menggunakannya sendiri. · Batas IP · Strategi Batas IP · Mendengarkan · Maksimum IP klien simultan per akun pada inbound ini. 0 = tidak ada batasan. Batas IP milik klien mengesampingkan default ini. Perangkat di belakang satu NAT berbagi satu IP dan dihitung sebagai satu, jadi ini membatasi alamat, bukan perangkat. · Sebagian besar klien menggunakan port 1701 · Sebagian besar klien menggunakan port 1723 · Pindah · Pelabuhan NAT-T · Port NAT-Traversal (UDP), standar 4500. Digunakan setelah NAT terdeteksi antara klien dan server. · Jaringan · Masuk baru · Belum dibuat. Inilah yang Anda ketik. · Pelabuhan · Protokol · Opsi khusus untuk · Kuota dan penagihan · Tolak · Keamanan · Port Terpisah · Pengaturan · Mengendus · SSTP terowongan PPP melalui TLS; klien terhubung melalui TLS pada port TCP ini. Kebanyakan klien menggunakan port 443 (port HTTPS). · Disimpan di baris masuk, dan sama di setiap protokol. · TCP dan UDP adalah transport yang berbeda, sehingga keduanya dapat mengikat nomor port yang sama. Mati (default): mereka berbagi satu port. Aktif: berikan TCP portnya sendiri. · Alamat dan penyelesai yang masuk ini diserahkan kepada kliennya. · Sertifikat dan rahasia yang diautentikasi oleh protokol ini. · TLS, REALITY dan sertifikat yang diberikan masuk ini. · Transportasi · Port UDP yang didengarkan oleh antarmuka AmneziaWG. 51821 adalah konvensinya, tetapi setiap awg inbound adalah antarmukanya sendiri dan memerlukan portnya SENDIRI, jadi inbound tambahan harus berbeda. · Port UDP yang didengarkan oleh antarmuka WireGuard. 51820 adalah konvensinya, tetapi setiap inbound wg-c adalah antarmukanya sendiri dan memerlukan portnya SENDIRI, jadi inbound tambahan harus berbeda. · Apa yang dibaca inti dari koneksi untuk merutekannya. · Apa nama masuk ini dan di mana ia mendengarkan. · Ketika akun sudah berada pada Batas IP dan IP klien baru terhubung: tolak yang baru, atau terima dan putuskan sambungan IP terlama akun tersebut (semua koneksinya). Berlaku untuk setiap akun di inbound ini. · Durasi · Reset Terakhir · Biarkan kosong untuk tidak pernah kedaluwarsa · = Tidak terbatas. (satuan: GB) · Biarkan kosong untuk mendengarkan semua IP · Harian · Setiap jam · Bulanan · Tidak Pernah · Mingguan · Reset otomatis penghitung trafik pada interval tertentu · Reset Trafik Berkala · Terapkan Setelah · Batasi setiap akun pada inbound ini ke laju tetap. Batas berlaku per akun: setiap klien mendapat jatah sendiri pada laju ini, bukan kuota bersama. · Unduh · Laju unduh per akun, dalam KB/s. 0 = tanpa batas. · = Batasi sejak awal. (satuan: GB) · Atur laju unduh dan unggah secara terpisah. Jika mati, satu laju membatasi tiap arah sendiri-sendiri (bukan gabungan). · Pisahkan Arah · Batas Kecepatan · Unggah · Laju unggah per akun, dalam KB/s. 0 = tanpa batas. · Laju · Laju per akun, dalam KB/s. Membatasi unduh dan unggah secara terpisah, masing-masing pada laju ini. 0 = tanpa batas. · Total Aliran · Hitung trafik dengan tarif lebih tinggi setelah klien melewati ambang batas. Trafik di bawah ambang batas dihitung normal. · = Terapkan ke semua trafik. (satuan: GB) · Pengali Trafik · Pengali · Berapa kali lipat trafik di atas ambang batas dihitung terhadap kuota klien. Misalnya, 2 menghitung penggunaan 10 MB sebagai 20 MB. · Pelabuhan TCP · Pelabuhan UDP · Server ini · Server / lokasi · Pilih tanggal · Catatan

</details>

<a id="panel-template-20"></a>
<details>
<summary>form/inbound_legacy.html</summary>

[web/html/form/inbound_legacy.html](web/html/form/inbound_legacy.html)

Aktifkan · IP Pemantauan · Terima · Nonaktif · port IKE (UDP), standar 500. Klien khusus dapat menggunakan port yang berbeda; setiap masuk dapat menggunakannya sendiri. · Batas IP · Strategi Batas IP · Maksimum IP klien simultan per akun pada inbound ini. 0 = tidak ada batasan. Batas IP milik klien mengesampingkan default ini. Perangkat di belakang satu NAT berbagi satu IP dan dihitung sebagai satu, jadi ini membatasi alamat, bukan perangkat. · Sebagian besar klien menggunakan port 1701 · Sebagian besar klien menggunakan port 1723 · Pelabuhan NAT-T · Port NAT-Traversal (UDP), standar 4500. Digunakan setelah NAT terdeteksi antara klien dan server. · Pelabuhan · Tolak · Port Terpisah · SSTP terowongan PPP melalui TLS; klien terhubung melalui TLS pada port TCP ini. Kebanyakan klien menggunakan port 443 (port HTTPS). · TCP dan UDP adalah transport yang berbeda, sehingga keduanya dapat mengikat nomor port yang sama. Mati (default): mereka berbagi satu port. Aktif: berikan TCP portnya sendiri. · Port UDP yang didengarkan oleh antarmuka AmneziaWG. 51821 adalah konvensinya, tetapi setiap awg inbound adalah antarmukanya sendiri dan memerlukan portnya SENDIRI, jadi inbound tambahan harus berbeda. · Port UDP yang didengarkan oleh antarmuka WireGuard. 51820 adalah konvensinya, tetapi setiap inbound wg-c adalah antarmukanya sendiri dan memerlukan portnya SENDIRI, jadi inbound tambahan harus berbeda. · Ketika akun sudah berada pada Batas IP dan IP klien baru terhubung: tolak yang baru, atau terima dan putuskan sambungan IP terlama akun tersebut (semua koneksinya). Berlaku untuk setiap akun di inbound ini. · Durasi · Reset Terakhir · Biarkan kosong untuk tidak pernah kedaluwarsa · = Tidak terbatas. (satuan: GB) · Biarkan kosong untuk mendengarkan semua IP · Harian · Setiap jam · Bulanan · Tidak Pernah · Mingguan · Reset otomatis penghitung trafik pada interval tertentu · Reset Trafik Berkala · Terapkan Setelah · Batasi setiap akun pada inbound ini ke laju tetap. Batas berlaku per akun: setiap klien mendapat jatah sendiri pada laju ini, bukan kuota bersama. · Unduh · Laju unduh per akun, dalam KB/s. 0 = tanpa batas. · = Batasi sejak awal. (satuan: GB) · Atur laju unduh dan unggah secara terpisah. Jika mati, satu laju membatasi tiap arah sendiri-sendiri (bukan gabungan). · Pisahkan Arah · Batas Kecepatan · Unggah · Laju unggah per akun, dalam KB/s. 0 = tanpa batas. · Laju · Laju per akun, dalam KB/s. Membatasi unduh dan unggah secara terpisah, masing-masing pada laju ini. 0 = tanpa batas. · Total Aliran · Hitung trafik dengan tarif lebih tinggi setelah klien melewati ambang batas. Trafik di bawah ambang batas dihitung normal. · = Terapkan ke semua trafik. (satuan: GB) · Pengali Trafik · Pengali · Berapa kali lipat trafik di atas ambang batas dihitung terhadap kuota klien. Misalnya, 2 menghitung penggunaan 10 MB sebagai 20 MB. · Pelabuhan TCP · Pelabuhan UDP · Server ini · Server / lokasi · Pilih tanggal · Protokol · Catatan

</details>

<a id="panel-template-21"></a>
<details>
<summary>form/outbound.html</summary>

[web/html/form/outbound.html](web/html/form/outbound.html)

Kebingungan · Klien · Enkripsi · Tuan rumah · Tidak ada · Surel · UUID · Versi · Aliran · Detak jantung · Nama Antarmuka · Acak · TCP tetap hidup dalam keadaan diam (detik) · TCP interval tetap hidup (detik) · TCP batas waktu data yang tidak diketahui (milidetik) · Jenis · Alamat · Interval · Jaringan · Pelabuhan · Kunci Publik · Tanpa Header gRPC · Konkurensi Maks. · Koneksi Maks. · Tindakan · Strategi Pelabuhan Alamat · TUIC memerlukan ALPN yang tidak kosong. Gunakan h3. · Terapkan Ke · Himpunan · Kata Sandi Otentikasi · Otoritas · BBR (Otomatis) · data biner · Kecepatan unduh Brutal · Kecepatan unggah Brutal · Aturan domain yang dipisahkan koma, mis. domain:example.com,penuh:example.com · Konkurensi · Kemacetan · Tabel Kustom · Tabel Khusus · Pengganda CWND · Men-debug · Penundaan · Penundaan (md) · Proksi Pemanggil · Nonaktifkan Jalur MTU Dis · Tautan Bawah (MB/s) · Kecepatan Unduh · Daftar Konfigurasi ECH · Masukkan sidik jari SHA256 (base64) · Paksa Brutal · Fragmen · Kustom Tajuk · Tajuk DNS · Tajuk DTLS 1.2 · Tajuk SRTP · Tajuk uTP · Video Tajuk WeChat · Tajuk WireGuard · Periode Detak Jantung · Interval Hop · Pelabuhan Hop · Batas waktu sesi menganggur, dalam hitungan detik. Biarkan kosong untuk 30. Nilainya harus melebihi 5; perpustakaan sesi mengganti nilai yang lebih kecil dengan 30. · Jumlah minimum sesi menganggur agar siap digunakan kembali. Masing-masing menggunakan memori dan koneksi. Biarkan kosong untuk defaultnya. · Interval untuk memeriksa sesi idle, dalam hitungan detik. Biarkan kosong selama 30. Nilainya harus melebihi 5. Pengaturan klien ini tidak perlu cocok dengan server. · Pemeriksaan Menganggur · Batas Waktu Diam · Init Jendela Sambungan · Koneksi Init Terima · Penerimaan Aliran Init · Jendela Aliran Init · IP Diblokir · Tetap Hidup · Periode Pertahankan Hidup · Periode Tetap Hidup · Interval waktu hidup, dalam hitungan detik. Biarkan kosong untuk default inti 10. · Panjangnya · Jendela Sambungan Maks · Penerimaan Koneksi Maks · Maksimal Setiap Byte Posting · Batas Waktu Idle Maks · Aliran Masuk Maks · Waktu Permintaan Maks · Detik Maks yang Dapat Digunakan Kembali · Waktu Penggunaan Kembali Maks · Jendela Pengiriman Maks · Pemisahan Maks · Penerimaan Aliran Maks · Jendela Aliran Maks · Minimal Menganggur · Interval Pengunggahan Minimum (Ms) · mKCP Asli · mldsa65 Verifikasi · Modus · Multi Modus · ALPN harus cocok dengan server. Gunakan h3 kecuali server dikonfigurasi sebaliknya. Ketidakcocokan menyebabkan kegagalan jabat tangan TLS. · Mode asli menggunakan datagram QUIC untuk UDP. Mode quic membawa UDP melalui aliran QUIC yang andal; kehilangan paket dapat menunda paket selanjutnya. · Tanpa Kernel Tun · Tidak Ada Penggunaan Kembali · Kebisingan · Kata sandi yang membingungkan · Nama pengguna NaiveProxy terpisah opsional. Biarkan kosong untuk menggunakan email akun sebagai nama pengguna HTTP Basic. · Buka sesi baru untuk setiap koneksi alih-alih menggunakan kembali sesi yang menganggur. Ini menambahkan jabat tangan dan dapat membantu ketika server atau perangkat jaringan menangani penggunaan kembali sesi secara tidak benar. · Paket · Bantalan Maks · Lapisan Min · Teman sejawat · Menembus · Sematkan kunci host server SSH dengan sidik jari SHA256 atau MD5 yang lama. Biarkan kosong untuk memercayai kunci pertama yang diamati, yang dicatat untuk kemudian dipasang pin. Kunci yang disematkan tidak cocok menolak koneksi. · disematkan Sertifikat Rekan Sha256 · Algoritma kontrol kemacetan QUIC. Server harus mendukungnya; algoritma yang dipilih mungkin berbeda berdasarkan arahnya. · Parameter QUIC · Kisaran Rand · Pengalihan · Dicadangkan · Resolver · Tipe Respon · Tanda Rute · Aturan · Kirim permintaan pertama dengan jabat tangan TLS untuk menghemat satu perjalanan pulang pergi. Permintaan pertama ini dapat diputar ulang. Aktifkan hanya jika server mendukungnya. · Indikasi Nama Server · Server · ID pendek · Tipe q tunggal (misalnya 28) atau list/range (misalnya 1,3,23-24) · Tali · Masker TCP · Email akun di server, digunakan untuk penghitungan lalu lintas. Ini juga merupakan nama pengguna HTTP Basic default. · UDP Lompat · UDP Interval Hop Maks · UDP Min Interval Hop · Pelabuhan Hop UDP · Masker UDP · UDP melalui TCP · Relai UDP · Tautan Atas (MB/s) · Kecepatan Unggah · 0 (mode BBR), misalnya 100 mbps · 0 = bawaan · verifikasi Sertifikat Rekan Berdasarkan Nama · Vision Pra-Koneksi · Benih Vision · Transportasi HTTP klien: TCP menggunakan HTTP/2 melalui TLS; UDP menggunakan HTTP/3 melalui QUIC dan membutuhkan UDP yang berfungsi. Server harus mendukung transport yang dipilih. Ini juga memperbarui pengaturan transport dan ALPN. · Pekerja · X-Padding Byte · Objek XHTTP · xudp Konkurensi · simpan yang disimpan · Mux · Nama layanan · Strategi · Domain · Diabaikan saat proksi dialer disetel: proksi dialer diutamakan dan antarmuka tidak pernah terikat. · Tautan · Kirim Melalui · Alamat Server SSH · Otentikasi · Kunci Pribadi · Pin Kunci Host · Frasa Sandi Kunci · Kata Sandi · Pelabuhan SSH · Status · Nama Pengguna · Menandai · Tag Unik · Tipe · Hapus rahasia yang disimpan · Impor Dari File · Pilih file · Mengubah jenis terowongan akan menggantikan terowongan ini. Setiap field harus diisi ulang, termasuk kunci dan password, karena yang disimpan adalah milik protokol sebelumnya. · Buka Pengaturan Inti · Keluar ini sudah disematkan ke perangkat terowongan, jadi biarkan kosong kecuali Anda memerlukan alamat sumber tertentu. Ini kemudian harus menjadi alamat yang dimiliki terowongan itu sendiri; hal lain, termasuk nama host, akan diabaikan dan terowongan akan digunakan apa adanya. · Status Terowongan · Item yang dipisahkan koma · IP yang Diizinkan · Strategi Domain · Titik Akhir · Kunci Pra-Bagi · Kunci Rahasia · Jalur · Protokol · Setel ulang · Keamanan · Transmisi

</details>

<a id="panel-template-22"></a>
<details>
<summary>form/protocol/anytls.html</summary>

[web/html/form/protocol/anytls.html](web/html/form/protocol/anytls.html)

Jumlah Klien · Kamuflase untuk ukuran rekaman TLS dari beberapa rekaman pertama suatu sesi, yang merupakan bagian yang dapat diukur oleh sensor tanpa mendekripsi apa pun. Setiap baris merupakan satu aturan: "stop=N" mengakhiri padding setelah record ke-N, dan "N=min-max" memberikan rentang ukuran record yang diisi N (koma membagi satu record menjadi beberapa). Skema server adalah skema yang otoritatif, sehingga klien yang terhubung dengan skema berbeda diberikan skema ini selama jabat tangan. Biarkan kosong kecuali Anda punya alasan: default bawaannya adalah skema yang digunakan orang lain, dan skema unik itu sendiri adalah sidik jari. · Satu aturan per baris. Kosong bukanlah "tanpa padding": ini berarti skema default bawaan, yang mana sebagian besar penerapan harus tetap digunakan. · Skema Padding · Kata Sandi · Klien · Surel · AnyTLS memerlukan enkripsi TLS. Pemroses teks biasa A hanya sesuai di belakang terminator TLS yang tepercaya. Mengeksposnya langsung ke internet menghilangkan enkripsi dan kamuflase. · Clash dan mihomo tidak mengekspor kombinasi AnyTLS yang tidak didukung ini. Gunakan TCP dengan TLS untuk klien tersebut. Langganan mentah tetap tersedia untuk klien yang kompatibel. · Masuk ini tidak melakukan TLS

</details>

<a id="panel-template-23"></a>
<details>
<summary>form/protocol/awg.html</summary>

[web/html/form/protocol/awg.html](web/html/form/protocol/awg.html)

Tuan rumah · Terima · Memungkinkan klien yang terhubung untuk saling menghubungi · Juga menjangkau klien dari inbound lainnya (kedua inbound harus mengaktifkan ini) · Titik Akhir Alternatif (relai/host CDN:port) ditulis ke dalam konfigurasi klien dan QR yang dihasilkan, bukan alamat server ini. Klien menghubungi yang pertama berhasil. Tinggalkan untuk menggunakan panel host. · Ditugaskan secara otomatis saat disimpan · Blok bersebelahan yang dikelola secara otomatis. Tumbuh secara otomatis seiring bertambahnya klien. · Klien ke Klien · Lintas Masuk · Parameter kebingungan DPI. Ini harus cocok di klien, yang konfigurasi dan QR-nya dibuat secara otomatis, sehingga Anda jarang perlu menyentuhnya. Header ajaib (H1-H4) dicetak oleh server. · Proksi Eksternal · Rentang IP · Kunci yang dibagikan sebelumnya · Tolak · Kunci Publik Server · Batas Pengguna · Strategi Batas Pengguna · Ketika sebuah akun sudah mencapai batas perangkatnya dan perangkat lain terhubung: tolak yang baru, atau terima dan putuskan sambungan perangkat tertua akun tersebut. · Pelabuhan · Perlindungan ekstra simetris opsional. Server menghasilkan kunci yang dibagikan sebelumnya per akun; tidak diperlukan kunci manual. · Slot perangkat per akun. Setiap slot mendapatkan kunci, konfigurasi, dan IP terowongannya sendiri. Gunakan konfigurasi terpisah di setiap perangkat; menggunakan kembali satu konfigurasi akan berbagi satu slot. · Jumlah paket sampah yang dikirim sebelum jabat tangan AmneziaWG. · Data sampah ditambahkan ke paket jabat tangan awal. · Data sampah ditambahkan ke respons jabat tangan. · Header yang dibuat server untuk paket cookie. · Header yang dibuat server untuk jabat tangan awal. · Header yang dibuat server untuk respons jabat tangan. · Header yang dibuat server untuk paket transport. · Ukuran paket sampah maksimum, dalam byte. · Ukuran paket sampah minimum, dalam byte. · Kunci publik server dihasilkan secara otomatis ketika masuk disimpan. · Catatan

</details>

<a id="panel-template-24"></a>
<details>
<summary>form/protocol/dokodemo.html</summary>

[web/html/form/protocol/dokodemo.html](web/html/form/protocol/dokodemo.html)

Port Tujuan · Jaringan · Pelabuhan · Pemetaan Pelabuhan · Alamat Target · Ikuti Pengalihan

</details>

<a id="panel-template-25"></a>
<details>
<summary>form/protocol/gre.html</summary>

[web/html/form/protocol/gre.html](web/html/form/protocol/gre.html)

0 = default kernel · Memungkinkan klien yang terhubung untuk saling menghubungi · Izinkan Tidak Terenkripsi · Juga menerima GRE yang dibungkus dengan UDP (FOU), untuk rekan di belakang NAT yang tidak dapat melewati protokol 47. HANYA LINUX DAN OPENWRT: MikroTik, Cisco dan Keenetic tidak mengimplementasikan FOU, itulah sebabnya ini terpisah dari switch IPsec dan bukan dibundel dengannya. Rekan-rekan yang tidak menggunakannya tidak terpengaruh. Mengharuskan IP publik rekan diisi pada akun: rekan yang dikosongkan (dinamis) selalu disajikan melalui GRE biasa, karena lalu lintas yang dibungkus UDP tidak membawa apa pun sehingga server dapat mempelajari perubahan alamat. · Juga menjangkau klien dari inbound lainnya (kedua inbound harus mengaktifkan ini) · Ditugaskan secara otomatis saat disimpan · Blok bersebelahan yang dikelola secara otomatis. Tumbuh secara otomatis seiring bertambahnya klien. · Klien ke Klien · Lintas Masuk · Pelabuhan FOU · Rentang IP · IPsec PSK · Tetap menerima terowongan yang datang TANPA IPsec. Matikan ini untuk memerlukan enkripsi: paket protokol-47 yang kosong kemudian dibuang, sehingga router apa pun yang masih dikonfigurasi untuk GRE biasa berhenti bekerja. Biarkan aktif saat memigrasikan pelanggan yang sudah ada. · Biarkan di 0 agar kernel memilih, yang hampir selalu benar: nilai yang benar berbeda untuk setiap mode (1476 untuk GRE biasa, lebih sedikit untuk FOU atau IPsec) dan kernel sudah mengetahui mana yang berlaku. GRE tidak menegosiasikan MTU, jadi atur juga di router jika Anda menimpanya. · TTL luar dari paket yang dienkapsulasi. · router rekan · enkapsulasi UDP · Port UDP yang diikat oleh pendengar FOU. Harus cocok dengan encap-dport pada rekannya. · Batas Pengguna · Bungkus terowongan dalam IPsec (mode transportasi ESP) pada daemon strongSwan bersama panel. Di router ini adalah rekan IPsec ditambah kebijakan untuk protokol GRE dengan terowongan=no. · Router rekan diperbolehkan per akun. Masing-masing menggunakan satu alamat terowongan. Konfigurasikan IP publik setiap rekan di akun klien. Nol cadangan 16 slot; maksimal 64. · Kunci yang dibagikan sebelumnya untuk otentikasi router. Kunci dihasilkan secara otomatis; gantilah jika Anda memerlukan kunci yang berbeda. · FOU (enkapsulasi UDP) · Kunci Pra-Berbagi IPSec · IPsec

</details>

<a id="panel-template-26"></a>
<details>
<summary>form/protocol/http.html</summary>

[web/html/form/protocol/http.html](web/html/form/protocol/http.html)

Izinkan Transparan · Kata Sandi · Nama Pengguna

</details>

<a id="panel-template-27"></a>
<details>
<summary>form/protocol/hysteria.html</summary>

[web/html/form/protocol/hysteria.html](web/html/form/protocol/hysteria.html)

Jumlah Klien · Otentikasi · Klien · Surel · Versi

</details>

<a id="panel-template-28"></a>
<details>
<summary>form/protocol/ikev2.html</summary>

[web/html/form/protocol/ikev2.html](web/html/form/protocol/ikev2.html)

Tuan rumah · Tidak ada · Terima · Iklankan alamat server alternatif (host relai/port-forward) di kredensial yang diekspor dan info akun, bukan di host panel. Tambahkan satu entri per titik akhir. · Memungkinkan klien yang terhubung untuk saling menghubungi · Juga menjangkau klien dari inbound lainnya (kedua inbound harus mengaktifkan ini) · Ditugaskan secara otomatis saat disimpan · Mode Otentikasi · Blok bersebelahan yang dikelola otomatis (10.6.x). Tumbuh secara otomatis seiring bertambahnya klien. · Sumber Sertifikat · Klien ke Klien · Konten · Lintas Masuk · EAP-MSCHAPv2 (nama pengguna/kata sandi) · Proksi Eksternal · Hasilkan · Hasilkan Sertifikat yang Ditandatangani Sendiri · Bagaimana klien mengautentikasi. EAP-MSCHAPv2 menggunakan nama pengguna/kata sandi setiap akun. PSK menggunakan satu rahasia bersama untuk semua orang. EAP-TLS memerlukan sertifikat klien per perangkat. · Rentang IP · Sertifikat bersama (EAP-TLS) · Jalur · PSK (rahasia bersama) · Tolak · Sertifikat TLS · Batas Pengguna · Strategi Batas Pengguna · Ketika sebuah akun sudah mencapai batas perangkatnya dan perangkat lain terhubung: tolak yang baru, atau terima dan putuskan sambungan perangkat tertua akun tersebut. · Pelabuhan · Sertifikat · server deteksi otomatis IP · Jalur Sertifikat · Jalur Kunci · Alamat Server (SAN) · Sertifikat Server · Kunci Server · rahasia bersama untuk semua klien · Perangkat simultan maksimum per akun, masing-masing dengan IP terowongannya sendiri. Default 10, maksimum 64. Nol mencadangkan 16 alamat IP per akun dan tidak berarti tidak terbatas. · Gunakan jalur sertifikat TLS panel · Semua perangkat menggunakan kunci yang dibagikan sebelumnya yang sama. Masuk ini memiliki satu akun yang memiliki perutean, kuota lalu lintas, dan batas perangkat. Edit akun itu secara normal; perangkat tidak memasukkan nama pengguna atau kata sandi terpisah. · PSK menggunakan satu kunci bersama untuk setiap perangkat · Kedaluwarsa · Ditandatangani sendiri · Kunci Pra-Berbagi · Catatan

</details>

<a id="panel-template-29"></a>
<details>
<summary>form/protocol/l2tp.html</summary>

[web/html/form/protocol/l2tp.html](web/html/form/protocol/l2tp.html)

Tuan rumah · Terima · Iklankan alamat server alternatif (host relai/port-forward) di kredensial yang diekspor dan info akun, bukan di host panel. Tambahkan satu entri per titik akhir. · Izinkan klien terhubung tanpa enkripsi IPsec (L2TP mentah pada port 1701) · Memungkinkan klien yang terhubung untuk saling menghubungi · Izinkan Mentah (tanpa PSK) · Juga menjangkau klien dari inbound lainnya (kedua inbound harus mengaktifkan ini) · Klien ke Klien · Lintas Masuk · Proksi Eksternal · Rentang IP · IPsec PSK · Tolak · Batas Pengguna · Strategi Batas Pengguna · Ketika sebuah akun sudah mencapai batas perangkatnya dan perangkat lain terhubung: tolak yang baru, atau terima dan putuskan sambungan perangkat tertua akun tersebut. · Pelabuhan · Biarkan kosong untuk menetapkan rentang secara otomatis. Rentang baru ditambahkan ketika rentang saat ini sudah penuh. · Perangkat simultan maksimum per akun, masing-masing dengan IP terowongannya sendiri. Default 10, maksimum 64. Nol mencadangkan 16 alamat IP per akun dan tidak berarti tidak terbatas. · IPsec · Kunci Pra-Berbagi · Catatan

</details>

<a id="panel-template-30"></a>
<details>
<summary>form/protocol/mtproto.html</summary>

[web/html/form/protocol/mtproto.html](web/html/form/protocol/mtproto.html)

Tuan rumah · Titik Akhir Alternatif (relai/host CDN:port) ditulis ke tautan tg:// setiap akun, bukan alamat server ini. Akun dengan kumpulan Proksi Eksternalnya sendiri akan menggunakan itu sebagai ganti ini. Tinggalkan untuk menggunakan panel host. · Proksi Eksternal · Pelabuhan · Tag iklan hanya terhitung jika lalu lintas melewati relai perantara Telegram, dan jalur itu adalah properti dari proses proxy. Selama tag disetel, semua akun pada inbound ini keluar langsung dari server ini dan aturan routing keluar Anda tidak berlaku untuk satu pun. Telegram menurunkan kunci sesi proxy perantara dari IP dan port keluar server ini, sehingga mengirim lalu lintas itu lewat Xray akan mengubah port dan merusak handshake. Kosongkan Tag Iklan untuk merutekan inbound ini melalui Xray. · Tag Iklan mematikan routing Xray untuk inbound ini · Mode Klasik · Transport terobfuskasi yang asli (tanpa awalan pada secret). Dukungannya luas tetapi paling mudah dikenali DPI. Jika mati, proxy menolak secret polos. · Mode Aman (dd) · Mode padding acak (awalan dd pada secret). Menyembunyikan pola panjang paket dari DPI. · Mode FakeTLS (ee) · FakeTLS (awalan ee pada secret): lalu lintas tampak seperti sesi HTTPS biasa ke domain di bawah. Mode paling tahan sensor. · Domain FakeTLS · Domain yang ditiru oleh tautan FakeTLS, dikodekan ke dalam setiap secret ee pada inbound ini. Pilih situs HTTPS yang nyata, dapat diakses, masuk akal, dan tidak diblokir. Mengubahnya membatalkan tautan ee yang sudah dibagikan. · Batas Pengguna · Jumlah maksimum IP klien bersamaan per akun, diterapkan oleh proxy itu sendiri (koneksi berlebih ditolak). Nilai bawaannya adalah 10; 0 bukan berarti tanpa batas, melainkan mengizinkan 16. Perangkat yang berbagi satu IP di belakang NAT dihitung satu. · Catatan

</details>

<a id="panel-template-31"></a>
<details>
<summary>form/protocol/naive.html</summary>

[web/html/form/protocol/naive.html](web/html/form/protocol/naive.html)

Jumlah Klien · 404 Tidak Ditemukan · Direktori di server ini, berfungsi sebagai situs statis. Dibutuhkan index.html atau jalur root mengembalikan daftar direktori, yang tidak dapat dilakukan oleh situs web sebenarnya. Segala sesuatu di direktori dapat dibaca oleh publik, jadi jangan arahkan ke apa pun yang tidak ingin Anda publikasikan. · Direktori · String Tetap · Penyamaran · Jaringan · Kata Sandi · Badan Respons · Mengembalikan kata demi kata untuk setiap jalur, jadi keseluruhan situs adalah satu halaman. Baik sebagai pengganti cepat, lemah sebagai kamuflase: host yang menjawab setiap URL dengan byte yang sama mudah dikenali. · Proksi Terbalik · File Statis · TCP,UDP (keduanya) · Situs yang akan di-relay. Pilih salah satu yang masuk akal untuk nama host server ini, dimuat dengan cepat dan tidak diblokir di tempat pengguna Anda berada: setiap permintaan yang tidak diautentikasi, termasuk permintaan sensor, diambil secara langsung dari server tersebut. Permintaan dibuat dari server ini, jadi alamatnya adalah apa yang dilihat oleh situs upstream. · Jenis · URL hulu · Nama Pengguna · Apa yang didapat pengunjung yang tidak diautentikasi. 404 mengembalikan Not Found biasa. File Statis menyajikan direktori dari disk server ini. Reverse Proxy mengambil situs asli dan meneruskannya, yang merupakan opsi paling meyakinkan dan pilihan untuk dipilih jika Anda memiliki situs untuk ditunjuk. Memperbaiki String mengembalikan satu isi kaleng untuk setiap jalur. · Versi HTTP mana yang diucapkan pendengar. TCP melayani HTTP/2 melalui TLS, yang digunakan oleh klien naif secara default dan menyatu di mana saja. UDP melayani HTTP/3 melalui QUIC: lebih cepat pada jalur lossy, namun beberapa jaringan langsung membatasi atau memblokir UDP/443. Melayani keduanya memungkinkan klien memilih dan mundur sendiri. · Klien · Surel · NaiveProxy menggunakan otentikasi dasar HTTP. Pengkodean Base64 bukanlah enkripsi. Pendengar teks biasa A hanya berada di belakang terminator TLS yang tepercaya; mengeksposnya ke internet mengungkapkan kata sandi akun. · Tanpa TLS, setiap kata sandi akun dikirimkan dengan jelas

</details>

<a id="panel-template-32"></a>
<details>
<summary>form/protocol/openconnect.html</summary>

[web/html/form/protocol/openconnect.html](web/html/form/protocol/openconnect.html)

Tuan rumah · Tidak ada · Terima · Iklankan alamat server alternatif (host relai/port-forward) di kredensial yang diekspor dan info akun, bukan di host panel. Tambahkan satu entri per titik akhir. · Memungkinkan klien yang terhubung untuk saling menghubungi · Juga menjangkau klien dari inbound lainnya (kedua inbound harus mengaktifkan ini) · Ditugaskan secara otomatis saat disimpan · Blok bersebelahan yang dikelola otomatis (10.4.x). Tumbuh secara otomatis seiring bertambahnya klien. · Sumber Sertifikat · Klien ke Klien · Konten · Lintas Masuk · Proksi Eksternal · Hasilkan Sertifikat yang Ditandatangani Sendiri · Rentang IP · Jalur · Tolak · Sertifikat TLS · Batas Pengguna · Strategi Batas Pengguna · Ketika sebuah akun sudah mencapai batas perangkatnya dan perangkat lain terhubung: tolak yang baru, atau terima dan putuskan sambungan perangkat tertua akun tersebut. · Pelabuhan · Sertifikat · Jalur Sertifikat · Jalur Kunci · Sertifikat Server · Kunci Server · Perangkat simultan maksimum per akun, masing-masing dengan IP terowongannya sendiri. Default 10, maksimum 64. Nol mencadangkan 16 alamat IP per akun dan tidak berarti tidak terbatas. · Gunakan jalur sertifikat TLS panel · Kedaluwarsa · Ditandatangani sendiri · Catatan

</details>

<a id="panel-template-33"></a>
<details>
<summary>form/protocol/openvpn.html</summary>

[web/html/form/protocol/openvpn.html](web/html/form/protocol/openvpn.html)

Tuan rumah · Terima · AEAD, modern · Semua Perangkat · Memungkinkan klien yang terhubung untuk saling menghubungi · Juga menjangkau klien dari inbound lainnya (kedua inbound harus mengaktifkan ini) · Ditugaskan secara otomatis saat disimpan · CBC, warisan · Sumber Sertifikat · Sertifikat · Konfigurasi Klien Konfigurasi · Klien ke Klien · Konten · Konten: menempelkan atau menghasilkan PEM yang disimpan di panel. Jalur File: arahkan OpenVPN ke file sertifikat yang sudah ada di server — tidak ada yang dibuat atau ditulis. · Lintas Masuk · Kustom · Proksi Eksternal · Jalur File · Nama Ramah · Hasilkan CA yang Ditandatangani Sendiri · Rentang IP · Nama yang ditampilkan untuk profil yang diimpor di OpenVPN Connect, ditulis ke dalam .ovpn sebagai `setenv FRIENDLY_NAME`. Biarkan kosong untuk menghilangkannya, dan aplikasi akan kembali ke nama file. · Perangkat Baru · Perangkat Lama · Tolak · Konfigurasi TCP (.ovpn) · Konfigurasi UDP (.ovpn) Konfigurasi · Batas Pengguna · Strategi Batas Pengguna · Ketika sebuah akun sudah mencapai batas perangkatnya dan perangkat lain terhubung: tolak yang baru, atau terima dan putuskan sambungan perangkat tertua akun tersebut. · Bungkus saluran kontrol TLS dalam kunci yang dibagikan sebelumnya, yang menyembunyikan jabat tangan dari probe. Opsional: matikan dan tidak diperlukan kunci. Mengubah ini menjadi inbound langsung berarti setiap klien harus mengimpor ulang profilnya. · Pelabuhan · Dibuat secara otomatis · Dibuat secara otomatis dari CA · Blok alamat yang dikelola secara otomatis. UDP menggunakan 10.2.x dan TCP menggunakan rentang 10.3.x yang sesuai. Blok tersebut bertambah seiring bertambahnya klien. · File Sertifikat CA · Kunci CA · Modus · Sertifikat Server · File Sertifikat Server · Kunci Server · File Kunci Server · Perangkat simultan maksimum per akun, masing-masing dengan IP terowongannya sendiri. Default 10, maksimum 64. Nol mencadangkan 16 alamat IP per akun dan tidak berarti tidak terbatas. · TLS-File Kunci Kriptografi · Sertifikat CA · Kunci tls-crypt · Catatan

</details>

<a id="panel-template-34"></a>
<details>
<summary>form/protocol/pptp.html</summary>

[web/html/form/protocol/pptp.html](web/html/form/protocol/pptp.html)

Tuan rumah · Terima · Iklankan alamat server alternatif (host relai/port-forward) di kredensial yang diekspor dan info akun, bukan di host panel. Tambahkan satu entri per titik akhir. · Memungkinkan klien yang terhubung untuk saling menghubungi · Juga menjangkau klien dari inbound lainnya (kedua inbound harus mengaktifkan ini) · Klien ke Klien · Lintas Masuk · Proksi Eksternal · Rentang IP · Tolak · Batas Pengguna · Strategi Batas Pengguna · Ketika sebuah akun sudah mencapai batas perangkatnya dan perangkat lain terhubung: tolak yang baru, atau terima dan putuskan sambungan perangkat tertua akun tersebut. · Pelabuhan · Biarkan kosong untuk menetapkan rentang secara otomatis. Rentang baru ditambahkan ketika rentang saat ini sudah penuh. · Perangkat simultan maksimum per akun, masing-masing dengan IP terowongannya sendiri. Default 10, maksimum 64. Nol mencadangkan 16 alamat IP per akun dan tidak berarti tidak terbatas. · Catatan

</details>

<a id="panel-template-35"></a>
<details>
<summary>form/protocol/shadowsocks.html</summary>

[web/html/form/protocol/shadowsocks.html](web/html/form/protocol/shadowsocks.html)

Enkripsi · Jumlah Klien · Kata Sandi · Klien · Surel · Jaringan · Setel ulang

</details>

<a id="panel-template-36"></a>
<details>
<summary>form/protocol/socks.html</summary>

[web/html/form/protocol/socks.html](web/html/form/protocol/socks.html)

Aktifkan · Kata Sandi · Nama Pengguna

</details>

<a id="panel-template-37"></a>
<details>
<summary>form/protocol/ssh.html</summary>

[web/html/form/protocol/ssh.html](web/html/form/protocol/ssh.html)

Tuan rumah · Terima · Titik Akhir Alternatif (relai/host CDN:port) ditulis ke dalam konfigurasi klien yang dihasilkan, bukan alamat server ini. Tinggalkan untuk menggunakan panel host. · Proksi Eksternal · Batas IP · Strategi Batas IP · Tolak · Ketika sebuah akun sudah mencapai batas IP-nya dan IP klien baru terhubung: tolak yang baru, atau terima dan putuskan sambungan IP terlama akun tersebut (semua sesinya). · Pelabuhan · IP sumber simultan maksimum per akun: default 10, maksimum 64, nol tidak terbatas. Perangkat di belakang satu NAT dihitung sebagai satu IP. Pada batasnya, tolak IP baru atau keluarkan IP terlama. · Catatan

</details>

<a id="panel-template-38"></a>
<details>
<summary>form/protocol/sstp.html</summary>

[web/html/form/protocol/sstp.html](web/html/form/protocol/sstp.html)

Tuan rumah · Tidak ada · Terima · Iklankan alamat server alternatif (host relai/port-forward) di kredensial yang diekspor dan info akun, bukan di host panel. Tambahkan satu entri per titik akhir. · Memungkinkan klien yang terhubung untuk saling menghubungi · Juga menjangkau klien dari inbound lainnya (kedua inbound harus mengaktifkan ini) · Ditugaskan secara otomatis saat disimpan · Blok bersebelahan yang dikelola otomatis (10.5.x). Tumbuh secara otomatis seiring bertambahnya klien. · Sumber Sertifikat · Klien ke Klien · Konten · Lintas Masuk · Proksi Eksternal · Hasilkan Sertifikat yang Ditandatangani Sendiri · Rentang IP · Jalur · Tolak · Sertifikat TLS · Batas Pengguna · Strategi Batas Pengguna · Ketika sebuah akun sudah mencapai batas perangkatnya dan perangkat lain terhubung: tolak yang baru, atau terima dan putuskan sambungan perangkat tertua akun tersebut. · Pelabuhan · Sertifikat · Jalur Sertifikat · Jalur Kunci · Sertifikat Server · Kunci Server · Perangkat simultan maksimum per akun, masing-masing dengan IP terowongannya sendiri. Default 10, maksimum 64. Nol mencadangkan 16 alamat IP per akun dan tidak berarti tidak terbatas. · Gunakan jalur sertifikat TLS panel · Kedaluwarsa · Ditandatangani sendiri · Catatan

</details>

<a id="panel-template-39"></a>
<details>
<summary>form/protocol/trojan.html</summary>

[web/html/form/protocol/trojan.html](web/html/form/protocol/trojan.html)

Jumlah Klien · Kata Sandi · Klien · Surel · Penggantian · Jalur

</details>

<a id="panel-template-40"></a>
<details>
<summary>form/protocol/tuic.html</summary>

[web/html/form/protocol/tuic.html](web/html/form/protocol/tuic.html)

Jumlah Klien · UUID · Jabat Tangan 0-RTT · Batas Waktu Otentikasi · Pengendalian Kemacetan · Detak jantung · Berapa lama koneksi yang baru dibuka mungkin tetap tidak diautentikasi sebelum server memutuskannya. Pendek itu bagus: inilah yang menghentikan rekan yang tidak diautentikasi untuk membiarkan status QUIC tetap terbuka. Naikkan hanya jika klien pada jalur yang sangat lambat terputus sebelum mereka selesai mengautentikasi. · Interval antara paket tetap hidup pada koneksi menganggur. Inilah yang membuat pemetaan NAT atau firewall tetap hidup sehingga terowongan yang menganggur tidak mati secara diam-diam. Lebih rendah lebih kuat di balik NAT yang agresif dan menghabiskan lebih banyak baterai dan lalu lintas. · Kata Sandi · Pengontrol kemacetan QUIC untuk pendengar ini. BBR biasanya menang pada jalur lossy atau jarak jauh karena BBR mengukur bandwidth dibandingkan mundur pada setiap paket yang hilang, itulah yang menjadikan TUIC layak untuk digunakan. Kubik adalah default yang aman dan dipahami dengan baik serta cocok dengan aliran jaringan TCP. New Reno lebih tua dan lebih lembut, berguna terutama ketika BBR memadati lalu lintas lain di jalur kecil. · detik · Batas Waktu UDP · Klien · Surel · Batas waktu menganggur sisi server untuk asosiasi UDP. Berikan waktu yang cukup untuk permainan idle atau sesi suara. · Izinkan klien yang kembali mengirimkan permintaan pertamanya dengan paket pembuka. Ini menghemat satu perjalanan pulang pergi, namun permintaan pertama dapat diputar ulang. Aktifkan hanya jika klien mendukungnya. · Klien harus menyetel ALPN ke h3 · TUIC memerlukan h3 di ALPN. Tautan yang dihasilkan sudah menyertakannya. Saat memasukkan profil secara manual, atur nilai ini untuk menghindari kegagalan jabat tangan TLS.

</details>

<a id="panel-template-41"></a>
<details>
<summary>form/protocol/tun.html</summary>

[web/html/form/protocol/tun.html](web/html/form/protocol/tun.html)

Nama Antarmuka · MTU IPv4 · Otomatis · Keluar Otomatis · Tabel Perutean Otomatis · Server DNS · Gerbang · Unit Transmisi Maksimum. Ukuran maksimum paket data. Standar adalah 1500 · Nama antarmuka TUN. Standar adalah 'xray0' · Level Pengguna · Semua koneksi yang dibuat melalui inbound ini akan menggunakan level pengguna ini. Standar adalah 0

</details>

<a id="panel-template-42"></a>
<details>
<summary>form/protocol/vless.html</summary>

[web/html/form/protocol/vless.html](web/html/form/protocol/vless.html)

Enkripsi · Tidak ada · Jumlah Klien · Jelas · Aliran · Dapatkan kunci baru · ML-KEM-768 (Pasca-Quantum) · Acak · Setel ulang · VLESS melalui TLS atau REALITY pada transportasi TCP menginginkan xtls-rprx-vision. Biarkan di Tidak Ada untuk transportasi lainnya. · X25519 (bukan Pasca-Quantum) · Klien · Pengaturan Klien · Pengaturan protokol yang berlaku untuk setiap akun yang dilayani pada inbound ini. · Surel · Penggantian · Benih Vision · Otentikasi · Jalur

</details>

<a id="panel-template-43"></a>
<details>
<summary>form/protocol/vmess.html</summary>

[web/html/form/protocol/vmess.html](web/html/form/protocol/vmess.html)

Jumlah Klien · Klien · Surel · Keamanan

</details>

<a id="panel-template-44"></a>
<details>
<summary>form/protocol/wgc.html</summary>

[web/html/form/protocol/wgc.html](web/html/form/protocol/wgc.html)

Tuan rumah · Terima · Memungkinkan klien yang terhubung untuk saling menghubungi · Juga menjangkau klien dari inbound lainnya (kedua inbound harus mengaktifkan ini) · Titik Akhir Alternatif (relai/host CDN:port) ditulis ke dalam konfigurasi klien dan QR yang dihasilkan, bukan alamat server ini. Klien menghubungi yang pertama berhasil. Tinggalkan untuk menggunakan panel host. · Ditugaskan secara otomatis saat disimpan · Blok bersebelahan yang dikelola otomatis (10.7.x). Tumbuh secara otomatis seiring bertambahnya klien. · Klien ke Klien · Lintas Masuk · Proksi Eksternal · Rentang IP · Kunci yang dibagikan sebelumnya · Tolak · Kunci Publik Server · Batas Pengguna · Strategi Batas Pengguna · Ketika sebuah akun sudah mencapai batas perangkatnya dan perangkat lain terhubung: tolak yang baru, atau terima dan putuskan sambungan perangkat tertua akun tersebut. · Pelabuhan · Perlindungan ekstra simetris opsional. Server menghasilkan kunci yang dibagikan sebelumnya per akun; tidak diperlukan kunci manual. · Slot perangkat per akun. Setiap slot mendapatkan kunci, konfigurasi, dan IP terowongannya sendiri. Gunakan konfigurasi terpisah di setiap perangkat; menggunakan kembali satu konfigurasi akan berbagi satu slot. · Kunci publik server dihasilkan secara otomatis ketika masuk disimpan. · Catatan

</details>

<a id="panel-template-45"></a>
<details>
<summary>form/protocol/wireguard.html</summary>

[web/html/form/protocol/wireguard.html](web/html/form/protocol/wireguard.html)

Tetap Hidup · Tanpa Kernel Tun · Teman sejawat · IP yang Diizinkan · Jaringan Klien · Kumpulan alamat terowongan klien. Alamat pertamanya milik inbound ini sendiri, jadi /24 melayani 253 perangkat. · Perangkat per Klien · Berapa pasang kunci yang didapat setiap akun. Dua perangkat WireGuard tidak bisa berbagi satu pasang. · Xray tidak melaporkan trafik per peer WireGuard, jadi klien di inbound ini tidak mengakumulasi penggunaan: kuotanya tidak pernah habis dan tidak pernah terlihat online. Kedaluwarsa, sakelar aktif, dan penghapusan tetap bekerja. · Kunci Pra-Bagi · Kunci Publik · Kunci Rahasia · Setel ulang

</details>

<a id="panel-template-46"></a>
<details>
<summary>form/protocol_legacy/awg.html</summary>

[web/html/form/protocol_legacy/awg.html](web/html/form/protocol_legacy/awg.html)

Tuan rumah · Terima · Memungkinkan klien yang terhubung untuk saling menghubungi · Juga menjangkau klien dari inbound lainnya (kedua inbound harus mengaktifkan ini) · Titik Akhir Alternatif (relai/host CDN:port) ditulis ke dalam konfigurasi klien dan QR yang dihasilkan, bukan alamat server ini. Klien menghubungi yang pertama berhasil. Tinggalkan untuk menggunakan panel host. · Ditugaskan secara otomatis saat disimpan · Blok bersebelahan yang dikelola secara otomatis. Tumbuh secara otomatis seiring bertambahnya klien. · Klien ke Klien · Lintas Masuk · Parameter kebingungan DPI. Ini harus cocok di klien, yang konfigurasi dan QR-nya dibuat secara otomatis, sehingga Anda jarang perlu menyentuhnya. Header ajaib (H1-H4) dicetak oleh server. · Proksi Eksternal · Rentang IP · Kunci yang dibagikan sebelumnya · Tolak · Kunci Publik Server · Batas Pengguna · Strategi Batas Pengguna · Ketika sebuah akun sudah mencapai batas perangkatnya dan perangkat lain terhubung: tolak yang baru, atau terima dan putuskan sambungan perangkat tertua akun tersebut. · Pelabuhan · Perlindungan ekstra simetris opsional. Server menghasilkan kunci yang dibagikan sebelumnya per akun; tidak diperlukan kunci manual. · Slot perangkat per akun. Setiap slot mendapatkan kunci, konfigurasi, dan IP terowongannya sendiri. Gunakan konfigurasi terpisah di setiap perangkat; menggunakan kembali satu konfigurasi akan berbagi satu slot. · Jumlah paket sampah yang dikirim sebelum jabat tangan AmneziaWG. · Data sampah ditambahkan ke paket jabat tangan awal. · Data sampah ditambahkan ke respons jabat tangan. · Header yang dibuat server untuk paket cookie. · Header yang dibuat server untuk jabat tangan awal. · Header yang dibuat server untuk respons jabat tangan. · Header yang dibuat server untuk paket transport. · Ukuran paket sampah maksimum, dalam byte. · Ukuran paket sampah minimum, dalam byte. · Kunci publik server dihasilkan secara otomatis ketika masuk disimpan. · Catatan

</details>

<a id="panel-template-47"></a>
<details>
<summary>form/protocol_legacy/gre.html</summary>

[web/html/form/protocol_legacy/gre.html](web/html/form/protocol_legacy/gre.html)

0 = default kernel · Memungkinkan klien yang terhubung untuk saling menghubungi · Izinkan Tidak Terenkripsi · Juga menerima GRE yang dibungkus dengan UDP (FOU), untuk rekan di belakang NAT yang tidak dapat melewati protokol 47. HANYA LINUX DAN OPENWRT: MikroTik, Cisco dan Keenetic tidak mengimplementasikan FOU, itulah sebabnya ini terpisah dari switch IPsec dan bukan dibundel dengannya. Rekan-rekan yang tidak menggunakannya tidak terpengaruh. Mengharuskan IP publik rekan diisi pada akun: rekan yang dikosongkan (dinamis) selalu disajikan melalui GRE biasa, karena lalu lintas yang dibungkus UDP tidak membawa apa pun sehingga server dapat mempelajari perubahan alamat. · Juga menjangkau klien dari inbound lainnya (kedua inbound harus mengaktifkan ini) · Ditugaskan secara otomatis saat disimpan · Blok bersebelahan yang dikelola secara otomatis. Tumbuh secara otomatis seiring bertambahnya klien. · Klien ke Klien · Lintas Masuk · Pelabuhan FOU · Rentang IP · IPsec PSK · Tetap menerima terowongan yang datang TANPA IPsec. Matikan ini untuk memerlukan enkripsi: paket protokol-47 yang kosong kemudian dibuang, sehingga router apa pun yang masih dikonfigurasi untuk GRE biasa berhenti bekerja. Biarkan aktif saat memigrasikan pelanggan yang sudah ada. · Biarkan di 0 agar kernel memilih, yang hampir selalu benar: nilai yang benar berbeda untuk setiap mode (1476 untuk GRE biasa, lebih sedikit untuk FOU atau IPsec) dan kernel sudah mengetahui mana yang berlaku. GRE tidak menegosiasikan MTU, jadi atur juga di router jika Anda menimpanya. · TTL luar dari paket yang dienkapsulasi. · router rekan · enkapsulasi UDP · Port UDP yang diikat oleh pendengar FOU. Harus cocok dengan encap-dport pada rekannya. · Batas Pengguna · Bungkus terowongan dalam IPsec (mode transportasi ESP) pada daemon strongSwan bersama panel. Di router ini adalah rekan IPsec ditambah kebijakan untuk protokol GRE dengan terowongan=no. · Router rekan diperbolehkan per akun. Masing-masing menggunakan satu alamat terowongan. Konfigurasikan IP publik setiap rekan di akun klien. Nol cadangan 16 slot; maksimal 64. · Kunci yang dibagikan sebelumnya untuk otentikasi router. Kunci dihasilkan secara otomatis; gantilah jika Anda memerlukan kunci yang berbeda. · FOU (enkapsulasi UDP) · Kunci Pra-Berbagi IPSec · IPsec

</details>

<a id="panel-template-48"></a>
<details>
<summary>form/protocol_legacy/ikev2.html</summary>

[web/html/form/protocol_legacy/ikev2.html](web/html/form/protocol_legacy/ikev2.html)

Tuan rumah · Tidak ada · Terima · Iklankan alamat server alternatif (host relai/port-forward) di kredensial yang diekspor dan info akun, bukan di host panel. Tambahkan satu entri per titik akhir. · Memungkinkan klien yang terhubung untuk saling menghubungi · Juga menjangkau klien dari inbound lainnya (kedua inbound harus mengaktifkan ini) · Ditugaskan secara otomatis saat disimpan · Mode Otentikasi · Blok bersebelahan yang dikelola otomatis (10.6.x). Tumbuh secara otomatis seiring bertambahnya klien. · Sumber Sertifikat · Klien ke Klien · Konten · Lintas Masuk · EAP-MSCHAPv2 (nama pengguna/kata sandi) · Proksi Eksternal · Hasilkan · Hasilkan Sertifikat yang Ditandatangani Sendiri · Bagaimana klien mengautentikasi. EAP-MSCHAPv2 menggunakan nama pengguna/kata sandi setiap akun. PSK menggunakan satu rahasia bersama untuk semua orang. EAP-TLS memerlukan sertifikat klien per perangkat. · Rentang IP · Sertifikat bersama (EAP-TLS) · Jalur · PSK (rahasia bersama) · Tolak · Sertifikat TLS · Batas Pengguna · Strategi Batas Pengguna · Ketika sebuah akun sudah mencapai batas perangkatnya dan perangkat lain terhubung: tolak yang baru, atau terima dan putuskan sambungan perangkat tertua akun tersebut. · Pelabuhan · Sertifikat · server deteksi otomatis IP · Jalur Sertifikat · Jalur Kunci · Alamat Server (SAN) · Sertifikat Server · Kunci Server · rahasia bersama untuk semua klien · Perangkat simultan maksimum per akun, masing-masing dengan IP terowongannya sendiri. Default 10, maksimum 64. Nol mencadangkan 16 alamat IP per akun dan tidak berarti tidak terbatas. · Gunakan jalur sertifikat TLS panel · Semua perangkat menggunakan kunci yang dibagikan sebelumnya yang sama. Masuk ini memiliki satu akun yang memiliki perutean, kuota lalu lintas, dan batas perangkat. Edit akun itu secara normal; perangkat tidak memasukkan nama pengguna atau kata sandi terpisah. · PSK menggunakan satu kunci bersama untuk setiap perangkat · Kedaluwarsa · Ditandatangani sendiri · Kunci Pra-Berbagi · Catatan

</details>

<a id="panel-template-49"></a>
<details>
<summary>form/protocol_legacy/l2tp.html</summary>

[web/html/form/protocol_legacy/l2tp.html](web/html/form/protocol_legacy/l2tp.html)

Tuan rumah · Terima · Iklankan alamat server alternatif (host relai/port-forward) di kredensial yang diekspor dan info akun, bukan di host panel. Tambahkan satu entri per titik akhir. · Izinkan klien terhubung tanpa enkripsi IPsec (L2TP mentah pada port 1701) · Memungkinkan klien yang terhubung untuk saling menghubungi · Izinkan Mentah (tanpa PSK) · Juga menjangkau klien dari inbound lainnya (kedua inbound harus mengaktifkan ini) · Klien ke Klien · Lintas Masuk · Proksi Eksternal · Rentang IP · IPsec PSK · Tolak · Batas Pengguna · Strategi Batas Pengguna · Ketika sebuah akun sudah mencapai batas perangkatnya dan perangkat lain terhubung: tolak yang baru, atau terima dan putuskan sambungan perangkat tertua akun tersebut. · Pelabuhan · Biarkan kosong untuk menetapkan rentang secara otomatis. Rentang baru ditambahkan ketika rentang saat ini sudah penuh. · Perangkat simultan maksimum per akun, masing-masing dengan IP terowongannya sendiri. Default 10, maksimum 64. Nol mencadangkan 16 alamat IP per akun dan tidak berarti tidak terbatas. · IPsec · Kunci Pra-Berbagi · Catatan

</details>

<a id="panel-template-50"></a>
<details>
<summary>form/protocol_legacy/mtproto.html</summary>

[web/html/form/protocol_legacy/mtproto.html](web/html/form/protocol_legacy/mtproto.html)

Tuan rumah · Titik Akhir Alternatif (relai/host CDN:port) ditulis ke tautan tg:// setiap akun, bukan alamat server ini. Akun dengan kumpulan Proksi Eksternalnya sendiri akan menggunakan itu sebagai ganti ini. Tinggalkan untuk menggunakan panel host. · Proksi Eksternal · Pelabuhan · Tag iklan hanya terhitung jika lalu lintas melewati relai perantara Telegram, dan jalur itu adalah properti dari proses proxy. Selama tag disetel, semua akun pada inbound ini keluar langsung dari server ini dan aturan routing keluar Anda tidak berlaku untuk satu pun. Telegram menurunkan kunci sesi proxy perantara dari IP dan port keluar server ini, sehingga mengirim lalu lintas itu lewat Xray akan mengubah port dan merusak handshake. Kosongkan Tag Iklan untuk merutekan inbound ini melalui Xray. · Tag Iklan mematikan routing Xray untuk inbound ini · Mode Klasik · Transport terobfuskasi yang asli (tanpa awalan pada secret). Dukungannya luas tetapi paling mudah dikenali DPI. Jika mati, proxy menolak secret polos. · Mode Aman (dd) · Mode padding acak (awalan dd pada secret). Menyembunyikan pola panjang paket dari DPI. · Mode FakeTLS (ee) · FakeTLS (awalan ee pada secret): lalu lintas tampak seperti sesi HTTPS biasa ke domain di bawah. Mode paling tahan sensor. · Domain FakeTLS · Domain yang ditiru oleh tautan FakeTLS, dikodekan ke dalam setiap secret ee pada inbound ini. Pilih situs HTTPS yang nyata, dapat diakses, masuk akal, dan tidak diblokir. Mengubahnya membatalkan tautan ee yang sudah dibagikan. · Batas Pengguna · Jumlah maksimum IP klien bersamaan per akun, diterapkan oleh proxy itu sendiri (koneksi berlebih ditolak). Nilai bawaannya adalah 10; 0 bukan berarti tanpa batas, melainkan mengizinkan 16. Perangkat yang berbagi satu IP di belakang NAT dihitung satu. · Catatan

</details>

<a id="panel-template-51"></a>
<details>
<summary>form/protocol_legacy/openconnect.html</summary>

[web/html/form/protocol_legacy/openconnect.html](web/html/form/protocol_legacy/openconnect.html)

Tuan rumah · Tidak ada · Terima · Iklankan alamat server alternatif (host relai/port-forward) di kredensial yang diekspor dan info akun, bukan di host panel. Tambahkan satu entri per titik akhir. · Memungkinkan klien yang terhubung untuk saling menghubungi · Juga menjangkau klien dari inbound lainnya (kedua inbound harus mengaktifkan ini) · Ditugaskan secara otomatis saat disimpan · Blok bersebelahan yang dikelola otomatis (10.4.x). Tumbuh secara otomatis seiring bertambahnya klien. · Sumber Sertifikat · Klien ke Klien · Konten · Lintas Masuk · Proksi Eksternal · Hasilkan Sertifikat yang Ditandatangani Sendiri · Rentang IP · Jalur · Tolak · Sertifikat TLS · Batas Pengguna · Strategi Batas Pengguna · Ketika sebuah akun sudah mencapai batas perangkatnya dan perangkat lain terhubung: tolak yang baru, atau terima dan putuskan sambungan perangkat tertua akun tersebut. · Pelabuhan · Sertifikat · Jalur Sertifikat · Jalur Kunci · Sertifikat Server · Kunci Server · Perangkat simultan maksimum per akun, masing-masing dengan IP terowongannya sendiri. Default 10, maksimum 64. Nol mencadangkan 16 alamat IP per akun dan tidak berarti tidak terbatas. · Gunakan jalur sertifikat TLS panel · Kedaluwarsa · Ditandatangani sendiri · Catatan

</details>

<a id="panel-template-52"></a>
<details>
<summary>form/protocol_legacy/openvpn.html</summary>

[web/html/form/protocol_legacy/openvpn.html](web/html/form/protocol_legacy/openvpn.html)

Tuan rumah · Terima · Semua Perangkat · Memungkinkan klien yang terhubung untuk saling menghubungi · Juga menjangkau klien dari inbound lainnya (kedua inbound harus mengaktifkan ini) · Ditugaskan secara otomatis saat disimpan · Sumber Sertifikat · Sertifikat · Konfigurasi Klien Konfigurasi · Klien ke Klien · Konten · Konten: menempelkan atau menghasilkan PEM yang disimpan di panel. Jalur File: arahkan OpenVPN ke file sertifikat yang sudah ada di server — tidak ada yang dibuat atau ditulis. · Lintas Masuk · Kustom · Proksi Eksternal · Jalur File · Nama Ramah · Hasilkan CA yang Ditandatangani Sendiri · Rentang IP · Nama yang ditampilkan untuk profil yang diimpor di OpenVPN Connect, ditulis ke dalam .ovpn sebagai `setenv FRIENDLY_NAME`. Biarkan kosong untuk menghilangkannya, dan aplikasi akan kembali ke nama file. · Perangkat Baru · Perangkat Lama · Tolak · Konfigurasi TCP (.ovpn) · Konfigurasi UDP (.ovpn) Konfigurasi · Batas Pengguna · Strategi Batas Pengguna · Ketika sebuah akun sudah mencapai batas perangkatnya dan perangkat lain terhubung: tolak yang baru, atau terima dan putuskan sambungan perangkat tertua akun tersebut. · Bungkus saluran kontrol TLS dalam kunci yang dibagikan sebelumnya, yang menyembunyikan jabat tangan dari probe. Opsional: matikan dan tidak diperlukan kunci. Mengubah ini menjadi inbound langsung berarti setiap klien harus mengimpor ulang profilnya. · Pelabuhan · AEAD — modern · Dibuat secara otomatis · Dibuat secara otomatis dari CA · Blok alamat yang dikelola secara otomatis. UDP menggunakan 10.2.x dan TCP menggunakan rentang 10.3.x yang sesuai. Blok tersebut bertambah seiring bertambahnya klien. · File Sertifikat CA · Kunci CA · CBC — warisan · Modus · Sertifikat Server · File Sertifikat Server · Kunci Server · File Kunci Server · Perangkat simultan maksimum per akun, masing-masing dengan IP terowongannya sendiri. Default 10, maksimum 64. Nol mencadangkan 16 alamat IP per akun dan tidak berarti tidak terbatas. · TLS-File Kunci Kriptografi · Sertifikat CA · Kunci tls-crypt · Catatan

</details>

<a id="panel-template-53"></a>
<details>
<summary>form/protocol_legacy/pptp.html</summary>

[web/html/form/protocol_legacy/pptp.html](web/html/form/protocol_legacy/pptp.html)

Tuan rumah · Terima · Iklankan alamat server alternatif (host relai/port-forward) di kredensial yang diekspor dan info akun, bukan di host panel. Tambahkan satu entri per titik akhir. · Memungkinkan klien yang terhubung untuk saling menghubungi · Juga menjangkau klien dari inbound lainnya (kedua inbound harus mengaktifkan ini) · Klien ke Klien · Lintas Masuk · Proksi Eksternal · Rentang IP · Tolak · Batas Pengguna · Strategi Batas Pengguna · Ketika sebuah akun sudah mencapai batas perangkatnya dan perangkat lain terhubung: tolak yang baru, atau terima dan putuskan sambungan perangkat tertua akun tersebut. · Pelabuhan · Biarkan kosong untuk menetapkan rentang secara otomatis. Rentang baru ditambahkan ketika rentang saat ini sudah penuh. · Perangkat simultan maksimum per akun, masing-masing dengan IP terowongannya sendiri. Default 10, maksimum 64. Nol mencadangkan 16 alamat IP per akun dan tidak berarti tidak terbatas. · Catatan

</details>

<a id="panel-template-54"></a>
<details>
<summary>form/protocol_legacy/ssh.html</summary>

[web/html/form/protocol_legacy/ssh.html](web/html/form/protocol_legacy/ssh.html)

Tuan rumah · Terima · Titik Akhir Alternatif (relai/host CDN:port) ditulis ke dalam konfigurasi klien yang dihasilkan, bukan alamat server ini. Tinggalkan untuk menggunakan panel host. · Proksi Eksternal · Batas IP · Strategi Batas IP · Tolak · Ketika sebuah akun sudah mencapai batas IP-nya dan IP klien baru terhubung: tolak yang baru, atau terima dan putuskan sambungan IP terlama akun tersebut (semua sesinya). · Pelabuhan · IP sumber simultan maksimum per akun: default 10, maksimum 64, nol tidak terbatas. Perangkat di belakang satu NAT dihitung sebagai satu IP. Pada batasnya, tolak IP baru atau keluarkan IP terlama. · Catatan

</details>

<a id="panel-template-55"></a>
<details>
<summary>form/protocol_legacy/sstp.html</summary>

[web/html/form/protocol_legacy/sstp.html](web/html/form/protocol_legacy/sstp.html)

Tuan rumah · Tidak ada · Terima · Iklankan alamat server alternatif (host relai/port-forward) di kredensial yang diekspor dan info akun, bukan di host panel. Tambahkan satu entri per titik akhir. · Memungkinkan klien yang terhubung untuk saling menghubungi · Juga menjangkau klien dari inbound lainnya (kedua inbound harus mengaktifkan ini) · Ditugaskan secara otomatis saat disimpan · Blok bersebelahan yang dikelola otomatis (10.5.x). Tumbuh secara otomatis seiring bertambahnya klien. · Sumber Sertifikat · Klien ke Klien · Konten · Lintas Masuk · Proksi Eksternal · Hasilkan Sertifikat yang Ditandatangani Sendiri · Rentang IP · Jalur · Tolak · Sertifikat TLS · Batas Pengguna · Strategi Batas Pengguna · Ketika sebuah akun sudah mencapai batas perangkatnya dan perangkat lain terhubung: tolak yang baru, atau terima dan putuskan sambungan perangkat tertua akun tersebut. · Pelabuhan · Sertifikat · Jalur Sertifikat · Jalur Kunci · Sertifikat Server · Kunci Server · Perangkat simultan maksimum per akun, masing-masing dengan IP terowongannya sendiri. Default 10, maksimum 64. Nol mencadangkan 16 alamat IP per akun dan tidak berarti tidak terbatas. · Gunakan jalur sertifikat TLS panel · Kedaluwarsa · Ditandatangani sendiri · Catatan

</details>

<a id="panel-template-56"></a>
<details>
<summary>form/protocol_legacy/vless.html</summary>

[web/html/form/protocol_legacy/vless.html](web/html/form/protocol_legacy/vless.html)

Enkripsi · Tidak ada · Jumlah Klien · Jelas · Aliran · Dapatkan kunci baru · ML-KEM-768 (Pasca-Quantum) · Acak · Setel ulang · VLESS melalui TLS atau REALITY pada transportasi TCP menginginkan xtls-rprx-vision. Biarkan di Tidak Ada untuk transportasi lainnya. · X25519 (bukan Pasca-Quantum) · Klien · Pengaturan Klien · Pengaturan protokol yang berlaku untuk setiap akun yang dilayani pada inbound ini. · Surel · Penggantian · Benih Vision · Otentikasi · Jalur

</details>

<a id="panel-template-57"></a>
<details>
<summary>form/protocol_legacy/wgc.html</summary>

[web/html/form/protocol_legacy/wgc.html](web/html/form/protocol_legacy/wgc.html)

Tuan rumah · Terima · Memungkinkan klien yang terhubung untuk saling menghubungi · Juga menjangkau klien dari inbound lainnya (kedua inbound harus mengaktifkan ini) · Titik Akhir Alternatif (relai/host CDN:port) ditulis ke dalam konfigurasi klien dan QR yang dihasilkan, bukan alamat server ini. Klien menghubungi yang pertama berhasil. Tinggalkan untuk menggunakan panel host. · Ditugaskan secara otomatis saat disimpan · Blok bersebelahan yang dikelola otomatis (10.7.x). Tumbuh secara otomatis seiring bertambahnya klien. · Klien ke Klien · Lintas Masuk · Proksi Eksternal · Rentang IP · Kunci yang dibagikan sebelumnya · Tolak · Kunci Publik Server · Batas Pengguna · Strategi Batas Pengguna · Ketika sebuah akun sudah mencapai batas perangkatnya dan perangkat lain terhubung: tolak yang baru, atau terima dan putuskan sambungan perangkat tertua akun tersebut. · Pelabuhan · Perlindungan ekstra simetris opsional. Server menghasilkan kunci yang dibagikan sebelumnya per akun; tidak diperlukan kunci manual. · Slot perangkat per akun. Setiap slot mendapatkan kunci, konfigurasi, dan IP terowongannya sendiri. Gunakan konfigurasi terpisah di setiap perangkat; menggunakan kembali satu konfigurasi akan berbagi satu slot. · Kunci publik server dihasilkan secara otomatis ketika masuk disimpan. · Catatan

</details>

<a id="panel-template-58"></a>
<details>
<summary>form/reality_settings.html</summary>

[web/html/form/reality_settings.html](web/html/form/reality_settings.html)

Jelas · Kunci Pribadi · Kunci Publik · Dapatkan Sertifikat Baru · Dapatkan Benih Baru · Klien Maks Ver · Perbedaan Waktu Maks (ms) · Klien Min Ver · mldsa65 Verifikasi · ID pendek · Tunjukkan · Sasaran · Setel ulang

</details>

<a id="panel-template-59"></a>
<details>
<summary>form/sniffing.html</summary>

[web/html/form/sniffing.html](web/html/form/sniffing.html)

Aktif · Disarankan untuk tetap menggunakan pengaturan default · Domain Dikecualikan · IP Dikecualikan · Hanya Metadata · Hanya Rute

</details>

<a id="panel-template-60"></a>
<details>
<summary>form/stream/external_proxy.html</summary>

[web/html/form/stream/external_proxy.html](web/html/form/stream/external_proxy.html)

Tuan rumah · Tidak ada · Proksi Eksternal · Pelabuhan · Sama · Paksa TLS · Catatan

</details>

<a id="panel-template-61"></a>
<details>
<summary>form/stream/stream_finalmask.html</summary>

[web/html/form/stream/stream_finalmask.html](web/html/form/stream/stream_finalmask.html)

Klien · Acak · Himpunan · data biner · Kecepatan unduh Brutal · Kecepatan unggah Brutal · Kemacetan · Tabel Kustom · Tabel Khusus · Men-debug · Penundaan · Penundaan (md) · Nonaktifkan Jalur MTU Dis · Paksa Brutal · Fragmen · Kustom Tajuk · Tajuk DNS · Tajuk DTLS 1.2 · Tajuk SRTP · Tajuk uTP · Video Tajuk WeChat · Tajuk WireGuard · Interval Hop · Pelabuhan Hop · Init Jendela Sambungan · Jendela Aliran Init · Periode Tetap Hidup · Panjangnya · Jendela Sambungan Maks · Batas Waktu Idle Maks · Aliran Masuk Maks · Pemisahan Maks · Jendela Aliran Maks · mKCP Asli · Kebisingan · Kata sandi yang membingungkan · Paket · Bantalan Maks · Lapisan Min · Parameter QUIC · Kisaran Rand · Server · Tali · Masker TCP · UDP Lompat · Masker UDP · 0 = bawaan · Domain · Tipe · Kata Sandi · Setel ulang

</details>

<a id="panel-template-62"></a>
<details>
<summary>form/stream/stream_grpc.html</summary>

[web/html/form/stream/stream_grpc.html](web/html/form/stream/stream_grpc.html)

Otoritas · Multi Modus · Nama layanan

</details>

<a id="panel-template-63"></a>
<details>
<summary>form/stream/stream_httpupgrade.html</summary>

[web/html/form/stream/stream_httpupgrade.html](web/html/form/stream/stream_httpupgrade.html)

Tuan rumah · Nama · Nilai · Header Permintaan · Jalur

</details>

<a id="panel-template-64"></a>
<details>
<summary>form/stream/stream_hysteria.html</summary>

[web/html/form/stream/stream_hysteria.html](web/html/form/stream/stream_hysteria.html)

Direktori · String Tetap · Kata sandi Salamander opsional. Kosongkan untuk menonaktifkan penyamaran. · Izinkan TLS tidak aman · Penyamaran · Badan Respons · Proksi Terbalik · Tulis ulang host · File Statis · Kode status HTTP · Jenis · Batas waktu diam UDP (detik) · URL hulu · Nama · Nilai · Header Permintaan · Kata Sandi

</details>

<a id="panel-template-65"></a>
<details>
<summary>form/stream/stream_kcp.html</summary>

[web/html/form/stream/stream_kcp.html](web/html/form/stream/stream_kcp.html)

Pengganda CWND · Tautan Bawah (MB/s) · Jendela Pengiriman Maks · Tautan Atas (MB/s)

</details>

<a id="panel-template-66"></a>
<details>
<summary>form/stream/stream_settings.html</summary>

[web/html/form/stream/stream_settings.html](web/html/form/stream/stream_settings.html)

Transportasi ini tidak didukung oleh protokol yang dipilih. Pilih transport yang kompatibel untuk mengubah konfigurasi yang berjalan. · Transmisi

</details>

<a id="panel-template-67"></a>
<details>
<summary>form/stream/stream_sockopt.html</summary>

[web/html/form/stream/stream_sockopt.html](web/html/form/stream/stream_sockopt.html)

Nama Antarmuka · TCP tetap hidup dalam keadaan diam (detik) · TCP interval tetap hidup (detik) · TCP batas waktu data yang tidak diketahui (milidetik) · Proksi Pemanggil · Mati · Menembus · Pengalihan · Tanda Rute · TCP Kemacetan · TCP Maks Seg · Hanya V6 · Strategi Domain

</details>

<a id="panel-template-68"></a>
<details>
<summary>form/stream/stream_tcp.html</summary>

[web/html/form/stream/stream_tcp.html](web/html/form/stream/stream_tcp.html)

Kebingungan · Nama · Permintaan · Respons · Nilai · Metode · Jalur · Header Permintaan · Header Respons · Status · Deskripsi Status · Versi

</details>

<a id="panel-template-69"></a>
<details>
<summary>form/stream/stream_ws.html</summary>

[web/html/form/stream/stream_ws.html](web/html/form/stream/stream_ws.html)

Tuan rumah · Nama · Nilai · Header Permintaan · Periode Detak Jantung · Jalur

</details>

<a id="panel-template-70"></a>
<details>
<summary>form/stream/stream_xhttp.html</summary>

[web/html/form/stream/stream_xhttp.html](web/html/form/stream/stream_xhttp.html)

Tuan rumah · Nama · Nilai · Header Permintaan · Pengaturan Unduhan · Pengaturan stream dalam bentuk JSON (opsional) untuk menarik jalur unduh lewat transport terpisah. Kosongkan agar kedua arah memakai transport ini. · JSON tidak valid, inbound tidak dapat disimpan: · Mode stream-one tidak mengizinkan Pengaturan Unduhan. Kosongkan atau pilih mode lain. · Header bernama host tidak boleh dipakai di sini. Gunakan kolom Host di atas. · Tanpa Header gRPC · Padding tidak bisa dimatikan separuh. Kedua ujung rentang harus di atas 0, atau kosongkan saja. · Interval Kirim Minimum (ms) · Ukuran Header Maksimum (Byte) · Nilai ini tidak boleh negatif. Isi 0 agar core yang menentukan. · Penempatan ini hanya jalan pada mode packet-up, sedangkan modenya sudah berubah. Kosongkan agar bisa disimpan. · Di sini hanya body, header dan cookie yang didukung. · GET hanya jalan pada mode packet-up. Pilih metode lain atau ganti modenya. · XMUX · Pemakaian Ulang Maks. · Koneksi maks. dan konkurensi maks. adalah dua strategi yang saling menggantikan. Isi salah satu dan biarkan yang lain 0. · Keep-Alive (detik) · Permintaan per Koneksi · Umur Koneksi (detik) · Konkurensi Maks. · Koneksi Maks. · tubuh · Bawaan (body) · Bawaan (POST) · Bawaan (path) · Bawaan (queryInHeader) · Bawaan (repeat-x) · GET (hanya packet-up) · Unggahan Buffer Maks · Ukuran Unggahan Maks (Byte) · Modus · Tidak Ada Tajuk SSE · Mengisi Byte · Bantalan Tajuk · Kunci Bantalan · Metode Bantalan · Mode Obf Bantalan · Penempatan Bantalan · Kunci Urutan · Penempatan Urutan · Kunci Sesi · Penempatan Sesi · Server Streaming · Ukuran Potongan Uplink · Kunci Data Tautan Atas · Penempatan Data Uplink · Metode Uplink HTTP · 0 (tidak terbatas) · x_data · x_sesi · nilai negatif maxHeaderBytes tidak valid · Jalur · Setel ulang

</details>

<a id="panel-template-71"></a>
<details>
<summary>form/tls_settings.html</summary>

[web/html/form/tls_settings.html](web/html/form/tls_settings.html)

Sertifikat Digital · Tidak ada · Jelas · Konten Berkas · Path Berkas · Kunci Pribadi · Kunci Publik · Atur Sertifikat dari Panel · Sertifikat · Otomatis · Membangun Rantai · Suite Sandi · Nonaktifkan Root Sistem · Permintaan paksa ECH · Dapatkan Sertifikat ECH Baru · Versi Min/Max · Pemuatan Satu Kali · Tolak SNI yang Tidak Diketahui · Indikasi Nama Server · Dimulainya Kembali Sesi · Opsi Penggunaan · Kedaluwarsa · Ditandatangani sendiri · Keamanan

</details>

<a id="panel-template-72"></a>
<details>
<summary>groups.html</summary>

[web/html/groups.html](web/html/groups.html)

Hapus · Nonaktif · Sunting · Inbound · Tambah grup · Perubahan grup berlaku untuk semua anggotanya. Tambahkan inbound baru ke grup sebelum digunakan. · Pengguna · Belum ada grup. Tambahkan inbound ke grup terlebih dahulu. · Grup · Nama · Terjadi kesalahan

</details>

<a id="panel-template-73"></a>
<details>
<summary>inbounds.html</summary>

[web/html/inbounds.html](web/html/inbounds.html)

Batal · Klien · Tutup · Konfirmasi · Tersalin · Salin · Buat · Hapus · Habis · Akan Habis · Nonaktif · Sunting · Informasi Lebih Lanjut · Memuat... · Masuk · Tidak ada data. · Tidak ada · Daring · Kedaluwarsa · Tambahkan Masuk · total · Total Penggunaan Sepanjang Waktu · Pembaruan otomatis · Interval · Jelas · Duplikat · Semua pengaturan masuk ini, kecuali Port, Listening IP, dan Klien, akan diterapkan pada duplikat. · Hapus Masuk · Apakah Anda yakin ingin menghapus masuk? · Aktifkan · Titik Akhir · Durasi · Ekspor Semua URL · Ekspor Masuk · Tindakan Umum · Sehat · Impor · Impor Masuk · Total Masuk · Data Masuk · Ubah Masuk · Tanpa batas · Menu · Reset Trafik Berkala · Reset Semua Traffic Masuk · Apakah Anda yakin ingin mereset traffic semua masuk? · Atur Ulang Lalu Lintas · Apakah Anda yakin ingin mereset traffic? · masuk dipilih · Protokol ini memerlukan backend VPN untuk diatur terlebih dahulu. Buka Pengaturan Inti dan jalankan Inisialisasi Pengaturan, lalu buat inbound lagi. · Inti protokol ini tidak diinstal pada server ini, tidak pernah dikonfigurasi atau dihapus sejak saat itu. Buka Core Settings dan install, lalu buat inbound lagi. Masuknya protokol ini yang sudah ada masih dapat dimatikan atau dihapus. · Buka Pengaturan Inti · backend VPN tidak disiapkan · Total Terkirim/Diterima · Penggunaan Total · Lalu Lintas · GRE adalah protokol IP 47 dan tidak memiliki port · Modifikasi masuk lama UI · Konfigurasi klien OpenVPN (.ovpn) · Gunakan dialog tambah/edit masuk lama untuk semua administrator. Mengubah preferensi ini akan memuat ulang halaman. · Port tidak valid (harus 1-65535) · Port TCP tidak valid (harus 1-65535) · Port UDP tidak valid (harus 1-65535) · Sertifikat OpenVPN diperlukan — buat sertifikat sebelum menyimpan · OpenVPN memerlukan setidaknya satu TCP/UDP yang diaktifkan · Tersedia · Tanpa Batas · Langganan · Turun · Pertama · Naik · Kode QR · Tersisa · Setel ulang · Cari · Jangan tampilkan lagi · Koneksi ini tidak aman. Harap hindari memasukkan informasi sensitif sampai TLS diaktifkan untuk perlindungan data. · Peringatan keamanan · Perbarui

</details>

<a id="panel-template-74"></a>
<details>
<summary>index.html</summary>

[web/html/index.html](web/html/index.html)

Semua · Batal · Klien · Tutup · Konfirmasi · Nonaktif · Sunting · Memuat... · Ikhtisar · Kelola · Daring · Centang semua · Core · Kesalahan · Idle (tidak ada masuk) · Belum terpasang · Berjalan · Berhenti · Hapus centang semua · Info · Total pengguna · Cadangan · Tanggal · Pilih bagian nama berkas cadangan. Pratinjau menampilkan nama akhir. · Domain · Nama panel · Nama berkas · Waktu · Nama Berkas Cadangan · Cadangan & Pulihkan Database · Periksa Pembaruan · Konfigurasi · Statistik Koneksi · CPU · Aksi · Tambah · Alias · a-z 0-9 _ - · Hapus · Hapus sumber geo kustom ini? · Perbarui sekarang · Perutean (ext:…) · Terakhir diperbarui · Tambah geo kustom · Edit geo kustom · Simpan · Pada aturan routing gunakan kolom nilai sebagai ext:file.dat:tag (ganti tag). · GeoSite / GeoIP kustom · Jenis · URL · Alias hanya huruf kecil, angka, - dan _ · URL harus diawali http:// atau https:// · Instalasi sedang berlangsung, harap jangan menyegarkan halaman ini · Unduh · Didirikan TCP · Cadangkan · Unduh cadangan panel sebagai berkas .zip. · Perbarui secara otomatis · Refresh file ini sekali sehari. Jika dibiarkan, kategori tersebut tetap berfungsi, tetapi kategori yang diberi nama aturan perutean Anda perlahan-lahan berhenti sesuai dengan yang Anda harapkan. · Basis data ini menjadi dasar aturan perutean. Segarkan di sini untuk mendapatkan data terbaru. Yang belum terpasang akan diunduh otomatis saat pertama kali dibutuhkan oleh sebuah aturan. · Terpasang · Memulai ulang Xray · Terkini · Pembaruan belum selesai · Mulai · Apakah Anda yakin ingin memperbarui geofile? · Ini akan memperbarui file #filename#. · Geofile · Perbarui semua · Ini akan memperbarui semua berkas. · Pulihkan · Pilih cadangan panel .zip untuk dipulihkan. · Database berhasil diimpor · Ini menggantikan data saat ini dengan cadangan 3x-ui yang diunggah. Alamat dan sertifikat panel ini tetap sama, namun akun dan masuknya diganti, dan Anda akan masuk dengan nama pengguna dan kata sandi panel yang diimpor. Melanjutkan? · Membawa masuk, klien, dan lalu lintas dari database cadangan 3x-ui. Port, jalur, dan sertifikat panel ini disimpan; Anda masuk dengan login panel yang diimpor. · Impor dari 3x-ui · Alamat IP · Log Langsung · Log · Pembaruan Manual · Instal build yang Anda sediakan sendiri, bukan build yang ditemukan panel. Apa pun yang terjadi, Anda akan melihat kedua versi dan mengonfirmasinya sebelum ada yang diganti. · RAM · Waktu Aktif · Kecepatan keseluruhan · Lokasi Panel · Kesalahan saat mendapatkan info lokasi · Waktu Aktif Panel · Diterima · Mulai ulang · Dikirim · Waktu Aktif Server · Penyimpanan · Tukar · Status sistem · Alihkan visibilitas IP · soket UDP · Versi baru tersedia: · Batalkan Pembaruan · Membatalkan... · Memeriksa biner · Salinan basis data dari versi · Panel telah dimulai ulang dan kini menjalankan versi · Diperbarui dari · Pembaruan selesai · Kembali ke versi lama dapat menyebabkan masalah: pengaturan dan database mungkin sudah dimigrasikan ke versi yang lebih baru, dan panel yang lebih lama tidak tahu cara membacanya. Cadangan database diambil sebelum swap. · Untuk melanjutkan, ketikkan versi yang Anda instal: · Ganti %FROM% dengan %TO% yang lebih lama? · Tetap turunkan versi · Ini adalah penurunan versi · Mengunduh · Pembaruan dari file · Pilih biner di komputer ini. Browser Anda mengunggahnya ke panel. · Pembaruan dari URL · Berikan alamat dan panel mendownloadnya sendiri, dari server. Gunakan ini ketika server dapat menjangkau file tetapi Anda tidak dapat mengunggahnya. · Panel mendownloadnya sendiri, jadi alamatnya harus dapat dijangkau dari server. Berikan tautan langsung ke biner vpn-ui, bukan ke halaman tentangnya. · Menginstal · Mengganti biner yang sedang berjalan dan memulai ulang panel. · Pembaruan tersedia · Rilis ini tidak mengirimkan catatan. · Perbarui Sekarang · Catatan rilis · Memulai ulang · Biner ini adalah versi yang sama dengan panel yang sudah dijalankan. · Diunggah, menunggu konfirmasi · Memperbarui. Panel sedang dimulai ulang, jadi muat ulang halaman ini sebentar lagi. · Versi biner ini tidak dapat dibandingkan dengan versi yang sedang berjalan. · Mengunggah · Unggah · wadah · Tidak · Ya · Tervirtualisasi · Layanan VPN · Panel ini mengirimkan inti Xray yang disematkan dan dipatch yang dibundel ke dalam biner. Mengubah atau memperbarui versi inti tidak diperbolehkan. · Xray Inti Terkunci · Terjadi kesalahan saat menjalankan Xray · Xray · Tidak diketahui · Versi · Pilih dengan hati-hati, karena versi yang lebih lama mungkin tidak kompatibel dengan konfigurasi saat ini. · Apakah Anda yakin ingin mengubah versi Xray? · Ini akan mengubah versi Xray ke #version#. · Diblokir · Tutup dan jangan tampilkan lagi · CPU Sejarah · Interval pengambilan sampel: {{ .Seconds }} detik; {{ .Points }} titik data. · Men-debug · Langsung · Distribusi ini berada di luar target penerapan yang direkomendasikan. Paket host atau modul kernel yang diperlukan oleh beberapa protokol mungkin tidak tersedia. · Menyaring: · Kernel · Perhatikan · Proksi · Distribusi sasaran · Distribusi tidak didukung · Peringatan · Tersedia · Saldo Traffic · Tanpa Batas · Terpakai · Log Akses · Jangan tampilkan lagi · Koneksi ini tidak aman. Harap hindari memasukkan informasi sensitif sampai TLS diaktifkan untuk perlindungan data. · Peringatan keamanan

</details>

<a id="panel-template-75"></a>
<details>
<summary>login.html</summary>

[web/html/login.html](web/html/login.html)

Masuk · Pengaturan Panel · Halo · Sembunyikan kata sandi · Tampilkan kata sandi · Selamat Datang · Masukkan kode dari aplikasi autentikator Anda untuk menyelesaikan proses masuk. · Bahasa · Kata Sandi · Kode · Nama Pengguna

</details>

<a id="panel-template-76"></a>
<details>
<summary>modals/account_info_modal.html</summary>

[web/html/modals/account_info_modal.html](web/html/modals/account_info_modal.html)

Salin · Nonaktif · Unduh · Aktifkan · Informasi Lebih Lanjut · Masuk · Daring · Diubah oleh · Beku · Informasi Akun · Penggunaan inbound teratribusi · Perpanjangan otomatis · Kejadian lebih lama · Tidak ada kejadian tercatat. Perubahan sebelum pencatatan dimulai tidak tersedia. · Akun diperbarui · Batas IP · Perpanjangan terakhir · Kecepatan unduh dan unggah (~10 detik) · Tidak ada inbound · Tidak ada yang dapat diserahkan untuk protokol ini. · Kuota Trafik · Klien diperpanjang. · GRE tidak tercakup dalam langganan. · hari · Kedaluwarsa · masuk · Tidak Pernah · Tanpa Batas · ID obrolan Telegram · Penggunaan dengan inbound tidak diketahui · Penggunaan ini sudah termasuk dalam total akun. Inbound tidak diketahui; tambahkan hanya sekali ke penggunaan inbound teratribusi. · Dibuat · Ekspor PDF · Ekspor TXT · Protokol · Log · ID jarak jauh · Langganan · Alamat · Kata Sandi · Transmisi · Nama Pengguna

</details>

<a id="panel-template-77"></a>
<details>
<summary>modals/admin_modal.html</summary>

[web/html/modals/admin_modal.html](web/html/modals/admin_modal.html)

Tutup · Nonaktif · Aktifkan · Aktivitas klien · Akses Pengaturan Inti · Akses Masuk · Izinkan Ikhtisar · Akses Pengaturan Panel · Akses Konfigurasi Xray · Operasi Massal · Buat Klien · Buat Masuk · Izin khusus · Hapus Klien · Hapus Masuk · Ubah Klien · Ubah Masuk · Izinkan pembekuan akun klien · Pertahankan pemilik panel aktif atau tetapkan superadministrator lain terlebih dahulu. · Kelola node dan lokasi · Kelola Ikhtisar · Kelola Reseller · Nama Panggilan · Pemilik tetap dapat mengelola administrator dan peran tanpa izin superadministrator. · Kata Sandi · Biarkan kosong untuk mempertahankan kata sandi saat ini · Izin · Izin diwarisi dari peran ini dan diperbarui saat peran berubah. · Nama peran · Pilih semua · Admin Super · Semua izin aktif. Operasi yang dilindungi tetap khusus untuk pemilik. · Nama Pengguna · Lihat grup · Pilih grup administrator. Akses inbound mengikuti grup secara otomatis. Izin mengatur tindakan yang diperbolehkan. · Buat grup · Hapus grup · Edit grup · Belum ada grup. Tambahkan inbound ke grup terlebih dahulu. · Grup · Yakin

</details>

<a id="panel-template-78"></a>
<details>
<summary>modals/awg_config_modal.html</summary>

[web/html/modals/awg_config_modal.html](web/html/modals/awg_config_modal.html)

Tersalin · Salin · Unduh · Konfigurasi AmneziaWG · Belum ada konfigurasi AmneziaWG yang tersedia untuk akun ini.

</details>

<a id="panel-template-79"></a>
<details>
<summary>modals/client_bulk_modal.html</summary>

[web/html/modals/client_bulk_modal.html](web/html/modals/client_bulk_modal.html)

Klien · Tutup · Komentar · Jumlah Klien · Mulai Awal · Durasi · Pertama · Terakhir · Metode · Akhiran · Awalan · Ditambahkan ke setiap akun dalam batch. · Server mencetak kredensialnya sendiri untuk setiap akun. Ubah satu per satu dari daftar klien. · Pilih setidaknya satu inbound pada tab Inbound. · Jam dimulai saat pertama kali tersambung, bukan saat Anda menyimpannya. · Inbound · diambil · dari nama-nama ini sudah menjadi milik sebuah akun. Sebuah email harus unik di setiap email masuk, sehingga server akan menolak seluruh batch. · Kumpulan ini tidak akan menghasilkan apa pun. Periksa hitungannya, atau angka pertama dan terakhir. · selengkapnya · Kuota Trafik · Delapan karakter x mewakili nama acak yang diberikan setiap akun saat dibuat. · Lalu lintas disetel ulang pada siklus ini. 0 mematikannya. · Perbarui setiap · Satu klien tidak dapat berada pada dua inbound l2tp, pptp atau ikev2 sekaligus. Protokol tersebut berbagi satu daemon yang tidak menyebutkan inbound mana yang menjadi tujuan login, sehingga klien selalu dilayani oleh inbound dengan id terkecil. · Pilih semua · hari · Kedaluwarsa · Tidak Pernah · Tanpa Batas · Identitas · Pratinjau · ID obrolan Telegram · Tidak tertaut · Gunakan durasi · Pilih tanggal · 0 = tidak pernah kedaluwarsa · 0 = tanpa batas (satuan: GB) · Perubahan grup berlaku untuk semua anggotanya. Tambahkan inbound baru ke grup sebelum digunakan. · Belum ada grup. Tambahkan inbound ke grup terlebih dahulu. · Grup · Total Aliran · Awalan+Nomor+Postfix · Acak · Acak+Awalan · Acak+Awalan+Nomor · Acak+Awalan+Nomor+Postfix · Hari per GB · Yakin

</details>

<a id="panel-template-80"></a>
<details>
<summary>modals/client_membership_modal.html</summary>

[web/html/modals/client_membership_modal.html](web/html/modals/client_membership_modal.html)

Batal · Tutup · Komentar · Unduh setelah ambang · Pemakaian wajar memerlukan paket tanpa batas, ambang positif, serta kecepatan unduh dan unggah. · Tampilkan pemakaian wajar di halaman langganan · Batas kecepatan normal berlaku hingga siklus ini mencapai ambang. Setelah itu, batas terendah berlaku di setiap arah. · Ambang pemakaian data · Pemakaian wajar · Data tanpa batas · Unggah setelah ambang · Rekam aktivitas koneksi · Rekam IP sumber dan domain tujuan yang terlihat saat klien ini menggunakan Xray lokal. · Mulai Awal · Durasi · Tambah Klien · Akun ini sudah kedaluwarsa. Masukkan jumlah hari baru untuk memberi tenggat baru; membiarkan kolom ini apa adanya mempertahankan tenggat lama. · Otentikasi · Perpanjangan otomatis · Setelah disimpan, langganan diperbarui otomatis saat kuota habis atau masa berlaku berakhir. · Batas perpanjangan otomatis · 0 mengizinkan perpanjangan otomatis tanpa batas · Kosongkan kolom untuk memakai kuota atau masa berlaku paket saat ini. Masukkan 0 jika tanpa batas. · Sisa perpanjangan · Atur ulang penghitung perpanjangan yang berhasil · Perpanjangan terpakai · Mengubah salah satu dari ini akan mencatat akun dari setiap masuk yang menggunakannya, hingga pelanggan memperbarui konfigurasinya. · Kredensial · Satu set per akun, dibagikan oleh setiap masuk yang melayaninya. Bidang hanya digunakan oleh protokol yang terdaftar di sampingnya. · Jam dimulai saat pertama kali tersambung, bukan saat Anda menyimpannya. · Edit Klien · Off menangguhkan akun pada setiap inbound sekaligus. · Inbound · Batas perangkat · Batas perangkat hanya bisa lebih kecil daripada milik inbound. Angka yang lebih besar dipangkas ke nilai inbound, karena alamat setiap akun disusun dalam satu blok seukuran itu. · Perangkat yang dipakai bersamaan pada akun ini. Kosong berarti mengikuti inbound. · Batas unduh · Mengikuti inbound · Batas IP · Alamat sumber yang bersamaan. 0 mengikuti inbound. · 0 = tanpa batas, sehingga pada inbound yang dibatasi lajunya akun ini dikecualikan. Kosongkan untuk mengikuti inbound. Jika akun berada pada beberapa inbound, batas yang paling ketat yang berlaku. KB/s dan MB/s adalah byte per detik (basis 1024); Mbps adalah megabit per detik. · Batas hanya berlaku pada protokol terpilih yang mendukungnya. Batas IP menghitung alamat sumber bersamaan, bukan perangkat di balik NAT yang sama. · Batas unggah · Setiap kotak di sini kosong secara bawaan, artinya akun ini mengikuti apa pun yang ditetapkan inbound-nya. Isi salah satunya untuk menimpa inbound khusus bagi akun ini saja. · nama pengguna Naive · Tidak ada inbound · Akun tetap menyimpan kredensial, kuota, dan riwayat pemakaiannya, tetapi tidak ada yang melayaninya: tidak bisa terhubung sampai sebuah inbound dicentang. · Regenerasi · Durasi paket (hari) · Lalu lintas disetel ulang pada siklus ini. 0 mematikannya. · Perbarui setiap · Satu klien tidak dapat berada pada dua inbound l2tp, pptp atau ikev2 sekaligus. Protokol tersebut berbagi satu daemon yang tidak menyebutkan inbound mana yang menjadi tujuan login, sehingga klien selalu dilayani oleh inbound dengan id terkecil. · Rahasia · Pilih semua · Inbound 2022-blake3 punya kunci sendiri yang dibuat per keanggotaan dan tidak memakai kata sandi di atas. Buka konfigurasi atau QR-nya untuk memberi pelanggan nilai yang benar. · Kata sandinya adalah base64 dari panjang kunci yang dibutuhkan masuk Shadowocks-2022. Setiap protokol lain menerimanya sebagai string biasa. · hari · Kedaluwarsa · masuk · Kiri · Bulan · Tidak Pernah · Klien baru · Diisi saat Anda mengetik. · Tanpa Batas · Terpakai · Tahun · Identitas · Batas · Terhubung · Koneksi Telegram · Tautan koneksi disalin · Salin tautan koneksi · Pilih dan salin tautan koneksi dari kolom · Putuskan koneksi Telegram · Tidak terhubung · Buat tautan baru · ID obrolan Telegram · Tautan kedaluwarsa · Tidak tertaut · Perbarui status Telegram · tidak digunakan oleh inbound yang dipilih · Gunakan durasi · Pilih tanggal · UUID · nama pengguna VPN · 0 = tidak pernah kedaluwarsa · 0 = tanpa batas (satuan: GB) · Perubahan grup berlaku untuk semua anggotanya. Tambahkan inbound baru ke grup sebelum digunakan. · Belum ada grup. Tambahkan inbound ke grup terlebih dahulu. · Grup · Surel · Aktifkan · Atur Ulang Lalu Lintas · Apakah Anda yakin ingin mereset traffic? · Total Aliran · Hari per GB · Tag Iklan · Menetapkan tag untuk SATU akun ini menempatkan SELURUH inbound pada relai perantara Telegram. Semua akun lain pada inbound itu juga keluar langsung dari server ini, dan aturan perutean Xray Anda berhenti berlaku untuk semuanya. Hapus tag dari semua akun di sini untuk mengembalikan peruteannya. · Promosikan kanal sponsor dengan tag dari @MTProxybot. Baca peringatannya sebelum mengaktifkan: ini mematikan routing Xray untuk semua akun pada inbound ini. · 32 karakter heksadesimal dari @MTProxybot · Kata Sandi · Simpan · ID langganan · Yakin

</details>

<a id="panel-template-81"></a>
<details>
<summary>modals/dns_presets_modal.html</summary>

[web/html/modals/dns_presets_modal.html](web/html/modals/dns_presets_modal.html)

Instal · Keluarga

</details>

<a id="panel-template-82"></a>
<details>
<summary>modals/gre_config_modal.html</summary>

[web/html/modals/gre_config_modal.html](web/html/modals/gre_config_modal.html)

Tersalin · Nonaktif · IPv4 publik router · Masukkan IPv4 publik router pelanggan ini. Kosongkan untuk alamat dinamis. Simpan untuk membuat ulang konfigurasi. · Unduh .txt · Gateway (rute defaultnya) · formulir Keluarnya, kotak demi kotak · Pengaturan Linux (klik untuk menyalin) · Pengaturan MikroTik RouterOS (klik untuk menyalin) · Alamat server ("jarak jauh") mereka · Alamat terowongan mereka · Belum ada slot rekan GRE. Edit akun klien, masukkan IP publik router atau biarkan kosong untuk alamat dinamis, lalu simpan. · Gunakan inbound ini sebagai outbound · a /32 dari blok akun ini, bukan pasangan /30 · Enkapsulasi FOU · Pelabuhan FOU · Pengaturan GRE · Versi IKE · ID IPsec lokal · IPsec opsional: GRE terenkripsi dan telanjang diterima. · Kunci Pra-Berbagi IPSec · ID IPsec jarak jauh · Diperlukan IPsec: GRE kosong dari pelanggan ini akan dihapus. · biarkan kosong · biarkan kosong, kedua belah pihak mendapatkan nilai yang sama · biarkan kosong pada host satu rumah · Alamat Lokal · TTL luar adalah per sisi dan tidak harus cocok · Alamat Terowongan Rekan · Alamat Server · identitas yang dihadirkan panel INI · Alamat publik server jarak jauh termasuk dalam bidang Rekan IP akun ini. Biarkan kedua alamat kosong hanya untuk GRE mentah dinamis; FOU memerlukan rekan yang disematkan. · inbound ini menerima identitas apa pun dari rekannya · inbound ini menerima keduanya, jadi aktifkan atau nonaktifkan keduanya berfungsi · masuk ini mengharapkan GRE kosong · masuk ini tidak menggunakan FOU untuk rekan ini · masuk ini membutuhkan IKEv2 · MTU efektif masuk ini · panel ini, ketika sisi terjauh mencapainya · slot rekan ini disematkan dan dibungkus dengan UDP · Alamat Terowongan · Tidak terenkripsi: terowongan ini membawa teks yang jelas. · IPsec Kunci Pra-Berbagi · Simpan

</details>

<a id="panel-template-83"></a>
<details>
<summary>modals/inbound_info_modal.html</summary>

[web/html/modals/inbound_info_modal.html](web/html/modals/inbound_info_modal.html)

Komentar · Tersalin · Salin · Habis · Nonaktif · Nama Domain · Unduh · Aktif · Enkripsi · Tuan rumah · Terakhir online · Tidak ada · Hari · Beku · Proksi Eksternal · Aliran · Batas IP · Log IP · Hapus Log · Alamat · Klien · Dibuat · Port Tujuan · Rincian · Surel · Aktifkan · Durasi · Jaringan · Pelabuhan · Alamat Target · Total Aliran · Diperbarui · Konfigurasi · URL · Tautan Jason · Tetap Hidup · Modus · Tanpa Kernel Tun · Tautan Berlangganan · Berlangganan URL · Telegram ID Obrolan · Terjadi kesalahan saat memuat IP · Tautan · Otentikasi · IP yang Diizinkan · Kunci Pra-Bagi · Kunci Publik · Kunci Rahasia · Kata Sandi · Jalur · Protokol · Tersisa · Keamanan · Status · Transmisi · Penggunaan · Nama Pengguna

</details>

<a id="panel-template-84"></a>
<details>
<summary>modals/inbound_modal.html</summary>

[web/html/modals/inbound_modal.html](web/html/modals/inbound_modal.html)

Batal · Tutup · Durasi · Batas akses · CA, sertifikat server, dan jalur kunci server semuanya diperlukan · diperlukan sertifikat CA dan sertifikat server · aktifkan TCP, UDP atau keduanya · Proksi Eksternal · Identitas · Pendengar · Jaringan · Kebijakan · port harus 1 hingga 65535 · Mode PSK memerlukan kunci yang dibagikan sebelumnya · Kuota Trafik · Keamanan · protokol ini tidak akan dimulai tanpa sertifikat dan kunci server · Pengaturan · Mengendus · port TCP harus 1 hingga 65535 · TLS-Crypt aktif, jadi kuncinya diperlukan · TLS-Crypt aktif, jadi jalur kuncinya diperlukan · Transportasi · port UDP harus 1 hingga 65535 · kombinasi XHTTP ini adalah salah satu yang langsung ditolak oleh inti · Tidak ada yang menghalangi hal ini. · Setidaknya satu sandi harus dipilih · Klien Clash dan mihomo tidak akan menerima pesan masuk ini · Tetap hasilkan · Port harus berupa bilangan bulat antara 1 dan 65535 · Sertifikat yang ditandatangani sendiri — peringatan klien IKEv2 · Sertifikat yang ditandatangani sendiri — Peringatan SSTP Windows · Klien SSTP Windows bawaan menolak sertifikat yang ditandatangani sendiri kecuali Anda mengimpor CA ke penyimpanan Otoritas Sertifikasi Root Tepercaya mesin DAN menyetel NoCertRevocationCheck=1 di registri. Tidak ada opsi 'abaikan sertifikat' di klien Windows asli. Untuk pengguna sebenarnya, pilihlah sertifikat bertanda tangan CA yang terikat pada nama host. Tetap hasilkan sertifikat yang ditandatangani sendiri? · Klien asli Windows/iOS/Android IKEv2 menolak sertifikat yang ditandatangani sendiri kecuali Anda mengimpor CA yang dihasilkan ke akar tepercaya perangkat. Lebih memilih sertifikat bertanda tangan CA yang terikat pada nama host untuk pengguna sebenarnya. Tetap hasilkan sertifikat server CA + yang ditandatangani sendiri? · Yakin

</details>

<a id="panel-template-85"></a>
<details>
<summary>modals/membership_info_modal.html</summary>

[web/html/modals/membership_info_modal.html](web/html/modals/membership_info_modal.html)

Salin · Nonaktif · Unduh · Aktifkan · Informasi Lebih Lanjut · Luring · Penggunaan inbound teratribusi · Tidak ada yang dapat diserahkan untuk protokol ini. · Kedaluwarsa · Penggunaan dengan inbound tidak diketahui · Penggunaan ini sudah termasuk dalam total akun. Inbound tidak diketahui; tambahkan hanya sekali ke penggunaan inbound teratribusi. · Ekspor PDF · Ekspor TXT · Protokol · ID jarak jauh · Alamat · Kata Sandi · Transmisi · Nama Pengguna

</details>

<a id="panel-template-86"></a>
<details>
<summary>modals/nord_modal.html</summary>

[web/html/modals/nord_modal.html](web/html/modals/nord_modal.html)

Nonaktif · Aktif · Masuk · Keluar · Tidak ada server yang ditemukan untuk negara yang dipilih · NordVPN keluar ditambahkan · NordVPN keluar diperbarui · Token Akses · Tambahkan Keluar · Semua Kota · Kota · Negara · Beban · Status Keluar · Kunci Privat · Server · Pengaturan · Setel ulang · Simpan

</details>

<a id="panel-template-87"></a>
<details>
<summary>modals/prompt_modal.html</summary>

[web/html/modals/prompt_modal.html](web/html/modals/prompt_modal.html)

Batal · Yakin

</details>

<a id="panel-template-88"></a>
<details>
<summary>modals/qrcode_modal.html</summary>

[web/html/modals/qrcode_modal.html](web/html/modals/qrcode_modal.html)

Tersalin · Langganan · Gunakan IPv4 untuk host

</details>

<a id="panel-template-89"></a>
<details>
<summary>modals/representative_role_modal.html</summary>

[web/html/modals/representative_role_modal.html](web/html/modals/representative_role_modal.html)

Izinkan semua grup · Grup yang diizinkan · Peran perwakilan · Semua pengguna · Buat · Hapus · Nonaktifkan akses baca saat kuota habis · Putuskan koneksi pengguna saat reseller dinonaktifkan · Putuskan koneksi pengguna saat kuota reseller habis · Kuota trafik maksimum per pengguna (GB) · Pengguna maksimal · Kuota trafik minimum per pengguna (GB) · Nama · Pengguna sendiri · Baca · Reset penggunaan · Cabut langganan · Sunting · Izin pengelolaan pengguna

</details>

<a id="panel-template-90"></a>
<details>
<summary>modals/reseller_modal.html</summary>

[web/html/modals/reseller_modal.html](web/html/modals/reseller_modal.html)

Tutup · Sunting · Perwakilan harus menyiapkan aplikasi autentikator sendiri sebelum menggunakan panel. Menghapus kewajiban ini tidak menonaktifkan autentikasi yang sudah aktif. · Wajibkan autentikasi dua faktor · Aktivitas klien · Izinkan pembekuan akun klien · Belum ada grup. Tambahkan inbound ke grup terlebih dahulu. · Pilih grup perwakilan. Perubahan inbound grup diterapkan otomatis. Peran perwakilan membatasi grup yang dapat ditetapkan. · Grup · Minimal Isi Ulang (GB) · Izinkan Ikhtisar · Halaman Ikhtisar menggambarkan mesin host: kernel, CPU, disk, IP publik, pembaruan panel. Tidak ada satu pun di sana yang menjadi urusan reseller, jadi secara bawaan halaman itu tidak diberikan. Aktifkan ini agar reseller ini bisa membuka halaman Ikhtisar dan halaman itu muncul di bilah sisinya. · Kelola Ikhtisar · Apakah ikhtisarnya hanya untuk dibaca saja, atau boleh juga bertindak. Ikhtisar Kebutuhan Izinkan, yang merupakan halaman tempat kontrol ini berada. Perhatikan bahwa masing-masing dari mereka (mengganti nama panel, tombol Xray, file geo) juga memerlukan izin yang tidak dimiliki oleh peran pengecer, jadi saklar ini sendiri tidak mengungkapkan apa pun yang saat ini dapat digunakan oleh pengecer. Di sinilah hibah sudah ada pada hari salah satu tindakan tersebut menjadi milik mereka. · Aktifkan · Nama Panggilan · Kata Sandi · Biarkan kosong untuk mempertahankan kata sandi saat ini · Tambahkan GB ke saldo reseller ini. Jumlahnya langsung masuk ke traffic yang tersedia untuk dia jual. · Peran perwakilan · Pilih semua · Saldo Traffic · Saldo dalam GB yang dipakai reseller ini untuk membuat akun. Membuat akun 10 GB menghabiskan 10 GB dari saldo itu. Menghapus sebuah akun, atau mengurangi traffic-nya, hanya mengembalikan bagian yang belum pernah dipakai pelanggan. · Tanpa Batas · Melewati pemeriksaan saldo. Pemakaian tetap dihitung, jadi kalau nanti batas diaktifkan, semua yang sudah dia jual ikut diperhitungkan. · Nama Pengguna · Tambahkan peran · Belum ada peran. Tambahkan peran terlebih dahulu. · Pilih peran · Terjadi kesalahan · Yakin

</details>

<a id="panel-template-91"></a>
<details>
<summary>modals/ssh_config_modal.html</summary>

[web/html/modals/ssh_config_modal.html](web/html/modals/ssh_config_modal.html)

Tersalin · Salin · Unduh · Detail koneksi · Belum ada konfigurasi SSH yang tersedia untuk akun ini. · Bagikan tautan (pindai atau impor) · sing-box keluar · Konfigurasi SSH

</details>

<a id="panel-template-92"></a>
<details>
<summary>modals/text_modal.html</summary>

[web/html/modals/text_modal.html](web/html/modals/text_modal.html)

Tersalin · Salin

</details>

<a id="panel-template-93"></a>
<details>
<summary>modals/two_factor_modal.html</summary>

[web/html/modals/two_factor_modal.html](web/html/modals/two_factor_modal.html)

Batal · Konfirmasi · Tersalin · Kata Sandi Saat Ini · 1. Pindai kode QR ini di aplikasi autentikasi atau salin token di dekat kode QR dan tempelkan ke aplikasi · 2. Masukkan kode dari aplikasi · Untuk menyiapkan autentikasi dua faktor, lakukan beberapa langkah:

</details>

<a id="panel-template-94"></a>
<details>
<summary>modals/warp_modal.html</summary>

[web/html/modals/warp_modal.html](web/html/modals/warp_modal.html)

Buat · Hapus · Nonaktif · Aktif · Informasi Lebih Lanjut · Kuota Trafik · Kunci Pribadi · Jenis Akun · Perangkat Diaktifkan · Perangkat ID · Model Perangkat · Nama Perangkat · Kunci · Kunci Lisensi · Peran · WARP+Data · Kunci Lisensi WARP/WARP+ · Token Akses · Informasi Akun · Tambahkan Keluar · Status Keluar · Pengaturan · Setel ulang · Perbarui · Penggunaan

</details>

<a id="panel-template-95"></a>
<details>
<summary>modals/warp_socks_modal.html</summary>

[web/html/modals/warp_socks_modal.html](web/html/modals/warp_socks_modal.html)

Tutup · Pilih cara merutekan melalui Cloudflare WARP: · Kaus Kaki WARP (Resmi WARP-CLI) · Tambahkan SOCKS Keluar · SOCKS outbound added — Xray now routes through the local WARP proxy. · Menginstal warp-cli Cloudflare resmi di server dan menjalankannya dalam mode proxy SOCKS5 pada port yang dipilih. Kemudian tambahkan keluar ke rute Xray melalui 127.0.0.1:&lt;port&gt;. · Instal & Hubungkan · Pelabuhan SOCKS5 · Instal ulang · Copot pemasangan · WARP WireGuard · Berhasil

</details>

<a id="panel-template-96"></a>
<details>
<summary>modals/wgc_config_modal.html</summary>

[web/html/modals/wgc_config_modal.html](web/html/modals/wgc_config_modal.html)

Tersalin · Salin · Unduh · Belum ada konfigurasi WireGuard yang tersedia untuk akun ini. · Konfigurasi WireGuard

</details>

<a id="panel-template-97"></a>
<details>
<summary>modals/xray_balancer_modal.html</summary>

[web/html/modals/xray_balancer_modal.html](web/html/modals/xray_balancer_modal.html)

Tutup · Penggantian · Beban Paling Sedikit · Ping Paling Sedikit · Acak · Robin Bulat · Penyeleksi · Strategi · Failover · Outbound cadangan · Menggunakan outbound utama selama berfungsi. Jika gagal, memilih outbound cadangan yang berfungsi dengan latensi terendah. · Outbound utama · Pengalihan gateway · Uji normal per putaran · Outbound darurat · Uji darurat per putaran · Interval uji darurat · Interval uji normal · Batas latensi (md) · Menit · Detik · Outbound cadangan berurutan · Menandai · Label Unik · Yakin

</details>

<a id="panel-template-98"></a>
<details>
<summary>modals/xray_dns_modal.html</summary>

[web/html/modals/xray_dns_modal.html](web/html/modals/xray_dns_modal.html)

Tutup · Konfirmasi · Pelabuhan · Pertanyaan Terakhir · Lewati Penggantian · Nonaktifkan cache · Domain · IP yang Diharapkan · Strategi Kueri · IP tak terduga · Alamat

</details>

<a id="panel-template-99"></a>
<details>
<summary>modals/xray_fakedns_modal.html</summary>

[web/html/modals/xray_fakedns_modal.html](web/html/modals/xray_fakedns_modal.html)

Tutup · Konfirmasi · Subnet Kumpulan IP · Ukuran Kolam

</details>

<a id="panel-template-100"></a>
<details>
<summary>modals/xray_outbound_modal.html</summary>

[web/html/modals/xray_outbound_modal.html](web/html/modals/xray_outbound_modal.html)

Tutup · Kunci Pra-Berbagi IPSec · Tautan berhasil diimpor... · Tautan Salah! · Objek XHTTP harus berupa objek JSON · Menyambungkan kembali · Terhubung · Grup Otentikasi · Mode Otentikasi · Otentikasi PPP · Tetapkan keempat header atau tidak sama sekali: keempat header tersebut menggantikan keempat jenis paket secara bersamaan, sehingga sebagian kumpulan akan memecah separuhnya. · Sertifikat CA · Jalur Sertifikat CA · Sertifikat Klien · Jalur Sertifikat Klien · Turun · Titik Akhir · Petunjuk Ekstra · Petunjuk ditambahkan kata demi kata. Jangan pernah menempelkan kunci inline, blok tls-auth atau tls-crypt di sini: bidang ini tidak diperlakukan sebagai rahasia, sehingga dapat dibaca oleh siapa saja yang dapat membuat daftar keluar. Gunakan kolom di atas. · Enkapsulasi FOU · Pelabuhan FOU · Versi IKE · Diimpor ke dalam formulir. Tidak ada yang disimpan sampai Anda mengonfirmasi. · File itu kosong. · Kunci yang formulir terowongannya tidak memiliki kolom, ditinggalkan: · Tidak ada di file, jadi nilai yang disimpan disimpan: · Bukan konfigurasi WireGuard: mengharapkan bagian atau pasangan kunci = nilai online · Bukan konfigurasi WireGuard: ia tidak membawa [Interface] PrivateKey maupun [Peer] PublicKey. · File itu tidak dapat dibaca. · Lewati Pemeriksaan Sertifikat · IPsec · IPsec ID Lokal · IPsec Kunci Pra-Berbagi · Kuncinya adalah saklar: biarkan kosong untuk terowongan biasa tanpa IPsec. · ID Jarak Jauh IPsec · Biarkan kosong untuk menjaga rahasia yang tersimpan · Tetap hidup (detik) · Kunci Klien · Jalur Kunci Klien · Kata Sandi Kunci Klien · Alamat Lokal · ID Lokal · Enkripsi MPPE · PPTP tanpa MPPE adalah terowongan teks jernih. Ini juga satu-satunya pengaturan di mana PAP atau CHAP berfungsi, karena kunci MPPE berasal dari pertukaran MS-CHAP. · Build ini tidak memiliki driver untuk itu. · Nonaktifkan DTLS (hanya TLS) · Protokol Klien · Kata Sandi · Alamat Terowongan Sejawat · Kunci Publik Sejawat · Pelabuhan · Kunci yang dibagikan sebelumnya · Kunci Pribadi · Profil OpenVPN (.ovpn) · Transportasi · Proksi HTTP · Kunci Pra-Berbagi · Memerlukan Sertifikat Server EKU · Pemilih Lalu Lintas Jarak Jauh · Alamat Server · Pin Sertifikat Server · ID Server yang diharapkan · Proksi SOCKS5 · Hubungi server VPN melalui proxy ini. Hanya koneksi luar yang diproksi; alamat keluar tetap menjadi milik VPN. Profil UDP memerlukan proksi untuk mengizinkan UDP ASSOCIATE - jika tidak, gunakan profil TCP penyedia. · Kata Sandi Proksi · Pelabuhan Proksi · Nama Pengguna Proksi · Kunci tls-auth · Kunci tls-crypt · Sertifikat Dari File · Rahasia TOTP · Alamat Terowongan · Naik · Nama Pengguna · Akan dihapus saat Anda menyimpan · Yakin

</details>

<a id="panel-template-101"></a>
<details>
<summary>modals/xray_reverse_modal.html</summary>

[web/html/modals/xray_reverse_modal.html](web/html/modals/xray_reverse_modal.html)

Tutup · Jembatan · Domain · Interkoneksi · Pintu gerbang · Menandai · Tipe · Masuk · Keluar · Yakin

</details>

<a id="panel-template-102"></a>
<details>
<summary>modals/xray_rule_modal.html</summary>

[web/html/modals/xray_rule_modal.html](web/html/modals/xray_rule_modal.html)

Tutup · pengguna · Jaringan · Pelabuhan · Nama · Nilai · Atribut · Label Penyeimbang · misalnya alamat email · Tag masuk · Tag Keluar · IP sumber · Pelabuhan Sumber · Rute VLESS · BalancerTag dan outboundTag tidak dapat digunakan secara bersamaan. Jika digunakan secara bersamaan, hanya outboundTag yang akan berfungsi. · Domain · Item yang dipisahkan koma · Protokol · Yakin

</details>

<a id="panel-template-103"></a>
<details>
<summary>nodes.html</summary>

[web/html/nodes.html](web/html/nodes.html)

Batal · Konfirmasi · Hapus · Sunting · Aktifkan · Diganti · Simpan penggantian ini, tulis ulang berkas, dan mulai ulang core sekarang? · Reboot diperlukan untuk menyelesaikan pengaturan · Kernel ini tidak mengirimkan modul PPP/L2TP yang dibutuhkan L2TP dan PPTP. Setup menginstal kernel yang berfungsi dan menetapkannya sebagai boot default. Linux hanya memuat modul baru dari boot baru, jadi diperlukan satu kali reboot untuk menyelesaikannya. · Tampilkan log langkah · Tambahkan simpul · Domain publik atau IP node · Perbarui agen simpul untuk mengaktifkan kontrol runtime dan pengeditan konfigurasi. · Perubahan diterapkan pada node yang dipilih. Penggantian seluruh berkas menimpa konfigurasi yang dibuat panel; saat menambahkan pengguna, konfigurasi mungkin perlu direset. Menghentikan layanan VPN tetap mempertahankan koneksi agen pengelola. · Konfigurasi inti · Perintah disalin · Salin perintah · Pilih hanya inti yang dibutuhkan pada node ini. Xray diinstal sebagai ketergantungan perutean/akuntansi ketika inti VPN membutuhkannya. Paket kernel yang diperlukan mungkin memerlukan akses jaringan. · Kelola inti · Hapus simpul ini? Hapus inboundnya terlebih dahulu. · Tidak ada node yang terhubung · Kesalahan · Tambahkan node, jalankan perintah instalasinya di server jarak jauh, lalu instal inti yang diperlukan di sini. Tetapkan inbounds ke node tersebut dan tambahkan ke akun pelanggan yang sama. · Buka panel tengah dengan HTTPS sebelum menghubungkan node. Untuk sertifikat pribadi, gunakan opsi file CA penginstal. · Terpasang, tidak ada inbound aktif · Perintah instalasi simpul · Instalasi gagal · Instal inti yang dipilih · Inti yang terpasang · Menginstal · Nama lokasi · Jerman / Frankfurt · Belum ada file masuk atau konfigurasi untuk inti ini. Buat inbound dulu. · Belum terpasang · Terputus / dinonaktifkan · Terhubung · Jalankan perintah ini sebagai root di server jarak jauh. Kode penyandingan sekali pakai akan habis masa berlakunya dalam 15 menit. Tidak ada inti VPN yang dipasang sampai Anda memintanya di sini. · Menunggu node menerima permintaan · Ketergantungan kernel memerlukan reboot manual pada node ini. · Hubungkan kembali · Mulai ulang · Berjalan · Simpan dan terapkan · Pilih semua · Pilih dan salin perintah · Ketergantungan bersama dapat melayani inti lain. Hentikan inti yang bergantung sebelum menghentikan ketergantungan bersama; hapus inti yang bergantung sebelum menghapus Xray. RADIUS dan SSH dimasukkan ke dalam agen: penghapusan akan menonaktifkan fiturnya. · Mulai · Berhenti · Node dan lokasi · Hapus inti · Hapus inti ini? Masuknya, pengguna dan penghitungnya akan disimpan; koneksi VPN yang terpengaruh akan berhenti. · Setel ulang

</details>

<a id="panel-template-104"></a>
<details>
<summary>resellers.html</summary>

[web/html/resellers.html](web/html/resellers.html)

Batal · Tutup · Konfirmasi · Hapus · Nonaktif · Sunting · Aktif · Memuat... · Tidak ada data. · Menunggu penyiapan · Wajibkan autentikasi dua faktor · Pindahkan akun ini dan kliennya ke tong sampah? Pengaturan, kuota, dan masa berlaku akan disimpan. · Autentikasi dua faktor · Grup · Akun · Tambah Reseller · Izinkan Ikhtisar · Kelola Ikhtisar · Tersedia · Hapus Reseller · Hapus pengecer dan hapus akunnya · Hapus reseller ini? Tindakan ini tidak dapat dibatalkan. · akun akan terpengaruh. Pilih apa yang harus dilakukan terhadapnya: · Hapus reseller, simpan akunnya · Akun tetap berfungsi dan berpindah ke admin. Mereka berhenti menghitung saldo reseller. · Ubah Reseller · Isi Ulang · Jumlah (GB) · Tambahkan GB ke saldo reseller ini. Jumlahnya langsung masuk ke traffic yang tersedia untuk dia jual. · Isi Ulang Saldo Traffic · Reseller · Tanpa Batas · Terpakai · Nama Pengguna · Tambahkan peran · Hapus peran yang tidak digunakan ini? · Belum ada peran. Tambahkan peran terlebih dahulu. · Peran reseller

</details>

<a id="panel-template-105"></a>
<details>
<summary>security.html</summary>

[web/html/security.html](web/html/security.html)

Nonaktif · Sunting · Aktif · Wajibkan autentikasi dua faktor · Administrator mewajibkan autentikasi dua faktor. Siapkan sebelum menggunakan panel. Fitur ini tidak dapat dinonaktifkan selama diwajibkan. · Buka Telegram dan konfirmasi sambungan · Putuskan sambungan · Buat tautan Telegram · Belum terhubung · Telegram · Keamanan akun · Salin tautan koneksi · Konfigurasi disimpan · Bot Telegram · Kata Sandi Saat Ini · Kata Sandi Baru · Autentikasi dua faktor · Menambahkan lapisan autentikasi tambahan untuk keamanan lebih. · Nonaktifkan autentikasi dua faktor · Masukkan kode dari aplikasi untuk menghapus autentikasi dua faktor. · Aktifkan autentikasi dua faktor · Iklan merek · Nama merek · Hubungi dukungan · Simpan · 🔄 Perbarui · Kode

</details>

<a id="panel-template-106"></a>
<details>
<summary>settings/panel/general.html</summary>

[web/html/settings/panel/general.html](web/html/settings/panel/general.html)

Buat klien secara otomatis · Hapus klien secara otomatis · Dipisahkan koma; default: benar, 1, ya, aktif · string seperti cron, mis. @every 1m · Kedaluwarsa default (hari) · Batas Default IP · Total bawaan (GB) · Aktifkan sinkronisasi LDAP · Aktifkan ketika atribut berarti dinonaktifkan (misalnya, shadowInactive) · Atribut bendera umum (opsional) · Jika disetel, ganti tanda VLESS; misalnya shadowInactive · Tag masuk · Balikkan bendera · Tuan Rumah LDAP · Pelabuhan LDAP · Tidak ada masuk yang ditemukan. Silakan buat satu di Inbounds. · Pilih masuk untuk dikelola (buat otomatis/delete) · Jadwal sinkronisasi · Nilai-nilai kebenaran · Gunakan TLS (LDAPS) · Atribut pengguna (nama pengguna/email) · Filter pengguna · Atribut bendera VLESS · Nama merek · Ditampilkan di halaman masuk, panel dan judul peramban. Kosongkan untuk nama bawaan. · Sertifikat · Tanggal dan Waktu · Jenis Kalender · Tugas terjadwal akan berjalan berdasarkan kalender ini. · Notifikasi Tanggal Kedaluwarsa · Dapatkan notifikasi tentang tanggal kedaluwarsa saat mencapai ambang batas ini. (unit: hari) · Lalu Lintas Eksternal · Informasikan API eksternal pada setiap pembaruan lalu lintas. · Menginformasikan API eksternal pada setiap pembaruan lalu lintas. · Lalu Lintas Eksternal Menginformasikan URI · Pembaruan lalu lintas dikirim ke URI ini. · Bahasa · Notifikasi · Ukuran Halaman · Tentukan ukuran halaman untuk tabel masuk. (0 = nonaktif) · Domain Pendengar · Nama domain untuk panel web. (biarkan kosong untuk mendengarkan semua domain dan IP) · IP Pendengar · Alamat IP untuk panel web. (biarkan kosong untuk mendengarkan semua IP) · Port Pendengar · Nomor port untuk panel web. (harus menjadi port yang tidak digunakan) · Jalur URI · URI path untuk panel web. (dimulai dengan ‘/‘ dan diakhiri dengan ‘/‘) · Path Kunci Privat · Path berkas kunci privat untuk panel web. (dimulai dengan ‘/‘) · Path Kunci Publik · Path berkas kunci publik untuk panel web. (dimulai dengan ‘/‘) · Model Catatan & Karakter Pemisah · Contoh Catatan · Durasi Sesi · Durasi di mana Anda dapat tetap masuk. (unit: menit) · Zone Waktu · Tugas terjadwal akan berjalan berdasarkan zona waktu ini. · Notifikasi Batas Traffic · Dapatkan notifikasi tentang batas traffic saat mencapai ambang batas ini. (unit: GB) · Strategi Umum · Kata Sandi

</details>

<a id="panel-template-107"></a>
<details>
<summary>settings/panel/security.html</summary>

[web/html/settings/panel/security.html](web/html/settings/panel/security.html)

Konfirmasi · Kata Sandi Saat Ini · Kata Sandi Baru · Username Baru · Username Saat Ini · Kredensial admin · Autentikasi dua faktor · Aktifkan 2FA · Menambahkan lapisan autentikasi tambahan untuk keamanan lebih.

</details>

<a id="panel-template-108"></a>
<details>
<summary>settings/panel/service.html</summary>

[web/html/settings/panel/service.html](web/html/settings/panel/service.html)

Berjalan · Berhenti · Terapkan · Pembaruan otomatis · Mulai saat boot · Mengaktifkan layanan sehingga panel dimulai secara otomatis setelah reboot. · terpasang · Status layanan · Output langsung dari status systemctl dan jurnal unit. · Muat default · Nama layanan · Nama unit systemd untuk panel (tanpa .service). Bawaan: vpn-ui. · Belum ada status. · Host ini tidak memiliki systemctl (bukan sistem systemd), sehingga layanan tidak dapat dikelola di sini. · saat boot · Jalankan sekarang · Segera mulai layanan. Jika panel saat ini berjalan secara manual pada port yang sama, hentikan instance tersebut terlebih dahulu (atau reboot) agar layanan dapat mengambil alih. · Status · Status unit saat ini. · File unit layanan · Unit systemd ditulis ke /etc/systemd/system/&lt;name&gt;.service. Edit jika Anda memerlukan opsi khusus, lalu Terapkan. · Layanan Sistem

</details>

<a id="panel-template-109"></a>
<details>
<summary>settings/panel/ssl.html</summary>

[web/html/settings/panel/ssl.html](web/html/settings/panel/ssl.html)

Batal · Layanan-layanan ini membaca sertifikat hanya saat mulai, jadi hanya bisa memakai yang baru dengan dimulai ulang. Kalau dibiarkan mati, layanan itu terus menyajikan sertifikat lama sampai mulai ulang sendiri. · Sebelum memakai satu percobaan · Token API Cloudflare · Butuh Zone:DNS:Edit pada zona ini ditambah Zone:Zone:Read. Token diberikan ke acme.sh lewat variabel lingkungan, tidak pernah disimpan di pengaturan, dan tidak pernah dikirim balik ke halaman ini. · (hanya sertifikat akhir, tanpa penerbit) · Perpanjang otomatis · Diterbitkan oleh · Sisa masa berlaku · Nama · Julukan · Salin · Hapus sertifikat ini · Dikelola di luar panel ini · Dapatkan SSL · Ketik alamat yang dipakai orang untuk menjangkau server ini. Kami yang menentukan cara membuktikan alamat itu milik Anda, dan memberitahukannya sebelum menghubungi Let's Encrypt. · Bawaan · Jenis kunci yang dibawa sertifikat berikutnya. Jenis ini ditetapkan saat sertifikat diterbitkan dan tidak bisa diubah setelahnya tanpa mengambil sertifikat baru. · Kunci privat tidak cocok dengan sertifikat ini · Perpanjangan mempertahankan apa pun yang dipakai saat sertifikat diterbitkan, jadi ini hanya berpengaruh pada sertifikat baru. · Label Anda sendiri untuk sertifikat ini. Ditampilkan di samping nama-nama yang dicakup sertifikat, tidak pernah menggantikannya. · Server ini dijangkau lewat HTTP biasa, jadi peramban memperingatkannya. Ketik alamat yang dipakai untuk menjangkaunya dan kami akan mengambil sertifikat gratis dari Let's Encrypt. · Belum ada sertifikat · Perpanjang · Ditandatangani sendiri · Sertifikat lingkungan uji, tidak dipercaya siapa pun · Panel · Langganan · Hanya mencakup satu tingkat: app.example.com tercakup, api.app.example.com tidak. · Wildcard hanya bisa dibuktikan lewat catatan DNS, jadi butuh token API Cloudflare. Tidak ada cara melakukannya lewat port 80. · Tentang sertifikat wildcard · Token butuh Zone:DNS:Edit pada zona ini ditambah Zone:Zone:Read, dan zona harus aktif di Cloudflare, artinya nameserver-nya mengarah ke sana.

</details>

<a id="panel-template-110"></a>
<details>
<summary>settings/panel/subscription/general.html</summary>

[web/html/settings/panel/subscription/general.html](web/html/settings/panel/subscription/general.html)

Berlangganan Clash / Mihomo · Aktifkan langganan langsung Clash dan Mihomo YAML. · Berlangganan JSON · Sertifikat · Informasi · Interval · Pengumuman · Teks pengumuman yang ditampilkan di klien VPN · Path Kunci Publik · Path berkas kunci publik untuk layanan langganan. (dimulai dengan ‘/‘) · Domain Pendengar · Nama domain untuk layanan langganan. (biarkan kosong untuk mendengarkan semua domain dan IP) · Aktifkan Layanan Langganan · Mengaktifkan layanan langganan. · Aktifkan perutean · Pengaturan global untuk mengaktifkan perutean (routing) di klien VPN. (Hanya untuk Happ) · Menyandikan · Konten yang dikembalikan dari layanan langganan akan dienkripsi Base64. · Aktifkan/Nonaktifkan endpoint langganan JSON secara mandiri. · Path Kunci Privat · Path berkas kunci privat untuk layanan langganan. (dimulai dengan ‘/‘) · IP Pendengar · Alamat IP untuk layanan langganan. (biarkan kosong untuk mendengarkan semua IP) · Jalur URI · URI path untuk layanan langganan. (dimulai dengan ‘/‘ dan diakhiri dengan ‘/‘) · Port Pendengar · Nomor port untuk layanan langganan. (harus menjadi port yang tidak digunakan) · URL Profil · Tautan ke situs web Anda yang ditampilkan di klien VPN · Aturan routing · Aturan routing global untuk klien VPN. (Hanya untuk Happ) · Tampilkan Info Penggunaan · Sisa traffic dan tanggal akan ditampilkan di aplikasi klien. · URL Dukungan · Tautan dukungan teknis yang ditampilkan di klien VPN · Judul Langganan · Judul yang ditampilkan di klien VPN · URI Proxy Terbalik · Path URI dari URL langganan untuk digunakan di belakang proxy. · Interval Pembaruan · Interval pembaruan URL langganan dalam aplikasi klien. (unit: jam) · Lanjutan · Dasar · Strategi Umum

</details>

<a id="panel-template-111"></a>
<details>
<summary>settings/panel/subscription/json.html</summary>

[web/html/settings/panel/subscription/json.html](web/html/settings/panel/subscription/json.html)

Jenis · Interval · Tambahkan Kebisingan · Konkurensi · Penundaan (md) · Panjangnya · Kebisingan · Paket · Hapus · xudp Konkurensi · Koneksi langsung · Secara langsung membuat koneksi dengan domain atau rentang IP negara tertentu. · Fragmentasi · Aktifkan fragmentasi untuk paket hello TLS · Pengaturan Fragmentasi · Mux · Mengirimkan beberapa aliran data independen dalam aliran data yang sudah ada. · Pengaturan Mux · Aktifkan Noises. · Jalur URI · URI path untuk layanan langganan. (dimulai dengan ‘/‘ dan diakhiri dengan ‘/‘) · URI Proxy Terbalik · Path URI dari URL langganan untuk digunakan di belakang proxy. · Domain Langsung · IP Langsung · Strategi Umum

</details>

<a id="panel-template-112"></a>
<details>
<summary>settings/panel/subscription/subpage.html</summary>

[web/html/settings/panel/subscription/subpage.html](web/html/settings/panel/subscription/subpage.html)

Salin · Kecepatan terbatas aktif · Unduh setelah ambang · Ambang belum tercapai · Ambang pemakaian data · Pemakaian wajar · Unggah setelah ambang · Tuan rumah · Terakhir online · Pengaturan Panel · Unduhan aplikasi langganan · Kredensial · Detail koneksi VPN bawaan · Perpanjangan otomatis · Batas perpanjangan otomatis · Perpanjangan terpakai · Durasi paket (hari) · Pelabuhan · Bahasa · Langganan · Kata Sandi · Tersisa · Aktif · Berkas konfigurasi · Diunduh · Kedaluwarsa · Nonaktif · Tanpa kedaluwarsa · Status · ID langganan · Info langganan · Kuota total · Tanpa batas · Diunggah · Penggunaan · Nama Pengguna

</details>

<a id="panel-template-113"></a>
<details>
<summary>settings/panel/telegram.html</summary>

[web/html/settings/panel/telegram.html](web/html/settings/panel/telegram.html)

Laporan pengiriman pesan · Buat tautan Telegram · Kirim pesan massal · Kirim pesan individual · Izin · Notifikasi · Proxy dan Server · Server API Telegram · Server API Telegram yang akan digunakan. Biarkan kosong untuk menggunakan server default. · Aktifkan Bot Telegram · Mengaktifkan bot Telegram. · Bahasa Bot Telegram · ID Obrolan Admin · ID Obrolan Admin Telegram. (dipisahkan koma)(dapatkan di sini @userinfobot) atau (gunakan perintah '/id' di bot) · Waktu Notifikasi · Waktu notifikasi bot Telegram yang diatur untuk laporan berkala. (gunakan format waktu crontab) · Outbound Xray · Proxy SOCKS · Hubungkan ke Telegram melalui proksi SOCKS5 atau outbound Xray yang dipilih. Mulai ulang panel setelah menyimpan. · Pengaturan crontab lanjutan · Setiap hari pukul 00.00 · Atur waktu harian (zona waktu panel) · Setiap jam · Setiap tanggal 1 pukul 00.00 · Setiap 6 jam · Setiap 12 jam · Setiap Minggu pukul 00.00 · Token Telegram · Token bot Telegram yang diperoleh dari '@BotFather'. · Iklan merek · Nama merek · Peringatan sisa masa berlaku (hari) · Cadangan Database · Kirim berkas cadangan database dengan laporan. · Notifikasi Beban CPU · Dapatkan notifikasi jika beban CPU melebihi ambang batas ini. (unit: %) · Notifikasi Login · Dapatkan notifikasi tentang username, alamat IP, dan waktu setiap kali seseorang mencoba masuk ke panel web Anda. · Peringatan sisa kuota (GB) · Hubungi dukungan · Nama pengguna Telegram yang dapat dihubungi pelanggan. Kosongkan agar tidak ditampilkan dalam pesan. · Strategi Umum

</details>

<a id="panel-template-114"></a>
<details>
<summary>settings/xray/advanced.html</summary>

[web/html/settings/xray/advanced.html](web/html/settings/xray/advanced.html)

Masuk · Keluar · Aturan Pengalihan · Template Konfigurasi Xray Lanjutan · File konfigurasi Xray akhir akan dibuat berdasarkan template ini. · Semua · Konfigurasi akhir node · Konfigurasi saat berjalan, termasuk inbound node, hanya dapat dibaca. Ubah pengaturan melalui templat dan formulir inbound. · Berkas saat berjalan tidak tersedia atau melebihi batas tampilan. Perbarui agen node dan muat ulang setelah Xray berjalan.

</details>

<a id="panel-template-115"></a>
<details>
<summary>settings/xray/balancers.html</summary>

[web/html/settings/xray/balancers.html](web/html/settings/xray/balancers.html)

Konfirmasi · Hapus · Sunting · Tidak ada penyeimbang yang ditambahkan. · Observatorium Ledakan · Beban Paling Sedikit · Ping Paling Sedikit · Observatorium · Acak · Robin Bulat · Tambahkan Penyeimbang · Failover · Pengalihan gateway · Setel ulang

</details>

<a id="panel-template-116"></a>
<details>
<summary>settings/xray/basics.html</summary>

[web/html/settings/xray/basics.html](web/html/settings/xray/basics.html)

Kosong · Reset ke Default · Strategi Protokol Freedom · Atur strategi output untuk jaringan dalam Protokol Freedom. · Strategi Pengalihan Keseluruhan · Atur strategi pengalihan lalu lintas keseluruhan untuk menyelesaikan semua permintaan. · Blokir Protokol BitTorrent · Log Akses · Jalur file untuk log akses. Nilai khusus 'tidak ada' menonaktifkan log akses · Perutean Dasar · Opsi ini akan memblokir lalu lintas berdasarkan protokol dan situs web yang diminta. · Opsi ini akan memblokir lalu lintas berdasarkan negara yang diminta. · Blokir Domain · Blokir IP · Koneksi langsung memastikan bahwa lalu lintas tertentu tidak dialihkan melalui server lain. · Domain Langsung · IP Langsung · Log DNS · Apakah akan mengaktifkan log kueri DNS · Catatan eror · Jalur file untuk log kesalahan. Nilai khusus 'tidak ada' menonaktifkan log kesalahan · Strategi Umum · Opsi ini akan menentukan penyesuaian strategi umum. · Perutean IPv4 · Opsi ini akan mengalihkan lalu lintas berdasarkan tujuan tertentu melalui IPv4. · Catatan · Log dapat mempengaruhi efisiensi server Anda. Disarankan untuk mengaktifkannya dengan bijak hanya jika diperlukan · Tingkat Log · Tingkat log untuk log kesalahan, menunjukkan informasi yang perlu dicatat. · Alamat Masker · Masker alamat IP, ketika diaktifkan, akan secara otomatis mengganti alamat IP yang muncul di log. · Routing NordVPN · NordVPN · URL tes outbound · URL yang digunakan saat menguji konektivitas outbound · Statistik · Statistik Unduh Masuk · Mengaktifkan pengumpulan statistik untuk lalu lintas unduh dari semua proxy masuk. · Statistik Unggah Masuk · Mengaktifkan pengumpulan statistik untuk lalu lintas unggah dari semua proxy masuk. · Statistik Unduh Keluar · Mengaktifkan pengumpulan statistik untuk lalu lintas unduh dari semua proxy keluar. · Terkunci karena terowongan VPN keluar sudah aktif: terowongan memerlukan penghitung ini, sehingga panel mengaktifkan keduanya dalam konfigurasi yang dibuatnya. Penghitungnya bersifat global, jadi 'langsung' dan setiap keluar yang ditulis tangan juga dihitung. Hapus terowongan untuk mendapatkan pengaturan ini kembali. · Statistik Unggah Keluar · Mengaktifkan pengumpulan statistik untuk lalu lintas unggah dari semua proxy keluar. · Perutean WARP · Opsi ini akan mengalihkan lalu lintas berdasarkan tujuan tertentu melalui WARP.

</details>

<a id="panel-template-117"></a>
<details>
<summary>settings/xray/dns.html</summary>

[web/html/settings/xray/dns.html](web/html/settings/xray/dns.html)

Konfirmasi · Hapus · Sunting · Tidak ada server DNS yang ditambahkan. · Tidak ada server Fake DNS yang ditambahkan. · Tambahkan Server · IP Klien · Digunakan untuk memberi tahu server tentang lokasi IP yang ditentukan selama kueri DNS · Nonaktifkan cache · Menonaktifkan caching DNS · Nonaktifkan Fallback · Menonaktifkan kueri DNS fallback · Nonaktifkan Fallback Jika Cocok · Menonaktifkan kueri DNS fallback ketika daftar domain yang cocok dari server DNS terpenuhi · Aktifkan DNS · Aktifkan server DNS bawaan · Aktifkan Kueri Paralel · Aktifkan kueri DNS paralel ke beberapa server untuk resolusi yang lebih cepat · Strategi Kueri · Strategi keseluruhan untuk menyelesaikan nama domain · Tanda DNS Masuk · Tanda ini akan tersedia sebagai tanda masuk dalam aturan penataan. · Gunakan Hosts Sistem · Gunakan file hosts dari sistem yang terinstal · Tambahkan DNS Palsu · Strategi Umum · Setel ulang

</details>

<a id="panel-template-118"></a>
<details>
<summary>settings/xray/outbounds.html</summary>

[web/html/settings/xray/outbounds.html](web/html/settings/xray/outbounds.html)

Batal · Konfirmasi · Hapus · Sunting · Gagal · Atur Ulang Lalu Lintas · Apakah Anda yakin ingin mereset traffic? · Keluar · Tambahkan Keluar · NordVPN · Tes · Tidak ada angka lalu lintas untuk keluar ini: tombol Statistik Unggah Keluar dan Unduh pada tab Dasar-dasar keduanya mati, sehingga inti tidak menghitung byte keluar sama sekali. Ini bukan pengukuran nol. · Turun · Naik · Pertama · Setel ulang

</details>

<a id="panel-template-119"></a>
<details>
<summary>settings/xray/reverse.html</summary>

[web/html/settings/xray/reverse.html](web/html/settings/xray/reverse.html)

Konfirmasi · Hapus · Sunting · Tidak ada proxy terbalik yang ditambahkan. · Tambahkan Revers · Setel ulang

</details>

<a id="panel-template-120"></a>
<details>
<summary>settings/xray/routing.html</summary>

[web/html/settings/xray/routing.html](web/html/settings/xray/routing.html)

Hapus · Sunting · Jaringan · Pelabuhan · Label Penyeimbang · Sumber IP · Pelabuhan Sumber · Rute VLESS · Domain · Tambahkan Aturan · Turun · Pertama · Terakhir · Naik · Protokol

</details>

<a id="panel-template-121"></a>
<details>
<summary>settings.html</summary>

[web/html/settings.html](web/html/settings.html)

Batal · Tersalin · Memuat... · Pengaturan Panel · Sembunyikan log langkah · Tampilkan log langkah · Bot Telegram · Setiap perubahan yang dibuat di sini perlu disimpan. Harap restart panel untuk menerapkan perubahan. · Umum · Mulai Ulang Panel · Apakah Anda yakin ingin merestart panel? Jika Anda tidak dapat mengakses panel setelah merestart, lihat info log panel di server. · Simpan · Masukkan kode dari aplikasi untuk mengubah kredensial administrator. · Ubah kredensial · Nonaktifkan autentikasi dua faktor · Masukkan kode dari aplikasi untuk menghapus autentikasi dua faktor. · Aktifkan autentikasi dua faktor · Otentikasi · Layanan Sistem · Mulai ulang juga, memutus semua pengguna: · +{n} nama lagi · Kemajuan · Hapus sertifikat {name} beserta semua versi yang tersimpan di dalamnya? Tindakan ini tidak bisa dibatalkan. · Menghapusnya beserta semua versi tersimpan. Ditolak selama masih ada yang memakainya. · Kedaluwarsa · Dapatkan SSL · Kedaluwarsa dalam {days} hari · Kedaluwarsa hari ini · Kedaluwarsa besok · Masih berlaku {days} hari lagi · Let's Encrypt hanya mengizinkan 5 sertifikat per 7 hari untuk kumpulan nama yang sama persis, dan percobaan yang gagal ikut dihitung. · Lebih kecil dan lebih cepat daripada RSA. Semua klien masa kini menanganinya; yang sangat lama mungkin tidak. · Kurva yang lebih besar daripada P-256. Lebih lambat, dan didukung lebih sedikit klien. · Bekerja dengan semuanya, termasuk klien Windows lama yang memakai SSTP dan IKEv2. Pilih ini kecuali Anda punya alasan untuk tidak memilihnya. · Kompatibilitasnya sama dengan RSA 2048, dengan handshake yang lebih lambat dan tanpa keuntungan keamanan yang nyata saat ini. · Algoritma kunci · Apa yang terjadi · Nama host atau alamat IP · Tambahkan julukan · Ubah julukan · Apa saja yang membantu Anda mengenalinya · Julukan · Perpanjang · Perpanjangan dikoordinasikan dengan Let's Encrypt dan bebas dari semua batas, jadi tidak memakan kuota. · Perpanjang sekarang · Sertifikat diganti dengan metode yang sama seperti saat pertama kali diterbitkan, jadi tidak ada yang perlu dipilih lagi. · Selesai · Tidak berhasil · Mengambil sertifikat Anda · Memperpanjang sertifikat Anda · Tampilkan log · Belum ada yang dicatat · Menyiapkan klien sertifikat · Memeriksa sisa kuota sertifikat minggu ini · Memeriksa token Cloudflare · Memeriksa jam server ini · Meminta sertifikat ke Let's Encrypt · Memeriksa kebutuhan server ini · Melihat sertifikat yang sudah ada · Memeriksa percobaan terakhir · Menulis sertifikat ke disk · Memeriksa bahwa port 80 bebas · Memeriksa bahwa {name} mengarah ke server ini · Memeriksa nama yang Anda minta · Panel · Langganan · Sertifikat baru sudah disajikan. · Berhenti menyajikan sertifikat ini pada {target}? · Listener itu kembali ke HTTP biasa setelah mulai ulang berikutnya, dan peramban akan memperingatkannya. Tidak ada yang terputus sekarang. · Tambahkan {apex} juga · {apex} sendiri TIDAK tercakup. Wildcard hanya cocok dengan satu label, jadi ia mencakup app.{apex} tetapi bukan {apex}. · {apex} juga ada di daftar, jadi nama polosnya dan subdomainnya sama-sama tercakup. · Pengelola SSL · Beberapa pengaturan rentan terhadap serangan. Disarankan untuk memperkuat protokol keamanan guna mencegah pelanggaran potensial. · Port default panel rentan. Harap konfigurasi port acak atau tertentu. · Jalur URI default panel tidak aman. Harap konfigurasi jalur URI kompleks. · Panel kekurangan koneksi yang aman. Harap instal sertifikat TLS untuk perlindungan data. · Jalur URI default JSON langganan tidak aman. Harap konfigurasikan jalur URI kompleks. · Jalur URI default langganan tidak aman. Harap konfigurasi jalur URI kompleks. · Peringatan keamanan · Yakin · Perangkat tepercaya

</details>

<a id="panel-template-122"></a>
<details>
<summary>xray.html</summary>

[web/html/xray.html](web/html/xray.html)

Memuat... · Konfigurasi Xray · Segarkan · Klien · Jaringan · Pelabuhan · Lalu Lintas · (kustom) · Terjadi kesalahan saat menjalankan Xray · Iklan Semua · IP Pribadi · Rute VLESS · Konfigurasi inti · Belum ada file masuk atau konfigurasi untuk inti ini. Buat inbound dulu. · Terputus / dinonaktifkan · Menunggu node menerima permintaan · Node dan lokasi · Setiap perubahan yang dibuat di sini perlu disimpan. Harap restart panel untuk menerapkan perubahan. · Penyeimbang · Keluar · Aturan Pengalihan · Lanjutan · Tambahkan Penyeimbang · Penyeleksi · Strategi · Sunting Penyeimbang · Keluarkan outbound ini dari gateway sebelum menghapusnya. · Menandai · Dasar · Tambahkan Server · Templat DNS · Domain · Sunting Server · IP yang Diharapkan · Tambahkan DNS Palsu · Edit DNS Palsu · Subnet Kumpulan IP · Ukuran Kolam · Tambahkan Keluar · Tambahkan Revers · Alamat · Edit Keluar · Edit Revers · Revers · Tes · Gagal menguji outbound · Tes gagal · Hasil Tes · Tes berhasil · Tidak dihitung · Tipe · Mulai ulang Xray · Tambahkan Aturan · Pengimbang · Tujuan · Edit Aturan · Masuk · Info · Sumber · Simpan · Protokol · Jangan tampilkan lagi · Koneksi ini tidak aman. Harap hindari memasukkan informasi sensitif sampai TLS diaktifkan untuk perlindungan data. · Peringatan keamanan · Terjadi kesalahan · Yakin

</details>

</details>
