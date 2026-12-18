# VPN-UI v1.0.0 — перший стабільний випуск

[English](README.md) | [فارسی](README_FA.md) | [العربية](README_AR.md) | [Español](README_ES.md) | [Bahasa Indonesia](README_ID.md) | [日本語](README_JA.md) | [Português (Brasil)](README_PT_BR.md) | [Русский](README_RU.md) | [Türkçe](README_TR.md) | [Українська](README_UK.md) | [Tiếng Việt](README_VI.md) | [简体中文](README_ZH.md) | [繁體中文](README_ZH_TW.md)

[**Довідник налаштувань панелі**](#panel-options)

VPN-UI — це багатопротокольна панель керування VPN. **v1.0.0 є першим стабільним випуском цього форка.** Джерело, інсталятори та оновлення надходять з [admin6501/vpn-ui](https://github.com/admin6501/vpn-ui), на основі [Sir-MmD/vpn-ui](https://github.com/Sir-MmD/vpn-ui) та [3X-UI](https://github.com/MHSanaei/3x-ui).

## Тринадцять мов

Панель, сторінка браузера підписки, вбудований бот Telegram і спільні елементи керування інтерфейсом підтримують англійську, перську, арабську, іспанську, індонезійську, японську, бразильську португальську, російську, турецьку, українську, в’єтнамську, спрощену китайську та традиційну китайську. Виберіть мову веб-сайту в селекторі мови; налаштувати мову бота в налаштуваннях Telegram. Бот використовує налаштовану мову, а не окремі автоматичні налаштування для кожного чату Telegram.

Веб-запити зберігають власну мову, включаючи одночасні панелі та запити на підписку. Регіональні варіанти визначають підтримувані локалі. Діалогові вікна, календарі та розбивка на сторінки використовують вибрану мову. Ідентифікатори протоколів, ключі конфігурації, назви команд і результати діагностики зберігають свій оригінальний синтаксис. Інсталятори терміналів використовують англійську мову; майстер міграції пропонує перську та англійську мови. Див. [docs/TRANSLATIONS.md](#guide-docs-translations-md).

## Протоколи та ядра

| Час виконання | Протоколи та реалізації |
| --- | --- |
| Комплектний рентген | VLESS, VMess, Trojan, Shadowsocks, Hysteria2, AnyTLS, TUIC, NaiveProxy, WireGuard |
| Портативні версії VPN | OpenVPN (TCP/UDP), OpenConnect (ocserv), L2TP, PPTP, SSTP і IKEv2 |
| Тунелі ядра | WireGuard (`wg-c`), AmneziaWG (`awg`) і GRE, з додатковими IPsec або FOU, де підтримується |
| Вбудовані реле | Проксі MTProto та проксі SSH з автентифікацією для кожного облікового запису |

IPsec можна вибрати під час встановлення ядра, а також є спільною залежністю L2TP/IKEv2. Необхідні залежності зберігаються, поки вони потрібні іншому встановленому ядру. Ядро WireGuard і рідний Xray WireGuard є різними реалізаціями. Вбудована функція SSH пересилає трафік VPN; він не забезпечує кореневої оболонки.

Повні двійкові файли включають портативні серверні модулі, виправлене ядро ​​Xray, клієнт ACME і шість файлів геоданих: base, geoip/geosite Ірану та Росії. Пакети ОС, модулі ядра, заголовки ядра та DKMS залишаються вимогами до хоста. Сторінка Cores показує хід встановлення, відсутні попередні умови та фактичний статус служби. Звичайний GRE незашифрований, якщо не ввімкнено IPsec; PPTP є застарілим протоколом. Див. [docs/ARCHITECTURE.md](#guide-docs-architecture-md).

## Користувачі, групи та підписки

Керуйте клієнтами в **Користувачі**, інфраструктурою в **Вхідні адреси** та повторно використовуваними вхідними призначеннями в **Групах**. Один обліковий запис може використовувати кілька сумісних вхідних місць і місць зі спільною квотою та підпискою. Групові зміни оновлюють призначення без заміни облікових даних облікового запису. Індивідуальне перемикання членства та глобальне перемикання облікового запису залишаються окремими.

Обмеження трафіку зберігаються в байтах, незважаючи на назву поля API `totalGB`. Акаунт з нульовим лімітом трафіку необмежений у трафіку; закінчення нуля означає необмежений час. Плани відкладеного старту починаються з першого використання. У загальному огляді враховуються унікальні облікові записи, а не один користувач для кожного членства. Спільне використання ідентифікатора підписки між окремими обліковими записами публікує їхні конфігурації разом; він не об’єднує їх ідентифікаційні дані та не перетворює їх окремі обмеження на одну спільну квоту облікового запису.

Поєднане ядро ​​приписує нове використання вхідному джерелу. Інформація про обліковий запис окремо показує виміряні частки та будь-який історичний нерозподілений залишок. Оновлення зберігає існуюче використання; старі записи лише для облікового запису не можуть відтворити історичний поділ. Зовнішні кінцеві точки проксі-сервера постійно використовуються в експорті облікового запису/конфігурації. Профілі OpenVPN і однорангові файли WireGuard можна завантажити з відповідних переглядів конфігурації.

### Оновити, скинути трафік і заморозити

**Користувачі → меню клієнта з трьома крапками → Поновити** очищає поточне завантаження/завантаження для членства, починає відтепер повний пакет і вмикає обліковий запис. Підтримуються плани лише на трафік, лише на час, комбіновані та повністю необмежені плани. Квота, пароль, UUID, ідентифікатор підписки, ключі пристрою, однорангові адреси та вхідний доступ залишаються без змін. Невідомі застарілі тривалості запитують кількість днів один раз і запам’ятовують її.

**Скинути трафік** очищає поточне використання без перезапуску закінчення терміну дії або ввімкнення вручну вимкненого облікового запису. **Заморозити** призупиняє решту днів; розморожування відновлює залишок. Натомість для поновлення використовується повна зареєстрована тривалість пакета. Облік усього життя та сукупні лічильники вузлів зберігаються. Обмеження представництва та вимкнене членство все ще застосовуються. Див. [docs/CLIENT-RENEWAL.md](#guide-docs-client-renewal-md) і [docs/PANEL-GUIDE.md](#guide-docs-panel-guide-md).

### Обмеження швидкості та доступу

Перевизначення завантаження/завантаження приймають КБ/с, МБ/с або Мбіт/с. Empty успадковує вхідні налаштування; нуль означає необмежений у цьому напрямку. Зберігання використовує 1024-байт КБ/с, тоді як Мбіт/с означає десяткові мегабіти. МБ/с інтерфейсу використовує 1024 байти: **3 MB/s = 24 Mib/s ≈ 25.17 Mbps**. Значення швидкості округлюються принаймні до 1 КБ/с, якщо позитивні.

Обмеження Source-IP підраховують видимі адреси, а не фізичні пристрої за одним NAT. Обмеження сеансів і однорангових пристроїв залежать від протоколу. WireGuard/AmneziaWG видають окремі конфігурації пристроїв. Підтримувані обмеження показані в кожній формі; Обмеження сесії вузла/IP є локальними для кожного вузла.

## Адміністратори та представники

Початковий адміністратор є власником захищеної панелі. Ролі адміністратора та настроювані права визначають операції; групові/вхідні призначення визначають їх обсяг. База даних, автентифікація та виконувані операції зберігають окремий захист. Явне надання налаштувань панелі відкриває повну сторінку дозволених налаштувань, включаючи Telegram, LDAP, сертифікати та налаштування служб.

Нові репрезентативні облікові записи використовують облік на основі споживання та ролі з обмеженою областю. Існуючі облікові записи з передоплатою зберігають власні правила виставлення рахунків. Права на оновлення, видалення та скидання використання є окремими. Для оновлення вручну потрібен дозвіл як на оновлення, так і на скидання з вужчим обсягом. Передача права власності зберігає облікові дані клієнтів і обмежена відповідними власниками. Представник, чий дозвіл вичерпано, залишається підпорядкованим налаштованій політиці відключення.

Кожен обліковий запис, у який ви ввійшли, може керувати власним автентифікатором у **Безпеці облікового запису**. Для реєстрації потрібен поточний пароль і дійсний одноразовий код. Менеджери можуть вимагати двофакторну реєстрацію для представників; очікування реєстрації дозволяє лише безпеку облікового запису та вихід із системи. Секрети та посилання на підписку слід розглядати як облікові дані.

## Багаторозташовані вузли

Одна центральна панель керує спеціальними агентами визначення місцезнаходження через перевірений вихідний протокол HTTPS. Вузол поєднується з однією панеллю. Встановіть агент на окремий сервер розташування, а потім виберіть необхідні ядра в діалоговому вікні «Ядра» вузла; початкове встановлення агента не активує ядро ​​VPN. Делегуйте керування вузлом за допомогою **Керування вузлами та розташуванням**. Представники не можуть отримати цей інфраструктурний грант.

Опитування агентів і сторінка видимих ​​вузлів оновлюються щосекунди. Діагностика хоста оновлюється окремо, зазвичай кожні п’ять секунд. Незмінні знімки дозволяють уникнути переписування клієнтських таблиць; змінена конфігурація примиряє уражені ядра. Інсталяція/видалення ядра, засоби керування часом виконання та редагування конфігурації показують постійний прогрес і підтвердження.

Облікові записи зберігають одну центральну квоту та підписку в різних місцях. Прийняті сукупні звіти не виставляються двічі. Зміни поширюються асинхронно; трафік у польоті та одночасне розташування можуть ненадовго перевищити квоту. Дані онлайн-вузла стають застарілими через 35 секунд. Втрата оренди керування на 90 секунд зупиняє площину даних VPN, зберігаючи лічильники; новий дійсний знімок відновлення служби. Див. [docs/NODES.md](#guide-docs-nodes-md) і [docs/NODES.fa.md](#guide-docs-nodes-md).

## Системні вимоги

Потрібні Linux amd64 (x86-64) або arm64 (aarch64), доступ root, Bash і запущена система systemd. Ubuntu 24.04 і Debian 12/13 є рекомендованими цілями для розгортання. Привілеї хост-мережі та модулі для певного протоколу все ще необхідні. Успішне встановлення панелі не сертифікує кожен протокол у кожному дистрибутиві, ядрі чи VPS. Перегляньте [table.md](#guide-table-md).

Стандартний каталог встановлення — `/opt/vpn-ui`. Встановлений виконуваний файл зберігає назву сумісності `/opt/vpn-ui/vpn-ui-amd64` на обох архітектурах. Назви основних файлів пакету відповідають їхній фактичній архітектурі. Вузол використовує `/opt/vpn-ui-node` та власну службу systemd.

## Встановити або оновити онлайн

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/deploy.sh -o deploy.sh
sudo bash deploy.sh
```

Ця ж команда оновлює існуючу стандартну інсталяцію, зберігаючи її базу даних і параметри входу. Спершу створіть резервну копію. Свіжі інсталяції друкують випадкові облікові дані, порт і веб-шлях. Відкрийте точну URL-адресу з надрукованою схемою HTTP/HTTPS і замініть адресу прослуховування, наприклад `0.0.0.0`, доступною адресою сервера. Нові інсталяції використовують HTTP, доки не буде налаштовано TLS.

Для існуючого парного вузла завантажте та запустіть його інсталятор; виберіть у меню «Установити/оновити». Існуючі пари та лічильники зберігаються:

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/install-node.sh -o install-node.sh
sudo bash install-node.sh
```

Новий вузол повинен використовувати команду сполучення, згенеровану на центральній панелі. Меню вузла також містить статус, запуск, зупинку, перезапуск, останні журнали та підтверджене видалення. `--install` зберігає прямий шлях оновлення не через меню. Перегляньте [management-cli-plan.md](#guide-management-cli-plan-md).

## Автономна установка та оновлення

Завантажте двійковий файл із відповідністю архітектури `install-offline.sh` та `SHA256SUMS` зі [стабільної версії](https://github.com/admin6501/vpn-ui/releases/tag/v1.0.0). Перенесіть їх разом і перевірте наявність файлів перед встановленням:

```bash
sha256sum --ignore-missing -c SHA256SUMS
sudo bash install-offline.sh ./vpn-ui-amd64
# ARM64: sudo bash install-offline.sh ./vpn-ui-arm64
```

Необов’язкове передумовне запитання apt за замовчуванням має значення **Ні**, включаючи EOF. Ні зберігає локальну установку панелі; Так, потрібні доступні репозиторії apt. повідомляється про помилки apt і локальне встановлення продовжується. Попередньо встановіть або перенесіть необхідні пакети ОС і модулі ядра окремо. Оновлення зберігають базу даних, облікові дані та налаштування TLS і зберігають приватні резервні копії відкату.

Інсталятор записує `VPNUI_OFFLINE=1`, вимикаючи автоматичне завантаження пакетів, пошук загальнодоступної IP-адреси та оновлення геоданих. Трафік VPN все ще працює; для оновлень вручну, випуску/оновлення WARP і ACME все ще потрібен Інтернет. Для офлайн-інсталяції вузла використовуйте відповідний бінарний файл вузла та `install-node.sh` з його параметрами сполучення. Перегляньте [docs/OFFLINE-INSTALL.md](#guide-docs-offline-install-md).

## Резервна міграція PasarGuard

Спочатку встановіть сумісну цільову панель. Його облікові записи VPN і вхідні канали мають бути порожніми; існуючі веб-налаштування панелі/TLS збережено. запустити:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/migration/install.sh)
```

Виберіть перську або англійську та вкажіть абсолютний резервний шлях ZIP. Пакет міграції містить сценарії та конфігурацію, а не інший двійковий файл панелі. Потрібні Python 3 і розпакувати. Для перетворення в режимі офлайн перенесіть і розпакуйте `vpn-ui-auto-migration.zip`, а потім запустіть його `migrate.sh` безпосередньо за допомогою резервного шляху.

Імпортуються ідентифікатори підтримуваних облікових записів, право власності адміністратора, групи/призначення, хости, хеші паролів і метадані сумісності підписки. Використовуйте попередній пароль адміністратора; хеші не можуть розкрити відкритий пароль. Вузли PasarGuard не імпортуються. Змінений домен/IP вимагає оновлення адреси бази підписки та перевірки експортованих кінцевих точок. Перегляньте перетворену конфігурацію та протестуйте протоколи, які ви фактично використовуєте. Перегляньте [migration/INSTALL-MIGRATION.fa.md](#guide-migration-install-migration-fa-md).

## Експлуатація, резервне копіювання та відновлення

```bash
sudo vpn-ui
systemctl status vpn-ui --no-pager
journalctl -u vpn-ui -n 100 --no-pager
```

Щоб відновити доступ, скористайтеся роздрукованими приватними даними для входу або меню керування. Зупиніть службу перед копіюванням файлів SQLite та збережіть побічні коляски WAL/SHM або зробіть узгоджену резервну копію SQLite. Безпечно зберігайте матеріали TLS, перевизначення служб і бази даних вузлів. Скидання або оновлення трафіку не є відновленням бази даних. Видалення видаляє дані; перевірте його підтвердження, перш ніж продовжити. Перегляньте [accounts-upgrade-guide.md](#guide-accounts-upgrade-guide-md) і [SECURITY.md](#guide-security-md).

## Звільнити активи

| Файл | призначення |
| --- | --- |
| `vpn-ui-amd64` | Повна центральна панель для Linux x86-64 |
| `vpn-ui-arm64` | Повна центральна панель для Linux aarch64 |
| `vpn-ui-node-amd64` | Виділений агент розташування для Linux x86-64 |
| `vpn-ui-node-arm64` | Виділений агент розташування для Linux aarch64 |
| `install-offline.sh` | Інсталятор/оновлення локальної панелі з підтримкою відкату |
| `install-node.sh` | Меню встановлення вузла, оновлення та управління |
| `vpn-ui-auto-migration.zip` | Сценарії перетворення та налаштування PasarGuard |
| `SHA256SUMS` | Контрольні суми SHA-256 для семи артефактів, які можна завантажити вище |

## Збірка, тестування та документація

```bash
git clone --recurse-submodules https://github.com/admin6501/vpn-ui.git
cd vpn-ui
./build.sh --help
./build.sh
```

Використовуйте інструментарій Go з `go.mod` та закріплені підмодулі/патчі безпеки. Повний випуск повинен створити свої ядра, серверні частини та всі геодані; пропущені пакети створюють двійкові файли розробки. Для побудови потрібні онлайн-залежності, інструментарій C та інструменти побудови серверної частини, у тому числі Docker, де потрібно. ACME потрібен Інтернет, навіть якщо в комплекті є клієнт.

Робочий процес випуску перевіряє власну архітектуру, цілеспрямований облік і поведінку дозволів, реальні шляхи до даних рентгенівського випромінювання/вузла, встановлення/оновлення в автономному режимі та поведінку браузера підтримуваними мовами. Для окремого протоколу/матриці розподілу Incus потрібен підготовлений привілейований хост віртуальної машини та Інтернет; його наявність не є доказом того, що кожен запис матриці було виконано повторно. Див. [test_unit/README.md](#guide-test-unit-readme-md), [docs/INDEX.md](#documentation), [api-reference.md](api-reference.md) і [.github/workflows/release.yml](.github/workflows/release.yml).

## Ліцензія

[GPL-3.0](LICENSE). Оригінальний проект і повідомлення третіх сторін залишаються без змін. README від постачальника/підмодуля описують власні компоненти; використовуйте посібники для цієї вилки для встановлення та експлуатації панелі.


## Telegram-бот для продажу

Для Ubuntu та Debian доступний необов’язковий Telegram-бот для продажу й керування послугами VPN-UI з гаманцем. Нове встановлення створює локальну базу та не переносить дані Cloudflare. [Інструкція](#guide-telegram-bot-readme-sales-bot-md).

Окремий бот продажів використовує перську мову та підтримує кілька панелей, категорії, продовження зі збереженням залишку й перенесення. [API](api-reference.md#representative-and-bot-integration), [перенесення](#guide-docs-bot-location-migration-fa-md).

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/scripts/install-telegram-bot.sh -o install-telegram-bot.sh && sudo bash install-telegram-bot.sh
```

<!-- embedded-guides -->
<a id="documentation"></a>
## Документація та посібники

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
<summary>Довідник налаштувань панелі</summary>


<a id="panel-template-1"></a>
<details>
<summary>activity.html</summary>

[web/html/activity.html](web/html/activity.html)

Усі · Скасувати · Закрити · Створити · Видалити · Вимкнено · Редагувати · Немає доданих балансувальників. · Увімкнено · Увійти · Вийти · Назва застосунку · Автоматично видаляти старі записи активності · Трафік заблоковано · Доступний для вибору · Останнє спрямоване підключення · Підключення ще не спрямовувалися · Ручний вибір · Бажаний маршрут · Нещодавно використано · Останній вибір недоступний · Поточний стан балансувальника недоступний · Хто змінив · Власник клієнта · Підтвердити оплату · Клієнт оплатив останню зміну? · Дата й час · Видалити записи активності, що відповідають фільтру? · Видалити журнал за цей місяць · Видалити до дати включно (UTC) · Посилання для завантаження · Подія · Змінені поля · Активне · Немає доступних вихідних з’єднань · Оновити · Приховати з моєї історії · Фільтрувати за обліковим записом · Останні 60 записів та всі записи за останні 24 години захищено від видалення. · Показувати сповіщення про малий залишок · Показувати сповіщення про наближення завершення терміну · Місяць (UTC) · Мій обліковий запис · Далі · This entry is not hidden · Немає оплат, що очікують підтвердження · Операційна система · Ліміт або строк збільшено · Нові клієнти, поновлення та збільшення ліміту або строку залишаються в списку до підтвердження оплати. · Нагадувати про платежі моїх клієнтів · Платформа · Назад · Записувати зміни клієнтів · Залишок трафіку · Показувати сповіщення про автоматичне продовження · Автоматичні поновлення · Restore to history · Термін зберігання в днях · Дозволити цьому обліковому запису переглядати власну історію входів і виходів · Кошик · Під час відновлення клієнта вкажіть новий ліміт трафіку та термін дії. · Мої клієнти · Видалити назавжди · Видалити цей запис назавжди? · Очистити кошик · Видалити назавжди всі записи в цьому розділі? · Адміністратори й реселери · Відновити · Власник невідомий · Електронна пошта · Термін дії · Термін дії (днів) · Продовжити · Клієнти · Загальна витрата · Запасний варіант · Найменше навантаження · Найменший пінг · Випадковий · Кругова система · Днів на 1 ГБ · Вихід · Перемикання при збої · Перемикання шлюзу · Аварійні з’єднання · Основне вихідне з’єднання · Резервні з’єднання за порядком · Зберегти · Успішно · Безлімітний · Ім'я користувача

</details>

<a id="panel-template-2"></a>
<details>
<summary>admins.html</summary>

[web/html/admins.html](web/html/admins.html)

Усі · Скасувати · Підтвердити · Створити · Видалити · Вимкнено · Редагувати · Увімкнено · Завантаження... · Адміністратори · Немає даних. · Немає · Перемістити цей обліковий запис і його клієнтів до кошика? Налаштування, ліміти й терміни дії буде збережено. · Додати адміністратора · Індивідуальні дозволи · Видалити адміністратора · Видалити цього адміністратора? Цю дію не можна скасувати. · Редагувати адміністратора · Псевдонім · Власник панелі · Права доступу · Перепризначити вхідні · Перенести всі вхідні цього адміністратора іншому адміністратору. · Перед видаленням призначте адміністраторам іншу роль. · Видалити цю роль адміністратора? · Назва ролі · Ролі адміністраторів · Суперадміністратор · Усі дозволи активні. Захищені операції доступні лише власнику. · Двофакторна аутентифікація · Ім'я користувача · Групи · Статус

</details>

<a id="panel-template-3"></a>
<details>
<summary>client_activity.html</summary>

[web/html/client_activity.html](web/html/client_activity.html)

Скасувати · Закрити · Видалити · Вимкнено · Увімкнено · Немає даних. · Офлайн · Онлайн · Активність клієнтів · Активність локальних підключень за останні 30 днів. Увімкніть запис у налаштуваннях клієнта. · Місто · Підключення · Перше спостереження · Останнє спостереження · Визначення місця за IP приблизне. · Онлайн-пошук за IP · Якщо ввімкнено, публічні IP без даних щодо місця чи оператора надсилаються до IPWhois через HTTPS під час перегляду відомостей про клієнта. · Область або регіон · Відомості про IP і домени · Оновити · Мережевий оператор · Далі · Немає активності клієнтів для показу · Період спостереження · Помічені домени · Помічені IP-адреси · Назад · Видалити всі журнали активності · Назавжди видалити всі доступні журнали активності клієнтів, зокрема ті, що поза поточним пошуком? · Видалити журнали цього клієнта · Назавжди видалити вибрані журнали активності цього клієнта? · Від (UTC) · До (UTC) · Залиште обидві дати порожніми, щоб видалити вибрані журнали за всі дні. Діапазон включає обидві дати й застосовується до часу початку підключення. · Записувати активність підключень · Тривалість · Час відключення · Історія підключень · Час підключення · Загальне споживання · Час відключення невідомий · Автооновлення · Інтервал · Деталі · Завантаження · Відправка · Хвилини · Секунди · Пошук · Щось пішло не так

</details>

<a id="panel-template-4"></a>
<details>
<summary>clients.html</summary>

[web/html/clients.html](web/html/clients.html)

Скасувати · Коментар · Скопійовано · Копіювати · Видалити · Вичерпано · Вимкнено · Редагувати · Увімкнено · Був(ла) онлайн · Завантаження... · Клієнти · Офлайн · Онлайн · Клієнти з вичерпаним часом або лімітом · Власник невідомий · Додати групу · змінити власника · Типово · Початок використання · Заморозити · Заморожений · Власник / реселер · обліковий запис переміщується до списку нового власника. Плата за попереднє використання залишається на рахунку попереднього посередника. · змінити власника облікового запису · Розморозити · Інформація про обліковий запис · Додати клієнта · Автопоновлення · Залишилося продовжень · днів після першого використання · Цього клієнта буде видалено з усіх вхідних, які його обслуговують: · Видалити клієнта · Щільніші рядки · Електронна пошта · Термін дії · Вхідні · Швидкість завантаження і відвантаження (~10 секунд) · Немає вхідних · Обліковий запис зберігає облікові дані, квоту та історію трафіку, але його ніхто не обслуговує: підключитися він зможе лише після вибору вхідного. · пароль · Кількість протоколів · Загальний трафік · Продовжити · Діють права й баланс представника. За розрахунку днів на ГБ продовження оплачує повний пакет. · Строк пакета (дні) · Обнулити завантаження й віддачу, почати строк пакета заново та ввімкнути клієнта. Ліміт, підключення, доступ і загальна історія зберігаються. · Початковий строк не записаний. Укажіть кількість днів один раз для наступних продовжень. · Просторіші рядки · Пошук за поштою, коментарем або вхідним · вибрано · Посилання · посилання · спільний · Це значення містить використання, для якого не записано вхідне з’єднання. Цю спільну частину вже враховано в загальному обсязі акаунта. · Сортування · Залишок днів (спочатку менше) · Ім’я · Спочатку нові клієнти · Спочатку старі клієнти · Залишок трафіку, % (спочатку менше) · днів · Минув · Ніколи · ім’я користувача VPN · логін · Автооновлення · Інтервал · Масові операції · Очистити · Видалити вичерпані клієнти · Усі клієнти панелі · Лише мої клієнти · Видалити клієнтів із простроченим терміном дії у вибраній області? · Експорт PDF · Експорт TXT · Інформація · Скинути весь трафік клієнтів · Скинути трафік · Ви впевнені, що хочете скинути трафік? · Підписка · Пароль · Скидання · Безлімітний

</details>

<a id="panel-template-5"></a>
<details>
<summary>common/client_audit.html</summary>

[web/html/common/client_audit.html](web/html/common/client_audit.html)

Коментар · Вимкнено · Увімкнути · Увімкнено · Вхідні · Власник клієнта · Облікові дані · Групи · Початковий термін дії · Початковий ліміт · Обмеження · Залишок трафіку · Період поновлення · Автоматичні поновлення · Поточне споживання скинуто до нуля · Початок використання · Заморожений · Електронна пошта · Загальний трафік · Скидання · Статус · Завантажено · Термін дії · Без строку · Загальна квота · Відвантажено · Безлімітний · Використання

</details>

<a id="panel-template-6"></a>
<details>
<summary>common/device_lock.html</summary>

[web/html/common/device_lock.html](web/html/common/device_lock.html)

Вийти · Поточний пароль · Забули PIN? · Панель заблоковано · Скинути PIN пристрою · Розблокувати · Код

</details>

<a id="panel-template-7"></a>
<details>
<summary>common/page.html</summary>

[web/html/common/page.html](web/html/common/page.html)

Закрити · Завантаження застосунків для підписки · Стан балансувальників · Журнал змін клієнтів · Активність клієнтів · Клієнти з вичерпаним часом або лімітом · Журнал входів і виходів · Клієнти із залишком менше ніж 1 ГБ · Клієнти, термін дії яких спливає протягом доби · Платежі до підтвердження · Автоматичні поновлення · Активність · Кошик · Заблокувати панель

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

Адміністратори · Клієнти · Згорнути бічну панель · Налаштування ядра · Огляд · Розгорнути бічну панель · Вхідні · Вийти · Основна навігація · Реселери · Параметри панелі · Конфігурації Xray · Безпека облікового запису · Групи · Вузли та локації · Telegram Бот

</details>

<a id="panel-template-10"></a>
<details>
<summary>component/aSubBlock.html</summary>

[web/html/component/aSubBlock.html](web/html/component/aSubBlock.html)

Підписка

</details>

<a id="panel-template-11"></a>
<details>
<summary>component/aTableSortable.html</summary>

[web/html/component/aTableSortable.html](web/html/component/aTableSortable.html)

Підтвердити · Немає даних. · Скидання

</details>

<a id="panel-template-12"></a>
<details>
<summary>component/aThemeSwitch.html</summary>

[web/html/component/aThemeSwitch.html](web/html/component/aThemeSwitch.html)

Темна · Тема · Ультра темна

</details>

<a id="panel-template-13"></a>
<details>
<summary>component/bulkOpsModal.html</summary>

[web/html/component/bulkOpsModal.html](web/html/component/bulkOpsModal.html)

Закрити · Вибрати всі · Додати до груп · Цільова група · Зміни групи застосовуються до всіх її користувачів. Перед використанням додайте нові вхідні підключення до групи. · Перемістити учасників групи · Усі користувачі з вихідної групи перейдуть до цільової та залишаться учасниками інших груп. · Вилучити з груп · Вихідна група · Групи · сума · Застосувати · Масові операції · Вибрані облікові записи · днів · ETA · Обліковий запис може бути лише на одному вхідному каналі l2tp, pptp або ikev2 одночасно. Кожен із них автентифікується через спільний демон, який не називає вхідний, тому другий ніколи не буде використовуватися. · Додати дні · Додайте трафік · Видалити · Вимкнути · увімкнути · Заморозити · відніміть дні · відніміть трафік · Розморозити · Операція · пропустити вимкнені облікові записи · Пропускати облікові записи для запуску після першого використання · пропустити необмежену кількість облікових записів

</details>

<a id="panel-template-14"></a>
<details>
<summary>component/clientActionIcons.html</summary>

[web/html/component/clientActionIcons.html](web/html/component/clientActionIcons.html)

Скасувати · Видалити · Більше інформації · Прибрати з цього вхідного · Обліковий запис і далі працюватиме на всіх інших вхідних, які його обслуговують. · Експорт PDF · Експорт TXT · Конфігурація AmneziaWG · Налаштування GRE · Конфігурація SSH · Конфігурація WireGuard · QR-Код

</details>

<a id="panel-template-15"></a>
<details>
<summary>component/clientActions.html</summary>

[web/html/component/clientActions.html](web/html/component/clientActions.html)

Скасувати · Підтвердити · Видалити · Офлайн · Онлайн · Заморозити · Розморозити · У мережі, на одному з Xray-входів цього облікового запису. Xray не повідомляє, на якому саме. · Пошкоджено · назавжди видалити облікові записи %INBOUNDS% вхідних і %CLIENTS%? Видалення вхідного повідомлення видаляє всі його облікові записи. Це неможливо скасувати. · Bulk update applied / skipped · Виберіть принаймні один вхідний. · Масові операції · пропущено · Ви впевнені, що хочете видалити всі вичерпані клієнти? · Видалити вичерпані клієнти · Видалити клієнта · Ви впевнені, що хочете видалити клієнт? · Облікові записи не вибрано · обслуговується на %COUNT% вхідних · Обліковий запис може бути лише на одному вхідному каналі l2tp, pptp або ikev2 одночасно. Кожен із них автентифікується через спільний демон, який не називає вхідний, тому другий ніколи не буде використовуватися. · Ви впевнені, що бажаєте скинути трафік усіх клієнтів? · Скинути весь трафік клієнтів · Ви впевнені, що бажаєте скинути трафік клієнтів цього вхідного потоку? · Скинути трафік клієнтів · Скинути трафік · Ви впевнені, що хочете скинути трафік? · Помилка експорту · Доступно · Облікові записи, які буде оброблено · Недостатньо трафіку для всієї операції. Бракує · QR-Код · Скидання

</details>

<a id="panel-template-16"></a>
<details>
<summary>component/trusted_devices.html</summary>

[web/html/component/trusted_devices.html](web/html/component/trusted_devices.html)

Конфігурацію збережено · Поточний пароль · Зберегти · Адміністратор · Дозволити вимикати автоблокування · Застосувати термін до наявних пристроїв · Автоблокування після бездіяльності · Змінити PIN пристрою · Підтвердьте PIN · Цей пристрій · Залишилося днів · Увімкнути довірені пристрої · Довіряти цьому пристрою · Цей пристрій тепер довірений і має встановлений PIN. · Термін минув · Закінчення терміну довіри · Перший вхід · Остання активність · Максимальний час бездіяльності (с) · Мінімальний час бездіяльності (с) · Хвилини · Вимкнути автоблокування · Поточний PIN · Власник панелі · Реселер · Скинути PIN пристрою · Відкликати довіру до пристрою · Відкликати довіру до всіх пристроїв облікового запису · Довіру відкликано · Пошук за іменем або ID облікового запису · Секунди · Довірені пристрої · Термін довіри (дні) · Довірений · Довіра з · Код

</details>

<a id="panel-template-17"></a>
<details>
<summary>core.html</summary>

[web/html/core.html](web/html/core.html)

Скасувати · Закрити · Підтвердити · Завантажити · Завантаження... · Налаштування ядра · відсутній · Додати ядро · уже встановлено на цьому хості. · Ці ядра ще не встановлено на цьому хості: · доступно більше ядер · серверна частина · Вбудовано у VPN-UI · Позначте все · Цей файл генерується. Хибне редагування зупинить ядро, і всі його клієнти втратять зв'язок. · Файл · Ядро не піднялося з цією конфігурацією. · Панель формує цей файл із налаштувань вхідних підключень. Збереження правки заморожує файл: вхідні підключення та клієнти, додані пізніше, до нього не потраплять, а в ядрах, які читають із нього список клієнтів, вони не зможуть підключитися, доки ви не повернете файл до типового. Панель перевіряє те, що може, і повертає попередній текст, якщо ядро не запускається, але конфігурацію, яка запустилась і працює неправильно, вона розпізнати не здатна. · Це ядро не має файлу конфігурації. Його стан задається через netlink ядра Linux або живе всередині самої панелі. · Це ядро поки не має вхідного підключення. Спочатку додайте вхідне підключення, а потім поверніться, щоб редагувати конфігурацію. · Перевизначено · Повернути типове · Зберегти й застосувати · Зберегти це перевизначення, перезаписати файл і перезапустити ядро зараз? · Розширений редактор конфігурації · консоль налаштування · заплутаний WireGuard, створений за допомогою DKMS · Тунелі маршрутизатора з додатковим IPsec · IKEv2/IPsec для рідних клієнтів · L2TP/IPsec телефонне підключення для рідних клієнтів · проксі Telegram MTProto · AnyConnect-сумісний TLS VPN · OpenVPN замість TCP/UDP із профілями .ovpn · Застаріла версія PPTP для старих клієнтів · вбудована служба автентифікації · шлюз SSH вбудований в панель · SSTP над HTTPS · Ядро WireGuard · механізм маршрутизації трафіку Xray · вимкнено · Редагувати конфігурацію · увімкнено · все ще використовується вхідним(ими) %d. Спочатку видаліть їх. · Приховати журнал кроків · Вхідні · Ініціалізація налаштування · Встановлено · IP-переадресація · iproute2 · модулі ядра · Ядро ОС · Журнали · nftables · Журналів ще немає. · Встановіть більше ядер на цьому хості. Все, що вже встановлено, продовжує працювати без змін. · додайте ядра · Тут нічого не показувати. · вибрано інсталяцію · Виберіть ядра VPN, які повинен запускати цей сервер. Встановлюється лише те, що ви вибрали, і ви можете додати або видалити ядра пізніше в будь-який час. Xray, RADIUS і SSH вбудовані в панель і завжди доступні. · Виберіть ядра для встановлення · Вибрано видалення · видалити ядра з цього хосту. Вимоги, спільні з ядром, яке ви зберігаєте (IPsec, наприклад, спільний для L2TP і IKEv2), залишаються на місці. Ядро з вхідними потоками не можна видалити, доки вони не будуть видалені. · видалення ядер · є · завантажте необхідні модулі ядра та ввімкніть IP-переадресацію. Безпечний для багаторазового запуску. · повторно запустіть налаштування · Перезавантажити сервер зараз? Під час перезапуску кожне з’єднання розривається приблизно на хвилину. · Деталі · Xray, OpenVPN, OpenConnect, SSTP і RADIUS не впливають і продовжують працювати. L2TP і PPTP залишаються в автономному режимі, доки ви не перезавантажитеся. · Пізніше · завантажується після перезавантаження · перезавантажте зараз · встановлений пакет · для завершення налаштування потрібне перезавантаження · це ядро не постачає модулі PPP/L2TP, які потрібні L2TP і PPTP. Програма встановлення встановила ядро, яке підтримує, і встановила його як стандартне завантаження. Linux завантажує лише нові модулі під час нового завантаження, тому для завершення потрібно одне перезавантаження. · сервер перезавантажується · Панель буде недоступною протягом приблизно хвилини, а потім повернеться автоматично. Ця сторінка відновиться самостійно. · Оновити · Перезапустити · запустіть налаштування · налаштування завершено · налаштування завершено з помилками; переглянути невдалі кроки · перш ніж ядра VPN зможуть працювати, хост потребує одноразового налаштування. Його безпечно запускати в будь-якому дистрибутиві Linux і можна повторити в будь-який час. · серверну частину VPN ще не налаштовано · Налаштування серверної частини VPN… · спільні вимоги до хоста · Показати журнал кроків · Помилка · неактивний (без вхідних) · Не встановлено · Запущено · зупинено · витягти пакетні демони · увімкнути IP-переадресацію · Налаштувати IPsec (charon) · Завантажити модулі ядра · Зупинити · Статус і контроль кожного основного ядра · Система / Ініціалізація · Налаштування ядер · Зніміть усі позначки · видалити консоль · Видалити Core · Ядра видалені · вхідні дані обслуговуються ядрами, які ви видаляєте. Виберіть, що з ними робити: · Видаліть також вхідні повідомлення · вхідні дані та їхні клієнти видаляються разом із ядром. · Зберігайте вхідні дані · вони залишаються в списку, але припиняють працювати, доки ядро не буде встановлено знову. · ці ядра все ще мають вхідні дані · Зберігається, оскільки ядро, яке у вас все ще є, потребує цього · Видалення ядер... · Версія · заблоковано · Живий лог · ця панель постачає закріплене ядро Xray із закріпленими патчами, включене в бінарний файл. Змінювати або оновлювати основну версію заборонено. · Перезапустіть усі ядра

</details>

<a id="panel-template-18"></a>
<details>
<summary>form/client.html</summary>

[web/html/form/client.html](web/html/form/client.html)

Коментар · Хост · Початок використання · Тривалість · Автоматичне оновлення · Автоматичне поновлення після закінчення терміну дії. (0 = вимкнено)(одиниця: день) · Секрет · зовнішній проксі · Обмеження IP · Вимикає вхідний, якщо кількість перевищує встановлене значення. (0 = вимкнено) · Журнал IP · Журнал історії IP-адрес. (щоб увімкнути вхідну після вимкнення, очистіть журнал) · Очистити журнал · Електронна пошта · Будь ласка, надайте унікальну адресу електронної пошти. · Увімкнено · Залиште порожнім, щоб ніколи не закінчувався · = Необмежено. (одиниця: ГБ) · Порт · Скинути трафік · Щоб знайти URL-адресу вашої підписки, перейдіть до «Деталі». Крім того, ви можете використовувати одне ім'я для кількох клієнтів. · Будь ласка, вкажіть ID чату Telegram. (використовуйте команду '/id' у боті) або (@userinfobot) · Загальна витрата · Пароль авторизації · порожній = динамічна адреса · Натисніть, щоб отримати IP-адреси · Використовуйте адресу реле або CDN в експортованих посиланнях цього облікового запису. Це змінює посилання, а не сервер-слухач. Залиште вимкненим, щоб використовувати адресу сервера. · етикетка (необов'язково), напр. відділення · MTProto проксі · Зміна імені користувача змінює облікові дані автентифікації. · Telegram Ідентифікатор чату · Оновіть конфігурацію на кожному пристрої після зміни цього імені користувача. · Загальнодоступна адреса IPv4 клієнтського маршрутизатора. Залиште поле порожнім для динамічної адреси в спільному тунелі. · Додаткове ім’я користувача автентифікації NaiveProxy. Залиште поле порожнім, щоб використовувати електронну адресу облікового запису. Ім’я користувача має бути унікальним у цьому вхідному повідомленні. · Днів на 1 ГБ · Найменший акаунт, який цей реселер може створити. · Виберіть дату · Прострочений · Підписки · Пароль · Примітка · Скидання · Беспека · Використання · Ім'я користувача

</details>

<a id="panel-template-19"></a>
<details>
<summary>form/inbound.html</summary>

[web/html/form/inbound.html](web/html/form/inbound.html)

Увімкнути · Слухати IP · Прийняти · Обмеження доступу · Акаунти · Рекламуйте клієнтам інший хост або порт, ніж той, який прослуховується. · Вимкнено · зовнішній проксі · скільки пристроїв або адрес тут може містити один обліковий запис і що відбувається в обмеженні. · як переміщуються байти, а також параметри сокетів і остаточна маска, які їдуть разом з цим. · Ідентичність · порт IKE (UDP), стандарт 500. Спеціальні клієнти можуть використовувати інший порт; кожен вхідний може використовувати свій власний. · Обмеження IP · Стратегія обмеження IP · Слухає · Максимальна одночасна IP-адреса клієнта на обліковий запис для цього вхідного. 0 = немає обмежень. Власне обмеження IP-адреси клієнта перекриває це значення за замовчуванням. Пристрої за одним NAT спільно використовують одну IP-адресу та вважаються одним, тому це обмеження адрес, а не пристроїв. · більшість клієнтів використовують порт 1701 · більшість клієнтів використовують порт 1723 · перенесено · Порт NAT-T · порт NAT-Traversal (UDP), стандарт 4500. Використовується після виявлення NAT між клієнтом і сервером. · Мережа · новий вхідний · ще не створено. Це те, що ви друкуєте. · Порт · Протокол · Спеціальні параметри · Квота та виставлення рахунків · Відхилити · Беспека · Окремі порти · Налаштування · Винюхування · SSTP тунелює PPP через TLS; клієнт підключається через TLS до цього порту TCP. Більшість клієнтів використовують порт 443 (порт HTTPS). · зберігається у вхідному рядку та однаково для кожного протоколу. · TCP і UDP є різними транспортними засобами, тому обидва можуть прив’язувати однаковий номер порту. Вимкнено (за замовчуванням): вони спільно використовують один порт. Увімкнено: надати TCP власний порт. · адреси та резолвери цього вхідного повідомлення передають своїм клієнтам. · сертифікат і секрети, які автентифікує цей протокол. · TLS, REALITY і сертифікат, який представляє цей вхідний код. · Транспорт · порт UDP, який прослуховує цей інтерфейс AmneziaWG. 51821 є конвенцією, але кожен вхідний awg є власним інтерфейсом і потребує свого ВЛАСНОГО порту, тому додаткові вхідні дані мають відрізнятися. · порт UDP, який прослуховує цей інтерфейс WireGuard. 51820 є конвенцією, але кожен вхідний файл wg-c має свій власний інтерфейс і потребує власного порту, тому додаткові вхідні канали мають відрізнятися. · те, що ядро зчитує зі з’єднання для маршрутизації. · як називається цей вхідний зв’язок і де він прослуховується. · Коли обліковий запис уже досяг ліміту IP-адрес і підключається нова IP-адреса клієнта: відхиліть нову або прийміть її та від’єднайте найстарішу IP-адресу цього облікового запису (усі його з’єднання). Застосовується до кожного облікового запису на цьому вхідному каналі. · Тривалість · Останнє скидання · Залиште порожнім, щоб ніколи не закінчувався · = Необмежено. (одиниця: ГБ) · Залиште порожнім, щоб слухати всі IP-адреси · Щодня · Щогодини · Щомісяця · Ніколи · Щотижня · Автоматично скидати лічильник трафіку через певні проміжки часу · Скидання трафіку · Застосовувати після · Обмежити кожен обліковий запис цього вхідного підключення фіксованою швидкістю. Обмеження діє на кожен обліковий запис окремо: кожен клієнт отримує власну швидкість, а не спільний ліміт. · Завантаження · Швидкість завантаження на обліковий запис, у KB/s. 0 = без обмежень. · = Обмежувати від початку. (одиниця: GB) · Задати швидкість завантаження та вивантаження окремо. Якщо вимкнено, одна швидкість обмежує кожен напрямок окремо (це не сумарне значення). · Окремо за напрямками · Обмеження швидкості · Вивантаження · Швидкість вивантаження на обліковий запис, у KB/s. 0 = без обмежень. · Швидкість · Швидкість на обліковий запис, у KB/s. Обмежує завантаження та вивантаження окремо, кожне на цій швидкості. 0 = без обмежень. · Загальна витрата · Рахувати трафік за підвищеною ставкою після того, як клієнт перевищить поріг. Трафік до порога рахується звичайно. · = Застосувати до всього трафіку. (одиниця: GB) · Множник трафіку · Множник · У скільки разів трафік понад поріг списується з квоти клієнта. Наприклад, 2 зараховує 10 MB використання як 20 MB. · Порт TCP · Порт UDP · Цей сервер · сервер/розташування · Виберіть дату · Примітка

</details>

<a id="panel-template-20"></a>
<details>
<summary>form/inbound_legacy.html</summary>

[web/html/form/inbound_legacy.html](web/html/form/inbound_legacy.html)

Увімкнути · Слухати IP · Прийняти · Вимкнено · порт IKE (UDP), стандарт 500. Спеціальні клієнти можуть використовувати інший порт; кожен вхідний може використовувати свій власний. · Обмеження IP · Стратегія обмеження IP · Максимальна одночасна IP-адреса клієнта на обліковий запис для цього вхідного. 0 = немає обмежень. Власне обмеження IP-адреси клієнта перекриває це значення за замовчуванням. Пристрої за одним NAT спільно використовують одну IP-адресу та вважаються одним, тому це обмеження адрес, а не пристроїв. · більшість клієнтів використовують порт 1701 · більшість клієнтів використовують порт 1723 · Порт NAT-T · порт NAT-Traversal (UDP), стандарт 4500. Використовується після виявлення NAT між клієнтом і сервером. · Порт · Відхилити · Окремі порти · SSTP тунелює PPP через TLS; клієнт підключається через TLS до цього порту TCP. Більшість клієнтів використовують порт 443 (порт HTTPS). · TCP і UDP є різними транспортними засобами, тому обидва можуть прив’язувати однаковий номер порту. Вимкнено (за замовчуванням): вони спільно використовують один порт. Увімкнено: надати TCP власний порт. · порт UDP, який прослуховує цей інтерфейс AmneziaWG. 51821 є конвенцією, але кожен вхідний awg є власним інтерфейсом і потребує свого ВЛАСНОГО порту, тому додаткові вхідні дані мають відрізнятися. · порт UDP, який прослуховує цей інтерфейс WireGuard. 51820 є конвенцією, але кожен вхідний файл wg-c має свій власний інтерфейс і потребує власного порту, тому додаткові вхідні канали мають відрізнятися. · Коли обліковий запис уже досяг ліміту IP-адрес і підключається нова IP-адреса клієнта: відхиліть нову або прийміть її та від’єднайте найстарішу IP-адресу цього облікового запису (усі його з’єднання). Застосовується до кожного облікового запису на цьому вхідному каналі. · Тривалість · Останнє скидання · Залиште порожнім, щоб ніколи не закінчувався · = Необмежено. (одиниця: ГБ) · Залиште порожнім, щоб слухати всі IP-адреси · Щодня · Щогодини · Щомісяця · Ніколи · Щотижня · Автоматично скидати лічильник трафіку через певні проміжки часу · Скидання трафіку · Застосовувати після · Обмежити кожен обліковий запис цього вхідного підключення фіксованою швидкістю. Обмеження діє на кожен обліковий запис окремо: кожен клієнт отримує власну швидкість, а не спільний ліміт. · Завантаження · Швидкість завантаження на обліковий запис, у KB/s. 0 = без обмежень. · = Обмежувати від початку. (одиниця: GB) · Задати швидкість завантаження та вивантаження окремо. Якщо вимкнено, одна швидкість обмежує кожен напрямок окремо (це не сумарне значення). · Окремо за напрямками · Обмеження швидкості · Вивантаження · Швидкість вивантаження на обліковий запис, у KB/s. 0 = без обмежень. · Швидкість · Швидкість на обліковий запис, у KB/s. Обмежує завантаження та вивантаження окремо, кожне на цій швидкості. 0 = без обмежень. · Загальна витрата · Рахувати трафік за підвищеною ставкою після того, як клієнт перевищить поріг. Трафік до порога рахується звичайно. · = Застосувати до всього трафіку. (одиниця: GB) · Множник трафіку · Множник · У скільки разів трафік понад поріг списується з квоти клієнта. Наприклад, 2 зараховує 10 MB використання як 20 MB. · Порт TCP · Порт UDP · Цей сервер · сервер/розташування · Виберіть дату · Протокол · Примітка

</details>

<a id="panel-template-21"></a>
<details>
<summary>form/outbound.html</summary>

[web/html/form/outbound.html](web/html/form/outbound.html)

Маскування · Клієнти · Шифрування · Хост · Немає · Електронна пошта · UUID · Версія · Потік · серцебиття · Назва інтерфейсу · Випадково · TCP неактивність підтримки активності (секунди) · TCP інтервал підтримки активності (секунди) · час очікування непідтверджених даних TCP (мілісекунди) · Тип · Адреса · Інтервал · Клієнт · Мережа · Порт · Публічний ключ · Без заголовка gRPC · Макс. паралельних · Макс. з'єднань · Дія · Стратегія адресного порту · TUIC вимагає непорожнього ALPN. Використовуйте h3. · Застосувати до · Масив · Пароль авторизації · Авторитет · BBR (Авто) · двійкові дані · Швидкість завантаження Brutal · Швидкість надсилання Brutal · Правила домену, розділені комами, напр. домен:example.com,повний:example.com · Паралелізм · Затори · Спеціальна таблиця · Спеціальні таблиці · Множник CWND · Налагодження · Затримка · Затримка (мс) · Проксі-сервер дозвону · Вимкнути шлях MTU Dis · Низхідний канал (MB/s) · Швидкість завантаження · Список конфігурацій ECH · Введіть відбитки пальців SHA256 (base64) · Примусово Brutal · Фрагмент · Користувацький заголовок · Заголовок DNS · Заголовок DTLS 1.2 · Заголовок SRTP · Заголовок uTP · Заголовок WeChat Video · Заголовок WireGuard · Період серцебиття · Інтервал стрибків (s) · Хоп-порти · Час очікування неактивного сеансу, у секундах. Залиште порожнім для 30. Значення має перевищувати 5; бібліотека сеансу замінює менші значення на 30. · Мінімальна кількість неактивних сеансів для повторного використання. Кожен споживає пам'ять і з'єднання. Залиште порожнім для типового значення. · Інтервал перевірки неактивних сеансів, у секундах. Залиште порожнім для 30. Значення має перевищувати 5. Цей параметр клієнта не обов’язково збігається з сервером. · Перевірка холостого ходу · Час простою · Початкове вікно з’єднання · Початкове вікно приймання з’єднання · Початкове вікно приймання потоку · Вікно ініціалізації потоку · IP-адреси заблоковано · Підтримка активності · Період Keep Alive · Період Keep Alive (s) · Інтервал підтримки активності, у секундах. Залиште поле порожнім для основного значення за замовчуванням 10. · Довжина · Вікно Макса Конна · Максимальна кількість з’єднань · Макс. байт кожного повідомлення · Максимальний час простою (с) · Максимальна кількість вхідних потоків · Максимальний час запиту · Максимальна багаторазова кількість секунд · Максимальний час повторного використання · Максимальне вікно надсилання · Макс Спліт · Максимальне отримання потоку · Максимальне вікно потоку · Мін. простою · Мінімальний інтервал завантаження (Ms) · mKCP Оригінал · mldsa65 Перевірити · Режим · Мультирежим · ALPN має відповідати серверу. Використовуйте h3, якщо сервер не налаштовано інакше. Невідповідність викликає помилку рукостискання TLS. · Власний режим використовує дейтаграми QUIC для UDP. Режим quic передає UDP через надійні потоки QUIC; втрата пакетів може призвести до затримки наступних пакетів. · Без налаштування ядра · Без повторного використання · Шум · Шуми · Обфускація пароля · Додаткове окреме ім’я користувача NaiveProxy. Залиште поле порожнім, щоб використовувати електронну адресу облікового запису як базове ім’я користувача HTTP. · Відкривайте новий сеанс для кожного підключення замість повторного використання неактивного сеансу. Це додає рукостискання та може допомогти, коли сервер або мережевий пристрій неправильно обробляє повторне використання сеансу. · пакет · Пакети · Макс · Підкладка Мін · Однолітки · Проникати · Закріпіть ключ хоста сервера SSH за допомогою відбитка пальця SHA256 або застарілого MD5. Залиште поле порожнім, щоб довіряти першому спостережуваному ключу, який реєструється для подальшого закріплення. Невідповідний закріплений ключ відмовляє у з’єднанні. · закріплений Peer Cert Sha256 · Алгоритм контролю заторів QUIC. Сервер повинен це підтримувати; вибрані алгоритми можуть відрізнятися за напрямком. · Параметри QUIC · Хребет Ренд · Перенаправлення · Зарезервовано · Резолвери · Тип відповіді · Позначка маршруту · правила · Надішліть перший запит із рукостисканням TLS, щоб заощадити одну поїздку туди й назад. Цей перший запит можна відтворити повторно. Увімкнути, лише якщо сервер підтримує це. · Індикація імені сервера · Сервери · Короткий ID · Один qtype (наприклад, 28) або список/range (наприклад, 1,3,23-24) · Рядок · TCP Маски · Електронна пошта облікового запису на сервері, яка використовується для обліку трафіку. Це також стандартне ім’я користувача HTTP Basic. · UDP Хоп · UDP Максимальний інтервал стрибків (с) · UDP Мінімальний інтервал стрибків (с) · UDP Порт переходу · UDP Маски · UDP над TCP · Реле UDP · Вихідна лінія (MB/s) · 0 (режим BBR), наприклад, 100 Мбіт/с · 0 = за замовчуванням · перевірте сертифікат однорангового користувача за назвою · Vision Попереднє підключення · Насіння Vision · HTTP-транспорт клієнта: TCP використовує HTTP/2 через TLS; UDP використовує HTTP/3 через QUIC і вимагає робочого UDP. Сервер повинен підтримувати вибрані транспорти. Це також оновлює параметри транспорту та ALPN. · Робітники · X-заповнення байтів · Об'єкт XHTTP · Паралелізм xudp · зберегти збережене · мультиплексор · назва служби · Стратегія · Домен · Ігнорується, поки встановлено проксі-сервер набору номера: проксі-сервер набору номера має пріоритет, а інтерфейс ніколи не прив’язується. · Посилання · Надіслати через · Сервер · адреса сервера SSH · Автентифікація · Закритий ключ · PIN-код ключа хоста · Ключова фраза-пароль · Пароль · порт SSH · Статус · Ім'я користувача · Тег · Унікальний тег · видаліть збережений секрет · Імпортувати з файлу · Виберіть файл · Зміна типу тунелю замінює цей тунель. Кожне поле потрібно вводити заново, включаючи ключі та паролі, оскільки збережені належать до попереднього протоколу. · Відкрийте основні налаштування · цей вихідний зв’язок уже закріплений на пристрої тунелю, тому залиште це поле порожнім, якщо вам не потрібна конкретна адреса джерела. Тоді це має бути адреса, яку містить сам тунель; все інше, включаючи ім’я хоста, ігнорується, а тунель використовується як є. · Статус тунелю · Елементи, розділені комами · Дозволені IP-адреси · Стратегія домену · Кінцева точка · Спільний ключ · Приватний ключ · Шлях · Протокол · Скидання · Беспека · Протокол передачи

</details>

<a id="panel-template-22"></a>
<details>
<summary>form/protocol/anytls.html</summary>

[web/html/form/protocol/anytls.html](web/html/form/protocol/anytls.html)

Кількість клієнтів · Камуфляж для розмірів запису TLS перших кількох записів сеансу, це частина, яку цензор може вимірювати, нічого не розшифровуючи. Кожен рядок — це одне правило: «stop=N» завершує доповнення після N-го запису, а «N=min-max» визначає діапазон розмірів запису, до якого додається N (коми розділяють один запис на кілька). Схема сервера є авторитетною, тому клієнт, який підключається за іншою схемою, отримує цю схему під час рукостискання. Залиште його порожнім, якщо у вас немає причини: вбудована схема за замовчуванням — це схема, яку використовують усі інші, а унікальна схема — сама по собі відбиток пальця. · одне правило на рядок. Порожнє не означає «без доповнення»: це означає вбудовану схему за замовчуванням, на якій має залишатися більшість розгортань. · Схема заповнення · Пароль · Клієнт · Електронна пошта · AnyTLS вимагає шифрування TLS. Прослуховувач відкритого тексту A підходить лише за надійним термінатором TLS. Відкриття безпосередньо в Інтернеті усуває шифрування та маскування. · Clash і mihomo не експортують цю непідтримувану комбінацію AnyTLS. Використовуйте TCP із TLS для цих клієнтів. Необроблені підписки залишаються доступними для сумісних клієнтів. · Це вхідне повідомлення не використовує TLS

</details>

<a id="panel-template-23"></a>
<details>
<summary>form/protocol/awg.html</summary>

[web/html/form/protocol/awg.html](web/html/form/protocol/awg.html)

Хост · Прийняти · дозволити підключеним клієнтам зв’язуватися один з одним · також охоплювати клієнтів інших вхідних каналів (обидва вхідні канали мають увімкнути це) · Альтернативні кінцеві точки (хост:порт реле/CDN), записані в згенеровану конфігурацію клієнта та QR замість адреси цього сервера. Клієнти набирають перше, що працює. Вимкніть, щоб використовувати хост панелі. · призначається автоматично під час збереження · безперервний блок з автоматичним керуванням. Зростає автоматично в міру додавання клієнтів. · Клієнт клієнту · перехресний вхідний · Параметри DPI-обфускації. Вони мають збігатися на клієнті, який автоматично вставляється в згенеровану конфігурацію та QR, тому вам рідко потрібно їх торкатися. Чарівні заголовки (H1-H4) карбуються сервером. · зовнішній проксі · Діапазон IP · попередній ключ · Відхилити · відкритий ключ сервера · Ліміт користувача · Стратегія обмеження користувача · коли для облікового запису вже досягнуто ліміту пристроїв і підключається інший пристрій: відхиліть новий або прийміть його та відключіть найстаріший пристрій цього облікового запису. · Порт · Додатковий симетричний захист. Сервер генерує спільний ключ для кожного облікового запису; ручний ключ не потрібен. · Слоти пристроїв на обліковий запис. Кожен слот отримує власні ключі, конфігурацію та IP-адресу тунелю. Використовуйте окрему конфігурацію на кожному пристрої; повторне використання однієї конфігурації спільно використовує один слот. · Кількість небажаних пакетів, надісланих до рукостискання AmneziaWG. · Небажані дані додаються до початкового пакету рукостискання. · Небажані дані додаються до відповіді на рукостискання. · Згенерований сервером заголовок для пакета cookie. · Згенерований сервером заголовок для початкового рукостискання. · Згенерований сервером заголовок для відповіді на рукостискання. · Згенерований сервером заголовок для транспортних пакетів. · Максимальний розмір небажаного пакета, у байтах. · Мінімальний розмір небажаного пакета в байтах. · Відкритий ключ сервера генерується автоматично, коли вхідний файл зберігається. · Примітка

</details>

<a id="panel-template-24"></a>
<details>
<summary>form/protocol/dokodemo.html</summary>

[web/html/form/protocol/dokodemo.html](web/html/form/protocol/dokodemo.html)

Порт призначення · Мережа · Порт · Порт-перехід · Цільова адреса · Дотримуйтеся перенаправлення

</details>

<a id="panel-template-25"></a>
<details>
<summary>form/protocol/gre.html</summary>

[web/html/form/protocol/gre.html](web/html/form/protocol/gre.html)

0 = ядро за замовчуванням · дозволити підключеним клієнтам зв’язуватися один з одним · Дозволити без шифрування · також приймайте GRE, загорнутий у UDP (FOU), для вузлів за NAT, які не можуть передати протокол 47. ЛИШЕ LINUX ТА OPENWRT: MikroTik, Cisco та Keenetic не реалізують FOU, тому це окремо від комутатора IPsec, а не в комплекті з ним. Однолітки, які не використовують його, залишаються незмінними. Вимагає, щоб загальнодоступна IP-адреса однорангового вузла була заповнена в обліковому записі: одноранговий вузол, залишений порожнім (динамічний), завжди обслуговується через звичайний GRE, оскільки трафік, загорнутий у UDP, не несе нічого, з чого сервер може дізнатися змінну адресу. · також охоплювати клієнтів інших вхідних каналів (обидва вхідні канали мають увімкнути це) · призначається автоматично під час збереження · безперервний блок з автоматичним керуванням. Зростає автоматично в міру додавання клієнтів. · Клієнт клієнту · перехресний вхідний · порт FOU · Діапазон IP · IPsec PSK · Продовжуйте приймати тунелі, які надходять БЕЗ IPsec. Вимкніть це, щоб вимагати шифрування: голі пакети протоколу 47 тоді відкидаються, тому будь-який маршрутизатор, налаштований для простого GRE, перестає працювати. Залиште його ввімкненим під час перенесення наявних клієнтів. · залиште 0, щоб ядро ​​вибрало, що майже завжди правильно: правильне значення відрізняється для кожного режиму (1476 для простого GRE, менше для FOU або IPsec), і ядро ​​вже знає, яке з них застосовне. GRE не узгоджує MTU, тому встановіть його також на маршрутизаторі, якщо ви змінюєте його. · зовнішній TTL інкапсульованих пакетів. · однорангові маршрутизатори · інкапсуляція UDP · порт UDP, який прив’язує слухач FOU. Має відповідати encap-dport на одноранговому пристрої. · Ліміт користувача · загорніть тунель у IPsec (транспортний режим ESP) на спільному демоні панелі strongSwan. На маршрутизаторі це вузол IPsec плюс політика для протоколу GRE з tunnel=no. · Однорангові маршрутизатори дозволені для облікового запису. Кожен використовує одну адресу тунелю. Налаштуйте загальнодоступну IP-адресу кожного вузла в обліковому записі клієнта. Zero резервує 16 слотів; максимум 64. · Спільний ключ для автентифікації маршрутизатора. Ключ генерується автоматично; замініть його, якщо вам потрібен інший ключ. · FOU (інкапсуляція UDP) · Попередньо спільний ключ IPsec · IPsec

</details>

<a id="panel-template-26"></a>
<details>
<summary>form/protocol/http.html</summary>

[web/html/form/protocol/http.html](web/html/form/protocol/http.html)

Дозволити прозорість · Пароль · Ім'я користувача

</details>

<a id="panel-template-27"></a>
<details>
<summary>form/protocol/hysteria.html</summary>

[web/html/form/protocol/hysteria.html](web/html/form/protocol/hysteria.html)

Кількість клієнтів · Авт · Клієнт · Електронна пошта · Версія

</details>

<a id="panel-template-28"></a>
<details>
<summary>form/protocol/ikev2.html</summary>

[web/html/form/protocol/ikev2.html](web/html/form/protocol/ikev2.html)

Хост · Немає · Прийняти · Оголошуйте альтернативну адресу сервера (хост ретрансляції/переадресації портів) в експортованих облікових даних та інформації облікового запису замість хоста панелі. Додайте один запис для кожної кінцевої точки. · дозволити підключеним клієнтам зв’язуватися один з одним · також охоплювати клієнтів інших вхідних каналів (обидва вхідні канали мають увімкнути це) · призначається автоматично під час збереження · Режим автентифікації · безперервний блок з автоматичним керуванням (10.6.x). Зростає автоматично в міру додавання клієнтів. · Джерело сертифіката · Клієнт клієнту · Вміст · перехресний вхідний · EAP-MSCHAPv2 (ім’я користувача/пароль) · зовнішній проксі · Створити · Створити самопідписаний сертифікат · Як автентифікуються клієнти. EAP-MSCHAPv2 використовує ім’я користувача/пароль кожного облікового запису. PSK використовує один спільний секрет для всіх. EAP-TLS вимагає сертифікат клієнта для кожного пристрою. · Діапазон IP · спільний сертифікат (EAP-TLS) · Шлях · PSK (загальний секрет) · Відхилити · сертифікат TLS · Ліміт користувача · Стратегія обмеження користувача · коли для облікового запису вже досягнуто ліміту пристроїв і підключається інший пристрій: відхиліть новий або прийміть його та відключіть найстаріший пристрій цього облікового запису. · Порт · Сертифікат · автоматичне визначення сервера IP · Шлях сертифіката · Ключовий шлях · Адреса сервера (SAN) · Сертифікат сервера · Ключ сервера · загальний секрет для всіх клієнтів · Максимальна кількість одночасних пристроїв на обліковий запис, кожен із власним IP-адресою тунелю. За замовчуванням 10, максимум 64. Нуль резервує 16 IP-адрес на обліковий запис і не означає необмежену кількість. · Використовуйте шляхи сертифіката панелі TLS · Усі пристрої використовують один і той же попередній ключ. Цей вхідний канал має один обліковий запис, який володіє маршрутизацією, квотою трафіку та обмеженнями на пристрої. Відредагуйте обліковий запис у звичайному режимі; пристрої не вводять окремі імена користувачів або паролі. · PSK використовує один спільний ключ для кожного пристрою · Прострочений · Самопідписаний · попередній спільний ключ · Примітка

</details>

<a id="panel-template-29"></a>
<details>
<summary>form/protocol/l2tp.html</summary>

[web/html/form/protocol/l2tp.html](web/html/form/protocol/l2tp.html)

Хост · Прийняти · Оголошуйте альтернативну адресу сервера (хост ретрансляції/переадресації портів) в експортованих облікових даних та інформації облікового запису замість хоста панелі. Додайте один запис для кожної кінцевої точки. · дозволити клієнтам підключатися без шифрування IPsec (необроблений L2TP на порту 1701) · дозволити підключеним клієнтам зв’язуватися один з одним · Дозволити Raw (без PSK) · також охоплювати клієнтів інших вхідних каналів (обидва вхідні канали мають увімкнути це) · Клієнт клієнту · перехресний вхідний · зовнішній проксі · Діапазон IP · IPsec PSK · Відхилити · Ліміт користувача · Стратегія обмеження користувача · коли для облікового запису вже досягнуто ліміту пристроїв і підключається інший пристрій: відхиліть новий або прийміть його та відключіть найстаріший пристрій цього облікового запису. · Порт · Залиште поле порожнім, щоб автоматично призначити діапазон. Новий діапазон додається, коли поточний діапазон заповнюється. · Максимальна кількість одночасних пристроїв на обліковий запис, кожен із власним IP-адресою тунелю. За замовчуванням 10, максимум 64. Нуль резервує 16 IP-адрес на обліковий запис і не означає необмежену кількість. · IPsec · попередній спільний ключ · Примітка

</details>

<a id="panel-template-30"></a>
<details>
<summary>form/protocol/mtproto.html</summary>

[web/html/form/protocol/mtproto.html](web/html/form/protocol/mtproto.html)

Хост · Альтернативні кінцеві точки (хост:порт реле/CDN), записані в посиланнях tg:// кожного облікового запису замість адреси цього сервера. Обліковий запис із власним набором зовнішнього проксі використовує це замість цього. Вимкніть, щоб використовувати хост панелі. · зовнішній проксі · Порт · Рекламна мітка враховується, лише якщо трафік іде через проміжні релеї Telegram, а цей шлях є властивістю самого процесу проксі. Поки мітку задано, усі облікові записи цього вхідного виходять напряму з цього сервера, і ваші правила вихідної маршрутизації не діють на жоден з них. Telegram виводить ключ сесії проміжного проксі з вихідних IP та порту цього сервера, тому надсилання такого трафіку через Xray змінить порт і зламає рукостискання. Очистіть рекламну мітку, щоб маршрутизувати цей вхідний через Xray. · Рекламна мітка вимикає маршрутизацію Xray для цього вхідного · Класичний режим · Початковий обфускований транспорт (без префікса в секреті). Підтримується всюди, але найлегше розпізнається DPI. Вимкнено означає, що проксі відмовить простому секрету. · Захищений режим (dd) · Режим випадкового доповнення (префікс dd у секреті). Приховує від DPI характерні довжини пакетів. · Режим FakeTLS (ee) · FakeTLS (префікс ee у секреті): трафік має вигляд звичайної сесії HTTPS до домену нижче. Найстійкіший до блокувань режим. · Домен FakeTLS · Домен, під який маскуються посилання FakeTLS; він закодований у кожному секреті ee цього вхідного. Виберіть справжній доступний сайт HTTPS, правдоподібний і сам не заблокований. Зміна домену робить недійсними вже видані посилання ee. · Ліміт користувача · Максимум одночасних IP клієнта на обліковий запис, його застосовує сам проксі (зайве підключення відхиляється). Типове значення 10; 0 не означає без обмежень, а дозволяє 16. Пристрої за одним NAT зі спільним IP рахуються як один. · Примітка

</details>

<a id="panel-template-31"></a>
<details>
<summary>form/protocol/naive.html</summary>

[web/html/form/protocol/naive.html](web/html/form/protocol/naive.html)

Кількість клієнтів · 404 не знайдено · каталог на цьому сервері, який служить статичним сайтом. Для цього потрібен index.html або кореневий шлях повертає список каталогу, чого не робить жоден справжній веб-сайт. Усе в каталозі доступне для читання, тому не вказуйте його на те, що ви б не опублікували. · Каталог · фіксований рядок · Маскарад · Мережа · Пароль · Тіло відповіді · повертається дослівно для кожного шляху, тому весь сайт є однією сторінкою. Хороший, як швидкий заповнювач, слабкий, як камуфляж: хост, який відповідає на кожну URL-адресу однаковими байтами, легко помітити. · зворотний проксі · статичні файли · TCP,UDP (обидва) · сайт для ретрансляції. Виберіть той, який відповідає імені хосту цього сервера, швидко завантажується та не блокується там, де перебувають ваші користувачі: кожен неавтентифікований запит, у тому числі запит цензора, отримується з нього в реальному часі. Запити надсилаються з цього сервера, тому його адресу бачить вихідний сайт. · Тип · Вихідна URL-адреса · Ім'я користувача · що отримують неавтентифіковані відвідувачі. 404 повертає звичайне повідомлення Не знайдено. Static Files обслуговує каталог із диска цього сервера. Зворотний проксі отримує реальний сайт і передає його, що є найпереконливішим варіантом, який варто вибрати, якщо у вас є сайт, на який можна вказати. Fixed String повертає одне стандартне тіло для кожного шляху. · яку версію HTTP говорить слухач. TCP обслуговує HTTP/2 замість TLS, що є тим, що наївний клієнт використовує за замовчуванням і що змішується скрізь. UDP обслуговує HTTP/3 замість QUIC: швидше на шляху з втратами, але деякі мережі гальмують або блокують UDP/443. Обслуговування обох дає змогу клієнту вибрати та повернутися самостійно. · Клієнт · Електронна пошта · NaiveProxy використовує базову автентифікацію HTTP. Кодування Base64 не є шифруванням. Прослуховувач відкритого тексту A належить лише за надійним термінатором TLS; відкриваючи його в Інтернеті, відкриваються паролі облікових записів. · Без TLS кожен пароль облікового запису надсилається в відкритому вигляді

</details>

<a id="panel-template-32"></a>
<details>
<summary>form/protocol/openconnect.html</summary>

[web/html/form/protocol/openconnect.html](web/html/form/protocol/openconnect.html)

Хост · Немає · Прийняти · Оголошуйте альтернативну адресу сервера (хост ретрансляції/переадресації портів) в експортованих облікових даних та інформації облікового запису замість хоста панелі. Додайте один запис для кожної кінцевої точки. · дозволити підключеним клієнтам зв’язуватися один з одним · також охоплювати клієнтів інших вхідних каналів (обидва вхідні канали мають увімкнути це) · призначається автоматично під час збереження · безперервний блок з автоматичним керуванням (10.4.x). Зростає автоматично в міру додавання клієнтів. · Джерело сертифіката · Клієнт клієнту · Вміст · перехресний вхідний · зовнішній проксі · Створити самопідписаний сертифікат · Діапазон IP · Шлях · Відхилити · сертифікат TLS · Ліміт користувача · Стратегія обмеження користувача · коли для облікового запису вже досягнуто ліміту пристроїв і підключається інший пристрій: відхиліть новий або прийміть його та відключіть найстаріший пристрій цього облікового запису. · Порт · Сертифікат · Шлях сертифіката · Ключовий шлях · Сертифікат сервера · Ключ сервера · Максимальна кількість одночасних пристроїв на обліковий запис, кожен із власним IP-адресою тунелю. За замовчуванням 10, максимум 64. Нуль резервує 16 IP-адрес на обліковий запис і не означає необмежену кількість. · Використовуйте шляхи сертифіката панелі TLS · Прострочений · Самопідписаний · Примітка

</details>

<a id="panel-template-33"></a>
<details>
<summary>form/protocol/openvpn.html</summary>

[web/html/form/protocol/openvpn.html](web/html/form/protocol/openvpn.html)

Хост · Прийняти · AEAD, сучасний · Усі пристрої · дозволити підключеним клієнтам зв’язуватися один з одним · також охоплювати клієнтів інших вхідних каналів (обидва вхідні канали мають увімкнути це) · призначається автоматично під час збереження · CBC, спадок · Джерело сертифіката · Сертифікати · Конфігурація клієнта · Клієнт клієнту · Вміст · Вміст: вставте або згенеруйте PEM, що зберігається на панелі. Шляхи до файлів: вкажіть OpenVPN на існуючі файли сертифікатів, які вже є на сервері — нічого не генерується та не записується. · перехресний вхідний · Спеціальний · зовнішній проксі · Шляхи до файлів · Зрозуміла назва · Створити самопідписаний ЦС · Діапазон IP · Ім’я, яке відображається для імпортованого профілю в OpenVPN Connect, записане в .ovpn як `setenv FRIENDLY_NAME`. Залиште поле порожнім, щоб пропустити його, і програма повернеться до імені файлу. · нові пристрої · старі пристрої · Відхилити · Конфігурація TCP (.ovpn) · Конфігурація UDP (.ovpn) · Ліміт користувача · Стратегія обмеження користувача · коли для облікового запису вже досягнуто ліміту пристроїв і підключається інший пристрій: відхиліть новий або прийміть його та відключіть найстаріший пристрій цього облікового запису. · оберніть канал керування TLS у попередньо спільний ключ, який приховує рукостискання від зондів. Необов’язково: вимкніть, ключ не потрібен. Якщо змінити це під час вхідного повідомлення, кожен клієнт має повторно імпортувати свій профіль. · Порт · Автоматично створено · Автоматично створено з CA · Автоматично керований адресний блок. UDP використовує 10.2.x, а TCP використовує відповідний діапазон 10.3.x. Блок зростає в міру додавання клієнтів. · Файл сертифіката CA · Ключ CA · Режим · Сертифікат сервера · Файл сертифіката сервера · Ключ сервера · Ключовий файл сервера · Максимальна кількість одночасних пристроїв на обліковий запис, кожен із власним IP-адресою тунелю. За замовчуванням 10, максимум 64. Нуль резервує 16 IP-адрес на обліковий запис і не означає необмежену кількість. · Ключовий файл TLS-Crypt · сертифікат CA · ключ tls-crypt · Примітка

</details>

<a id="panel-template-34"></a>
<details>
<summary>form/protocol/pptp.html</summary>

[web/html/form/protocol/pptp.html](web/html/form/protocol/pptp.html)

Хост · Прийняти · Оголошуйте альтернативну адресу сервера (хост ретрансляції/переадресації портів) в експортованих облікових даних та інформації облікового запису замість хоста панелі. Додайте один запис для кожної кінцевої точки. · дозволити підключеним клієнтам зв’язуватися один з одним · також охоплювати клієнтів інших вхідних каналів (обидва вхідні канали мають увімкнути це) · Клієнт клієнту · перехресний вхідний · зовнішній проксі · Діапазон IP · Відхилити · Ліміт користувача · Стратегія обмеження користувача · коли для облікового запису вже досягнуто ліміту пристроїв і підключається інший пристрій: відхиліть новий або прийміть його та відключіть найстаріший пристрій цього облікового запису. · Порт · Залиште поле порожнім, щоб автоматично призначити діапазон. Новий діапазон додається, коли поточний діапазон заповнюється. · Максимальна кількість одночасних пристроїв на обліковий запис, кожен із власним IP-адресою тунелю. За замовчуванням 10, максимум 64. Нуль резервує 16 IP-адрес на обліковий запис і не означає необмежену кількість. · Примітка

</details>

<a id="panel-template-35"></a>
<details>
<summary>form/protocol/shadowsocks.html</summary>

[web/html/form/protocol/shadowsocks.html](web/html/form/protocol/shadowsocks.html)

Шифрування · Кількість клієнтів · Пароль · Клієнт · Електронна пошта · Мережа · Скидання

</details>

<a id="panel-template-36"></a>
<details>
<summary>form/protocol/socks.html</summary>

[web/html/form/protocol/socks.html](web/html/form/protocol/socks.html)

Увімкнено · Пароль · Ім'я користувача

</details>

<a id="panel-template-37"></a>
<details>
<summary>form/protocol/ssh.html</summary>

[web/html/form/protocol/ssh.html](web/html/form/protocol/ssh.html)

Хост · Прийняти · Альтернативні кінцеві точки (хост:порт реле/CDN), записані в згенеровану конфігурацію клієнта замість адреси цього сервера. Вимкніть, щоб використовувати хост панелі. · зовнішній проксі · Обмеження IP · Стратегія обмеження IP · Відхилити · Коли обліковий запис уже досяг ліміту IP-адреси та підключається нова IP-адреса клієнта: відхиліть нову або прийміть її та від’єднайте найстарішу IP-адресу цього облікового запису (усі його сесії). · Порт · Максимальна одночасна кількість IP-адрес джерела на обліковий запис: за умовчанням 10, максимум 64, нуль необмежено. Пристрої за одним NAT вважаються одним IP. На межі відхиліть нову IP або видаліть найстарішу IP. · Примітка

</details>

<a id="panel-template-38"></a>
<details>
<summary>form/protocol/sstp.html</summary>

[web/html/form/protocol/sstp.html](web/html/form/protocol/sstp.html)

Хост · Немає · Прийняти · Оголошуйте альтернативну адресу сервера (хост ретрансляції/переадресації портів) в експортованих облікових даних та інформації облікового запису замість хоста панелі. Додайте один запис для кожної кінцевої точки. · дозволити підключеним клієнтам зв’язуватися один з одним · також охоплювати клієнтів інших вхідних каналів (обидва вхідні канали мають увімкнути це) · призначається автоматично під час збереження · безперервний блок з автоматичним керуванням (10.5.x). Зростає автоматично в міру додавання клієнтів. · Джерело сертифіката · Клієнт клієнту · Вміст · перехресний вхідний · зовнішній проксі · Створити самопідписаний сертифікат · Діапазон IP · Шлях · Відхилити · сертифікат TLS · Ліміт користувача · Стратегія обмеження користувача · коли для облікового запису вже досягнуто ліміту пристроїв і підключається інший пристрій: відхиліть новий або прийміть його та відключіть найстаріший пристрій цього облікового запису. · Порт · Сертифікат · Шлях сертифіката · Ключовий шлях · Сертифікат сервера · Ключ сервера · Максимальна кількість одночасних пристроїв на обліковий запис, кожен із власним IP-адресою тунелю. За замовчуванням 10, максимум 64. Нуль резервує 16 IP-адрес на обліковий запис і не означає необмежену кількість. · Використовуйте шляхи сертифіката панелі TLS · Прострочений · Самопідписаний · Примітка

</details>

<a id="panel-template-39"></a>
<details>
<summary>form/protocol/trojan.html</summary>

[web/html/form/protocol/trojan.html](web/html/form/protocol/trojan.html)

Кількість клієнтів · Пароль · Клієнт · Електронна пошта · Запасні варіанти · Шлях

</details>

<a id="panel-template-40"></a>
<details>
<summary>form/protocol/tuic.html</summary>

[web/html/form/protocol/tuic.html](web/html/form/protocol/tuic.html)

Кількість клієнтів · UUID · Рукостискання 0-RTT · Час очікування авторизації · Контроль перевантаження · серцебиття · Як довго щойно відкрите з’єднання може залишатися неавтентифікованим, перш ніж сервер розірватиме його. Короткий — це добре: це те, що заважає неавтентифікованому вузлу тримати стан QUIC відкритим. Підвищуйте його, лише якщо клієнти на дуже повільному шляху від’єднуються до завершення автентифікації. · Інтервал між пакетами підтримки активності під час неактивного з’єднання. Це те, що підтримує NAT або відображення брандмауера, щоб незадіяний тунель миттєво не вимикався. Lower надійніший за агресивний NAT і потребує трохи більше заряду акумулятора та трафіку. · Пароль · контролер перевантаження QUIC для цього слухача. BBR зазвичай виграє на маршруті з втратами або на великій відстані, оскільки він використовує виміряну пропускну здатність замість того, щоб відступати від кожного втраченого пакета, що робить TUIC вартою використання в першу чергу. Cubic є безпечним, добре зрозумілим за замовчуванням і відповідає тому, що роблять потоки мережі TCP. Новий Reno старіший і м’якший, корисний, головним чином, коли BBR витісняє інший трафік на невеликому каналі. · секунди · час очікування UDP · Клієнт · Електронна пошта · Час простою на стороні сервера для асоціації UDP. Виділіть достатньо часу для неактивних ігор або голосових сеансів. · Дозволити клієнту, який повернувся, надіслати свій перший запит із початковим пакетом. Це економить одну поїздку туди й назад, але перший запит можна відтворити повторно. Увімкніть, лише якщо клієнт підтримує це. · Клієнти повинні встановити ALPN на h3 · TUIC вимагає h3 у ALPN. Згенеровані посилання вже містять його. Під час введення профілю вручну встановіть це значення, щоб уникнути помилки рукостискання TLS.

</details>

<a id="panel-template-41"></a>
<details>
<summary>form/protocol/tun.html</summary>

[web/html/form/protocol/tun.html](web/html/form/protocol/tun.html)

Назва інтерфейсу · MTU IPv4 · Авто · Автоматичні виходи · Таблиця автоматичної маршрутизації · Сервери DNS · Шлюз · Максимальна одиниця передачі. Максимальний розмір пакетів даних. Значення за замовчуванням - 1500 · Назва інтерфейсу TUN. Значення за замовчуванням - 'xray0' · Рівень користувача · Всі з'єднання, встановлені через цей вхід, використовуватимуть цей рівень користувача. Значення за замовчуванням - 0

</details>

<a id="panel-template-42"></a>
<details>
<summary>form/protocol/vless.html</summary>

[web/html/form/protocol/vless.html](web/html/form/protocol/vless.html)

Шифрування · Немає · Кількість клієнтів · Очистити · Потік · отримати нові ключі · ML-KEM-768 (Постквантовий) · Випадково · Скидання · VLESS над TLS або REALITY на транспорті TCP хоче xtls-rprx-vision. Залиште його на None для будь-якого іншого транспорту. · X25519 (не пост-квантовий) · Клієнт · Налаштування клієнта · Налаштування протоколу, які застосовуються до всіх облікових записів на цьому вхідному. · Електронна пошта · Запасні варіанти · Насіння Vision · Автентифікація · Шлях

</details>

<a id="panel-template-43"></a>
<details>
<summary>form/protocol/vmess.html</summary>

[web/html/form/protocol/vmess.html](web/html/form/protocol/vmess.html)

Кількість клієнтів · Клієнт · Електронна пошта · Беспека

</details>

<a id="panel-template-44"></a>
<details>
<summary>form/protocol/wgc.html</summary>

[web/html/form/protocol/wgc.html](web/html/form/protocol/wgc.html)

Хост · Прийняти · дозволити підключеним клієнтам зв’язуватися один з одним · також охоплювати клієнтів інших вхідних каналів (обидва вхідні канали мають увімкнути це) · Альтернативні кінцеві точки (хост:порт реле/CDN), записані в згенеровану конфігурацію клієнта та QR замість адреси цього сервера. Клієнти набирають перше, що працює. Вимкніть, щоб використовувати хост панелі. · призначається автоматично під час збереження · безперервний блок із автоматичним керуванням (10.7.x). Зростає автоматично в міру додавання клієнтів. · Клієнт клієнту · перехресний вхідний · зовнішній проксі · Діапазон IP · попередній ключ · Відхилити · відкритий ключ сервера · Ліміт користувача · Стратегія обмеження користувача · коли для облікового запису вже досягнуто ліміту пристроїв і підключається інший пристрій: відхиліть новий або прийміть його та відключіть найстаріший пристрій цього облікового запису. · Порт · Додатковий симетричний захист. Сервер генерує спільний ключ для кожного облікового запису; ручний ключ не потрібен. · Слоти пристроїв на обліковий запис. Кожен слот отримує власні ключі, конфігурацію та IP-адресу тунелю. Використовуйте окрему конфігурацію на кожному пристрої; повторне використання однієї конфігурації спільно використовує один слот. · Відкритий ключ сервера генерується автоматично, коли вхідний файл зберігається. · Примітка

</details>

<a id="panel-template-45"></a>
<details>
<summary>form/protocol/wireguard.html</summary>

[web/html/form/protocol/wireguard.html](web/html/form/protocol/wireguard.html)

Підтримка активності · Без налаштування ядра · Однолітки · Дозволені IP-адреси · Мережа клієнтів · Пул, з якого видаються тунельні адреси клієнтів. Перша адреса належить самому входу, тож /24 обслуговує 253 пристрої. · Пристроїв на клієнта · Скільки пар ключів отримує кожен обліковий запис. Два пристрої WireGuard не можуть ділити одну пару. · Xray не повідомляє трафік для кожного peer WireGuard, тож клієнт на цьому вході не накопичує витрати: його квота ніколи не вичерпається і він ніколи не показується в мережі. Термін дії, перемикач та видалення працюють. · Спільний ключ · Публічний ключ · Приватний ключ · Скидання

</details>

<a id="panel-template-46"></a>
<details>
<summary>form/protocol_legacy/awg.html</summary>

[web/html/form/protocol_legacy/awg.html](web/html/form/protocol_legacy/awg.html)

Хост · Прийняти · дозволити підключеним клієнтам зв’язуватися один з одним · також охоплювати клієнтів інших вхідних каналів (обидва вхідні канали мають увімкнути це) · Альтернативні кінцеві точки (хост:порт реле/CDN), записані в згенеровану конфігурацію клієнта та QR замість адреси цього сервера. Клієнти набирають перше, що працює. Вимкніть, щоб використовувати хост панелі. · призначається автоматично під час збереження · безперервний блок з автоматичним керуванням. Зростає автоматично в міру додавання клієнтів. · Клієнт клієнту · перехресний вхідний · Параметри DPI-обфускації. Вони мають збігатися на клієнті, який автоматично вставляється в згенеровану конфігурацію та QR, тому вам рідко потрібно їх торкатися. Чарівні заголовки (H1-H4) карбуються сервером. · зовнішній проксі · Діапазон IP · попередній ключ · Відхилити · відкритий ключ сервера · Ліміт користувача · Стратегія обмеження користувача · коли для облікового запису вже досягнуто ліміту пристроїв і підключається інший пристрій: відхиліть новий або прийміть його та відключіть найстаріший пристрій цього облікового запису. · Порт · Додатковий симетричний захист. Сервер генерує спільний ключ для кожного облікового запису; ручний ключ не потрібен. · Слоти пристроїв на обліковий запис. Кожен слот отримує власні ключі, конфігурацію та IP-адресу тунелю. Використовуйте окрему конфігурацію на кожному пристрої; повторне використання однієї конфігурації спільно використовує один слот. · Кількість небажаних пакетів, надісланих до рукостискання AmneziaWG. · Небажані дані додаються до початкового пакету рукостискання. · Небажані дані додаються до відповіді на рукостискання. · Згенерований сервером заголовок для пакета cookie. · Згенерований сервером заголовок для початкового рукостискання. · Згенерований сервером заголовок для відповіді на рукостискання. · Згенерований сервером заголовок для транспортних пакетів. · Максимальний розмір небажаного пакета, у байтах. · Мінімальний розмір небажаного пакета в байтах. · Відкритий ключ сервера генерується автоматично, коли вхідний файл зберігається. · Примітка

</details>

<a id="panel-template-47"></a>
<details>
<summary>form/protocol_legacy/gre.html</summary>

[web/html/form/protocol_legacy/gre.html](web/html/form/protocol_legacy/gre.html)

0 = ядро за замовчуванням · дозволити підключеним клієнтам зв’язуватися один з одним · Дозволити без шифрування · також приймайте GRE, загорнутий у UDP (FOU), для вузлів за NAT, які не можуть передати протокол 47. ЛИШЕ LINUX ТА OPENWRT: MikroTik, Cisco та Keenetic не реалізують FOU, тому це окремо від комутатора IPsec, а не в комплекті з ним. Однолітки, які не використовують його, залишаються незмінними. Вимагає, щоб загальнодоступна IP-адреса однорангового вузла була заповнена в обліковому записі: одноранговий вузол, залишений порожнім (динамічний), завжди обслуговується через звичайний GRE, оскільки трафік, загорнутий у UDP, не несе нічого, з чого сервер може дізнатися змінну адресу. · також охоплювати клієнтів інших вхідних каналів (обидва вхідні канали мають увімкнути це) · призначається автоматично під час збереження · безперервний блок з автоматичним керуванням. Зростає автоматично в міру додавання клієнтів. · Клієнт клієнту · перехресний вхідний · порт FOU · Діапазон IP · IPsec PSK · Продовжуйте приймати тунелі, які надходять БЕЗ IPsec. Вимкніть це, щоб вимагати шифрування: голі пакети протоколу 47 тоді відкидаються, тому будь-який маршрутизатор, налаштований для простого GRE, перестає працювати. Залиште його ввімкненим під час перенесення наявних клієнтів. · залиште 0, щоб ядро ​​вибрало, що майже завжди правильно: правильне значення відрізняється для кожного режиму (1476 для простого GRE, менше для FOU або IPsec), і ядро ​​вже знає, яке з них застосовне. GRE не узгоджує MTU, тому встановіть його також на маршрутизаторі, якщо ви змінюєте його. · зовнішній TTL інкапсульованих пакетів. · однорангові маршрутизатори · інкапсуляція UDP · порт UDP, який прив’язує слухач FOU. Має відповідати encap-dport на одноранговому пристрої. · Ліміт користувача · загорніть тунель у IPsec (транспортний режим ESP) на спільному демоні панелі strongSwan. На маршрутизаторі це вузол IPsec плюс політика для протоколу GRE з tunnel=no. · Однорангові маршрутизатори дозволені для облікового запису. Кожен використовує одну адресу тунелю. Налаштуйте загальнодоступну IP-адресу кожного вузла в обліковому записі клієнта. Zero резервує 16 слотів; максимум 64. · Спільний ключ для автентифікації маршрутизатора. Ключ генерується автоматично; замініть його, якщо вам потрібен інший ключ. · FOU (інкапсуляція UDP) · Попередньо спільний ключ IPsec · IPsec

</details>

<a id="panel-template-48"></a>
<details>
<summary>form/protocol_legacy/ikev2.html</summary>

[web/html/form/protocol_legacy/ikev2.html](web/html/form/protocol_legacy/ikev2.html)

Хост · Немає · Прийняти · Оголошуйте альтернативну адресу сервера (хост ретрансляції/переадресації портів) в експортованих облікових даних та інформації облікового запису замість хоста панелі. Додайте один запис для кожної кінцевої точки. · дозволити підключеним клієнтам зв’язуватися один з одним · також охоплювати клієнтів інших вхідних каналів (обидва вхідні канали мають увімкнути це) · призначається автоматично під час збереження · Режим автентифікації · безперервний блок з автоматичним керуванням (10.6.x). Зростає автоматично в міру додавання клієнтів. · Джерело сертифіката · Клієнт клієнту · Вміст · перехресний вхідний · EAP-MSCHAPv2 (ім’я користувача/пароль) · зовнішній проксі · Створити · Створити самопідписаний сертифікат · Як автентифікуються клієнти. EAP-MSCHAPv2 використовує ім’я користувача/пароль кожного облікового запису. PSK використовує один спільний секрет для всіх. EAP-TLS вимагає сертифікат клієнта для кожного пристрою. · Діапазон IP · спільний сертифікат (EAP-TLS) · Шлях · PSK (загальний секрет) · Відхилити · сертифікат TLS · Ліміт користувача · Стратегія обмеження користувача · коли для облікового запису вже досягнуто ліміту пристроїв і підключається інший пристрій: відхиліть новий або прийміть його та відключіть найстаріший пристрій цього облікового запису. · Порт · Сертифікат · автоматичне визначення сервера IP · Шлях сертифіката · Ключовий шлях · Адреса сервера (SAN) · Сертифікат сервера · Ключ сервера · загальний секрет для всіх клієнтів · Максимальна кількість одночасних пристроїв на обліковий запис, кожен із власним IP-адресою тунелю. За замовчуванням 10, максимум 64. Нуль резервує 16 IP-адрес на обліковий запис і не означає необмежену кількість. · Використовуйте шляхи сертифіката панелі TLS · Усі пристрої використовують один і той же попередній ключ. Цей вхідний канал має один обліковий запис, який володіє маршрутизацією, квотою трафіку та обмеженнями на пристрої. Відредагуйте обліковий запис у звичайному режимі; пристрої не вводять окремі імена користувачів або паролі. · PSK використовує один спільний ключ для кожного пристрою · Прострочений · Самопідписаний · попередній спільний ключ · Примітка

</details>

<a id="panel-template-49"></a>
<details>
<summary>form/protocol_legacy/l2tp.html</summary>

[web/html/form/protocol_legacy/l2tp.html](web/html/form/protocol_legacy/l2tp.html)

Хост · Прийняти · Оголошуйте альтернативну адресу сервера (хост ретрансляції/переадресації портів) в експортованих облікових даних та інформації облікового запису замість хоста панелі. Додайте один запис для кожної кінцевої точки. · дозволити клієнтам підключатися без шифрування IPsec (необроблений L2TP на порту 1701) · дозволити підключеним клієнтам зв’язуватися один з одним · Дозволити Raw (без PSK) · також охоплювати клієнтів інших вхідних каналів (обидва вхідні канали мають увімкнути це) · Клієнт клієнту · перехресний вхідний · зовнішній проксі · Діапазон IP · IPsec PSK · Відхилити · Ліміт користувача · Стратегія обмеження користувача · коли для облікового запису вже досягнуто ліміту пристроїв і підключається інший пристрій: відхиліть новий або прийміть його та відключіть найстаріший пристрій цього облікового запису. · Порт · Залиште поле порожнім, щоб автоматично призначити діапазон. Новий діапазон додається, коли поточний діапазон заповнюється. · Максимальна кількість одночасних пристроїв на обліковий запис, кожен із власним IP-адресою тунелю. За замовчуванням 10, максимум 64. Нуль резервує 16 IP-адрес на обліковий запис і не означає необмежену кількість. · IPsec · попередній спільний ключ · Примітка

</details>

<a id="panel-template-50"></a>
<details>
<summary>form/protocol_legacy/mtproto.html</summary>

[web/html/form/protocol_legacy/mtproto.html](web/html/form/protocol_legacy/mtproto.html)

Хост · Альтернативні кінцеві точки (хост:порт реле/CDN), записані в посиланнях tg:// кожного облікового запису замість адреси цього сервера. Обліковий запис із власним набором зовнішнього проксі використовує це замість цього. Вимкніть, щоб використовувати хост панелі. · зовнішній проксі · Порт · Рекламна мітка враховується, лише якщо трафік іде через проміжні релеї Telegram, а цей шлях є властивістю самого процесу проксі. Поки мітку задано, усі облікові записи цього вхідного виходять напряму з цього сервера, і ваші правила вихідної маршрутизації не діють на жоден з них. Telegram виводить ключ сесії проміжного проксі з вихідних IP та порту цього сервера, тому надсилання такого трафіку через Xray змінить порт і зламає рукостискання. Очистіть рекламну мітку, щоб маршрутизувати цей вхідний через Xray. · Рекламна мітка вимикає маршрутизацію Xray для цього вхідного · Класичний режим · Початковий обфускований транспорт (без префікса в секреті). Підтримується всюди, але найлегше розпізнається DPI. Вимкнено означає, що проксі відмовить простому секрету. · Захищений режим (dd) · Режим випадкового доповнення (префікс dd у секреті). Приховує від DPI характерні довжини пакетів. · Режим FakeTLS (ee) · FakeTLS (префікс ee у секреті): трафік має вигляд звичайної сесії HTTPS до домену нижче. Найстійкіший до блокувань режим. · Домен FakeTLS · Домен, під який маскуються посилання FakeTLS; він закодований у кожному секреті ee цього вхідного. Виберіть справжній доступний сайт HTTPS, правдоподібний і сам не заблокований. Зміна домену робить недійсними вже видані посилання ee. · Ліміт користувача · Максимум одночасних IP клієнта на обліковий запис, його застосовує сам проксі (зайве підключення відхиляється). Типове значення 10; 0 не означає без обмежень, а дозволяє 16. Пристрої за одним NAT зі спільним IP рахуються як один. · Примітка

</details>

<a id="panel-template-51"></a>
<details>
<summary>form/protocol_legacy/openconnect.html</summary>

[web/html/form/protocol_legacy/openconnect.html](web/html/form/protocol_legacy/openconnect.html)

Хост · Немає · Прийняти · Оголошуйте альтернативну адресу сервера (хост ретрансляції/переадресації портів) в експортованих облікових даних та інформації облікового запису замість хоста панелі. Додайте один запис для кожної кінцевої точки. · дозволити підключеним клієнтам зв’язуватися один з одним · також охоплювати клієнтів інших вхідних каналів (обидва вхідні канали мають увімкнути це) · призначається автоматично під час збереження · безперервний блок з автоматичним керуванням (10.4.x). Зростає автоматично в міру додавання клієнтів. · Джерело сертифіката · Клієнт клієнту · Вміст · перехресний вхідний · зовнішній проксі · Створити самопідписаний сертифікат · Діапазон IP · Шлях · Відхилити · сертифікат TLS · Ліміт користувача · Стратегія обмеження користувача · коли для облікового запису вже досягнуто ліміту пристроїв і підключається інший пристрій: відхиліть новий або прийміть його та відключіть найстаріший пристрій цього облікового запису. · Порт · Сертифікат · Шлях сертифіката · Ключовий шлях · Сертифікат сервера · Ключ сервера · Максимальна кількість одночасних пристроїв на обліковий запис, кожен із власним IP-адресою тунелю. За замовчуванням 10, максимум 64. Нуль резервує 16 IP-адрес на обліковий запис і не означає необмежену кількість. · Використовуйте шляхи сертифіката панелі TLS · Прострочений · Самопідписаний · Примітка

</details>

<a id="panel-template-52"></a>
<details>
<summary>form/protocol_legacy/openvpn.html</summary>

[web/html/form/protocol_legacy/openvpn.html](web/html/form/protocol_legacy/openvpn.html)

Хост · Прийняти · Усі пристрої · дозволити підключеним клієнтам зв’язуватися один з одним · також охоплювати клієнтів інших вхідних каналів (обидва вхідні канали мають увімкнути це) · призначається автоматично під час збереження · Джерело сертифіката · Сертифікати · Конфігурація клієнта · Клієнт клієнту · Вміст · Вміст: вставте або згенеруйте PEM, що зберігається на панелі. Шляхи до файлів: вкажіть OpenVPN на існуючі файли сертифікатів, які вже є на сервері — нічого не генерується та не записується. · перехресний вхідний · Спеціальний · зовнішній проксі · Шляхи до файлів · Зрозуміла назва · Створити самопідписаний ЦС · Діапазон IP · Ім’я, яке відображається для імпортованого профілю в OpenVPN Connect, записане в .ovpn як `setenv FRIENDLY_NAME`. Залиште поле порожнім, щоб пропустити його, і програма повернеться до імені файлу. · нові пристрої · старі пристрої · Відхилити · Конфігурація TCP (.ovpn) · Конфігурація UDP (.ovpn) · Ліміт користувача · Стратегія обмеження користувача · коли для облікового запису вже досягнуто ліміту пристроїв і підключається інший пристрій: відхиліть новий або прийміть його та відключіть найстаріший пристрій цього облікового запису. · оберніть канал керування TLS у попередньо спільний ключ, який приховує рукостискання від зондів. Необов’язково: вимкніть, ключ не потрібен. Якщо змінити це під час вхідного повідомлення, кожен клієнт має повторно імпортувати свій профіль. · Порт · AEAD — сучасний · Автоматично створено · Автоматично створено з CA · Автоматично керований адресний блок. UDP використовує 10.2.x, а TCP використовує відповідний діапазон 10.3.x. Блок зростає в міру додавання клієнтів. · Файл сертифіката CA · Ключ CA · CBC — спадок · Режим · Сертифікат сервера · Файл сертифіката сервера · Ключ сервера · Ключовий файл сервера · Максимальна кількість одночасних пристроїв на обліковий запис, кожен із власним IP-адресою тунелю. За замовчуванням 10, максимум 64. Нуль резервує 16 IP-адрес на обліковий запис і не означає необмежену кількість. · Ключовий файл TLS-Crypt · сертифікат CA · ключ tls-crypt · Примітка

</details>

<a id="panel-template-53"></a>
<details>
<summary>form/protocol_legacy/pptp.html</summary>

[web/html/form/protocol_legacy/pptp.html](web/html/form/protocol_legacy/pptp.html)

Хост · Прийняти · Оголошуйте альтернативну адресу сервера (хост ретрансляції/переадресації портів) в експортованих облікових даних та інформації облікового запису замість хоста панелі. Додайте один запис для кожної кінцевої точки. · дозволити підключеним клієнтам зв’язуватися один з одним · також охоплювати клієнтів інших вхідних каналів (обидва вхідні канали мають увімкнути це) · Клієнт клієнту · перехресний вхідний · зовнішній проксі · Діапазон IP · Відхилити · Ліміт користувача · Стратегія обмеження користувача · коли для облікового запису вже досягнуто ліміту пристроїв і підключається інший пристрій: відхиліть новий або прийміть його та відключіть найстаріший пристрій цього облікового запису. · Порт · Залиште поле порожнім, щоб автоматично призначити діапазон. Новий діапазон додається, коли поточний діапазон заповнюється. · Максимальна кількість одночасних пристроїв на обліковий запис, кожен із власним IP-адресою тунелю. За замовчуванням 10, максимум 64. Нуль резервує 16 IP-адрес на обліковий запис і не означає необмежену кількість. · Примітка

</details>

<a id="panel-template-54"></a>
<details>
<summary>form/protocol_legacy/ssh.html</summary>

[web/html/form/protocol_legacy/ssh.html](web/html/form/protocol_legacy/ssh.html)

Хост · Прийняти · Альтернативні кінцеві точки (хост:порт реле/CDN), записані в згенеровану конфігурацію клієнта замість адреси цього сервера. Вимкніть, щоб використовувати хост панелі. · зовнішній проксі · Обмеження IP · Стратегія обмеження IP · Відхилити · Коли обліковий запис уже досяг ліміту IP-адреси та підключається нова IP-адреса клієнта: відхиліть нову або прийміть її та від’єднайте найстарішу IP-адресу цього облікового запису (усі його сесії). · Порт · Максимальна одночасна кількість IP-адрес джерела на обліковий запис: за умовчанням 10, максимум 64, нуль необмежено. Пристрої за одним NAT вважаються одним IP. На межі відхиліть нову IP або видаліть найстарішу IP. · Примітка

</details>

<a id="panel-template-55"></a>
<details>
<summary>form/protocol_legacy/sstp.html</summary>

[web/html/form/protocol_legacy/sstp.html](web/html/form/protocol_legacy/sstp.html)

Хост · Немає · Прийняти · Оголошуйте альтернативну адресу сервера (хост ретрансляції/переадресації портів) в експортованих облікових даних та інформації облікового запису замість хоста панелі. Додайте один запис для кожної кінцевої точки. · дозволити підключеним клієнтам зв’язуватися один з одним · також охоплювати клієнтів інших вхідних каналів (обидва вхідні канали мають увімкнути це) · призначається автоматично під час збереження · безперервний блок з автоматичним керуванням (10.5.x). Зростає автоматично в міру додавання клієнтів. · Джерело сертифіката · Клієнт клієнту · Вміст · перехресний вхідний · зовнішній проксі · Створити самопідписаний сертифікат · Діапазон IP · Шлях · Відхилити · сертифікат TLS · Ліміт користувача · Стратегія обмеження користувача · коли для облікового запису вже досягнуто ліміту пристроїв і підключається інший пристрій: відхиліть новий або прийміть його та відключіть найстаріший пристрій цього облікового запису. · Порт · Сертифікат · Шлях сертифіката · Ключовий шлях · Сертифікат сервера · Ключ сервера · Максимальна кількість одночасних пристроїв на обліковий запис, кожен із власним IP-адресою тунелю. За замовчуванням 10, максимум 64. Нуль резервує 16 IP-адрес на обліковий запис і не означає необмежену кількість. · Використовуйте шляхи сертифіката панелі TLS · Прострочений · Самопідписаний · Примітка

</details>

<a id="panel-template-56"></a>
<details>
<summary>form/protocol_legacy/vless.html</summary>

[web/html/form/protocol_legacy/vless.html](web/html/form/protocol_legacy/vless.html)

Шифрування · Немає · Кількість клієнтів · Очистити · Потік · отримати нові ключі · ML-KEM-768 (Постквантовий) · Випадково · Скидання · VLESS над TLS або REALITY на транспорті TCP хоче xtls-rprx-vision. Залиште його на None для будь-якого іншого транспорту. · X25519 (не пост-квантовий) · Клієнт · Налаштування клієнта · Налаштування протоколу, які застосовуються до всіх облікових записів на цьому вхідному. · Електронна пошта · Запасні варіанти · Насіння Vision · Автентифікація · Шлях

</details>

<a id="panel-template-57"></a>
<details>
<summary>form/protocol_legacy/wgc.html</summary>

[web/html/form/protocol_legacy/wgc.html](web/html/form/protocol_legacy/wgc.html)

Хост · Прийняти · дозволити підключеним клієнтам зв’язуватися один з одним · також охоплювати клієнтів інших вхідних каналів (обидва вхідні канали мають увімкнути це) · Альтернативні кінцеві точки (хост:порт реле/CDN), записані в згенеровану конфігурацію клієнта та QR замість адреси цього сервера. Клієнти набирають перше, що працює. Вимкніть, щоб використовувати хост панелі. · призначається автоматично під час збереження · безперервний блок із автоматичним керуванням (10.7.x). Зростає автоматично в міру додавання клієнтів. · Клієнт клієнту · перехресний вхідний · зовнішній проксі · Діапазон IP · попередній ключ · Відхилити · відкритий ключ сервера · Ліміт користувача · Стратегія обмеження користувача · коли для облікового запису вже досягнуто ліміту пристроїв і підключається інший пристрій: відхиліть новий або прийміть його та відключіть найстаріший пристрій цього облікового запису. · Порт · Додатковий симетричний захист. Сервер генерує спільний ключ для кожного облікового запису; ручний ключ не потрібен. · Слоти пристроїв на обліковий запис. Кожен слот отримує власні ключі, конфігурацію та IP-адресу тунелю. Використовуйте окрему конфігурацію на кожному пристрої; повторне використання однієї конфігурації спільно використовує один слот. · Відкритий ключ сервера генерується автоматично, коли вхідний файл зберігається. · Примітка

</details>

<a id="panel-template-58"></a>
<details>
<summary>form/reality_settings.html</summary>

[web/html/form/reality_settings.html](web/html/form/reality_settings.html)

Очистити · Закритий ключ · Публічний ключ · Отримати новий сертифікат · Отримати нове насіння · Максимальна версія клієнта · Максимальна різниця в часі (мс) · Мін. версія клієнта · mldsa65 Перевірити · Короткі ідентифікатори · Показати · Цільова · Скидання

</details>

<a id="panel-template-59"></a>
<details>
<summary>form/sniffing.html</summary>

[web/html/form/sniffing.html](web/html/form/sniffing.html)

Увімкнено · Рекомендується зберегти значення за замовчуванням · Домени виключені · IP-адреси виключені · Лише метадані · Лише маршрут

</details>

<a id="panel-template-60"></a>
<details>
<summary>form/stream/external_proxy.html</summary>

[web/html/form/stream/external_proxy.html](web/html/form/stream/external_proxy.html)

Хост · Немає · зовнішній проксі · Порт · Те саме · Примусово TLS · Примітка

</details>

<a id="panel-template-61"></a>
<details>
<summary>form/stream/stream_finalmask.html</summary>

[web/html/form/stream/stream_finalmask.html](web/html/form/stream/stream_finalmask.html)

Клієнти · Випадково · Клієнт · Масив · двійкові дані · Швидкість завантаження Brutal · Швидкість надсилання Brutal · Затори · Спеціальна таблиця · Спеціальні таблиці · Налагодження · Затримка · Затримка (мс) · Вимкнути шлях MTU Dis · Примусово Brutal · Фрагмент · Користувацький заголовок · Заголовок DNS · Заголовок DTLS 1.2 · Заголовок SRTP · Заголовок uTP · Заголовок WeChat Video · Заголовок WireGuard · Інтервал стрибків (s) · Хоп-порти · Початкове вікно з’єднання · Вікно ініціалізації потоку · Період Keep Alive (s) · Довжина · Вікно Макса Конна · Максимальний час простою (с) · Максимальна кількість вхідних потоків · Макс Спліт · Максимальне вікно потоку · mKCP Оригінал · Шум · Обфускація пароля · пакет · Пакети · Макс · Підкладка Мін · Параметри QUIC · Хребет Ренд · Сервери · Рядок · TCP Маски · UDP Хоп · UDP Маски · 0 = за замовчуванням · Домени · Домен · Сервер · Тип · Пароль · Скидання

</details>

<a id="panel-template-62"></a>
<details>
<summary>form/stream/stream_grpc.html</summary>

[web/html/form/stream/stream_grpc.html](web/html/form/stream/stream_grpc.html)

Авторитет · Мультирежим · назва служби

</details>

<a id="panel-template-63"></a>
<details>
<summary>form/stream/stream_httpupgrade.html</summary>

[web/html/form/stream/stream_httpupgrade.html](web/html/form/stream/stream_httpupgrade.html)

Хост · Ім'я · Значення · Заголовок запиту · Шлях

</details>

<a id="panel-template-64"></a>
<details>
<summary>form/stream/stream_hysteria.html</summary>

[web/html/form/stream/stream_hysteria.html](web/html/form/stream/stream_hysteria.html)

Каталог · фіксований рядок · Необов’язковий пароль Salamander. Залиште порожнім, щоб вимкнути обфускацію. · Дозволити небезпечний TLS · Маскарад · Тіло відповіді · зворотний проксі · Перезаписувати хост · статичні файли · Код стану HTTP · Тип · Тайм-аут бездіяльності UDP (секунди) · Вихідна URL-адреса · Ім'я · Значення · Заголовок запиту · Пароль

</details>

<a id="panel-template-65"></a>
<details>
<summary>form/stream/stream_kcp.html</summary>

[web/html/form/stream/stream_kcp.html](web/html/form/stream/stream_kcp.html)

Множник CWND · Низхідний канал (MB/s) · Максимальне вікно надсилання · Вихідна лінія (MB/s)

</details>

<a id="panel-template-66"></a>
<details>
<summary>form/stream/stream_settings.html</summary>

[web/html/form/stream/stream_settings.html](web/html/form/stream/stream_settings.html)

Цей транспорт не підтримується вибраним протоколом. Виберіть сумісний транспорт, щоб змінити поточну конфігурацію. · Протокол передачи

</details>

<a id="panel-template-67"></a>
<details>
<summary>form/stream/stream_sockopt.html</summary>

[web/html/form/stream/stream_sockopt.html](web/html/form/stream/stream_sockopt.html)

Назва інтерфейсу · TCP неактивність підтримки активності (секунди) · TCP інтервал підтримки активності (секунди) · час очікування непідтверджених даних TCP (мілісекунди) · Проксі-сервер дозвону · Вимкнено · Проникати · Перенаправлення · Позначка маршруту · TCP Перевантаження · TCP Макс. сегмент · Тільки V6 · Стратегія домену

</details>

<a id="panel-template-68"></a>
<details>
<summary>form/stream/stream_tcp.html</summary>

[web/html/form/stream/stream_tcp.html](web/html/form/stream/stream_tcp.html)

Маскування · Ім'я · Запит · Відповідь · Значення · Метод · Шлях · Заголовок запиту · Заголовок відповіді · Статус · Опис стану · Версія

</details>

<a id="panel-template-69"></a>
<details>
<summary>form/stream/stream_ws.html</summary>

[web/html/form/stream/stream_ws.html](web/html/form/stream/stream_ws.html)

Хост · Ім'я · Значення · Заголовок запиту · Період серцебиття · Шлях

</details>

<a id="panel-template-70"></a>
<details>
<summary>form/stream/stream_xhttp.html</summary>

[web/html/form/stream/stream_xhttp.html](web/html/form/stream/stream_xhttp.html)

Хост · Ім'я · Значення · Заголовок запиту · Налаштування завантаження · Необов'язкові налаштування транспорту у форматі JSON для окремого каналу завантаження. Залиште порожнім, щоб обидва напрямки йшли цим транспортом. · Некоректний JSON, вхідне з'єднання не буде збережено: · Режим stream-one не допускає налаштувань завантаження. Очистіть поле або оберіть інший режим. · Заголовок з іменем host тут не дозволений. Скористайтеся полем Host вище. · Без заголовка gRPC · Заповнення не можна вимкнути наполовину. Обидва кінці діапазону мають бути більші за 0, або залиште поле порожнім. · Мін. інтервал між запитами (мс) · Макс. розмір заголовка (байт) · Це значення не може бути від'ємним. Залиште 0, щоб вирішувало ядро. · Це розміщення працює лише в режимі packet-up, а режим змінився. Очистіть його, щоб зберегти. · Тут підтримуються лише body, header і cookie. · GET працює лише в режимі packet-up. Оберіть інший метод або змініть режим. · XMUX · Макс. повторів з'єдн. · Макс. з'єднань і макс. паралельних потоків це дві різні стратегії. Задайте одну, іншу залиште на 0. · Період Keep-Alive (с) · Макс. запитів/з'єдн. · Макс. вік з'єднання (с) · Макс. паралельних · Макс. з'єднань · тіло · Типово (body) · Типово (POST) · Типово (path) · Типово (queryInHeader) · Типово (repeat-x) · GET (лише packet-up) · Максимальне буферизоване завантаження · Максимальний розмір завантаження (байт) · Режим · Без заголовка SSE · Заповнення байтів · Заголовок із заповненням · Ключ прокладки · Метод заповнення · Режим Padding Obfs · Розміщення прокладки · Ключ послідовності · Розміщення послідовності · Ключ сеансу · Розміщення сесії · Сервер Stream-Up · Розмір блоку висхідної лінії зв'язку · Ключ даних висхідної лінії · Розміщення даних висхідної лінії · Метод висхідної лінії HTTP · 0 (необмежено) · x_data · x_session · недійсне негативне значення maxHeaderBytes · Шлях · Скидання

</details>

<a id="panel-template-71"></a>
<details>
<summary>form/tls_settings.html</summary>

[web/html/form/tls_settings.html](web/html/form/tls_settings.html)

Цифровий сертифікат · Немає · Очистити · Вміст файлу · Шлях до файлу · Закритий ключ · Публічний ключ · Установити сертифікат з панелі · Сертифікат · Авто · Побудувати ланцюг · Набори шифрів · Вимкнути корінь системи · ECH примусовий запит · Отримайте новий сертифікат ECH · Версія Min/Max · Одноразове завантаження · Відхилити невідомий SNI · Індикація імені сервера · Відновлення сеансу · Варіант використання · Прострочений · Самопідписаний · Беспека

</details>

<a id="panel-template-72"></a>
<details>
<summary>groups.html</summary>

[web/html/groups.html](web/html/groups.html)

Видалити · Вимкнено · Редагувати · Вхідні · Додати групу · Зміни групи застосовуються до всіх її користувачів. Перед використанням додайте нові вхідні підключення до групи. · Користувачі · Немає доступних груп. Спочатку додайте вхідні підключення до групи. · Групи · Ім'я · Щось пішло не так

</details>

<a id="panel-template-73"></a>
<details>
<summary>inbounds.html</summary>

[web/html/inbounds.html](web/html/inbounds.html)

Скасувати · Клієнти · Закрити · Підтвердити · Скопійовано · Копіювати · Створити · Видалити · Вичерпано · Вичерпується · Вимкнено · Редагувати · Більше інформації · Завантаження... · Вхідні · Немає даних. · Немає · Онлайн · Минув · Додати вхідний · за весь час · Загальне використання за весь час · Автооновлення · Інтервал · Очистити · Клон · Клонувати · Усі налаштування цього вхідного потоку, крім порту, IP-адреси прослуховування та клієнтів, будуть застосовані до клону. · Видалити вхідні · Ви впевнені, що хочете видалити вхідні? · Увімкнено · Адреса · Тривалість · Експортувати всі URL-адреси · Експортувати вхідні · Загальні дії · У нормі · Імпорт · Імпортувати вхідний · Вхідне · Загальна кількість вхідних · Вхідні дані · Змінити вхідний · Без ліміту · Меню · Скидання трафіку · Скинути весь вхідний трафік · Ви впевнені, що бажаєте скинути трафік усіх вхідних? · Скинути трафік · Ви впевнені, що хочете скинути трафік? · вибрано вхідні · для цього протоколу спочатку потрібно налаштувати серверну частину VPN. Відкрийте Core Settings і запустіть Initialize Setup, а потім знову створіть вхідний канал. · ядро ​​цього протоколу не встановлено на цьому сервері, або ніколи не встановлювалося, або з тих пір не було видалено. Відкрийте Core Settings і встановіть його, а потім знову створіть вхідний файл. Існуючий вхідний канал цього протоколу можна вимкнути або видалити. · Відкрийте основні налаштування · Сервер VPN не налаштовано · Всього надісланих/отриманих · Всього використанно · Трафік · GRE — протокол IP 47 і не має портів · Старе вхідне модифікування UI · Конфігурація клієнта OpenVPN (.ovpn) · Використовуйте застаріле діалогове вікно додавання/редагування для всіх адміністраторів. Зміна цього параметра оновлює сторінку. · Недійсний порт (має бути 1-65535) · Недійсний порт TCP (має бути 1-65535) · Недійсний порт UDP (має бути 1-65535) · Потрібен сертифікат OpenVPN — створіть сертифікат перед збереженням · OpenVPN вимагає принаймні одного з увімкнених TCP/UDP · Доступно · Безліміт · Прострочений · Підписка · Вниз · Перший · Вгору · QR-Код · Залишилося · Скидання · Пошук · Більше не показувати · Це з'єднання не є безпечним. Будь ласка, уникайте введення конфіденційної інформації, поки TLS не буде активовано для захисту даних. · Попередження системи безпеки · Оновити

</details>

<a id="panel-template-74"></a>
<details>
<summary>index.html</summary>

[web/html/index.html](web/html/index.html)

Усі · Скасувати · Клієнти · Закрити · Підтвердити · Вимкнено · Редагувати · Завантаження... · Огляд · Керувати · Онлайн · Позначте все · Ядра · Помилка · неактивний (без вхідних) · Не встановлено · Запущено · зупинено · Зніміть усі позначки · Інформація · Всього користувачів · Резервна копія · Дата · Виберіть складові назви файлу. Остаточну назву показано в попередньому перегляді. · Домен · Назва панелі · Ім'я файлу · Час · Ім'я файлу резервної копії · Резервне копіювання та відновлення бази даних · перевірити наявність оновлень · Конфігурація · Статистика з'єднання · ЦП · Дії · Додати · Псевдонім · a-z 0-9 _ - · Видалити · Видалити це джерело geo? · Оновити зараз · Змінити · Маршрутизація (ext:…) · Оновлено · Додати користувацький geo · Змінити користувацький geo · Зберегти · У правилах маршрутизації використовуйте значення як ext:файл.dat:тег (замініть тег). · Користувацькі GeoSite / GeoIP · Тип · URL · Псевдонім: лише a-z, цифри, - і _ · URL має починатися з http:// або https:// · Інсталяція триває, будь ласка, не оновлюйте цю сторінку · Завантаження · Встановлено TCP · Завантажте резервну копію панелі у форматі .zip. · Автоматичне оновлення · оновлюйте ці файли раз на день. Залишившись, вони продовжують працювати, але категорії, які називають правилами маршрутизації, поступово перестають відповідати очікуванням. · На цих базах даних побудовані правила маршрутизації. Оновіть їх тут, щоб отримати найсвіжіші дані. Усе, що не встановлено, завантажується автоматично, коли правило вперше цього потребує. · Встановлено · перезапуск Xray · оновлення не завершено · Запуск · Ви дійсно хочете оновити геофайл? · Це оновить файл #filename#. · Геофайли · Оновити все · Це оновить усі геофайли. · Відновити · Виберіть резервну копію .zip для відновлення. · Базу даних успішно імпортовано · це замінює поточні дані завантаженою резервною копією 3x-ui. Адреса та сертифікат цієї панелі залишаються незмінними, але її облікові записи та вхідні дані замінено, і ви входитимете за допомогою імені користувача та пароля імпортованої панелі. Продовжити? · перенесіть вхідні дані, клієнтів і трафік із резервної бази даних 3x-ui. Порт, шлях і сертифікат цієї панелі зберігаються; ви входите, використовуючи імпортовану панель. · Імпорт з 3x-ui · IP-адреси · Живий лог · Журнали · Оновлення вручну · установіть збірку, яку ви надали самі, замість тієї, яку знайшла панель. У будь-якому випадку ви бачите обидві версії та підтверджуєте, перш ніж щось замінити. · ОЗП · Час роботи · Загальна швидкість · Розташування панелі · Помилка отримання інформації про місцезнаходження · Час роботи панелі · Отримано · Перезапустити · Відправлено · Час роботи сервера · Зупинити · Сховище · Своп · Стан системи · Перемкнути видимість IP · розетки UDP · доступна нова версія: · Скасувати оновлення · Скасування... · перевірка двійкового файлу · Копія бази даних версії · Панель перезапущено, і зараз працює версія · Оновлено з · Оновлення завершено · Повернення до старішої збірки може спричинити проблеми: налаштування та базу даних, можливо, уже переміщено в новішу, і старіша панель не знає, як їх читати. Перед обміном робиться резервна копія бази даних. · щоб продовжити, введіть версію, яку ви встановлюєте: · Замінити %FROM% старішим %TO%? · все одно повернутися до попередньої версії · Це пониження версії · оновлення з файлу · Виберіть двійковий файл на цьому комп’ютері. Ваш браузер завантажує його на панель. · оновлення з URL-адреси · вкажіть адресу, і панель сама завантажить її з сервера. Використовуйте це, коли сервер може отримати доступ до файлу, але ви не можете його завантажити. · панель завантажує це сама, тому адреса має бути доступною із сервера. Дайте пряме посилання на двійковий файл vpn-ui, а не на сторінку про нього. · встановлення · замінює запущений двійковий файл і перезапускає панель. · доступне оновлення · цей випуск не містить приміток. · оновити зараз · Примітки до випуску · перезапуск · цей двійковий файл є тією самою версією, що панель уже запущена. · завантажено, очікується підтвердження · Оновлення. Панель перезапускається, тому незабаром оновіть цю сторінку. · цю версію двійкового файлу неможливо порівняти з поточною. · Відправка · контейнер · Ні · Так · Віртуалізовано · Служби VPN · ця панель постачає закріплене ядро Xray із закріпленими патчами, включене в бінарний файл. Змінювати або оновлювати основну версію заборонено. · Xray Ядро заблоковано · Під час роботи Xray сталася помилка · Xray · Зупинено · Невідомо · Версія · Вибирайте уважно, оскільки старіші версії можуть бути несумісними з поточними конфігураціями. · Ви дійсно хочете змінити версію Xray? · Це змінить версію Xray на #version#. · заблоковано · Закрити й більше не показувати · Історія CPU · Інтервал вибірки: {{ .Seconds }} секунд; {{ .Points }} точки даних. · Налагодження · Прямий · Цей розподіл не відповідає рекомендованим цілям розгортання. Пакунки хосту або модулі ядра, необхідні для деяких протоколів, можуть бути недоступні. · Фільтр: · Ядро · Повідомлення · Проксі · Цільові розподіли · Непідтримуваний розподіл · Попередження · Доступно · Баланс трафіку · Безліміт · Витрачено · Журнал доступу · Більше не показувати · Це з'єднання не є безпечним. Будь ласка, уникайте введення конфіденційної інформації, поки TLS не буде активовано для захисту даних. · Попередження системи безпеки

</details>

<a id="panel-template-75"></a>
<details>
<summary>login.html</summary>

[web/html/login.html](web/html/login.html)

Увійти · Параметри панелі · Привіт · Приховати пароль · Показати пароль · Привітання! · Введіть код із програми-автентифікатора, щоб завершити вхід. · Мова · Пароль · Код · Ім'я користувача

</details>

<a id="panel-template-76"></a>
<details>
<summary>modals/account_info_modal.html</summary>

[web/html/modals/account_info_modal.html](web/html/modals/account_info_modal.html)

Копіювати · Вимкнено · Завантажити · Увімкнути · Більше інформації · Вхідні · Онлайн · Хто змінив · Заморожений · Інформація про обліковий запис · Використання за вхідним з’єднанням · Автопоновлення · Старіші події · Немає записаних подій. Зміни до початку запису недоступні. · Обліковий запис оновлено · Обмеження IP · Останнє поновлення · Швидкість завантаження і відвантаження (~10 секунд) · Немає вхідних · Для цього протоколу немає чого передавати. · Загальний трафік · Клієнта продовжено. · GRE не входить до підписки. · днів · Термін дії закінчується · вхідні · Ніколи · Безліміт · ідентифікатор чату Telegram · Використання з невідомим вхідним з’єднанням · Це використання вже враховано в загальному обсязі акаунта. Вхідне з’єднання невідоме; додавайте його до визначеного використання лише один раз. · Створено · Експорт PDF · Експорт TXT · Протокол · Журнали · Пульт ID · Прострочений · Підписка · Адреса · Пароль · Протокол передачи · Ім'я користувача

</details>

<a id="panel-template-77"></a>
<details>
<summary>modals/admin_modal.html</summary>

[web/html/modals/admin_modal.html](web/html/modals/admin_modal.html)

Закрити · Вимкнено · Увімкнути · Активність клієнтів · Доступ до налаштувань ядра · Доступ до вхідних · Дозволити огляд · Доступ до параметрів панелі · Доступ до конфігурацій Xray · Масові операції · Створення клієнтів · Створення вхідних · Індивідуальні дозволи · Видалення клієнтів · Видалення вхідних · Редагування клієнтів · Редагування вхідних · Дозволити заморожування облікових записів клієнтів · Спочатку залиште активного власника або призначте іншого суперадміністратора. · Керування вузлами та локаціями · Огляд керування · Керування реселерами · Псевдонім · Власник зберігає керування адміністраторами та ролями без прав суперадміністратора. · Пароль · Залиште порожнім, щоб зберегти поточний пароль · Права доступу · Дозволи успадковуються від цієї ролі та оновлюються після її зміни. · Назва ролі · Вибрати всі · Суперадміністратор · Усі дозволи активні. Захищені операції доступні лише власнику. · Ім'я користувача · Перегляд груп · Виберіть групи адміністратора. Доступ до вхідних підключень визначається цими групами автоматично. Дозволи окремо визначають доступні операції. · Створення груп · Видалення груп · Редагування груп · Немає доступних груп. Спочатку додайте вхідні підключення до групи. · Групи · Звичайно

</details>

<a id="panel-template-78"></a>
<details>
<summary>modals/awg_config_modal.html</summary>

[web/html/modals/awg_config_modal.html](web/html/modals/awg_config_modal.html)

Скопійовано · Копіювати · Завантажити · Конфігурація AmneziaWG · Конфігурація AmneziaWG ще не доступна для цього облікового запису.

</details>

<a id="panel-template-79"></a>
<details>
<summary>modals/client_bulk_modal.html</summary>

[web/html/modals/client_bulk_modal.html](web/html/modals/client_bulk_modal.html)

Клієнти · Закрити · Коментар · Кількість клієнтів · Початок використання · Тривалість · Перший · Останній · Метод · Постфікс · Префікс · додається до кожного облікового запису в групі. · сервер створює для кожного облікового запису власні облікові дані. Змінюйте їх по черзі зі списку клієнтів. · Виберіть щонайменше один вхідний на вкладці «Вхідні». · Годинник починається, коли вони вперше підключаються, а не коли ви зберігаєте. · Вхідні · прийнято · із цих імен уже належать обліковому запису. Електронний лист має бути унікальним для кожного вхідного листа, щоб сервер відхилив увесь пакет. · ця партія нічого не створить. Перевірте рахунок або перші та останні числа. · більше · Загальний трафік · вісім символів x означають випадкове ім’я, яке надається кожному обліковому запису під час його створення. · трафік скидається на цьому циклі. 0 вимикає його. · поновлювати кожні · Клієнт не може одночасно бути у двох вхідних l2tp, pptp або ikev2. Ці протоколи використовують спільну службу, яка не повідомляє, до якого вхідного належить вхід, тому клієнта завжди обслуговуватиме вхідний з меншим id. · Вибрати всі · днів · Термін дії закінчується · Ніколи · Безліміт · Ідентичність · попередній перегляд · ідентифікатор чату Telegram · не пов’язано · використовуйте тривалість · Виберіть дату · 0 = без терміну дії · 0 = без обмежень (одиниця: ГБ) · Зміни групи застосовуються до всіх її користувачів. Перед використанням додайте нові вхідні підключення до групи. · Немає доступних груп. Спочатку додайте вхідні підключення до групи. · Групи · Загальна витрата · Префікс+Num+Постфікс · Випадковий · Випадковий+префікс · Випадковий+Префікс+Число · Випадковий+Префікс+Num+Постфікс · Днів на 1 ГБ · Звичайно

</details>

<a id="panel-template-80"></a>
<details>
<summary>modals/client_membership_modal.html</summary>

[web/html/modals/client_membership_modal.html](web/html/modals/client_membership_modal.html)

Скасувати · Закрити · Коментар · Завантаження після порога · Потрібні необмежений пакет, додатний поріг і швидкості завантаження та вивантаження. · Показувати умови на сторінці підписки · До досягнення порога в поточному циклі діють звичайні обмеження швидкості. Після цього в кожному напрямку діє нижча межа. · Поріг трафіку · Справедливе використання · Необмежений трафік · Вивантаження після порога · Записувати активність підключень · Записувати вихідні IP-адреси й видимі домени призначення цього клієнта під час використання локального Xray. · Початок використання · Тривалість · Додати клієнта · Термін дії цього облікового запису вже минув. Введіть нову кількість днів, щоб задати новий термін; якщо не чіпати поле, залишиться попередній. · Авт · Автопоновлення · Після збереження підписка поновлюється автоматично, коли вичерпується трафік або спливає термін дії. · Ліміт автоматичних продовжень · 0 дозволяє необмежену кількість автопродовжень · Залиште поле порожнім, щоб використати ліміт трафіку або термін дії поточного пакета. 0 означає відсутність обмеження. · Залишилося продовжень · Скинути лічильник успішних продовжень · Виконано продовжень · Зміна одного з цих облікових записів виключає кожен вхідний канал, який його використовує, доки абонент не оновить свою конфігурацію. · облікові дані · один набір на обліковий запис, спільний для кожного вхідного каналу, який його обслуговує. Поле використовується лише протоколами, зазначеними поруч із ним. · Годинник починається, коли вони вперше підключаються, а не коли ви зберігаєте. · Редагувати клієнта · Off призупиняє дію облікового запису під час кожного вхідного повідомлення. · Вхідні · Обмеження пристроїв · Обмеження пристроїв може бути лише меншим за значення вхідного. Більше число зменшується до значення вхідного, бо адреси кожного облікового запису виділяються блоком такого розміру. · Одночасні пристрої цього облікового запису. Порожнє поле дотримується вхідного. · Обмеження завантаження · Успадковує вхідний · Обмеження IP · Одночасні адреси джерела. 0 дотримується вхідного. · 0 = без обмежень: на вхідному з обмеженою швидкістю цей обліковий запис від нього звільняється. Залиште поле порожнім, щоб дотримуватися вхідного. Якщо обліковий запис є в кількох вхідних, діє найсуворіше обмеження. KB/s і MB/s — байти за секунду (основа 1024); Mbps — мегабіти за секунду. · Обмеження діють лише для вибраних протоколів, що їх підтримують. Ліміт IP рахує одночасні адреси джерела, а не пристрої за одним NAT. · Обмеження вивантаження · Усі поля тут типово порожні, тобто цей обліковий запис дотримується налаштувань своїх вхідних. Заповніть будь-яке з них, щоб перевизначити вхідний лише для цього облікового запису. · ім’я користувача Naive · Немає вхідних · Обліковий запис зберігає облікові дані, квоту та історію трафіку, але його ніхто не обслуговує: підключитися він зможе лише після вибору вхідного. · відновити · Строк пакета (дні) · трафік скидається на цьому циклі. 0 вимикає його. · поновлювати кожні · Клієнт не може одночасно бути у двох вхідних l2tp, pptp або ikev2. Ці протоколи використовують спільну службу, яка не повідомляє, до якого вхідного належить вхід, тому клієнта завжди обслуговуватиме вхідний з меншим id. · Секрет · Вибрати всі · Вхід 2022-blake3 має власний ключ, створений для цього членства, і не використовує пароль вище. Відкрийте його конфігурацію або QR, щоб видати клієнту правильне значення. · пароль — це base64 довжини ключа, який вимагає вхідне повідомлення shadowsocks-2022. Кожен інший протокол приймає його як звичайний рядок. · днів · Минув · Термін дії закінчується · вхідні · Ліворуч · Місяці · Ніколи · новий клієнт · заповнюється під час введення. · Безліміт · Витрачено · Роки · Ідентичність · Обмеження · Підключено · Підключення до Telegram · Посилання для підключення скопійовано · Скопіювати посилання для підключення · Виділіть і скопіюйте посилання для підключення з поля · Відключити Telegram · Немає підключення · Створити нове посилання · ідентифікатор чату Telegram · Посилання дійсне до · не пов’язано · Оновити статус Telegram · не використовується жодним вибраним вхідним · використовуйте тривалість · Виберіть дату · UUID · ім’я користувача VPN · 0 = без терміну дії · 0 = без обмежень (одиниця: ГБ) · Зміни групи застосовуються до всіх її користувачів. Перед використанням додайте нові вхідні підключення до групи. · Немає доступних груп. Спочатку додайте вхідні підключення до групи. · Групи · Електронна пошта · Увімкнено · Скинути трафік · Ви впевнені, що хочете скинути трафік? · Загальна витрата · Днів на 1 ГБ · Рекламна мітка · Мітка, задана для ОДНОГО цього облікового запису, переводить УВЕСЬ вхідний на проміжні релеї Telegram. Усі інші облікові записи на ньому теж виходять напряму з цього сервера, і ваші правила маршрутизації Xray перестають застосовуватися до жодного з них. Зніміть мітки з усіх облікових записів тут, щоб повернути маршрутизацію. · Просувайте спонсорський канал міткою від @MTProxybot. Прочитайте попередження перед увімкненням: вона вимикає маршрутизацію Xray для всіх облікових записів цього вхідного. · 32 шістнадцяткові символи від @MTProxybot · Пароль · Зберегти · ID підписки · Звичайно

</details>

<a id="panel-template-81"></a>
<details>
<summary>modals/dns_presets_modal.html</summary>

[web/html/modals/dns_presets_modal.html](web/html/modals/dns_presets_modal.html)

Встановити · Сімейний

</details>

<a id="panel-template-82"></a>
<details>
<summary>modals/gre_config_modal.html</summary>

[web/html/modals/gre_config_modal.html](web/html/modals/gre_config_modal.html)

Скопійовано · Вимкнено · Публічний IPv4 маршрутизатора · Введіть публічний IPv4 маршрутизатора цього клієнта. Для динамічної адреси залиште поле порожнім. Збережіть для оновлення конфігурацій. · Завантажити .txt · Шлюз (маршрут за замовчуванням) · його вихідну форму, ящик за ящиком · Налаштування Linux (клацніть, щоб скопіювати) · Налаштування MikroTik RouterOS (клацніть, щоб скопіювати) · Адреса сервера (їх «віддалений») · Їх адреса тунелю · Ще не існує слотів GRE. Відредагуйте обліковий запис клієнта, введіть загальнодоступну IP-адресу маршрутизатора або залиште поле порожнім для динамічної адреси, а потім збережіть. · Використовуйте цей вхідний як вихідний · a /32 з блоку цього облікового запису, а не пара /30 · Інкапсуляція FOU · Порт ФОУ · Налаштування GRE · Версія IKE · Локальний ID IPsec · IPsec необов’язковий: приймаються як зашифровані, так і чисті GRE. · Попередньо спільний ключ IPsec · Віддалений ID IPsec · Потрібен IPsec: голий GRE від цього клієнта буде видалено. · залиште порожнім · залиште порожнім, обидві сторони отримають однакове значення · залиште поле порожнім для однодомашнього хосту · Місцева адреса · зовнішній TTL є стороннім і не повинен збігатися · Адреса однорангового тунелю · Адреса сервера · ідентичність, яку представляє ЦЯ панель · Публічна адреса віддаленого сервера належить до поля Peer IP цього облікового запису. Залиште обидві адреси порожніми лише для динамічного необробленого GRE; Для FOU потрібен закріплений вузол. · цей вхідний приймає будь-яку ідентичність від однорангового · цей вхідний приймає будь-який, тому ввімкнути або вимкнути обидва працюють · цей вхідний вихід передбачає чистий GRE · цей вхідний канал не використовує FOU для цього вузла · для цього вхідного повідомлення потрібен IKEv2 · цей вхідний ефективний MTU · цієї панелі, оскільки дальня сторона досягає її · цей одноранговий слот закріплений і загорнутий в UDP · Адреса тунелю · Незашифрований: цей тунель передає відкритий текст. · IPsec попередній спільний ключ · Зберегти

</details>

<a id="panel-template-83"></a>
<details>
<summary>modals/inbound_info_modal.html</summary>

[web/html/modals/inbound_info_modal.html](web/html/modals/inbound_info_modal.html)

Коментар · Скопійовано · Копіювати · Вичерпано · Вимкнено · Доменне ім`я · Завантажити · Увімкнено · Шифрування · Хост · Був(ла) онлайн · Немає · Дні(в) · Заморожений · зовнішній проксі · Потік · Обмеження IP · Журнал IP · Очистити журнал · Адреса · Клієнт · Створено · Порт призначення · Деталі · Електронна пошта · Тривалість · Мережа · Порт · Цільова адреса · Загальна витрата · Оновлено · Конфігурація · URL · Json посилання · Підтримка активності · Режим · Без налаштування ядра · Посилання на підписку · Підписка URL · Telegram Ідентифікатор чату · Помилка завантаження IP-адрес · Посилання · Автентифікація · Дозволені IP-адреси · Спільний ключ · Публічний ключ · Приватний ключ · Пароль · Шлях · Протокол · Залишилося · Беспека · Статус · Протокол передачи · Використання · Ім'я користувача

</details>

<a id="panel-template-84"></a>
<details>
<summary>modals/inbound_modal.html</summary>

[web/html/modals/inbound_modal.html](web/html/modals/inbound_modal.html)

Скасувати · Закрити · Тривалість · Обмеження доступу · необхідні CA, сертифікат сервера та шляхи до ключів сервера · потрібні сертифікат CA та сертифікат сервера · увімкнути TCP, UDP або обидва · зовнішній проксі · Ідентичність · Слухач · Мережа · Політика · порт має бути від 1 до 65535 · для режиму PSK потрібен попередній спільний ключ · Загальний трафік · Беспека · цей протокол не запуститься без сертифіката сервера та ключа · Налаштування · Винюхування · порт TCP має бути від 1 до 65535 · TLS-Crypt увімкнено, тому потрібен його ключ · TLS-Crypt увімкнено, тому потрібен його ключовий шлях · Транспорт · порт UDP має бути від 1 до 65535 · від цієї комбінації XHTTP категорично відмовляється ядро · Ніщо цьому не заважає. · Необхідно вибрати принаймні один шифр · Клієнти Clash і mihomo не отримають цього вхідного повідомлення · Все одно згенеруйте · Порт має бути цілим числом від 1 до 65535 · Самопідписаний сертифікат — застереження клієнта IKEv2 · Самопідписаний сертифікат — застереження Windows SSTP · Вбудований клієнт Windows SSTP відхиляє самопідписані сертифікати, якщо ви не імпортуєте ЦС у сховище довірених кореневих центрів сертифікації комп’ютера ТА не встановите NoCertRevocationCheck=1 у реєстрі. У рідному клієнті Windows немає параметра «ігнорувати сертифікат». Для реальних користувачів віддайте перевагу сертифікату, підписаному ЦС, прив’язаному до імені хоста. Усе одно створити самопідписаний сертифікат? · Власні клієнти IKEv2 для Windows/iOS/Android відхиляють самопідписані сертифікати, якщо ви не імпортуєте згенерований ЦС у довірені корені пристрою. Віддавайте перевагу сертифікату, підписаному ЦС, прив’язаному до імені хоста для реальних користувачів. Згенерувати самопідписаний сертифікат CA + сервера? · Звичайно

</details>

<a id="panel-template-85"></a>
<details>
<summary>modals/membership_info_modal.html</summary>

[web/html/modals/membership_info_modal.html](web/html/modals/membership_info_modal.html)

Копіювати · Вимкнено · Завантажити · Увімкнути · Більше інформації · Офлайн · Використання за вхідним з’єднанням · Для цього протоколу немає чого передавати. · Термін дії закінчується · Використання з невідомим вхідним з’єднанням · Це використання вже враховано в загальному обсязі акаунта. Вхідне з’єднання невідоме; додавайте його до визначеного використання лише один раз. · Експорт PDF · Експорт TXT · Протокол · Пульт ID · Адреса · Пароль · Протокол передачи · Ім'я користувача

</details>

<a id="panel-template-86"></a>
<details>
<summary>modals/nord_modal.html</summary>

[web/html/modals/nord_modal.html](web/html/modals/nord_modal.html)

Вимкнено · Увімкнено · Увійти · Вийти · Для вибраної країни не знайдено серверів · Додано вихідний зв’язок NordVPN · Вихідні дані NordVPN оновлено · Токен доступу · Додати вихідний · Усі міста · Місто · Країна · Навантаження · Статус виходу · Приватний ключ · Сервер · Налаштування · Скидання · Зберегти

</details>

<a id="panel-template-87"></a>
<details>
<summary>modals/prompt_modal.html</summary>

[web/html/modals/prompt_modal.html](web/html/modals/prompt_modal.html)

Скасувати · Звичайно

</details>

<a id="panel-template-88"></a>
<details>
<summary>modals/qrcode_modal.html</summary>

[web/html/modals/qrcode_modal.html](web/html/modals/qrcode_modal.html)

Скопійовано · Підписка · Використовувати IPv4 для хоста

</details>

<a id="panel-template-89"></a>
<details>
<summary>modals/representative_role_modal.html</summary>

[web/html/modals/representative_role_modal.html](web/html/modals/representative_role_modal.html)

Дозволити всі групи · Дозволені групи · представницька роль · Усі користувачі · Створити · Видалити · Заборонити перегляд після вичерпання квоти · Відключати користувачів після вимкнення реселера · Відключати користувачів після вичерпання квоти реселера · Максимальна квота трафіку на користувача (ГБ) · Максимальна кількість користувачів · Мінімальна квота трафіку на користувача (ГБ) · Ім'я · власні користувачі · Перегляд · скинути використання · скасувати підписку · Редагувати · Права керування користувачами

</details>

<a id="panel-template-90"></a>
<details>
<summary>modals/reseller_modal.html</summary>

[web/html/modals/reseller_modal.html](web/html/modals/reseller_modal.html)

Закрити · Редагувати · Представник має налаштувати власний застосунок автентифікації перед використанням панелі. Скасування вимоги не вимикає вже налаштовану автентифікацію. · Вимагати двофакторну автентифікацію · Активність клієнтів · Дозволити заморожування облікових записів клієнтів · Немає доступних груп. Спочатку додайте вхідні підключення до групи. · Виберіть групи представника. Зміни вхідних підключень групи застосовуються автоматично. Роль обмежує групи, які можна призначити. · Групи · Мінімальне поповнення (Гб) · Дозволити огляд · Сторінка огляду описує саму машину: ядро, процесор, диск, публічний IP, оновлення панелі. До реселера все це стосунку не має, тому за замовчуванням сторінка йому недоступна. Увімкніть, щоб цей реселер міг відкривати огляд і щоб сторінка була в його бічній панелі. · Огляд керування · Чи огляд призначено лише для читання, чи може також діяти. Потрібен огляд дозволу, на якому знаходяться ці елементи керування. Зауважте, що для кожного з них (перейменування панелі, кнопок Xray, геофайлів) також потрібен дозвіл, який не має роль торгового посередника, тому сам по собі цей перемикач не показує нічого, що торговельний посередник може зараз використовувати. Саме тут грант уже існує в той день, коли одна з цих дій стає їхньою. · Увімкнено · Псевдонім · Пароль · Залиште порожнім, щоб зберегти поточний пароль · Додайте ГБ до балансу цього реселера. Сума одразу потрапляє до доступного йому для продажу трафіку. · представницька роль · Вибрати всі · Баланс трафіку · Баланс у ГБ, з якого цей реселер створює акаунти. Акаунт на 10 ГБ списує з нього 10 ГБ. Під час видалення акаунта або зменшення його трафіку повертається лише те, що клієнт так і не витратив. · Безліміт · Пропускає перевірку балансу. Витрати все одно рахуються, тож якщо згодом увімкнути ліміт, до нього увійде й усе вже продане. · Ім'я користувача · Додати роль · Ролей ще немає. Спочатку додайте роль. · Виберіть роль · Щось пішло не так · Звичайно

</details>

<a id="panel-template-91"></a>
<details>
<summary>modals/ssh_config_modal.html</summary>

[web/html/modals/ssh_config_modal.html](web/html/modals/ssh_config_modal.html)

Скопійовано · Копіювати · Завантажити · Деталі підключення · Конфігурація SSH ще не доступна для цього облікового запису. · Поділитися посиланням (сканувати або імпортувати) · sing-box вихідний · Конфігурація SSH

</details>

<a id="panel-template-92"></a>
<details>
<summary>modals/text_modal.html</summary>

[web/html/modals/text_modal.html](web/html/modals/text_modal.html)

Скопійовано · Копіювати

</details>

<a id="panel-template-93"></a>
<details>
<summary>modals/two_factor_modal.html</summary>

[web/html/modals/two_factor_modal.html](web/html/modals/two_factor_modal.html)

Скасувати · Підтвердити · Скопійовано · Поточний пароль · 1. Відскануйте цей QR-код у програмі для аутентифікації або скопіюйте токен біля QR-коду та вставте його в програму · 2. Введіть код з програми · Щоб налаштувати двофакторну аутентифікацію, виконайте кілька кроків:

</details>

<a id="panel-template-94"></a>
<details>
<summary>modals/warp_modal.html</summary>

[web/html/modals/warp_modal.html](web/html/modals/warp_modal.html)

Створити · Видалити · Вимкнено · Увімкнено · Більше інформації · Загальний трафік · Закритий ключ · Тип облікового запису · Пристрій увімкнено · Пристрій ID · Модель пристрою · Назва пристрою · ключ · Ліцензійний ключ · Роль · Дані WARP+ · Ліцензійний ключ WARP/WARP+ · Токен доступу · Інформація про обліковий запис · Додати вихідний · Статус виходу · Налаштування · Скидання · Оновити · Використання

</details>

<a id="panel-template-95"></a>
<details>
<summary>modals/warp_socks_modal.html</summary>

[web/html/modals/warp_socks_modal.html](web/html/modals/warp_socks_modal.html)

Закрити · виберіть спосіб маршруту через Cloudflare WARP: · Шкарпетки WARP (офіційний WARP-CLI) · Додати SOCKS Outbound · SOCKS outbound added — Xray now routes through the local WARP proxy. · встановлює офіційний warp-cli Cloudflare на сервер і запускає його в режимі проксі SOCKS5 на вибраному порту. Потім додайте вихідний маршрут до маршруту Xray через 127.0.0.1:&lt;port&gt;. · Встановити та підключитися · порт SOCKS5 · Перевстановіть · Видалити · WARP WireGuard · Успішно

</details>

<a id="panel-template-96"></a>
<details>
<summary>modals/wgc_config_modal.html</summary>

[web/html/modals/wgc_config_modal.html](web/html/modals/wgc_config_modal.html)

Скопійовано · Копіювати · Завантажити · Конфігурація WireGuard ще не доступна для цього облікового запису. · Конфігурація WireGuard

</details>

<a id="panel-template-97"></a>
<details>
<summary>modals/xray_balancer_modal.html</summary>

[web/html/modals/xray_balancer_modal.html](web/html/modals/xray_balancer_modal.html)

Закрити · Запасний варіант · Найменше навантаження · Найменший пінг · Випадковий · Кругова система · Селектори · Стратегія · Перемикання при збої · Резервні вихідні з’єднання · Основне з’єднання використовується, доки воно доступне. У разі збою вибирається доступне резервне з’єднання з найменшою затримкою. · Основне вихідне з’єднання · Перемикання шлюзу · Звичайних перевірок за цикл · Аварійні з’єднання · Аварійних перевірок за цикл · Інтервал аварійних перевірок · Інтервал звичайних перевірок · Поріг затримки (мс) · Хвилини · Секунди · Резервні з’єднання за порядком · Тег · Унікальний тег · Звичайно

</details>

<a id="panel-template-98"></a>
<details>
<summary>modals/xray_dns_modal.html</summary>

[web/html/modals/xray_dns_modal.html](web/html/modals/xray_dns_modal.html)

Закрити · Підтвердити · Порт · Остаточний запит · Пропустити резервний варіант · Вимкнути кеш · Домени · Очікувані IP · Стратегія запиту · Неочікувані IP · Адреса

</details>

<a id="panel-template-99"></a>
<details>
<summary>modals/xray_fakedns_modal.html</summary>

[web/html/modals/xray_fakedns_modal.html](web/html/modals/xray_fakedns_modal.html)

Закрити · Підтвердити · Підмережа IP-пулу · Розмір пулу

</details>

<a id="panel-template-100"></a>
<details>
<summary>modals/xray_outbound_modal.html</summary>

[web/html/modals/xray_outbound_modal.html](web/html/modals/xray_outbound_modal.html)

Закрити · Попередньо спільний ключ IPsec · Посилання успішно імпортовано... · Невірне посилання! · Об’єкт XHTTP має бути об’єктом JSON · Повторне підключення · підключено · Група авторизації · Режим автентифікації · автентифікація PPP · установіть усі чотири заголовки або жодного: вони замінюють чотири типи пакетів разом, тому частковий набір порушує половину з них. · сертифікат CA · Шлях сертифіката CA · сертифікат клієнта · Шлях сертифіката клієнта · Вниз · Адреса · Додаткові директиви · Директиви додано дослівно. Ніколи не вставляйте сюди вбудований ключ, блок tls-auth або tls-crypt: це поле не вважається секретним, тому його може прочитати будь-хто, хто може перерахувати вихідні дані. Використовуйте поля вище. · інкапсуляція FOU · порт FOU · версія IKE · імпортовано у форму. Нічого не буде збережено, доки ви не підтвердите. · Цей файл порожній. · Ключі, для яких форма тунелю не має поля, опущені: · немає у файлі, тому збережене значення зберігається: · не конфігурація WireGuard: очікується розділ або пара ключ = значення в рядку · не конфігурація WireGuard: вона не містить ані приватного ключа [інтерфейсу], ані публічного ключа [однорангового пристрою]. · Цей файл не вдалося прочитати. · пропустити перевірку сертифіката · IPsec · IPsec Локальний ідентифікатор · IPsec попередній спільний ключ · Ключ — це перемикач: залиште це поле порожнім для звичайного тунелю без IPsec. · Віддалений ID IPsec · залиште поле порожнім, щоб зберегти збережений секрет · Keepalive (секунди) · ключ клієнта · Шлях ключа клієнта · Пароль ключа клієнта · Локальна адреса · локальний ідентифікатор · шифрування MPPE · PPTP без MPPE — це тунель відкритого тексту. Це також єдиний параметр, у якому працюють PAP або CHAP, оскільки ключі MPPE надходять від обміну MS-CHAP. · для цієї збірки немає драйвера. · Вимкнути DTLS (лише TLS) · протокол клієнта · Пароль · адреса однорангового тунелю · одноранговий відкритий ключ · Порт · попередній ключ · Закритий ключ · профіль OpenVPN (.ovpn) · Транспорт · HTTP проксі · попередній спільний ключ · потрібен EKU сертифіката сервера · віддалений селектор трафіку · адреса сервера · PIN-код сертифіката сервера · очікуваний ідентифікатор сервера · SOCKS5 проксі · наберіть VPN-сервер через цей проксі. Проксується лише зовнішнє з’єднання; адреса виходу залишається VPN. Для профілю UDP потрібен проксі-сервер, щоб дозволити UDP ASSOCIATE - якщо він не підтримує, використовуйте профіль TCP постачальника. · Пароль проксі · Порт проксі · Ім’я користувача проксі · ключ tls-auth · ключ tls-crypt · Сертифікати з файлів · секрет TOTP · адреса тунелю · Вгору · Ім'я користувача · буде видалено, коли ви збережете · Звичайно

</details>

<a id="panel-template-101"></a>
<details>
<summary>modals/xray_reverse_modal.html</summary>

[web/html/modals/xray_reverse_modal.html](web/html/modals/xray_reverse_modal.html)

Закрити · Міст · Домен · Взаємозв'язок · Портал · Тег · Тип · Вхідний · Вихідний · Звичайно

</details>

<a id="panel-template-102"></a>
<details>
<summary>modals/xray_rule_modal.html</summary>

[web/html/modals/xray_rule_modal.html](web/html/modals/xray_rule_modal.html)

Закрити · логін · Мережа · Порт · Ім'я · Значення · Атрибути · Тег балансира · напр. адреса електронної пошти · Вхідні теги · Вихідний тег · Вихідні IP-адреси · Порт джерела · Маршрут VLESS · Неможливо використовувати balancerTag і outboundTag одночасно. Якщо використовувати одночасно, працюватиме лише outboundTag. · Домен · Елементи, розділені комами · Протокол · Звичайно

</details>

<a id="panel-template-103"></a>
<details>
<summary>nodes.html</summary>

[web/html/nodes.html](web/html/nodes.html)

Скасувати · Підтвердити · Видалити · Редагувати · Увімкнути · Перевизначено · Зберегти це перевизначення, перезаписати файл і перезапустити ядро зараз? · для завершення налаштування потрібне перезавантаження · це ядро не постачає модулі PPP/L2TP, які потрібні L2TP і PPTP. Програма встановлення встановила ядро, яке підтримує, і встановила його як стандартне завантаження. Linux завантажує лише нові модулі під час нового завантаження, тому для завершення потрібно одне перезавантаження. · Показати журнал кроків · Додати вузол · публічний домен або IP-адреса вузла · оновіть агент вузла, щоб увімкнути елементи керування часом виконання та редагування конфігурації. · Зміни застосовуються до вибраного вузла. Повна заміна файлу перекриває автоматично створені налаштування; під час додавання користувачів може знадобитися скидання заміни. Зупинка служб VPN зберігає підключення агента керування. · Налаштування ядра · команду скопійовано · Копіювати команду · виберіть лише ті ядра, які потрібні на цьому вузлі. Xray встановлюється як залежність маршрутизації/обліку, коли це потрібно ядру VPN. Необхідним пакетам ядра може знадобитися доступ до мережі. · Керування ядрами · Видалити цей вузол? Спочатку видаліть його вхідні межі. · Немає підключених вузлів · Помилка · додайте вузол, запустіть його команду встановлення на віддаленому сервері, а потім інсталюйте тут необхідні ядра. Призначте вхідні адреси цьому вузлу та додайте їх до того самого облікового запису клієнта. · перед підключенням вузлів відкрийте центральну панель за допомогою HTTPS. Для приватного сертифіката використовуйте опцію CA-файлу інсталятора. · встановлено, немає активних вхідних повідомлень · команда встановлення вузла · Не вдалося встановити · встановити вибрані ядра · Встановлені ядра · встановлення · Назва розташування · Німеччина / Франкфурт · для цього ядра ще не існує вхідного або файлу конфігурації. Спершу створіть вхідний. · Не встановлено · відключено/вимкнено · підключено · запустіть цю команду від імені користувача root на віддаленому сервері. Термін дії одноразового коду сполучення закінчується через 15 хвилин. Жодне ядро ​​VPN не встановлено, доки ви не надішлете його тут. · Очікування, поки вузол отримає запит · залежність ядра вимагає ручного перезавантаження цього вузла. · Підключити знову · Перезапустити · Запущено · Зберегти й застосувати · Вибрати все · виберіть і скопіюйте команду · Спільні залежності можуть обслуговувати інші ядра. Зупиніть залежні ядра перед припиненням спільної залежності; видаліть залежні ядра перед видаленням Xray. RADIUS і SSH вбудовані в агент: видалення вимикає їх функцію. · Почати · Зупинити · зупинено · Вузли та локації · Видалити ядро · Видалити це ядро? Його вхідні адреси, користувачі та лічильники будуть збережені; уражені з’єднання VPN припиняться. · Скидання

</details>

<a id="panel-template-104"></a>
<details>
<summary>resellers.html</summary>

[web/html/resellers.html](web/html/resellers.html)

Скасувати · Закрити · Підтвердити · Видалити · Вимкнено · Редагувати · Увімкнено · Завантаження... · Немає даних. · Очікує налаштування · Вимагати двофакторну автентифікацію · Перемістити цей обліковий запис і його клієнтів до кошика? Налаштування, ліміти й терміни дії буде збережено. · Двофакторна аутентифікація · Групи · Акаунти · Додати реселера · Дозволити огляд · Огляд керування · Доступно · Видалити реселера · видаліть торговельного посередника та видаліть його облікові записи · Видалити цього реселера? Цю дію не можна скасувати. · це вплине на облікові записи. Виберіть, що з ними робити: · видаліть торговельного посередника, збережіть облікові записи · облікові записи продовжують працювати та переходять до адміністратора. Вони припиняють зараховувати будь-який баланс торгового посередника. · Редагувати реселера · Поповнити · Обсяг (ГБ) · Додайте ГБ до балансу цього реселера. Сума одразу потрапляє до доступного йому для продажу трафіку. · Поповнення балансу трафіку · Реселери · Безліміт · Витрачено · Ім'я користувача · Додати роль · Видалити цю невикористану роль? · Ролей ще немає. Спочатку додайте роль. · Ролі реселерів

</details>

<a id="panel-template-105"></a>
<details>
<summary>security.html</summary>

[web/html/security.html](web/html/security.html)

Вимкнено · Редагувати · Увімкнено · Вимагати двофакторну автентифікацію · Адміністратор вимагає двофакторну автентифікацію. Налаштуйте її перед використанням панелі. Поки вона обов’язкова, вимкнути її неможливо. · Відкрийте Telegram і підтвердьте підключення · Від’єднати · Створити посилання для Telegram · Не підключено · Telegram · Безпека облікового запису · Скопіювати посилання для підключення · Конфігурацію збережено · Telegram Бот · Поточний пароль · Новий пароль · Двофакторна аутентифікація · Додає додатковий рівень аутентифікації для підвищення безпеки. · Вимкнути двофакторну аутентифікацію · Введіть код з програми, щоб вимкнути двофакторну аутентифікацію. · Увімкнути двофакторну аутентифікацію · Реклама бренду · Назва бренду · Зв’язатися з підтримкою · Зберегти · 🔄 Оновити · Код

</details>

<a id="panel-template-106"></a>
<details>
<summary>settings/panel/general.html</summary>

[web/html/settings/panel/general.html](web/html/settings/panel/general.html)

Автоматичне створення клієнтів · Автоматичне видалення клієнтів · Розділяється комами; за замовчуванням: true,1,yes,on · cron-подібний рядок, напр. @every 1m · Термін дії за умовчанням (дні) · Обмеження за замовчуванням IP · Загальна сума за замовчуванням (GB) · Увімкнути синхронізацію LDAP · Увімкнути, якщо атрибут означає вимкнено (наприклад, shadowInactive) · Атрибут загального прапора (необов’язково) · Якщо встановлено, замінює прапор VLESS; напр. shadowInactive · Вхідні теги · Перевернути прапор · Хост LDAP · Порт LDAP · Вхідних місць не знайдено. Створіть його у Inbounds. · Виберіть вхідні адреси для керування (автоматичне створення/delete) · Розклад синхронізації · Справжні цінності · Використовуйте TLS (LDAPS) · Атрибут користувача (username/email) · Фільтр користувача · Атрибут прапора VLESS · Назва бренду · Відображається на сторінці входу, у панелі та заголовку браузера. Залиште порожнім для типової назви. · Сертифікати · Дата та час · Тип календаря · Заплановані завдання виконуватимуться на основі цього календаря. · Повідомлення про дату закінчення · Отримувати сповіщення про термін дії при досягненні цього порогу. (одиниця: день) · Зовнішній трафік · Інформація про зовнішній трафік · Інформувати зовнішній API про кожне оновлення трафіку. · Інформаційний URI зовнішнього трафіку · Оновлення трафіку надсилаються на цей URI. · Мова · Сповіщення · Розмір сторінки · Визначити розмір сторінки для вхідної таблиці. (0 = вимкнено) · Домен прослуховування · Доменне ім'я для веб-панелі. (залиште порожнім, щоб слухати всі домени та IP-адреси) · Слухати IP · IP-адреса для веб-панелі. (залиште порожнім, щоб слухати всі IP-адреси) · Порт прослуховування · Номер порту для веб-панелі. (має бути невикористаний порт) · Шлях URL · Шлях URL для веб-панелі. (починається з ‘/‘ і закінчується ‘/‘) · Шлях приватного ключа · Шлях до файлу приватного ключа для веб-панелі. (починається з ‘/‘) · Шлях відкритого ключа · Шлях до файлу відкритого ключа для веб-панелі. (починається з ‘/‘) · Модель зауваження та роздільний символ · Зразок зауваження · Тривалість сеансу · Тривалість, протягом якої ви можете залишатися в системі. (одиниця: хвилина) · Часовий пояс · Заплановані завдання виконуватимуться на основі цього часового поясу. · Повідомлення про обмеження трафіку · Отримувати сповіщення про обмеження трафіку при досягненні цього порогу. (одиниця: ГБ) · Загальні конфігурації · Пароль

</details>

<a id="panel-template-107"></a>
<details>
<summary>settings/panel/security.html</summary>

[web/html/settings/panel/security.html](web/html/settings/panel/security.html)

Підтвердити · Поточний пароль · Новий пароль · Нове ім'я користувача · Поточне ім'я користувача · Облікові дані адміністратора · Двофакторна аутентифікація · Увімкнути 2FA · Додає додатковий рівень аутентифікації для підвищення безпеки.

</details>

<a id="panel-template-108"></a>
<details>
<summary>settings/panel/service.html</summary>

[web/html/settings/panel/service.html](web/html/settings/panel/service.html)

Запущено · зупинено · Застосувати · Автооновлення · Запуск під час завантаження · увімкніть службу, щоб панель запускалася автоматично після перезавантаження. · встановлено · Статус служби · оперативний вихід статусу systemctl і журналу пристрою. · Завантажити за умовчанням · назва служби · назва модуля systemd для панелі (без .service). За замовчуванням: vpn-ui. · ще немає статусу. · цей хост не має systemctl (не система systemd), тому службою не можна керувати тут. · під час завантаження · Запустіть зараз · негайно запустіть службу. Якщо панель зараз працює вручну на тому самому порту, спочатку зупиніть цей екземпляр (або перезавантажте), щоб служба могла взяти на себе роботу. · Статус · поточний стан пристрою. · файл сервісного блоку · блок systemd, записаний у /etc/systemd/system/&lt;name&gt;.service. Відредагуйте, якщо вам потрібні спеціальні параметри, а потім Застосувати. · Служба Systemd

</details>

<a id="panel-template-109"></a>
<details>
<summary>settings/panel/ssl.html</summary>

[web/html/settings/panel/ssl.html](web/html/settings/panel/ssl.html)

Скасувати · Ці служби читають сертифікат лише під час запуску, тож підхопити новий можуть тільки перезапуском. Якщо вимкнено, вони й далі віддаватимуть попередній сертифікат до свого наступного перезапуску. · Перш ніж витрачати спробу · API-токен Cloudflare · Потрібні права Zone:DNS:Edit на цю зону та Zone:Zone:Read. Токен передається до acme.sh через змінні середовища, не зберігається в налаштуваннях і ніколи не повертається на цю сторінку. · (лише кінцевий, без видавця) · Автопоновлення · Ким видано · Залишилось · Ім'я · Мітка · Копіювати · Видалити цей сертифікат · Керується поза цією панеллю · Отримати SSL · Введіть адресу, за якою користувачі звертаються до цього сервера. Ми самі визначимо, як підтвердити права на неї, і повідомимо про це до звернення до Let's Encrypt. · За замовчуванням · Який ключ матиме наступний сертифікат. Він задається під час випуску і потім не змінюється: щоб узяти інший, потрібен новий сертифікат. · Приватний ключ не відповідає сертифікату · Поновлення зберігає той ключ, з яким сертифікат було випущено, тож це стосується лише нових сертифікатів. · Ваша власна мітка для цього сертифіката. Вона показується поряд з іменами, які покриває сертифікат, і ніколи замість них. · Сервер доступний звичайним HTTP, тому браузери попереджають про це. Введіть адресу, за якою до нього звертаються, і ми отримаємо безкоштовний сертифікат від Let's Encrypt. · Сертифіката ще немає · Поновити · Самопідписаний · Тестовий сертифікат, йому ніхто не довіряє · Панель · Підписки · Покриває лише один рівень: app.example.com покрито, api.app.example.com — ні. · Права на wildcard можна підтвердити лише DNS-записом, тому потрібен API-токен Cloudflare. Через порт 80 це зробити неможливо. · Про wildcard-сертифікати · Токену потрібні права Zone:DNS:Edit на цю зону та Zone:Zone:Read, а сама зона має бути активною в Cloudflare, тобто її сервери імен мають вказувати туди.

</details>

<a id="panel-template-110"></a>
<details>
<summary>settings/panel/subscription/general.html</summary>

[web/html/settings/panel/subscription/general.html](web/html/settings/panel/subscription/general.html)

Підписка Clash / Mihomo · Увімкніть прямі підписки Clash і Mihomo YAML. · Підписка JSON · Сертифікати · Інформація · Інтервали · Оголошення · Текст оголошення, що відображається у VPN-клієнті · Шлях відкритого ключа · Шлях до файлу відкритого ключа для служби підписки. (починається з ‘/‘) · Домен прослуховування · Ім'я домену для служби підписки. (залиште порожнім, щоб слухати всі домени та IP-адреси) · Увімкнути службу підписки · Вмикає службу підписки. · Увімкнути маршрутизацію · Глобальне налаштування для увімкнення маршрутизації у VPN-клієнті. (Тільки для Happ) · Закодувати · Повернений вміст послуги підписки матиме кодування Base64. · Увімкнути/вимкнути JSON-кінець підписки незалежно. · Шлях приватного ключа · Шлях до файлу приватного ключа для служби підписки. (починається з ‘/‘) · Слухати IP · IP-адреса для служби підписки. (залиште порожнім, щоб слухати всі IP-адреси) · Шлях URI · Шлях URI для служби підписки. (починається з ‘/‘ і закінчується ‘/‘) · Слухати порт · Номер порту для служби підписки. (має бути невикористаний порт) · URL профілю · Посилання на ваш вебсайт, що відображається у VPN-клієнті · Правила маршрутизації · Глобальні правила маршрутизації для VPN-клієнта. (Тільки для Happ) · Показати інформацію про використання · Залишок трафіку та дата відображатимуться в клієнтських програмах. · URL підтримки · Посилання на технічну підтримку, що відображається у VPN-клієнті · Назва Підписки · Назва, яка відображається у VPN-клієнті · URI зворотного проксі · URI до URL-адреси підписки для використання за проксі. · Інтервали оновлення · Інтервали оновлення URL-адреси підписки в клієнтських програмах. (одиниця: година) · Додатково · Базовий шаблон · Загальні конфігурації

</details>

<a id="panel-template-111"></a>
<details>
<summary>settings/panel/subscription/json.html</summary>

[web/html/settings/panel/subscription/json.html](web/html/settings/panel/subscription/json.html)

Тип · Інтервал · Додайте шум · Паралелізм · Затримка (мс) · Довжина · Шуми · пакет · Пакети · видалити · Паралелізм xudp · Пряме підключення · Безпосередньо встановлює з’єднання з доменами або діапазонами IP певної країни. · Фрагментація · Увімкнути фрагментацію для пакету привітання TLS · Параметри фрагментації · мультиплексор · Передавати кілька незалежних потоків даних у межах встановленого потоку даних. · Налаштування Mux · Увімкнути Noises. · Шлях URI · Шлях URI для служби підписки. (починається з ‘/‘ і закінчується ‘/‘) · URI зворотного проксі · URI до URL-адреси підписки для використання за проксі. · Прямі домени · Прямі IP · Загальні конфігурації

</details>

<a id="panel-template-112"></a>
<details>
<summary>settings/panel/subscription/subpage.html</summary>

[web/html/settings/panel/subscription/subpage.html](web/html/settings/panel/subscription/subpage.html)

Копіювати · Діє знижена швидкість · Завантаження після порога · Поріг ще не досягнуто · Поріг трафіку · Справедливе використання · Вивантаження після порога · Хост · Був(ла) онлайн · Параметри панелі · Завантаження застосунків для підписки · Облікові дані · Параметри підключення до нативних VPN · Автопоновлення · Ліміт автоматичних продовжень · Виконано продовжень · Строк пакета (дні) · Порт · Мова · Підписка · Пароль · Залишилося · Активна · Файли конфігурації · Завантажено · Термін дії · Неактивна · Без строку · Статус · ID підписки · Інформація про підписку · Загальна квота · Безліміт · Відвантажено · Використання · Ім'я користувача

</details>

<a id="panel-template-113"></a>
<details>
<summary>settings/panel/telegram.html</summary>

[web/html/settings/panel/telegram.html](web/html/settings/panel/telegram.html)

Звіти про доставлення повідомлень · Створити посилання для Telegram · Масове надсилання повідомлень · Надсилання окремих повідомлень · Права доступу · Сповіщення · Проксі та сервер · Сервер Telegram API · Сервер Telegram API для використання. Залиште поле порожнім, щоб використовувати сервер за умовчанням. · Увімкнути Telegram Bot · Вмикає бота Telegram. · Мова Telegram-бота · Ідентифікатор чату адміністратора · Ідентифікатори чату адміністратора Telegram. (розділені комами) (отримайте тут @userinfobot) або (використовуйте команду '/id' у боті) · Час сповіщення · Час повідомлення бота Telegram, встановлений для періодичних звітів. (використовуйте формат часу crontab) · Вихідне з’єднання Xray · SOCKS Проксі · Підключайтеся до Telegram через проксі SOCKS5 або вибране вихідне з’єднання Xray. Після збереження перезапустіть панель. · Розширені налаштування crontab · Щодня опівночі · Установити щоденний час (часовий пояс панелі) · Щогодини · Першого числа кожного місяця о 00:00 · Кожні 6 годин · Кожні 12 годин · Щонеділі о 00:00 · Telegram Токен · Токен бота Telegram, отриманий від '@BotFather'. · Реклама бренду · Назва бренду · Попередження про залишок терміну дії (днів) · Резервне копіювання бази даних · Надіслати файл резервної копії бази даних зі звітом. · Сповіщення про завантаження ЦП · Отримувати сповіщення, якщо навантаження ЦП перевищує це порогове значення. (одиниця: %) · Сповіщення про вхід · Отримувати сповіщення про ім'я користувача, IP-адресу та час щоразу, коли хтось намагається увійти у вашу веб-панель. · Попередження про залишок трафіку (ГБ) · Зв’язатися з підтримкою · Ім’я користувача Telegram для зв’язку з клієнтами. Залиште поле порожнім, щоб приховати його в повідомленнях. · Загальні конфігурації

</details>

<a id="panel-template-114"></a>
<details>
<summary>settings/xray/advanced.html</summary>

[web/html/settings/xray/advanced.html](web/html/settings/xray/advanced.html)

Вхідні · Вихід · Правила маршрутизації · Шаблон розширеної конфігурації Xray · Остаточний конфігураційний файл Xray буде створено на основі цього шаблону. · Усі · Підсумкова конфігурація вузла · Робоча конфігурація з вхідними підключеннями вузла доступна лише для читання. Змінюйте налаштування через шаблон і форми вхідних підключень. · Робочий файл недоступний або перевищує ліміт відображення. Оновіть агент вузла й перезавантажте сторінку після запуску Xray.

</details>

<a id="panel-template-115"></a>
<details>
<summary>settings/xray/balancers.html</summary>

[web/html/settings/xray/balancers.html](web/html/settings/xray/balancers.html)

Підтвердити · Видалити · Редагувати · Немає доданих балансувальників. · Обсерваторія Берст · Найменше навантаження · Найменший пінг · Обсерваторія · Випадковий · Кругова система · Додати балансир · Перемикання при збої · Перемикання шлюзу · Скидання

</details>

<a id="panel-template-116"></a>
<details>
<summary>settings/xray/basics.html</summary>

[web/html/settings/xray/basics.html](web/html/settings/xray/basics.html)

Порожній · Відновити значення за замовчуванням · Стратегія протоколу свободи · Установити стратегію виведення для мережі в протоколі свободи. · Загальна стратегія маршрутизації · Установити загальну стратегію маршрутизації трафіку для вирішення всіх запитів. · Блокувати протокол BitTorrent · Журнал доступу · Шлях до файлу журналу доступу. Спеціальне значення 'none' вимикає журнали доступу · Основна Маршрутизація · Ці параметри блокуватимуть трафік на основі конкретних запитуваних протоколів і веб-сайтів. · Ці параметри блокуватимуть трафік на основі запитаних країн. · Блокувати домени · Блокувати IP · Пряме з'єднання гарантує, що певний трафік не буде маршрутизовано через інший сервер. · Прямі домени · Прямі IP · Журнал DNS · Чи включити журнали запитів DNS · Журнал помилок · Шлях до файлу журналу помилок. Спеціальне значення 'none' вимикає журнали помилок · Загальні конфігурації · Ці параметри визначатимуть загальні налаштування. · Маршрутизація IPv4 · Ці параметри спрямовуватимуть трафік на основі певного призначення через IPv4. · Журнал · Журнали можуть вплинути на ефективність вашого сервера. Рекомендується вмикати його з розумом лише у випадку ваших потреб · Рівень журналу · Рівень журналу для журналів помилок із зазначенням інформації, яку потрібно записати. · Маскувати Адресу · Маска IP-адреси, при активації автоматично замінює IP-адресу, яка з'являється у журналі. · Маршрутизація NordVPN · NordVPN · URL тесту outbound · URL для перевірки з'єднання outbound · Статистика · Статистика вхідного даунлінку · Увімкнення збору статистики для вихідного трафіку всіх вхідних проксі. · Статистика вхідного аплінку · Увімкнення збору статистики для вхідного трафіку всіх вхідних проксі. · Статистика вихідного даунлінку · Увімкнення збору статистики для вихідного трафіку всіх вихідних проксі. · заблоковано, оскільки вихідний тунель VPN працює: тунелям потрібні ці лічильники, тому панель увімкне обидва у створеній конфігурації. Лічильники є глобальними, тобто «прямими», і кожен рукописний вихід також зараховується. Видаліть тунелі, щоб повернути це налаштування. · Статистика вихідного аплінку · Увімкнення збору статистики для вхідного трафіку всіх вихідних проксі. · WARP Маршрутизація · Ці параметри маршрутизуватимуть трафік на основі певного пункту призначення через WARP.

</details>

<a id="panel-template-117"></a>
<details>
<summary>settings/xray/dns.html</summary>

[web/html/settings/xray/dns.html](web/html/settings/xray/dns.html)

Підтвердити · Видалити · Редагувати · Немає доданих DNS-серверів. · Немає доданих Fake DNS-серверів. · Додати сервер · IP клієнта · Використовується для повідомлення серверу про вказане місцезнаходження IP під час DNS-запитів · Вимкнути кеш · Вимкнути кешування DNS · Вимкнути резервний DNS · Вимкнути резервні DNS-запити · Вимкнути резервний DNS при збігу · Вимкнути резервні DNS-запити при збігу списку доменів DNS-сервера · Увімкнути DNS · Увімкнути вбудований DNS-сервер · Увімкнути паралельні запити · Увімкнути паралельні DNS-запити до кількох серверів для швидшого вирішення · Стратегія запиту · Загальна стратегія вирішення доменних імен · Мітка вхідного DNS · Ця мітка буде доступна як вхідна мітка в правилах маршрутизації. · Використовувати системні Hosts · Використовувати файл hosts з встановленої системи · Додати підроблений DNS · Загальні конфігурації · Скидання

</details>

<a id="panel-template-118"></a>
<details>
<summary>settings/xray/outbounds.html</summary>

[web/html/settings/xray/outbounds.html](web/html/settings/xray/outbounds.html)

Скасувати · Підтвердити · Видалити · Редагувати · Помилка · Скинути трафік · Ви впевнені, що хочете скинути трафік? · Вихід · Додати вихідний · NordVPN · Тест · для цього вихідного трафіку не існує даних: перемикачі Outbound Upload і Download Statistics на вкладці Basics вимкнено, тому ядро взагалі не підраховує вихідні байти. Це не вимірювання нуля. · Вниз · Вгору · Перший · Скидання

</details>

<a id="panel-template-119"></a>
<details>
<summary>settings/xray/reverse.html</summary>

[web/html/settings/xray/reverse.html](web/html/settings/xray/reverse.html)

Підтвердити · Видалити · Редагувати · Немає доданих зворотних проксі. · Додати реверс · Скидання

</details>

<a id="panel-template-120"></a>
<details>
<summary>settings/xray/routing.html</summary>

[web/html/settings/xray/routing.html](web/html/settings/xray/routing.html)

Видалити · Редагувати · Мережа · Порт · Тег балансира · Джерело IP · Порт джерела · Маршрут VLESS · Домен · Додати правило · Вниз · Перший · Останній · Вгору · Протокол

</details>

<a id="panel-template-121"></a>
<details>
<summary>settings.html</summary>

[web/html/settings.html](web/html/settings.html)

Скасувати · Скопійовано · Завантаження... · Параметри панелі · Приховати журнал кроків · Показати журнал кроків · Telegram Бот · Кожна внесена тут зміна повинна бути збережена. Перезапустіть панель, щоб застосувати зміни. · Загальні · Перезапустити панель · Ви впевнені, що бажаєте перезапустити панель? Якщо ви не можете отримати доступ до панелі після перезапуску, будь ласка, перегляньте інформацію журналу панелі на сервері. · Зберегти · Введіть код з додатку, щоб змінити облікові дані адміністратора. · Змінити облікові дані · Вимкнути двофакторну аутентифікацію · Введіть код з програми, щоб вимкнути двофакторну аутентифікацію. · Увімкнути двофакторну аутентифікацію · Автентифікація · Служба Systemd · Також перезапустити, від'єднавши всіх, хто користується: · ще +{n} імен · Перебіг · Видалити сертифікат {name} і всі збережені під ним версії? Це незворотно. · Видаляє його і всі збережені версії. Відхиляється, доки його щось віддає. · Прострочений · Отримати SSL · Спливає через {days} дн. · Спливає сьогодні · Спливає завтра · Дійсний ще {days} дн. · Let's Encrypt видає не більше 5 сертифікатів за 7 днів для того самого набору імен, і невдала спроба теж рахується. · Менший і швидший за RSA. Усі сучасні клієнти його підтримують, дуже старі можуть не підтримувати. · Більша крива, ніж P-256. Повільніша, і підтримує її менше клієнтів. · Працює з усім, зокрема зі старими клієнтами Windows, які користуються SSTP та IKEv2. Обирайте його, якщо немає підстав для іншого. · Та сама сумісність, що й у RSA 2048, але повільніші рукостискання і без практичного виграшу в безпеці на сьогодні. · Алгоритм ключа · Що відбувалося · Ім'я хоста або IP-адреса · Додати мітку · Змінити мітку · Будь-що, за чим ви його впізнаєте · Мітка · Поновити · Продовження узгоджується з Let's Encrypt і не підпадає під жодні ліміти, тому нічого не витрачає. · Продовжити зараз · Сертифікат буде замінено тим самим способом, яким його випустили вперше, тож обирати заново нічого. · Готово · Не вдалося · Отримання сертифіката · Поновлення сертифіката · Показати журнал · У журналі поки нічого немає · Підготовка клієнта сертифікатів · Перевірка ліміту сертифікатів на цей тиждень · Перевірка токена Cloudflare · Перевірка годинника сервера · Запит сертифіката в Let's Encrypt · Перевірка потрібних серверу компонентів · Огляд наявного сертифіката · Перевірка недавніх спроб · Запис сертифіката на диск · Перевірка, чи вільний порт 80 · Перевірка, чи {name} вказує на цей сервер · Перевірка вказаних імен · Панель · Підписки · Новий сертифікат уже використовується. · Припинити використовувати цей сертифікат для «{target}»? · Після наступного перезапуску цей слухач повернеться до звичайного HTTP, і браузери попереджатимуть про це. Зараз нічого не розривається. · Додати також {apex} · Сам {apex} НЕ покривається. Wildcard відповідає одній мітці, тож покриває app.{apex}, але не {apex}. · {apex} теж є в списку, тож покрито і саме ім'я, і його піддомени. · Менеджер SSL · Підписка · Деякі налаштування вразливі до атак. Рекомендується посилити протоколи безпеки, щоб запобігти можливим порушенням. · Стандартний порт панелі вразливий. Будь ласка, сконфігуруйте випадковий або конкретний порт. · Стандартний URI-шлях панелі небезпечний. Будь ласка, сконфігуруйте складний URI-шлях. · Панель не має безпечного з'єднання. Будь ласка, встановіть сертифікат TLS для захисту даних. · Стандартний URI-шлях JSON підписки небезпечний. Будь ласка, сконфігуруйте складний URI-шлях. · Стандартний URI-шлях підписки небезпечний. Будь ласка, сконфігуруйте складний URI-шлях. · Попередження системи безпеки · Звичайно · Довірені пристрої

</details>

<a id="panel-template-122"></a>
<details>
<summary>xray.html</summary>

[web/html/xray.html](web/html/xray.html)

Завантаження... · Конфігурації Xray · Оновити · Клієнт · Мережа · Порт · Трафік · (власний) · Під час роботи Xray сталася помилка · Оголошення Всі · Приватні IP-адреси · Маршрут VLESS · Налаштування ядра · для цього ядра ще не існує вхідного або файлу конфігурації. Спершу створіть вхідний. · відключено/вимкнено · Очікування, поки вузол отримає запит · Вузли та локації · Кожна внесена тут зміна повинна бути збережена. Перезапустіть панель, щоб застосувати зміни. · Балансери · Вихід · Правила маршрутизації · Додатково · Додати балансир · Селектори · Стратегія · Редагувати балансир · Перш ніж видалити це з’єднання, приберіть його зі шлюзу. · Тег · Базовий шаблон · Додати сервер · Шаблони DNS · Домени · Редагувати сервер · Очікувані IP · Додати підроблений DNS · Редагувати підроблений DNS · Підмережа IP-пулу · Розмір пулу · Додати вихідний · Додати реверс · Адреса · Домен · Редагувати вихідні · Редагувати реверс · Зворотний · Тест · Не вдалося протестувати вихідне з'єднання · Тест не пройдено · Результат тесту · Тест успішний · не враховано · Тип · Перезапустити Xray · Додати правило · Балансувальник · Пункт призначення · Редагувати правило · Вхідний · Інформація · Вихідний · Джерело · Зберегти · Протокол · Більше не показувати · Це з'єднання не є безпечним. Будь ласка, уникайте введення конфіденційної інформації, поки TLS не буде активовано для захисту даних. · Попередження системи безпеки · Щось пішло не так · Звичайно

</details>

</details>
