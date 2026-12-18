# VPN-UI v1.0.0 — İlk kararlı sürüm

[English](README.md) | [فارسی](README_FA.md) | [العربية](README_AR.md) | [Español](README_ES.md) | [Bahasa Indonesia](README_ID.md) | [日本語](README_JA.md) | [Português (Brasil)](README_PT_BR.md) | [Русский](README_RU.md) | [Türkçe](README_TR.md) | [Українська](README_UK.md) | [Tiếng Việt](README_VI.md) | [简体中文](README_ZH.md) | [繁體中文](README_ZH_TW.md)

[**Panel seçenekleri başvurusu**](#panel-options)

VPN-UI, çok protokollü bir VPN yönetim panelidir. **v1.0.0, bu çatalın ilk kararlı sürümüdür.** Kaynak, yükleyiciler ve güncellemeler, [Sir-MmD/vpn-ui](https://github.com/admin6501/vpn-ui) ve [3X-UI](https://github.com/Sir-MmD/vpn-ui) temel alınarak [admin6501/vpn-ui](https://github.com/MHSanaei/3x-ui) adresinden gelir.

## On üç dil

Panel, abonelik tarayıcı sayfası, yerleşik Telegram botu ve paylaşılan kullanıcı arayüzü kontrolleri İngilizce, Farsça, Arapça, İspanyolca, Endonezce, Japonca, Brezilya Portekizcesi, Rusça, Türkçe, Ukraynaca, Vietnamca, Basitleştirilmiş Çince ve Geleneksel Çince'yi desteklemektedir. Dil seçicide web dilini seçin; Telegram ayarlarında bot dilini yapılandırın. Bot, her Telegram sohbeti için ayrı bir otomatik tercihi değil, yapılandırılmış dili kullanır.

Eş zamanlı panel ve abonelik istekleri de dahil olmak üzere web istekleri kendi dillerini korur. Bölgesel değişkenler desteklenen yerel ayarlara çözümlenir. Diyaloglar, takvimler ve sayfalandırmalar seçilen dili kullanır. Protokol tanımlayıcıları, konfigürasyon anahtarları, komut adları ve tanılama çıktıları orijinal söz dizimini korur. Terminal kurulumcuları İngilizce kullanır; geçiş sihirbazı Farsça ve İngilizce sunmaktadır. Bkz. [docs/TRANSLATIONS.md](#guide-docs-translations-md).

## Protokoller ve çekirdekler

| Çalışma zamanı | Protokoller ve uygulamalar |
| --- | --- |
| Paketlenmiş Röntgen | VLESS, VMess, Trojan, Shadowsocks, Hysteria2, AnyTLS, TUIC, NaiveProxy, WireGuard |
| Taşınabilir VPN arka uçları | OpenVPN (TCP/UDP), OpenConnect (ocserv), L2TP, PPTP, SSTP ve IKEv2 |
| Çekirdek tünelleri | WireGuard (`wg-c`), AmneziaWG (`awg`) ve GRE, desteklendiğinde isteğe bağlı IPsec veya FOU ile |
| Dahili röleler | Hesap başına kimlik doğrulamayla MTProto proxy ve SSH proxy |

IPsec, çekirdek kurulumda seçilebilir ve aynı zamanda L2TP/IKEv2'nin paylaşılan bir bağımlılığıdır. Kurulu başka bir çekirdek onlara ihtiyaç duyarken gerekli bağımlılıklar korunur. Kernel WireGuard ve yerel Xray WireGuard farklı uygulamalardır. Yerleşik SSH özelliği VPN trafiğini iletir; bir kök kabuk sağlamaz.

Tam ikili dosyalar arasında taşınabilir arka uçlar, yamalı Xray çekirdeği, bir ACME istemcisi ve altı coğrafi veri dosyası bulunur: taban, İran ve Rusya geoip/geosit. İşletim sistemi paketleri, çekirdek modülleri, çekirdek başlıkları ve DKMS, ana bilgisayar gereksinimleri olmaya devam ediyor. Çekirdekler sayfası yükleme ilerlemesini, eksik önkoşulları ve gerçek hizmet durumunu gösterir. Düz GRE, IPsec etkinleştirilmediği sürece şifrelenmez; PPTP eski bir protokoldür. Bkz. [docs/ARCHITECTURE.md](#guide-docs-architecture-md).

## Kullanıcılar, gruplar ve abonelikler

**Kullanıcılar**'da müşterileri, **Gelenler**'de altyapıyı ve **Gruplar**'da yeniden kullanılabilir gelen atamaları yönetin. Bir hesap, paylaşılan bir kota ve abonelikle birden fazla uyumlu gelen ve konumu kullanabilir. Grup, hesap kimlik bilgilerini değiştirmeden güncelleme atamalarını değiştirir. Bireysel üyelik anahtarları ve genel hesap anahtarı ayrı kalır.

API alan adı `totalGB` olmasına rağmen trafik sınırları bayt cinsinden saklanır. Sıfır trafik limiti olan bir hesabın trafikte sınırsız olması; sıfırın sona ermesi sınırsız süre anlamına gelir. Gecikmeli başlatma planları ilk kullanımda başlar. Genel bakış toplamları, her üyelik için bir kullanıcıyı değil, benzersiz hesapları sayar. Abonelik kimliğinin farklı hesaplar arasında paylaşılması, bunların yapılandırmalarını birlikte yayınlar; kimliklerini birleştirmez veya ayrı limitlerini tek bir ortak hesap kotasına dönüştürmez.

Paketlenmiş çekirdek, yeni kullanımı kaynağına bağlar. Hesap Bilgileri, ölçülen hisseleri ve geçmişe ait ilişkilendirilmemiş bakiyeleri ayrı ayrı gösterir. Yükseltme mevcut kullanımı korur; yalnızca hesaba ait eski kayıtlar, geçmiş bir bölünmeyi yeniden oluşturamaz. Hesap/yapılandırma dışa aktarımlarında harici Proxy uç noktaları tutarlı bir şekilde kullanılır. OpenVPN profilleri ve WireGuard eş dosyaları, ilgili yapılandırma görünümlerinden indirilebilir.

### Trafiği yenileyin, sıfırlayın ve dondurun

**Kullanıcılar → müşterinin üç noktalı menüsü → Yenile** üyeliklerdeki mevcut yükleme/indirmeyi temizler, tam paket süresini şu andan itibaren başlatır ve hesabı etkinleştirir. Yalnızca trafik, yalnızca süreli, birleşik ve tamamen sınırsız planlar desteklenir. Kota, şifre, UUID, abonelik kimliği, cihaz anahtarları, eş adresleri ve gelen erişim değişmeden kalır. Bilinmeyen miras süreleri bir kez gün sayısını sorar ve hatırlar.

**Trafiği sıfırla**, geçerlilik süresini yeniden başlatmadan veya manuel olarak devre dışı bırakılan bir hesabı etkinleştirmeden mevcut kullanımı temizler. **Dondur** kalan günleri duraklatır; dondurma işlemi geri kalan kısmı geri yükler. Yenilemede bunun yerine kayıtlı paket süresinin tamamı kullanılır. Ömür boyu muhasebe ve kümülatif düğüm sayaçları korunur. Temsilci sınırlamaları ve engelli üyelikler hâlâ geçerlidir. Bkz. [docs/CLIENT-RENEWAL.md](#guide-docs-client-renewal-md) ve [docs/PANEL-GUIDE.md](#guide-docs-panel-guide-md).

### Hız ve erişim sınırları

İndirme/yükleme geçersiz kılmaları KB/s, MB/s veya Mbps'yi kabul eder. Boş, gelen ayarı devralır; sıfır o yönde sınırsız demektir. Depolama 1024 bayt KB/s kullanır, Mbps ise ondalık megabit anlamına gelir. Kullanıcı arayüzünün MB/sn'si 1024 tabanlı bayt kullanır: **3 MB/s = 24 Mib/s ≈ 25.17 Mbps**. Hız değerleri pozitif olduğunda en az 1 KB/s'ye yuvarlanır.

Kaynak IP sınırları, bir NAT'ın arkasındaki fiziksel cihazları değil, görünür adresleri sayar. Oturum ve eş sınırları protokole bağlıdır. WireGuard/AmneziaWG ayrı cihaz yapılandırmaları yayınlar. Desteklenen limitler her formda gösterilmektedir; düğüm oturumu/IP sınırları her düğüm için yereldir.

## Yöneticiler ve temsilciler

İlk yönetici, korunan panelin sahibidir. Yönetici rolleri ve özel izinler işlemleri belirler; grup/gelen atamalar kapsamlarını belirler. Sahibine duyarlı veritabanı, kimlik doğrulama ve yürütülebilir işlemler ayrı korumayı korur. Açık bir panel ayarları izni, Telegram, LDAP, sertifikalar ve hizmet ayarları dahil olmak üzere izin verilen ayarlar sayfasının tamamını açar.

Yeni temsilci hesapları, tüketime dayalı muhasebeyi ve kapsamlı rolleri kullanır. Mevcut ön ödemeli hesaplar kendi faturalandırma kurallarını korur. Güncelleme, silme ve kullanım sıfırlama izinleri ayrıdır. Manuel yenileme, daha dar kapsamda hem güncelleme hem de sıfırlama izni gerektirir. Sahiplik aktarımı, müşteri kimlik bilgilerini korur ve uygun sahiplerle sınırlıdır. Ödeneği tükenen bir temsilci, yapılandırılmış bağlantı kesme ilkesine tabi olmaya devam eder.

Oturum açılan her hesap, **Hesap güvenliği**'nde kendi kimlik doğrulayıcısını yönetebilir. Kayıt, geçerli şifreyi ve geçerli bir tek kullanımlık kodu gerektirir. Yöneticiler temsilciler için iki faktörlü kayıt talep edebilir; Bekleyen kayıt yalnızca hesap güvenliğine ve oturumu kapatmaya izin verir. Sırlar ve abonelik bağlantıları kimlik bilgileri olarak değerlendirilmelidir.

## Çok konumlu düğümler

Tek bir merkezi panel, giden doğrulanmış HTTPS üzerinden özel konum aracılarını yönetir. Bir düğüm bir panelle eşleştirilir. Aracıyı ayrı bir konum sunucusuna yükleyin, ardından düğümün Çekirdekler iletişim kutusunda gerekli çekirdekleri seçin; ilk aracı kurulumu hiçbir VPN çekirdeğini etkinleştirmez. **Düğümleri ve konumları yönetin** ile düğüm yönetimini devredin. Temsilciler bu altyapı hibesini alamazlar.

Temsilci yoklaması ve görünür Düğümler sayfası her saniye yenilenir. Ana bilgisayar tanılamaları normalde her beş saniyede bir ayrı olarak yenilenir. Değiştirilmemiş anlık görüntüler, istemci tablolarının yeniden yazılmasını önler; Değiştirilen konfigürasyon, etkilenen çekirdekleri uzlaştırır. Çekirdek yükleme/kaldırma, çalışma zamanı kontrolleri ve yapılandırma düzenlemeleri, kalıcı ilerleme ve onayları gösterir.

Hesaplarda konumlar arasında tek bir merkezi kota ve abonelik bulunur. Kabul edilen kümülatif raporlar iki kez faturalandırılmaz. Değişiklikler eşzamansız olarak yayılır; uçuş içi trafik ve eşzamanlı konumlar kısa süreliğine kotayı aşabilir. Çevrimiçi düğüm verileri 35 saniye sonra eski hale gelir. Yönetim kiralamasının 90 saniye süreyle kaybedilmesi, sayaçları korurken VPN veri düzlemini durdurur; yeni ve geçerli bir anlık görüntü hizmeti geri yükler. Bkz. [docs/NODES.md](#guide-docs-nodes-md) ve [docs/NODES.fa.md](#guide-docs-nodes-md).

## Sistem gereksinimleri

Linux amd64 (x86-64) veya arm64 (aarch64), root erişimi, Bash ve çalışan bir systemd sistemi gereklidir. Ubuntu 24.04 ve Debian 12/13 önerilen dağıtım hedefleridir. Ana bilgisayar ağı ayrıcalıkları ve protokole özgü modüller hâlâ gereklidir. Başarılı bir panel kurulumu, her dağıtım, çekirdek veya VPS'deki her protokolü onaylamaz. Bkz. [tablo.md](#guide-table-md).

Standart kurulum dizini `/opt/vpn-ui`'dir. Yüklenen yürütülebilir dosya, her iki mimaride de `/opt/vpn-ui/vpn-ui-amd64` uyumluluk adını korur. Paketlenmiş çekirdek dosya adları gerçek mimarilerini takip eder. Düğüm `/opt/vpn-ui-node` ve kendi systemd hizmetini kullanır.

## Çevrimiçi yükleyin veya güncelleyin

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/deploy.sh -o deploy.sh
sudo bash deploy.sh
```

Aynı komut, veritabanını ve oturum açma ayarlarını korurken mevcut bir standart kurulumu günceller. Önce yedekleyin. Yeni kurulumlar rastgele kimlik bilgilerini, bağlantı noktasını ve web yolunu yazdırır. Yazdırılan HTTP/HTTPS şemasıyla tam URL'yi açın ve `0.0.0.0` gibi bir dinleme adresini sunucunun ulaşılabilir adresiyle değiştirin. Yeni kurulumlar, TLS yapılandırılana kadar HTTP kullanır.

Mevcut eşleştirilmiş bir düğüm için yükleyicisini indirin ve çalıştırın; menüden yükle/güncelle'yi seçin. Mevcut eşleştirme ve sayaçlar korunur:

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/install-node.sh -o install-node.sh
sudo bash install-node.sh
```

Yeni bir düğüm, merkezi panelde oluşturulan eşleştirme komutunu kullanmalıdır. Düğüm menüsü ayrıca durum, başlatma, durdurma, yeniden başlatma, son günlükler ve onaylanmış kaldırma işlemlerini de sağlar. `--install` doğrudan menü dışı güncelleme yolunu tutar. Bkz. [management-cli-plan.md](#guide-management-cli-plan-md).

## Çevrimdışı kurulum ve güncelleme

Mimariyle eşleşen `install-offline.sh` ve `SHA256SUMS` ikili dosyasını [kararlı sürümden](https://github.com/admin6501/vpn-ui/releases/tag/v1.0.0) indirin. Bunları birlikte aktarın ve kurulumdan önce mevcut dosyaları doğrulayın:

```bash
sha256sum --ignore-missing -c SHA256SUMS
sudo bash install-offline.sh ./vpn-ui-amd64
# ARM64: sudo bash install-offline.sh ./vpn-ui-arm64
```

İsteğe bağlı apt önkoşul sorusu, EOF dahil olmak üzere varsayılan olarak **Hayır** şeklindedir. Hayır, panel kurulumunu yerel tutar; Evet ulaşılabilir apt depoları gerektirir. apt hataları raporlanır ve yerel kurulum devam eder. Gerekli işletim sistemi paketlerini ve çekirdek modüllerini ayrı ayrı önceden yükleyin veya aktarın. Güncellemeler veritabanını, kimlik bilgilerini ve TLS ayarlarını korur ve özel geri alma yedeklerini saklar.

Yükleyici `VPNUI_OFFLINE=1` kayıtlarını yaparak otomatik paket indirmeleri, genel IP aramasını ve coğrafi veri güncellemelerini devre dışı bırakır. VPN trafiği hala çalışıyor; manuel güncellemeler, WARP ve ACME verilmesi/yenilenmesi hala internete ihtiyaç duyuyor. Çevrimdışı düğüm kurulumu için, eşleştirme seçenekleriyle eşleşen düğüm ikilisini ve `install-node.sh`'yi kullanın. Bkz. [docs/OFFLINE-INSTALL.md](#guide-docs-offline-install-md).

## PasarGuard yedekleme geçişi

Önce uyumlu bir hedef panel yükleyin. VPN hesapları ve gelenleri boş olmalıdır; mevcut panel web/TLS ayarları korunur. Çalıştır:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/migration/install.sh)
```

Farsça veya İngilizce'yi seçin ve mutlak yedek ZIP yolunu sağlayın. Geçiş paketi, başka bir panel ikili dosyasını değil, komut dosyalarını ve yapılandırmayı içerir. Python 3 ve unzip gereklidir. Çevrimdışı dönüştürme için `vpn-ui-auto-migration.zip`'yi aktarın ve çıkarın, ardından `migrate.sh`'yi doğrudan yedekleme yoluyla çalıştırın.

Desteklenen hesap kimlikleri, yönetici sahipliği, gruplar/atamalar, ana bilgisayarlar, parola karmaları ve abonelik uyumluluğu meta verileri içe aktarılır. Önceki yönetici şifresini kullanın; karmalar düz metin parolasını açığa çıkaramaz. PasarGuard düğümleri içe aktarılmaz. Değiştirilen alan adı/IP, abonelik temel adresinin güncellenmesini ve dışa aktarılan uç noktaların kontrol edilmesini gerektirir. Dönüştürülen yapılandırmayı gözden geçirin ve gerçekte kullandığınız protokolleri test edin. Bkz. [migration/INSTALL-MIGRATION.fa.md](#guide-migration-install-migration-fa-md).

## Çalıştırma, yedekleme ve kurtarma

```bash
sudo vpn-ui
systemctl status vpn-ui --no-pager
journalctl -u vpn-ui -n 100 --no-pager
```

Erişimi kurtarmak için yazdırılan özel oturum açma ayrıntılarını veya yönetim menüsünü kullanın. SQLite dosyalarını kopyalamadan önce hizmeti durdurun ve WAL/SHM sepetlerini koruyun veya tutarlı bir SQLite yedeklemesi yapın. TLS malzemesini, hizmet geçersiz kılmalarını ve düğüm veritabanlarını güvenli bir şekilde koruyun. Trafiğin sıfırlanması veya yenilenmesi, veritabanı geri yüklemesi değildir. Kaldırma verileri kaldırır; Devam etmeden önce onayını inceleyin. Bkz. [accounts-upgrade-guide.md](#guide-accounts-upgrade-guide-md) ve [SECURITY.md](#guide-security-md).

## Varlıkları serbest bırak

| Dosya | Amaç |
| --- | --- |
| `vpn-ui-amd64` | Linux x86-64 için tam merkezi panel |
| `vpn-ui-arm64` | Linux aarch64 için tam merkezi panel |
| `vpn-ui-node-amd64` | Linux x86-64 için özel konum aracısı |
| `vpn-ui-node-arm64` | Linux aarch64 için özel konum aracısı |
| `install-offline.sh` | Geri alma desteğiyle yerel panel yükleyici/güncelleme |
| `install-node.sh` | Node kurulumu, güncelleme ve yönetim menüsü |
| `vpn-ui-auto-migration.zip` | PasarGuard dönüşüm komut dosyaları ve yapılandırması |
| `SHA256SUMS` | Yukarıdaki indirilebilir yedi yapı için SHA-256 sağlama toplamları |

## Oluşturma, test etme ve belgeleme

```bash
git clone --recurse-submodules https://github.com/admin6501/vpn-ui.git
cd vpn-ui
./build.sh --help
./build.sh
```

`go.mod`'deki Go araç zincirini ve sabitlenmiş alt modülleri/güvenlik yamalarını kullanın. Tam sürüm, çekirdeklerini, arka uçlarını ve tüm coğrafi verilerini oluşturmalıdır; atlanan paketler geliştirme ikili dosyaları üretir. Oluşturma, çevrimiçi bağımlılıkları, bir C araç zincirini ve gerektiğinde Docker da dahil olmak üzere arka uç oluşturma araçlarını gerektirir. ACME, istemci paketiyle birlikte bile internete ihtiyaç duyuyor.

Sürüm iş akışı, desteklenen dillerdeki yerel mimarileri, odaklanmış muhasebe ve izin davranışını, gerçek Xray/düğüm veri yollarını, çevrimdışı yükleme/güncellemeyi ve tarayıcı davranışını doğrular. Ayrı Incus protokolü/dağıtım matrisi, hazırlanmış ayrıcalıklı bir VM ana bilgisayarı ve internet gerektirir; varlığı her matris girişinin yeniden çalıştırıldığının kanıtı değildir. Bkz. [test_unit/README.md](#guide-test-unit-readme-md), [docs/INDEX.md](#documentation), [api-reference.md](api-reference.md) ve [.github/workflows/release.yml](.github/workflows/release.yml).

## Lisans

[GPL-3.0](LICENSE). Orijinal proje ve üçüncü taraf bildirimleri bozulmadan kalır. Satıcı/alt modül README'ler kendi bileşenlerini tanımlar; Panel kurulumu ve çalıştırılması için bu çatalın kılavuzlarını kullanın.


## Telegram satış botu

VPN-UI için cüzdanlı isteğe bağlı Telegram satış ve servis yönetimi botu Ubuntu veya Debian üzerine kurulabilir. Yeni kurulum yerel veritabanı oluşturur; Cloudflare verilerini aktarmaz. [Bot kılavuzu](#guide-telegram-bot-readme-sales-bot-md).

Bağımsız satış botu Farsça kullanır; birden çok panel, kategori, kalan hakkı koruyan yenileme ve isteğe bağlı taşıma sunar. [API](api-reference.md#representative-and-bot-integration) ve [taşıma](#guide-docs-bot-location-migration-fa-md).

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/scripts/install-telegram-bot.sh -o install-telegram-bot.sh && sudo bash install-telegram-bot.sh
```

<!-- embedded-guides -->
<a id="documentation"></a>
## Belgeler ve kullanım kılavuzu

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
<summary>Panel seçenekleri</summary>


<a id="panel-template-1"></a>
<details>
<summary>activity.html</summary>

[web/html/activity.html](web/html/activity.html)

Tümü · İptal · Kapat · Oluştur · Sil · Devre Dışı · Düzenle · Eklenmiş dengeleyici yok. · Etkin · Giriş Yap · Çıkış Yap · Uygulama adı · Eski etkinlik kayıtlarını otomatik sil · Trafik engellendi · Seçilebilir · Son yönlendirilen bağlantı · Henüz bağlantı yönlendirilmedi · Elle seçim · Tercih edilen rota · Yakın zamanda kullanıldı · Son seçim kullanılamıyor · Dengeleyicinin canlı durumu kullanılamıyor · Değiştiren · İstemci sahibi · Ödemeyi onayla · İstemci son değişiklik için ödeme yaptı mı? · Tarih ve saat · Eşleşen etkinlik kayıtları silinsin mi? · Bu ayın geçmişini sil · Bu tarihe kadar sil (UTC) · İndirme bağlantısı · Olay · Değişen alanlar · Şu anda erişilebilir çıkış yok · Yenile · Geçmişimden gizle · Hesaba göre filtrele · Son 60 kayıt ve son 24 saatteki tüm kayıtlar korunur. · Düşük kota bildirimlerini göster · Yaklaşan süre sonu bildirimlerini göster · Ay (UTC) · Hesabım · Sonraki · This entry is not hidden · Onay bekleyen ödeme yok · İşletim sistemi · Kota veya süre artırıldı · Yeni istemciler, yenilemeler ve kota veya süre artışları, ödemeyi onaylayana kadar beklemede kalır. · İstemci ödemelerini hatırlat · Platform · Önceki · İstemci değişikliklerini kaydet · Kalan kota · Otomatik yenileme bildirimlerini göster · Otomatik yenilemeler · Restore to history · Saklama süresi (gün) · Bu hesabın kendi giriş ve çıkış geçmişini görmesine izin ver · Geri dönüşüm kutusu · İstemciyi geri yüklerken yeni trafik kotasını ve geçerlilik süresini belirleyin. · Müşterilerim · Kalıcı olarak sil · Bu kayıt kalıcı olarak silinsin mi? · Geri dönüşüm kutusunu boşalt · Bu bölümdeki tüm kayıtlar kalıcı olarak silinsin mi? · Yöneticiler ve bayiler · Geri yükle · Sahibi bilinmiyor · E-posta · Bitiş · Bitiş (gün) · Müşteriler · Toplam Akış · Geri dönüş · En Az Yük · En Az Ping · Rastgele · Yuvarlak Robin · GB başına gün · Gidenler · Yük devretme · Ağ geçidi yük devri · Acil durum çıkışları · Ana çıkış · Sıralı yedek çıkışlar · Kaydet · Başarılı · Sınırsız · Güncelle · Kullanıcı Adı

</details>

<a id="panel-template-2"></a>
<details>
<summary>admins.html</summary>

[web/html/admins.html](web/html/admins.html)

Tümü · İptal · Onayla · Oluştur · Sil · Devre Dışı · Düzenle · Etkin · Yükleniyor... · Yöneticiler · Veri yok. · Hiçbiri · Bu hesap ve istemcileri geri dönüşüm kutusuna taşınsın mı? Ayarları, kotaları ve geçerlilik süreleri korunur. · Yönetici Ekle · Özel izinler · Yöneticiyi Sil · Bu yönetici silinsin mi? Bu işlem geri alınamaz. · Yöneticiyi Düzenle · Takma Ad · Panel sahibi · İzinler · Gelenleri Yeniden Ata · Bu yöneticiye ait tüm gelenleri başka bir yöneticiye taşıyın. · Bu rolü silmeden önce yöneticileri başka bir role atayın. · Bu yönetici rolü silinsin mi? · Rol adı · Yönetici rolleri · Süper Yönetici · Tüm izinler etkindir. Korumalı işlemler yalnızca panel sahibine açıktır. · İki adımlı doğrulama · Kullanıcı Adı · Gruplar · Durum

</details>

<a id="panel-template-3"></a>
<details>
<summary>client_activity.html</summary>

[web/html/client_activity.html](web/html/client_activity.html)

İptal · Kapat · Sil · Devre Dışı · Etkin · Veri yok. · Çevrimdışı · Çevrimiçi · İstemci etkinliği · Son 30 gündeki yerel bağlantı etkinliği. Kaydı istemci ayarlarından açın. · Şehir · Bağlantılar · İlk görülme · Son görülme · IP tabanlı konum yaklaşıktır. · Çevrimiçi IP sorgulama · Etkinleştirildiğinde, konum veya operatör bilgisi eksik olan genel IP adresleri istemci ayrıntıları açıldığında HTTPS üzerinden IPWhois hizmetine gönderilir. · İl veya bölge · IP ve alan adı ayrıntıları · Yenile · Ağ operatörü · Sonraki · Görüntülenecek istemci etkinliği yok · Gözlemlenen aralık · Gözlenen alan adları · Gözlenen IP adresleri · Önceki · Tüm etkinlik günlüklerini sil · Geçerli aramanın dışındakiler de dahil olmak üzere erişebildiğiniz tüm istemci etkinlik günlükleri kalıcı olarak silinsin mi? · Bu istemcinin günlüklerini sil · Bu istemcinin seçilen etkinlik günlükleri kalıcı olarak silinsin mi? · Başlangıç (UTC) · Bitiş (UTC) · Seçilen günlükleri tüm tarihler için silmek üzere iki tarihi de boş bırakın. Aralık iki tarihi de ve bağlantı başlangıç saatini esas alır. · Bağlantı etkinliğini kaydet · Süre · Ayrılma zamanı · Bağlantı geçmişi · Bağlanma zamanı · Toplam kullanım · Ayrılma zamanı bilinmiyor · Otomatik yenileme · Aralık · Detaylar · İndirme · Yükleme · Dakika · Saniye · Ara · Bir şeyler yanlış gitti

</details>

<a id="panel-template-4"></a>
<details>
<summary>clients.html</summary>

[web/html/clients.html](web/html/clients.html)

İptal · Yorum · Kopyalandı · Kopyala · Sil · Bitti · Devre Dışı · Düzenle · Etkin · Son çevrimiçi · Yükleniyor... · Müşteriler · Çevrimdışı · Çevrimiçi · Süresi veya kotası dolan istemciler · Sahibi bilinmiyor · Toplu Ekle · Sahibi değiştir · Varsayılan · İlk Kullanımdan Sonra Başlat · Dondur · Dondurulmuş · Sahip / bayi · Hesap, yeni sahiplerin listesine taşınır. Önceki kullanım, önceki bayiye fatura edilir. · Hesap sahibini değiştir · Çözme · Hesap Bilgileri · Müşteri Ekle · Otomatik yenileme · Kalan yenilemeler · gün (ilk kullanımdan sonra) · Bu müşteri, kendisine hizmet veren tüm gelenlerden silinecek: · Müşteriyi Sil · Daha sık satırlar · E-posta · Bitiş · Gelenler · İndirme ve yükleme hızı (~10 saniye) · Gelen yok · Hesap kimlik bilgilerini, kotasını ve kullanım geçmişini korur, ancak onu sunan hiçbir gelen bağlantı yok: biri seçilene kadar bağlanamaz. · parola · Protokol sayısı · Toplam Trafik · Yenile · Temsilci izinleri ve bakiye kuralları geçerlidir. GB başına gün paketlerinde yenileme tam paketi satın alır. · Paket süresi (gün) · Yükleme ve indirmeyi sıfırlar, süreyi şimdi yeniden başlatır ve istemciyi etkinleştirir. Kota, bağlantılar, erişim ve toplam geçmiş korunur. · İlk süre kaydedilmemiş. Sonraki yenilemelerde kullanılacak gün sayısını bir kez girin. · Daha geniş satırlar · E-posta, yorum veya gelen ile ara · seçili · Paylaşım bağlantısı · bağlantı · paylaşılan · Bu değer, kaynak gelen bağlantısı kaydedilmemiş kullanımı içerir. Bu ortak bölüm hesap toplamına zaten dahildir. · Sırala · Kalan günler (en az önce) · Ad · En yeni müşteri · En eski müşteri · Kalan trafik yüzdesi (en düşük önce) · gün · Süresi doldu · Asla · VPN kullanıcı adı · kullanıcı · Aralık · Toplu İşlemler · Temizle · Bitmiş Müşterileri Sil · Paneldeki tüm istemciler · Yalnızca benim istemcilerim · Seçilen kapsamdaki süresi dolmuş istemciler silinsin mi? · PDF'yi Dışa Aktar · TXT'yi Dışa Aktar · Bilgi · Tüm Müşteri Trafiklerini Sıfırla · Trafiği Sıfırla · Trafiği sıfırlamak istediğinizden emin misiniz? · Abonelik · Şifre · Sıfırla · Sınırsız

</details>

<a id="panel-template-5"></a>
<details>
<summary>common/client_audit.html</summary>

[web/html/common/client_audit.html](web/html/common/client_audit.html)

Yorum · Devre Dışı · Etkin · Gelenler · İstemci sahibi · Kimlik bilgileri · Gruplar · İlk geçerlilik süresi · İlk kota · Sınırlar · Kalan kota · Yenileme süresi · Otomatik yenilemeler · Mevcut kullanım sıfırlandı · İlk Kullanımdan Sonra Başlat · Dondurulmuş · E-posta · Toplam Trafik · Sıfırla · Durum · İndirilen · Son Kullanma · Süresiz · Toplam Kota · Yüklenen · Sınırsız · Kullanım

</details>

<a id="panel-template-6"></a>
<details>
<summary>common/device_lock.html</summary>

[web/html/common/device_lock.html](web/html/common/device_lock.html)

Çıkış Yap · Mevcut Şifre · PIN'inizi mi unuttunuz? · Panel kilitli · Cihaz PIN'ini sıfırla · Kilidi aç · Kod

</details>

<a id="panel-template-7"></a>
<details>
<summary>common/page.html</summary>

[web/html/common/page.html](web/html/common/page.html)

Kapat · Abonelik uygulaması indirmeleri · Dengeleyici durumu · İstemci değişiklik geçmişi · İstemci etkinliği · Süresi veya kotası dolan istemciler · Oturum açma ve kapatma geçmişi · 1 GB altında kalan istemciler · 1 gün içinde süresi dolacak istemciler · Onay bekleyen ödemeler · Otomatik yenilemeler · Etkinlik · Geri dönüşüm kutusu · Paneli kilitle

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

Yöneticiler · Müşteriler · Kenar çubuğunu daralt · Çekirdek Ayarları · Genel Bakış · Kenar çubuğunu genişlet · Gelenler · Çıkış Yap · Ana gezinme · Bayiler · Panel Ayarları · Xray Yapılandırmaları · Hesap güvenliği · Gruplar · Düğümler ve konumlar · Telgraf Botu

</details>

<a id="panel-template-10"></a>
<details>
<summary>component/aSubBlock.html</summary>

[web/html/component/aSubBlock.html](web/html/component/aSubBlock.html)

Abonelik

</details>

<a id="panel-template-11"></a>
<details>
<summary>component/aTableSortable.html</summary>

[web/html/component/aTableSortable.html](web/html/component/aTableSortable.html)

Onayla · Veri yok. · Sıfırla

</details>

<a id="panel-template-12"></a>
<details>
<summary>component/aThemeSwitch.html</summary>

[web/html/component/aThemeSwitch.html](web/html/component/aThemeSwitch.html)

Koyu · Tema · Ultra Koyu

</details>

<a id="panel-template-13"></a>
<details>
<summary>component/bulkOpsModal.html</summary>

[web/html/component/bulkOpsModal.html](web/html/component/bulkOpsModal.html)

Kapat · Tümünü seç · Gruplara ekle · Hedef grup · Grup değişiklikleri tüm üyelerine uygulanır. Yeni gelen bağlantıları kullanmadan önce bir gruba ekleyin. · Grup üyelerini taşı · Kaynak gruptaki tüm kullanıcılar hedef gruba taşınır ve diğer grup üyelikleri korunur. · Gruplardan çıkar · Kaynak grup · Gruplar · Tutar · Uygula · Toplu İşlemler · Seçilen hesaplar · gün · ETA · Bir hesap aynı anda yalnızca bir l2tp, pptp veya ikev2 gelen bağlantısında olabilir. Bunların her biri, gelenleri adlandırmayan paylaşılan bir arka plan programı aracılığıyla kimlik doğrulaması yapar, böylece ikinci bir tane sessizce asla kullanılmaz. · Gün ekle · Trafik ekle · Sil · Devre dışı bırak · Etkinleştir · Dondur · Günleri çıkar · Trafiği çıkar · Çözme · Çalıştırma · Devre dışı bırakılan hesapları atla · İlk kullanımdan sonra başlatma hesaplarını atla · Sınırsız hesapları atla

</details>

<a id="panel-template-14"></a>
<details>
<summary>component/clientActionIcons.html</summary>

[web/html/component/clientActionIcons.html](web/html/component/clientActionIcons.html)

İptal · Sil · Daha Fazla Bilgi · Bu gelenden kaldır · Hesap, kendisine hizmet veren diğer tüm gelenlerde çalışmayı sürdürür. · PDF'yi Dışa Aktar · TXT'yi Dışa Aktar · AmneziaWG Yapılandırması · GRE Kurulumu · SSH Yapılandırması · WireGuard Yapılandırması · QR Kod

</details>

<a id="panel-template-15"></a>
<details>
<summary>component/clientActions.html</summary>

[web/html/component/clientActions.html](web/html/component/clientActions.html)

İptal · Onayla · Sil · Çevrimdışı · Çevrimiçi · Dondur · Çözme · Çevrimiçi, bu hesabın Xray gelen bağlantılarından birinde. Xray hangisi olduğunu bildirmez. · Etkileniyor · %INBOUNDS% gelen(ler) ve %CLIENTS% hesap(lar) kalıcı olarak silinsin mi? Gelen bir mesajın silinmesi, onun tüm hesaplarını kaldırır. Bu geri alınamaz. · Bulk update applied / skipped · En az bir gelen seçin. · Toplu İşlemler · Atlandı · Tüm bitmiş müşterileri silmek istediğinizden emin misiniz? · Bitmiş Müşterileri Sil · Müşteriyi Sil · Müşteriyi silmek istediğinizden emin misiniz? · Hiçbir hesap seçilmedi · %COUNT% gelende servis edildi · Bir hesap aynı anda yalnızca bir l2tp, pptp veya ikev2 gelen bağlantısında olabilir. Bunların her biri, gelenleri adlandırmayan paylaşılan bir arka plan programı aracılığıyla kimlik doğrulaması yapar, böylece ikinci bir tane sessizce asla kullanılmaz. · Tüm müşterilerin trafiğini sıfırlamak istediğinizden emin misiniz? · Tüm Müşteri Trafiklerini Sıfırla · Bu gelenin müşterilerinin trafiğini sıfırlamak istediğinizden emin misiniz? · Müşteri Trafiklerini Sıfırla · Trafiği Sıfırla · Trafiği sıfırlamak istediğinizden emin misiniz? · Dışa aktarma başarısız oldu · Kullanılabilir · Islenecek hesaplar · Toplu islem icin yeterli trafik yok. Eksigin · QR Kod · Sıfırla

</details>

<a id="panel-template-16"></a>
<details>
<summary>component/trusted_devices.html</summary>

[web/html/component/trusted_devices.html](web/html/component/trusted_devices.html)

Yapılandırma kaydedildi · Mevcut Şifre · Kaydet · Yönetici · Otomatik kilidi kapatmaya izin ver · Süreyi mevcut cihazlara uygula · Hareketsizlikte otomatik kilitle · Cihaz PIN'ini değiştir · PIN'i doğrula · Bu cihaz · Kalan gün · Güvenilir cihazları etkinleştir · Bu cihaza güven · Bu cihaz artık güvenilir ve PIN'i ayarlandı. · Süresi doldu · Güvenin sona ermesi · İlk oturum açma · Son etkinlik · En uzun boşta kalma süresi (sn) · En kısa boşta kalma süresi (sn) · Dakika · Otomatik kilidi kapat · Geçerli PIN · Panel sahibi · Bayi · Cihaz PIN'ini sıfırla · Cihazın güvenini kaldır · Bu hesabın tüm cihazlarının güvenini kaldır · Güven kaldırıldı · Hesap adı veya kimliğiyle ara · Saniye · Güvenilir cihazlar · Güven süresi (gün) · Güvenilir · Güven başlangıcı · Kod

</details>

<a id="panel-template-17"></a>
<details>
<summary>core.html</summary>

[web/html/core.html](web/html/core.html)

İptal · Kapat · Onayla · İndir · Yükleniyor... · Çekirdek Ayarları · yok · Çekirdek Ekle · Bu ana bilgisayarda zaten yüklü. · Bu çekirdekler henüz bu ana bilgisayara yüklenmedi: · Daha fazla çekirdek mevcut · Arka uç · VPN-UI içine gömülü · Tümünü kontrol edin · Bu dosya üretilir. Hatalı bir düzenleme çekirdeği durdurur ve üzerindeki bütün istemciler bağlantısız kalır. · Dosya · Çekirdek bu yapılandırmayla tekrar açılmadı. · Panel bu dosyayı gelen bağlantı ayarlarından üretir. Bir düzenlemeyi kaydetmek dosyayı dondurur: daha sonra eklediğiniz gelen bağlantılar ve istemciler bu dosyada görünmez, istemci listesini bu dosyadan okuyan çekirdeklerde ise bağlanamazlar. Bu durum siz varsayılana döndürene kadar sürer. Panel yapabildiği kadarını denetler ve çekirdek açılmazsa eski metni geri koyar, ancak açılıp sonra yanlış davranan bir yapılandırmayı fark edemez. · Bu çekirdeğin yapılandırma dosyası yok. Durumu çekirdek netlink üzerinde tutulur ya da panelin kendi içinde çalışır. · Bu çekirdeğin henüz gelen bağlantısı yok. Önce onun için bir gelen bağlantı ekleyin, ardından yapılandırmasını düzenlemek için geri dönün. · Geçersiz kılındı · Varsayılana döndür · Kaydet ve uygula · Bu geçersiz kılma kaydedilsin, dosya yeniden yazılsın ve çekirdek şimdi yeniden başlatılsın mı? · Gelişmiş yapılandırma düzenleyici · kurulum konsolu · DKMS kullanılarak oluşturulmuş, gizlenmiş WireGuard · İsteğe bağlı IPsec ile yönlendirici tüneller · Yerel istemciler için IKEv2/IPsec · Yerel istemciler için L2TP/IPsec telefonla bağlanma · Telegram MTProto proxy'si · AnyConnect uyumlu TLS VPN · .ovpn profilleriyle TCP/UDP üzerinden OpenVPN · Eski istemciler için eski PPTP · Yerleşik kimlik doğrulama hizmeti · Panele yerleşik SSH ağ geçidi · SSTP, HTTPS üzerinden · Çekirdek WireGuard · Xray trafik yönlendirme motoru · devre dışı · Yapılandırmayı düzenle · etkin · Hala %d gelen(ler)i tarafından kullanılıyor. Önce onları silin. · Adım günlüğünü gizle · Gelenler · Kurulumu Başlat · Yüklü · IP iletme · iproute2 · Çekirdek modülleri · İşletim sistemi çekirdeği · Günlükler · nftables · Henüz günlük yok. · Bu ana bilgisayara daha fazla çekirdek yükleyin. Zaten kurulu olan her şey dokunulmadan çalışmaya devam eder. · Çekirdek ekle · Burada gösterilecek bir şey yok. · Yükle seçildi · Bu sunucunun çalıştırması gereken VPN çekirdeklerini seçin. Yalnızca seçtiğiniz şey yüklenir ve daha sonra istediğiniz zaman çekirdek ekleyebilir veya kaldırabilirsiniz. Xray, RADIUS ve SSH panele yerleştirilmiştir ve her zaman kullanılabilir durumdadır. · Yüklenecek çekirdekleri seçin · Kaldırma seçili · Çekirdekleri bu ana bilgisayardan kaldırın. Sakladığınız bir çekirdekle paylaşılan gereksinimler (örneğin IPsec, L2TP ve IKEv2 tarafından paylaşılır) yerinde kalır. Gelenleri olan bir çekirdek, silinene kadar kaldırılamaz. · Çekirdekleri kaldır · mevcut · Gerekli çekirdek modüllerini yükleyin ve IP iletmeyi etkinleştirin. Tekrar tekrar çalıştırmak güvenlidir. · Kurulumu yeniden çalıştırın · Sunucu şimdi yeniden başlatılsın mı? Yeniden başlatılırken her bağlantı yaklaşık bir dakika boyunca kesilecektir. · Detaylar · Xray, OpenVPN, OpenConnect, SSTP ve RADIUS etkilenmez ve çalışmaya devam eder. L2TP ve PPTP, siz yeniden başlatana kadar çevrimdışı kalır. · Daha sonra · Yeniden başlatmanın ardından yükleniyor · Şimdi yeniden başlat · Kurulu paket · Kurulumu tamamlamak için yeniden başlatma gerekiyor · Bu çekirdek, L2TP ve PPTP'nin ihtiyaç duyduğu PPP/L2TP modüllerini göndermez. Kurulum bunu yapan bir çekirdek yükledi ve bunu önyükleme varsayılanı olarak ayarladı. Linux yalnızca yepyeni modülleri yeni bir önyüklemeden yükler, bu nedenle işlemi tamamlamak için bir yeniden başlatma gerekir. · Sunucu yeniden başlatılıyor · Panele yaklaşık bir dakika süreyle ulaşılamayacak, ardından otomatik olarak geri gelecektir. Bu sayfa kendi kendine yeniden bağlanacaktır. · Yenile · Yeniden Başlat · Kurulumu Çalıştır · Kurulum tamamlandı · Kurulum hatalarla tamamlandı; başarısız adımları gözden geçirin · VPN çekirdeklerinin çalıştırılabilmesi için ana bilgisayarın tek seferlik bir kuruluma ihtiyacı vardır. Herhangi bir Linux dağıtımında çalıştırmak güvenlidir ve istenildiği zaman tekrarlanabilir. · VPN arka ucu henüz kurulmadı · VPN arka ucu kuruluyor… · Ana bilgisayar gereksinimlerini şununla paylaşır: · Adım günlüğünü göster · Hata · Boşta (gelen yok) · Yüklü değil · Çalışıyor · Durduruldu · Paketlenmiş servis programlarını ayıklayın · IP iletmeyi etkinleştir · IPsec'yi (charon) kurun · Çekirdek modüllerini yükle · Durdur · Her arka uç çekirdeğinin durumu ve kontrolü · Sistem / Sağlama · Çekirdek ayarları · Tümünün işaretini kaldırın · konsolu kaldır · Çekirdeği Kaldır · Çekirdekler kaldırıldı · gelen(ler)e kaldırdığınız çekirdekler tarafından hizmet veriliyor. Onlarla ne yapacağınızı seçin: · Gelenleri de sil · Gelenler ve istemcileri çekirdekle birlikte kaldırılır. · Gelenleri koruyun · Listede kalıyorlar ancak çekirdek yeniden yüklenene kadar çalışmayı bırakıyorlar. · Bu çekirdeklerde hâlâ gelen bağlantılar var · Tutuldu, çünkü sahip olduğunuz çekirdeğin hâlâ buna ihtiyacı var · Çekirdekler kaldırılıyor... · Sürüm · Kilitli · Canlı Günlük · Bu panel, ikili dosyaya paketlenmiş, sabitlenmiş, yamalı bir Xray çekirdeği gönderir. Çekirdek sürümün değiştirilmesine veya güncellenmesine izin verilmez. · Tüm Çekirdekleri Yeniden Başlat

</details>

<a id="panel-template-18"></a>
<details>
<summary>form/client.html</summary>

[web/html/form/client.html](web/html/form/client.html)

Yorum · Sunucu · İlk Kullanımdan Sonra Başlat · Süre · Otomatik Yenile · Süresi dolduktan sonra otomatik yenileme. (0 = devre dışı)(birim: gün) · Gizli · Harici Proxy · IP Limiti · Sayının aşılması durumunda gelen devre dışı bırakılır. (0 = devre dışı) · IP Günlüğü · IP geçmiş günlüğü. (devre dışı bırakıldıktan sonra gelini etkinleştirmek için günlüğü temizleyin) · Günlüğü Temizle · E-posta · Lütfen benzersiz bir e-posta adresi sağlayın. · Etkin · Hiçbir zaman sona ermemesi için boş bırakın · = Sınırsız. (birim: GB) · Bağlantı noktası · Trafiği Sıfırla · Abonelik URL'inizi bulmak için 'Detaylar'a gidin. Ayrıca, aynı adı birden fazla müşteri için kullanabilirsiniz. · Lütfen Telegram Sohbet Kimliği sağlayın. (botta '/id' komutunu kullanın) veya (@userinfobot) · Toplam Akış · Kimlik Doğrulama Şifresi · boş = dinamik adres · IP Almak İçin Tıklayın · Bu hesabın dışa aktarılan bağlantılarında bir geçiş veya CDN adresi kullanın. Bu, sunucu dinleyicisini değil bağlantıları değiştirir. Sunucu adresini kullanmak için devre dışı bırakın. · etiket (isteğe bağlı), ör. şube ofisi · MTProto vekil sunucusu · Kullanıcı adının değiştirilmesi kimlik doğrulama bilgilerini değiştirir. · Telegram Sohbet Kimliği · Bu kullanıcı adını değiştirdikten sonra her cihazdaki yapılandırmayı güncelleyin. · Müşteri yönlendiricisinin genel IPv4 adresi. Paylaşılan tüneldeki dinamik adres için boş bırakın. · İsteğe bağlı NaiveProxy kimlik doğrulama kullanıcı adı. Hesap e-postasını kullanmak için boş bırakın. Kullanıcı adı bu gelen içinde benzersiz olmalıdır. · GB başına gün · Bu bayinin oluşturabileceği en küçük hesap. · Tarih Seçin · Süresi doldu · Abonelik · Şifre · Açıklama · Sıfırla · Güvenlik · Kullanım · Kullanıcı Adı

</details>

<a id="panel-template-19"></a>
<details>
<summary>form/inbound.html</summary>

[web/html/form/inbound.html](web/html/form/inbound.html)

Etkin · Dinleme IP · Kabul et · Erişim sınırları · Hesaplar · İstemcilere, bunun dinlediğinden farklı bir ana bilgisayar veya bağlantı noktasını tanıtın. · Devre Dışı · Harici Proxy · Burada bir hesabın kaç cihaz veya adres tutabileceği ve sınırda ne olacağı. · Baytların nasıl hareket ettiği, ayrıca soket seçenekleri ve onunla birlikte gelen son maske. · Kimlik · IKE bağlantı noktası (UDP), standart 500. Özel istemciler farklı bir bağlantı noktası kullanabilir; her gelen kendine ait olanı kullanabilir. · IP Limiti · IP Sınırlama Stratejisi · Dinliyor · Bu gelen bağlantıda hesap başına maksimum eşzamanlı istemci IP'si. 0 = sınır yok. Bir istemcinin kendi IP Sınırı bu varsayılanı geçersiz kılar. Bir NAT'ın arkasındaki cihazlar bir IP'yi paylaşır ve bir olarak sayılır; dolayısıyla bu, cihazları değil adresleri sınırlar. · Çoğu istemci 1701 numaralı bağlantı noktasını kullanır · Çoğu istemci 1723 numaralı bağlantı noktasını kullanıyor · Taşındı · NAT-T Bağlantı Noktası · NAT Geçiş bağlantı noktası (UDP), standart 4500. İstemci ile sunucu arasında bir NAT algılandığında kullanılır. · Ağ · Yeni gelen · Henüz oluşturulmadı. Yazdığınız şey bu. · Bağlantı noktası · Protokol · Özel seçenekler · Kota ve faturalandırma · Reddet · Güvenlik · Ayrı Bağlantı Noktaları · Ayarlar · Koklama · SSTP, TLS üzerinden PPP'ye tünel açar; istemci bu TCP bağlantı noktasına TLS üzerinden bağlanır. Çoğu istemci 443 numaralı bağlantı noktasını (HTTPS bağlantı noktası) kullanır. · Gelen satırda saklanır ve her protokolde aynıdır. · TCP ve UDP farklı aktarımlardır, dolayısıyla her ikisi de aynı bağlantı noktası numarasını bağlayabilir. Kapalı (varsayılan): bir bağlantı noktasını paylaşırlar. Açık: TCP'ye kendi bağlantı noktasını verin. · Bu gelen adresler ve çözümleyiciler istemcilere aktarılır. · Bu protokolün kimlik doğrulamasını yaptığı sertifika ve sırlar. · TLS, REALITY ve bu gelenin sunduğu sertifika. · Taşıma · Bu AmneziaWG arayüzünün dinlediği UDP bağlantı noktası. 51821 kuraldır, ancak her awg girişinin kendi arayüzü vardır ve KENDİ bağlantı noktasına ihtiyacı vardır, bu nedenle ek gelenlerin farklı olması gerekir. · Bu WireGuard arayüzünün dinlediği UDP bağlantı noktası. 51820 kuraldır, ancak her wg-c girişinin kendi arayüzü vardır ve KENDİ bağlantı noktasına ihtiyacı vardır, bu nedenle ek gelenlerin farklı olması gerekir. · Çekirdeğin onu yönlendirmek için bağlantıdan okuduğu şey. · Bu gelenin adı ve nerede dinlediği. · Bir hesap zaten IP Sınırına ulaştığında ve yeni bir istemci IP'si bağlandığında: yenisini reddedin veya kabul edin ve o hesabın en eski IP'sinin (tüm bağlantıları) bağlantısını kesin. Bu gelendeki her hesap için geçerlidir. · Süre · Son Sıfırlama · Hiçbir zaman sona ermemesi için boş bırakın · = Sınırsız. (birim: GB) · Tüm IP'leri dinlemek için boş bırakın · Günlük · Saatlik · Aylık · Asla · Haftalık · Belirtilen aralıklarla trafik sayacını otomatik olarak sıfırla · Trafik Sıfırlama · Şundan Sonra Uygula · Bu gelen bağlantıdaki her hesabı sabit bir hızla sınırla. Sınır hesap başınadır: her müşteri bu hızda kendi payını alır, ortak bir havuz değildir. · İndirme · Hesap başına indirme hızı, KB/s cinsinden. 0 = sınırsız. · = Baştan itibaren sınırla. (birim: GB) · İndirme ve yükleme hızlarını ayrı ayrı belirle. Kapalıyken tek bir hız her yönü kendi başına sınırlar (birleşik toplam değildir). · Yönleri Ayır · Hız Sınırı · Yükleme · Hesap başına yükleme hızı, KB/s cinsinden. 0 = sınırsız. · Hız · Hesap başına hız, KB/s cinsinden. İndirme ve yüklemeyi ayrı ayrı, her birini bu hızda sınırlar. 0 = sınırsız. · Toplam Akış · Bir müşteri eşiği aştıktan sonra trafiği daha yüksek oranda say. Eşiğin altındaki trafik normal sayılır. · = Tüm trafiğe uygula. (birim: GB) · Trafik Çarpanı · Çarpan · Eşiği aşan trafiğin müşterinin kotasından kaç katı düşüleceği. Örneğin 2, 10 MB kullanımı 20 MB olarak sayar. · TCP Bağlantı Noktası · UDP Bağlantı Noktası · Bu sunucu · Sunucu / konum · Tarih Seçin · Açıklama

</details>

<a id="panel-template-20"></a>
<details>
<summary>form/inbound_legacy.html</summary>

[web/html/form/inbound_legacy.html](web/html/form/inbound_legacy.html)

Etkin · Dinleme IP · Kabul et · Devre Dışı · IKE bağlantı noktası (UDP), standart 500. Özel istemciler farklı bir bağlantı noktası kullanabilir; her gelen kendine ait olanı kullanabilir. · IP Limiti · IP Sınırlama Stratejisi · Bu gelen bağlantıda hesap başına maksimum eşzamanlı istemci IP'si. 0 = sınır yok. Bir istemcinin kendi IP Sınırı bu varsayılanı geçersiz kılar. Bir NAT'ın arkasındaki cihazlar bir IP'yi paylaşır ve bir olarak sayılır; dolayısıyla bu, cihazları değil adresleri sınırlar. · Çoğu istemci 1701 numaralı bağlantı noktasını kullanır · Çoğu istemci 1723 numaralı bağlantı noktasını kullanıyor · NAT-T Bağlantı Noktası · NAT Geçiş bağlantı noktası (UDP), standart 4500. İstemci ile sunucu arasında bir NAT algılandığında kullanılır. · Bağlantı noktası · Reddet · Ayrı Bağlantı Noktaları · SSTP, TLS üzerinden PPP'ye tünel açar; istemci bu TCP bağlantı noktasına TLS üzerinden bağlanır. Çoğu istemci 443 numaralı bağlantı noktasını (HTTPS bağlantı noktası) kullanır. · TCP ve UDP farklı aktarımlardır, dolayısıyla her ikisi de aynı bağlantı noktası numarasını bağlayabilir. Kapalı (varsayılan): bir bağlantı noktasını paylaşırlar. Açık: TCP'ye kendi bağlantı noktasını verin. · Bu AmneziaWG arayüzünün dinlediği UDP bağlantı noktası. 51821 kuraldır, ancak her awg girişinin kendi arayüzü vardır ve KENDİ bağlantı noktasına ihtiyacı vardır, bu nedenle ek gelenlerin farklı olması gerekir. · Bu WireGuard arayüzünün dinlediği UDP bağlantı noktası. 51820 kuraldır, ancak her wg-c girişinin kendi arayüzü vardır ve KENDİ bağlantı noktasına ihtiyacı vardır, bu nedenle ek gelenlerin farklı olması gerekir. · Bir hesap zaten IP Sınırına ulaştığında ve yeni bir istemci IP'si bağlandığında: yenisini reddedin veya kabul edin ve o hesabın en eski IP'sinin (tüm bağlantıları) bağlantısını kesin. Bu gelendeki her hesap için geçerlidir. · Süre · Son Sıfırlama · Hiçbir zaman sona ermemesi için boş bırakın · = Sınırsız. (birim: GB) · Tüm IP'leri dinlemek için boş bırakın · Günlük · Saatlik · Aylık · Asla · Haftalık · Belirtilen aralıklarla trafik sayacını otomatik olarak sıfırla · Trafik Sıfırlama · Şundan Sonra Uygula · Bu gelen bağlantıdaki her hesabı sabit bir hızla sınırla. Sınır hesap başınadır: her müşteri bu hızda kendi payını alır, ortak bir havuz değildir. · İndirme · Hesap başına indirme hızı, KB/s cinsinden. 0 = sınırsız. · = Baştan itibaren sınırla. (birim: GB) · İndirme ve yükleme hızlarını ayrı ayrı belirle. Kapalıyken tek bir hız her yönü kendi başına sınırlar (birleşik toplam değildir). · Yönleri Ayır · Hız Sınırı · Yükleme · Hesap başına yükleme hızı, KB/s cinsinden. 0 = sınırsız. · Hız · Hesap başına hız, KB/s cinsinden. İndirme ve yüklemeyi ayrı ayrı, her birini bu hızda sınırlar. 0 = sınırsız. · Toplam Akış · Bir müşteri eşiği aştıktan sonra trafiği daha yüksek oranda say. Eşiğin altındaki trafik normal sayılır. · = Tüm trafiğe uygula. (birim: GB) · Trafik Çarpanı · Çarpan · Eşiği aşan trafiğin müşterinin kotasından kaç katı düşüleceği. Örneğin 2, 10 MB kullanımı 20 MB olarak sayar. · TCP Bağlantı Noktası · UDP Bağlantı Noktası · Bu sunucu · Sunucu / konum · Tarih Seçin · Protokol · Açıklama

</details>

<a id="panel-template-21"></a>
<details>
<summary>form/outbound.html</summary>

[web/html/form/outbound.html](web/html/form/outbound.html)

Kandırma · Müşteriler · Şifreleme · Sunucu · Hiçbiri · E-posta · UUID · Sürüm · Akış · Kalp atışı · Arayüz Adı · Rastgele · TCP canlı tutma boşta kalma (saniye) · TCP canlı tutma aralığı (saniye) · TCP onaylanmamış veri zaman aşımı (milisaniye) · Tür · Adres · Aralık · Müşteri · Ağ · Bağlantı noktası · Genel Anahtar · gRPC Başlığı Yok · Azami Eşzamanlılık · Azami Bağlantı · Eylem · Adres Bağlantı Noktası Stratejisi · TUIC boş olmayan bir ALPN gerektirir. h3'ü kullanın. · Uygula · Dizi · Kimlik Doğrulama Şifresi · Yetki · BBR (Otomatik) · ikili veri · Brutal indirme hızı · Brutal yükleme hızı · Virgülle ayrılmış alan kuralları, ör. etki alanı:example.com, tam:example.com · Eşzamanlılık · Tıkanıklık · Özel Tablo · Özel Tablolar · CWND Çarpanı · Hata ayıklama · Gecikme · Gecikme (ms) · Çevirici Proxy'si · MTU Dis Yolunu Devre Dışı Bırak · Aşağı bağlantı (MB/s) · İndirme Hızı · ECH Yapılandırma Listesi · SHA256 parmak izlerini girin (base64) · Brutal zorunlu · Parça · Başlık Özel · Başlık DNS · Başlık DTLS 1.2 · Başlık SRTP · Başlık uTP · Başlık WeChat Videosu · Başlık WireGuard · Kalp Atışı Dönemi · Atlama Aralığı (lar) · Atlama Limanları · Saniye cinsinden boşta kalan oturum zaman aşımı. 30 için boş bırakın. Değer 5'i geçmelidir; oturum kitaplığı daha küçük değerleri 30 ile değiştirir. · Yeniden kullanıma hazır tutulacak minimum boş oturum sayısı. Her biri hafızayı ve bağlantıyı tüketir. Varsayılan için boş bırakın. · Boş oturumları saniye cinsinden kontrol etme aralığı. 30 için boş bırakın. Değer 5'i geçmelidir. Bu istemci ayarının sunucuyla eşleşmesi gerekmez. · Boşta Kalma Kontrolü · Boşta Kalma Zaman Aşımı · Bağlantı Penceresini Başlat · Bağlantı Alımını Başlat · Akış Alımını Başlat · Akışı Başlat Penceresi · IP'ler Engellendi · Hayatta Kal · Hayatta Kalma Dönemi · Hayatta Kalma Dönem(ler)i · Saniye cinsinden canlı tutma aralığı. Temel varsayılan değer olan 10 için boş bırakın. · Uzunluk · Maksimum Bağlantı Penceresi · Maksimum Bağlantı Alma · Maksimum Her Gönderi Baytı · Maksimum Boşta Kalma Zaman Aşımı (s) · Maksimum Gelen Akışlar · Maksimum İstek Süreleri · Maksimum Yeniden Kullanılabilir Saniye · Maksimum Yeniden Kullanım Süresi · Maksimum Gönderim Aralığı · Maksimum Bölünme · Maksimum Akış Alma · Maksimum Akış Penceresi · Minimum Boşta · Minimum Yükleme Aralığı (Bayan) · mKCP Orijinal · mldsa65 Doğrula · Mod · Çoklu Mod · ALPN sunucuyla eşleşmelidir. Sunucu aksi şekilde yapılandırılmadığı sürece h3'ü kullanın. Uyumsuzluk TLS el sıkışma hatasına neden olur. · Yerel mod, UDP için QUIC datagramlarını kullanır. Hızlı mod, UDP'yi güvenilir QUIC akışları üzerinden taşır; paket kaybı daha sonraki paketleri geciktirebilir. · Çekirdek Ayarı Yok · Yeniden Kullanım Yok · Gürültü · Gürültüler · Şifre gizleme · İsteğe bağlı ayrı NaiveProxy kullanıcı adı. Hesap e-postasını HTTP Temel kullanıcı adı olarak kullanmak için boş bırakın. · Boş bir oturumu yeniden kullanmak yerine her bağlantı için yeni bir oturum açın. Bu, bir el sıkışma ekler ve bir sunucu veya ağ cihazının oturumun yeniden kullanımını yanlış bir şekilde işlemesine yardımcı olabilir. · Paket · Paketler · Maksimum Dolgu · Dolgu Min. · Akranlar · Nüfuz etmek · SSH sunucusu ana bilgisayar anahtarını SHA256 veya eski MD5 parmak iziyle sabitleyin. Daha sonra sabitlemek üzere günlüğe kaydedilen ilk gözlemlenen anahtara güvenmek için boş bırakın. Eşleşmeyen sabitlenmiş bir anahtar bağlantıyı reddeder. · sabitlenmiş Eş Sertifikası Sha256 · QUIC tıkanıklık kontrol algoritması. Sunucunun bunu desteklemesi gerekir; seçilen algoritmalar yöne göre farklılık gösterebilir. · QUIC Parametreleri · Rand Aralığı · Yönlendir · Ayrılmış · Çözücüler · Yanıt Türü · Rota İşareti · Kurallar · Bir gidiş-dönüş yolculuğundan tasarruf etmek için ilk isteği TLS anlaşmasıyla gönderin. Bu ilk istek tekrar oynatılabilir. Yalnızca sunucu desteklediğinde etkinleştirin. · Sunucu Adı Gösterimi · Sunucular · Kısa ID · Tek tür (ör. 28) veya liste/range (ör. 1,3,23-24) · Dize · TCP Maskeler · Trafik muhasebesi için kullanılan sunucudaki hesap e-postası. Aynı zamanda varsayılan HTTP Temel kullanıcı adıdır. · UDP Atlama · UDP Atlama Aralığı Maks. (s) · UDP Atlama Aralığı Min (s) · UDP Atlama Bağlantı Noktası · UDP Maskeler · UDP, TCP üzerinden · UDP Röle · Yukarı Bağlantı (MB/s) · Yükleme Hızı · 0 (BBR modu), örneğin 100 mbps · 0 = varsayılan · Ada Göre Eş Sertifikasını doğrulayın · Vision Ön Bağlantı · Vision Tohum · İstemci HTTP aktarımı: TCP, TLS üzerinden HTTP/2 kullanır; UDP, QUIC üzerinden HTTP/3 kullanır ve UDP'nin çalışmasını gerektirir. Sunucu seçilen aktarımları desteklemelidir. Bu aynı zamanda aktarım ve ALPN ayarlarını da günceller. · İşçiler · X-Doldurma Baytları · XHTTP Nesnesi · xudp Eşzamanlılığı · saklanan olanı sakla · Mux · Hizmet adı · Strateji · Alan Adı · Çevirici proxy'si ayarlanırken yoksayılır: Çevirici proxy'si önceliklidir ve arabirim hiçbir zaman bağlanmaz. · Bağlantı · Üzerinden Gönder · SSH Sunucu Adresi · Kimlik Doğrulama · Özel Anahtar · Ana Bilgisayar Anahtar Pimi · Anahtar Parolası · Şifre · SSH Bağlantı Noktası · Durum · Kullanıcı Adı · Etiket · Benzersiz Etiket · Saklanan sırrı kaldır · Dosyadan İçe Aktar · Bir dosya seçin · Tünel türünün değiştirilmesi bu tünelin yerini alır. Saklanan alanlar önceki protokole ait olduğundan, anahtarlar ve parolalar da dahil olmak üzere her alanın yeniden girilmesi gerekir. · Çekirdek Ayarlarını Aç · Bu giden bağlantı zaten tünelin cihazına sabitlenmiş olduğundan, belirli bir kaynak adresine ihtiyacınız olmadığı sürece bunu boş bırakın. O halde bu, tünelin kendisinde bulunan bir adres olmalıdır; Ana bilgisayar adı da dahil olmak üzere diğer her şey göz ardı edilir ve tünel olduğu gibi kullanılır. · Tünel Durumu · Virgülle ayrılmış öğeler · İzin Verilen IP'ler · Alan Adı Stratejisi · Uç Nokta · Ön Paylaşılan Anahtar · Gizli Anahtar · Yol · Protokol · Sıfırla · Güvenlik · İletim

</details>

<a id="panel-template-22"></a>
<details>
<summary>form/protocol/anytls.html</summary>

[web/html/form/protocol/anytls.html](web/html/form/protocol/anytls.html)

Müşteri Sayısı · Bir oturumun ilk birkaç kaydının TLS kayıt boyutları için kamuflaj; bu, sansürün herhangi bir şeyin şifresini çözmeden ölçebileceği kısımdır. Her satır bir kuraldır: "stop=N", N'inci kayıttan sonra doldurmayı sonlandırır ve "N=min-max", N'nin doldurulacağı boyut aralığını verir (virgül bir kaydı birkaç parçaya böler). Sunucunun şeması yetkili olandır, dolayısıyla farklı bir şemayla bağlanan istemciye el sıkışma sırasında bu şema verilir. Bir nedeniniz yoksa boş bırakın: Yerleşik varsayılan, herkesin kullandığı şemadır ve benzersiz şemanın kendisi de bir parmak izidir. · Her satıra bir kural. Boş "doldurma yok" değildir: çoğu dağıtımın üzerinde kalması gereken yerleşik varsayılan şema anlamına gelir. · Dolgu Düzeni · Şifre · Müşteri · E-posta · AnyTLS, TLS şifrelemesini gerektirir. A düz metin dinleyicisi yalnızca güvenilir bir TLS sonlandırıcının arkasında uygundur. Doğrudan internete maruz bırakmak şifrelemeyi ve kamuflajı ortadan kaldırır. · Clash ve mihomo bu desteklenmeyen AnyTLS birleşimini dışa aktarmaz. Bu istemciler için TCP'yu TLS ile kullanın. Ham abonelikler uyumlu istemciler için kullanılabilir durumda kalır. · Bu gelen TLS yapmıyor

</details>

<a id="panel-template-23"></a>
<details>
<summary>form/protocol/awg.html</summary>

[web/html/form/protocol/awg.html](web/html/form/protocol/awg.html)

Sunucu · Kabul et · Bağlı istemcilerin birbirlerine erişmesine izin ver · Ayrıca diğer gelenlerin istemcilerine de ulaşın (her iki gelenin de bunu etkinleştirmesi gerekir) · Bu sunucunun adresi yerine oluşturulan istemci yapılandırmasına ve QR'ye yazılan Alternatif Uç Noktalar (bir geçiş/CDN ana bilgisayarı:bağlantı noktası). Müşteriler ilk işe yarayan numarayı ararlar. Panel ana bilgisayarını kullanmak için bırakın. · Kaydetme sırasında otomatik olarak atanır · Otomatik yönetilen bitişik blok. Müşteriler eklendikçe otomatik olarak büyür. · İstemciden İstemciye · Çapraz Gelen · DPI gizleme parametreleri. Bunlar, oluşturulan yapılandırmanın ve QR'nin otomatik olarak yerleştirdiği istemcide eşleşmelidir, dolayısıyla bunlara nadiren dokunmanız gerekir. Sihirli başlıklar (H1-H4) sunucu tarafından basılır. · Harici Proxy · IP Aralığı · Önceden Paylaşılan Anahtar · Reddet · Sunucu Genel Anahtarı · Kullanici Limiti · Kullanıcı Sınırı Stratejisi · Bir hesap zaten cihaz sınırına ulaştığında ve başka bir cihaz bağlandığında: yenisini reddedin veya kabul edin ve o hesabın en eski cihazının bağlantısını kesin. · Bağlantı noktası · İsteğe bağlı ekstra simetrik koruma. Sunucu, hesap başına önceden paylaşılmış bir anahtar oluşturur; manuel anahtar gerekmez. · Hesap başına cihaz yuvaları. Her yuvanın kendi anahtarları, konfigürasyonu ve tünel IP'si vardır. Her cihazda ayrı bir konfigürasyon kullanın; bir konfigürasyonun yeniden kullanılması tek bir yuvayı paylaşır. · AmneziaWG anlaşmasından önce gönderilen önemsiz paketlerin sayısı. · Önemsiz veriler ilk el sıkışma paketinin başına eklenmiştir. · El sıkışma yanıtının başına gereksiz veriler eklendi. · Çerez paketi için sunucu tarafından oluşturulan başlık. · İlk el sıkışma için sunucu tarafından oluşturulan başlık. · El sıkışma yanıtı için sunucu tarafından oluşturulan başlık. · Taşıma paketleri için sunucu tarafından oluşturulan başlık. · Bayt cinsinden maksimum önemsiz paket boyutu. · Bayt cinsinden minimum önemsiz paket boyutu. · Sunucu genel anahtarı, gelen kaydedildiğinde otomatik olarak oluşturulur. · Açıklama

</details>

<a id="panel-template-24"></a>
<details>
<summary>form/protocol/dokodemo.html</summary>

[web/html/form/protocol/dokodemo.html](web/html/form/protocol/dokodemo.html)

Hedef Port · Ağ · Bağlantı noktası · Port Atama · Hedef Adres · Yönlendirmeyi Takip Et

</details>

<a id="panel-template-25"></a>
<details>
<summary>form/protocol/gre.html</summary>

[web/html/form/protocol/gre.html](web/html/form/protocol/gre.html)

0 = çekirdek varsayılanı · Bağlı istemcilerin birbirlerine erişmesine izin ver · Şifrelenmeyen İzin Ver · Ayrıca, protokol 47'yi geçemeyen bir NAT arkasındaki eşler için UDP (FOU) içine sarılmış GRE'yi de kabul edin. YALNIZCA LINUX VE OPENWRT: MikroTik, Cisco ve Keenetic, FOU'yu uygulamaz; bu nedenle bu, IPsec anahtarıyla birlikte paketlenmek yerine ayrıdır. Bunu kullanmayan arkadaşlar etkilenmez. Eşin genel IP'sinin hesapta doldurulmasını gerektirir: UDP ile sarılmış trafik, sunucunun değişen bir adresi öğrenebileceği hiçbir şey taşımadığından, boş bırakılan bir eş (dinamik) her zaman düz GRE üzerinden sunulur. · Ayrıca diğer gelenlerin istemcilerine de ulaşın (her iki gelenin de bunu etkinleştirmesi gerekir) · Kaydetme sırasında otomatik olarak atanır · Otomatik yönetilen bitişik blok. Müşteriler eklendikçe otomatik olarak büyür. · İstemciden İstemciye · Çapraz Gelen · FOU Bağlantı Noktası · IP Aralığı · IPsec PSK · IPsec OLMADAN gelen tünelleri kabul etmeye devam edin. Şifreleme gerektirmek için bunu kapatın: Çıplak protokol-47 paketleri daha sonra bırakılır, böylece hala düz GRE için yapılandırılmış tüm yönlendiriciler çalışmayı durdurur. Mevcut müşterileri taşırken bu özelliği açık bırakın. · Çekirdeğin seçmesine izin vermek için 0'da bırakın, bu neredeyse her zaman doğrudur: doğru değer mod başına farklılık gösterir (düz GRE için 1476, FOU veya IPsec altında daha az) ve çekirdek hangisinin geçerli olduğunu zaten bilir. GRE, MTU ile anlaşmaz; bu nedenle, geçersiz kılarsanız yönlendiricide de ayarlayın. · Kapsüllenmiş paketlerin dış TTL'si. · eş yönlendiriciler · UDP kapsülleme · FOU dinleyicisinin bağlandığı UDP bağlantı noktası. Eşteki encap-dport ile eşleşmelidir. · Kullanici Limiti · Tüneli, panelin paylaşılan strongSwan arka plan programındaki IPsec'ye (ESP taşıma modu) sarın. Yönlendiricide bu bir IPsec eş artı tünel=hayır ile GRE protokolü için bir politikadır. · Hesap başına eş yönlendiricilere izin verilir. Her biri bir tünel adresi kullanır. Müşteri hesabında her eşin genel IP'sini yapılandırın. Sıfır, 16 yuvayı ayırır; maksimum 64. · Yönlendirici kimlik doğrulaması için önceden paylaşılan anahtar. Otomatik olarak bir anahtar oluşturulur; farklı bir anahtara ihtiyacınız varsa değiştirin. · FOU (UDP kapsülleme) · IPsec Ön Paylaşımlı Anahtar · IPsec

</details>

<a id="panel-template-26"></a>
<details>
<summary>form/protocol/http.html</summary>

[web/html/form/protocol/http.html](web/html/form/protocol/http.html)

Şeffaflığa İzin Ver · Şifre · Kullanıcı Adı

</details>

<a id="panel-template-27"></a>
<details>
<summary>form/protocol/hysteria.html</summary>

[web/html/form/protocol/hysteria.html](web/html/form/protocol/hysteria.html)

Müşteri Sayısı · Yetkilendirme · Müşteri · E-posta · Sürüm

</details>

<a id="panel-template-28"></a>
<details>
<summary>form/protocol/ikev2.html</summary>

[web/html/form/protocol/ikev2.html](web/html/form/protocol/ikev2.html)

Sunucu · Hiçbiri · Kabul et · Dışa aktarılan kimlik bilgileri ve hesap bilgilerinde panel ana bilgisayarı yerine alternatif bir sunucu adresinin (aktarma/bağlantı noktası yönlendirme ana bilgisayarı) reklamını yapın. Uç nokta başına bir giriş ekleyin. · Bağlı istemcilerin birbirlerine erişmesine izin ver · Ayrıca diğer gelenlerin istemcilerine de ulaşın (her iki gelenin de bunu etkinleştirmesi gerekir) · Kaydetme sırasında otomatik olarak atanır · Kimlik Doğrulama Modu · Otomatik olarak yönetilen bitişik blok (10.6.x). Müşteriler eklendikçe otomatik olarak büyür. · Sertifika Kaynağı · İstemciden İstemciye · İçerik · Çapraz Gelen · EAP-MSCHAPv2 (kullanıcı adı/şifre) · Harici Proxy · Oluştur · Kendinden İmzalı Sertifika Oluştur · İstemcilerin kimlik doğrulaması nasıl yapılır. EAP-MSCHAPv2 her hesabın kullanıcı adını/şifresini kullanır. PSK herkes için ortak bir sır kullanır. EAP-TLS, cihaz başına bir istemci sertifikası gerektirir. · IP Aralığı · Karşılıklı sertifika (EAP-TLS) · Yol · PSK (paylaşılan sır) · Reddet · TLS Sertifikası · Kullanici Limiti · Kullanıcı Sınırı Stratejisi · Bir hesap zaten cihaz sınırına ulaştığında ve başka bir cihaz bağlandığında: yenisini reddedin veya kabul edin ve o hesabın en eski cihazının bağlantısını kesin. · Bağlantı noktası · Sertifika · otomatik algılama sunucusu IP · Sertifika Yolu · Anahtar Yolu · Sunucu Adresi (SAN) · Sunucu Sertifikası · Sunucu Anahtarı · tüm istemciler için paylaşılan sır · Her biri kendi tünel IP'sine sahip, hesap başına maksimum eşzamanlı cihaz. Varsayılan 10, maksimum 64. Sıfır, hesap başına 16 IP adresi ayırır ve sınırsız olduğu anlamına gelmez. · Panelin TLS sertifika yollarını kullanın · Tüm cihazlar aynı önceden paylaşılmış anahtarı kullanır. Bu gelen kişinin yönlendirme, trafik kotası ve cihaz sınırlarına sahip bir hesabı var. Bu hesabı normal şekilde düzenleyin; cihazlar ayrı kullanıcı adı veya şifre girmez. · PSK her cihaz için bir paylaşılan anahtar kullanır · Süresi doldu · Kendinden imzalı · Önceden Paylaşılan Anahtar · Açıklama

</details>

<a id="panel-template-29"></a>
<details>
<summary>form/protocol/l2tp.html</summary>

[web/html/form/protocol/l2tp.html](web/html/form/protocol/l2tp.html)

Sunucu · Kabul et · Dışa aktarılan kimlik bilgileri ve hesap bilgilerinde panel ana bilgisayarı yerine alternatif bir sunucu adresinin (aktarma/bağlantı noktası yönlendirme ana bilgisayarı) reklamını yapın. Uç nokta başına bir giriş ekleyin. · İstemcilerin IPsec şifrelemesi olmadan bağlanmasına izin ver (1701 numaralı bağlantı noktasında ham L2TP) · Bağlı istemcilerin birbirlerine erişmesine izin ver · Raw'a izin ver (PSK yok) · Ayrıca diğer gelenlerin istemcilerine de ulaşın (her iki gelenin de bunu etkinleştirmesi gerekir) · İstemciden İstemciye · Çapraz Gelen · Harici Proxy · IP Aralığı · IPsec PSK · Reddet · Kullanici Limiti · Kullanıcı Sınırı Stratejisi · Bir hesap zaten cihaz sınırına ulaştığında ve başka bir cihaz bağlandığında: yenisini reddedin veya kabul edin ve o hesabın en eski cihazının bağlantısını kesin. · Bağlantı noktası · Otomatik olarak bir aralık atamak için boş bırakın. Mevcut aralık dolduğunda yeni bir aralık eklenir. · Her biri kendi tünel IP'sine sahip, hesap başına maksimum eşzamanlı cihaz. Varsayılan 10, maksimum 64. Sıfır, hesap başına 16 IP adresi ayırır ve sınırsız olduğu anlamına gelmez. · IPsec · Önceden Paylaşılan Anahtar · Açıklama

</details>

<a id="panel-template-30"></a>
<details>
<summary>form/protocol/mtproto.html</summary>

[web/html/form/protocol/mtproto.html](web/html/form/protocol/mtproto.html)

Sunucu · Bu sunucunun adresi yerine her hesabın tg:// bağlantılarına yazılan Alternatif Uç Noktalar (bir aktarma/CDN ana bilgisayarı:bağlantı noktası). Kendi Harici Proxy kümesine sahip bir hesap bunun yerine bunu kullanır. Panel ana bilgisayarını kullanmak için bırakın. · Harici Proxy · Bağlantı noktası · Bir reklam etiketi yalnizca trafik Telegram ara proxy roleleri uzerinden gecerse sayilir ve bu yol proxy surecinin kendi ozelligidir. Etiket tanimliyken bu gelen baglantidaki tum hesaplar dogrudan bu sunucudan cikis yapar ve giden yonlendirme kurallariniz hicbirine uygulanmaz. Telegram, ara proxy oturum anahtarini bu sunucunun giden IP ve port bilgisinden turetir; bu nedenle o trafigi Xray uzerinden gondermek portu degistirir ve el sikismayi bozar. Bu gelen baglantiyi Xray uzerinden yonlendirmek icin Reklam Etiketini temizleyin. · Reklam Etiketi bu gelen baglanti icin Xray yonlendirmesini kapatir · Klasik Mod · Ozgun gizlenmis tasima (gizli anahtarda on ek yok). Cok genis destege sahiptir ama DPI icin tanimasi en kolay olandir. Kapali olmasi, proxy sunucusunun duz gizli anahtari reddetmesi demektir. · Guvenli Mod (dd) · Rastgele dolgu modu (gizli anahtarda dd on eki). Paket uzunlugu desenlerini DPI karsisinda gizler. · FakeTLS Modu (ee) · FakeTLS (gizli anahtarda ee on eki): trafik, asagidaki alan adina yapilan siradan bir HTTPS oturumu gibi gorunur. Sansure en dayanikli moddur. · FakeTLS Alan Adi · FakeTLS baglantilarinin taklit ettigi alan adi; bu gelen baglantidaki her ee gizli anahtarinin icine kodlanir. Gercek, erisilebilir, inandirici ve kendisi engellenmemis bir HTTPS sitesi secin. Degistirmek, dagitilmis ee baglantilarini gecersiz kilar. · Kullanici Limiti · Hesap basina es zamanli istemci IP ust siniri; proxy sunucusunun kendisi uygular (fazla baglanti reddedilir). Varsayilan deger 10; 0 sinirsiz demek degildir, 16 ya izin verir. NAT arkasinda ayni IP yi paylasan cihazlar tek sayilir. · Açıklama

</details>

<a id="panel-template-31"></a>
<details>
<summary>form/protocol/naive.html</summary>

[web/html/form/protocol/naive.html](web/html/form/protocol/naive.html)

Müşteri Sayısı · 404 Bulunamadı · Bu sunucudaki, statik site olarak hizmet veren bir dizin. Bir index.html dosyasına ihtiyaç duyar veya kök yolu, hiçbir gerçek web sitesinin yapmadığı bir dizin listesi döndürür. Dizindeki her şey herkes tarafından okunabilir olduğundan, yayınlamayacağınız hiçbir şeye işaret etmeyin. · Dizin · Sabit Dize · Maskeli Balo · Ağ · Şifre · Yanıt Gövdesi · Her yol için birebir döndürüldü, yani sitenin tamamı tek sayfa oldu. Hızlı bir yer tutucu kadar iyi, kamuflaj kadar zayıf: her URL'yi aynı baytlarla yanıtlayan bir ana bilgisayarın fark edilmesi kolaydır. · Ters Proxy · Statik Dosyalar · TCP,UDP (her ikisi de) · Aktarılacak site. Bu sunucunun ana bilgisayar adı için makul olan, hızlı yüklenen ve kullanıcılarınızın bulunduğu yerde kendisi engellenmeyen bir sunucu seçin: sansürünkiler de dahil olmak üzere kimliği doğrulanmamış her istek, canlı olarak bu sunucudan alınır. İstekler bu sunucudan yapılır, dolayısıyla adresi yukarı akış sitesinin gördüğü şeydir. · Tür · Yukarı Akış URL'si · Kullanıcı Adı · Kimliği doğrulanmamış ziyaretçilerin elde edeceği şeyler. 404 düz bir Bulunamadı değerini döndürür. Statik Dosyalar bu sunucunun diskindeki bir dizine hizmet eder. Ters Proxy gerçek bir siteyi getirir ve onu aktarır; bu, en ikna edici seçenektir ve işaret edecek bir siteniz varsa seçebileceğiniz seçenektir. Sabit Dize, her yol için bir hazır gövde döndürür. · Dinleyicinin konuştuğu HTTP sürümü. TCP, TLS üzerinden HTTP/2'ye hizmet eder; bu, saf istemcinin varsayılan olarak kullandığı ve her yere uyum sağlayan şeydir. UDP, QUIC üzerinden HTTP/3'ye hizmet eder: kayıplı bir yolda daha hızlıdır, ancak bazı ağlar UDP/443'ü doğrudan kısıtlar veya engeller. Her ikisine de hizmet etmek, müşterinin kendi başına seçim yapmasına ve geri çekilmesine olanak tanır. · Müşteri · E-posta · NaiveProxy, HTTP Temel kimlik doğrulamasını kullanır. Base64 kodlaması şifreleme değildir. A düz metin dinleyicisi yalnızca güvenilir bir TLS sonlandırıcının arkasına aittir; internete açık hale getirmek hesap şifrelerini ortaya çıkarır. · TLS olmadan her hesap şifresi açık bir şekilde gönderilir

</details>

<a id="panel-template-32"></a>
<details>
<summary>form/protocol/openconnect.html</summary>

[web/html/form/protocol/openconnect.html](web/html/form/protocol/openconnect.html)

Sunucu · Hiçbiri · Kabul et · Dışa aktarılan kimlik bilgileri ve hesap bilgilerinde panel ana bilgisayarı yerine alternatif bir sunucu adresinin (aktarma/bağlantı noktası yönlendirme ana bilgisayarı) reklamını yapın. Uç nokta başına bir giriş ekleyin. · Bağlı istemcilerin birbirlerine erişmesine izin ver · Ayrıca diğer gelenlerin istemcilerine de ulaşın (her iki gelenin de bunu etkinleştirmesi gerekir) · Kaydetme sırasında otomatik olarak atanır · Otomatik yönetilen bitişik blok (10.4.x). Müşteriler eklendikçe otomatik olarak büyür. · Sertifika Kaynağı · İstemciden İstemciye · İçerik · Çapraz Gelen · Harici Proxy · Kendinden İmzalı Sertifika Oluştur · IP Aralığı · Yol · Reddet · TLS Sertifikası · Kullanici Limiti · Kullanıcı Sınırı Stratejisi · Bir hesap zaten cihaz sınırına ulaştığında ve başka bir cihaz bağlandığında: yenisini reddedin veya kabul edin ve o hesabın en eski cihazının bağlantısını kesin. · Bağlantı noktası · Sertifika · Sertifika Yolu · Anahtar Yolu · Sunucu Sertifikası · Sunucu Anahtarı · Her biri kendi tünel IP'sine sahip, hesap başına maksimum eşzamanlı cihaz. Varsayılan 10, maksimum 64. Sıfır, hesap başına 16 IP adresi ayırır ve sınırsız olduğu anlamına gelmez. · Panelin TLS sertifika yollarını kullanın · Süresi doldu · Kendinden imzalı · Açıklama

</details>

<a id="panel-template-33"></a>
<details>
<summary>form/protocol/openvpn.html</summary>

[web/html/form/protocol/openvpn.html](web/html/form/protocol/openvpn.html)

Sunucu · Kabul et · AEAD, modern · Tüm Cihazlar · Bağlı istemcilerin birbirlerine erişmesine izin ver · Ayrıca diğer gelenlerin istemcilerine de ulaşın (her iki gelenin de bunu etkinleştirmesi gerekir) · Kaydetme sırasında otomatik olarak atanır · CBC, eski · Sertifika Kaynağı · Sertifikalar · İstemci Yapılandırması · İstemciden İstemciye · İçerik · İçerik: panelde saklanan PEM'i yapıştırın veya oluşturun. Dosya Yolları: OpenVPN'yi halihazırda sunucuda bulunan mevcut sertifika dosyalarına yönlendirin; hiçbir şey oluşturulmaz veya yazılmaz. · Çapraz Gelen · Özel · Harici Proxy · Dosya Yolları · Kolay Ad · Kendinden İmzalı CA Oluştur · IP Aralığı · OpenVPN Connect'te içe aktarılan profil için gösterilen ad, .ovpn'ye `setenv FRIENDLY_NAME` olarak yazılır. Atlamak için boş bırakın; uygulama, dosya adına geri döner. · Yeni Cihazlar · Eski Cihazlar · Reddet · TCP Yapılandırması (.ovpn) · UDP Yapılandırması (.ovpn) · Kullanici Limiti · Kullanıcı Sınırı Stratejisi · Bir hesap zaten cihaz sınırına ulaştığında ve başka bir cihaz bağlandığında: yenisini reddedin veya kabul edin ve o hesabın en eski cihazının bağlantısını kesin. · TLS kontrol kanalını, el sıkışmayı problardan gizleyen önceden paylaşılan bir anahtara sarın. İsteğe bağlı: kapatın; tuşa gerek yoktur. Bunu canlı bir gelen çağrıda değiştirmek, her müşterinin profilini yeniden içe aktarması gerektiği anlamına gelir. · Bağlantı noktası · Otomatik olarak oluşturuldu · CA'dan otomatik olarak oluşturuldu · Otomatik olarak yönetilen adres bloğu. UDP 10.2.x'i kullanır ve TCP karşılık gelen 10.3.x aralığını kullanır. Müşteriler eklendikçe blok büyür. · CA Sertifika Dosyası · CA Anahtarı · Mod · Sunucu Sertifikası · Sunucu Sertifika Dosyası · Sunucu Anahtarı · Sunucu Anahtar Dosyası · Her biri kendi tünel IP'sine sahip, hesap başına maksimum eşzamanlı cihaz. Varsayılan 10, maksimum 64. Sıfır, hesap başına 16 IP adresi ayırır ve sınırsız olduğu anlamına gelmez. · TLS-Şifreleme Anahtarı Dosyası · CA Sertifikası · tls-crypt Anahtarı · Açıklama

</details>

<a id="panel-template-34"></a>
<details>
<summary>form/protocol/pptp.html</summary>

[web/html/form/protocol/pptp.html](web/html/form/protocol/pptp.html)

Sunucu · Kabul et · Dışa aktarılan kimlik bilgileri ve hesap bilgilerinde panel ana bilgisayarı yerine alternatif bir sunucu adresinin (aktarma/bağlantı noktası yönlendirme ana bilgisayarı) reklamını yapın. Uç nokta başına bir giriş ekleyin. · Bağlı istemcilerin birbirlerine erişmesine izin ver · Ayrıca diğer gelenlerin istemcilerine de ulaşın (her iki gelenin de bunu etkinleştirmesi gerekir) · İstemciden İstemciye · Çapraz Gelen · Harici Proxy · IP Aralığı · Reddet · Kullanici Limiti · Kullanıcı Sınırı Stratejisi · Bir hesap zaten cihaz sınırına ulaştığında ve başka bir cihaz bağlandığında: yenisini reddedin veya kabul edin ve o hesabın en eski cihazının bağlantısını kesin. · Bağlantı noktası · Otomatik olarak bir aralık atamak için boş bırakın. Mevcut aralık dolduğunda yeni bir aralık eklenir. · Her biri kendi tünel IP'sine sahip, hesap başına maksimum eşzamanlı cihaz. Varsayılan 10, maksimum 64. Sıfır, hesap başına 16 IP adresi ayırır ve sınırsız olduğu anlamına gelmez. · Açıklama

</details>

<a id="panel-template-35"></a>
<details>
<summary>form/protocol/shadowsocks.html</summary>

[web/html/form/protocol/shadowsocks.html](web/html/form/protocol/shadowsocks.html)

Şifreleme · Müşteri Sayısı · Şifre · Müşteri · E-posta · Ağ · Sıfırla

</details>

<a id="panel-template-36"></a>
<details>
<summary>form/protocol/socks.html</summary>

[web/html/form/protocol/socks.html](web/html/form/protocol/socks.html)

Etkin · Şifre · Kullanıcı Adı

</details>

<a id="panel-template-37"></a>
<details>
<summary>form/protocol/ssh.html</summary>

[web/html/form/protocol/ssh.html](web/html/form/protocol/ssh.html)

Sunucu · Kabul et · Bu sunucunun adresi yerine oluşturulan istemci yapılandırmasına yazılan Alternatif Uç Noktalar (bir geçiş/CDN ana bilgisayarı:bağlantı noktası). Panel ana bilgisayarını kullanmak için bırakın. · Harici Proxy · IP Limiti · IP Sınırlama Stratejisi · Reddet · Bir hesap zaten IP sınırına ulaştığında ve yeni bir istemci IP'si bağlandığında: yenisini reddedin veya kabul edin ve hesabın en eski IP'sinin (tüm oturumları) bağlantısını kesin. · Bağlantı noktası · Hesap başına maksimum eşzamanlı kaynak IP'si: varsayılan 10, maksimum 64, sıfır sınırsız. Bir NAT'ın arkasındaki cihazlar, bir IP olarak sayılır. Sınırda yeni IP'yi reddedin veya en eski IP'yi çıkarın. · Açıklama

</details>

<a id="panel-template-38"></a>
<details>
<summary>form/protocol/sstp.html</summary>

[web/html/form/protocol/sstp.html](web/html/form/protocol/sstp.html)

Sunucu · Hiçbiri · Kabul et · Dışa aktarılan kimlik bilgileri ve hesap bilgilerinde panel ana bilgisayarı yerine alternatif bir sunucu adresinin (aktarma/bağlantı noktası yönlendirme ana bilgisayarı) reklamını yapın. Uç nokta başına bir giriş ekleyin. · Bağlı istemcilerin birbirlerine erişmesine izin ver · Ayrıca diğer gelenlerin istemcilerine de ulaşın (her iki gelenin de bunu etkinleştirmesi gerekir) · Kaydetme sırasında otomatik olarak atanır · Otomatik yönetilen bitişik blok (10.5.x). Müşteriler eklendikçe otomatik olarak büyür. · Sertifika Kaynağı · İstemciden İstemciye · İçerik · Çapraz Gelen · Harici Proxy · Kendinden İmzalı Sertifika Oluştur · IP Aralığı · Yol · Reddet · TLS Sertifikası · Kullanici Limiti · Kullanıcı Sınırı Stratejisi · Bir hesap zaten cihaz sınırına ulaştığında ve başka bir cihaz bağlandığında: yenisini reddedin veya kabul edin ve o hesabın en eski cihazının bağlantısını kesin. · Bağlantı noktası · Sertifika · Sertifika Yolu · Anahtar Yolu · Sunucu Sertifikası · Sunucu Anahtarı · Her biri kendi tünel IP'sine sahip, hesap başına maksimum eşzamanlı cihaz. Varsayılan 10, maksimum 64. Sıfır, hesap başına 16 IP adresi ayırır ve sınırsız olduğu anlamına gelmez. · Panelin TLS sertifika yollarını kullanın · Süresi doldu · Kendinden imzalı · Açıklama

</details>

<a id="panel-template-39"></a>
<details>
<summary>form/protocol/trojan.html</summary>

[web/html/form/protocol/trojan.html](web/html/form/protocol/trojan.html)

Müşteri Sayısı · Şifre · Müşteri · E-posta · Geri dönüşler · Yol

</details>

<a id="panel-template-40"></a>
<details>
<summary>form/protocol/tuic.html</summary>

[web/html/form/protocol/tuic.html](web/html/form/protocol/tuic.html)

Müşteri Sayısı · UUID · 0-RTT El Sıkışma · Kimlik Doğrulama Zaman Aşımı · Tıkanıklık Kontrolü · Kalp atışı · Yeni açılan bir bağlantının, sunucu bağlantıyı kesmeden önce ne kadar süreyle kimliği doğrulanmamış olarak kalabileceği. Kısa iyidir: Kimliği doğrulanmamış bir eşin QUIC durumunu açık tutmasını engelleyen şeydir. Yalnızca çok yavaş bir yoldaki istemcilerin kimlik doğrulaması tamamlanmadan bağlantısı kesilirse yükseltin. · Boş bir bağlantıda canlı tutma paketleri arasındaki aralık. Bunlar, NAT veya güvenlik duvarı eşlemesini canlı tutan, böylece boşta kalan bir tünelin sessizce kaybolmamasını sağlayan şeylerdir. Daha düşük, agresif NAT'ın arkasında daha sağlamdır ve biraz daha fazla pil ve trafiğe mal olur. · Şifre · Bu dinleyici için QUIC tıkanıklık denetleyicisi. BBR genellikle kayıplı veya uzun mesafeli bir yolda kazanır çünkü her kayıp pakette geri adım atmak yerine ölçülen bant genişliğine göre ilerler; bu da TUIC'yi ilk etapta kullanmaya değer kılan şeydir. Cubic güvenli, iyi anlaşılmış bir varsayılandır ve ağın TCP akışlarının yaptıklarıyla eşleşir. Yeni Reno daha eski ve daha yumuşaktır; özellikle BBR'nin küçük bir bağlantıdaki diğer trafiği dışarıda bıraktığı durumlarda kullanışlıdır. · saniye · UDP Zaman Aşımı · Müşteri · E-posta · UDP ilişkilendirmesi için sunucu tarafı boşta kalma zaman aşımı. Boşta oyun veya sesli oturumlar için yeterli zaman ayırın. · Geri dönen bir müşterinin ilk isteğini açılış paketiyle göndermesine izin verin. Bu, bir gidiş dönüş tasarrufu sağlar, ancak ilk istek tekrar oynatılabilir. Yalnızca istemcinin desteklemesi durumunda etkinleştirin. · İstemciler ALPN'yi h3 olarak ayarlamalıdır · TUIC, ALPN'da h3'yu gerektirir. Oluşturulan bağlantılar zaten bunu içeriyor. Bir profili manuel olarak girerken, TLS el sıkışma hatasını önlemek için bu değeri ayarlayın.

</details>

<a id="panel-template-41"></a>
<details>
<summary>form/protocol/tun.html</summary>

[web/html/form/protocol/tun.html](web/html/form/protocol/tun.html)

Arayüz Adı · MTU IPv4 · Otomatik · Otomatik Giden Çıkışlar · Otomatik Yönlendirme Tablosu · DNS sunucuları · Ağ Geçidi · Maksimum İletim Birimi. Veri paketlerinin maksimum boyutu. Varsayılan değer 1500'dür · TUN arabiriminin adı. Varsayılan değer 'xray0'dir · Kullanıcı Seviyesi · Bu giriş yoluyla yapılan tüm bağlantılar bu kullanıcı seviyesini kullanacaktır. Varsayılan değer 0'dır

</details>

<a id="panel-template-42"></a>
<details>
<summary>form/protocol/vless.html</summary>

[web/html/form/protocol/vless.html](web/html/form/protocol/vless.html)

Şifreleme · Hiçbiri · Müşteri Sayısı · Temizle · Akış · Yeni anahtarlar alın · ML-KEM-768 (Kuantum Sonrası) · Rastgele · Sıfırla · TLS üzerinden VLESS veya TCP aktarımında REALITY, xtls-rprx-vision'yi istiyor. Başka herhangi bir aktarım için Yok'ta bırakın. · X25519 (Kuantum Sonrası değil) · Müşteri · Müşteri Ayarları · Bu gelende hizmet alan her hesaba uygulanan protokol ayarları. · E-posta · Geri dönüşler · Vision Tohum · Kimlik Doğrulama · Yol

</details>

<a id="panel-template-43"></a>
<details>
<summary>form/protocol/vmess.html</summary>

[web/html/form/protocol/vmess.html](web/html/form/protocol/vmess.html)

Müşteri Sayısı · Müşteri · E-posta · Güvenlik

</details>

<a id="panel-template-44"></a>
<details>
<summary>form/protocol/wgc.html</summary>

[web/html/form/protocol/wgc.html](web/html/form/protocol/wgc.html)

Sunucu · Kabul et · Bağlı istemcilerin birbirlerine erişmesine izin ver · Ayrıca diğer gelenlerin istemcilerine de ulaşın (her iki gelenin de bunu etkinleştirmesi gerekir) · Bu sunucunun adresi yerine oluşturulan istemci yapılandırmasına ve QR'ye yazılan Alternatif Uç Noktalar (bir geçiş/CDN ana bilgisayarı:bağlantı noktası). Müşteriler ilk işe yarayan numarayı ararlar. Panel ana bilgisayarını kullanmak için bırakın. · Kaydetme sırasında otomatik olarak atanır · Otomatik olarak yönetilen bitişik blok (10.7.x). Müşteriler eklendikçe otomatik olarak büyür. · İstemciden İstemciye · Çapraz Gelen · Harici Proxy · IP Aralığı · Önceden Paylaşılan Anahtar · Reddet · Sunucu Genel Anahtarı · Kullanici Limiti · Kullanıcı Sınırı Stratejisi · Bir hesap zaten cihaz sınırına ulaştığında ve başka bir cihaz bağlandığında: yenisini reddedin veya kabul edin ve o hesabın en eski cihazının bağlantısını kesin. · Bağlantı noktası · İsteğe bağlı ekstra simetrik koruma. Sunucu, hesap başına önceden paylaşılmış bir anahtar oluşturur; manuel anahtar gerekmez. · Hesap başına cihaz yuvaları. Her yuvanın kendi anahtarları, konfigürasyonu ve tünel IP'si vardır. Her cihazda ayrı bir konfigürasyon kullanın; bir konfigürasyonun yeniden kullanılması tek bir yuvayı paylaşır. · Sunucu genel anahtarı, gelen kaydedildiğinde otomatik olarak oluşturulur. · Açıklama

</details>

<a id="panel-template-45"></a>
<details>
<summary>form/protocol/wireguard.html</summary>

[web/html/form/protocol/wireguard.html](web/html/form/protocol/wireguard.html)

Hayatta Kal · Çekirdek Ayarı Yok · Akranlar · İzin Verilen IP'ler · İstemci Ağı · İstemci tünel adreslerinin dağıtıldığı havuz. İlk adresi bu gelen bağlantının kendisine aittir, bu yüzden bir /24 253 cihaza hizmet eder. · İstemci başına cihaz · Her hesabın kaç anahtar çifti aldığı. İki WireGuard cihazı tek bir çifti paylaşamaz. · Xray, WireGuard peer başına trafik bildirmez; bu nedenle bu gelen bağlantıdaki bir istemci kullanım biriktirmez: kotası hiç dolmaz ve hiçbir zaman çevrimiçi görünmez. Süre dolumu, etkinleştirme anahtarı ve silme çalışır. · Ön Paylaşılan Anahtar · Genel Anahtar · Gizli Anahtar · Sıfırla

</details>

<a id="panel-template-46"></a>
<details>
<summary>form/protocol_legacy/awg.html</summary>

[web/html/form/protocol_legacy/awg.html](web/html/form/protocol_legacy/awg.html)

Sunucu · Kabul et · Bağlı istemcilerin birbirlerine erişmesine izin ver · Ayrıca diğer gelenlerin istemcilerine de ulaşın (her iki gelenin de bunu etkinleştirmesi gerekir) · Bu sunucunun adresi yerine oluşturulan istemci yapılandırmasına ve QR'ye yazılan Alternatif Uç Noktalar (bir geçiş/CDN ana bilgisayarı:bağlantı noktası). Müşteriler ilk işe yarayan numarayı ararlar. Panel ana bilgisayarını kullanmak için bırakın. · Kaydetme sırasında otomatik olarak atanır · Otomatik yönetilen bitişik blok. Müşteriler eklendikçe otomatik olarak büyür. · İstemciden İstemciye · Çapraz Gelen · DPI gizleme parametreleri. Bunlar, oluşturulan yapılandırmanın ve QR'nin otomatik olarak yerleştirdiği istemcide eşleşmelidir, dolayısıyla bunlara nadiren dokunmanız gerekir. Sihirli başlıklar (H1-H4) sunucu tarafından basılır. · Harici Proxy · IP Aralığı · Önceden Paylaşılan Anahtar · Reddet · Sunucu Genel Anahtarı · Kullanici Limiti · Kullanıcı Sınırı Stratejisi · Bir hesap zaten cihaz sınırına ulaştığında ve başka bir cihaz bağlandığında: yenisini reddedin veya kabul edin ve o hesabın en eski cihazının bağlantısını kesin. · Bağlantı noktası · İsteğe bağlı ekstra simetrik koruma. Sunucu, hesap başına önceden paylaşılmış bir anahtar oluşturur; manuel anahtar gerekmez. · Hesap başına cihaz yuvaları. Her yuvanın kendi anahtarları, konfigürasyonu ve tünel IP'si vardır. Her cihazda ayrı bir konfigürasyon kullanın; bir konfigürasyonun yeniden kullanılması tek bir yuvayı paylaşır. · AmneziaWG anlaşmasından önce gönderilen önemsiz paketlerin sayısı. · Önemsiz veriler ilk el sıkışma paketinin başına eklenmiştir. · El sıkışma yanıtının başına gereksiz veriler eklendi. · Çerez paketi için sunucu tarafından oluşturulan başlık. · İlk el sıkışma için sunucu tarafından oluşturulan başlık. · El sıkışma yanıtı için sunucu tarafından oluşturulan başlık. · Taşıma paketleri için sunucu tarafından oluşturulan başlık. · Bayt cinsinden maksimum önemsiz paket boyutu. · Bayt cinsinden minimum önemsiz paket boyutu. · Sunucu genel anahtarı, gelen kaydedildiğinde otomatik olarak oluşturulur. · Açıklama

</details>

<a id="panel-template-47"></a>
<details>
<summary>form/protocol_legacy/gre.html</summary>

[web/html/form/protocol_legacy/gre.html](web/html/form/protocol_legacy/gre.html)

0 = çekirdek varsayılanı · Bağlı istemcilerin birbirlerine erişmesine izin ver · Şifrelenmeyen İzin Ver · Ayrıca, protokol 47'yi geçemeyen bir NAT arkasındaki eşler için UDP (FOU) içine sarılmış GRE'yi de kabul edin. YALNIZCA LINUX VE OPENWRT: MikroTik, Cisco ve Keenetic, FOU'yu uygulamaz; bu nedenle bu, IPsec anahtarıyla birlikte paketlenmek yerine ayrıdır. Bunu kullanmayan arkadaşlar etkilenmez. Eşin genel IP'sinin hesapta doldurulmasını gerektirir: UDP ile sarılmış trafik, sunucunun değişen bir adresi öğrenebileceği hiçbir şey taşımadığından, boş bırakılan bir eş (dinamik) her zaman düz GRE üzerinden sunulur. · Ayrıca diğer gelenlerin istemcilerine de ulaşın (her iki gelenin de bunu etkinleştirmesi gerekir) · Kaydetme sırasında otomatik olarak atanır · Otomatik yönetilen bitişik blok. Müşteriler eklendikçe otomatik olarak büyür. · İstemciden İstemciye · Çapraz Gelen · FOU Bağlantı Noktası · IP Aralığı · IPsec PSK · IPsec OLMADAN gelen tünelleri kabul etmeye devam edin. Şifreleme gerektirmek için bunu kapatın: Çıplak protokol-47 paketleri daha sonra bırakılır, böylece hala düz GRE için yapılandırılmış tüm yönlendiriciler çalışmayı durdurur. Mevcut müşterileri taşırken bu özelliği açık bırakın. · Çekirdeğin seçmesine izin vermek için 0'da bırakın, bu neredeyse her zaman doğrudur: doğru değer mod başına farklılık gösterir (düz GRE için 1476, FOU veya IPsec altında daha az) ve çekirdek hangisinin geçerli olduğunu zaten bilir. GRE, MTU ile anlaşmaz; bu nedenle, geçersiz kılarsanız yönlendiricide de ayarlayın. · Kapsüllenmiş paketlerin dış TTL'si. · eş yönlendiriciler · UDP kapsülleme · FOU dinleyicisinin bağlandığı UDP bağlantı noktası. Eşteki encap-dport ile eşleşmelidir. · Kullanici Limiti · Tüneli, panelin paylaşılan strongSwan arka plan programındaki IPsec'ye (ESP taşıma modu) sarın. Yönlendiricide bu bir IPsec eş artı tünel=hayır ile GRE protokolü için bir politikadır. · Hesap başına eş yönlendiricilere izin verilir. Her biri bir tünel adresi kullanır. Müşteri hesabında her eşin genel IP'sini yapılandırın. Sıfır, 16 yuvayı ayırır; maksimum 64. · Yönlendirici kimlik doğrulaması için önceden paylaşılan anahtar. Otomatik olarak bir anahtar oluşturulur; farklı bir anahtara ihtiyacınız varsa değiştirin. · FOU (UDP kapsülleme) · IPsec Ön Paylaşımlı Anahtar · IPsec

</details>

<a id="panel-template-48"></a>
<details>
<summary>form/protocol_legacy/ikev2.html</summary>

[web/html/form/protocol_legacy/ikev2.html](web/html/form/protocol_legacy/ikev2.html)

Sunucu · Hiçbiri · Kabul et · Dışa aktarılan kimlik bilgileri ve hesap bilgilerinde panel ana bilgisayarı yerine alternatif bir sunucu adresinin (aktarma/bağlantı noktası yönlendirme ana bilgisayarı) reklamını yapın. Uç nokta başına bir giriş ekleyin. · Bağlı istemcilerin birbirlerine erişmesine izin ver · Ayrıca diğer gelenlerin istemcilerine de ulaşın (her iki gelenin de bunu etkinleştirmesi gerekir) · Kaydetme sırasında otomatik olarak atanır · Kimlik Doğrulama Modu · Otomatik olarak yönetilen bitişik blok (10.6.x). Müşteriler eklendikçe otomatik olarak büyür. · Sertifika Kaynağı · İstemciden İstemciye · İçerik · Çapraz Gelen · EAP-MSCHAPv2 (kullanıcı adı/şifre) · Harici Proxy · Oluştur · Kendinden İmzalı Sertifika Oluştur · İstemcilerin kimlik doğrulaması nasıl yapılır. EAP-MSCHAPv2 her hesabın kullanıcı adını/şifresini kullanır. PSK herkes için ortak bir sır kullanır. EAP-TLS, cihaz başına bir istemci sertifikası gerektirir. · IP Aralığı · Karşılıklı sertifika (EAP-TLS) · Yol · PSK (paylaşılan sır) · Reddet · TLS Sertifikası · Kullanici Limiti · Kullanıcı Sınırı Stratejisi · Bir hesap zaten cihaz sınırına ulaştığında ve başka bir cihaz bağlandığında: yenisini reddedin veya kabul edin ve o hesabın en eski cihazının bağlantısını kesin. · Bağlantı noktası · Sertifika · otomatik algılama sunucusu IP · Sertifika Yolu · Anahtar Yolu · Sunucu Adresi (SAN) · Sunucu Sertifikası · Sunucu Anahtarı · tüm istemciler için paylaşılan sır · Her biri kendi tünel IP'sine sahip, hesap başına maksimum eşzamanlı cihaz. Varsayılan 10, maksimum 64. Sıfır, hesap başına 16 IP adresi ayırır ve sınırsız olduğu anlamına gelmez. · Panelin TLS sertifika yollarını kullanın · Tüm cihazlar aynı önceden paylaşılmış anahtarı kullanır. Bu gelen kişinin yönlendirme, trafik kotası ve cihaz sınırlarına sahip bir hesabı var. Bu hesabı normal şekilde düzenleyin; cihazlar ayrı kullanıcı adı veya şifre girmez. · PSK her cihaz için bir paylaşılan anahtar kullanır · Süresi doldu · Kendinden imzalı · Önceden Paylaşılan Anahtar · Açıklama

</details>

<a id="panel-template-49"></a>
<details>
<summary>form/protocol_legacy/l2tp.html</summary>

[web/html/form/protocol_legacy/l2tp.html](web/html/form/protocol_legacy/l2tp.html)

Sunucu · Kabul et · Dışa aktarılan kimlik bilgileri ve hesap bilgilerinde panel ana bilgisayarı yerine alternatif bir sunucu adresinin (aktarma/bağlantı noktası yönlendirme ana bilgisayarı) reklamını yapın. Uç nokta başına bir giriş ekleyin. · İstemcilerin IPsec şifrelemesi olmadan bağlanmasına izin ver (1701 numaralı bağlantı noktasında ham L2TP) · Bağlı istemcilerin birbirlerine erişmesine izin ver · Raw'a izin ver (PSK yok) · Ayrıca diğer gelenlerin istemcilerine de ulaşın (her iki gelenin de bunu etkinleştirmesi gerekir) · İstemciden İstemciye · Çapraz Gelen · Harici Proxy · IP Aralığı · IPsec PSK · Reddet · Kullanici Limiti · Kullanıcı Sınırı Stratejisi · Bir hesap zaten cihaz sınırına ulaştığında ve başka bir cihaz bağlandığında: yenisini reddedin veya kabul edin ve o hesabın en eski cihazının bağlantısını kesin. · Bağlantı noktası · Otomatik olarak bir aralık atamak için boş bırakın. Mevcut aralık dolduğunda yeni bir aralık eklenir. · Her biri kendi tünel IP'sine sahip, hesap başına maksimum eşzamanlı cihaz. Varsayılan 10, maksimum 64. Sıfır, hesap başına 16 IP adresi ayırır ve sınırsız olduğu anlamına gelmez. · IPsec · Önceden Paylaşılan Anahtar · Açıklama

</details>

<a id="panel-template-50"></a>
<details>
<summary>form/protocol_legacy/mtproto.html</summary>

[web/html/form/protocol_legacy/mtproto.html](web/html/form/protocol_legacy/mtproto.html)

Sunucu · Bu sunucunun adresi yerine her hesabın tg:// bağlantılarına yazılan Alternatif Uç Noktalar (bir aktarma/CDN ana bilgisayarı:bağlantı noktası). Kendi Harici Proxy kümesine sahip bir hesap bunun yerine bunu kullanır. Panel ana bilgisayarını kullanmak için bırakın. · Harici Proxy · Bağlantı noktası · Bir reklam etiketi yalnizca trafik Telegram ara proxy roleleri uzerinden gecerse sayilir ve bu yol proxy surecinin kendi ozelligidir. Etiket tanimliyken bu gelen baglantidaki tum hesaplar dogrudan bu sunucudan cikis yapar ve giden yonlendirme kurallariniz hicbirine uygulanmaz. Telegram, ara proxy oturum anahtarini bu sunucunun giden IP ve port bilgisinden turetir; bu nedenle o trafigi Xray uzerinden gondermek portu degistirir ve el sikismayi bozar. Bu gelen baglantiyi Xray uzerinden yonlendirmek icin Reklam Etiketini temizleyin. · Reklam Etiketi bu gelen baglanti icin Xray yonlendirmesini kapatir · Klasik Mod · Ozgun gizlenmis tasima (gizli anahtarda on ek yok). Cok genis destege sahiptir ama DPI icin tanimasi en kolay olandir. Kapali olmasi, proxy sunucusunun duz gizli anahtari reddetmesi demektir. · Guvenli Mod (dd) · Rastgele dolgu modu (gizli anahtarda dd on eki). Paket uzunlugu desenlerini DPI karsisinda gizler. · FakeTLS Modu (ee) · FakeTLS (gizli anahtarda ee on eki): trafik, asagidaki alan adina yapilan siradan bir HTTPS oturumu gibi gorunur. Sansure en dayanikli moddur. · FakeTLS Alan Adi · FakeTLS baglantilarinin taklit ettigi alan adi; bu gelen baglantidaki her ee gizli anahtarinin icine kodlanir. Gercek, erisilebilir, inandirici ve kendisi engellenmemis bir HTTPS sitesi secin. Degistirmek, dagitilmis ee baglantilarini gecersiz kilar. · Kullanici Limiti · Hesap basina es zamanli istemci IP ust siniri; proxy sunucusunun kendisi uygular (fazla baglanti reddedilir). Varsayilan deger 10; 0 sinirsiz demek degildir, 16 ya izin verir. NAT arkasinda ayni IP yi paylasan cihazlar tek sayilir. · Açıklama

</details>

<a id="panel-template-51"></a>
<details>
<summary>form/protocol_legacy/openconnect.html</summary>

[web/html/form/protocol_legacy/openconnect.html](web/html/form/protocol_legacy/openconnect.html)

Sunucu · Hiçbiri · Kabul et · Dışa aktarılan kimlik bilgileri ve hesap bilgilerinde panel ana bilgisayarı yerine alternatif bir sunucu adresinin (aktarma/bağlantı noktası yönlendirme ana bilgisayarı) reklamını yapın. Uç nokta başına bir giriş ekleyin. · Bağlı istemcilerin birbirlerine erişmesine izin ver · Ayrıca diğer gelenlerin istemcilerine de ulaşın (her iki gelenin de bunu etkinleştirmesi gerekir) · Kaydetme sırasında otomatik olarak atanır · Otomatik yönetilen bitişik blok (10.4.x). Müşteriler eklendikçe otomatik olarak büyür. · Sertifika Kaynağı · İstemciden İstemciye · İçerik · Çapraz Gelen · Harici Proxy · Kendinden İmzalı Sertifika Oluştur · IP Aralığı · Yol · Reddet · TLS Sertifikası · Kullanici Limiti · Kullanıcı Sınırı Stratejisi · Bir hesap zaten cihaz sınırına ulaştığında ve başka bir cihaz bağlandığında: yenisini reddedin veya kabul edin ve o hesabın en eski cihazının bağlantısını kesin. · Bağlantı noktası · Sertifika · Sertifika Yolu · Anahtar Yolu · Sunucu Sertifikası · Sunucu Anahtarı · Her biri kendi tünel IP'sine sahip, hesap başına maksimum eşzamanlı cihaz. Varsayılan 10, maksimum 64. Sıfır, hesap başına 16 IP adresi ayırır ve sınırsız olduğu anlamına gelmez. · Panelin TLS sertifika yollarını kullanın · Süresi doldu · Kendinden imzalı · Açıklama

</details>

<a id="panel-template-52"></a>
<details>
<summary>form/protocol_legacy/openvpn.html</summary>

[web/html/form/protocol_legacy/openvpn.html](web/html/form/protocol_legacy/openvpn.html)

Sunucu · Kabul et · Tüm Cihazlar · Bağlı istemcilerin birbirlerine erişmesine izin ver · Ayrıca diğer gelenlerin istemcilerine de ulaşın (her iki gelenin de bunu etkinleştirmesi gerekir) · Kaydetme sırasında otomatik olarak atanır · Sertifika Kaynağı · Sertifikalar · İstemci Yapılandırması · İstemciden İstemciye · İçerik · İçerik: panelde saklanan PEM'i yapıştırın veya oluşturun. Dosya Yolları: OpenVPN'yi halihazırda sunucuda bulunan mevcut sertifika dosyalarına yönlendirin; hiçbir şey oluşturulmaz veya yazılmaz. · Çapraz Gelen · Özel · Harici Proxy · Dosya Yolları · Kolay Ad · Kendinden İmzalı CA Oluştur · IP Aralığı · OpenVPN Connect'te içe aktarılan profil için gösterilen ad, .ovpn'ye `setenv FRIENDLY_NAME` olarak yazılır. Atlamak için boş bırakın; uygulama, dosya adına geri döner. · Yeni Cihazlar · Eski Cihazlar · Reddet · TCP Yapılandırması (.ovpn) · UDP Yapılandırması (.ovpn) · Kullanici Limiti · Kullanıcı Sınırı Stratejisi · Bir hesap zaten cihaz sınırına ulaştığında ve başka bir cihaz bağlandığında: yenisini reddedin veya kabul edin ve o hesabın en eski cihazının bağlantısını kesin. · TLS kontrol kanalını, el sıkışmayı problardan gizleyen önceden paylaşılan bir anahtara sarın. İsteğe bağlı: kapatın; tuşa gerek yoktur. Bunu canlı bir gelen çağrıda değiştirmek, her müşterinin profilini yeniden içe aktarması gerektiği anlamına gelir. · Bağlantı noktası · AEAD — modern · Otomatik olarak oluşturuldu · CA'dan otomatik olarak oluşturuldu · Otomatik olarak yönetilen adres bloğu. UDP 10.2.x'i kullanır ve TCP karşılık gelen 10.3.x aralığını kullanır. Müşteriler eklendikçe blok büyür. · CA Sertifika Dosyası · CA Anahtarı · CBC — eski · Mod · Sunucu Sertifikası · Sunucu Sertifika Dosyası · Sunucu Anahtarı · Sunucu Anahtar Dosyası · Her biri kendi tünel IP'sine sahip, hesap başına maksimum eşzamanlı cihaz. Varsayılan 10, maksimum 64. Sıfır, hesap başına 16 IP adresi ayırır ve sınırsız olduğu anlamına gelmez. · TLS-Şifreleme Anahtarı Dosyası · CA Sertifikası · tls-crypt Anahtarı · Açıklama

</details>

<a id="panel-template-53"></a>
<details>
<summary>form/protocol_legacy/pptp.html</summary>

[web/html/form/protocol_legacy/pptp.html](web/html/form/protocol_legacy/pptp.html)

Sunucu · Kabul et · Dışa aktarılan kimlik bilgileri ve hesap bilgilerinde panel ana bilgisayarı yerine alternatif bir sunucu adresinin (aktarma/bağlantı noktası yönlendirme ana bilgisayarı) reklamını yapın. Uç nokta başına bir giriş ekleyin. · Bağlı istemcilerin birbirlerine erişmesine izin ver · Ayrıca diğer gelenlerin istemcilerine de ulaşın (her iki gelenin de bunu etkinleştirmesi gerekir) · İstemciden İstemciye · Çapraz Gelen · Harici Proxy · IP Aralığı · Reddet · Kullanici Limiti · Kullanıcı Sınırı Stratejisi · Bir hesap zaten cihaz sınırına ulaştığında ve başka bir cihaz bağlandığında: yenisini reddedin veya kabul edin ve o hesabın en eski cihazının bağlantısını kesin. · Bağlantı noktası · Otomatik olarak bir aralık atamak için boş bırakın. Mevcut aralık dolduğunda yeni bir aralık eklenir. · Her biri kendi tünel IP'sine sahip, hesap başına maksimum eşzamanlı cihaz. Varsayılan 10, maksimum 64. Sıfır, hesap başına 16 IP adresi ayırır ve sınırsız olduğu anlamına gelmez. · Açıklama

</details>

<a id="panel-template-54"></a>
<details>
<summary>form/protocol_legacy/ssh.html</summary>

[web/html/form/protocol_legacy/ssh.html](web/html/form/protocol_legacy/ssh.html)

Sunucu · Kabul et · Bu sunucunun adresi yerine oluşturulan istemci yapılandırmasına yazılan Alternatif Uç Noktalar (bir geçiş/CDN ana bilgisayarı:bağlantı noktası). Panel ana bilgisayarını kullanmak için bırakın. · Harici Proxy · IP Limiti · IP Sınırlama Stratejisi · Reddet · Bir hesap zaten IP sınırına ulaştığında ve yeni bir istemci IP'si bağlandığında: yenisini reddedin veya kabul edin ve hesabın en eski IP'sinin (tüm oturumları) bağlantısını kesin. · Bağlantı noktası · Hesap başına maksimum eşzamanlı kaynak IP'si: varsayılan 10, maksimum 64, sıfır sınırsız. Bir NAT'ın arkasındaki cihazlar, bir IP olarak sayılır. Sınırda yeni IP'yi reddedin veya en eski IP'yi çıkarın. · Açıklama

</details>

<a id="panel-template-55"></a>
<details>
<summary>form/protocol_legacy/sstp.html</summary>

[web/html/form/protocol_legacy/sstp.html](web/html/form/protocol_legacy/sstp.html)

Sunucu · Hiçbiri · Kabul et · Dışa aktarılan kimlik bilgileri ve hesap bilgilerinde panel ana bilgisayarı yerine alternatif bir sunucu adresinin (aktarma/bağlantı noktası yönlendirme ana bilgisayarı) reklamını yapın. Uç nokta başına bir giriş ekleyin. · Bağlı istemcilerin birbirlerine erişmesine izin ver · Ayrıca diğer gelenlerin istemcilerine de ulaşın (her iki gelenin de bunu etkinleştirmesi gerekir) · Kaydetme sırasında otomatik olarak atanır · Otomatik yönetilen bitişik blok (10.5.x). Müşteriler eklendikçe otomatik olarak büyür. · Sertifika Kaynağı · İstemciden İstemciye · İçerik · Çapraz Gelen · Harici Proxy · Kendinden İmzalı Sertifika Oluştur · IP Aralığı · Yol · Reddet · TLS Sertifikası · Kullanici Limiti · Kullanıcı Sınırı Stratejisi · Bir hesap zaten cihaz sınırına ulaştığında ve başka bir cihaz bağlandığında: yenisini reddedin veya kabul edin ve o hesabın en eski cihazının bağlantısını kesin. · Bağlantı noktası · Sertifika · Sertifika Yolu · Anahtar Yolu · Sunucu Sertifikası · Sunucu Anahtarı · Her biri kendi tünel IP'sine sahip, hesap başına maksimum eşzamanlı cihaz. Varsayılan 10, maksimum 64. Sıfır, hesap başına 16 IP adresi ayırır ve sınırsız olduğu anlamına gelmez. · Panelin TLS sertifika yollarını kullanın · Süresi doldu · Kendinden imzalı · Açıklama

</details>

<a id="panel-template-56"></a>
<details>
<summary>form/protocol_legacy/vless.html</summary>

[web/html/form/protocol_legacy/vless.html](web/html/form/protocol_legacy/vless.html)

Şifreleme · Hiçbiri · Müşteri Sayısı · Temizle · Akış · Yeni anahtarlar alın · ML-KEM-768 (Kuantum Sonrası) · Rastgele · Sıfırla · TLS üzerinden VLESS veya TCP aktarımında REALITY, xtls-rprx-vision'yi istiyor. Başka herhangi bir aktarım için Yok'ta bırakın. · X25519 (Kuantum Sonrası değil) · Müşteri · Müşteri Ayarları · Bu gelende hizmet alan her hesaba uygulanan protokol ayarları. · E-posta · Geri dönüşler · Vision Tohum · Kimlik Doğrulama · Yol

</details>

<a id="panel-template-57"></a>
<details>
<summary>form/protocol_legacy/wgc.html</summary>

[web/html/form/protocol_legacy/wgc.html](web/html/form/protocol_legacy/wgc.html)

Sunucu · Kabul et · Bağlı istemcilerin birbirlerine erişmesine izin ver · Ayrıca diğer gelenlerin istemcilerine de ulaşın (her iki gelenin de bunu etkinleştirmesi gerekir) · Bu sunucunun adresi yerine oluşturulan istemci yapılandırmasına ve QR'ye yazılan Alternatif Uç Noktalar (bir geçiş/CDN ana bilgisayarı:bağlantı noktası). Müşteriler ilk işe yarayan numarayı ararlar. Panel ana bilgisayarını kullanmak için bırakın. · Kaydetme sırasında otomatik olarak atanır · Otomatik olarak yönetilen bitişik blok (10.7.x). Müşteriler eklendikçe otomatik olarak büyür. · İstemciden İstemciye · Çapraz Gelen · Harici Proxy · IP Aralığı · Önceden Paylaşılan Anahtar · Reddet · Sunucu Genel Anahtarı · Kullanici Limiti · Kullanıcı Sınırı Stratejisi · Bir hesap zaten cihaz sınırına ulaştığında ve başka bir cihaz bağlandığında: yenisini reddedin veya kabul edin ve o hesabın en eski cihazının bağlantısını kesin. · Bağlantı noktası · İsteğe bağlı ekstra simetrik koruma. Sunucu, hesap başına önceden paylaşılmış bir anahtar oluşturur; manuel anahtar gerekmez. · Hesap başına cihaz yuvaları. Her yuvanın kendi anahtarları, konfigürasyonu ve tünel IP'si vardır. Her cihazda ayrı bir konfigürasyon kullanın; bir konfigürasyonun yeniden kullanılması tek bir yuvayı paylaşır. · Sunucu genel anahtarı, gelen kaydedildiğinde otomatik olarak oluşturulur. · Açıklama

</details>

<a id="panel-template-58"></a>
<details>
<summary>form/reality_settings.html</summary>

[web/html/form/reality_settings.html](web/html/form/reality_settings.html)

Temizle · Özel Anahtar · Genel Anahtar · Yeni Sertifika Alın · Yeni Tohum Alın · Maksimum İstemci Sürümü · Maksimum Zaman Farkı (ms) · Minimum İstemci Sürümü · mldsa65 Doğrula · Kısa Kimlikler · Göster · Hedef · Sıfırla

</details>

<a id="panel-template-59"></a>
<details>
<summary>form/sniffing.html</summary>

[web/html/form/sniffing.html](web/html/form/sniffing.html)

Etkin · Varsayılanı korumanız önerilir · Hariç Tutulan Alanlar · Hariç Tutulan IP'ler · Yalnızca Meta Veri · Yalnızca Rota

</details>

<a id="panel-template-60"></a>
<details>
<summary>form/stream/external_proxy.html</summary>

[web/html/form/stream/external_proxy.html](web/html/form/stream/external_proxy.html)

Sunucu · Hiçbiri · Harici Proxy · Bağlantı noktası · Aynı · TLS'yu zorla · Açıklama

</details>

<a id="panel-template-61"></a>
<details>
<summary>form/stream/stream_finalmask.html</summary>

[web/html/form/stream/stream_finalmask.html](web/html/form/stream/stream_finalmask.html)

Müşteriler · Rastgele · Müşteri · Dizi · ikili veri · Brutal indirme hızı · Brutal yükleme hızı · Tıkanıklık · Özel Tablo · Özel Tablolar · Hata ayıklama · Gecikme · Gecikme (ms) · MTU Dis Yolunu Devre Dışı Bırak · Brutal zorunlu · Parça · Başlık Özel · Başlık DNS · Başlık DTLS 1.2 · Başlık SRTP · Başlık uTP · Başlık WeChat Videosu · Başlık WireGuard · Atlama Aralığı (lar) · Atlama Limanları · Bağlantı Penceresini Başlat · Akışı Başlat Penceresi · Hayatta Kalma Dönem(ler)i · Uzunluk · Maksimum Bağlantı Penceresi · Maksimum Boşta Kalma Zaman Aşımı (s) · Maksimum Gelen Akışlar · Maksimum Bölünme · Maksimum Akış Penceresi · mKCP Orijinal · Gürültü · Şifre gizleme · Paket · Paketler · Maksimum Dolgu · Dolgu Min. · QUIC Parametreleri · Rand Aralığı · Sunucular · Dize · TCP Maskeler · UDP Atlama · UDP Maskeler · 0 = varsayılan · Alan Adları · Alan Adı · Sunucu · Tür · Şifre · Sıfırla

</details>

<a id="panel-template-62"></a>
<details>
<summary>form/stream/stream_grpc.html</summary>

[web/html/form/stream/stream_grpc.html](web/html/form/stream/stream_grpc.html)

Yetki · Çoklu Mod · Hizmet adı

</details>

<a id="panel-template-63"></a>
<details>
<summary>form/stream/stream_httpupgrade.html</summary>

[web/html/form/stream/stream_httpupgrade.html](web/html/form/stream/stream_httpupgrade.html)

Sunucu · Ad · Değer · İstek Başlığı · Yol

</details>

<a id="panel-template-64"></a>
<details>
<summary>form/stream/stream_hysteria.html</summary>

[web/html/form/stream/stream_hysteria.html](web/html/form/stream/stream_hysteria.html)

Dizin · Sabit Dize · İsteğe bağlı Salamander parolası. Gizlemeyi devre dışı bırakmak için boş bırakın. · Güvensiz TLS bağlantısına izin ver · Maskeli Balo · Yanıt Gövdesi · Ters Proxy · Ana bilgisayarı yeniden yaz · Statik Dosyalar · HTTP durum kodu · Tür · UDP boşta kalma zaman aşımı (saniye) · Yukarı Akış URL'si · Ad · Değer · İstek Başlığı · Şifre

</details>

<a id="panel-template-65"></a>
<details>
<summary>form/stream/stream_kcp.html</summary>

[web/html/form/stream/stream_kcp.html](web/html/form/stream/stream_kcp.html)

CWND Çarpanı · Aşağı bağlantı (MB/s) · Maksimum Gönderim Aralığı · Yukarı Bağlantı (MB/s)

</details>

<a id="panel-template-66"></a>
<details>
<summary>form/stream/stream_settings.html</summary>

[web/html/form/stream/stream_settings.html](web/html/form/stream/stream_settings.html)

Bu aktarım seçilen protokol tarafından desteklenmiyor. Çalışan yapılandırmayı değiştirmek için uyumlu bir aktarım seçin. · İletim

</details>

<a id="panel-template-67"></a>
<details>
<summary>form/stream/stream_sockopt.html</summary>

[web/html/form/stream/stream_sockopt.html](web/html/form/stream/stream_sockopt.html)

Arayüz Adı · TCP canlı tutma boşta kalma (saniye) · TCP canlı tutma aralığı (saniye) · TCP onaylanmamış veri zaman aşımı (milisaniye) · Çevirici Proxy'si · Kapalı · Nüfuz etmek · Yönlendir · Rota İşareti · TCP Tıkanıklık · TCP Maksimum Segment · Yalnızca V6 · Alan Adı Stratejisi

</details>

<a id="panel-template-68"></a>
<details>
<summary>form/stream/stream_tcp.html</summary>

[web/html/form/stream/stream_tcp.html](web/html/form/stream/stream_tcp.html)

Kandırma · Ad · İstek · Yanıt · Değer · Yöntem · Yol · İstek Başlığı · Yanıt Başlığı · Durum · Durum Açıklaması · Sürüm

</details>

<a id="panel-template-69"></a>
<details>
<summary>form/stream/stream_ws.html</summary>

[web/html/form/stream/stream_ws.html](web/html/form/stream/stream_ws.html)

Sunucu · Ad · Değer · İstek Başlığı · Kalp Atışı Dönemi · Yol

</details>

<a id="panel-template-70"></a>
<details>
<summary>form/stream/stream_xhttp.html</summary>

[web/html/form/stream/stream_xhttp.html](web/html/form/stream/stream_xhttp.html)

Sunucu · Ad · Değer · İstek Başlığı · İndirme Ayarları · İndirme yönünü ayrı bir taşıma üzerinden çekmek için isteğe bağlı JSON akış ayarları. Boş bırakılırsa her iki yön de bu taşımayı kullanır. · Geçersiz JSON, gelen bağlantı kaydedilemez: · stream-one modu İndirme Ayarlarına izin vermez. Alanı temizleyin ya da başka bir mod seçin. · Burada host adlı bir başlık kullanılamaz. Yukarıdaki Host alanını kullanın. · gRPC Başlığı Yok · Dolgu yarım kapatılamaz. Aralığın iki ucu da 0 üzerinde olmalı, ya da alanı boş bırakın. · En Az Gönderim Aralığı (ms) · En Büyük Başlık Boyutu (Bayt) · Bu değer negatif olamaz. Çekirdeğin karar vermesi için 0 bırakın. · Bu yerleşim yalnızca packet-up modunda çalışır ve mod değişti. Kaydetmek için temizleyin. · Burada yalnızca body, header ve cookie desteklenir. · GET yalnızca packet-up modunda çalışır. Başka bir yöntem seçin ya da modu değiştirin. · XMUX · Azami Yeniden Kullanım · Azami bağlantı ve azami eşzamanlılık birbirinin alternatifidir. Birini ayarlayın, diğerini 0 bırakın. · Keep-Alive Süresi (sn) · Bağlantı Başına İstek · Azami Bağ. Ömrü (sn) · Azami Eşzamanlılık · Azami Bağlantı · vücut · Varsayılan (body) · Varsayılan (POST) · Varsayılan (path) · Varsayılan (queryInHeader) · Varsayılan (repeat-x) · GET (yalnızca packet-up) · Maksimum Arabelleğe Alınmış Yükleme · Maksimum Yükleme Boyutu (Bayt) · Mod · SSE Başlığı yok · Bayt Doldurma · Dolgu Başlığı · Dolgu Tuşu · Dolgu Yöntemi · Obfs Modunun Doldurulması · Dolgu Yerleştirme · Sıra Anahtarı · Sıra Yerleştirme · Oturum Anahtarı · Oturum Yerleştirme · Akış Sunucusu · Uplink Parça Boyutu · Yukarı Bağlantı Veri Anahtarı · Uplink Veri Yerleştirme · Yukarı Bağlantı HTTP Yöntemi · 0 (sınırsız) · x_data · x_session · maxHeaderBytes'ın geçersiz negatif değeri · Yol · Sıfırla

</details>

<a id="panel-template-71"></a>
<details>
<summary>form/tls_settings.html</summary>

[web/html/form/tls_settings.html](web/html/form/tls_settings.html)

Dijital Sertifika · Hiçbiri · Temizle · Dosya İçeriği · Dosya Yolu · Özel Anahtar · Genel Anahtar · Panelden Sertifikayı Ayarla · Sertifika · Otomatik · Zincir Oluştur · Şifre Süitleri · Sistem Kökünü Devre Dışı Bırak · ECH zorunlu sorgu · Yeni ECH Sertifikasını Alın · Min/Max Sürümü · Tek Seferlik Yükleme · Bilinmeyen SNI Reddet · Sunucu Adı Gösterimi · Oturumun Devam Etmesi · Kullanım Seçeneği · Süresi doldu · Kendinden imzalı · Güvenlik

</details>

<a id="panel-template-72"></a>
<details>
<summary>groups.html</summary>

[web/html/groups.html](web/html/groups.html)

Sil · Devre Dışı · Düzenle · Gelenler · Grup ekle · Grup değişiklikleri tüm üyelerine uygulanır. Yeni gelen bağlantıları kullanmadan önce bir gruba ekleyin. · Kullanıcılar · Kullanılabilir grup yok. Önce gelen bağlantıları bir gruba ekleyin. · Gruplar · Ad · Bir şeyler yanlış gitti

</details>

<a id="panel-template-73"></a>
<details>
<summary>inbounds.html</summary>

[web/html/inbounds.html](web/html/inbounds.html)

İptal · Müşteriler · Kapat · Onayla · Kopyalandı · Kopyala · Oluştur · Sil · Bitti · Bitmek Üzere · Devre Dışı · Düzenle · Daha Fazla Bilgi · Yükleniyor... · Gelenler · Veri yok. · Hiçbiri · Çevrimiçi · Süresi doldu · Gelen Ekle · toplam · Tüm Zamanların Toplam Kullanımı · Otomatik yenileme · Aralık · Temizle · Klonla · Bu gelenin tüm ayarları, Port, Dinleme IP ve Müşteriler hariç, klona uygulanacaktır. · Geleni Sil · Geleni silmek istediğinizden emin misiniz? · Etkin · Adres · Süre · Tüm URL'leri Dışa Aktar · Geleni Dışa Aktar · Genel Eylemler · Sağlıklı · İçe Aktar · Bir Gelen İçe Aktar · Gelen · Toplam Gelen · Gelenin Verileri · Geleni Düzenle · Sınırsız · Menü · Trafik Sıfırlama · Tüm Gelen Trafiğini Sıfırla · Tüm gelenlerin trafiğini sıfırlamak istediğinizden emin misiniz? · Trafiği Sıfırla · Trafiği sıfırlamak istediğinizden emin misiniz? · gelen(ler) seçildi · Bu protokolün öncelikle VPN arka ucunun ayarlanması gerekiyor. Çekirdek Ayarları'nı açın ve Kurulumu Başlat'ı çalıştırın, ardından gelenleri yeniden oluşturun. · Bu protokolün çekirdeği bu sunucuda yüklü değil; o zamandan beri ya hiç kurulmadı ya da kaldırılmadı. Çekirdek Ayarları'nı açın ve yükleyin, ardından gelenleri yeniden oluşturun. Bu protokolün mevcut bir girişi yine de kapatılabilir veya silinebilir. · Çekirdek Ayarlarını Aç · VPN arka ucu kurulmadı · Toplam Gönderilen/Alınan · Toplam Kullanım · Trafik · GRE, IP 47 protokolüdür ve bağlantı noktası yoktur · Eski gelen değişiklik UI · OpenVPN istemci yapılandırması (.ovpn) · Tüm yöneticiler için eski gelen ekleme/düzenleme iletişim kutusunu kullanın. Bu tercihi değiştirmek sayfayı yeniden yükler. · Geçersiz bağlantı noktası (1-65535 olmalıdır) · Geçersiz TCP bağlantı noktası (1-65535 olmalıdır) · Geçersiz UDP bağlantı noktası (1-65535 olmalıdır) · OpenVPN sertifikası gerekli; kaydetmeden önce bir sertifika oluşturun · OpenVPN en az birinin TCP/UDP'nin etkin olmasını gerektirir · Kullanılabilir · Abonelik · Aşağı · İlk · Yukarı · QR Kod · Kalan · Sıfırla · Ara · Bir daha gösterme · Bu bağlantı güvenli değil. Verilerin korunması için TLS etkinleştirilene kadar hassas bilgiler girmekten kaçının. · Güvenlik Uyarısı · Güncelle

</details>

<a id="panel-template-74"></a>
<details>
<summary>index.html</summary>

[web/html/index.html](web/html/index.html)

Tümü · İptal · Müşteriler · Kapat · Onayla · Devre Dışı · Düzenle · Yükleniyor... · Genel Bakış · Yönet · Çevrimiçi · Tümünü kontrol edin · Çekirdekler · Hata · Boşta (gelen yok) · Yüklü değil · Çalışıyor · Durduruldu · Tümünün işaretini kaldırın · Bilgi · Toplam kullanıcı · Yedek · Tarih · Yedek dosyası adının bölümlerini seçin. Son ad önizlemede görünür. · Alan adı · Panel adı · Dosya adı · Saat · Yedek dosya adı · Veritabanı Yedekleme & Geri Yükleme · Güncellemeyi Denetle · Yapılandırma · Bağlantı İstatistikleri · İşlemci · İşlemler · Ekle · Takma ad · a-z 0-9 _ - · Sil · Bu özel geo kaynağını silinsin mi? · Şimdi güncelle · Yönlendirme (ext:…) · Son güncelleme · Özel geo ekle · Özel geo düzenle · Kaydet · Yönlendirme kurallarında değer sütununu ext:dosya.dat:etiket olarak kullanın (etiketi değiştirin). · Özel GeoSite / GeoIP · Tür · URL · Takma ad yalnızca küçük harf, rakam, - ve _ içerebilir · URL http:// veya https:// ile başlamalıdır · Kurulum devam ediyor, lütfen bu sayfayı yenilemeyin · İndirme · Kuruldu TCP · Yedekle · Panel yedeğini .zip dosyası olarak indirin. · Otomatik olarak güncelle · Bu dosyaları günde bir kez yenileyin. Bırakıldığında çalışmaya devam ederler, ancak yönlendirme kurallarınızın adlandırdığı kategoriler yavaş yavaş beklediğinizle eşleşmeyi bırakır. · Yönlendirme kuralları bu veritabanlarına dayanır. En güncel veriler için buradan yenileyin. Kurulu olmayanlar, bir kural ilk kez ihtiyaç duyduğunda otomatik olarak indirilir. · Yüklü · Xray yeniden başlatılıyor · Güncel · Güncelleme tamamlanmadı · Başlangıç · Geofile'ı gerçekten güncellemek istiyor musunuz? · Bu işlem #filename# dosyasını güncelleyecektir. · Coğrafi dosyalar · Tümünü güncelle · Bu, tüm dosyaları güncelleyecektir. · Geri Yükle · Geri yüklemek için bir .zip panel yedeği seçin. · Veritabanı başarıyla içe aktarıldı · Bu, mevcut verileri yüklenen 3x-ui yedeklemeyle değiştirir. Bu panelin adresi ve sertifikası aynı kalır ancak hesapları ve gelenleri değiştirilir ve içe aktarılan panelin kullanıcı adı ve şifresiyle oturum açacaksınız. Devam etmek? · 3x kullanıcı arayüzü yedekleme veritabanından gelenleri, istemcileri ve trafiği getirin. Bu panelin portu, yolu ve sertifikası tutulur; içe aktarılan panelin kullanıcı adı ile oturum açarsınız. · 3x-ui'den içe aktar · IP adresleri · Canlı Günlük · Günlükler · Manuel Güncelleme · Panelin bulduğu yapı yerine kendi sağladığınız yapıyı yükleyin. Her iki durumda da her iki sürümü de görebilir ve herhangi bir şey değiştirilmeden önce onaylayabilirsiniz. · RAM · Çalışma Süresi · Genel hız · Panel Konumu · Konum bilgisi alınırken hata oluştu · Panel Çalışma Süresi · Alınan · Yeniden Başlat · Geri yükle · Gönderilen · Sunucu Çalışma Süresi · Durdur · Depolama · Takas · Sistem durumu · IP görünürlüğünü değiştir · UDP soketleri · Yeni sürüm mevcut: · Güncellemeyi İptal Et · İptal ediliyor... · İkili dosya kontrol ediliyor · Şu sürümün veritabanı kopyası · Panel yeniden başlatıldı ve şu anda şu sürümü çalıştırıyor · Şu sürümden güncellendi · Güncelleme tamamlandı · Eski bir yapıya geri dönmek sorunlara neden olabilir: ayarlar ve veritabanı daha yeni sürüm tarafından zaten taşınmış olabilir ve eski panel bunları nasıl okuyacağını bilmiyor olabilir. Swap işleminden önce veritabanının yedeği alınır. · Devam etmek için yüklediğiniz sürümü yazın: · %FROM%, eski %TO% ile değiştirilsin mi? · Yine de sürüm düşür · Bu bir sürüm düşürmedir · İndiriliyor · Dosyadan güncelleme · Bu bilgisayardaki bir ikili dosyayı seçin. Tarayıcınız bunu panele yükler. · URL'den güncelleme · Bir adres verin ve panel bunu sunucudan kendisi indirsin. Sunucu dosyaya ulaşabildiğinde ancak dosyayı yükleyemediğinizde bunu kullanın. · Panel bunu kendisi indirir, dolayısıyla adresin sunucudan ulaşılabilir olması gerekir. vpn-ui ikili dosyasına doğrudan bağlantı verin, bununla ilgili bir sayfaya değil. · Yükleme · Çalışan ikili dosyayı değiştirir ve paneli yeniden başlatır. · Güncelleme mevcut · Bu sürüm hiçbir not göndermiyor. · Şimdi Güncelle · Sürüm notları · Yeniden başlatılıyor · Bu ikili, panelin halihazırda çalışmakta olduğu sürümle aynıdır. · Yüklendi, onay bekleniyor · Güncelleniyor. Panel yeniden başlatılıyor, bu yüzden bu sayfayı birazdan yeniden yükleyin. · Bu ikili programın sürümü, çalışan sürümle karşılaştırılamadı. · Yükleniyor · konteyner · Hayır · Evet · Sanallaştırılmış · VPN Hizmetleri · Bu panel, ikili dosyaya paketlenmiş, sabitlenmiş, yamalı bir Xray çekirdeği gönderir. Çekirdek sürümün değiştirilmesine veya güncellenmesine izin verilmez. · Xray Çekirdek Kilitli · Xray çalıştırılırken bir hata oluştu · Xray · Bilinmiyor · Sürüm · Dikkatli seçin, eski sürümler mevcut yapılandırmalarla uyumlu olmayabilir. · Xray sürümünü gerçekten değiştirmek istiyor musunuz? · Bu işlem Xray sürümünü #version# olarak değiştirecektir. · Engellendi · Kapat ve bir daha gösterme · CPU Geçmişi · Örnekleme aralığı: {{ .Seconds }} saniye; {{ .Points }} veri noktaları. · Hata ayıklama · Doğrudan · Bu dağıtım önerilen dağıtım hedeflerinin dışında. Bazı protokollerin gerektirdiği ana bilgisayar paketleri veya çekirdek modülleri kullanılamayabilir. · Filtre: · Çekirdek · Uyarı · vekil · Hedef dağılımlar · Desteklenmeyen dağıtım · Kullanılabilir · Trafik Bakiyesi · Sınırsız · Kullanılan · Erişim Günlüğü · Bir daha gösterme · Bu bağlantı güvenli değil. Verilerin korunması için TLS etkinleştirilene kadar hassas bilgiler girmekten kaçının. · Güvenlik Uyarısı

</details>

<a id="panel-template-75"></a>
<details>
<summary>login.html</summary>

[web/html/login.html](web/html/login.html)

Giriş Yap · Panel Ayarları · Merhaba · Parolayı gizle · Parolayı göster · Hoş Geldiniz · Girişi tamamlamak için kimlik doğrulama uygulamanızdaki kodu girin. · Dil · Şifre · Kod · Kullanıcı Adı

</details>

<a id="panel-template-76"></a>
<details>
<summary>modals/account_info_modal.html</summary>

[web/html/modals/account_info_modal.html](web/html/modals/account_info_modal.html)

Kopyala · Devre Dışı · İndir · Etkin · Daha Fazla Bilgi · Gelenler · Çevrimiçi · Değiştiren · Dondurulmuş · Hesap Bilgileri · Gelen bağlantıya atanan kullanım · Otomatik yenileme · Önceki olaylar · Kayıtlı olay yok. Kayıt başlamadan önceki değişiklikler kullanılamaz. · Hesap güncellendi · IP Limiti · Son yenileme · İndirme ve yükleme hızı (~10 saniye) · Gelen yok · Bu protokol için teslim edilecek bir şey yok. · Toplam Trafik · İstemci yenilendi. · GRE, abonelik kapsamına dahil değildir. · gün · Süresi doluyor · gelenler · Asla · Sınırsız · Telegram sohbet kimliği · Gelen bağlantısı bilinmeyen kullanım · Bu kullanım hesap toplamına zaten dahildir. Gelen bağlantısı bilinmiyor; atanan bağlantı kullanımına yalnızca bir kez ekleyin. · Oluşturuldu · PDF'yi Dışa Aktar · TXT'yi Dışa Aktar · Protokol · Günlükler · Uzaktan ID · Süresi doldu · Abonelik · Adres · Şifre · İletim · Kullanıcı Adı

</details>

<a id="panel-template-77"></a>
<details>
<summary>modals/admin_modal.html</summary>

[web/html/modals/admin_modal.html](web/html/modals/admin_modal.html)

Kapat · Devre Dışı · Etkin · İstemci etkinliği · Çekirdek Ayarlarına Erişim · Gelenlere Erişim · Genel Bakışa İzin Ver · Panel Ayarlarına Erişim · Xray Yapılandırmalarına Erişim · Toplu İşlem · Müşteri Oluşturma · Gelen Oluşturma · Özel izinler · Müşteri Silme · Gelen Silme · Müşteri Düzenleme · Gelen Düzenleme · İstemci hesaplarını dondurmaya izin ver · Önce etkin bir panel sahibini koruyun veya başka bir süper yönetici atayın. · Düğümleri ve konumları yönet · Yönetime Genel Bakış · Bayileri Yönet · Takma Ad · Panel sahibi, süper yönetici izinleri olmadan da yöneticileri ve rolleri yönetebilir. · Şifre · Mevcut şifreyi korumak için boş bırakın · İzinler · İzinler bu rolden devralınır ve rol değiştiğinde güncellenir. · Rol adı · Tümünü seç · Süper Yönetici · Tüm izinler etkindir. Korumalı işlemler yalnızca panel sahibine açıktır. · Kullanıcı Adı · Grupları görüntüle · Yöneticinin gruplarını seçin. Gelen bağlantılara erişim bu gruplardan otomatik belirlenir. İzinler yapılabilecek işlemleri ayrıca kontrol eder. · Grup oluştur · Grupları sil · Grupları düzenle · Kullanılabilir grup yok. Önce gelen bağlantıları bir gruba ekleyin. · Gruplar · Emin misiniz

</details>

<a id="panel-template-78"></a>
<details>
<summary>modals/awg_config_modal.html</summary>

[web/html/modals/awg_config_modal.html](web/html/modals/awg_config_modal.html)

Kopyalandı · Kopyala · İndir · AmneziaWG Yapılandırması · Bu hesap için henüz AmneziaWG yapılandırması mevcut değil.

</details>

<a id="panel-template-79"></a>
<details>
<summary>modals/client_bulk_modal.html</summary>

[web/html/modals/client_bulk_modal.html](web/html/modals/client_bulk_modal.html)

Müşteriler · Kapat · Yorum · Müşteri Sayısı · İlk Kullanımdan Sonra Başlat · Süre · İlk · Son · Yöntem · Sonek · Önek · Gruptaki her hesaba eklendi. · Sunucu, her hesaba kendi kimlik bilgilerini basar. Müşteri listesinden bunları birer birer değiştirin. · Gelenler sekmesinden en az bir gelen seçin. · Saat, kaydettiğinizde değil, ilk bağlandıklarında başlar. · Gelenler · alındı · Bu adlardan biri zaten bir hesaba ait. Bir e-postanın her gelen için benzersiz olması gerekir, böylece sunucu tüm grubu reddeder. · Bu grup hiçbir şey yaratmaz. Sayımı veya ilk ve son sayıları kontrol edin. · daha fazlası · Toplam Trafik · Sekiz x karakteri, her hesaba oluşturulduğunda verilen rastgele adı temsil eder. · Bu döngüde trafik sıfırlanır. 0 kapatır. · Her seferinde yenile · Bir müşteri aynı anda iki l2tp, pptp veya ikev2 geleninde bulunamaz. Bu protokoller, girişin hangi gelene ait olduğunu bildirmeyen tek bir servisi paylaşır, bu yüzden müşteriye her zaman id değeri küçük olan gelen hizmet verir. · Tümünü seç · gün · Süresi doluyor · Asla · Sınırsız · Kimlik · Önizleme · Telegram sohbet kimliği · Bağlantılı değil · Bir süre kullan · Bir tarih seçin · 0 = süresiz · 0 = sınırsız (birim: GB) · Grup değişiklikleri tüm üyelerine uygulanır. Yeni gelen bağlantıları kullanmadan önce bir gruba ekleyin. · Kullanılabilir grup yok. Önce gelen bağlantıları bir gruba ekleyin. · Gruplar · Toplam Akış · Önek+Sayı+Sonek · Rastgele · Rastgele+Önek · Rastgele+Önek+Sayı · Rastgele+Önek+Sayı+Sonek · GB başına gün · Emin misiniz

</details>

<a id="panel-template-80"></a>
<details>
<summary>modals/client_membership_modal.html</summary>

[web/html/modals/client_membership_modal.html](web/html/modals/client_membership_modal.html)

İptal · Kapat · Yorum · Eşik sonrası indirme · Adil kullanım için sınırsız paket, pozitif bir eşik ve indirme ile yükleme hızları gerekir. · Abonelik sayfasında adil kullanımı göster · Dönemde eşik aşılana kadar normal hız sınırları geçerlidir. Ardından her yönde daha düşük sınır uygulanır. · Trafik eşiği · Adil kullanım · Sınırsız veri · Eşik sonrası yükleme · Bağlantı etkinliğini kaydet · Bu istemci yerel Xray kullanırken kaynak IP adreslerini ve görülebilen hedef alan adlarını kaydet. · İlk Kullanımdan Sonra Başlat · Süre · Müşteri Ekle · Bu hesabın süresi zaten dolmuş. Yeni bir son tarih vermek için yeni bir gün sayısı girin; alana dokunmazsanız eski tarih korunur. · Yetkilendirme · Otomatik yenileme · Kaydettikten sonra kota dolduğunda veya geçerlilik süresi bittiğinde abonelik otomatik yenilenir. · Otomatik yenileme sınırı · 0 sınırsız otomatik yenilemeye izin verir · Mevcut paketin kotasını veya süresini kullanmak için ilgili alanı boş bırakın. Sınır olmaması için 0 girin. · Kalan yenilemeler · Başarılı yenileme sayacını sıfırla · Kullanılan yenilemeler · Bunlardan birini değiştirmek, abone yapılandırmasını güncelleyene kadar hesabın onu kullanan her gelen girişteki günlüğünü kapatır. · Kimlik Bilgileri · Hesap başına bir set, kendisine hizmet veren her gelen kişi tarafından paylaşılır. Bir alan yalnızca yanında listelenen protokoller tarafından kullanılır. · Saat, kaydettiğinizde değil, ilk bağlandıklarında başlar. · Müşteriyi Düzenle · Kapalı, her gelen girişte hesabı aynı anda askıya alır. · Gelenler · Cihaz limiti · Cihaz limiti yalnızca gelenin limitinden küçük olabilir. Daha büyük bir sayı gelenin değerine indirilir, çünkü her hesabın adresleri o büyüklükte bir blok halinde ayrılır. · Bu hesabın aynı anda kullanabileceği cihaz sayısı. Boş bırakılırsa geleni izler. · İndirme limiti · Gelenden devralır · IP limiti · Eş zamanlı kaynak adresi sayısı. 0 geleni izler. · 0 = sınırsız, yani hız sınırı olan bir gelende bu hesap sınırdan muaf olur. Geleni izlemesi için boş bırakın. Hesap birden çok gelende ise en kısıtlayıcı limit uygulanır. KB/s ve MB/s saniyede bayt (1024 tabanlı); Mbps saniyede megabit anlamına gelir. · Sınırlar yalnızca bunları destekleyen seçili protokollere uygulanır. IP sınırı aynı NAT arkasındaki cihazları değil, eşzamanlı kaynak adreslerini sayar. · Yükleme limiti · Buradaki kutuların hepsi varsayılan olarak boştur, yani bu hesap bağlı olduğu gelenlerin ayarını izler. Yalnızca bu hesap için geleni geçersiz kılmak isterseniz birini doldurun. · Naive kullanıcı adı · Gelen yok · Hesap kimlik bilgilerini, kotasını ve kullanım geçmişini korur, ancak onu sunan hiçbir gelen bağlantı yok: biri seçilene kadar bağlanamaz. · Yeniden oluştur · Paket süresi (gün) · Bu döngüde trafik sıfırlanır. 0 kapatır. · Her seferinde yenile · Bir müşteri aynı anda iki l2tp, pptp veya ikev2 geleninde bulunamaz. Bu protokoller, girişin hangi gelene ait olduğunu bildirmeyen tek bir servisi paylaşır, bu yüzden müşteriye her zaman id değeri küçük olan gelen hizmet verir. · Gizli · Tümünü seç · Bir 2022-blake3 gelen bağlantısı, üyelik başına üretilen kendi anahtarını tutar ve yukarıdaki parolayı kullanmaz. Müşteriye doğrusunu vermek için yapılandırmasını veya QR kodunu açın. · Parola, shadowsocks-2022 girişinin gerektirdiği anahtar uzunluğunun base64'üdür. Diğer tüm protokoller onu sıradan bir dize olarak kabul eder. · gün · Süresi doldu · Süresi doluyor · gelenler · Sol · Ay · Asla · Yeni istemci · Siz yazdıkça doldurulur. · Sınırsız · Kullanılan · Yıl · Kimlik · Limitler · Bağlı · Telegram bağlantısı · Bağlantı adresi kopyalandı · Bağlantı adresini kopyala · Alandaki bağlantı adresini seçip kopyalayın · Telegram bağlantısını kes · Bağlı değil · Yeni bağlantı oluştur · Telegram sohbet kimliği · Bağlantının son geçerlilik tarihi · Bağlantılı değil · Telegram durumunu yenile · seçilen herhangi bir gelen tarafından kullanılmıyor · Bir süre kullan · Bir tarih seçin · UUID · VPN kullanıcı adı · 0 = süresiz · 0 = sınırsız (birim: GB) · Grup değişiklikleri tüm üyelerine uygulanır. Yeni gelen bağlantıları kullanmadan önce bir gruba ekleyin. · Kullanılabilir grup yok. Önce gelen bağlantıları bir gruba ekleyin. · Gruplar · E-posta · Etkin · Trafiği Sıfırla · Trafiği sıfırlamak istediğinizden emin misiniz? · Toplam Akış · GB başına gün · Reklam Etiketi · SADECE bu hesap icin bir etiket ayarlamak, TUM gelen baglantiyi Telegram ara proxy roleleri uzerine tasir. Bu gelen baglantidaki diger tum hesaplar da dogrudan bu sunucudan cikar ve Xray yonlendirme kurallariniz hicbirine uygulanmaz. Yonlendirmeyi geri almak icin buradaki tum hesaplarin etiketini kaldirin. · @MTProxybot tarafindan verilen bir etiketle sponsorlu bir kanali tanitin. Etkinlestirmeden once uyariyi okuyun: bu gelen baglantidaki tum hesaplar icin Xray yonlendirmesini kapatir. · @MTProxybot tarafindan verilen 32 onaltilik karakter · Şifre · Kaydet · Abonelik Kimliği · Emin misiniz

</details>

<a id="panel-template-81"></a>
<details>
<summary>modals/dns_presets_modal.html</summary>

[web/html/modals/dns_presets_modal.html](web/html/modals/dns_presets_modal.html)

Yükle · Aile

</details>

<a id="panel-template-82"></a>
<details>
<summary>modals/gre_config_modal.html</summary>

[web/html/modals/gre_config_modal.html](web/html/modals/gre_config_modal.html)

Kopyalandı · Devre Dışı · Yönlendiricinin genel IPv4 adresi · Bu müşterinin yönlendiricisinin genel IPv4 adresini girin. Dinamik adres için boş bırakın. Yapılandırmaları yeniden oluşturmak için kaydedin. · .txt dosyasını indirin · Ağ Geçidi (varsayılan rota) · Giden formu, kutu kutu · Linux kurulumu (kopyalamak için tıklayın) · MikroTik RouterOS kurulumu (kopyalamak için tıklayın) · Sunucu adresi ("uzaktan") · Onların tünel adresi · Henüz GRE eş yuvası yok. İstemci hesabını düzenleyin, yönlendiricinin genel IP'sini girin veya dinamik adres için boş bırakın ve ardından kaydedin. · Bu gelen girişi giden olarak kullan · bu hesabın bloğundan bir /32, bir /30 çifti değil · FOU Kapsülleme · FOU Limanı · GRE Kurulumu · IKE Sürümü · IPsec yerel kimliği · IPsec isteğe bağlı: hem şifreli hem de çıplak GRE kabul edilir. · IPsec Ön Paylaşımlı Anahtar · IPsec uzak kimliği · IPsec gerekli: Bu müşteriden gelen çıplak GRE kaldırılacak. · boş bırak · boş bırakın, her iki taraf da aynı değeri elde eder · tek bağlantılı bir ana bilgisayarda boş bırakın · Yerel Adres · dış TTL her taraftadır ve eşleşmesi gerekmez · Eş Tüneli Adresi · Sunucu Adresi · BU panelin sunduğu kimlik · Uzak sunucunun genel adresi bu hesabın Eş IP alanına aittir. Yalnızca dinamik ham GRE için her iki adresi de boş bırakın; FOU sabitlenmiş bir eş gerektirir. · bu gelen, eşten gelen herhangi bir kimliği kabul eder · bu gelen ikisini de kabul eder, yani her iki işte de açık veya kapalı · bu gelen, çıplak GRE bekliyor · bu gelen bu eş için FOU kullanmıyor · bu gelen IKEv2 gerektirir · bu gelenin etkin MTU'su · bu panel, uzak taraf ona ulaştığında · bu eş yuvası UDP'ye sabitlenir ve sarılır · Tünel Adresi · Şifrelenmemiş: Bu tünel açık metin taşır. · Kaydet

</details>

<a id="panel-template-83"></a>
<details>
<summary>modals/inbound_info_modal.html</summary>

[web/html/modals/inbound_info_modal.html](web/html/modals/inbound_info_modal.html)

Yorum · Kopyalandı · Kopyala · Bitti · Devre Dışı · Alan Adı · İndir · Etkin · Şifreleme · Sunucu · Son çevrimiçi · Hiçbiri · Gün · Dondurulmuş · Harici Proxy · Akış · IP Limiti · IP Günlüğü · Günlüğü Temizle · Adres · Müşteri · Oluşturuldu · Hedef Port · Detaylar · E-posta · Süre · Ağ · Bağlantı noktası · Hedef Adres · Toplam Akış · Güncellendi · Yapılandırma · URL · Json Bağlantısı · Hayatta Kal · Mod · Çekirdek Ayarı Yok · Abonelik Bağlantısı · Abonelik URL · Telegram Sohbet Kimliği · IP'ler yüklenirken hata oluştu · Bağlantı · Kimlik Doğrulama · İzin Verilen IP'ler · Ön Paylaşılan Anahtar · Genel Anahtar · Gizli Anahtar · Şifre · Yol · Protokol · Kalan · Güvenlik · Durum · İletim · Kullanım · Kullanıcı Adı

</details>

<a id="panel-template-84"></a>
<details>
<summary>modals/inbound_modal.html</summary>

[web/html/modals/inbound_modal.html](web/html/modals/inbound_modal.html)

İptal · Kapat · Süre · Erişim sınırları · CA, sunucu sertifikası ve sunucu anahtarı yollarının tümü gereklidir · CA sertifikası ve sunucu sertifikası gerekli · TCP, UDP veya her ikisini birden etkinleştirin · Harici Proxy · Kimlik · Dinleyici · Ağ · Politika · bağlantı noktası 1 ile 65535 arasında olmalıdır · PSK modunun önceden paylaşılan bir anahtara ihtiyacı var · Toplam Trafik · Güvenlik · bu protokol sunucu sertifikası ve anahtarı olmadan başlamayacaktır · Ayarlar · Koklama · TCP bağlantı noktası 1 ile 65535 arasında olmalıdır · TLS-Crypt açık olduğundan anahtarı gerekli · TLS-Crypt açık olduğundan anahtar yolu gerekli · Taşıma · UDP bağlantı noktası 1 ile 65535 arasında olmalıdır · Bu XHTTP kombinasyonu, çekirdeğin tamamen reddettiği bir kombinasyon · Hiçbir şey bunu engellemiyor. · En az bir şifre seçilmelidir · Clash ve mihomo istemcileri bu gelen aramayı alamayacak · Yine de oluştur · Bağlantı noktası 1 ile 65535 arasında bir tam sayı olmalıdır · Kendinden imzalı sertifika — IKEv2 istemci uyarısı · Kendinden imzalı sertifika — Windows SSTP uyarısı · Yerleşik Windows SSTP istemcisi, CA'yı makinenin Güvenilen Kök Sertifika Yetkilileri deposuna aktarmadığınız VE kayıt defterinde NoCertRetainedCheck=1 ayarlamadığınız sürece, kendinden imzalı sertifikaları reddeder. Yerel Windows istemcisinde 'sertifikayı yoksay' seçeneği yoktur. Gerçek kullanıcılar için, bir ana bilgisayar adına bağlı CA imzalı bir sertifikayı tercih edin. Yine de kendinden imzalı bir sertifika oluşturulsun mu? · Yerel Windows/iOS/Android IKEv2 istemcileri, oluşturulan CA'yı cihazın güvenilen köklerine aktarmadığınız sürece kendinden imzalı sertifikaları reddeder. Gerçek kullanıcılar için ana makine adına bağlı CA imzalı bir sertifikayı tercih edin. Yine de kendinden imzalı bir CA + sunucu sertifikası oluşturulsun mu? · Emin misiniz

</details>

<a id="panel-template-85"></a>
<details>
<summary>modals/membership_info_modal.html</summary>

[web/html/modals/membership_info_modal.html](web/html/modals/membership_info_modal.html)

Kopyala · Devre Dışı · İndir · Etkin · Daha Fazla Bilgi · Çevrimdışı · Gelen bağlantıya atanan kullanım · Bu protokol için teslim edilecek bir şey yok. · Süresi doluyor · Gelen bağlantısı bilinmeyen kullanım · Bu kullanım hesap toplamına zaten dahildir. Gelen bağlantısı bilinmiyor; atanan bağlantı kullanımına yalnızca bir kez ekleyin. · PDF'yi Dışa Aktar · TXT'yi Dışa Aktar · Protokol · Uzaktan ID · Adres · Şifre · İletim · Kullanıcı Adı

</details>

<a id="panel-template-86"></a>
<details>
<summary>modals/nord_modal.html</summary>

[web/html/modals/nord_modal.html](web/html/modals/nord_modal.html)

Devre Dışı · Etkin · Giriş Yap · Çıkış Yap · Seçilen ülke için sunucu bulunamadı · NordVPN giden bağlantı eklendi · NordVPN giden bağlantı güncellendi · Erişim Jetonu · Giden Ekle · Tüm Şehirler · Şehir · Ülke · Yük · Giden Durumu · Özel Anahtar · Sunucu · Ayarlar · Sıfırla · Kaydet

</details>

<a id="panel-template-87"></a>
<details>
<summary>modals/prompt_modal.html</summary>

[web/html/modals/prompt_modal.html](web/html/modals/prompt_modal.html)

İptal · Emin misiniz

</details>

<a id="panel-template-88"></a>
<details>
<summary>modals/qrcode_modal.html</summary>

[web/html/modals/qrcode_modal.html](web/html/modals/qrcode_modal.html)

Kopyalandı · Abonelik · Ana bilgisayar için IPv4 kullan

</details>

<a id="panel-template-89"></a>
<details>
<summary>modals/representative_role_modal.html</summary>

[web/html/modals/representative_role_modal.html](web/html/modals/representative_role_modal.html)

Tüm gruplara izin ver · İzin verilen gruplar · Temsilci rolü · Tüm kullanıcılar · Oluştur · Sil · Kota dolduğunda okuma erişimini devre dışı bırak · Bayi devre dışı bırakıldığında kullanıcıların bağlantısını kes · Bayi kotası dolduğunda kullanıcıların bağlantısını kes · Kullanıcı başına maksimum trafik kotası (GB) · Maksimum kullanıcı sayısı · Kullanıcı başına minimum trafik kotası (GB) · Ad · Kendi kullanıcılar · Okuma · Kullanımı sıfırla · Aboneliği iptal et · Düzenle · Kullanıcı yönetimi izinleri

</details>

<a id="panel-template-90"></a>
<details>
<summary>modals/reseller_modal.html</summary>

[web/html/modals/reseller_modal.html](web/html/modals/reseller_modal.html)

Kapat · Düzenle · Temsilci paneli kullanmadan önce kendi doğrulayıcısını ayarlamalıdır. Bu zorunluluğun kaldırılması mevcut doğrulamayı kapatmaz. · İki adımlı doğrulamayı zorunlu kıl · İstemci etkinliği · İstemci hesaplarını dondurmaya izin ver · Kullanılabilir grup yok. Önce gelen bağlantıları bir gruba ekleyin. · Temsilcinin gruplarını seçin. Grubun gelen bağlantılarındaki değişiklikler otomatik uygulanır. Temsilci rolü atanabilecek grupları sınırlar. · Gruplar · Minimum Yükleme (GB) · Genel Bakışa İzin Ver · Genel Bakış sayfası sunucunun kendisini anlatır: çekirdek, işlemci, disk, genel IP, panel güncellemeleri. Bunların hiçbiri bayinin işi olmadığı için sayfa varsayılan olarak verilmez. Bunu açtığınızda bu bayi Genel Bakış sayfasını açabilir ve sayfa kenar çubuğunda görünür. · Yönetime Genel Bakış · Genel bakışın yalnızca okunabilir mi yoksa aynı zamanda işlev görüp görmediği. Bu kontrollerin yayınlandığı sayfa olan İzin Vermeye Genel Bakış Gerekiyor. Bunların her birinin (paneli yeniden adlandırma, Xray düğmeleri, coğrafi dosyalar) aynı zamanda satıcı rolünün taşımadığı bir izne ihtiyacı olduğunu unutmayın; bu nedenle, bu anahtar tek başına bir satıcının şu anda kullanabileceği hiçbir şeyi ortaya çıkarmaz. Bu eylemlerden birinin kendilerine ait olduğu gün hibe zaten mevcut demektir. · Etkin · Takma Ad · Şifre · Mevcut şifreyi korumak için boş bırakın · Bu bayinin bakiyesine GB ekleyin. Eklenen miktar doğrudan satabileceği trafiğe geçer. · Temsilci rolü · Tümünü seç · Trafik Bakiyesi · Bu bayinin hesap oluştururken harcadığı GB cinsinden bakiye. 10 GB'lik bir hesap oluşturmak bakiyeden 10 GB düşer. Bir hesabı silmek veya trafiğini azaltmak, yalnızca müşterinin hiç kullanmadığı kısmı geri yükler. · Sınırsız · Bakiye kontrolünü atlar. Harcama yine de sayılır, bu yüzden sonradan bir sınır açtığınızda o ana kadar sattığı her şey de hesaba katılır. · Kullanıcı Adı · Rol ekle · Henüz rol yok. Önce bir rol ekleyin. · Bir rol seçin · Bir şeyler yanlış gitti · Emin misiniz

</details>

<a id="panel-template-91"></a>
<details>
<summary>modals/ssh_config_modal.html</summary>

[web/html/modals/ssh_config_modal.html](web/html/modals/ssh_config_modal.html)

Kopyalandı · Kopyala · İndir · Bağlantı ayrıntıları · Bu hesap için henüz SSH yapılandırması mevcut değil. · Bağlantıyı paylaş (tarama veya içe aktarma) · sing-box giden · SSH Yapılandırması

</details>

<a id="panel-template-92"></a>
<details>
<summary>modals/text_modal.html</summary>

[web/html/modals/text_modal.html](web/html/modals/text_modal.html)

Kopyalandı · Kopyala

</details>

<a id="panel-template-93"></a>
<details>
<summary>modals/two_factor_modal.html</summary>

[web/html/modals/two_factor_modal.html](web/html/modals/two_factor_modal.html)

İptal · Onayla · Kopyalandı · Mevcut Şifre · 1. Bu QR kodunu doğrulama uygulamasında tarayın veya QR kodunun yanındaki token'ı kopyalayıp uygulamaya yapıştırın · 2. Uygulamadaki kodu girin · İki adımlı doğrulamayı ayarlamak için şu adımları izleyin:

</details>

<a id="panel-template-94"></a>
<details>
<summary>modals/warp_modal.html</summary>

[web/html/modals/warp_modal.html](web/html/modals/warp_modal.html)

Oluştur · Sil · Devre Dışı · Etkin · Daha Fazla Bilgi · Toplam Trafik · Özel Anahtar · Hesap Türü · Cihaz Etkinleştirildi · Cihaz ID · Cihaz Modeli · Cihaz Adı · Anahtar · Lisans Anahtarı · Rol · WARP+ Verileri · WARP/WARP+ Lisans Anahtarı · Erişim Jetonu · Hesap Bilgileri · Giden Ekle · Giden Durumu · Ayarlar · Sıfırla · Güncelle · Kullanım

</details>

<a id="panel-template-95"></a>
<details>
<summary>modals/warp_socks_modal.html</summary>

[web/html/modals/warp_socks_modal.html](web/html/modals/warp_socks_modal.html)

Kapat · Cloudflare WARP üzerinden nasıl yönlendirileceğinizi seçin: · WARP Çoraplar (Resmi WARP-CLI) · SOCKS Giden Ekle · SOCKS outbound added — Xray now routes through the local WARP proxy. · Resmi Cloudflare warp-cli'yi sunucuya yükler ve seçilen bağlantı noktasında SOCKS5 proxy modunda çalıştırır. Ardından Xray ile 127.0.0.1:&lt;port&gt; arasındaki rotaya giden bağlantıyı ekleyin. · Kur ve Bağlan · SOCKS5 Bağlantı Noktası · Yeniden yükle · Kaldırma · WARP WireGuard · Başarılı

</details>

<a id="panel-template-96"></a>
<details>
<summary>modals/wgc_config_modal.html</summary>

[web/html/modals/wgc_config_modal.html](web/html/modals/wgc_config_modal.html)

Kopyalandı · Kopyala · İndir · Bu hesap için henüz WireGuard yapılandırması mevcut değil. · WireGuard Yapılandırması

</details>

<a id="panel-template-97"></a>
<details>
<summary>modals/xray_balancer_modal.html</summary>

[web/html/modals/xray_balancer_modal.html](web/html/modals/xray_balancer_modal.html)

Kapat · Geri dönüş · En Az Yük · En Az Ping · Rastgele · Yuvarlak Robin · Seçiciler · Strateji · Yük devretme · Yedek çıkışlar · Birincil çıkış çalıştığı sürece kullanılır. Kesinti olursa en düşük gecikmeye sahip çalışan yedek çıkış seçilir. · Birincil çıkış · Ağ geçidi yük devri · Tur başına normal test sayısı · Acil durum çıkışları · Tur başına acil durum testi · Acil durum test aralığı · Normal test aralığı · Gecikme sınırı (ms) · Ana çıkış · Dakika · Saniye · Sıralı yedek çıkışlar · Etiket · Benzersiz Etiket · Emin misiniz

</details>

<a id="panel-template-98"></a>
<details>
<summary>modals/xray_dns_modal.html</summary>

[web/html/modals/xray_dns_modal.html](web/html/modals/xray_dns_modal.html)

Kapat · Onayla · Bağlantı noktası · Son Sorgu · Geri Dönüşü Atla · Önbelleği devre dışı bırak · Alan Adları · Beklenen IP'ler · Sorgu Stratejisi · Beklenmeyen IP'ler · Adres

</details>

<a id="panel-template-99"></a>
<details>
<summary>modals/xray_fakedns_modal.html</summary>

[web/html/modals/xray_fakedns_modal.html](web/html/modals/xray_fakedns_modal.html)

Kapat · Onayla · IP Havuzu Alt Ağı · Havuz Boyutu

</details>

<a id="panel-template-100"></a>
<details>
<summary>modals/xray_outbound_modal.html</summary>

[web/html/modals/xray_outbound_modal.html](web/html/modals/xray_outbound_modal.html)

Kapat · IPsec Ön Paylaşımlı Anahtar · Bağlantı başarıyla içe aktarıldı... · Yanlış Bağlantı! · XHTTP Nesnesi bir JSON nesnesi olmalıdır · Yeniden bağlanılıyor · Bağlı · Kimlik Doğrulama Grubu · Kimlik Doğrulama Modu · PPP Kimlik Doğrulaması · Dört başlığın tümünü ayarlayın ya da hiçbiri: dört paket türünü birlikte değiştirirler, dolayısıyla kısmi bir küme bunların yarısını bozar. · CA Sertifikası · CA Sertifika Yolu · İstemci Sertifikası · İstemci Sertifikası Yolu · Aşağı · Adres · Ekstra Yönergeler · Direktifler kelimesi kelimesine eklenmiştir. Buraya hiçbir zaman satır içi anahtar, tls-auth veya tls-crypt bloğu yapıştırmayın: bu alan gizli olarak değerlendirilmez, dolayısıyla gidenleri listeleyebilen herkes tarafından okunabilir. Yukarıdaki alanları kullanın. · FOU Kapsülleme · FOU Bağlantı Noktası · IKE Sürümü · Forma aktarıldı. Siz onaylayana kadar hiçbir şey kaydedilmez. · Bu dosya boş. · Tünel formunda alan bulunmayan anahtarlar, dışarıda bırakıldı: · Dosyada olmadığından saklanan değer korunur: · WireGuard konfigürasyonu değil: hat üzerinde bir bölüm veya anahtar = değer çifti bekleniyor · Bir WireGuard yapılandırması değildir: ne bir [Arayüz] Özel Anahtarı ne de bir [Eş] Genel Anahtarı taşımaz. · Bu dosya okunamadı. · Sertifika Denetimini Atla · IPsec · IPsec Yerel Kimlik · Anahtar anahtardır: IPsec içermeyen düz bir tünel için onu boş bırakın. · IPsec Uzaktan Kimlik · Saklanan sırrı saklamak için boş bırakın · Canlı tutma (saniye) · İstemci Anahtarı · İstemci Anahtarı Yolu · İstemci Anahtarı Parolası · Yerel Adres · Yerel Kimlik · MPPE Şifrelemesi · MPPE'siz PPTP, açık metin tünelidir. MPPE anahtarları MS-CHAP değişiminden geldiğinden, PAP veya CHAP'in çalıştığı tek ayar da budur. · Bu yapıda bunun için bir sürücü yok. · DTLS'yi devre dışı bırakın (yalnızca TLS) · İstemci Protokolü · Şifre · Eş Tünel Adresi · Eş Genel Anahtarı · Bağlantı noktası · Önceden Paylaşılan Anahtar · Özel Anahtar · OpenVPN Profili (.ovpn) · Taşıma · HTTP vekil sunucusu · Sunucu Sertifikası EKU'sunu gerektir · Uzaktan Trafik Seçici · Sunucu Adresi · Sunucu Sertifika Pimi · Beklenen Sunucu Kimliği · SOCKS5 vekil sunucusu · VPN sunucusunu bu proxy üzerinden arayın. Yalnızca dış bağlantıya proxy uygulanır; çıkış adresi VPN'de kalır. Bir UDP profili, UDP ASSOCIATE'e izin vermek için proxy'ye ihtiyaç duyar; yoksa sağlayıcının TCP profilini kullanın. · Proxy Parolası · Proxy Bağlantı Noktası · Proxy Kullanıcı Adı · tls-auth Anahtarı · tls-crypt Anahtarı · Dosyalardan Sertifikalar · TOTP Sırrı · Tünel Adresi · Yukarı · Kullanıcı Adı · Kaydettiğinizde kaldırılacak · Emin misiniz

</details>

<a id="panel-template-101"></a>
<details>
<summary>modals/xray_reverse_modal.html</summary>

[web/html/modals/xray_reverse_modal.html](web/html/modals/xray_reverse_modal.html)

Kapat · Köprü · Alan Adı · Bağlantı · Portal · Etiket · Tür · Gelen · Giden · Emin misiniz

</details>

<a id="panel-template-102"></a>
<details>
<summary>modals/xray_rule_modal.html</summary>

[web/html/modals/xray_rule_modal.html](web/html/modals/xray_rule_modal.html)

Kapat · kullanıcı · Ağ · Bağlantı noktası · Ad · Değer · Nitelikler · Dengeleyici Etiketi · örneğin e-posta adresi · Gelen etiketler · Giden Etiketi · Kaynak IP'leri · Kaynak Bağlantı Noktası · VLESS Rotası · Dengeleyici Etiketi ve Giden Etiketi aynı anda kullanılamaz. Aynı anda kullanıldığında yalnızca giden etiketi çalışır. · Alan Adı · Virgülle ayrılmış öğeler · Protokol · Emin misiniz

</details>

<a id="panel-template-103"></a>
<details>
<summary>nodes.html</summary>

[web/html/nodes.html](web/html/nodes.html)

İptal · Onayla · Sil · Düzenle · Etkin · Geçersiz kılındı · Bu geçersiz kılma kaydedilsin, dosya yeniden yazılsın ve çekirdek şimdi yeniden başlatılsın mı? · Kurulumu tamamlamak için yeniden başlatma gerekiyor · Bu çekirdek, L2TP ve PPTP'nin ihtiyaç duyduğu PPP/L2TP modüllerini göndermez. Kurulum bunu yapan bir çekirdek yükledi ve bunu önyükleme varsayılanı olarak ayarladı. Linux yalnızca yepyeni modülleri yeni bir önyüklemeden yükler, bu nedenle işlemi tamamlamak için bir yeniden başlatma gerekir. · Adım günlüğünü göster · Düğüm ekle · Düğümün genel alanı veya IP'si · Çalışma zamanı kontrollerini ve konfigürasyon düzenlemeyi etkinleştirmek için düğüm aracısını güncelleyin. · Değişiklikler seçilen düğüme uygulanır. Dosyanın tamamını değiştirmek, otomatik oluşturulan ayarların üzerine yazar; yeni kullanıcı eklerken bu değişikliği sıfırlamak gerekebilir. VPN hizmetlerini durdurmak yönetim aracısının bağlantısını kesmez. · Çekirdek yapılandırması · Komut kopyalandı · Kopyala komutu · Yalnızca bu düğümde gereken çekirdekleri seçin. Xray, bir VPN çekirdeği ihtiyaç duyduğunda yönlendirme/hesaplama bağımlılığı olarak kurulur. Gerekli çekirdek paketlerinin ağ erişimine ihtiyacı olabilir. · Çekirdekleri yönet · Bu düğüm silinsin mi? Önce gelenleri kaldırın. · Bağlı düğüm yok · Hata · Bir düğüm ekleyin, kurulum komutunu uzak sunucuda çalıştırın, ardından gerekli çekirdekleri buraya yükleyin. Gelenleri bu düğüme atayın ve aynı müşteri hesabına ekleyin. · Düğümleri bağlamadan önce merkezi paneli HTTPS ile açın. Özel bir sertifika için yükleyici CA dosyası seçeneğini kullanın. · Yüklendi, etkin gelen yok · Düğüm yükleme komutu · Kurulum başarısız oldu · Seçilen çekirdekleri yükle · Kurulu çekirdekler · Yükleme · Konum adı · Almanya / Frankfurt · Bu çekirdek için henüz bir gelen dosya veya yapılandırma dosyası mevcut değil. Önce bir gelen oluşturun. · Yüklü değil · Bağlantı kesildi / devre dışı bırakıldı · Bağlı · Bu komutu uzak sunucuda root olarak çalıştırın. Tek kullanımlık eşleştirme kodunun süresi 15 dakika içinde dolar. Siz burada talep edene kadar hiçbir VPN çekirdeği kurulmaz. · Düğümün isteği alması bekleniyor · Çekirdek bağımlılığı, bu düğümde el ile yeniden başlatma yapılmasını gerektiriyor. · Yeniden bağlan · Yeniden Başlat · Çalışıyor · Kaydet ve uygula · Tümünü seç · Komutu seçip kopyalayın · Paylaşılan bağımlılıklar diğer çekirdeklere hizmet edebilir. Paylaşılan bir bağımlılığı durdurmadan önce bağımlı çekirdekleri durdurun; Xray'yi çıkarmadan önce bağımlı çekirdekleri çıkarın. RADIUS ve SSH aracıya yerleşiktir: kaldırma, bunların özelliklerini devre dışı bırakır. · Başlat · Durdur · Durduruldu · Düğümler ve konumlar · Çekirdeği kaldır · Bu çekirdek kaldırılsın mı? Gelenleri, kullanıcıları ve sayaçları tutulacak; etkilenen VPN bağlantıları durdurulacaktır. · Sıfırla

</details>

<a id="panel-template-104"></a>
<details>
<summary>resellers.html</summary>

[web/html/resellers.html](web/html/resellers.html)

İptal · Kapat · Onayla · Sil · Devre Dışı · Düzenle · Etkin · Yükleniyor... · Veri yok. · Kurulum bekleniyor · İki adımlı doğrulamayı zorunlu kıl · Bu hesap ve istemcileri geri dönüşüm kutusuna taşınsın mı? Ayarları, kotaları ve geçerlilik süreleri korunur. · İki adımlı doğrulama · Gruplar · Hesaplar · Bayi Ekle · Genel Bakışa İzin Ver · Yönetime Genel Bakış · Kullanılabilir · Bayiyi Sil · Bayiyi kaldırın ve hesaplarını silin · Bu bayi silinsin mi? Bu işlem geri alınamaz. · hesap(lar) etkilenecek. Onlarla ne yapacağınızı seçin: · Satıcıyı kaldırın, hesapları koruyun · Hesaplar çalışmaya devam ediyor ve yöneticiye taşınıyor. Herhangi bir bayi bakiyesine karşı saymayı bırakırlar. · Bayiyi Düzenle · Bakiye Yükle · Miktar (GB) · Bu bayinin bakiyesine GB ekleyin. Eklenen miktar doğrudan satabileceği trafiğe geçer. · Trafik Bakiyesi Yükleme · Bayiler · Sınırsız · Kullanılan · Kullanıcı Adı · Rol ekle · Bu kullanılmayan rol silinsin mi? · Henüz rol yok. Önce bir rol ekleyin. · Bayi rolleri

</details>

<a id="panel-template-105"></a>
<details>
<summary>security.html</summary>

[web/html/security.html](web/html/security.html)

Devre Dışı · Düzenle · Etkin · İki adımlı doğrulamayı zorunlu kıl · Yöneticiniz iki adımlı doğrulamayı zorunlu kılıyor. Paneli kullanmadan önce ayarlayın. Zorunluluk devam ederken kapatılamaz. · Telegram’ı açın ve bağlantıyı onaylayın · Bağlantıyı kes · Telegram bağlantısı oluştur · Bağlı değil · Telegram · Hesap güvenliği · Bağlantı adresini kopyala · Yapılandırma kaydedildi · Telgraf Botu · Mevcut Şifre · Yeni Şifre · İki adımlı doğrulama · Daha fazla güvenlik için ek bir doğrulama katmanı ekler. · İki adımlı doğrulamayı devre dışı bırak · İki adımlı doğrulamayı kaldırmak için uygulamadaki kodu girin. · İki adımlı doğrulamayı etkinleştir · Marka reklamı · Marka adı · Destek ile iletişim · Kaydet · 🔄 Yenile · Kod

</details>

<a id="panel-template-106"></a>
<details>
<summary>settings/panel/general.html</summary>

[web/html/settings/panel/general.html](web/html/settings/panel/general.html)

İstemcileri otomatik oluştur · İstemcileri otomatik sil · Virgülle ayrılmış; varsayılan: doğru,1,evet,açık · cron benzeri dize, ör. @every 1m · Varsayılan süre sonu (gün) · Varsayılan Limit IP · Varsayılan toplam (GB) · LDAP senkronizasyonunu etkinleştir · Özniteliğin devre dışı olduğu anlamına geldiğinde etkinleştirin (ör. shadowInactive) · Genel bayrak özelliği (isteğe bağlı) · Ayarlanırsa VLESS bayrağını geçersiz kılar; örneğin shadowInactive · Gelen etiketler · Bayrağı ters çevir · LDAP Ana Bilgisayar · LDAP Bağlantı Noktası · Hiçbir gelen bulunamadı. Lütfen Gelenler'de bir tane oluşturun. · Yönetilecek gelenleri seçin (otomatik oluştur/delete) · Senkronizasyon planı · Doğruluk değerleri · TLS (LDAPS) kullanın · Kullanıcı özelliği (kullanıcı adı/email) · Kullanıcı filtresi · VLESS bayrak özelliği · Marka adı · Girişte, panelde ve tarayıcı başlığında gösterilir. Varsayılan ad için boş bırakın. · Sertifikalar · Tarih ve Saat · Takvim Türü · Planlanmış görevler bu takvime göre çalışacaktır. · Son Kullanma Tarihi Bildirimi · Bu eşik seviyesine ulaşıldığında son kullanma tarihi hakkında bildirim alın. (birim: gün) · Harici Trafik · Harici Trafik Bilgisi · Her trafik güncellemesinde harici API'yi bilgilendirin. · Harici Trafik Bilgisi URI'si · Trafik güncellemeleri bu URI'ye gönderildi. · Dil · Bildirimler · Sayfa Boyutu · Gelenler tablosu için sayfa boyutunu belirleyin. (0 = devre dışı) · Dinleme Alan Adı · Web paneli için alan adı. (tüm alan adlarını ve IP'leri dinlemek için boş bırakın) · Dinleme IP · Web paneli için IP adresi. (tüm IP'leri dinlemek için boş bırakın) · Dinleme Portu · Web paneli için port numarası. (kullanılmayan bir port olmalıdır) · URI Yolu · Web paneli için URI yolu. ('/' ile başlar ve '/' ile biter) · Özel Anahtar Yolu · Web paneli için özel anahtar dosya yolu. ('/' ile başlar) · Genel Anahtar Yolu · Web paneli için genel anahtar dosya yolu. ('/' ile başlar) · Açıklama Modeli & Ayırma Karakteri · Örnek Açıklama · Oturum Süresi · Giriş yaptıktan sonra oturum süresi. (birim: dakika) · Saat Dilimi · Planlanmış görevler bu saat dilimine göre çalışacaktır. · Trafik Sınırı Bildirimi · Bu eşik seviyesine ulaşıldığında trafik sınırı hakkında bildirim alın. (birim: GB) · Genel · Şifre

</details>

<a id="panel-template-107"></a>
<details>
<summary>settings/panel/security.html</summary>

[web/html/settings/panel/security.html](web/html/settings/panel/security.html)

Onayla · Mevcut Şifre · Yeni Şifre · Yeni Kullanıcı Adı · Mevcut Kullanıcı Adı · Yönetici kimlik bilgileri · İki adımlı doğrulama · 2FA'yı Etkinleştir · Daha fazla güvenlik için ek bir doğrulama katmanı ekler.

</details>

<a id="panel-template-108"></a>
<details>
<summary>settings/panel/service.html</summary>

[web/html/settings/panel/service.html](web/html/settings/panel/service.html)

Çalışıyor · Durduruldu · Uygula · Otomatik yenileme · Önyüklemede başlat · Panelin yeniden başlatmanın ardından otomatik olarak başlaması için hizmeti etkinleştirin. · yüklü · Hizmet durumu · Systemctl durumunun ve birimin günlüğünün canlı çıktısı. · Varsayılanı yükle · Hizmet adı · Panel için systemd birim adı (.service olmadan). Varsayılan: vpn-ui. · Henüz durum yok. · Bu ana bilgisayar systemctl'ye sahip değil (systemd sistemi değil), dolayısıyla hizmet burada yönetilemez. · önyüklemede · Şimdi çalıştır · Hizmeti hemen başlatın. Panel şu anda aynı bağlantı noktasında manuel olarak çalışıyorsa, hizmetin devralabilmesi için önce bu örneği durdurun (veya yeniden başlatın). · Durum · Ünitenin mevcut durumu. · Hizmet birimi dosyası · /etc/systemd/system/&lt;name&gt;.service'e yazılan systemd birimi. Özel seçeneklere ihtiyacınız varsa düzenleyin ve ardından Uygula'ya tıklayın. · Sistem Hizmeti

</details>

<a id="panel-template-109"></a>
<details>
<summary>settings/panel/ssl.html</summary>

[web/html/settings/panel/ssl.html](web/html/settings/panel/ssl.html)

İptal · Bu servisler sertifikayı yalnızca başlarken okur, bu yüzden yenisini ancak yeniden başlayarak alabilir. Kapalı bırakılırsa kendileri yeniden başlayana kadar önceki sertifikayı sunmaya devam ederler. · Bir deneme harcamadan önce · Cloudflare API belirteci · Bu bölge için Zone:DNS:Edit ve ayrıca Zone:Zone:Read gerekir. Belirteç acme.sh'ye ortam değişkeniyle geçirilir, hiçbir ayara kaydedilmez ve bu sayfaya asla geri gönderilmez. · (yalnızca uç sertifika, veren yok) · Otomatik yenileme · Veren · Kalan süre · Ad · Takma ad · Kopyala · Bu sertifikayı sil · Bu panel dışında yönetiliyor · SSL al · İnsanların bu sunucuya ulaşmak için kullandığı adresi yazın. Adresin size ait olduğunu nasıl kanıtlayacağımızı biz belirleriz ve Let's Encrypt ile iletişime geçmeden önce size söyleriz. · Varsayılan · Bir sonraki sertifikanın hangi tür anahtar taşıyacağı. Anahtar, sertifika verilirken sabitlenir ve sonradan yeni bir sertifika almadan değiştirilemez. · Özel anahtar bu sertifikayla eşleşmiyor · Yenileme, sertifikanın verilirken aldığı anahtarı korur; bu yüzden buradaki seçim yalnızca yeni sertifikaları etkiler. · Bu sertifika için kendi etiketiniz. Sertifikanın kapsadığı adların yanında gösterilir, asla onların yerine geçmez. · Bu sunucuya düz HTTP ile ulaşılıyor, bu yüzden tarayıcılar uyarı veriyor. Ulaşmak için kullanılan adresi yazın, Let's Encrypt'ten ücretsiz bir sertifika alalım. · Henüz sertifika yok · Yenile · Kendinden imzalı · Test sertifikası, hiçbir istemci güvenmez · Panel · Abonelik · Yalnızca tek düzeyi kapsar: app.example.com kapsanır, api.app.example.com kapsanmaz. · Bir joker sertifika yalnızca DNS kaydıyla kanıtlanabilir, bu yüzden bir Cloudflare API belirteci gerekir. Bunu port 80 üzerinden yapmanın hiçbir yolu yoktur. · Joker (wildcard) sertifikalar hakkında · Belirtecin bu bölge için Zone:DNS:Edit ve ayrıca Zone:Zone:Read yetkisi olmalı, bölge de Cloudflare tarafında etkin olmalı, yani ad sunucuları oraya bakmalı.

</details>

<a id="panel-template-110"></a>
<details>
<summary>settings/panel/subscription/general.html</summary>

[web/html/settings/panel/subscription/general.html](web/html/settings/panel/subscription/general.html)

Clash / Mihomo Aboneliği · Doğrudan Clash ve Mihomo YAML aboneliklerini etkinleştirin. · JSON Aboneliği · Sertifikalar · Bilgi · Aralıklar · Duyuru · VPN istemcisinde görüntülenen duyuru metni · Genel Anahtar Yolu · Abonelik hizmeti için genel anahtar dosya yolu. ('/' ile başlar) · Dinleme Alan Adı · Abonelik hizmeti için alan adı. (tüm alan adlarını ve IP'leri dinlemek için boş bırakın) · Abonelik Hizmetini Etkinleştir · Abonelik hizmetini etkinleştirir. · Yönlendirmeyi etkinleştir · VPN istemcisinde yönlendirmeyi etkinleştirmek için genel ayar. (Yalnızca Happ için) · Şifrele · Abonelik hizmetinin döndürülen içeriği Base64 ile şifrelenir. · JSON abonelik uç noktasını bağımsız olarak Etkinleştir/Devre Dışı bırak. · Özel Anahtar Yolu · Abonelik hizmeti için özel anahtar dosya yolu. ('/' ile başlar) · Dinleme IP · Abonelik hizmeti için IP adresi. (tüm IP'leri dinlemek için boş bırakın) · URI Yolu · Abonelik hizmeti için URI yolu. ('/' ile başlar ve '/' ile biter) · Dinleme Portu · Abonelik hizmeti için port numarası. (kullanılmayan bir port olmalıdır) · Profil URL'si · VPN istemcisinde görüntülenen web sitenize giden bağlantı · Yönlendirme kuralları · VPN istemcisi için genel yönlendirme kuralları. (Yalnızca Happ için) · Kullanım Bilgisini Göster · Kalan trafik ve tarih müşteri uygulamalarında görüntülenir. · Destek URL'si · VPN istemcisinde gösterilen teknik destek bağlantısı · Abonelik Başlığı · VPN istemcisinde gösterilen başlık · Ters Proxy URI · Proxy arkasında kullanılacak abonelik URL'sinin URI yolu. · Güncelleme Aralıkları · Müşteri uygulamalarındaki abonelik URL'sinin güncelleme aralıkları. (birim: saat) · Gelişmiş · Temeller · Genel

</details>

<a id="panel-template-111"></a>
<details>
<summary>settings/panel/subscription/json.html</summary>

[web/html/settings/panel/subscription/json.html](web/html/settings/panel/subscription/json.html)

Tür · Aralık · Gürültü Ekle · Eşzamanlılık · Gecikme (ms) · Uzunluk · Gürültüler · Paket · Paketler · Kaldır · xudp Eşzamanlılığı · Doğrudan Bağlantı · Belirli bir ülkenin alan adları veya IP aralıkları ile doğrudan bağlantı kurar. · Parçalama · TLS merhaba paketinin parçalanmasını etkinleştir. · Parçalama Ayarları · Mux · Kurulmuş bir veri akışında birden çok bağımsız veri akışını iletir. · Mux Ayarları · Noises'i Etkinleştir. · URI Yolu · Abonelik hizmeti için URI yolu. ('/' ile başlar ve '/' ile biter) · Ters Proxy URI · Proxy arkasında kullanılacak abonelik URL'sinin URI yolu. · Doğrudan Alan Adları · Doğrudan IP'ler · Genel

</details>

<a id="panel-template-112"></a>
<details>
<summary>settings/panel/subscription/subpage.html</summary>

[web/html/settings/panel/subscription/subpage.html](web/html/settings/panel/subscription/subpage.html)

Kopyala · Düşük hız etkin · Eşik sonrası indirme · Eşiğe ulaşılmadı · Trafik eşiği · Adil kullanım · Eşik sonrası yükleme · Sunucu · Son çevrimiçi · Panel Ayarları · Abonelik uygulaması indirmeleri · Kimlik bilgileri · Yerel VPN bağlantı bilgileri · Otomatik yenileme · Otomatik yenileme sınırı · Kullanılan yenilemeler · Paket süresi (gün) · Bağlantı noktası · Dil · Abonelik · Şifre · Kalan · Aktif · Yapılandırma dosyaları · İndirilen · Son Kullanma · Pasif · Süresiz · Durum · Abonelik Kimliği · Abonelik Bilgisi · Toplam Kota · Sınırsız · Yüklenen · Kullanım · Kullanıcı Adı

</details>

<a id="panel-template-113"></a>
<details>
<summary>settings/panel/telegram.html</summary>

[web/html/settings/panel/telegram.html](web/html/settings/panel/telegram.html)

Mesaj teslim raporları · Telegram bağlantısı oluştur · Toplu mesaj gönderme · Bireysel mesaj gönderme · İzinler · Bildirimler · Proxy ve Sunucu · Telegram API Sunucusu · Kullanılacak Telegram API sunucusu. Varsayılan sunucuyu kullanmak için boş bırakın. · Telegram Botunu Etkinleştir · Telegram botunu etkinleştirir. · Telegram Bot Dili · Yönetici Sohbet Kimliği · Telegram Yönetici Sohbet Kimliği(leri). (virgülle ayrılmış)(buradan alın @userinfobot) veya (botta '/id' komutunu kullanın) · Bildirim Zamanı · Periyodik raporlar için ayarlanan Telegram bot bildirim zamanı. (crontab zaman formatını kullanın) · Xray çıkışı · SOCKS vekil sunucusu · Telegram’a bir SOCKS5 proxy veya seçilen Xray çıkışı üzerinden bağlanın. Kaydettikten sonra paneli yeniden başlatın. · Gelişmiş crontab ayarları · Her gün 00:00’da · Günlük saat belirle (panel saat dilimi) · Her saat · Her ayın ilk günü 00:00’da · 6 saatte bir · 12 saatte bir · Her pazar 00:00’da · Telegram Tokenı · '@BotFather'dan alınan Telegram bot token. · Marka reklamı · Marka adı · Kalan süre uyarısı (gün) · Veritabanı Yedeği · Bir rapor ile birlikte veritabanı yedek dosyasını gönder. · CPU Yükü Bildirimi · CPU yükü bu eşik seviyesini aşarsa bildirim alın. (birim: %) · Giriş Bildirimi · Birisi web panelinize giriş yapmaya çalıştığında kullanıcı adı, IP adresi ve zaman hakkında bildirim alın. · Kalan kota uyarısı (GB) · Destek ile iletişim · Müşterilerin iletişime geçeceği Telegram kullanıcı adı. Mesajlarda gizlemek için boş bırakın. · Genel

</details>

<a id="panel-template-114"></a>
<details>
<summary>settings/xray/advanced.html</summary>

[web/html/settings/xray/advanced.html](web/html/settings/xray/advanced.html)

Gelenler · Gidenler · Yönlendirme Kuralları · Gelişmiş Xray Yapılandırma Şablonu · Nihai Xray yapılandırma dosyası bu şablona göre oluşturulacaktır. · Tümü · Düğümün son yapılandırması · Düğümün gelen bağlantılarını içeren çalışma yapılandırması salt okunurdur. Ayarları şablon ve gelen bağlantı formları üzerinden düzenleyin. · Çalışma dosyası kullanılamıyor veya görüntüleme sınırını aşıyor. Düğüm aracısını güncelleyin ve Xray başladıktan sonra yenileyin.

</details>

<a id="panel-template-115"></a>
<details>
<summary>settings/xray/balancers.html</summary>

[web/html/settings/xray/balancers.html](web/html/settings/xray/balancers.html)

Onayla · Sil · Düzenle · Eklenmiş dengeleyici yok. · Burst Gözlemevi · En Az Yük · En Az Ping · Gözlemevi · Rastgele · Yuvarlak Robin · Dengeleyici Ekle · Yük devretme · Ağ geçidi yük devri · Sıfırla

</details>

<a id="panel-template-116"></a>
<details>
<summary>settings/xray/basics.html</summary>

[web/html/settings/xray/basics.html](web/html/settings/xray/basics.html)

Boş · Varsayılana Sıfırla · Freedom Protokol Stratejisi · Freedom Protokolünde ağın çıkış stratejisini ayarlayın. · Genel Yönlendirme Stratejisi · Tüm istekleri çözmek için genel trafik yönlendirme stratejisini ayarlayın. · BitTorrent Protokolünü Engelle · Erişim Günlüğü · Erişim günlüğü için dosya yolu. 'none' özel değeri erişim günlüklerini devre dışı bırakır · Temel Yönlendirme · Bu seçenekler belirli istek protokolleri ve web siteleri temelinde trafiği engeller. · Bu seçenekler belirli bir istenen ülkeye göre trafiği engelleyecektir. · Alan Adlarını Engelle · IP'leri Engelle · Doğrudan bağlantı, belirli bir trafiğin başka bir sunucu üzerinden yönlendirilmediğini sağlar. · Doğrudan Alan Adları · Doğrudan IP'ler · DNS Günlüğü · DNS sorgu günlüklerini etkinleştirin · Hata Günlüğü · Hata günlüğü için dosya yolu. 'none' özel değeri hata günlüklerini devre dışı bırakır · Genel · Bu seçenekler genel ayarlamaları belirler. · IPv4 Yönlendirme · Bu seçenekler belirli bir varış yerine IPv4 üzerinden trafiği yönlendirir. · Günlük · Günlükler sunucunuzun verimliliğini etkileyebilir. Yalnızca ihtiyaç durumunda akıllıca etkinleştirmeniz önerilir · Günlük Seviyesi · Hata günlükleri için günlük seviyesi, kaydedilmesi gereken bilgileri belirtir. · Adres Maskesi · IP adresi maskesi, etkinleştirildiğinde, günlükte görünen IP adresini otomatik olarak değiştirecektir. · NordVPN Yönlendirme · NordVPN · Outbound test URL · Outbound bağlantı testinde kullanılan URL · İstatistikler · Gelen İndirme İstatistikleri · Tüm gelen proxy'lerin indirme trafiği için istatistik toplamayı etkinleştirir. · Gelen Yükleme İstatistikleri · Tüm gelen proxy'lerin yükleme trafiği için istatistik toplamayı etkinleştirir. · Giden İndirme İstatistikleri · Tüm giden proxy'lerin indirme trafiği için istatistik toplamayı etkinleştirir. · Bir VPN tüneli çıkışı açık olduğundan kilitlendi: tüneller bu sayaçlara ihtiyaç duyuyor, bu nedenle panel, oluşturduğu yapılandırmada her ikisini de etkinleştiriyor. Sayaçlar global olduğundan 'doğrudan'dır ve elle yazılan her giden giden de sayılır. Bu ayarı geri almak için tünelleri silin. · Giden Yükleme İstatistikleri · Tüm giden proxy'lerin yükleme trafiği için istatistik toplamayı etkinleştirir. · WARP Yönlendirme · Bu seçenekler belirli bir varış yerine WARP üzerinden trafiği yönlendirir.

</details>

<a id="panel-template-117"></a>
<details>
<summary>settings/xray/dns.html</summary>

[web/html/settings/xray/dns.html](web/html/settings/xray/dns.html)

Onayla · Sil · Düzenle · Eklenmiş DNS sunucusu yok. · Eklenmiş Fake DNS sunucusu yok. · Sunucu Ekle · İstemci IP · DNS sorguları sırasında belirtilen IP konumunu sunucuya bildirmek için kullanılır · Önbelleği devre dışı bırak · DNS önbelleğini devre dışı bırakır · Yedeklemeyi devre dışı bırak · Yedek DNS sorgularını devre dışı bırakır · Eşleşirse Yedeklemeyi Devre Dışı Bırak · DNS sunucusunun eşleşen alan adı listesi vurulduğunda yedek DNS sorgularını devre dışı bırakır · DNS'yi Etkinleştir · Dahili DNS sunucusunu etkinleştir · Paralel Sorguyu Etkinleştir · Daha hızlı çözümleme için birden fazla sunucuya paralel DNS sorgularını etkinleştir · Sorgu Stratejisi · Alan adlarını çözmek için genel strateji · DNS Gelen Etiketi · Bu etiket, yönlendirme kurallarında Gelen etiketi olarak kullanılabilir. · Sistem Hosts'larını Kullan · Yüklü bir sistemden hosts dosyasını kullan · Sahte DNS Ekle · Genel · Sıfırla

</details>

<a id="panel-template-118"></a>
<details>
<summary>settings/xray/outbounds.html</summary>

[web/html/settings/xray/outbounds.html](web/html/settings/xray/outbounds.html)

İptal · Onayla · Sil · Düzenle · Başarısız · Trafiği Sıfırla · Trafiği sıfırlamak istediğinizden emin misiniz? · Gidenler · Giden Ekle · NordVPN · Test · Bu giden bağlantı için trafik rakamı mevcut değil: Temel Bilgiler sekmesindeki Giden Yükleme ve İndirme İstatistikleri anahtarlarının her ikisi de kapalı olduğundan çekirdek giden baytları hiç saymıyor. Bu sıfır ölçümü değildir. · Aşağı · Yukarı · İlk · Sıfırla

</details>

<a id="panel-template-119"></a>
<details>
<summary>settings/xray/reverse.html</summary>

[web/html/settings/xray/reverse.html](web/html/settings/xray/reverse.html)

Onayla · Sil · Düzenle · Eklenmiş ters proxy yok. · Ters Ekle · Sıfırla

</details>

<a id="panel-template-120"></a>
<details>
<summary>settings/xray/routing.html</summary>

[web/html/settings/xray/routing.html](web/html/settings/xray/routing.html)

Sil · Düzenle · Ağ · Bağlantı noktası · Dengeleyici Etiketi · Kaynak IP · Kaynak Bağlantı Noktası · VLESS Rotası · Alan Adı · Kural Ekle · Aşağı · İlk · Son · Yukarı · Protokol

</details>

<a id="panel-template-121"></a>
<details>
<summary>settings.html</summary>

[web/html/settings.html](web/html/settings.html)

İptal · Kopyalandı · Yükleniyor... · Panel Ayarları · Adım günlüğünü gizle · Adım günlüğünü göster · Telgraf Botu · Burada yapılan her değişikliğin kaydedilmesi gerekir. Değişikliklerin uygulanması için paneli yeniden başlatın. · Genel · Paneli Yeniden Başlat · Paneli yeniden başlatmak istediğinizden emin misiniz? Yeniden başlattıktan sonra panele erişemezseniz, sunucudaki panel günlük bilgilerini görüntüleyin. · Kaydet · Yönetici kimlik bilgilerini değiştirmek için uygulamadaki kodu girin. · Kimlik bilgilerini değiştir · İki adımlı doğrulamayı devre dışı bırak · İki adımlı doğrulamayı kaldırmak için uygulamadaki kodu girin. · İki adımlı doğrulamayı etkinleştir · Kimlik Doğrulama · Sistem Hizmeti · Şunları da yeniden başlat, bağlı olan herkesin bağlantısı kesilir: · +{n} ad daha · İlerleme · {name} sertifikası ve altında saklanan tüm sürümler silinsin mi? Bu geri alınamaz. · Sertifikayı ve saklanan tüm sürümlerini siler. Onu sunan bir şey varken reddedilir. · Süresi doldu · SSL al · {days} gün içinde doluyor · Bugün doluyor · Yarın doluyor · {days} gün daha geçerli · Let's Encrypt tam olarak aynı ad kümesi için 7 günde 5 sertifikaya izin verir ve başarısız bir deneme de sayılır. · RSA anahtarlarından daha küçük ve daha hızlı. Güncel her istemci destekler, çok eski olanlar desteklemeyebilir. · P-256 eğrisinden daha büyük bir eğri. Daha yavaş ve daha az istemci tarafından destekleniyor. · SSTP ve IKEv2 kullanan eski Windows istemcileri dahil her şeyle çalışır. Aksini gerektiren bir nedeniniz yoksa bunu seçin. · RSA 2048 ile aynı uyumluluk, ama el sıkışmalar daha yavaş ve bugün pratikte hiçbir güvenlik kazancı yok. · Anahtar algoritması · Neler oldu · Ana makine adı veya IP adresi · Takma ad ekle · Takma adı değiştir · Tanımanıza yardımcı olacak herhangi bir şey · Takma ad · Yenile · Yenileme Let's Encrypt ile eşgüdümlü yapılır ve tüm hız sınırlarından muaftır, bu yüzden hiçbir şeye mal olmaz. · Şimdi yenile · Sertifika, ilk kez verilirken kullanılan yöntemle değiştirilir; yeniden seçilecek bir şey yoktur. · Bitti · Olmadı · Sertifikanız alınıyor · Sertifikanız yenileniyor · Günlüğü göster · Günlüğe henüz bir şey yazılmadı · Sertifika istemcisi hazırlanıyor · Bu hafta kalan sertifika hakkı denetleniyor · Cloudflare belirteci denetleniyor · Sunucunun saati denetleniyor · Sertifika için Let's Encrypt ile iletişime geçiliyor · Bu sunucunun gereksinimleri denetleniyor · Elinizdeki sertifikaya bakılıyor · Son denemeler denetleniyor · Sertifika diske yazılıyor · Port 80 boş mu denetleniyor · {name} bu sunucuyu gösteriyor mu denetleniyor · İstediğiniz adlar denetleniyor · Panel · Abonelik · Yeni sertifika artık sunuluyor. · Bu sertifika {target} üzerinde sunulmayı bıraksın mı? · O dinleyici bir sonraki yeniden başlatmadan sonra düz HTTP'ye döner ve tarayıcılar uyarı verir. Şu anda hiçbir bağlantı kesilmez. · {apex} adını da ekle · {apex} adının kendisi KAPSANMAZ. Joker tek bir etiketi karşılar, yani app.{apex} kapsanır ama {apex} kapsanmaz. · {apex} de listede, yani hem adın kendisi hem de alt alan adları kapsanıyor. · SSL Yöneticisi · Bazı ayarlar saldırılara açıktır. Olası ihlalleri önlemek için güvenlik protokollerini güçlendirmeniz önerilir. · Panel varsayılan portu savunmasız. Rastgele veya belirli bir port yapılandırın. · Panel varsayılan URI yolu güvensiz. Karmaşık bir URI yolu yapılandırın. · Panelde güvenli bağlantı yok. Verilerin korunması için TLS sertifikası yükleyin. · Abonelik JSON varsayılan URI yolu güvensiz. Karmaşık bir URI yolu yapılandırın. · Abonelik varsayılan URI yolu güvensiz. Karmaşık bir URI yolu yapılandırın. · Güvenlik Uyarısı · Emin misiniz · Güvenilir cihazlar

</details>

<a id="panel-template-122"></a>
<details>
<summary>xray.html</summary>

[web/html/xray.html](web/html/xray.html)

Yükleniyor... · Xray Yapılandırmaları · Yenile · Müşteri · Ağ · Bağlantı noktası · Trafik · (özel) · Xray çalıştırılırken bir hata oluştu · Reklamların Tümü · Özel IP'ler · VLESS Rotası · Çekirdek yapılandırması · Bu çekirdek için henüz bir gelen dosya veya yapılandırma dosyası mevcut değil. Önce bir gelen oluşturun. · Bağlantı kesildi / devre dışı bırakıldı · Düğümün isteği alması bekleniyor · Düğümler ve konumlar · Burada yapılan her değişikliğin kaydedilmesi gerekir. Değişikliklerin uygulanması için paneli yeniden başlatın. · Dengeler · Gidenler · Yönlendirme Kuralları · Gelişmiş · Dengeleyici Ekle · Seçiciler · Strateji · Dengeleyiciyi Düzenle · Bu çıkışı silmeden önce ağ geçidinden kaldırın. · Etiket · Temeller · Sunucu Ekle · DNS Şablonları · Alan Adları · Sunucuyu Düzenle · Beklenen IP'ler · Sahte DNS Ekle · Sahte DNS'i Düzenle · IP Havuzu Alt Ağı · Havuz Boyutu · Giden Ekle · Ters Ekle · Adres · Alan Adı · Gideni Düzenle · Tersi Düzenle · Ters · Test · Giden test edilemedi · Test başarısız · Test Sonucu · Test başarılı · Sayılmadı · Tür · Xray'i Yeniden Başlat · Kural Ekle · Hedef · Kuralı Düzenle · Gelen · Bilgi · Giden · Kaynak · Kaydet · Protokol · Bir daha gösterme · Bu bağlantı güvenli değil. Verilerin korunması için TLS etkinleştirilene kadar hassas bilgiler girmekten kaçının. · Güvenlik Uyarısı · Bir şeyler yanlış gitti · Emin misiniz

</details>

</details>
