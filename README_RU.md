# VPN-UI v1.0.0 — первая стабильная версия

[English](README.md) | [فارسی](README_FA.md) | [العربية](README_AR.md) | [Español](README_ES.md) | [Bahasa Indonesia](README_ID.md) | [日本語](README_JA.md) | [Português (Brasil)](README_PT_BR.md) | [Русский](README_RU.md) | [Türkçe](README_TR.md) | [Українська](README_UK.md) | [Tiếng Việt](README_VI.md) | [简体中文](README_ZH.md) | [繁體中文](README_ZH_TW.md)

[**Справочник настроек панели**](#panel-options)

VPN-UI — это многопротокольная панель управления VPN. **v1.0.0 — первая стабильная версия этой ветки.** Источник, установщики и обновления взяты из [admin6501/vpn-ui](https://github.com/admin6501/vpn-ui), на основе [Sir-MmD/vpn-ui](https://github.com/Sir-MmD/vpn-ui) и [3X-UI](https://github.com/MHSanaei/3x-ui).

## Тринадцать языков

Панель, страница браузера подписки, встроенный бот Telegram и элементы управления общим пользовательским интерфейсом поддерживают английский, персидский, арабский, испанский, индонезийский, японский, бразильский португальский, русский, турецкий, украинский, вьетнамский, упрощенный китайский и традиционный китайский. Выберите веб-язык в средстве выбора языка; настройте язык бота в настройках Telegram. Бот использует настроенный язык, а не отдельную автоматическую настройку для каждого чата Telegram.

Веб-запросы сохраняют свой собственный язык, включая запросы на одновременную панель и подписку. Региональные варианты соответствуют поддерживаемым языковым стандартам. Диалоги, календари и нумерация страниц используют выбранный язык. Идентификаторы протоколов, ключи конфигурации, имена команд и выходные данные диагностики сохраняют свой исходный синтаксис. Установщики терминалов используют английский язык; Мастер миграции предлагает персидский и английский языки. См. [docs/TRANSLATIONS.md](#guide-docs-translations-md).

## Протоколы и ядра

| Время выполнения | Протоколы и реализации |
| --- | --- |
| В комплекте рентген | VLESS, VMess, Trojan, Shadowsocks, Hysteria2, AnyTLS, TUIC, NaiveProxy, WireGuard |
| Портативные VPN-серверы | OpenVPN (TCP/UDP), OpenConnect (ocserv), L2TP, PPTP, SSTP и IKEv2 |
| Туннели ядра | WireGuard (`wg-c`), AmneziaWG (`awg`) и GRE, с дополнительным IPsec или FOU, если поддерживается |
| Встроенные реле | Прокси-сервер MTProto и SSH-прокси с аутентификацией для каждой учетной записи |

IPsec можно выбрать при базовой установке, а также он является общей зависимостью L2TP/IKEv2. Необходимые зависимости сохраняются, пока они нужны другому установленному ядру. Ядро WireGuard и встроенный Xray WireGuard — это разные реализации. Встроенная функция SSH перенаправляет VPN-трафик; он не предоставляет корневую оболочку.

Полные двоичные файлы включают портативные серверные части, исправленное ядро ​​Xray, клиент ACME и шесть файлов геоданных: базу, геоIP/геосайт Ирана и России. Пакеты ОС, модули ядра, заголовки ядра и DKMS остаются требованиями хоста. На странице «Ядра» отображается ход установки, отсутствующие предварительные условия и фактический статус службы. Обычный GRE не зашифрован, если не включен IPsec; PPTP — устаревший протокол. См. [docs/ARCHITECTURE.md](#guide-docs-architecture-md).

## Пользователи, группы и подписки

Управляйте клиентами в разделе **Пользователи**, инфраструктурой в разделе **Входящие** и многоразовыми входящим назначениями в разделе **Группы**. Одна учетная запись может использовать несколько совместимых входящих подключений и местоположений с общей квотой и подпиской. Группа меняет назначения обновлений, не заменяя учетные данные учетной записи. Переключение индивидуального членства и переключение глобальной учетной записи остаются отдельными.

Ограничения трафика хранятся в байтах, несмотря на имя поля API `totalGB`. Аккаунт с нулевым лимитом трафика имеет неограниченный трафик; нулевой срок действия означает неограниченное время. Планы отложенного запуска начинают действовать при первом использовании. Общие итоговые данные учитывают уникальные учетные записи, а не одного пользователя на каждое членство. При совместном использовании идентификатора подписки между разными учетными записями их конфигурации публикуются вместе; он не объединяет их личности и не превращает их отдельные ограничения в одну общую квоту учетной записи.

Встроенное ядро ​​приписывает новое использование своему входящему источнику. Информация об учетной записи показывает измеренные доли и любой исторический нераспределенный остаток отдельно. Обновление сохраняет существующее использование; старые записи только для учетных записей не могут воссоздать историческое разделение. Конечные точки внешнего прокси-сервера последовательно используются при экспорте учетных записей/конфигураций. Профили OpenVPN и файлы узлов WireGuard можно загрузить из соответствующих представлений конфигурации.

### Продлить, сбросить трафик и заморозить

**Пользователи → трехточечное меню клиента → Продлить** очищает текущую загрузку/загрузку для всех участников, запускает полную продолжительность пакета с этого момента и активирует учетную запись. Поддерживаются только тарифные планы, только по времени, комбинированные и полностью безлимитные планы. Квота, пароль, UUID, идентификатор подписки, ключи устройства, адреса одноранговых узлов и входящий доступ остаются неизменными. Неизвестные устаревшие сроки действия запрашивают количество дней один раз и запоминают его.

**Сбросить трафик** очищает текущее использование без перезапуска срока действия или включения отключенной вручную учетной записи. **Заморозить** приостанавливает оставшиеся дни; размораживание восстанавливает остаток. Вместо этого при продлении используется полная записанная продолжительность пакета. Учет срока службы и накопительные счетчики узлов сохраняются. Репрезентативные ограничения и членство для инвалидов по-прежнему применяются. См. [docs/CLIENT-RENEWAL.md](#guide-docs-client-renewal-md) и [docs/PANEL-GUIDE.md](#guide-docs-panel-guide-md).

### Ограничения скорости и доступа

Переопределения загрузки/выгрузки принимают КБ/с, МБ/с или Мбит/с. Empty наследует настройку входящего сигнала; ноль означает неограниченность в этом направлении. Для хранения данных используется скорость 1024 байта КБ/с, а Мбит/с означает десятичные мегабиты. МБ/с пользовательского интерфейса использует 1024 байта: **3 MB/s = 24 Mib/s ≈ 25.17 Mbps**. Значения скорости округляются как минимум до 1 КБ/с, если они положительные.

Ограничения исходного IP учитывают видимые адреса, а не физические устройства за одним NAT. Ограничения сеансов и одноранговых узлов зависят от протокола. WireGuard/AmneziaWG выпускают отдельные конфигурации устройств. Поддерживаемые лимиты показаны в каждой форме; Ограничения сеанса узла/IP являются локальными для каждого узла.

## Администраторы и представители

Первоначальный администратор является владельцем защищенной панели. Роли администратора и специальные права определяют операции; групповые/входящие назначения определяют их область действия. База данных, чувствительная к владельцу, аутентификация и исполняемые операции сохраняют отдельную защиту. Явное предоставление настроек панели открывает полную страницу разрешенных настроек, включая Telegram, LDAP, сертификаты и настройки служб.

В новых репрезентативных учетных записях используется учет на основе потребления и роли с ограниченной областью действия. Существующие предоплаченные счета сохраняют свои собственные правила выставления счетов. Гранты на обновление, удаление и сброс использования предоставляются отдельно. Для продления вручную требуется разрешение на обновление и сброс с более узкой областью действия. Передача права собственности сохраняет учетные данные клиента и доступна только соответствующим владельцам. На представителя, чей лимит исчерпан, по-прежнему распространяется настроенная политика отключения.

Каждая учетная запись, вошедшая в систему, может управлять собственным аутентификатором в разделе **Безопасность учетной записи**. Для регистрации требуется текущий пароль и действительный одноразовый код. Менеджеры могут потребовать двухфакторную регистрацию представителей; ожидающая регистрации разрешает только безопасность учетной записи и выход из системы. Секреты и ссылки на подписку следует рассматривать как учетные данные.

## Многолокационные узлы

Одна центральная панель управляет выделенными агентами определения местоположения через проверенный исходящий протокол HTTPS. Узел соединен с одной панелью. Установите агент на отдельный сервер местоположения, затем выберите необходимые ядра в диалоговом окне «Ядра» узла; первоначальная установка агента не активирует ядро ​​VPN. Делегируйте управление узлами с помощью **Управление узлами и местоположениями**. Представители не могут получить этот грант на инфраструктуру.

Опрос агента и страница видимых узлов обновляются каждую секунду. Диагностика хоста обновляется отдельно, обычно каждые пять секунд. Неизмененные снимки позволяют избежать перезаписи клиентских таблиц; измененная конфигурация согласовывает затронутые ядра. Установка/удаление ядра, элементы управления во время выполнения и изменения конфигурации демонстрируют постоянный прогресс и подтверждения.

Учетные записи сохраняют одну централизованную квоту и подписку для разных местоположений. Принятые совокупные отчеты не оплачиваются дважды. Изменения распространяются асинхронно; Трафик в полете и одновременные местоположения могут на короткое время превысить квоту. Данные онлайн-узла устаревают через 35 секунд. Потеря аренды управления на 90 секунд останавливает плоскость данных VPN, сохраняя при этом счетчики; новый действительный снимок восстанавливает сервис. См. [docs/NODES.md](#guide-docs-nodes-md) и [docs/NODES.fa.md](#guide-docs-nodes-md).

## Системные требования

Требуется Linux amd64 (x86-64) или Arm64 (aarch64), root-доступ, Bash и работающая система systemd. Ubuntu 24.04 и Debian 12/13 являются рекомендуемыми целями для развертывания. По-прежнему необходимы сетевые привилегии хоста и модули, специфичные для протокола. Успешная установка панели не сертифицирует каждый протокол в каждом дистрибутиве, ядре или VPS. См. [table.md](#guide-table-md).

Стандартный каталог установки — `/opt/vpn-ui`. Установленный исполняемый файл сохраняет имя совместимости `/opt/vpn-ui/vpn-ui-amd64` на обеих архитектурах. Имена связанных основных файлов соответствуют их фактической архитектуре. Узел использует `/opt/vpn-ui-node` и собственный сервис systemd.

## Установите или обновите онлайн

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/deploy.sh -o deploy.sh
sudo bash deploy.sh
```

Эта же команда обновляет существующую стандартную установку, сохраняя при этом ее базу данных и настройки входа. Сначала сделайте резервную копию. Новые установки печатают случайные учетные данные, порт и веб-путь. Откройте точный URL-адрес с напечатанной схемой HTTP/HTTPS и замените адрес прослушивания, например `0.0.0.0`, на доступный адрес сервера. Новые установки используют HTTP, пока не настроен TLS.

Для существующего парного узла скачайте и запустите его установщик; выберите установку/обновление в меню. Существующие пары и счетчики сохраняются:

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/install-node.sh -o install-node.sh
sudo bash install-node.sh
```

Новый узел должен использовать команду сопряжения, сгенерированную на центральной панели. В меню узла также отображаются статус, запуск, остановка, перезапуск, последние журналы и подтвержденное удаление. `--install` сохраняет прямой путь обновления вне меню. См. [management-cli-plan.md](#guide-management-cli-plan-md).

## Автономная установка и обновление

Загрузите двоичный файл, соответствующий архитектуре, `install-offline.sh` и `SHA256SUMS` из [стабильной версии](https://github.com/admin6501/vpn-ui/releases/tag/v1.0.0). Перенесите их вместе и проверьте наличие доступных файлов перед установкой:

```bash
sha256sum --ignore-missing -c SHA256SUMS
sudo bash install-offline.sh ./vpn-ui-amd64
# ARM64: sudo bash install-offline.sh ./vpn-ui-arm64
```

Необязательный предварительный вопрос apt по умолчанию имеет значение **Нет**, включая EOF. «Нет» сохраняет установку панели локальной; Да, требуются доступные репозитории apt. сообщается об ошибках apt, и локальная установка продолжается. Предварительно установите или перенесите необходимые пакеты ОС и модули ядра отдельно. Обновления сохраняют базу данных, учетные данные и настройки TLS, а также сохраняют частные резервные копии отката.

Установщик записывает `VPNUI_OFFLINE=1`, отключая автоматическую загрузку пакетов, поиск общедоступных IP-адресов и обновление геоданных. VPN-трафик по-прежнему работает; обновления вручную, выпуск/продление WARP и ACME по-прежнему требуют Интернета. Для автономной установки узла используйте соответствующий двоичный файл узла и `install-node.sh` с параметрами сопряжения. См. [docs/OFFLINE-INSTALL.md](#guide-docs-offline-install-md).

## Миграция резервной копии PasarGuard

Сначала установите совместимую целевую панель. Его учетные записи VPN и входящие подключения должны быть пусты; существующие настройки веб-панели/TLS сохраняются. Запустить:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/migration/install.sh)
```

Выберите персидский или английский язык и укажите абсолютный путь к резервному ZIP-файлу. Пакет миграции содержит сценарии и конфигурацию, а не еще один двоичный файл панели. Требуется Python 3 и распаковка. Для автономного преобразования перенесите и извлеките `vpn-ui-auto-migration.zip`, затем запустите его `migrate.sh` напрямую, используя резервный путь.

Импортируются поддерживаемые идентификаторы учетных записей, права собственности администратора, группы/назначения, хосты, хэши паролей и метаданные совместимости подписок. Используйте предыдущий пароль администратора; хеши не могут раскрыть пароль в виде открытого текста. Узлы PasarGuard не импортируются. Измененный домен/IP-адрес требует обновления базового адреса подписки и проверки экспортированных конечных точек. Просмотрите преобразованную конфигурацию и протестируйте протоколы, которые вы действительно используете. См. [миграция/INSTALL-MIGRATION.fa.md](#guide-migration-install-migration-fa-md).

## Эксплуатация, резервное копирование и восстановление

```bash
sudo vpn-ui
systemctl status vpn-ui --no-pager
journalctl -u vpn-ui -n 100 --no-pager
```

Используйте распечатанные личные данные для входа или меню управления, чтобы восстановить доступ. Остановите службу перед копированием файлов SQLite и сохраните дополнительные файлы WAL/SHM или сделайте согласованную резервную копию SQLite. Надежно сохраняйте материалы TLS, переопределения служб и базы данных узлов. Сброс или продление трафика не является восстановлением базы данных. Удаление удаляет данные; проверьте его подтверждение, прежде чем продолжить. См. [accounts-upgrade-guide.md](#guide-accounts-upgrade-guide-md) и [SECURITY.md](#guide-security-md).

## Освободить активы

| Файл | Цель |
| --- | --- |
| `vpn-ui-amd64` | Полноценная центральная панель для Linux x86-64 |
| `vpn-ui-arm64` | Полная центральная панель для Linux aarch64 |
| `vpn-ui-node-amd64` | Выделенный агент местоположения для Linux x86-64 |
| `vpn-ui-node-arm64` | Выделенный агент местоположения для Linux aarch64 |
| `install-offline.sh` | Установщик/обновление локальной панели с поддержкой отката |
| `install-node.sh` | Меню установки, обновления и управления узлами |
| `vpn-ui-auto-migration.zip` | Скрипты преобразования и настройка PasarGuard |
| `SHA256SUMS` | Контрольные суммы SHA-256 для семи загружаемых артефактов, указанных выше. |

## Сборка, тестирование и документация

```bash
git clone --recurse-submodules https://github.com/admin6501/vpn-ui.git
cd vpn-ui
./build.sh --help
./build.sh
```

Используйте набор инструментов Go из `go.mod` и закрепленные подмодули/исправления безопасности. В полной версии должны быть собраны ядра, серверные части и все геоданные; пропущенные пакеты создают двоичные файлы разработки. Для сборки требуются онлайн-зависимости, набор инструментов C и внутренние инструменты сборки, включая Docker, где это необходимо. ACME нужен Интернет даже при наличии клиента.

Рабочий процесс выпуска проверяет как собственную архитектуру, целенаправленный учет и поведение разрешений, реальные пути к данным Xray/узла, автономную установку/обновление, так и поведение браузера на поддерживаемых языках. Отдельный протокол/матрица распределения Incus требует подготовленного привилегированного хоста виртуальной машины и Интернета; его наличие не является свидетельством того, что каждая запись матрицы была повторена. См. [test_unit/README.md](#guide-test-unit-readme-md), [docs/INDEX.md](#documentation), [api-reference.md](api-reference.md) и [.github/workflows/release.yml](.github/workflows/release.yml).

## Лицензия

[GPL-3.0](LICENSE). Исходный проект и уведомления третьих лиц остаются нетронутыми. README поставщиков/подмодулей описывают их собственные компоненты; используйте направляющие этой вилки для установки и эксплуатации панели.


## Telegram-бот для продаж

Для Ubuntu и Debian доступен необязательный Telegram-бот для продажи и управления услугами VPN-UI с кошельком. Новая установка создаёт локальную базу и не переносит данные Cloudflare. [Инструкция](#guide-telegram-bot-readme-sales-bot-md).

Отдельный бот продаж использует персидский язык и поддерживает несколько панелей, категории, продление с сохранением остатка и перенос. [API](api-reference.md#representative-and-bot-integration), [перенос](#guide-docs-bot-location-migration-fa-md).

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/scripts/install-telegram-bot.sh -o install-telegram-bot.sh && sudo bash install-telegram-bot.sh
```

<!-- embedded-guides -->
<a id="documentation"></a>
## Документация и руководства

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
<summary>Справочник настроек панели</summary>


<a id="panel-template-1"></a>
<details>
<summary>activity.html</summary>

[web/html/activity.html](web/html/activity.html)

Все · Отмена · Закрыть · Создать · Удалить · Отключено · Изменить · Нет добавленных балансировщиков. · Включено · Войти · Выход · Название приложения · Автоматически удалять старые записи активности · Трафик заблокирован · Доступен для выбора · Последнее направленное подключение · Подключения ещё не направлялись · Ручной выбор · Предпочтительный маршрут · Недавно использован · Последний выбор недоступен · Текущее состояние балансировщика недоступно · Кто изменил · Владелец клиента · Подтвердить оплату · Клиент оплатил последнее изменение? · Дата и время · Удалить записи активности, соответствующие фильтру? · Удалить журнал за этот месяц · Удалить по дату (UTC) · Ссылка для скачивания · Событие · Изменённые поля · Активно · Нет доступных исходящих подключений · Обновить · Скрыть из моей истории · Фильтр по аккаунту · Последние 60 записей и все записи за последние 24 часа защищены. · Показывать уведомления о низком остатке · Показывать уведомления о скором истечении срока · Месяц (UTC) · Мой аккаунт · Далее · This entry is not hidden · Нет оплат, ожидающих подтверждения · Операционная система · Лимит или срок увеличен · Новые клиенты, продления и увеличения лимита или срока остаются в списке до подтверждения оплаты. · Напоминать об оплатах моих клиентов · Платформа · Назад · Записывать изменения клиентов · Остаток трафика · Показывать уведомления об автопродлении · Автопродления · Restore to history · Срок хранения в днях · Разрешить этой учётной записи просматривать свою историю входов и выходов · Корзина · При восстановлении клиента укажите новый лимит трафика и срок действия. · Мои клиенты · Удалить навсегда · Удалить эту запись навсегда? · Очистить корзину · Навсегда удалить все записи в этом разделе? · Администраторы и реселлеры · Восстановить · Владелец неизвестен · электронная почта · Срок действия · Срок действия (дней) · Продлить · Клиенты · Общий расход · Резервный вариант · Наименьшая нагрузка · Наименьший пинг · Случайный · Круговая система · Дней на 1 ГБ · Исходящие подключения · Переключение при сбое · Переключение шлюза · Аварийные подключения · Основное исходящее подключение · Резервные подключения по порядку · Сохранить · Успешно · Безлимит · Имя пользователя

</details>

<a id="panel-template-2"></a>
<details>
<summary>admins.html</summary>

[web/html/admins.html](web/html/admins.html)

Все · Отмена · Подтвердить · Создать · Удалить · Отключено · Изменить · Включено · Загрузка... · Администраторы · Нет данных. · Пусто · Переместить эту учётную запись и её клиентов в корзину? Настройки, лимиты и сроки действия сохранятся. · Добавить администратора · Индивидуальные разрешения · Удалить администратора · Удалить этого администратора? Это действие нельзя отменить. · Изменить администратора · Псевдоним · Владелец панели · Права доступа · Переназначить подключения · Перенести все подключения этого администратора другому администратору. · Перед удалением назначьте администраторам другую роль. · Удалить эту роль администратора? · Название роли · Роли администраторов · Суперадминистратор · Все разрешения включены. Защищённые операции доступны только владельцу. · Двухфакторная аутентификация · Имя пользователя · Группы · Статус

</details>

<a id="panel-template-3"></a>
<details>
<summary>client_activity.html</summary>

[web/html/client_activity.html](web/html/client_activity.html)

Отмена · Закрыть · Удалить · Отключено · Включено · Нет данных. · Офлайн · Онлайн · Активность клиентов · Активность локальных подключений за последние 30 дней. Включите запись в настройках клиента. · Город · Подключения · Первое наблюдение · Последнее наблюдение · Местоположение по IP приблизительное. · Онлайн-поиск по IP · При включении публичные IP без данных о местоположении или операторе отправляются в IPWhois по HTTPS при просмотре сведений о клиенте. · Область или регион · IP-адреса и домены · Обновить · Оператор сети · Далее · Нет активности клиентов для отображения · Период наблюдения · Наблюдаемые домены · Наблюдаемые IP-адреса · Назад · Удалить все журналы активности · Удалить навсегда все доступные журналы активности клиентов, включая записи вне текущего поиска? · Удалить журналы этого клиента · Удалить навсегда выбранные журналы активности этого клиента? · С (UTC) · По (UTC) · Оставьте обе даты пустыми, чтобы удалить выбранные журналы за все дни. Диапазон включает обе даты и применяется ко времени начала подключения. · Записывать активность подключений · Длительность · Время отключения · История подключений · Время подключения · Общий расход · Время отключения неизвестно · Автообновление · Интервал · Подробнее · Загрузка · Отправка · Минуты · Секунды · Поиск · Что-то пошло не так

</details>

<a id="panel-template-4"></a>
<details>
<summary>clients.html</summary>

[web/html/clients.html](web/html/clients.html)

Отмена · Комментарий · Скопировано · Копировать · Удалить · Исчерпано · Отключено · Изменить · Включено · Был(а) в сети · Загрузка... · Клиенты · Офлайн · Онлайн · Клиенты с истёкшим сроком или лимитом · Владелец неизвестен · Добавить несколько · Сменить владельца · По умолчанию · Начало использования · Заморозить · Заморожено · Владелец / реселлер · Учетная запись перемещается в список новых владельцев. Плата за предыдущее использование по-прежнему взимается с предыдущего реселлера. · Сменить владельца учетной записи. · Разморозить · Информация об учетной записи · Добавить клиента · Автопродление · Осталось продлений · дней после первого использования · Этот клиент будет удален из всех подключений, которые его обслуживают: · Удалить клиента · Плотнее строки · электронная почта · Срок действия · Подключения · Скорость скачивания и отправки (~10 секунд) · Нет подключений · Аккаунт сохраняет учётные данные, квоту и историю трафика, но его никто не обслуживает: подключиться он сможет только после выбора входящего. · пароль · Количество протоколов · Общий трафик · Продлить · Действуют права и баланс представителя. При расчёте дней за ГБ продление оплачивает полный пакет. · Срок пакета (дни) · Обнулить загрузку и отдачу, начать срок пакета заново и включить клиента. Лимит, подключения, доступ и общая история сохраняются. · Исходный срок не записан. Укажите число дней один раз для последующих продлений. · Просторнее строки · Поиск по email, комментарию или подключению · выбрано · Ссылка · ссылка · общий · Это значение включает расход, для которого не записано входящее подключение. Эта общая часть уже включена в общий расход аккаунта. · Сортировка · Оставшиеся дни (сначала меньше) · Имя · Сначала новые клиенты · Сначала старые клиенты · Остаток трафика, % (сначала меньше) · дней · Истёк · Никогда · имя пользователя VPN · логин · Автообновление · Интервал · Массовые операции · Очистить · Удалить отключенных клиентов · Удаление отключенных клиентов · Все клиенты панели · Только мои клиенты · Удалить клиентов с истёкшим сроком действия в выбранной области? · Включить · Экспорт PDF · Экспорт TXT · Информация · Сброс трафика всех клиентов · Сброс трафика · Вы уверены, что хотите сбросить трафик? · Подписка · Пароль · Сбросить · Безлимит

</details>

<a id="panel-template-5"></a>
<details>
<summary>common/client_audit.html</summary>

[web/html/common/client_audit.html](web/html/common/client_audit.html)

Комментарий · Отключено · Включить · Включено · Подключения · Владелец клиента · Учётные данные · Группы · Начальный срок действия · Начальный лимит · Ограничения · Остаток трафика · Период продления · Автопродления · Текущий расход сброшен до нуля · Начало использования · Заморожено · электронная почта · Общий трафик · Сбросить · Статус · Загружено · Срок действия · Бессрочно · Общий лимит · Отправлено · Безлимит · Использование

</details>

<a id="panel-template-6"></a>
<details>
<summary>common/device_lock.html</summary>

[web/html/common/device_lock.html](web/html/common/device_lock.html)

Выход · Текущий пароль · Забыли PIN? · Панель заблокирована · Сбросить PIN устройства · Разблокировать · Код 2FA

</details>

<a id="panel-template-7"></a>
<details>
<summary>common/page.html</summary>

[web/html/common/page.html](web/html/common/page.html)

Закрыть · Скачать приложения для подписки · Состояние балансировщиков · Журнал изменений клиентов · Активность клиентов · Клиенты с истёкшим сроком или лимитом · Журнал входов и выходов · Клиенты с остатком менее 1 ГБ · Клиенты, срок которых истекает в течение суток · Оплаты к подтверждению · Автопродления · Активность · Корзина · Заблокировать панель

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

Администраторы · Клиенты · Свернуть боковую панель · Настройки ядра · Дашборд · Развернуть боковую панель · Подключения · Выход · Основная навигация · Реселлеры · Настройки · Настройки Xray · Безопасность аккаунта · Группы · Узлы и локации · Telegram-Бот

</details>

<a id="panel-template-10"></a>
<details>
<summary>component/aSubBlock.html</summary>

[web/html/component/aSubBlock.html](web/html/component/aSubBlock.html)

Подписка

</details>

<a id="panel-template-11"></a>
<details>
<summary>component/aTableSortable.html</summary>

[web/html/component/aTableSortable.html](web/html/component/aTableSortable.html)

Подтвердить · Нет данных. · Сбросить

</details>

<a id="panel-template-12"></a>
<details>
<summary>component/aThemeSwitch.html</summary>

[web/html/component/aThemeSwitch.html](web/html/component/aThemeSwitch.html)

Темная · Тема · Очень темная

</details>

<a id="panel-template-13"></a>
<details>
<summary>component/bulkOpsModal.html</summary>

[web/html/component/bulkOpsModal.html](web/html/component/bulkOpsModal.html)

Закрыть · Выбрать все · Добавить в группы · Целевая группа · Изменения группы применяются ко всем её пользователям. Перед использованием добавьте новые входящие подключения в группу. · Переместить участников группы · Все пользователи исходной группы перейдут в целевую группу и сохранят членство в остальных группах. · Убрать из групп · Исходная группа · Группы · Сумма · Применить · Массовые операции · выбранные учетные записи · дней · расчетное время прибытия · учетная запись может одновременно находиться только на одном входящем l2tp, pptp или ikev2. Каждый из них аутентифицируется через общий демон, который не называет входящий трафик, поэтому второй никогда не будет использоваться молча. · Добавить дни · Добавить трафик · Удалить · отключить · Включить · Заморозить · вычесть дни. · вычесть трафик · Разморозить · Операция · Пропустить отключенные учетные записи. · Пропускать учетные записи, запускаемые после первого использования. · Пропустить неограниченное количество учетных записей.

</details>

<a id="panel-template-14"></a>
<details>
<summary>component/clientActionIcons.html</summary>

[web/html/component/clientActionIcons.html](web/html/component/clientActionIcons.html)

Отмена · Удалить · Информация · Убрать из этого подключения · Аккаунт продолжит работать во всех остальных подключениях, которые его обслуживают. · Экспорт PDF · Экспорт TXT · Конфигурация AmneziaWG · GRE Настройка · Конфигурация SSH · Конфигурация WireGuard · QR-код

</details>

<a id="panel-template-15"></a>
<details>
<summary>component/clientActions.html</summary>

[web/html/component/clientActions.html](web/html/component/clientActions.html)

Отмена · Подтвердить · Удалить · Офлайн · Онлайн · Заморозить · Разморозить · В сети, на одном из Xray-входов этой учётной записи. Xray не сообщает, на каком именно. · Затронуто · Удалить навсегда %INBOUNDS% входящие аккаунты и аккаунты %CLIENTS%? При удалении входящего пользователя удаляются все его учетные записи. Это невозможно отменить. · Bulk update applied / skipped · выберите хотя бы один входящий. · Массовые операции · пропущено. · Вы уверены, что хотите удалить всех отключенных клиентов? · Удаление отключенных клиентов · Удалить клиента · Вы уверены, что хотите удалить клиента? · Аккаунты не выбраны. · Обслужено на %COUNT% входящих звонков · учетная запись может одновременно находиться только на одном входящем l2tp, pptp или ikev2. Каждый из них аутентифицируется через общий демон, который не называет входящий трафик, поэтому второй никогда не будет использоваться молча. · Вы уверены, что хотите сбросить трафик всех клиентов? · Сброс трафика всех клиентов · Вы уверены, что хотите сбросить трафик для этих клиентов? · Сброс трафика клиентов · Сброс трафика · Вы уверены, что хотите сбросить трафик? · Экспорт не удался · Доступно · Аккаунты, которые будут обработаны · Недостаточно трафика для всей операции. Не хватает · QR-код · Сбросить

</details>

<a id="panel-template-16"></a>
<details>
<summary>component/trusted_devices.html</summary>

[web/html/component/trusted_devices.html](web/html/component/trusted_devices.html)

Конфигурация сохранена · Текущий пароль · Сохранить · Администратор · Разрешить отключение автоблокировки · Применить срок к существующим устройствам · Автоблокировка при бездействии · Сменить PIN устройства · Подтвердите PIN · Это устройство · Осталось дней · Включить доверенные устройства · Доверять этому устройству · Устройство стало доверенным, PIN установлен. · Срок истёк · Доверие истекает · Первый вход · Последняя активность · Максимальное время простоя (с) · Минимальное время простоя (с) · Минуты · Отключить автоблокировку · Текущий PIN · Владелец панели · Реселлер · Сбросить PIN устройства · Отозвать доверие к устройству · Отозвать доверие ко всем устройствам аккаунта · Доверие отозвано · Поиск по имени или ID аккаунта · Секунды · Доверенные устройства · Срок доверия (дни) · Доверенное · Доверие выдано · Код 2FA

</details>

<a id="panel-template-17"></a>
<details>
<summary>core.html</summary>

[web/html/core.html](web/html/core.html)

Отмена · Закрыть · Подтвердить · Скачать · Загрузка... · Настройки ядра · отсутствует · Добавить ядро · Уже установлено на этом хосте. · Эти ядра еще не установлены на этом хосте: · доступно больше ядер. · Серверная часть · Встроено в VPN-UI · Проверить все · Этот файл генерируется. Неверная правка остановит ядро, и все его клиенты потеряют связь. · Файл · Ядро не поднялось с этой конфигурацией. · Панель формирует этот файл из настроек входящих подключений. Сохранение правки замораживает файл: входящие подключения и клиенты, добавленные позже, в него не попадут, а в ядрах, которые читают из него список клиентов, они не смогут подключиться, пока вы не вернёте файл к значению по умолчанию. Панель проверяет что может и возвращает прежний текст, если ядро не запускается, но конфигурацию, которая запустилась и работает неправильно, она распознать не в состоянии. · У этого ядра нет файла конфигурации. Его состояние задаётся через netlink ядра Linux или живёт внутри самой панели. · У этого ядра пока нет входящего подключения. Сначала добавьте входящее подключение, а затем вернитесь, чтобы отредактировать конфигурацию. · Переопределено · Вернуть по умолчанию · Сохранить и применить · Сохранить это переопределение, перезаписать файл и перезапустить ядро сейчас? · Расширенный редактор конфигурации · консоль настройки · запутанный WireGuard, созданный с использованием DKMS. · Туннели маршрутизатора с дополнительным IPsec · IKEv2/IPsec для собственных клиентов · L2TP/IPsec коммутируемый доступ для собственных клиентов. · прокси Telegram MTProto · AnyConnect-совместимый TLS VPN · OpenVPN вместо TCP/UDP с профилями .ovpn · устаревший PPTP для старых клиентов. · встроенная служба аутентификации. · шлюз SSH, встроенный в панель. · SSTP вместо HTTPS · Ядро WireGuard · механизм маршрутизации трафика Xray. · отключено · изменить конфигурацию · включено · Все еще используется входящим(и) %d. Сначала удалите их. · Скрыть журнал шагов · Подключения · Инициализация установки · Установлен · IP-переадресация · iproute2 · Модули ядра. · Ядро ОС · Журнал · nftables · Журналы пока недоступны. · Установите на этот хост больше ядер. Все, что уже установлено, продолжает работать без изменений. · Добавить ядра · Здесь нечего показывать. · Установить выбрано · выберите ядра VPN, которые должен работать на этом сервере. Устанавливается только то, что вы выберете, и вы сможете добавить или удалить ядра позже в любое время. Xray, RADIUS и SSH встроены в панель и всегда доступны. · выберите ядра для установки. · Удалить выбранное · Удалить ядра с этого хоста. Требования, общие для ядра, которое вы сохраняете (например, IPsec является общим для L2TP и IKEv2), остаются в силе. Ядро с входящими данными невозможно удалить, пока они не будут удалены. · удалить ядра · присутствует · Загрузите необходимые модули ядра и включите пересылку IP. Безопасно для многократного запуска. · Повторный запуск установки · Перезагрузить сервер сейчас? Каждое соединение прерывается примерно на минуту, пока оно перезапускается. · Подробнее · Xray, OpenVPN, OpenConnect, SSTP и RADIUS не затронуты и продолжают работать. L2TP и PPTP остаются в автономном режиме до перезагрузки. · Позже · Загрузка после перезагрузки. · Перезагрузитесь сейчас. · Установленный пакет. · Для завершения настройки требуется перезагрузка. · это ядро не включает модули PPP/L2TP, необходимые L2TP и PPTP. Программа установки установила ядро, которое это делает, и установило его в качестве загрузочного по умолчанию. Linux загружает только новые модули после новой загрузки, поэтому для завершения требуется одна перезагрузка. · Сервер перезагружается. · Панель будет недоступна около минуты, затем автоматически вернется обратно. Эта страница восстановится сама по себе. · Обновить · Перезапустить · Запустите установку · Настройка завершена. · Установка завершена с ошибками; просмотрите неудачные шаги · Прежде чем ядра VPN смогут работать, хосту необходимо единоразово настроить. Его безопасно запускать в любом дистрибутиве Linux, и его можно повторить в любое время. · серверная часть VPN еще не настроена · Настройка серверной части VPN… · разделяет требования к хосту с · Показать журнал шагов · Ошибка · Ожидание (нет входящих подключений) · Не установлен · Запущен · остановлено · Извлечение связанных демонов. · Включить переадресацию IP. · Настройка IPsec (харон) · Загрузка модулей ядра. · Остановить · Статус и контроль каждого внутреннего ядра. · Система/обеспечение · Настройки ядер · снять все флажки · удалить консоль · удалить ядро · ядра удалены. · входящие потоки обслуживаются удаляемыми ядрами. Выбирайте, что с ними делать: · Удалить также входящие · Входящие соединения и их клиенты удаляются вместе с ядром. · Держите границы · Они остаются в списке, но перестают работать, пока ядро не будет установлено снова. · Эти ядра все еще имеют входящие соединения. · Сохранено, потому что оно необходимо существующему ядру. · Удаление ядер... · Выбор версии · заблокировано · Живой лог · Эта панель содержит закрепленное исправленное ядро Xray, включенное в двоичный файл. Изменение или обновление базовой версии не допускается. · Перезапустить все ядра

</details>

<a id="panel-template-18"></a>
<details>
<summary>form/client.html</summary>

[web/html/form/client.html](web/html/form/client.html)

Комментарий · Хост · Начало использования · Длительность · Автопродление · Автопродление после истечения срока действия. (0 = отключить)(единица: день) · Секрет · Внешний прокси · Лимит по количеству IP · Ограничение числа одновременных подключений с разных IP (0 – отключить) · Лог IP-адресов · Лог IP-адресов (перед включением лога IP-адресов, вы должны очистить лог) · Очистить лог · электронная почта · Пожалуйста, укажите уникальный Email · Включить · Дата окончания · Оставьте пустым, чтобы было бесконечным · = Без ограничений (значение: ГБ) · Порт · Сброс трафика · Вы можете найти свою ссылку подписки в разделе 'Подробнее' · Пожалуйста, укажите Chat ID Telegram. (используйте команду '/id' в боте) или (@userinfobot) · Общий расход · Пароль авторизации · пусто = динамический адрес · Нажмите, чтобы получить IP-адреса · Используйте адрес ретранслятора или CDN в экспортируемых ссылках этого аккаунта. Это изменяет ссылки, а не прослушиватель сервера. Оставьте отключенным, чтобы использовать адрес сервера. · метка (необязательно), например. филиал · MTProto Прокси · Изменение имени пользователя приводит к изменению учетных данных аутентификации. · ID чата Telegram · Обновите конфигурацию на каждом устройстве после изменения этого имени пользователя. · Публичный IPv4-адрес клиентского маршрутизатора. Оставьте пустым для динамического адреса в общем туннеле. · Необязательное имя пользователя для аутентификации NaiveProxy. Оставьте поле пустым, чтобы использовать адрес электронной почты учетной записи. Имя пользователя должно быть уникальным в пределах этого входящего сообщения. · Дней на 1 ГБ · Самый маленький аккаунт, который может создать этот реселлер. · Выберите дату · Истёк · Подписки · Пароль · Примечание · Сбросить · Безопасность · Использование · Имя пользователя

</details>

<a id="panel-template-19"></a>
<details>
<summary>form/inbound.html</summary>

[web/html/form/inbound.html](web/html/form/inbound.html)

Включить · Мониторинг IP · Принять · Ограничения доступа · Аккаунты · объявите клиентам другой хост или порт, отличный от того, который прослушивается. · Отключено · Внешний прокси · Сколько устройств или адресов может содержать здесь одна учетная запись, и что происходит в шапке. · Как перемещаются байты, а также параметры сокета и конечная маска, которые связаны с этим. · Личность · порт IKE (UDP), стандартный 500. Пользовательские клиенты могут использовать другой порт; каждый входящий может использовать свой собственный. · Лимит по количеству IP · Стратегия ограничения IP-адресов · Слушает · Максимальное количество одновременных IP-адресов клиентов для каждой учетной записи на этом входящем трафике. 0 = нет ограничений. Собственный IP-лимит клиента переопределяет это значение по умолчанию. Устройства за одним NAT используют один IP-адрес и считаются за один, поэтому это ограничивает адреса, а не устройства. · Большинство клиентов используют порт 1701. · Большинство клиентов используют порт 1723. · Перемещено. · Порт NAT-T · порт NAT-Traversal (UDP), стандарт 4500. Используется при обнаружении NAT между клиентом и сервером. · Сеть · Новое входящие · Еще не создано. Это то, что вы печатаете. · Порт · Протокол · Параметры, специфичные для · квота и выставление счетов · Отклонить · Безопасность · отдельные порты · Настройки · Обнюхивание · SSTP туннелирует PPP через TLS; клиент подключается через TLS к этому порту TCP. Большинство клиентов используют порт 443 (порт HTTPS). · хранится во входящей строке и одинаково для всех протоколов. · TCP и UDP — это разные транспорты, поэтому оба могут привязывать один и тот же номер порта. Выкл. (по умолчанию): они используют один порт. Включено: предоставить TCP собственный порт. · адреса и преобразователи, которые этот входящий трафик передает своим клиентам. · сертификат и секреты, с помощью которых аутентифицируется этот протокол. · TLS, REALITY и сертификат, который представляет это входящее сообщение. · Транспорт · порт UDP, который прослушивает этот интерфейс AmneziaWG. 51821 — это соглашение, но каждый входящий трафик awg имеет свой собственный интерфейс и нуждается в СОБСТВЕННОМ порте, поэтому дополнительные входящие соединения должны отличаться. · порт UDP, который прослушивает этот интерфейс WireGuard. 51820 — это соглашение, но каждый входящий трафик wg-c имеет свой собственный интерфейс и нуждается в СОБСТВЕННОМ порте, поэтому дополнительные входящие соединения должны отличаться. · Что ядро считывает из соединения для его маршрутизации. · Как называется этот входящий трафик и где он прослушивается. · Если учетная запись уже достигла предела IP-адреса и подключается новый IP-адрес клиента: отклоните новый или примите его и отключите самый старый IP-адрес этой учетной записи (все ее соединения). Применяется к каждой учетной записи на этом входящем трафике. · Дата окончания · Последний сброс · Оставьте пустым, чтобы было бесконечным · = Без ограничений (значение: ГБ) · Оставьте пустым для прослушивания всех IP-адресов · Ежедневно · Ежечасно · Ежемесячно · Никогда · Еженедельно · Автоматический сброс счетчика трафика через указанные интервалы · Сброс трафика · Применять после · Ограничить каждую учётную запись этого входящего подключения фиксированной скоростью. Ограничение действует на каждую учётную запись отдельно: каждый клиент получает свою скорость, а не общий лимит. · Загрузка · Скорость загрузки на учётную запись, в KB/s. 0 = без ограничений. · = Ограничивать с самого начала. (единица: GB) · Задать скорость загрузки и отдачи раздельно. Если выключено, одна скорость ограничивает каждое направление по отдельности (это не суммарное значение). · Раздельно по направлениям · Ограничение скорости · Отдача · Скорость отдачи на учётную запись, в KB/s. 0 = без ограничений. · Скорость · Скорость на учётную запись, в KB/s. Ограничивает загрузку и отдачу раздельно, каждую на этой скорости. 0 = без ограничений. · Общий расход · Считать трафик по повышенной ставке после того, как клиент превысит порог. Трафик до порога считается обычным образом. · = Применять ко всему трафику. (единица: GB) · Множитель трафика · Множитель · Во сколько раз трафик сверх порога списывается из квоты клиента. Например, 2 засчитывает 10 MB использования как 20 MB. · TCP Порт · UDP-порт · Этот сервер · Сервер/расположение · Выберите дату · Примечание

</details>

<a id="panel-template-20"></a>
<details>
<summary>form/inbound_legacy.html</summary>

[web/html/form/inbound_legacy.html](web/html/form/inbound_legacy.html)

Включить · Мониторинг IP · Принять · Отключено · порт IKE (UDP), стандартный 500. Пользовательские клиенты могут использовать другой порт; каждый входящий может использовать свой собственный. · Лимит по количеству IP · Стратегия ограничения IP-адресов · Максимальное количество одновременных IP-адресов клиентов для каждой учетной записи на этом входящем трафике. 0 = нет ограничений. Собственный IP-лимит клиента переопределяет это значение по умолчанию. Устройства за одним NAT используют один IP-адрес и считаются за один, поэтому это ограничивает адреса, а не устройства. · Большинство клиентов используют порт 1701. · Большинство клиентов используют порт 1723. · Порт NAT-T · порт NAT-Traversal (UDP), стандарт 4500. Используется при обнаружении NAT между клиентом и сервером. · Порт · Отклонить · отдельные порты · SSTP туннелирует PPP через TLS; клиент подключается через TLS к этому порту TCP. Большинство клиентов используют порт 443 (порт HTTPS). · TCP и UDP — это разные транспорты, поэтому оба могут привязывать один и тот же номер порта. Выкл. (по умолчанию): они используют один порт. Включено: предоставить TCP собственный порт. · порт UDP, который прослушивает этот интерфейс AmneziaWG. 51821 — это соглашение, но каждый входящий трафик awg имеет свой собственный интерфейс и нуждается в СОБСТВЕННОМ порте, поэтому дополнительные входящие соединения должны отличаться. · порт UDP, который прослушивает этот интерфейс WireGuard. 51820 — это соглашение, но каждый входящий трафик wg-c имеет свой собственный интерфейс и нуждается в СОБСТВЕННОМ порте, поэтому дополнительные входящие соединения должны отличаться. · Если учетная запись уже достигла предела IP-адреса и подключается новый IP-адрес клиента: отклоните новый или примите его и отключите самый старый IP-адрес этой учетной записи (все ее соединения). Применяется к каждой учетной записи на этом входящем трафике. · Дата окончания · Последний сброс · Оставьте пустым, чтобы было бесконечным · = Без ограничений (значение: ГБ) · Оставьте пустым для прослушивания всех IP-адресов · Ежедневно · Ежечасно · Ежемесячно · Никогда · Еженедельно · Автоматический сброс счетчика трафика через указанные интервалы · Сброс трафика · Применять после · Ограничить каждую учётную запись этого входящего подключения фиксированной скоростью. Ограничение действует на каждую учётную запись отдельно: каждый клиент получает свою скорость, а не общий лимит. · Загрузка · Скорость загрузки на учётную запись, в KB/s. 0 = без ограничений. · = Ограничивать с самого начала. (единица: GB) · Задать скорость загрузки и отдачи раздельно. Если выключено, одна скорость ограничивает каждое направление по отдельности (это не суммарное значение). · Раздельно по направлениям · Ограничение скорости · Отдача · Скорость отдачи на учётную запись, в KB/s. 0 = без ограничений. · Скорость · Скорость на учётную запись, в KB/s. Ограничивает загрузку и отдачу раздельно, каждую на этой скорости. 0 = без ограничений. · Общий расход · Считать трафик по повышенной ставке после того, как клиент превысит порог. Трафик до порога считается обычным образом. · = Применять ко всему трафику. (единица: GB) · Множитель трафика · Множитель · Во сколько раз трафик сверх порога списывается из квоты клиента. Например, 2 засчитывает 10 MB использования как 20 MB. · TCP Порт · UDP-порт · Этот сервер · Сервер/расположение · Выберите дату · Протокол · Примечание

</details>

<a id="panel-template-21"></a>
<details>
<summary>form/outbound.html</summary>

[web/html/form/outbound.html](web/html/form/outbound.html)

Маскировка · Клиенты · Шифрование · Хост · Пусто · электронная почта · UUID · Выбор версии · поток · Сердцебиение · Имя интерфейса · Случайно · TCP поддержка активности в режиме ожидания (секунды) · интервал поддержки активности TCP (в секундах). · TCP тайм-аут неподтвержденных данных (миллисекунды) · Тип · Адрес · Интервал · Клиент · Сеть · Порт · Публичный ключ · Без заголовка gRPC · Макс. параллельных · Макс. соединений · Действие · Стратегия адресного порта · TUIC требует непустого ALPN. Используйте h3. · Применить к · Массив · Пароль авторизации · Авторитет · BBR (Авто) · двоичные данные · Скорость загрузки Brutal · Скорость отправки Brutal · Правила домена, разделенные запятыми, например. домен: example.com, полный: example.com · Параллелизм · Затор · Пользовательская таблица · Пользовательские таблицы · CWND Множитель · Отладка · Задержка · Задержка (мс) · Прокси-дозвонщик · Отключить путь MTU Dis · Нисходящая линия связи (MB/s) · Скорость загрузки · ECH Список конфигурации · Введите отпечатки пальцев SHA256 (base64) · Принудительный Brutal · Фрагмент · Пользовательский заголовок · Заголовок DNS · Заголовок DTLS 1.2 · Заголовок SRTP · Заголовок uTP · Заголовок WeChat Видео · Заголовок WireGuard · Период сердцебиения · Интервал перехода (с) · Хоп-порты · Тайм-аут сеанса простоя, в секундах. Оставьте поле пустым для 30. Значение должно превышать 5; библиотека сеансов заменяет меньшие значения на 30. · Минимальное количество простаивающих сеансов, чтобы быть готовым к повторному использованию. Каждый из них потребляет память и соединение. Оставьте пустым для значения по умолчанию. · Интервал проверки простаивающих сессий, в секундах. Оставьте пустым значение 30. Значение должно превышать 5. Этот параметр клиента не обязательно должен соответствовать серверу. · Проверка холостого хода · Тайм-аут простоя · Окно инициализации соединения · Инициализация соединения, получение · Получение исходного потока · Окно инициализации потока · IP-адреса заблокированы · Оставайся в живых · Период поддержания жизни · Период поддержания активности (а) · Интервал активности в секундах. Оставьте пустым, чтобы установить базовое значение по умолчанию 10. · Длина · Окно Макса Конна · Макс. количество получаемых соединений · Максимальное количество байтов каждого сообщения · Макс. тайм-аут простоя (с) · Макс. входящие потоки · Максимальное время запроса · Макс. многоразовые секунды · Максимальное время повторного использования · Максимальное окно отправки · Макс Сплит · Максимальный поток приема · Окно максимального потока · Мин. простоя · Мин. интервал загрузки (мс) · mKCP Оригинал · mldsa65 Проверить · Режим · Мультирежим · ALPN должен соответствовать серверу. Используйте h3, если на сервере не настроено иначе. Несоответствие приводит к сбою подтверждения TLS. · В собственном режиме для UDP используются дейтаграммы QUIC. Режим quic передает UDP через надежные потоки QUIC; потеря пакетов может задержать последующие пакеты. · Нет настройки ядра · Нет повторного использования · Шум · Шумы · Пароль для обфускации · Необязательное отдельное имя пользователя NaiveProxy. Оставьте поле пустым, чтобы использовать адрес электронной почты учетной записи в качестве имени пользователя HTTP Basic. · Откройте новый сеанс для каждого соединения вместо повторного использования простоя. Это добавляет рукопожатие и может помочь, когда сервер или сетевое устройство неправильно обрабатывают повторное использование сеанса. · Пакет · Пакеты · Заполнение Макс · Заполнение мин. · Сверстники · Проникнуть · Закрепите ключ хоста SSH-сервера с помощью его отпечатка SHA256 или устаревшего MD5. Оставьте пустым, чтобы доверять первому обнаруженному ключу, который регистрируется для последующего закрепления. Несоответствующий закрепленный ключ отказывает в соединении. · закрепленный одноранговый сертификат Sha256 · Алгоритм контроля перегрузки QUIC. Сервер должен это поддерживать; выбранные алгоритмы могут отличаться по направлению. · QUIC Параметры · Рэнд Диапазон · Перенаправление · Зарезервировано · Резольверы · Тип ответа · Маркировка маршрута · Правила · Отправьте первый запрос с подтверждением TLS, чтобы сэкономить один путь туда и обратно. Этот первый запрос можно воспроизвести. Включайте только тогда, когда сервер поддерживает это. · Индикация имени сервера · Серверы · Короткий ID · Один тип qtype (например, 28) или список/range (например, 1, 3, 23-24) · Строка · TCP Маски · Адрес электронной почты аккаунта на сервере, используемый для учета трафика. Это также имя пользователя HTTP Basic по умолчанию. · UDP Хоп · UDP Макс. интервал перехода (с) · UDP Интервал перехода, мин (с) · UDP Порт перехода · UDP Маски · UDP вместо TCP · UDP Реле · Восходящая линия связи (MB/s) · 0 (режим BBR), например 100 Мбит/с · 0 = по умолчанию · проверить сертификат узла по имени · Vision Предварительное подключение · Vision Семя · Клиентский HTTP-транспорт: TCP использует HTTP/2 поверх TLS; UDP использует HTTP/3 поверх QUIC и требует работающего UDP. Сервер должен поддерживать выбранные транспорты. При этом также обновляются настройки транспорта и ALPN. · Рабочие · X-байты заполнения · Объект XHTTP · xudp параллелизм · сохранить сохраненное · Мультиплексор · Имя службы. · Стратегия · Домен · игнорируется, если установлен прокси-сервер дозвона: прокси-сервер дозвона имеет приоритет, и интерфейс никогда не привязывается. · Ссылка · Отправить через · Сервер · Адрес сервера SSH · Учетная запись · Приватный ключ · PIN-код ключа хоста · ключевая фраза-пароль · Пароль · Порт SSH · Статус · Имя пользователя · Тег · Уникальный тег · удалить сохраненный секрет. · Импорт из файла · Выберите файл. · При изменении типа туннеля этот туннель заменяется. Каждое поле необходимо вводить заново, включая ключи и пароли, поскольку сохраненные относятся к предыдущему протоколу. · Открыть основные настройки · Этот исходящий трафик уже закреплен за устройством туннеля, поэтому оставьте это поле пустым, если вам не нужен конкретный адрес источника. Тогда это должен быть адрес, который содержит сам туннель; все остальное, включая имя хоста, игнорируется, и туннель используется как есть. · Статус туннеля · Элементы, разделённые запятыми · Разрешенные IP-адреса · Стратегия домена · Конечная точка · Общий ключ · Секретный ключ · Путь · Протокол · Сбросить · Безопасность · Транспорт

</details>

<a id="panel-template-22"></a>
<details>
<summary>form/protocol/anytls.html</summary>

[web/html/form/protocol/anytls.html](web/html/form/protocol/anytls.html)

Количество клиентов · камуфляж для размеров записей TLS первых нескольких записей сеанса, которые представляют собой ту часть, которую цензор может измерить, ничего не расшифровывая. Каждая строка представляет собой одно правило: «stop=N» завершает заполнение после N-й записи, а «N=min-max» указывает диапазон размеров записи N, в которую дополняется (запятые разделяют одну запись на несколько). Схема сервера является авторитетной, поэтому клиенту, подключающемуся по другой схеме, во время рукопожатия передается эта схема. Оставьте это поле пустым, если у вас нет причин: встроенная схема по умолчанию — это схема, которую используют все остальные, а уникальная схема сама по себе является отпечатком пальца. · Одно правило в строке. Пустое значение не означает «отсутствие заполнения»: оно означает встроенную схему по умолчанию, которую следует использовать в большинстве развертываний. · Схема заполнения · Пароль · Клиент · электронная почта · AnyTLS требует шифрования TLS. Прослушиватель открытого текста A подходит только после доверенного терминатора TLS. Публикация его непосредственно в Интернете удаляет шифрование и камуфляж. · Clash и mihomo не экспортируют эту неподдерживаемую комбинацию AnyTLS. Используйте TCP с TLS для этих клиентов. Необработанные подписки остаются доступными для совместимых клиентов. · Этот входящий трафик не использует TLS

</details>

<a id="panel-template-23"></a>
<details>
<summary>form/protocol/awg.html</summary>

[web/html/form/protocol/awg.html](web/html/form/protocol/awg.html)

Хост · Принять · разрешить подключенным клиентам связываться друг с другом. · также охватить клиентов других входящих подключений (это должно быть разрешено для обоих входящих подключений). · альтернативные конечные точки (хост:порт ретранслятора/CDN), записанные в сгенерированную конфигурацию клиента и QR вместо адреса этого сервера. Клиенты звонят первым, что работает. Откажитесь от использования хоста панели. · назначается автоматически при сохранении. · непрерывный блок, управляемый автоматически. Растет автоматически по мере добавления клиентов. · Клиент-клиент · перекрестный входящий · параметры обфускации DPI. Они должны совпадать на клиенте, который автоматически встраивает сгенерированную конфигурацию и QR-код, поэтому вам редко придется их трогать. Магические заголовки (H1-H4) создаются сервером. · Внешний прокси · Диапазон IP-адресов · общий ключ · Отклонить · Открытый ключ сервера · Лимит пользователя · Стратегия ограничения пользователей · Если в учетной записи уже исчерпан лимит устройств и подключается другое устройство: отклоните новое или примите его и отключите самое старое устройство этой учетной записи. · Порт · Дополнительная дополнительная симметричная защита. Сервер генерирует предварительный ключ для каждой учетной записи; ручной ключ не требуется. · Количество слотов устройств на одну учетную запись. Каждый слот получает свои собственные ключи, конфигурацию и IP-адрес туннеля. Используйте отдельную конфигурацию на каждом устройстве; повторное использование одной конфигурации использует один слот. · Количество нежелательных пакетов, отправленных до подтверждения AmneziaWG. · Нежелательные данные добавляются к начальному пакету подтверждения. · Нежелательные данные добавляются к ответу на рукопожатие. · Созданный сервером заголовок для пакета cookie. · Созданный сервером заголовок для начального рукопожатия. · Созданный сервером заголовок для ответа на рукопожатие. · Созданный сервером заголовок для транспортных пакетов. · Максимальный размер нежелательного пакета в байтах. · Минимальный размер нежелательного пакета в байтах. · Открытый ключ сервера генерируется автоматически при сохранении входящего сообщения. · Примечание

</details>

<a id="panel-template-24"></a>
<details>
<summary>form/protocol/dokodemo.html</summary>

[web/html/form/protocol/dokodemo.html](web/html/form/protocol/dokodemo.html)

Порт назначения · Сеть · Порт · Порт-маппинг · Целевой адрес · Следовать за перенаправлением

</details>

<a id="panel-template-25"></a>
<details>
<summary>form/protocol/gre.html</summary>

[web/html/form/protocol/gre.html](web/html/form/protocol/gre.html)

0 = ядро по умолчанию · разрешить подключенным клиентам связываться друг с другом. · Разрешить незашифрованный доступ · Также принимайте GRE, завернутый в UDP (FOU), для узлов за NAT, которые не могут передать протокол 47. ТОЛЬКО ДЛЯ LINUX И OPENWRT: MikroTik, Cisco и Keenetic не реализуют FOU, поэтому он отделен от коммутатора IPsec, а не идет в комплекте с ним. Пиры, которые его не используют, не затрагиваются. Требуется указать общедоступный IP-адрес узла в учетной записи: узел, оставленный пустым (динамический), всегда обслуживается через простой GRE, поскольку трафик, завернутый в UDP, не несет ничего, из чего сервер мог бы узнать изменяющийся адрес. · также охватить клиентов других входящих подключений (это должно быть разрешено для обоих входящих подключений). · назначается автоматически при сохранении. · непрерывный блок, управляемый автоматически. Растет автоматически по мере добавления клиентов. · Клиент-клиент · перекрестный входящий · Порт FOU · Диапазон IP-адресов · IPsec ПСК · Продолжайте принимать туннели, поступающие БЕЗ IPsec. Выключите это, чтобы требовать шифрования: пакеты протокола 47 затем отбрасываются, поэтому любой маршрутизатор, все еще настроенный для простого GRE, перестает работать. Оставьте его включенным при переносе существующих клиентов. · оставьте 0, чтобы позволить ядру выбирать, что почти всегда правильно: правильное значение различается в зависимости от режима (1476 для простого GRE, меньшее для FOU или IPsec), и ядро ​​уже знает, какое из них применимо. GRE не согласовывает MTU, поэтому установите его и на маршрутизаторе, если вы его переопределите. · внешний TTL инкапсулированных пакетов. · одноранговые маршрутизаторы · инкапсуляция UDP · порт UDP, к которому привязывается прослушиватель FOU. Должно соответствовать encap-dport на узле. · Лимит пользователя · оберните туннель в IPsec (транспортный режим ESP) на общем демоне strongSwan панели. На маршрутизаторе это одноранговый узел IPsec плюс политика для протокола GRE с туннелем = нет. · Одноранговые маршрутизаторы разрешены для каждой учетной записи. Каждый использует один адрес туннеля. Настройте общедоступный IP-адрес каждого узла в учетной записи клиента. Зеро резервирует 16 слотов; максимум 64. · Предварительный ключ для аутентификации маршрутизатора. Ключ генерируется автоматически; замените его, если вам нужен другой ключ. · FOU (инкапсуляция UDP) · Предварительный общий ключ IPsec · IPsec

</details>

<a id="panel-template-26"></a>
<details>
<summary>form/protocol/http.html</summary>

[web/html/form/protocol/http.html](web/html/form/protocol/http.html)

Разрешить прозрачный · Пароль · Имя пользователя

</details>

<a id="panel-template-27"></a>
<details>
<summary>form/protocol/hysteria.html</summary>

[web/html/form/protocol/hysteria.html](web/html/form/protocol/hysteria.html)

Количество клиентов · Аутентификация · Клиент · электронная почта · Версия

</details>

<a id="panel-template-28"></a>
<details>
<summary>form/protocol/ikev2.html</summary>

[web/html/form/protocol/ikev2.html](web/html/form/protocol/ikev2.html)

Хост · Пусто · Принять · объявите альтернативный адрес сервера (хост ретрансляции/переадресации портов) в экспортированных учетных данных и информации об учетной записи вместо хоста панели. Добавьте одну запись для каждой конечной точки. · разрешить подключенным клиентам связываться друг с другом. · также охватить клиентов других входящих подключений (это должно быть разрешено для обоих входящих подключений). · назначается автоматически при сохранении. · Режим аутентификации · автоматически управляемый непрерывный блок (10.6.x). Растет автоматически по мере добавления клиентов. · Источник сертификата · Клиент-клиент · Содержание · перекрестный входящий · EAP-MSCHAPv2 (имя пользователя/пароль) · Внешний прокси · Создать · создать самозаверяющий сертификат · Как аутентифицируются клиенты. EAP-MSCHAPv2 использует имя пользователя и пароль каждой учетной записи. PSK использует один общий секрет для всех. Для EAP-TLS требуется сертификат клиента для каждого устройства. · Диапазон IP-адресов · Взаимный сертификат (EAP-TLS) · Путь · PSK (общий секрет) · Отклонить · Сертификат TLS · Лимит пользователя · Стратегия ограничения пользователей · Если в учетной записи уже исчерпан лимит устройств и подключается другое устройство: отклоните новое или примите его и отключите самое старое устройство этой учетной записи. · Порт · Сертификат · автоматическое определение сервера IP · Путь сертификата · Ключевой путь · Адрес сервера (SAN) · Сертификат сервера · Ключ сервера · общий секрет для всех клиентов · Максимальное количество одновременных устройств на одну учетную запись, каждое со своим собственным IP-адресом туннеля. По умолчанию 10, максимум 64. Ноль резервирует 16 IP-адресов для каждой учетной записи и не означает неограниченного количества. · Используйте пути сертификата TLS панели. · Все устройства используют один и тот же общий ключ. Этот входящий трафик имеет одну учетную запись, которая управляет маршрутизацией, квотой трафика и ограничениями на устройства. Отредактируйте эту учетную запись как обычно; устройства не вводят отдельные имена пользователей или пароли. · PSK использует один общий ключ для каждого устройства. · Истёк · Самоподписанный · общий ключ · Примечание

</details>

<a id="panel-template-29"></a>
<details>
<summary>form/protocol/l2tp.html</summary>

[web/html/form/protocol/l2tp.html](web/html/form/protocol/l2tp.html)

Хост · Принять · объявите альтернативный адрес сервера (хост ретрансляции/переадресации портов) в экспортированных учетных данных и информации об учетной записи вместо хоста панели. Добавьте одну запись для каждой конечной точки. · разрешить клиентам подключаться без шифрования IPsec (необработанный L2TP на порту 1701). · разрешить подключенным клиентам связываться друг с другом. · Разрешить Raw (без PSK) · также охватить клиентов других входящих подключений (это должно быть разрешено для обоих входящих подключений). · Клиент-клиент · перекрестный входящий · Внешний прокси · Диапазон IP-адресов · IPsec ПСК · Отклонить · Лимит пользователя · Стратегия ограничения пользователей · Если в учетной записи уже исчерпан лимит устройств и подключается другое устройство: отклоните новое или примите его и отключите самое старое устройство этой учетной записи. · Порт · Оставьте поле пустым, чтобы автоматически назначить диапазон. Новый диапазон добавляется, когда текущий диапазон заполнен. · Максимальное количество одновременных устройств на одну учетную запись, каждое со своим собственным IP-адресом туннеля. По умолчанию 10, максимум 64. Ноль резервирует 16 IP-адресов для каждой учетной записи и не означает неограниченного количества. · IPsec · общий ключ · Примечание

</details>

<a id="panel-template-30"></a>
<details>
<summary>form/protocol/mtproto.html</summary>

[web/html/form/protocol/mtproto.html](web/html/form/protocol/mtproto.html)

Хост · альтернативные конечные точки (хост-порт ретранслятора/CDN), записанные в ссылках tg:// каждой учетной записи вместо адреса этого сервера. Учетная запись с собственным набором внешних прокси использует это вместо этого. Откажитесь от использования хоста панели. · Внешний прокси · Порт · Рекламная метка учитывается, только если трафик идет через промежуточные релеи Telegram, а этот путь является свойством самого процесса прокси. Пока метка задана, все аккаунты этого входящего выходят напрямую с этого сервера, и ваши правила исходящей маршрутизации не применяются ни к одному из них. Telegram выводит ключ сессии промежуточного прокси из исходящего IP и порта этого сервера, поэтому отправка такого трафика через Xray сменит порт и сломает рукопожатие. Очистите рекламную метку, чтобы маршрутизировать этот входящий через Xray. · Рекламная метка отключает маршрутизацию Xray для этого входящего · Классический режим · Исходный обфусцированный транспорт (без префикса в секрете). Поддерживается везде, но легче всего распознается DPI. Выключено означает, что прокси откажет простому секрету. · Защищенный режим (dd) · Режим случайного дополнения (префикс dd в секрете). Скрывает от DPI характерные длины пакетов. · Режим FakeTLS (ee) · FakeTLS (префикс ee в секрете): трафик выглядит как обычная сессия HTTPS к домену ниже. Самый устойчивый к блокировкам режим. · Домен FakeTLS · Домен, под который маскируются ссылки FakeTLS; он закодирован в каждом секрете ee этого входящего. Выберите реальный доступный сайт HTTPS, правдоподобный и сам по себе не заблокированный. Смена домена делает недействительными уже выданные ссылки ee. · Лимит пользователя · Максимум одновременных IP клиента на аккаунт, его применяет сам прокси (лишнее подключение отклоняется). Значение по умолчанию 10; 0 не означает без ограничений, а разрешает 16. Устройства за одним NAT с общим IP считаются как одно. · Примечание

</details>

<a id="panel-template-31"></a>
<details>
<summary>form/protocol/naive.html</summary>

[web/html/form/protocol/naive.html](web/html/form/protocol/naive.html)

Количество клиентов · 404 не найден · каталог на этом сервере, служащий статическим сайтом. Ему нужен index.html, иначе корневой путь возвращает список каталогов, чего нет ни на одном реальном веб-сайте. Все в каталоге доступно для публичного чтения, поэтому не указывайте в нем ничего, что вы не хотите публиковать. · Каталог · фиксированная строка · Маскарад · Сеть · Пароль · Тело ответа · возвращается дословно для каждого пути, поэтому весь сайт представляет собой одну страницу. Подойдет как быстрый заполнитель, но слаб как камуфляж: хост, который отвечает на каждый URL-адрес одинаковыми байтами, легко обнаружить. · Обратный прокси-сервер · Статические файлы · TCP, UDP (оба) · Сайт для ретрансляции. Выберите тот, который подходит для имени хоста этого сервера, быстро загружается и сам не блокируется там, где находятся ваши пользователи: каждый неаутентифицированный запрос, включая запрос цензора, извлекается из него в реальном времени. Запросы выполняются с этого сервера, поэтому его адрес — это то, что видит вышестоящий сайт. · Тип · URL-адрес восходящего потока · Имя пользователя · Что получают неаутентифицированные посетители. 404 возвращает простое сообщение «Не найдено». Static Files обслуживает каталог с диска этого сервера. Обратный прокси извлекает реальный сайт и ретранслирует его, что является наиболее убедительным вариантом, и его следует выбрать, если у вас есть сайт, на который можно указать. Фиксированная строка возвращает одно стандартное тело для каждого пути. · О какой версии HTTP говорит слушатель. TCP обслуживает HTTP/2 поверх TLS, что является тем, что простой клиент использует по умолчанию и что сочетается повсюду. UDP обслуживает HTTP/3 через QUIC: быстрее на пути с потерями, но некоторые сети полностью ограничивают или блокируют UDP/443. Обслуживание обоих позволяет клиенту выбирать и отступать самостоятельно. · Клиент · электронная почта · NaiveProxy использует базовую аутентификацию HTTP. Кодировка Base64 не является шифрованием. Прослушиватель открытого текста A принадлежит только доверенному терминатору TLS; выставление его в Интернете раскрывает пароли учетных записей. · Без TLS каждый пароль учетной записи отправляется в открытом виде.

</details>

<a id="panel-template-32"></a>
<details>
<summary>form/protocol/openconnect.html</summary>

[web/html/form/protocol/openconnect.html](web/html/form/protocol/openconnect.html)

Хост · Пусто · Принять · объявите альтернативный адрес сервера (хост ретрансляции/переадресации портов) в экспортированных учетных данных и информации об учетной записи вместо хоста панели. Добавьте одну запись для каждой конечной точки. · разрешить подключенным клиентам связываться друг с другом. · также охватить клиентов других входящих подключений (это должно быть разрешено для обоих входящих подключений). · назначается автоматически при сохранении. · автоматически управляемый непрерывный блок (10.4.x). Растет автоматически по мере добавления клиентов. · Источник сертификата · Клиент-клиент · Содержание · перекрестный входящий · Внешний прокси · создать самозаверяющий сертификат · Диапазон IP-адресов · Путь · Отклонить · Сертификат TLS · Лимит пользователя · Стратегия ограничения пользователей · Если в учетной записи уже исчерпан лимит устройств и подключается другое устройство: отклоните новое или примите его и отключите самое старое устройство этой учетной записи. · Порт · Сертификат · Путь сертификата · Ключевой путь · Сертификат сервера · Ключ сервера · Максимальное количество одновременных устройств на одну учетную запись, каждое со своим собственным IP-адресом туннеля. По умолчанию 10, максимум 64. Ноль резервирует 16 IP-адресов для каждой учетной записи и не означает неограниченного количества. · Используйте пути сертификата TLS панели. · Истёк · Самоподписанный · Примечание

</details>

<a id="panel-template-33"></a>
<details>
<summary>form/protocol/openvpn.html</summary>

[web/html/form/protocol/openvpn.html](web/html/form/protocol/openvpn.html)

Хост · Принять · AEAD, современный · Все устройства · разрешить подключенным клиентам связываться друг с другом. · также охватить клиентов других входящих подключений (это должно быть разрешено для обоих входящих подключений). · назначается автоматически при сохранении. · CBC, наследие · Источник сертификата · Сертификаты · Конфигурация клиента · Клиент-клиент · Содержание · Содержимое: вставка или создание PEM, хранящегося на панели. Пути к файлам: укажите OpenVPN на существующие файлы сертификатов, уже находящиеся на сервере — ничего не генерируется и не записывается. · перекрестный входящий · Пользовательский · Внешний прокси · Пути к файлам · Понятное имя · создание самоподписанного центра сертификации · Диапазон IP-адресов · имя, отображаемое для импортированного профиля в OpenVPN Connect, записанное в .ovpn как `setenv FRIENDLY_NAME`. Оставьте поле пустым, чтобы пропустить его, и приложение вернется к имени файла. · Новые устройства · Старые устройства · Отклонить · Конфигурация TCP (.ovpn) · Конфигурация UDP (.ovpn) · Лимит пользователя · Стратегия ограничения пользователей · Если в учетной записи уже исчерпан лимит устройств и подключается другое устройство: отклоните новое или примите его и отключите самое старое устройство этой учетной записи. · оберните канал управления TLS в предварительно общий ключ, который скрывает подтверждение связи от зондов. Необязательно: выключите его, и ключ не понадобится. Изменение этого параметра на активном входящем трафике означает, что каждый клиент должен повторно импортировать свой профиль. · Порт · Автоматически генерируется · Автоматически генерируется из CA · Автоматически управляемый блок адресов. UDP использует 10.2.x, а TCP использует соответствующий диапазон 10.3.x. Блок растет по мере добавления клиентов. · CA Файл сертификата · CA Ключ · Режим · Сертификат сервера · Файл сертификата сервера · Ключ сервера · Ключевой файл сервера · Максимальное количество одновременных устройств на одну учетную запись, каждое со своим собственным IP-адресом туннеля. По умолчанию 10, максимум 64. Ноль резервирует 16 IP-адресов для каждой учетной записи и не означает неограниченного количества. · TLS-Файл ключей шифрования · Сертификат CA · ключ tls-crypt · Примечание

</details>

<a id="panel-template-34"></a>
<details>
<summary>form/protocol/pptp.html</summary>

[web/html/form/protocol/pptp.html](web/html/form/protocol/pptp.html)

Хост · Принять · объявите альтернативный адрес сервера (хост ретрансляции/переадресации портов) в экспортированных учетных данных и информации об учетной записи вместо хоста панели. Добавьте одну запись для каждой конечной точки. · разрешить подключенным клиентам связываться друг с другом. · также охватить клиентов других входящих подключений (это должно быть разрешено для обоих входящих подключений). · Клиент-клиент · перекрестный входящий · Внешний прокси · Диапазон IP-адресов · Отклонить · Лимит пользователя · Стратегия ограничения пользователей · Если в учетной записи уже исчерпан лимит устройств и подключается другое устройство: отклоните новое или примите его и отключите самое старое устройство этой учетной записи. · Порт · Оставьте поле пустым, чтобы автоматически назначить диапазон. Новый диапазон добавляется, когда текущий диапазон заполнен. · Максимальное количество одновременных устройств на одну учетную запись, каждое со своим собственным IP-адресом туннеля. По умолчанию 10, максимум 64. Ноль резервирует 16 IP-адресов для каждой учетной записи и не означает неограниченного количества. · Примечание

</details>

<a id="panel-template-35"></a>
<details>
<summary>form/protocol/shadowsocks.html</summary>

[web/html/form/protocol/shadowsocks.html](web/html/form/protocol/shadowsocks.html)

Шифрование · Количество клиентов · Пароль · Клиент · электронная почта · Сеть · Сбросить

</details>

<a id="panel-template-36"></a>
<details>
<summary>form/protocol/socks.html</summary>

[web/html/form/protocol/socks.html](web/html/form/protocol/socks.html)

Включить · Пароль · Имя пользователя

</details>

<a id="panel-template-37"></a>
<details>
<summary>form/protocol/ssh.html</summary>

[web/html/form/protocol/ssh.html](web/html/form/protocol/ssh.html)

Хост · Принять · Альтернативные конечные точки (хост-порт ретранслятора/CDN), записанные в сгенерированную конфигурацию клиента вместо адреса этого сервера. Откажитесь от использования хоста панели. · Внешний прокси · Лимит по количеству IP · Стратегия ограничения IP-адресов · Отклонить · Если учетная запись уже достигла предела своего IP-адреса и подключается новый IP-адрес клиента: отклоните новый или примите его и отключите самый старый IP-адрес этой учетной записи (все ее сеансы). · Порт · Максимальное количество одновременных исходных IP-адресов на одну учетную запись: по умолчанию 10, максимум 64, ноль без ограничений. Устройства за одним NAT считаются одним IP. В крайнем случае отклоните новый IP-адрес или исключите самый старый IP-адрес. · Примечание

</details>

<a id="panel-template-38"></a>
<details>
<summary>form/protocol/sstp.html</summary>

[web/html/form/protocol/sstp.html](web/html/form/protocol/sstp.html)

Хост · Пусто · Принять · объявите альтернативный адрес сервера (хост ретрансляции/переадресации портов) в экспортированных учетных данных и информации об учетной записи вместо хоста панели. Добавьте одну запись для каждой конечной точки. · разрешить подключенным клиентам связываться друг с другом. · также охватить клиентов других входящих подключений (это должно быть разрешено для обоих входящих подключений). · назначается автоматически при сохранении. · автоматически управляемый непрерывный блок (10.5.x). Растет автоматически по мере добавления клиентов. · Источник сертификата · Клиент-клиент · Содержание · перекрестный входящий · Внешний прокси · создать самозаверяющий сертификат · Диапазон IP-адресов · Путь · Отклонить · Сертификат TLS · Лимит пользователя · Стратегия ограничения пользователей · Если в учетной записи уже исчерпан лимит устройств и подключается другое устройство: отклоните новое или примите его и отключите самое старое устройство этой учетной записи. · Порт · Сертификат · Путь сертификата · Ключевой путь · Сертификат сервера · Ключ сервера · Максимальное количество одновременных устройств на одну учетную запись, каждое со своим собственным IP-адресом туннеля. По умолчанию 10, максимум 64. Ноль резервирует 16 IP-адресов для каждой учетной записи и не означает неограниченного количества. · Используйте пути сертификата TLS панели. · Истёк · Самоподписанный · Примечание

</details>

<a id="panel-template-39"></a>
<details>
<summary>form/protocol/trojan.html</summary>

[web/html/form/protocol/trojan.html](web/html/form/protocol/trojan.html)

Количество клиентов · Пароль · Клиент · электронная почта · Резервные варианты · Путь

</details>

<a id="panel-template-40"></a>
<details>
<summary>form/protocol/tuic.html</summary>

[web/html/form/protocol/tuic.html](web/html/form/protocol/tuic.html)

Количество клиентов · UUID · Подтверждение 0-RTT · Тайм-аут аутентификации · Контроль перегрузок · Сердцебиение · Как долго только что открытое соединение может оставаться неаутентифицированным, прежде чем сервер его разорвет. Короткое — это хорошо: именно оно не позволяет неаутентифицированному узлу сохранять состояние QUIC открытым. Поднимите его только в том случае, если клиенты на очень медленном пути отключаются до завершения аутентификации. · Интервал между пакетами проверки активности при незанятом соединении. Это то, что поддерживает отображение NAT или брандмауэра, чтобы неработающий туннель не отключался незаметно. Нижний вариант более надежен по сравнению с агрессивным NAT и требует немного больше заряда батареи и трафика. · Пароль · контроллер перегрузки QUIC для этого прослушивателя. BBR обычно выигрывает на пути с потерями или на длинном пути, потому что он опережает измеренную пропускную способность, а не отступает при каждом потерянном пакете, и именно это делает TUIC полезным в первую очередь. Cubic — это безопасный, хорошо понятный вариант по умолчанию, который соответствует тому, что делают сетевые потоки TCP. New Reno старше и мягче, он полезен, главным образом, когда BBR вытесняет другой трафик на небольшом канале. · секунды · UDP Тайм-аут · Клиент · электронная почта · Тайм-аут простоя на стороне сервера для UDP-ассоциации. Оставьте достаточно времени для неактивных игр или голосовых сеансов. · Разрешить возвращающемуся клиенту отправить свой первый запрос с открывающим пакетом. Это экономит один обход, но первый запрос можно воспроизвести. Включайте только в том случае, если клиент поддерживает это. · Клиенты должны установить для ALPN значение h3. · Для TUIC требуется h3 в ALPN. Сгенерированные ссылки уже включают его. При вводе профиля вручную установите это значение, чтобы избежать сбоя подтверждения связи TLS.

</details>

<a id="panel-template-41"></a>
<details>
<summary>form/protocol/tun.html</summary>

[web/html/form/protocol/tun.html](web/html/form/protocol/tun.html)

Имя интерфейса · MTU IPv4 · Авто · Автоматические исходящие сообщения · Таблица автоматической маршрутизации · Серверы DNS · шлюз · Максимальная единица передачи. Максимальный размер пакетов данных. Значение по умолчанию - 1500 · Имя интерфейса TUN. Значение по умолчанию - 'xray0' · Уровень пользователя · Все соединения, установленные через этот входящий поток, будут использовать этот уровень пользователя. Значение по умолчанию - 0

</details>

<a id="panel-template-42"></a>
<details>
<summary>form/protocol/vless.html</summary>

[web/html/form/protocol/vless.html](web/html/form/protocol/vless.html)

Шифрование · Пусто · Количество клиентов · Очистить · поток · Получить новые ключи · ML-KEM-768 (Пост-квантовый) · Случайно · Сбросить · VLESS через TLS или REALITY на транспорте TCP требуется xtls-rprx-vision. Оставьте значение «Нет» для любого другого транспорта. · X25519 (не пост-квантовый) · Клиент · Настройки клиента · Настройки протокола, которые применяются ко всем учетным записям на этом подключении. · электронная почта · Резервные варианты · Vision Семя · Учетная запись · Путь

</details>

<a id="panel-template-43"></a>
<details>
<summary>form/protocol/vmess.html</summary>

[web/html/form/protocol/vmess.html](web/html/form/protocol/vmess.html)

Количество клиентов · Клиент · электронная почта · Безопасность

</details>

<a id="panel-template-44"></a>
<details>
<summary>form/protocol/wgc.html</summary>

[web/html/form/protocol/wgc.html](web/html/form/protocol/wgc.html)

Хост · Принять · разрешить подключенным клиентам связываться друг с другом. · также охватить клиентов других входящих подключений (это должно быть разрешено для обоих входящих подключений). · альтернативные конечные точки (хост:порт ретранслятора/CDN), записанные в сгенерированную конфигурацию клиента и QR вместо адреса этого сервера. Клиенты звонят первым, что работает. Откажитесь от использования хоста панели. · назначается автоматически при сохранении. · автоматически управляемый непрерывный блок (10.7.x). Растет автоматически по мере добавления клиентов. · Клиент-клиент · перекрестный входящий · Внешний прокси · Диапазон IP-адресов · общий ключ · Отклонить · Открытый ключ сервера · Лимит пользователя · Стратегия ограничения пользователей · Если в учетной записи уже исчерпан лимит устройств и подключается другое устройство: отклоните новое или примите его и отключите самое старое устройство этой учетной записи. · Порт · Дополнительная дополнительная симметричная защита. Сервер генерирует предварительный ключ для каждой учетной записи; ручной ключ не требуется. · Количество слотов устройств на одну учетную запись. Каждый слот получает свои собственные ключи, конфигурацию и IP-адрес туннеля. Используйте отдельную конфигурацию на каждом устройстве; повторное использование одной конфигурации использует один слот. · Открытый ключ сервера генерируется автоматически при сохранении входящего сообщения. · Примечание

</details>

<a id="panel-template-45"></a>
<details>
<summary>form/protocol/wireguard.html</summary>

[web/html/form/protocol/wireguard.html](web/html/form/protocol/wireguard.html)

Оставайся в живых · Нет настройки ядра · Сверстники · Разрешенные IP-адреса · Сеть клиентов · Пул, из которого выдаются туннельные адреса клиентов. Первый адрес принадлежит самому входу, поэтому /24 обслуживает 253 устройства. · Устройств на клиента · Сколько пар ключей получает каждая учётная запись. Два устройства WireGuard не могут делить одну пару. · Xray не сообщает трафик по каждому peer WireGuard, поэтому клиент на этом входе не накапливает расход: его квота никогда не исчерпается и он никогда не показывается в сети. Срок действия, переключатель и удаление работают. · Общий ключ · Публичный ключ · Секретный ключ · Сбросить

</details>

<a id="panel-template-46"></a>
<details>
<summary>form/protocol_legacy/awg.html</summary>

[web/html/form/protocol_legacy/awg.html](web/html/form/protocol_legacy/awg.html)

Хост · Принять · разрешить подключенным клиентам связываться друг с другом. · также охватить клиентов других входящих подключений (это должно быть разрешено для обоих входящих подключений). · альтернативные конечные точки (хост:порт ретранслятора/CDN), записанные в сгенерированную конфигурацию клиента и QR вместо адреса этого сервера. Клиенты звонят первым, что работает. Откажитесь от использования хоста панели. · назначается автоматически при сохранении. · непрерывный блок, управляемый автоматически. Растет автоматически по мере добавления клиентов. · Клиент-клиент · перекрестный входящий · параметры обфускации DPI. Они должны совпадать на клиенте, который автоматически встраивает сгенерированную конфигурацию и QR-код, поэтому вам редко придется их трогать. Магические заголовки (H1-H4) создаются сервером. · Внешний прокси · Диапазон IP-адресов · общий ключ · Отклонить · Открытый ключ сервера · Лимит пользователя · Стратегия ограничения пользователей · Если в учетной записи уже исчерпан лимит устройств и подключается другое устройство: отклоните новое или примите его и отключите самое старое устройство этой учетной записи. · Порт · Дополнительная дополнительная симметричная защита. Сервер генерирует предварительный ключ для каждой учетной записи; ручной ключ не требуется. · Количество слотов устройств на одну учетную запись. Каждый слот получает свои собственные ключи, конфигурацию и IP-адрес туннеля. Используйте отдельную конфигурацию на каждом устройстве; повторное использование одной конфигурации использует один слот. · Количество нежелательных пакетов, отправленных до подтверждения AmneziaWG. · Нежелательные данные добавляются к начальному пакету подтверждения. · Нежелательные данные добавляются к ответу на рукопожатие. · Созданный сервером заголовок для пакета cookie. · Созданный сервером заголовок для начального рукопожатия. · Созданный сервером заголовок для ответа на рукопожатие. · Созданный сервером заголовок для транспортных пакетов. · Максимальный размер нежелательного пакета в байтах. · Минимальный размер нежелательного пакета в байтах. · Открытый ключ сервера генерируется автоматически при сохранении входящего сообщения. · Примечание

</details>

<a id="panel-template-47"></a>
<details>
<summary>form/protocol_legacy/gre.html</summary>

[web/html/form/protocol_legacy/gre.html](web/html/form/protocol_legacy/gre.html)

0 = ядро по умолчанию · разрешить подключенным клиентам связываться друг с другом. · Разрешить незашифрованный доступ · Также принимайте GRE, завернутый в UDP (FOU), для узлов за NAT, которые не могут передать протокол 47. ТОЛЬКО ДЛЯ LINUX И OPENWRT: MikroTik, Cisco и Keenetic не реализуют FOU, поэтому он отделен от коммутатора IPsec, а не идет в комплекте с ним. Пиры, которые его не используют, не затрагиваются. Требуется указать общедоступный IP-адрес узла в учетной записи: узел, оставленный пустым (динамический), всегда обслуживается через простой GRE, поскольку трафик, завернутый в UDP, не несет ничего, из чего сервер мог бы узнать изменяющийся адрес. · также охватить клиентов других входящих подключений (это должно быть разрешено для обоих входящих подключений). · назначается автоматически при сохранении. · непрерывный блок, управляемый автоматически. Растет автоматически по мере добавления клиентов. · Клиент-клиент · перекрестный входящий · Порт FOU · Диапазон IP-адресов · IPsec ПСК · Продолжайте принимать туннели, поступающие БЕЗ IPsec. Выключите это, чтобы требовать шифрования: пакеты протокола 47 затем отбрасываются, поэтому любой маршрутизатор, все еще настроенный для простого GRE, перестает работать. Оставьте его включенным при переносе существующих клиентов. · оставьте 0, чтобы позволить ядру выбирать, что почти всегда правильно: правильное значение различается в зависимости от режима (1476 для простого GRE, меньшее для FOU или IPsec), и ядро ​​уже знает, какое из них применимо. GRE не согласовывает MTU, поэтому установите его и на маршрутизаторе, если вы его переопределите. · внешний TTL инкапсулированных пакетов. · одноранговые маршрутизаторы · инкапсуляция UDP · порт UDP, к которому привязывается прослушиватель FOU. Должно соответствовать encap-dport на узле. · Лимит пользователя · оберните туннель в IPsec (транспортный режим ESP) на общем демоне strongSwan панели. На маршрутизаторе это одноранговый узел IPsec плюс политика для протокола GRE с туннелем = нет. · Одноранговые маршрутизаторы разрешены для каждой учетной записи. Каждый использует один адрес туннеля. Настройте общедоступный IP-адрес каждого узла в учетной записи клиента. Зеро резервирует 16 слотов; максимум 64. · Предварительный ключ для аутентификации маршрутизатора. Ключ генерируется автоматически; замените его, если вам нужен другой ключ. · FOU (инкапсуляция UDP) · Предварительный общий ключ IPsec · IPsec

</details>

<a id="panel-template-48"></a>
<details>
<summary>form/protocol_legacy/ikev2.html</summary>

[web/html/form/protocol_legacy/ikev2.html](web/html/form/protocol_legacy/ikev2.html)

Хост · Пусто · Принять · объявите альтернативный адрес сервера (хост ретрансляции/переадресации портов) в экспортированных учетных данных и информации об учетной записи вместо хоста панели. Добавьте одну запись для каждой конечной точки. · разрешить подключенным клиентам связываться друг с другом. · также охватить клиентов других входящих подключений (это должно быть разрешено для обоих входящих подключений). · назначается автоматически при сохранении. · Режим аутентификации · автоматически управляемый непрерывный блок (10.6.x). Растет автоматически по мере добавления клиентов. · Источник сертификата · Клиент-клиент · Содержание · перекрестный входящий · EAP-MSCHAPv2 (имя пользователя/пароль) · Внешний прокси · Создать · создать самозаверяющий сертификат · Как аутентифицируются клиенты. EAP-MSCHAPv2 использует имя пользователя и пароль каждой учетной записи. PSK использует один общий секрет для всех. Для EAP-TLS требуется сертификат клиента для каждого устройства. · Диапазон IP-адресов · Взаимный сертификат (EAP-TLS) · Путь · PSK (общий секрет) · Отклонить · Сертификат TLS · Лимит пользователя · Стратегия ограничения пользователей · Если в учетной записи уже исчерпан лимит устройств и подключается другое устройство: отклоните новое или примите его и отключите самое старое устройство этой учетной записи. · Порт · Сертификат · автоматическое определение сервера IP · Путь сертификата · Ключевой путь · Адрес сервера (SAN) · Сертификат сервера · Ключ сервера · общий секрет для всех клиентов · Максимальное количество одновременных устройств на одну учетную запись, каждое со своим собственным IP-адресом туннеля. По умолчанию 10, максимум 64. Ноль резервирует 16 IP-адресов для каждой учетной записи и не означает неограниченного количества. · Используйте пути сертификата TLS панели. · Все устройства используют один и тот же общий ключ. Этот входящий трафик имеет одну учетную запись, которая управляет маршрутизацией, квотой трафика и ограничениями на устройства. Отредактируйте эту учетную запись как обычно; устройства не вводят отдельные имена пользователей или пароли. · PSK использует один общий ключ для каждого устройства. · Истёк · Самоподписанный · общий ключ · Примечание

</details>

<a id="panel-template-49"></a>
<details>
<summary>form/protocol_legacy/l2tp.html</summary>

[web/html/form/protocol_legacy/l2tp.html](web/html/form/protocol_legacy/l2tp.html)

Хост · Принять · объявите альтернативный адрес сервера (хост ретрансляции/переадресации портов) в экспортированных учетных данных и информации об учетной записи вместо хоста панели. Добавьте одну запись для каждой конечной точки. · разрешить клиентам подключаться без шифрования IPsec (необработанный L2TP на порту 1701). · разрешить подключенным клиентам связываться друг с другом. · Разрешить Raw (без PSK) · также охватить клиентов других входящих подключений (это должно быть разрешено для обоих входящих подключений). · Клиент-клиент · перекрестный входящий · Внешний прокси · Диапазон IP-адресов · IPsec ПСК · Отклонить · Лимит пользователя · Стратегия ограничения пользователей · Если в учетной записи уже исчерпан лимит устройств и подключается другое устройство: отклоните новое или примите его и отключите самое старое устройство этой учетной записи. · Порт · Оставьте поле пустым, чтобы автоматически назначить диапазон. Новый диапазон добавляется, когда текущий диапазон заполнен. · Максимальное количество одновременных устройств на одну учетную запись, каждое со своим собственным IP-адресом туннеля. По умолчанию 10, максимум 64. Ноль резервирует 16 IP-адресов для каждой учетной записи и не означает неограниченного количества. · IPsec · общий ключ · Примечание

</details>

<a id="panel-template-50"></a>
<details>
<summary>form/protocol_legacy/mtproto.html</summary>

[web/html/form/protocol_legacy/mtproto.html](web/html/form/protocol_legacy/mtproto.html)

Хост · альтернативные конечные точки (хост-порт ретранслятора/CDN), записанные в ссылках tg:// каждой учетной записи вместо адреса этого сервера. Учетная запись с собственным набором внешних прокси использует это вместо этого. Откажитесь от использования хоста панели. · Внешний прокси · Порт · Рекламная метка учитывается, только если трафик идет через промежуточные релеи Telegram, а этот путь является свойством самого процесса прокси. Пока метка задана, все аккаунты этого входящего выходят напрямую с этого сервера, и ваши правила исходящей маршрутизации не применяются ни к одному из них. Telegram выводит ключ сессии промежуточного прокси из исходящего IP и порта этого сервера, поэтому отправка такого трафика через Xray сменит порт и сломает рукопожатие. Очистите рекламную метку, чтобы маршрутизировать этот входящий через Xray. · Рекламная метка отключает маршрутизацию Xray для этого входящего · Классический режим · Исходный обфусцированный транспорт (без префикса в секрете). Поддерживается везде, но легче всего распознается DPI. Выключено означает, что прокси откажет простому секрету. · Защищенный режим (dd) · Режим случайного дополнения (префикс dd в секрете). Скрывает от DPI характерные длины пакетов. · Режим FakeTLS (ee) · FakeTLS (префикс ee в секрете): трафик выглядит как обычная сессия HTTPS к домену ниже. Самый устойчивый к блокировкам режим. · Домен FakeTLS · Домен, под который маскируются ссылки FakeTLS; он закодирован в каждом секрете ee этого входящего. Выберите реальный доступный сайт HTTPS, правдоподобный и сам по себе не заблокированный. Смена домена делает недействительными уже выданные ссылки ee. · Лимит пользователя · Максимум одновременных IP клиента на аккаунт, его применяет сам прокси (лишнее подключение отклоняется). Значение по умолчанию 10; 0 не означает без ограничений, а разрешает 16. Устройства за одним NAT с общим IP считаются как одно. · Примечание

</details>

<a id="panel-template-51"></a>
<details>
<summary>form/protocol_legacy/openconnect.html</summary>

[web/html/form/protocol_legacy/openconnect.html](web/html/form/protocol_legacy/openconnect.html)

Хост · Пусто · Принять · объявите альтернативный адрес сервера (хост ретрансляции/переадресации портов) в экспортированных учетных данных и информации об учетной записи вместо хоста панели. Добавьте одну запись для каждой конечной точки. · разрешить подключенным клиентам связываться друг с другом. · также охватить клиентов других входящих подключений (это должно быть разрешено для обоих входящих подключений). · назначается автоматически при сохранении. · автоматически управляемый непрерывный блок (10.4.x). Растет автоматически по мере добавления клиентов. · Источник сертификата · Клиент-клиент · Содержание · перекрестный входящий · Внешний прокси · создать самозаверяющий сертификат · Диапазон IP-адресов · Путь · Отклонить · Сертификат TLS · Лимит пользователя · Стратегия ограничения пользователей · Если в учетной записи уже исчерпан лимит устройств и подключается другое устройство: отклоните новое или примите его и отключите самое старое устройство этой учетной записи. · Порт · Сертификат · Путь сертификата · Ключевой путь · Сертификат сервера · Ключ сервера · Максимальное количество одновременных устройств на одну учетную запись, каждое со своим собственным IP-адресом туннеля. По умолчанию 10, максимум 64. Ноль резервирует 16 IP-адресов для каждой учетной записи и не означает неограниченного количества. · Используйте пути сертификата TLS панели. · Истёк · Самоподписанный · Примечание

</details>

<a id="panel-template-52"></a>
<details>
<summary>form/protocol_legacy/openvpn.html</summary>

[web/html/form/protocol_legacy/openvpn.html](web/html/form/protocol_legacy/openvpn.html)

Хост · Принять · Все устройства · разрешить подключенным клиентам связываться друг с другом. · также охватить клиентов других входящих подключений (это должно быть разрешено для обоих входящих подключений). · назначается автоматически при сохранении. · Источник сертификата · Сертификаты · Конфигурация клиента · Клиент-клиент · Содержание · Содержимое: вставка или создание PEM, хранящегося на панели. Пути к файлам: укажите OpenVPN на существующие файлы сертификатов, уже находящиеся на сервере — ничего не генерируется и не записывается. · перекрестный входящий · Пользовательский · Внешний прокси · Пути к файлам · Понятное имя · создание самоподписанного центра сертификации · Диапазон IP-адресов · имя, отображаемое для импортированного профиля в OpenVPN Connect, записанное в .ovpn как `setenv FRIENDLY_NAME`. Оставьте поле пустым, чтобы пропустить его, и приложение вернется к имени файла. · Новые устройства · Старые устройства · Отклонить · Конфигурация TCP (.ovpn) · Конфигурация UDP (.ovpn) · Лимит пользователя · Стратегия ограничения пользователей · Если в учетной записи уже исчерпан лимит устройств и подключается другое устройство: отклоните новое или примите его и отключите самое старое устройство этой учетной записи. · оберните канал управления TLS в предварительно общий ключ, который скрывает подтверждение связи от зондов. Необязательно: выключите его, и ключ не понадобится. Изменение этого параметра на активном входящем трафике означает, что каждый клиент должен повторно импортировать свой профиль. · Порт · AEAD — современный · Автоматически генерируется · Автоматически генерируется из CA · Автоматически управляемый блок адресов. UDP использует 10.2.x, а TCP использует соответствующий диапазон 10.3.x. Блок растет по мере добавления клиентов. · CA Файл сертификата · CA Ключ · CBC — устаревший · Режим · Сертификат сервера · Файл сертификата сервера · Ключ сервера · Ключевой файл сервера · Максимальное количество одновременных устройств на одну учетную запись, каждое со своим собственным IP-адресом туннеля. По умолчанию 10, максимум 64. Ноль резервирует 16 IP-адресов для каждой учетной записи и не означает неограниченного количества. · TLS-Файл ключей шифрования · Сертификат CA · ключ tls-crypt · Примечание

</details>

<a id="panel-template-53"></a>
<details>
<summary>form/protocol_legacy/pptp.html</summary>

[web/html/form/protocol_legacy/pptp.html](web/html/form/protocol_legacy/pptp.html)

Хост · Принять · объявите альтернативный адрес сервера (хост ретрансляции/переадресации портов) в экспортированных учетных данных и информации об учетной записи вместо хоста панели. Добавьте одну запись для каждой конечной точки. · разрешить подключенным клиентам связываться друг с другом. · также охватить клиентов других входящих подключений (это должно быть разрешено для обоих входящих подключений). · Клиент-клиент · перекрестный входящий · Внешний прокси · Диапазон IP-адресов · Отклонить · Лимит пользователя · Стратегия ограничения пользователей · Если в учетной записи уже исчерпан лимит устройств и подключается другое устройство: отклоните новое или примите его и отключите самое старое устройство этой учетной записи. · Порт · Оставьте поле пустым, чтобы автоматически назначить диапазон. Новый диапазон добавляется, когда текущий диапазон заполнен. · Максимальное количество одновременных устройств на одну учетную запись, каждое со своим собственным IP-адресом туннеля. По умолчанию 10, максимум 64. Ноль резервирует 16 IP-адресов для каждой учетной записи и не означает неограниченного количества. · Примечание

</details>

<a id="panel-template-54"></a>
<details>
<summary>form/protocol_legacy/ssh.html</summary>

[web/html/form/protocol_legacy/ssh.html](web/html/form/protocol_legacy/ssh.html)

Хост · Принять · Альтернативные конечные точки (хост-порт ретранслятора/CDN), записанные в сгенерированную конфигурацию клиента вместо адреса этого сервера. Откажитесь от использования хоста панели. · Внешний прокси · Лимит по количеству IP · Стратегия ограничения IP-адресов · Отклонить · Если учетная запись уже достигла предела своего IP-адреса и подключается новый IP-адрес клиента: отклоните новый или примите его и отключите самый старый IP-адрес этой учетной записи (все ее сеансы). · Порт · Максимальное количество одновременных исходных IP-адресов на одну учетную запись: по умолчанию 10, максимум 64, ноль без ограничений. Устройства за одним NAT считаются одним IP. В крайнем случае отклоните новый IP-адрес или исключите самый старый IP-адрес. · Примечание

</details>

<a id="panel-template-55"></a>
<details>
<summary>form/protocol_legacy/sstp.html</summary>

[web/html/form/protocol_legacy/sstp.html](web/html/form/protocol_legacy/sstp.html)

Хост · Пусто · Принять · объявите альтернативный адрес сервера (хост ретрансляции/переадресации портов) в экспортированных учетных данных и информации об учетной записи вместо хоста панели. Добавьте одну запись для каждой конечной точки. · разрешить подключенным клиентам связываться друг с другом. · также охватить клиентов других входящих подключений (это должно быть разрешено для обоих входящих подключений). · назначается автоматически при сохранении. · автоматически управляемый непрерывный блок (10.5.x). Растет автоматически по мере добавления клиентов. · Источник сертификата · Клиент-клиент · Содержание · перекрестный входящий · Внешний прокси · создать самозаверяющий сертификат · Диапазон IP-адресов · Путь · Отклонить · Сертификат TLS · Лимит пользователя · Стратегия ограничения пользователей · Если в учетной записи уже исчерпан лимит устройств и подключается другое устройство: отклоните новое или примите его и отключите самое старое устройство этой учетной записи. · Порт · Сертификат · Путь сертификата · Ключевой путь · Сертификат сервера · Ключ сервера · Максимальное количество одновременных устройств на одну учетную запись, каждое со своим собственным IP-адресом туннеля. По умолчанию 10, максимум 64. Ноль резервирует 16 IP-адресов для каждой учетной записи и не означает неограниченного количества. · Используйте пути сертификата TLS панели. · Истёк · Самоподписанный · Примечание

</details>

<a id="panel-template-56"></a>
<details>
<summary>form/protocol_legacy/vless.html</summary>

[web/html/form/protocol_legacy/vless.html](web/html/form/protocol_legacy/vless.html)

Шифрование · Пусто · Количество клиентов · Очистить · поток · Получить новые ключи · ML-KEM-768 (Пост-квантовый) · Случайно · Сбросить · VLESS через TLS или REALITY на транспорте TCP требуется xtls-rprx-vision. Оставьте значение «Нет» для любого другого транспорта. · X25519 (не пост-квантовый) · Клиент · Настройки клиента · Настройки протокола, которые применяются ко всем учетным записям на этом подключении. · электронная почта · Резервные варианты · Vision Семя · Учетная запись · Путь

</details>

<a id="panel-template-57"></a>
<details>
<summary>form/protocol_legacy/wgc.html</summary>

[web/html/form/protocol_legacy/wgc.html](web/html/form/protocol_legacy/wgc.html)

Хост · Принять · разрешить подключенным клиентам связываться друг с другом. · также охватить клиентов других входящих подключений (это должно быть разрешено для обоих входящих подключений). · альтернативные конечные точки (хост:порт ретранслятора/CDN), записанные в сгенерированную конфигурацию клиента и QR вместо адреса этого сервера. Клиенты звонят первым, что работает. Откажитесь от использования хоста панели. · назначается автоматически при сохранении. · автоматически управляемый непрерывный блок (10.7.x). Растет автоматически по мере добавления клиентов. · Клиент-клиент · перекрестный входящий · Внешний прокси · Диапазон IP-адресов · общий ключ · Отклонить · Открытый ключ сервера · Лимит пользователя · Стратегия ограничения пользователей · Если в учетной записи уже исчерпан лимит устройств и подключается другое устройство: отклоните новое или примите его и отключите самое старое устройство этой учетной записи. · Порт · Дополнительная дополнительная симметричная защита. Сервер генерирует предварительный ключ для каждой учетной записи; ручной ключ не требуется. · Количество слотов устройств на одну учетную запись. Каждый слот получает свои собственные ключи, конфигурацию и IP-адрес туннеля. Используйте отдельную конфигурацию на каждом устройстве; повторное использование одной конфигурации использует один слот. · Открытый ключ сервера генерируется автоматически при сохранении входящего сообщения. · Примечание

</details>

<a id="panel-template-58"></a>
<details>
<summary>form/reality_settings.html</summary>

[web/html/form/reality_settings.html](web/html/form/reality_settings.html)

Очистить · Приватный ключ · Публичный ключ · Получить новый сертификат · Получить новое семя · Макс. версия клиента · Макс. разница во времени (мс) · Минимальная версия клиента · mldsa65 Проверить · Короткие идентификаторы · Показать · Цель · Сбросить

</details>

<a id="panel-template-59"></a>
<details>
<summary>form/sniffing.html</summary>

[web/html/form/sniffing.html](web/html/form/sniffing.html)

Включено · Рекомендуется оставить настройки по умолчанию · Домены исключены · IP-адреса исключены · Только метаданные · Только маршрут

</details>

<a id="panel-template-60"></a>
<details>
<summary>form/stream/external_proxy.html</summary>

[web/html/form/stream/external_proxy.html](web/html/form/stream/external_proxy.html)

Хост · Пусто · Внешний прокси · Порт · Тот же · Сила TLS · Примечание

</details>

<a id="panel-template-61"></a>
<details>
<summary>form/stream/stream_finalmask.html</summary>

[web/html/form/stream/stream_finalmask.html](web/html/form/stream/stream_finalmask.html)

Клиенты · Случайно · Клиент · Массив · двоичные данные · Скорость загрузки Brutal · Скорость отправки Brutal · Затор · Пользовательская таблица · Пользовательские таблицы · Отладка · Задержка · Задержка (мс) · Отключить путь MTU Dis · Принудительный Brutal · Фрагмент · Пользовательский заголовок · Заголовок DNS · Заголовок DTLS 1.2 · Заголовок SRTP · Заголовок uTP · Заголовок WeChat Видео · Заголовок WireGuard · Интервал перехода (с) · Хоп-порты · Окно инициализации соединения · Окно инициализации потока · Период поддержания активности (а) · Длина · Окно Макса Конна · Макс. тайм-аут простоя (с) · Макс. входящие потоки · Макс Сплит · Окно максимального потока · mKCP Оригинал · Шум · Пароль для обфускации · Пакет · Пакеты · Заполнение Макс · Заполнение мин. · QUIC Параметры · Рэнд Диапазон · Серверы · Строка · TCP Маски · UDP Хоп · UDP Маски · 0 = по умолчанию · Домены · Домен · Сервер · Тип · Пароль · Сбросить

</details>

<a id="panel-template-62"></a>
<details>
<summary>form/stream/stream_grpc.html</summary>

[web/html/form/stream/stream_grpc.html](web/html/form/stream/stream_grpc.html)

Авторитет · Мультирежим · Имя службы.

</details>

<a id="panel-template-63"></a>
<details>
<summary>form/stream/stream_httpupgrade.html</summary>

[web/html/form/stream/stream_httpupgrade.html](web/html/form/stream/stream_httpupgrade.html)

Хост · Имя · Значение · Заголовок запроса · Путь

</details>

<a id="panel-template-64"></a>
<details>
<summary>form/stream/stream_hysteria.html</summary>

[web/html/form/stream/stream_hysteria.html](web/html/form/stream/stream_hysteria.html)

Каталог · фиксированная строка · Необязательный пароль Salamander. Оставьте пустым, чтобы отключить обфускацию. · Разрешить небезопасный TLS · Маскарад · Тело ответа · Обратный прокси-сервер · Перезаписывать хост · Статические файлы · Код состояния HTTP · Тип · Тайм-аут бездействия UDP (секунды) · URL-адрес восходящего потока · Имя · Значение · Заголовок запроса · Пароль

</details>

<a id="panel-template-65"></a>
<details>
<summary>form/stream/stream_kcp.html</summary>

[web/html/form/stream/stream_kcp.html](web/html/form/stream/stream_kcp.html)

CWND Множитель · Нисходящая линия связи (MB/s) · Максимальное окно отправки · Восходящая линия связи (MB/s)

</details>

<a id="panel-template-66"></a>
<details>
<summary>form/stream/stream_settings.html</summary>

[web/html/form/stream/stream_settings.html](web/html/form/stream/stream_settings.html)

Этот транспорт не поддерживается выбранным протоколом. Выберите совместимый транспорт, чтобы изменить текущую конфигурацию. · Транспорт

</details>

<a id="panel-template-67"></a>
<details>
<summary>form/stream/stream_sockopt.html</summary>

[web/html/form/stream/stream_sockopt.html](web/html/form/stream/stream_sockopt.html)

Имя интерфейса · TCP поддержка активности в режиме ожидания (секунды) · интервал поддержки активности TCP (в секундах). · TCP тайм-аут неподтвержденных данных (миллисекунды) · Прокси-дозвонщик · Выкл. · Проникнуть · Перенаправление · Маркировка маршрута · TCP Перегрузка · TCP Макс. сегмент · Только V6 · Стратегия домена

</details>

<a id="panel-template-68"></a>
<details>
<summary>form/stream/stream_tcp.html</summary>

[web/html/form/stream/stream_tcp.html](web/html/form/stream/stream_tcp.html)

Маскировка · Имя · Запрос · Ответ · Значение · Метод · Путь · Заголовок запроса · Заголовок ответа · Статус · Описание статуса · Версия

</details>

<a id="panel-template-69"></a>
<details>
<summary>form/stream/stream_ws.html</summary>

[web/html/form/stream/stream_ws.html](web/html/form/stream/stream_ws.html)

Хост · Имя · Значение · Заголовок запроса · Период сердцебиения · Путь

</details>

<a id="panel-template-70"></a>
<details>
<summary>form/stream/stream_xhttp.html</summary>

[web/html/form/stream/stream_xhttp.html](web/html/form/stream/stream_xhttp.html)

Хост · Имя · Значение · Заголовок запроса · Настройки загрузки · Необязательные настройки транспорта в формате JSON для отдельного канала загрузки. Оставьте пустым, чтобы оба направления шли через текущий транспорт. · Некорректный JSON, входящее соединение не будет сохранено: · Режим stream-one не допускает настройки загрузки. Очистите поле или выберите другой режим. · Заголовок с именем host здесь запрещен. Используйте поле Host выше. · Без заголовка gRPC · Заполнение нельзя отключить наполовину. Оба конца диапазона должны быть больше 0, либо оставьте поле пустым. · Мин. интервал между запросами (мс) · Макс. размер заголовка (байт) · Значение не может быть отрицательным. Оставьте 0, чтобы решало ядро. · Это размещение работает только в режиме packet-up, а режим изменился. Очистите его, чтобы сохранить. · Здесь поддерживаются только body, header и cookie. · GET работает только в режиме packet-up. Выберите другой метод или смените режим. · XMUX · Макс. повторов соед. · Макс. соединений и макс. параллельных потоков это две разные стратегии. Задайте одну, вторую оставьте на 0. · Период Keep-Alive (с) · Макс. запросов/соед. · Макс. возраст соед. (с) · Макс. параллельных · Макс. соединений · тело · По умолчанию (body) · По умолчанию (POST) · По умолчанию (path) · По умолчанию (queryInHeader) · По умолчанию (repeat-x) · GET (только packet-up) · Максимальная буферизованная загрузка · Максимальный размер загрузки (байт) · Режим · Нет заголовка SSE · Заполнение байтов · Заполнение заголовка · Заполняющий ключ · Метод заполнения · Заполнение режима Obfs · Размещение отступов · Ключ последовательности · Последовательное размещение · Сеансовый ключ · Размещение сессии · Сервер потоковой передачи · Размер блока восходящей линии связи · Ключ данных восходящей линии связи · Размещение данных восходящей линии связи · Восходящий метод HTTP · 0 (без ограничений) · x_data · x_session · недопустимое отрицательное значение maxHeaderBytes · Путь · Сбросить

</details>

<a id="panel-template-71"></a>
<details>
<summary>form/tls_settings.html</summary>

[web/html/form/tls_settings.html](web/html/form/tls_settings.html)

SSL-сертификат · Пусто · Очистить · Содержимое сертификата · Путь к сертификату · Приватный ключ · Публичный ключ · Установить сертификат панели · Сертификат · Авто · Построить цепочку · Шифровые наборы · Отключить корень системы · ECH принудительный запрос · Получить новый сертификат ECH · Мин/Max Версия · Одноразовая загрузка · Отклонить неизвестное SNI · Индикация имени сервера · Возобновление сеанса · Вариант использования · Истёк · Самоподписанный · Безопасность

</details>

<a id="panel-template-72"></a>
<details>
<summary>groups.html</summary>

[web/html/groups.html](web/html/groups.html)

Удалить · Отключено · Изменить · Подключения · Добавить группу · Изменения группы применяются ко всем её пользователям. Перед использованием добавьте новые входящие подключения в группу. · Пользователи · Нет доступных групп. Сначала добавьте входящие подключения в группу. · Группы · Имя · Что-то пошло не так

</details>

<a id="panel-template-73"></a>
<details>
<summary>inbounds.html</summary>

[web/html/inbounds.html](web/html/inbounds.html)

Отмена · Клиенты · Закрыть · Подтвердить · Скопировано · Копировать · Создать · Удалить · Исчерпано · Почти исчерпано · Отключено · Изменить · Информация · Загрузка... · Подключения · Нет данных. · Пусто · Онлайн · Истёк · Создать подключение · за всё время · Общее использование за все время · Автообновление · Интервал · Очистить · Клонировать · Будут клонированы все настройки подключений, кроме списка клиентов, порта и IP-адреса прослушивания · Клонировано · Удалить подключение · Вы уверены, что хотите удалить подключение? · Включить · Адрес · Дата окончания · Экспорт ссылок · Экспорт подключений · Общие действия · В норме · Импортировать · Импорт подключений · Входящее · Всего подключений · Данные подключений · Изменить подключение · Без лимита · Меню · Сброс трафика · Сброс трафика всех подключений · Вы уверены, что хотите сбросить трафик всех подключений? · Вы уверены, что хотите сбросить трафик? · выбраны входящие(е) · Для этого протокола сначала необходимо настроить серверную часть VPN. Откройте основные настройки и запустите инициализацию установки, затем снова создайте входящий трафик. · Ядро этого протокола не установлено на этом сервере, либо никогда не устанавливалось, либо с тех пор не было удалено. Откройте основные настройки и установите его, затем снова создайте входящий трафик. Существующий входящий трафик этого протокола все равно можно отключить или удалить. · Открыть основные настройки · Серверная часть VPN не настроена · Отправлено/получено · Всего трафика · Трафик · GRE — это протокол IP 47 и не имеет портов. · Старое входящее изменение UI · Конфигурация клиента OpenVPN (.ovpn) · Используйте устаревшее диалоговое окно добавления/редактирования входящих сообщений для всех администраторов. Изменение этого предпочтения перезагружает страницу. · Неверный порт (должен быть 1-65535). · Неверный TCP-порт (должен быть 1-65535). · Неверный порт UDP (должен быть 1-65535). · Требуется сертификат OpenVPN — сгенерируйте сертификат перед сохранением. · Для OpenVPN требуется хотя бы один из TCP/UDP. · Доступно · Безлимит · Подписка · Опустить вниз · Первый · Поднять вверх · QR-код · Остаток · Сбросить · Поиск · Больше не показывать · Соединение не защищено. Не вводите конфиденциальные данные до установки SSL-сертификата. · Предупреждение системы безопасности · Обновить

</details>

<a id="panel-template-74"></a>
<details>
<summary>index.html</summary>

[web/html/index.html](web/html/index.html)

Все · Отмена · Клиенты · Закрыть · Подтвердить · Отключено · Изменить · Загрузка... · Дашборд · Управление · Онлайн · Проверить все · Ядра · Ошибка · Ожидание (нет входящих подключений) · Не установлен · Запущен · остановлено · снять все флажки · Информация · Всего пользователей · Резервная копия · Дата · Выберите части имени файла. Итоговое имя показано в предварительном просмотре. · Домен · Имя панели · Имя файла · Время · Имя файла резервной копии · Резервная копия базы данных · Проверить наличие обновлений · Конфигурация · Количество соединений · ЦП · Действия · Добавить · Псевдоним · a-z 0-9 _ - · Удалить · Удалить этот пользовательский источник? · Обновить сейчас · Маршрутизация (ext:…) · Обновлено · Добавить источник · Изменить источник · Сохранить · В правилах маршрутизации используйте значение как ext:файл.dat:тег (замените тег). · Пользовательские GeoSite / GeoIP · Тип · URL-адрес · Псевдоним: только a-z, цифры, - и _ · URL должен начинаться с http:// или https:// · Установка в процессе. Не обновляйте страницу · Загрузка · Установлен TCP · Экспорт базы данных · Скачайте резервную копию панели в формате .zip. · автоматическое обновление. · обновляйте эти файлы один раз в день. Если остановиться, они продолжают работать, но категории, которые называются вашими правилами маршрутизации, постепенно перестают соответствовать тому, что вы ожидаете. · На этих базах данных построены правила маршрутизации. Обновите их здесь, чтобы получить самые свежие данные. Всё, что не установлено, скачивается автоматически, когда правило впервые к нему обращается. · Установлен · Перезапуск Xray · Актуально. · Обновление не завершилось. · Запускаем · Вы действительно хотите обновить геофайл? · Это обновит файл #filename#. · Геофайлы · Обновить все · Это обновит все геофайлы. · Импорт базы данных · Выберите резервную копию .zip для восстановления. · База данных успешно импортирована · текущие данные заменяются загруженной резервной копией 3x-ui. Адрес и сертификат этой панели остаются прежними, но ее учетные записи и входящие данные заменяются, и вы будете входить в систему, используя имя пользователя и пароль импортированной панели. Продолжать? · переносите входящие трафик, клиентов и трафик из резервной базы данных 3x-ui. Порт, путь и сертификат этой панели сохраняются; вы входите в систему, используя логин импортированной панели. · Импорт из 3x-ui · IP-адреса сервера · Живой лог · Журнал · Обновление вручную · Установите сборку, которую вы предоставили сами, вместо той, которую нашла панель. В любом случае вы увидите обе версии и подтвердите их, прежде чем что-либо заменять. · ОЗУ · Время работы системы · Общая скорость передачи трафика · Расположение панели · Ошибка получения информации о местоположении. · Время работы панели · Получено · Перезапустить · Восстановить · Отправлено · Время работы сервера · Остановить · Диск · Файл подкачки · Состояние системы · Скрыть или показать IP-адреса сервера · розетки UDP · Доступна новая версия: · Отменить обновление · Отмена... · Проверка двоичного файла · Копия базы данных версии · Панель перезапущена и теперь работает на версии · Обновлено с · Обновление завершено · Возврат к более старой сборке может вызвать проблемы: настройки и база данных, возможно, уже были перенесены в более новую сборку, а старая панель не умеет их читать. Перед свопом создается резервная копия базы данных. · Чтобы продолжить, введите версию, которую вы устанавливаете: · Заменить %FROM% на более старый %TO%? · Все равно понизить версию · Это понижение версии. · Обновление из файла · Выберите двоичный файл на этом компьютере. Ваш браузер загружает его на панель. · обновление с URL-адреса · Дайте адрес и панель скачает его сама, с сервера. Используйте это, когда сервер может получить доступ к файлу, но вы не можете его загрузить. · Панель загружает это сама, поэтому адрес должен быть доступен с сервера. Дайте прямую ссылку на бинарник vpn-ui, а не на страницу о нем. · Установка · Заменяет работающий двоичный файл и перезапускает панель. · Доступно обновление. · В этом выпуске нет примечаний. · Примечания к выпуску · Перезапуск · Этот двоичный файл той же версии, что и панель. · Загружено, ждём подтверждения. · Обновление. Панель перезагружается, поэтому перезагрузите страницу через мгновение. · Не удалось сравнить эту двоичную версию с работающей. · Отправка · контейнер · Нет · Да · виртуализированный · Службы VPN · Эта панель содержит закрепленное исправленное ядро Xray, включенное в двоичный файл. Изменение или обновление базовой версии не допускается. · Xray Ядро заблокировано · Ошибка при запуске Xray · Xray · Остановлен · Неизвестно · Выбор версии · Важно: старые версии могут не поддерживать текущие настройки · Переключить версию Xray · Вы точно хотите сменить версию Xray? · Заблокировано · Закрыть и больше не показывать · CPU История · Интервал выборки: {{ .Seconds }} секунд; {{ .Points }} точки данных. · Отладка · Прямой · Этот дистрибутив выходит за рамки рекомендуемых целей развертывания. Хост-пакеты или модули ядра, необходимые для некоторых протоколов, могут быть недоступны. · Фильтр: · Ядро · Уведомление · Прокси · Целевые распределения · Неподдерживаемое распространение · Предупреждение · Доступно · Баланс трафика · Безлимит · Израсходовано · Логи доступа · Больше не показывать · Соединение не защищено. Не вводите конфиденциальные данные до установки SSL-сертификата. · Предупреждение системы безопасности

</details>

<a id="panel-template-75"></a>
<details>
<summary>login.html</summary>

[web/html/login.html](web/html/login.html)

Войти · Настройки · Привет! · Скрыть пароль · Показать пароль · Добро пожаловать! · Введите код из приложения-аутентификатора, чтобы завершить вход. · Язык интерфейса · Пароль · Код 2FA · Имя пользователя

</details>

<a id="panel-template-76"></a>
<details>
<summary>modals/account_info_modal.html</summary>

[web/html/modals/account_info_modal.html](web/html/modals/account_info_modal.html)

Копировать · Отключено · Скачать · Включить · Информация · Подключения · Онлайн · Кто изменил · Заморожено · Информация об учетной записи · Расход по входящему подключению · Автопродление · Более ранние события · Нет записанных событий. Изменения до начала записи недоступны. · Аккаунт обновлён · Лимит IP · Последнее продление · Скорость скачивания и отправки (~10 секунд) · Нет подключений · Для этого протокола нечего передавать. · Общий трафик · Клиент продлён. · GRE не входит в подписку. · дней · Срок действия истекает · входящие · Никогда · Безлимит · Идентификатор чата Telegram · Расход с неизвестным входящим подключением · Этот расход уже включён в общий расход аккаунта. Входящее подключение неизвестно; прибавляйте его к распределённому расходу только один раз. · Создано · Экспорт PDF · Экспорт TXT · Протокол · Журнал · Удаленный ID · Дополнительная информация · Истёк · Подписка · Адрес · Пароль · Транспорт · Имя пользователя

</details>

<a id="panel-template-77"></a>
<details>
<summary>modals/admin_modal.html</summary>

[web/html/modals/admin_modal.html](web/html/modals/admin_modal.html)

Закрыть · Отключено · Включить · Активность клиентов · Доступ к настройкам ядра · Доступ к подключениям · Разрешить дашборд · Доступ к настройкам панели · Доступ к настройкам Xray · Массовые операции · Создание клиентов · Создание подключений · Индивидуальные разрешения · Удаление клиентов · Удаление подключений · Изменение клиентов · Изменение подключений · Разрешить замораживать учётные записи клиентов · Сначала оставьте активного владельца или назначьте другого суперадминистратора. · Управление узлами и локациями · Обзор управления · Управление реселлерами · Псевдоним · Владелец сохраняет управление администраторами и ролями без прав суперадминистратора. · Пароль · Оставьте пустым, чтобы сохранить текущий пароль · Права доступа · Разрешения наследуются от этой роли и обновляются при её изменении. · Название роли · Выбрать все · Суперадминистратор · Все разрешения включены. Защищённые операции доступны только владельцу. · Имя пользователя · Просмотр групп · Выберите группы администратора. Доступ к входящим подключениям определяется этими группами автоматически. Разрешения отдельно задают доступные операции. · Создание групп · Удаление групп · Изменение групп · Нет доступных групп. Сначала добавьте входящие подключения в группу. · Группы · Да

</details>

<a id="panel-template-78"></a>
<details>
<summary>modals/awg_config_modal.html</summary>

[web/html/modals/awg_config_modal.html](web/html/modals/awg_config_modal.html)

Скопировано · Копировать · Скачать · Конфигурация AmneziaWG · Для этой учетной записи пока недоступна конфигурация AmneziaWG.

</details>

<a id="panel-template-79"></a>
<details>
<summary>modals/client_bulk_modal.html</summary>

[web/html/modals/client_bulk_modal.html](web/html/modals/client_bulk_modal.html)

Клиенты · Закрыть · Комментарий · Количество клиентов · Начало использования · Длительность · Первый · Последний · Метод · Постфикс · Префикс · добавлено в каждую учетную запись в пакете. · Сервер присваивает каждой учетной записи свои учетные данные. Меняйте их по одному из списка клиентов. · Выберите хотя бы одно подключение на вкладке «Подключения». · Отсчет времени начинается при первом подключении, а не при сохранении. · Подключения · занято · некоторые из этих имен уже принадлежат учетной записи. Электронное письмо должно быть уникальным для каждого входящего сообщения, чтобы сервер отклонил весь пакет. · Этот пакет ничего не создаст. Проверьте счет или первое и последнее числа. · подробнее · Общий трафик · восемь символов x обозначают случайное имя, которое присваивается каждой учетной записи при ее создании. · трафик в этом цикле сбрасывается. 0 выключает его. · Продлевать каждые · Клиент не может одновременно находиться в двух подключениях l2tp, pptp или ikev2. Эти протоколы используют общий демон, который не сообщает, к какому подключению относится вход, поэтому клиента всегда будет обслуживать подключение с меньшим id. · Выбрать все · дней · Срок действия истекает · Никогда · Безлимит · Личность · Предварительный просмотр · Идентификатор чата Telegram · Не связано · используйте продолжительность. · Выберите дату · 0 = без срока действия · 0 = безлимит (единица: ГБ) · Изменения группы применяются ко всем её пользователям. Перед использованием добавьте новые входящие подключения в группу. · Нет доступных групп. Сначала добавьте входящие подключения в группу. · Группы · Общий расход · Префикс+Номер+Постфикс · Случайный · Случайный+Префикс · Случайный+Префикс+Число · Случайный+Префикс+Число+Постфикс · Дней на 1 ГБ · Да

</details>

<a id="panel-template-80"></a>
<details>
<summary>modals/client_membership_modal.html</summary>

[web/html/modals/client_membership_modal.html](web/html/modals/client_membership_modal.html)

Отмена · Закрыть · Комментарий · Скачивание после порога · Требуются безлимитный тариф, положительный порог и скорости скачивания и отправки. · Показывать условия на странице подписки · До достижения порога в текущем периоде действуют обычные ограничения скорости. Затем в каждом направлении применяется меньший лимит. · Порог трафика · Добросовестное использование · Безлимитный трафик · Отправка после порога · Записывать активность подключений · Записывать IP-адреса источника и видимые домены назначения этого клиента при использовании локального Xray. · Начало использования · Длительность · Добавить клиента · Срок действия аккаунта уже истёк. Введите новое количество дней, чтобы задать новый срок; если не трогать это поле, прежний срок сохранится. · Аутентификация · Автопродление · После сохранения подписка будет продлеваться автоматически при исчерпании трафика или окончании срока действия. · Лимит автоматических продлений · 0 разрешает неограниченное число автопродлений · Оставьте поле пустым, чтобы использовать лимит трафика или срок действия текущего пакета. 0 означает отсутствие ограничения. · Осталось продлений · Сбросить счётчик успешных продлений · Выполнено продлений · изменение одного из них приводит к отключению учетной записи от всех входящих входящих сообщений, которые ее используют, до тех пор, пока подписчик не обновит свою конфигурацию. · учетные данные · один набор для каждой учетной записи, общий для всех входящих, обслуживающих его. Поле используется только протоколами, перечисленными рядом с ним. · Отсчет времени начинается при первом подключении, а не при сохранении. · Редактировать клиента · значение «Выкл.» приостанавливает учетную запись сразу при каждом входящем сообщении. · Подключения · Лимит устройств · Лимит устройств может быть только меньше, чем у подключения. Большее число уменьшается до значения подключения, потому что адреса каждой учетной записи выделяются блоком такого размера. · Одновременные устройства этой учетной записи. Пустое поле следует подключению. · Лимит загрузки · Наследует подключение · Лимит IP · Одновременные адреса источника. 0 следует подключению. · 0 = без ограничений: на подключении с ограничением скорости эта учетная запись от него освобождается. Оставьте поле пустым, чтобы следовать подключению. Если учетная запись состоит в нескольких подключениях, применяется самый строгий лимит. KB/s и MB/s — байты в секунду (основание 1024); Mbps — мегабиты в секунду. · Ограничения действуют только для выбранных протоколов с их поддержкой. Лимит IP считает одновременные адреса источника, а не устройства за одним NAT. · Лимит отдачи · Все поля здесь по умолчанию пустые, то есть эта учетная запись следует настройкам своих подключений. Заполните любое из них, чтобы переопределить подключение только для этой учетной записи. · имя пользователя Naive · Нет подключений · Аккаунт сохраняет учётные данные, квоту и историю трафика, но его никто не обслуживает: подключиться он сможет только после выбора входящего. · Регенерировать · Срок пакета (дни) · трафик в этом цикле сбрасывается. 0 выключает его. · Продлевать каждые · Клиент не может одновременно находиться в двух подключениях l2tp, pptp или ikev2. Эти протоколы используют общий демон, который не сообщает, к какому подключению относится вход, поэтому клиента всегда будет обслуживать подключение с меньшим id. · Секрет · Выбрать все · Вход 2022-blake3 хранит собственный ключ, созданный для этого членства, и не использует пароль выше. Откройте его конфигурацию или QR, чтобы выдать клиенту правильное значение. · пароль имеет кодировку Base64 длины ключа, требуемой для входящего соединения Shadowsocks-2022. Любой другой протокол принимает его как обычную строку. · дней · Истёк · Срок действия истекает · входящие · Левый · Месяцы · Никогда · Новый клиент · заполняется по мере ввода. · Безлимит · Израсходовано · Годы · Личность · Лимиты · Подключено · Подключение к Telegram · Ссылка для подключения скопирована · Копировать ссылку для подключения · Выделите и скопируйте ссылку для подключения из поля · Отключить Telegram · Нет подключения · Создать новую ссылку · Идентификатор чата Telegram · Ссылка действует до · Не связано · Обновить статус Telegram · не используется ни одним выбранным входящим · используйте продолжительность. · Выберите дату · UUID · имя пользователя VPN · 0 = без срока действия · 0 = безлимит (единица: ГБ) · Изменения группы применяются ко всем её пользователям. Перед использованием добавьте новые входящие подключения в группу. · Нет доступных групп. Сначала добавьте входящие подключения в группу. · Группы · электронная почта · Включить · Сброс трафика · Вы уверены, что хотите сбросить трафик? · Общий расход · Дней на 1 ГБ · Рекламная метка · Метка, заданная для ОДНОГО этого аккаунта, переводит ВЕСЬ входящий на промежуточные релеи Telegram. Все остальные аккаунты на нем тоже выходят напрямую с этого сервера, и ваши правила маршрутизации Xray перестают применяться к любому из них. Снимите метки со всех аккаунтов здесь, чтобы вернуть маршрутизацию. · Продвигайте спонсорский канал с меткой от @MTProxybot. Прочитайте предупреждение перед включением: она отключает маршрутизацию Xray для всех аккаунтов этого входящего. · 32 шестнадцатеричных символа от @MTProxybot · Пароль · Сохранить · ID подписки · Да

</details>

<a id="panel-template-81"></a>
<details>
<summary>modals/dns_presets_modal.html</summary>

[web/html/modals/dns_presets_modal.html](web/html/modals/dns_presets_modal.html)

Установка · Семейный

</details>

<a id="panel-template-82"></a>
<details>
<summary>modals/gre_config_modal.html</summary>

[web/html/modals/gre_config_modal.html](web/html/modals/gre_config_modal.html)

Скопировано · Отключено · Публичный IPv4 роутера · Введите публичный IPv4 роутера этого клиента. Для динамического адреса оставьте поле пустым. Сохраните для обновления конфигураций. · Скачать .txt · Шлюз (их маршрут по умолчанию) · его исходящая форма, коробка за коробкой · Настройка Linux (нажмите, чтобы скопировать) · Настройка MikroTik RouterOS (нажмите, чтобы скопировать) · Адрес сервера (их «удаленный») · Их адрес туннеля · Одноранговых слотов GRE пока не существует. Отредактируйте учетную запись клиента, введите общедоступный IP-адрес маршрутизатора или оставьте его пустым для динамического адреса, затем сохраните. · Использовать этот входящий как исходящий · /32 из блока этого аккаунта, а не пара /30 · FOU-инкапсуляция · ФУ Порт · Настройка GRE · Версия ИКЕ · Локальный ID IPsec · IPsec необязательно: принимаются как зашифрованные, так и чистые GRE. · Предварительный общий ключ IPsec · Удалённый ID IPsec · Требуется IPsec: пустой GRE от этого клиента будет удален. · оставить пустым · оставьте пустым, обе стороны получат одинаковое значение · оставьте пустым на однодоменном хосте · Локальный адрес · внешний TTL указывается для каждой стороны и не обязательно должен совпадать · Адрес однорангового туннеля · Адрес сервера · личность, которую представляет ЭТА панель · Публичный адрес удаленного сервера указан в поле Peer IP этой учетной записи. Оставьте оба адреса пустыми только для динамического необработанного GRE; FOU требует закрепленного узла. · этот входящий принимает любые идентификаторы от узла · этот входящий принимает и то, и другое, поэтому включение или выключение обоих работают · этот входящий поток ожидает голого GRE · этот входящий трафик не использует FOU для этого узла · для этого входящего трафика требуется IKEv2 · эффективный MTU этого входящего трафика · эта панель, как только ее достигает дальняя сторона · этот одноранговый слот закреплен и заключен в UDP · Адрес туннеля · Незашифрованный: этот туннель передает открытый текст. · IPsec Предварительный общий ключ · Сохранить

</details>

<a id="panel-template-83"></a>
<details>
<summary>modals/inbound_info_modal.html</summary>

[web/html/modals/inbound_info_modal.html](web/html/modals/inbound_info_modal.html)

Комментарий · Скопировано · Копировать · Исчерпано · Отключено · Домен · Скачать · Включено · Шифрование · Хост · Был(а) в сети · Пусто · дней · Заморожено · Внешний прокси · поток · Лимит по количеству IP · Лог IP-адресов · Очистить лог · Адрес · Клиент · Создано · Порт назначения · Подробнее · электронная почта · Включить · Дата окончания · Сеть · Порт · Целевой адрес · Общий расход · Обновлено · Конфигурация · URL-адрес · Json-ссылка · Оставайся в живых · Режим · Нет настройки ядра · Ссылка на подписку · Подписка URL · ID чата Telegram · Ошибка загрузки IP-адресов. · Ссылка · Учетная запись · Разрешенные IP-адреса · Общий ключ · Публичный ключ · Секретный ключ · Пароль · Путь · Протокол · Остаток · Безопасность · Статус · Транспорт · Использование · Имя пользователя

</details>

<a id="panel-template-84"></a>
<details>
<summary>modals/inbound_modal.html</summary>

[web/html/modals/inbound_modal.html](web/html/modals/inbound_modal.html)

Отмена · Закрыть · Длительность · Ограничения доступа · требуются все пути CA, сертификата сервера и ключей сервера. · требуются сертификат CA и сертификат сервера. · включить TCP, UDP или оба. · Внешний прокси · Личность · Прослушиватель · Сеть · Политика · порт должен быть от 1 до 65535. · для режима PSK требуется общий ключ. · Общий трафик · Безопасность · этот протокол не запустится без сертификата и ключа сервера. · Настройки · Обнюхивание · порт TCP должен иметь номер от 1 до 65535. · TLS-Crypt включен, поэтому требуется его ключ. · TLS-Crypt включен, поэтому требуется путь к его ключу. · Транспорт · порт UDP должен иметь номер от 1 до 65535. · ядро отказывается от этой комбинации XHTTP. · Ничто не блокирует это. · Должен быть выбран хотя бы один шифр · Клиенты Clash и mihomo не получат это входящее сообщение. · Создать в любом случае · Порт должен быть целым числом от 1 до 65535. · Самозаверяющий сертификат — предупреждение клиента IKEv2 · Самозаверяющий сертификат — предупреждение Windows SSTP · Встроенный клиент Windows SSTP отклоняет самозаверяющие сертификаты, если вы не импортируете центр сертификации в хранилище доверенных корневых центров сертификации компьютера И не установите NoCertRevocationCheck=1 в реестре. В собственном клиенте Windows нет опции «игнорировать сертификат». Реальные пользователи предпочитают сертификат, подписанный центром сертификации, привязанный к имени хоста. Все равно создать самозаверяющий сертификат? · Собственные клиенты IKEv2 для Windows/iOS/Android отклоняют самозаверяющие сертификаты, если вы не импортируете сгенерированный центр сертификации в доверенные корни устройства. Предпочитайте сертификат, подписанный центром сертификации, привязанный к имени хоста для реальных пользователей. Все равно создать самозаверяющий сертификат сервера CA +? · Да

</details>

<a id="panel-template-85"></a>
<details>
<summary>modals/membership_info_modal.html</summary>

[web/html/modals/membership_info_modal.html](web/html/modals/membership_info_modal.html)

Копировать · Отключено · Скачать · Включить · Информация · Офлайн · Расход по входящему подключению · Для этого протокола нечего передавать. · Срок действия истекает · Расход с неизвестным входящим подключением · Этот расход уже включён в общий расход аккаунта. Входящее подключение неизвестно; прибавляйте его к распределённому расходу только один раз. · Экспорт PDF · Экспорт TXT · Протокол · Удаленный ID · Адрес · Пароль · Транспорт · Имя пользователя

</details>

<a id="panel-template-86"></a>
<details>
<summary>modals/nord_modal.html</summary>

[web/html/modals/nord_modal.html](web/html/modals/nord_modal.html)

Отключено · Включено · Войти · Выход · Для выбранной страны серверы не найдены · Добавлен исходящий трафик NordVPN · Исходящий трафик NordVPN обновлен · Токен доступа · Создать исходящее подключение · Все города · Город · Страна · Нагрузка · Статус исходящего подключения · Приватный ключ · Сервер · Настройки · Сбросить · Сохранить

</details>

<a id="panel-template-87"></a>
<details>
<summary>modals/prompt_modal.html</summary>

[web/html/modals/prompt_modal.html](web/html/modals/prompt_modal.html)

Отмена · Да

</details>

<a id="panel-template-88"></a>
<details>
<summary>modals/qrcode_modal.html</summary>

[web/html/modals/qrcode_modal.html](web/html/modals/qrcode_modal.html)

Скопировано · Подписка · Использовать IPv4 для подключения к хосту

</details>

<a id="panel-template-89"></a>
<details>
<summary>modals/representative_role_modal.html</summary>

[web/html/modals/representative_role_modal.html](web/html/modals/representative_role_modal.html)

Разрешить все группы · Разрешённые группы · Представительская роль · Все пользователи · Создать · Удалить · Запретить просмотр при исчерпании квоты · Отключать пользователей при отключении реселлера · Отключать пользователей при исчерпании квоты реселлера · Максимальная квота трафика на пользователя (ГБ) · Максимальное количество пользователей · Минимальная квота трафика на пользователя (ГБ) · Имя · Собственные пользователи · Просмотр · Сбросить расход трафика · Отменить подписку · Изменить · Права управления пользователями

</details>

<a id="panel-template-90"></a>
<details>
<summary>modals/reseller_modal.html</summary>

[web/html/modals/reseller_modal.html](web/html/modals/reseller_modal.html)

Закрыть · Изменить · Представитель должен настроить собственное приложение аутентификации перед использованием панели. Отмена требования не отключает уже настроенную аутентификацию. · Требовать двухфакторную аутентификацию · Активность клиентов · Разрешить замораживать учётные записи клиентов · Нет доступных групп. Сначала добавьте входящие подключения в группу. · Выберите группы представителя. Изменения входящих подключений группы применяются автоматически. Роль ограничивает доступные для назначения группы. · Группы · Минимальное пополнение (ГБ) · Разрешить дашборд · Дашборд описывает саму машину: ядро, процессор, диск, публичный IP, обновления панели. К реселлеру всё это отношения не имеет, поэтому по умолчанию страница ему недоступна. Включите, чтобы этот реселлер мог открывать дашборд и чтобы страница появилась у него в боковой панели. · Обзор управления · предназначен ли обзор только для чтения или может также действовать. Требуется разрешить обзор — страница, на которой находятся эти элементы управления. Обратите внимание, что для каждого из них (переименование панели, кнопок Xray, геофайлов) также требуется разрешение, которого нет у роли реселлера, поэтому сам по себе этот переключатель не показывает ничего, что реселлер может использовать в данный момент. Именно здесь грант уже существует в тот день, когда одно из этих действий станет их собственностью. · Включить · Псевдоним · Пароль · Оставьте пустым, чтобы сохранить текущий пароль · Добавьте ГБ на баланс этого реселлера. Сумма сразу попадает в доступный ему для продажи трафик. · Представительская роль · Выбрать все · Баланс трафика · Баланс в ГБ, из которого этот реселлер создаёт аккаунты. Аккаунт на 10 ГБ списывает с него 10 ГБ. При удалении аккаунта или уменьшении его трафика возвращается только то, что клиент так и не израсходовал. · Безлимит · Пропускает проверку баланса. Расход всё равно считается, поэтому если позже включить лимит, в него войдёт и всё уже проданное. · Имя пользователя · Добавить роль · Ролей пока нет. Сначала добавьте роль. · Выберите роль · Что-то пошло не так · Да

</details>

<a id="panel-template-91"></a>
<details>
<summary>modals/ssh_config_modal.html</summary>

[web/html/modals/ssh_config_modal.html](web/html/modals/ssh_config_modal.html)

Скопировано · Копировать · Скачать · Детали подключения · Для этой учетной записи пока недоступна конфигурация SSH. · Поделиться ссылкой (сканировать или импортировать) · sing-box исходящий · Конфигурация SSH

</details>

<a id="panel-template-92"></a>
<details>
<summary>modals/text_modal.html</summary>

[web/html/modals/text_modal.html](web/html/modals/text_modal.html)

Скопировано · Копировать

</details>

<a id="panel-template-93"></a>
<details>
<summary>modals/two_factor_modal.html</summary>

[web/html/modals/two_factor_modal.html](web/html/modals/two_factor_modal.html)

Отмена · Подтвердить · Скопировано · Текущий пароль · 1. Отсканируйте этот QR-код в приложении для аутентификации или скопируйте токен рядом с QR-кодом и вставьте его в приложение · 2. Введите код из приложения · Для настройки двухфакторной аутентификации выполните несколько шагов:

</details>

<a id="panel-template-94"></a>
<details>
<summary>modals/warp_modal.html</summary>

[web/html/modals/warp_modal.html](web/html/modals/warp_modal.html)

Создать · Удалить · Отключено · Включено · Информация · Общий трафик · Приватный ключ · Тип учетной записи · Устройство включено · Устройство ID · Модель устройства · Имя устройства · Ключ · Лицензионный ключ · Роль · WARP+ Данные · Лицензионный ключ WARP/WARP+ · Токен доступа · Информация об учетной записи · Создать исходящее подключение · Статус исходящего подключения · Настройки · Сбросить · Обновить · Использование

</details>

<a id="panel-template-95"></a>
<details>
<summary>modals/warp_socks_modal.html</summary>

[web/html/modals/warp_socks_modal.html](web/html/modals/warp_socks_modal.html)

Закрыть · Выберите способ маршрутизации через Cloudflare WARP: · Носки WARP (официальный WARP-CLI) · добавить исходящий SOCKS · SOCKS outbound added — Xray now routes through the local WARP proxy. · Устанавливает официальный Cloudflare warp-cli на сервер и запускает его в режиме прокси SOCKS5 на выбранном порту. Затем добавьте исходящий маршрут Xray через 127.0.0.1:&lt;port&gt;. · Установка и подключение · Порт SOCKS5 · переустановить · Удалить · WARP WireGuard · Успешно

</details>

<a id="panel-template-96"></a>
<details>
<summary>modals/wgc_config_modal.html</summary>

[web/html/modals/wgc_config_modal.html](web/html/modals/wgc_config_modal.html)

Скопировано · Копировать · Скачать · Для этой учетной записи пока недоступна конфигурация WireGuard. · Конфигурация WireGuard

</details>

<a id="panel-template-97"></a>
<details>
<summary>modals/xray_balancer_modal.html</summary>

[web/html/modals/xray_balancer_modal.html](web/html/modals/xray_balancer_modal.html)

Закрыть · Резервный вариант · Наименьшая нагрузка · Наименьший пинг · Случайный · Круговая система · Селекторы · Стратегия · Переключение при сбое · Резервные исходящие подключения · Используется основное подключение, пока оно доступно. При сбое выбирается доступное резервное подключение с наименьшей задержкой. · Основное исходящее подключение · Переключение шлюза · Обычных проверок за цикл · Аварийные подключения · Аварийных проверок за цикл · Интервал аварийных проверок · Интервал обычных проверок · Порог задержки (мс) · Минуты · Секунды · Резервные подключения по порядку · Тег · Уникальный тег · Да

</details>

<a id="panel-template-98"></a>
<details>
<summary>modals/xray_dns_modal.html</summary>

[web/html/modals/xray_dns_modal.html](web/html/modals/xray_dns_modal.html)

Закрыть · Подтвердить · Порт · Последний запрос · Пропустить резервный вариант · Отключить кэш · Домены · Ожидаемые IP · Стратегия запроса · Неожидаемые IP · Адрес

</details>

<a id="panel-template-99"></a>
<details>
<summary>modals/xray_fakedns_modal.html</summary>

[web/html/modals/xray_fakedns_modal.html](web/html/modals/xray_fakedns_modal.html)

Закрыть · Подтвердить · Подсеть пула IP · Размер пула

</details>

<a id="panel-template-100"></a>
<details>
<summary>modals/xray_outbound_modal.html</summary>

[web/html/modals/xray_outbound_modal.html](web/html/modals/xray_outbound_modal.html)

Закрыть · Предварительный общий ключ IPsec · Ссылка успешно импортирована... · Неправильная ссылка! · Объект XHTTP должен быть объектом JSON. · Повторное подключение · подключено · Группа аутентификации · Режим аутентификации · Аутентификация PPP · Установить все четыре заголовка или не устанавливать ни одного: они заменяют четыре типа пакетов вместе, поэтому частичный набор разрушает половину из них. · Сертификат CA · Путь сертификата CA · Сертификат клиента · Путь сертификата клиента · Опустить вниз · Адрес · Дополнительные директивы · Директивы добавлены дословно. Никогда не вставляйте сюда встроенный ключ, блок tls-auth или tls-crypt: это поле не рассматривается как секретное, поэтому его может прочитать любой, кто может перечислить исходящие соединения. Используйте поля выше. · инкапсуляция FOU · Порт FOU · Версия IKE · Импортировано в форму. Ничего не сохраняется, пока вы не подтвердите. · Этот файл пуст. · Ключи, для которых в туннельной форме нет полей, опущены: · нет в файле, поэтому сохраненное значение сохраняется: · не конфигурация WireGuard: ожидается раздел или пара ключ = значение в строке. · Не является конфигурацией WireGuard: она не содержит ни [Interface] PrivateKey, ни [Peer] PublicKey. · Не удалось прочитать этот файл. · Пропустить проверку сертификата · IPsec · IPsec Локальный идентификатор · IPsec Предварительный общий ключ · Ключом является переключатель: оставьте его пустым для простого туннеля без IPsec. · IPsec Удаленный идентификатор · оставьте поле пустым, чтобы сохранить сохраненный секрет. · Поддержание активности (секунды) · Ключ клиента · Путь к ключу клиента · Пароль ключа клиента · Локальный адрес · локальный идентификатор · MPPE-шифрование · PPTP без MPPE представляет собой туннель с открытым текстом. Это также единственная настройка, в которой работают PAP или CHAP, поскольку ключи MPPE поступают из обмена MS-CHAP. · Для этой сборки нет драйвера. · отключить DTLS (только TLS) · Клиентский протокол · Пароль · Адрес однорангового туннеля · Открытый ключ узла · Порт · общий ключ · Приватный ключ · Профиль OpenVPN (.ovpn) · Транспорт · HTTP Прокси · Требовать EKU сертификата сервера · Удаленный выбор трафика · Адрес сервера · PIN-код сертификата сервера · Ожидаемый идентификатор сервера · SOCKS5 Прокси · Подключитесь к VPN-серверу через этот прокси. Проксируется только внешнее соединение; выходной адрес остается адресом VPN. Профилю UDP нужен прокси, чтобы разрешить UDP ASSOCIATE — если это не так, используйте профиль TCP провайдера. · Пароль прокси-сервера · Прокси-порт · Имя пользователя прокси · ключ tls-auth · ключ tls-crypt · Сертификаты из файлов · Секрет TOTP · Адрес туннеля · Поднять вверх · Имя пользователя · будет удалено при сохранении. · Да

</details>

<a id="panel-template-101"></a>
<details>
<summary>modals/xray_reverse_modal.html</summary>

[web/html/modals/xray_reverse_modal.html](web/html/modals/xray_reverse_modal.html)

Закрыть · Мост · Домен · Соединение · Портал · Тег · Тип · Входящее подключение · Исходящее подключение · Да

</details>

<a id="panel-template-102"></a>
<details>
<summary>modals/xray_rule_modal.html</summary>

[web/html/modals/xray_rule_modal.html](web/html/modals/xray_rule_modal.html)

Закрыть · логин · Сеть · Порт · Имя · Значение · Атрибуты · Балансировочный тег · например адрес электронной почты · Входящие теги · Исходящий тег · Исходные IP-адреса · Исходный порт · VLESS Маршрут · Невозможно одновременно использовать balancerTag и outboundTag. При одновременном использовании будет работать только outboundTag. · Домен · Элементы, разделённые запятыми · Протокол · Да

</details>

<a id="panel-template-103"></a>
<details>
<summary>nodes.html</summary>

[web/html/nodes.html](web/html/nodes.html)

Отмена · Подтвердить · Удалить · Изменить · Включить · Переопределено · Сохранить это переопределение, перезаписать файл и перезапустить ядро сейчас? · Для завершения настройки требуется перезагрузка. · это ядро не включает модули PPP/L2TP, необходимые L2TP и PPTP. Программа установки установила ядро, которое это делает, и установило его в качестве загрузочного по умолчанию. Linux загружает только новые модули после новой загрузки, поэтому для завершения требуется одна перезагрузка. · Показать журнал шагов · Добавить узел · общедоступный домен или IP-адрес узла. · Обновите агент узла, чтобы включить элементы управления во время выполнения и редактирование конфигурации. · Изменения применяются к выбранному узлу. Полная замена файла перекрывает автоматически созданные настройки; при добавлении пользователей может потребоваться сброс замены. Остановка VPN-служб сохраняет подключение агента управления. · Настройки ядра · Команда скопирована. · команда копирования · выберите только те ядра, которые необходимы на этом узле. Xray устанавливается как зависимость маршрутизации/учета, когда это необходимо ядру VPN. Требуемым пакетам ядра может потребоваться доступ к сети. · Управление ядрами · Удалить этот узел? Сначала удалите его входящие. · ни один узел не подключен. · Ошибка · Добавьте узел, запустите команду его установки на удаленном сервере, затем установите сюда необходимые ядра. Назначьте входящие подключения этому узлу и добавьте их в ту же учетную запись клиента. · откройте центральную панель с помощью HTTPS перед подключением узлов. Для частного сертификата используйте опцию CA-файла установщика. · установлено, входящих подключений нет. · команда установки узла. · Ошибка установки · установить выбранные ядра. · Установленные ядра · Установка · Название местоположения. · Германия / Франкфурт · Для этого ядра пока не существует входящего файла или файла конфигурации. Сначала создайте входящий. · Не установлен · Отключено/выключено · подключено · Запустите эту команду от имени пользователя root на удаленном сервере. Срок действия одноразового кода сопряжения истекает через 15 минут. Ядро VPN не установлено, пока вы не запросите его здесь. · Ожидание получения узлом запроса. · Зависимость ядра требует перезагрузки этого узла вручную. · Переподключить · Перезапустить · Запущен · Сохранить и применить · Выбрать всё · выберите и скопируйте команду · Общие зависимости могут обслуживать другие ядра. Остановите зависимые ядра перед остановкой общей зависимости; удалите зависимые ядра перед удалением Xray. RADIUS и SSH встроены в агент: удаление отключает их функцию. · Начать · Остановить · остановлено · Узлы и локации · Удалить ядро · Удалить это ядро? Его входящие данные, пользователи и счетчики будут сохранены; затронутые VPN-соединения будут остановлены. · Сбросить

</details>

<a id="panel-template-104"></a>
<details>
<summary>resellers.html</summary>

[web/html/resellers.html](web/html/resellers.html)

Отмена · Закрыть · Подтвердить · Удалить · Отключено · Изменить · Включено · Загрузка... · Нет данных. · Ожидает настройки · Требовать двухфакторную аутентификацию · Переместить эту учётную запись и её клиентов в корзину? Настройки, лимиты и сроки действия сохранятся. · Двухфакторная аутентификация · Группы · Аккаунты · Добавить реселлера · Разрешить дашборд · Обзор управления · Доступно · Удалить реселлера · Удалите реселлера и удалите его учетные записи. · Удалить этого реселлера? Это действие нельзя отменить. · это затронет учетные записи. Выбирайте, что с ними делать: · Удалите реселлера, сохраните учетные записи. · Аккаунты продолжают работать и переходят к администратору. Они перестают учитывать баланс любого реселлера. · Изменить реселлера · Пополнить · Объём (ГБ) · Добавьте ГБ на баланс этого реселлера. Сумма сразу попадает в доступный ему для продажи трафик. · Пополнение баланса трафика · Реселлеры · Безлимит · Израсходовано · Имя пользователя · Добавить роль · Удалить эту неиспользуемую роль? · Ролей пока нет. Сначала добавьте роль. · Роли реселлеров

</details>

<a id="panel-template-105"></a>
<details>
<summary>security.html</summary>

[web/html/security.html](web/html/security.html)

Отключено · Изменить · Включено · Требовать двухфакторную аутентификацию · Администратор требует двухфакторную аутентификацию. Настройте её перед использованием панели. Пока она обязательна, отключить её нельзя. · Откройте Telegram и подтвердите подключение · Отключить · Создать ссылку для Telegram · Не подключён · Telegram · Безопасность аккаунта · Копировать ссылку для подключения · Конфигурация сохранена · Telegram-Бот · Текущий пароль · Новый пароль · Двухфакторная аутентификация · Добавляет дополнительный уровень аутентификации для повышения безопасности. · Отключить двухфакторную аутентификацию · Введите код из приложения, чтобы отключить двухфакторную аутентификацию. · Включить двухфакторную аутентификацию · Реклама бренда · Название бренда · Связаться с поддержкой · Сохранить · 🔄 Обновить · Код 2FA

</details>

<a id="panel-template-106"></a>
<details>
<summary>settings/panel/general.html</summary>

[web/html/settings/panel/general.html](web/html/settings/panel/general.html)

Автоматическое создание клиентов · Автоматическое удаление клиентов · через запятую; по умолчанию: правда, 1, да, включено · строка, подобная cron, например. @every 1m · Срок действия по умолчанию (дни) · Предел по умолчанию IP · Итого по умолчанию (GB) · Включить синхронизацию LDAP · Включить, если атрибут означает отключенное (например, shadowInactive) · Общий атрибут флага (необязательно) · Если установлено, переопределяет флаг VLESS; например shadowInactive · Входящие теги · Инвертировать флаг · LDAP Хост · LDAP Порт · Входных границ не найдено. Пожалуйста, создайте его в Inbounds. · Выберите входящие подключения для управления (автоматическое создание /delete) · Расписание синхронизации · Истинные ценности · Используйте TLS (LDAPS) · Атрибут пользователя (имя пользователя/email) · Пользовательский фильтр · Атрибут флага VLESS · Название бренда · Отображается на странице входа, в панели и в заголовке браузера. Оставьте пустым для имени по умолчанию. · Сертификаты · Дата и время · Тип календаря · Запланированные задачи будут выполняться в соответствии с этим календарем. · Задержка уведомления об истечении сессии · Получение уведомления об истечении срока действия сессии до достижения порогового значения (значение: день) · Внешний трафик · Информация о внешнем трафике · Информировать внешний API о каждом обновлении трафика · URI информации о внешнем трафике · Обновления трафика отправляются на этот URI · Язык интерфейса · Уведомления · Размер нумерации страниц · Определить размер страницы для таблицы подключений. Установите 0, чтобы отключить · Домен панели · Оставьте пустым для подключения с любых доменов и IP. · IP-адрес для управления панелью · Оставьте пустым для подключения с любого IP · Порт панели · Порт, на котором работает панель · Корневой путь URL адреса панели · Должен начинаться с '/' и заканчиваться '/' · Путь к файлу приватного ключа сертификата панели · Введите полный путь, начинающийся с '/' · Путь к файлу публичного ключа сертификата панели · Модель примечания и символ разделения · Пример примечания · Продолжительность сессии · Продолжительность сессии в системе (значение: минута) · Часовой пояс · Запланированные задачи выполняются в соответствии со временем в этом часовом поясе · Порог трафика для уведомления · Получение уведомления об исчерпании трафика до достижения порога (значение: ГБ) · Основные настройки · Пароль

</details>

<a id="panel-template-107"></a>
<details>
<summary>settings/panel/security.html</summary>

[web/html/settings/panel/security.html](web/html/settings/panel/security.html)

Подтвердить · Текущий пароль · Новый пароль · Новый логин · Текущий логин · Учетные данные администратора · Двухфакторная аутентификация · Включить 2FA · Добавляет дополнительный уровень аутентификации для повышения безопасности.

</details>

<a id="panel-template-108"></a>
<details>
<summary>settings/panel/service.html</summary>

[web/html/settings/panel/service.html](web/html/settings/panel/service.html)

Запущен · остановлено · Применить · Автообновление · Запуск при загрузке · включите службу, чтобы панель запускалась автоматически после перезагрузки. · установлено · Статус обслуживания · Прямая трансляция статуса systemctl и журнала устройства. · загрузить по умолчанию · Имя службы. · имя модуля systemd для панели (без .service). По умолчанию: vpn-ui. · Статуса пока нет. · на этом хосте нет systemctl (не системы systemd), поэтому здесь нельзя управлять службой. · при загрузке · Запустить сейчас · Немедленно запустите службу. Если панель в настоящее время работает вручную на том же порту, сначала остановите этот экземпляр (или перезагрузите его), чтобы служба могла взять на себя управление. · Статус · Текущее состояние устройства. · Файл сервисного модуля. · модуль systemd, записанный в /etc/systemd/system/&lt;name&gt;.service. Измените, если вам нужны пользовательские параметры, затем нажмите «Применить». · Служба Systemd

</details>

<a id="panel-template-109"></a>
<details>
<summary>settings/panel/ssl.html</summary>

[web/html/settings/panel/ssl.html](web/html/settings/panel/ssl.html)

Отмена · Эти службы читают сертификат только при запуске, поэтому подхватить новый могут лишь перезапуском. Если выключено, они продолжат отдавать прежний сертификат до своего следующего перезапуска. · Прежде чем расходовать попытку · API-токен Cloudflare · Нужны права Zone:DNS:Edit на эту зону и Zone:Zone:Read. Токен передаётся в acme.sh через переменные окружения, не сохраняется в настройках и никогда не возвращается на эту страницу. · (только конечный, без издателя) · Автопродление · Кем выдан · Осталось · Имя · Метка · Копировать · Удалить этот сертификат · Управляется вне этой панели · Получить SSL · Введите адрес, по которому пользователи обращаются к этому серверу. Мы сами определим, как подтвердить права на него, и сообщим об этом до обращения к Let's Encrypt. · По умолчанию · Какой ключ будет у следующего сертификата. Он задаётся при выпуске и после этого не меняется: для другого ключа придётся получить новый сертификат. · Закрытый ключ не соответствует сертификату · При продлении сохраняется тот ключ, с которым сертификат был выпущен, поэтому выбор влияет только на новые сертификаты. · Ваша собственная метка для этого сертификата. Она показывается рядом с именами, которые он покрывает, и никогда вместо них. · Сервер доступен по обычному HTTP, поэтому браузеры выдают предупреждение. Введите адрес, по которому к нему обращаются, и мы получим бесплатный сертификат от Let's Encrypt. · Сертификата пока нет · Продлить · Самоподписанный · Тестовый сертификат, ему никто не доверяет · Панель · Подписки · Покрывается только один уровень: app.example.com попадает под него, а api.app.example.com уже нет. · Права на wildcard подтверждаются только DNS-записью, поэтому нужен API-токен Cloudflare. Через порт 80 это сделать нельзя. · О wildcard-сертификатах · Токену нужны права Zone:DNS:Edit на эту зону и Zone:Zone:Read, а сама зона должна быть активна в Cloudflare, то есть её NS-серверы должны указывать туда.

</details>

<a id="panel-template-110"></a>
<details>
<summary>settings/panel/subscription/general.html</summary>

[web/html/settings/panel/subscription/general.html](web/html/settings/panel/subscription/general.html)

Подписка Clash / Mihomo · Включите прямые подписки Clash и Mihomo YAML. · Подписка JSON · Сертификаты · Информация · Интервалы · Объявление · Текст объявления, отображаемый в VPN-клиенте · Путь к файлу публичного ключа сертификата подписки · Введите полный путь, начинающийся с '/' · Домен прослушивания · Оставьте пустым по умолчанию, чтобы слушать все домены и IP-адреса · Включить подписку · Функция подписки с отдельной конфигурацией · Включить маршрутизацию · Глобальная настройка для включения маршрутизации в VPN-клиенте. (Только для Happ) · Шифровать конфиги · Шифровать возвращенные конфиги в подписке · Включить/отключить JSON-эндпоинт подписки независимо. · Путь к файлу приватного ключа сертификата подписки · Прослушивание IP · Оставьте пустым по умолчанию, чтобы отслеживать все IP-адреса · Корневой путь URL-адреса подписки · Должен начинаться с '/' и заканчиваться на '/' · Порт подписки · Номер порта для обслуживания службы подписки не должен использоваться на сервере · URL профиля · Ссылка на ваш сайт, отображаемая в VPN-клиенте · Правила маршрутизации · Глобальные правила маршрутизации для VPN-клиента. (Только для Happ) · Показать информацию об использовании · Отображать остаток трафика и дату окончания после имени конфигурации · URL поддержки · Ссылка на техническую поддержку, отображаемая в VPN-клиенте · Заголовок подписки · Название подписки, которое видит клиент в VPN-клиенте · URI обратного прокси · Изменить базовый URI URL-адреса подписки для использования за прокси-серверами · Интервалы обновления подписки · Интервал между обновлениями в клиентском приложении (в часах) · Расширенный шаблон · Основное · Основные настройки

</details>

<a id="panel-template-111"></a>
<details>
<summary>settings/panel/subscription/json.html</summary>

[web/html/settings/panel/subscription/json.html](web/html/settings/panel/subscription/json.html)

Тип · Интервал · Добавить шум · Параллелизм · Задержка (мс) · Длина · Шумы · Пакет · Пакеты · Удалить · xudp параллелизм · Прямое подключение · Устанавливает прямые соединения с доменами или IP-адресами определённой страны. · Фрагментация · Включить фрагментацию TLS-хэндшейка · Настройки фрагментации · Мультиплексор · Передача нескольких независимых потоков данных в одном соединении. · Настройки Mux · Включить Noises. · Корневой путь URL-адреса подписки · Должен начинаться с '/' и заканчиваться на '/' · URI обратного прокси · Изменить базовый URI URL-адреса подписки для использования за прокси-серверами · Прямые домены · Прямые IP-адреса · Основные настройки

</details>

<a id="panel-template-112"></a>
<details>
<summary>settings/panel/subscription/subpage.html</summary>

[web/html/settings/panel/subscription/subpage.html](web/html/settings/panel/subscription/subpage.html)

Копировать · Скорость снижена · Скачивание после порога · Порог ещё не достигнут · Порог трафика · Добросовестное использование · Отправка после порога · Хост · Был(а) в сети · Настройки · Скачать приложения для подписки · Учётные данные · Параметры подключения к нативным VPN · Автопродление · Лимит автоматических продлений · Выполнено продлений · Срок пакета (дни) · Порт · Язык интерфейса · Подписка · Пароль · Остаток · Активна · Файлы конфигурации · Загружено · Срок действия · Неактивна · Бессрочно · Статус · ID подписки · Информация о подписке · Общий лимит · Неограниченно · Отправлено · Использование · Имя пользователя

</details>

<a id="panel-template-113"></a>
<details>
<summary>settings/panel/telegram.html</summary>

[web/html/settings/panel/telegram.html](web/html/settings/panel/telegram.html)

Отчёты о доставке сообщений · Создать ссылку для Telegram · Массовая рассылка · Отправка отдельных сообщений · Права доступа · Уведомления · Прокси и сервер · API-сервер Telegram · Используемый API-сервер Telegram. Оставьте пустым, чтобы использовать сервер по умолчанию. · Включить Telegram бота · Доступ к функциям панели через Telegram-бота · Язык Telegram-бота · User ID администратора бота · Один или несколько User ID администратора(-ов) Telegram-бота. Для получения User ID используйте @userinfobot или команду '/id' в боте. · Частота уведомлений для администраторов от бота · Укажите интервал уведомлений в формате Crontab · Исходящее подключение Xray · Прокси-сервер Socks5 · Подключайтесь к Telegram через прокси SOCKS5 или выбранное исходящее подключение Xray. После сохранения перезапустите панель. · Расширенные настройки crontab · Ежедневно в полночь · Указать время на каждый день (часовой пояс панели) · Каждый час · Первого числа каждого месяца в 00:00 · Каждые 6 часов · Каждые 12 часов · Каждое воскресенье в 00:00 · Токен Telegram бота · Необходимо получить токен у менеджера ботов Telegram @botfather · Реклама бренда · Название бренда · Предупреждение об оставшемся сроке (дней) · Резервное копирование базы данных · Отправлять уведомление с файлом резервной копии базы данных · Порог нагрузки на ЦП для уведомления · Уведомление администраторов в Telegram, если нагрузка на ЦП превышает этот порог (значение: %) · Уведомление о входе · Отображает имя пользователя, IP-адрес и время, когда кто-то пытается войти в вашу панель. · Предупреждение об остатке трафика (ГБ) · Связаться с поддержкой · Имя пользователя Telegram для связи с клиентами. Оставьте поле пустым, чтобы скрыть его в сообщениях. · Основные настройки

</details>

<a id="panel-template-114"></a>
<details>
<summary>settings/xray/advanced.html</summary>

[web/html/settings/xray/advanced.html](web/html/settings/xray/advanced.html)

Входящие подключения · Исходящие подключения · Маршрутизация · Шаблон конфигурации Xray · На основе шаблона создаётся конфигурационный файл Xray. · Все · Итоговая конфигурация узла · Рабочая конфигурация с входящими подключениями узла доступна только для чтения. Изменяйте настройки через шаблон и формы входящих подключений. · Рабочий файл недоступен или превышает лимит отображения. Обновите агент узла и перезагрузите страницу после запуска Xray.

</details>

<a id="panel-template-115"></a>
<details>
<summary>settings/xray/balancers.html</summary>

[web/html/settings/xray/balancers.html](web/html/settings/xray/balancers.html)

Подтвердить · Удалить · Изменить · Нет добавленных балансировщиков. · Взрывная обсерватория · Наименьшая нагрузка · Наименьший пинг · обсерватория · Случайный · Круговая система · Создать балансировщик · Переключение при сбое · Переключение шлюза · Сбросить

</details>

<a id="panel-template-116"></a>
<details>
<summary>settings/xray/basics.html</summary>

[web/html/settings/xray/basics.html](web/html/settings/xray/basics.html)

Пустой · Восстановить настройки по умолчанию · Настройка стратегии протокола Freedom · Установка стратегии вывода сети в протоколе Freedom · Настройка маршрутизации доменов · Установка общей стратегии маршрутизации разрешения DNS · Заблокировать BitTorrent · Логи доступа · Путь к файлу журнала доступа. Специальное значение «none» отключает логи доступа. · Базовые соединения · Настройте, чтобы клиенты не имели доступа к определенным протоколам · Эти параметры будут блокировать трафик в зависимости от страны назначения. · Заблокированные домены · Заблокированные IP-адреса · Прямое соединение означает, что определенный трафик не будет перенаправлен через другой сервер. · Прямые домены · Прямые IP-адреса · Логи DNS · Включить логи запросов DNS · Логи ошибок · Путь к файлу логов ошибок. Специальное значение «none» отключает логи ошибок. · Основные настройки · Эти параметры описывают общие настройки · Правила IPv4 · Эти параметры позволят клиентам маршрутизироваться к целевым доменам только через IPv4 · Логи · Логи могут замедлять работу сервера. Включайте только нужные вам виды логов при необходимости! · Уровень логов · Уровень журнала для журналов ошибок, указывающий информацию, которую необходимо записать. · Маскировка адреса · При активации реальный IP-адрес заменяется на маскировочный в логах. · Маршрутизация NordVPN · NordVPN · URL для теста исходящего · URL для проверки подключения исходящего · Статистика · Статистика входящего даунлинка · Включает сбор статистики для входящего трафика всех входящих прокси. · Статистика входящего аплинка · Включает сбор статистики для исходящего трафика всех входящих прокси. · Статистика исходящего даунлинка · Включает сбор статистики для входящего трафика всех исходящих прокси. · заблокировано, поскольку исходящий VPN-туннель активен: туннелям нужны эти счетчики, поэтому панель включает оба параметра в создаваемой конфигурации. Счетчики являются глобальными, поэтому учитываются все исходящие сообщения, написанные вручную. Удалите туннели, чтобы вернуть этот параметр. · Статистика исходящего аплинка · Включает сбор статистики для исходящего трафика всех исходящих прокси. · Правила WARP · Эти опции будут направлять трафик в зависимости от конкретного пункта назначения через WARP.

</details>

<a id="panel-template-117"></a>
<details>
<summary>settings/xray/dns.html</summary>

[web/html/settings/xray/dns.html](web/html/settings/xray/dns.html)

Подтвердить · Удалить · Изменить · Нет добавленных DNS-серверов. · Нет добавленных Fake DNS-серверов. · Создать DNS · IP клиента · Используется для уведомления сервера о указанном местоположении IP во время DNS-запросов · Отключить кэш · Отключает кэширование DNS · Отключить резервный DNS · Отключает резервные DNS-запросы · Отключить резервный DNS при совпадении · Отключает резервные DNS-запросы при совпадении списка доменов DNS-сервера · Включить DNS · Включить встроенный DNS-сервер · Включить параллельные запросы · Включить параллельные DNS-запросы к нескольким серверам для более быстрого разрешения · Стратегия запроса · Общая стратегия разрешения доменных имен · Название тега DNS · Этот тег будет доступен как входящий тег в правилах маршрутизации. · Использовать системные Hosts · Использовать файл hosts из установленной системы · Создать Fake DNS · Основные настройки · Сбросить

</details>

<a id="panel-template-118"></a>
<details>
<summary>settings/xray/outbounds.html</summary>

[web/html/settings/xray/outbounds.html](web/html/settings/xray/outbounds.html)

Отмена · Подтвердить · Удалить · Изменить · Сбой · Сброс трафика · Вы уверены, что хотите сбросить трафик? · Исходящие подключения · Создать исходящее подключение · NordVPN · Тест · Для этого исходящего трафика не существует данных: оба переключателя «Статистика исходящей загрузки» и «Статистика скачивания» на вкладке «Основные» отключены, поэтому ядро вообще не подсчитывает исходящие байты. Это не измерение нуля. · Опустить вниз · Поднять вверх · Первый · Сбросить

</details>

<a id="panel-template-119"></a>
<details>
<summary>settings/xray/reverse.html</summary>

[web/html/settings/xray/reverse.html](web/html/settings/xray/reverse.html)

Подтвердить · Удалить · Изменить · Нет добавленных реверс-прокси. · Создать реверс-прокси · Сбросить

</details>

<a id="panel-template-120"></a>
<details>
<summary>settings/xray/routing.html</summary>

[web/html/settings/xray/routing.html](web/html/settings/xray/routing.html)

Удалить · Изменить · Сеть · Порт · Балансировочный тег · Источник IP · Исходный порт · VLESS Маршрут · Домен · Создать правило · Опустить вниз · Первый · Последний · Поднять вверх · Протокол

</details>

<a id="panel-template-121"></a>
<details>
<summary>settings.html</summary>

[web/html/settings.html](web/html/settings.html)

Отмена · Скопировано · Загрузка... · Настройки · Скрыть журнал шагов · Показать журнал шагов · Telegram-Бот · Сохраните изменения и перезапустите панель для их применения. · Панель · Перезапуск панели · Вы уверены, что хотите перезапустить панель? Подтвердите, и перезапуск произойдёт через 3 секунды. Если панель будет недоступна, проверьте лог сервера · Сохранить · Введите код из приложения, чтобы изменить учетные данные администратора. · Изменить учетные данные · Отключить двухфакторную аутентификацию · Введите код из приложения, чтобы отключить двухфакторную аутентификацию. · Включить двухфакторную аутентификацию · Учетная запись · Служба Systemd · Также перезапустить, отключив всех, кто пользуется: · ещё +{n} имён · Ход выполнения · Удалить сертификат {name} и все сохранённые под ним версии? Это необратимо. · Удаляет его и все сохранённые версии. Отклоняется, пока его что-то отдаёт. · Истёк · Получить SSL · Истекает через {days} дн. · Истекает сегодня · Истекает завтра · Действителен ещё {days} дн. · Let's Encrypt выдаёт не более 5 сертификатов за 7 дней для одного и того же набора имён, причём неудачная попытка тоже учитывается. · Меньше и быстрее, чем RSA. Все нынешние клиенты его поддерживают, совсем старые могут не поддерживать. · Кривая крупнее, чем P-256. Медленнее, и её поддерживает меньше клиентов. · Работает со всем, включая старые клиенты Windows, которые используют SSTP и IKEv2. Выбирайте его, если нет причин поступить иначе. · Совместимость та же, что у RSA 2048, но рукопожатия медленнее, а практического выигрыша в безопасности сегодня нет. · Алгоритм ключа · Что произошло · Имя хоста или IP-адрес · Добавить метку · Изменить метку · Всё, что поможет вам его узнать · Метка · Продлить · Продление согласуется с Let's Encrypt и не подпадает ни под какие лимиты, поэтому ничего не расходует. · Продлить сейчас · Сертификат будет заменён тем же способом, которым его выпустили впервые, так что выбирать заново нечего. · Готово · Не получилось · Получаем сертификат · Продлеваем сертификат · Показать журнал · В журнале пока пусто · Готовим клиент сертификатов · Проверяем остаток сертификатов на эту неделю · Проверяем токен Cloudflare · Проверяем часы сервера · Запрашиваем сертификат у Let's Encrypt · Проверяем необходимые компоненты · Смотрим на текущий сертификат · Проверяем недавние попытки · Записываем сертификат на диск · Проверяем, свободен ли порт 80 · Проверяем, что {name} указывает на этот сервер · Проверяем запрошенные имена · Подписки · Новый сертификат уже используется. · Перестать использовать этот сертификат для «{target}»? · После следующего перезапуска этот слушатель вернётся к обычному HTTP, и браузеры будут предупреждать об этом. Сейчас ничего не разрывается. · Добавить также {apex} · Само имя {apex} НЕ покрывается. Wildcard соответствует одной метке, поэтому покрывает app.{apex}, но не {apex}. · {apex} тоже есть в списке, поэтому покрыты и само имя, и его поддомены. · Менеджер SSL · Подписка · Некоторые настройки уязвимы. Рекомендуется усилить защиту для предотвращения атак. · Порт панели по умолчанию небезопасен. Установите нестандартный или случайный порт. · Адрес панели по умолчанию небезопасен. Настройте уникальный и сложный URI. · Подключение к панели не защищено. Установите SSL-сертификат для защиты данных. · URI JSON-подписки по умолчанию небезопасен. Настройте уникальный и сложный адрес. · URI подписки по умолчанию небезопасен. Настройте уникальный и сложный адрес. · Предупреждение системы безопасности · Да · Доверенные устройства

</details>

<a id="panel-template-122"></a>
<details>
<summary>xray.html</summary>

[web/html/xray.html](web/html/xray.html)

Загрузка... · Настройки Xray · Обновить · Клиент · Сеть · Порт · Трафик · (свой) · Ошибка при запуске Xray · Объявления Все · Частные IP-адреса · Маршрут ВЛЕСС · Настройки ядра · Для этого ядра пока не существует входящего файла или файла конфигурации. Сначала создайте входящий. · Отключено/выключено · Ожидание получения узлом запроса. · Узлы и локации · Сохраните изменения и перезапустите панель для их применения. · Балансировщик · Исходящие подключения · Маршрутизация · Расширенный шаблон · Создать балансировщик · Селекторы · Стратегия · Редактировать балансировщик · Перед удалением исключите это подключение из шлюза. · Тег · Основное · Создать DNS · Шаблоны DNS · Домены · Редактировать DNS · Ожидаемые IP · Создать Fake DNS · Редактировать Fake DNS · Подсеть пула IP · Размер пула · Создать исходящее подключение · Создать реверс-прокси · Адрес · Домен · Изменить исходящее подключение · Редактировать реверс-прокси · Реверс-прокси · Тест · Не удалось протестировать исходящее подключение · Тест не пройден · Результат теста · Тест успешен · Не учитывается · Тип · Перезапуск Xray · Создать правило · Пункт назначения · Редактировать правило · Входящее подключение · Информация · Исходящее подключение · Источник · Сохранить · Протокол · Больше не показывать · Соединение не защищено. Не вводите конфиденциальные данные до установки SSL-сертификата. · Предупреждение системы безопасности · Что-то пошло не так · Да

</details>

</details>
