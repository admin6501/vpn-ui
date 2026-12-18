# VPN-UI v1.0.0: primera versión estable

[English](README.md) | [فارسی](README_FA.md) | [العربية](README_AR.md) | [Español](README_ES.md) | [Bahasa Indonesia](README_ID.md) | [日本語](README_JA.md) | [Português (Brasil)](README_PT_BR.md) | [Русский](README_RU.md) | [Türkçe](README_TR.md) | [Українська](README_UK.md) | [Tiếng Việt](README_VI.md) | [简体中文](README_ZH.md) | [繁體中文](README_ZH_TW.md)

[**Referencia de opciones del panel**](#panel-options)

VPN-UI es un panel de gestión de VPN multiprotocolo. **v1.0.0 es la primera versión estable de esta bifurcación.** La fuente, los instaladores y las actualizaciones provienen de [admin6501/vpn-ui](https://github.com/admin6501/vpn-ui), basado en [Sir-MmD/vpn-ui](https://github.com/Sir-MmD/vpn-ui) y [3X-UI](https://github.com/MHSanaei/3x-ui).

## Trece idiomas

El panel, la página del navegador de suscripción, el bot integrado de Telegram y los controles de interfaz de usuario compartidos admiten inglés, persa, árabe, español, indonesio, japonés, portugués brasileño, ruso, turco, ucraniano, vietnamita, chino simplificado y chino tradicional. Elija el idioma web en el selector de idiomas; configure el idioma del bot en la configuración de Telegram. El bot usa el idioma configurado, no una preferencia automática separada para cada chat de Telegram.

Las solicitudes web mantienen su propio idioma, incluidas las solicitudes simultáneas de panel y suscripción. Las variantes regionales se resuelven en configuraciones regionales admitidas. Los diálogos, calendarios y paginación utilizan el idioma seleccionado. Los identificadores de protocolo, las claves de configuración, los nombres de comandos y los resultados de diagnóstico conservan su sintaxis original. Los instaladores de terminales utilizan el inglés; el asistente de migración ofrece persa e inglés. Consulte [docs/TRANSLACIONES.md](#guide-docs-translations-md).

## Protocolos y núcleos

| Tiempo de ejecución | Protocolos e implementaciones |
| --- | --- |
| Rayos X incluidos | VLESS, VMess, Trojan, Shadowsocks, Hysteria2, AnyTLS, TUIC, NaiveProxy, WireGuard |
| Backends VPN portátiles | OpenVPN (TCP/UDP), OpenConnect (ocserv), L2TP, PPTP, SSTP e IKEv2 |
| Túneles de núcleo | WireGuard (`wg-c`), AmneziaWG (`awg`) y GRE, con IPsec o FOU opcional cuando sea compatible |
| Relés incorporados | Proxy MTProto y proxy SSH con autenticación por cuenta |

IPsec se puede seleccionar en la instalación principal y también es una dependencia compartida de L2TP/IKEv2. Las dependencias necesarias se conservan mientras otro núcleo instalado las necesita. Kernel WireGuard y Xray WireGuard nativo son implementaciones diferentes. La función SSH incorporada reenvía el tráfico VPN; no proporciona un shell raíz.

Los binarios completos incluyen backends portátiles, el núcleo Xray parcheado, un cliente ACME y seis archivos de geodatos: base, geoip/geosite de Irán y Rusia. Los paquetes del sistema operativo, los módulos del kernel, los encabezados del kernel y DKMS siguen siendo requisitos del host. La página Núcleos muestra el progreso de la instalación, los requisitos previos que faltan y el estado real del servicio. El GRE simple no está cifrado a menos que IPsec esté habilitado; PPTP es un protocolo heredado. Consulte [docs/ARCHITECTURE.md](#guide-docs-architecture-md).

## Usuarios, grupos y suscripciones

Administre clientes en **Usuarios**, infraestructura en **Entradas** y asignaciones entrantes reutilizables en **Grupos**. Una cuenta puede utilizar varias entradas y ubicaciones compatibles con una cuota y suscripción compartidas. Los cambios de grupo actualizan las asignaciones sin reemplazar las credenciales de la cuenta. Los cambios de membresía individuales y el cambio de cuenta global permanecen separados.

Los límites de tráfico se almacenan en bytes a pesar del nombre del campo API `totalGB`. Una cuenta con límite de tráfico cero tiene tráfico ilimitado; una expiración de cero significa tiempo ilimitado. Los planes de inicio retrasado comienzan con el primer uso. Los totales de descripción general cuentan cuentas únicas, no un usuario por cada membresía. Compartir una ID de suscripción entre distintas cuentas publica sus configuraciones juntas; no fusiona sus identidades ni convierte sus límites separados en una cuota de cuenta compartida.

El núcleo incluido atribuye nuevo uso a su fuente entrante. La información de la cuenta muestra las acciones medidas y cualquier resto histórico no atribuido por separado. La actualización preserva el uso existente; Los registros antiguos de solo cuenta no pueden recrear una división histórica. Los puntos finales de proxy externo se utilizan de manera consistente en las exportaciones de cuentas/configuraciones. Los perfiles de OpenVPN y los archivos de pares de WireGuard se pueden descargar desde sus vistas de configuración correspondientes.

### Renovar, restablecer el tráfico y congelar

**Usuarios → el menú de tres puntos del cliente → Renovar** borra la carga/descarga actual entre sus membresías, inicia la duración completa del paquete a partir de ahora y habilita la cuenta. Se admiten planes de solo tráfico, solo de tiempo, combinados y totalmente ilimitados. La cuota, la contraseña, el UUID, el ID de suscripción, las claves de dispositivo, las direcciones de pares y el acceso entrante permanecen sin cambios. Las duraciones heredadas desconocidas solicitan el número de días una vez y lo recuerdan.

**Restablecer tráfico** borra el uso actual sin reiniciar la caducidad ni habilitar una cuenta deshabilitada manualmente. **Congelar** detiene los días restantes; la descongelación restaura el resto. En su lugar, la renovación utiliza la duración completa del paquete registrado. Se conservan la contabilidad de por vida y los contadores de nodos acumulativos. Aún se aplican límites representativos y membresías para discapacitados. Consulte [docs/CLIENT-RENEWAL.md](#guide-docs-client-renewal-md) y [docs/PANEL-GUIDE.md](#guide-docs-panel-guide-md).

### Límites de velocidad y acceso

Las anulaciones de descarga/carga aceptan KB/s, MB/s o Mbps. Vacío hereda la configuración de entrada; cero significa ilimitado en esa dirección. El almacenamiento utiliza KB/s de 1024 bytes, mientras que Mbps significa megabits decimales. Los MB/s de la interfaz de usuario utilizan 1024 bytes: **3 MB/s = 24 Mib/s ≈ 25.17 Mbps**. Los valores de velocidad se redondean a al menos 1 KB/s cuando son positivos.

Los límites de IP de origen cuentan las direcciones visibles, no los dispositivos físicos detrás de una NAT. Los límites de sesión y de pares dependen del protocolo. WireGuard/AmneziaWG emiten configuraciones de dispositivos independientes. Los límites admitidos se muestran en cada formulario; Los límites de sesión de nodo/IP son locales para cada nodo.

## Administradores y representantes

El administrador inicial es el propietario del panel protegido. Los roles de administrador y las concesiones personalizadas determinan las operaciones; Las asignaciones grupales/entrantes determinan su alcance. La base de datos sensible al propietario, la autenticación y las operaciones ejecutables mantienen una protección separada. Una concesión explícita de configuración del panel abre su página de configuración permitida completa, incluidos Telegram, LDAP, certificados y configuraciones de servicio.

Las nuevas cuentas representativas utilizan contabilidad basada en el consumo y roles de ámbito. Las cuentas prepagas existentes conservan sus propias reglas de facturación. Las concesiones de actualización, eliminación y restablecimiento de uso son independientes. La renovación manual requiere permisos de actualización y restablecimiento con un alcance más limitado. La transferencia de propiedad conserva las credenciales del cliente y está restringida a propietarios elegibles. Un representante cuya asignación se agote permanece sujeto a la política de desconexión configurada.

Cada cuenta que haya iniciado sesión puede administrar su propio autenticador en **Seguridad de la cuenta**. La inscripción requiere la contraseña actual y un código válido de un solo uso. Los gerentes pueden exigir inscripción de dos factores para los representantes; La inscripción pendiente solo permite la seguridad de la cuenta y el cierre de sesión. Los secretos y los enlaces de suscripción deben tratarse como credenciales.

## Nodos de múltiples ubicaciones

Un panel central administra agentes de ubicación dedicados a través de HTTPS saliente verificado. Un nodo está emparejado con un panel. Instale el agente en un servidor de ubicación independiente y luego seleccione los núcleos necesarios en el cuadro de diálogo Núcleos del nodo; La instalación inicial del agente no activa ningún núcleo VPN. Delegue la gestión de nodos con **Administrar nodos y ubicaciones**. Los representantes no pueden obtener esta subvención de infraestructura.

El sondeo de agentes y la página de nodos visible se actualizan cada segundo. Los diagnósticos del host se actualizan por separado, normalmente cada cinco segundos. Las instantáneas sin cambios evitan reescribir las tablas de clientes; La configuración modificada reconcilia los núcleos afectados. La instalación/eliminación principal, los controles de tiempo de ejecución y las ediciones de configuración muestran un progreso y reconocimientos persistentes.

Las cuentas conservan una cuota central y una suscripción en todas las ubicaciones. Los informes acumulativos aceptados no se facturan dos veces. Los cambios se propagan de forma asincrónica; El tráfico en vuelo y las ubicaciones simultáneas pueden superar brevemente una cuota. Los datos del nodo en línea quedan obsoletos después de 35 segundos. La pérdida de la concesión de administración durante 90 segundos detiene el plano de datos VPN mientras se retienen los contadores; una nueva instantánea válida restaura el servicio. Consulte [docs/NODES.md](#guide-docs-nodes-md) y [docs/NODES.fa.md](#guide-docs-nodes-md).

## Requisitos del sistema

Se requiere Linux amd64 (x86-64) o arm64 (aarch64), acceso root, Bash y un sistema systemd en ejecución. Ubuntu 24.04 y Debian 12/13 son objetivos de implementación recomendados. Los privilegios de red del host y los módulos específicos del protocolo siguen siendo necesarios. Una instalación exitosa del panel no certifica todos los protocolos en cada distribución, kernel o VPS. Consulte [table.md](#guide-table-md).

El directorio de instalación estándar es `/opt/vpn-ui`. El ejecutable instalado mantiene el nombre de compatibilidad `/opt/vpn-ui/vpn-ui-amd64` en ambas arquitecturas. Los nombres de archivos principales incluidos siguen su arquitectura real. El nodo utiliza `/opt/vpn-ui-node` y su propio servicio systemd.

## Instalar o actualizar en línea

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/deploy.sh -o deploy.sh
sudo bash deploy.sh
```

El mismo comando actualiza una instalación estándar existente conservando su base de datos y su configuración de inicio de sesión. Primero haz una copia de seguridad. Las instalaciones nuevas imprimen credenciales, puertos y rutas web aleatorios. Abra la URL exacta con el esquema HTTP/HTTPS impreso y reemplace una dirección de escucha como `0.0.0.0` con la dirección accesible del servidor. Las instalaciones nuevas utilizan HTTP hasta que se configura TLS.

Para un nodo emparejado existente, descargue y ejecute su instalador; elija instalar/actualizar en el menú. Se conservan los emparejamientos y contadores existentes:

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/install-node.sh -o install-node.sh
sudo bash install-node.sh
```

Un nuevo nodo debe utilizar el comando de emparejamiento generado en el panel central. El menú del nodo también proporciona estado, inicio, parada, reinicio, registros recientes y eliminación confirmada. `--install` mantiene la ruta de actualización directa sin menú. Consulte [management-cli-plan.md](#guide-management-cli-plan-md).

## Instalación y actualización sin conexión

Descargue el binario que coincide con la arquitectura, `install-offline.sh` y `SHA256SUMS` de la [versión estable](https://github.com/admin6501/vpn-ui/releases/tag/v1.0.0). Transfiérelos juntos y verifique los archivos disponibles antes de la instalación:

```bash
sha256sum --ignore-missing -c SHA256SUMS
sudo bash install-offline.sh ./vpn-ui-amd64
# ARM64: sudo bash install-offline.sh ./vpn-ui-arm64
```

La pregunta de requisito previo apto opcional tiene por defecto **No**, incluido el EOF. No mantiene la instalación del panel local; Sí, requiere repositorios aptos accesibles. Se informan fallas de apt y la instalación local continúa. Preinstale o transfiera los paquetes del sistema operativo y los módulos del kernel necesarios por separado. Las actualizaciones conservan la base de datos, las credenciales y la configuración de TLS y mantienen copias de seguridad privadas.

El instalador registra `VPNUI_OFFLINE=1`, deshabilitando las descargas automáticas de paquetes, la búsqueda de IP pública y las actualizaciones de geodatos. El tráfico VPN todavía funciona; Las actualizaciones manuales, la emisión/renovación WARP y ACME aún necesitan Internet. Para la instalación del nodo fuera de línea, utilice el binario del nodo coincidente y `install-node.sh` con sus opciones de emparejamiento. Consulte [docs/OFFLINE-INSTALL.md](#guide-docs-offline-install-md).

## Migración de respaldo de PasarGuard

Primero instale un panel de destino compatible. Sus cuentas VPN y sus entradas deben estar vacías; Se conservan las configuraciones web/TLS del panel existente. Ejecutar:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/migration/install.sh)
```

Elija persa o inglés y proporcione la ruta ZIP de respaldo absoluta. El paquete de migración contiene scripts y configuración, no otro panel binario. Se requieren Python 3 y descomprimir. Para la conversión sin conexión, transfiera y extraiga `vpn-ui-auto-migration.zip`, luego ejecute su `migrate.sh` directamente con la ruta de respaldo.

Se importan las identidades de cuentas admitidas, la propiedad del administrador, los grupos/asignaciones, los hosts, los hashes de contraseñas y los metadatos de compatibilidad de suscripciones. Utilice la contraseña de administrador anterior; los hashes no pueden revelar la contraseña en texto plano. Los nodos PasarGuard no se importan. Un dominio/IP cambiado requiere actualizar la dirección base de la suscripción y verificar los puntos finales exportados. Revise la configuración convertida y pruebe los protocolos que realmente utiliza. Consulte [migration/INSTALL-MIGRATION.fa.md](#guide-migration-install-migration-fa-md).

## Operación, respaldo y recuperación.

```bash
sudo vpn-ui
systemctl status vpn-ui --no-pager
journalctl -u vpn-ui -n 100 --no-pager
```

Utilice los datos de inicio de sesión privados impresos o el menú de administración para recuperar el acceso. Detenga el servicio antes de copiar archivos SQLite y conserve los complementos WAL/SHM, o realice una copia de seguridad SQLite consistente. Conserve de forma segura el material TLS, las anulaciones de servicios y las bases de datos de nodos. Un restablecimiento o renovación del tráfico no es una restauración de la base de datos. La desinstalación elimina datos; inspeccione su confirmación antes de continuar. Consulte [accounts-upgrade-guide.md](#guide-accounts-upgrade-guide-md) y [SECURITY.md](#guide-security-md).

## Liberar activos

| Archivo | Propósito |
| --- | --- |
| `vpn-ui-amd64` | Panel central completo para Linux x86-64 |
| `vpn-ui-arm64` | Panel central completo para Linux aarch64 |
| `vpn-ui-node-amd64` | Agente de ubicación dedicado para Linux x86-64 |
| `vpn-ui-node-arm64` | Agente de ubicación dedicado para Linux aarch64 |
| `install-offline.sh` | Instalador/actualización del panel local con soporte de reversión |
| `install-node.sh` | Menú de instalación, actualización y gestión de nodos. |
| `vpn-ui-auto-migration.zip` | Configuración y scripts de conversión de PasarGuard |
| `SHA256SUMS` | Sumas de comprobación SHA-256 para los siete artefactos descargables anteriores |

## Construcción, pruebas y documentación.

```bash
git clone --recurse-submodules https://github.com/admin6501/vpn-ui.git
cd vpn-ui
./build.sh --help
./build.sh
```

Utilice la cadena de herramientas Go de `go.mod` y los submódulos/parches de seguridad anclados. Una versión completa debe construir sus núcleos, backends y todos los datos geográficos; los paquetes omitidos producen binarios de desarrollo. La compilación requiere dependencias en línea, una cadena de herramientas C y herramientas de compilación de backend, incluido Docker cuando sea necesario. ACME necesita Internet incluso con su cliente incluido.

El flujo de trabajo de lanzamiento valida ambas arquitecturas nativas, contabilidad enfocada y comportamiento de permisos, rutas de datos de nodos/rayos X reales, instalación/actualización fuera de línea y comportamiento del navegador en los idiomas admitidos. La matriz de distribución/protocolo Incus separada requiere un host de VM privilegiado preparado e Internet; su presencia no es evidencia de que se hayan vuelto a ejecutar todas las entradas de la matriz. Consulte [test_unit/README.md](#guide-test-unit-readme-md), [docs/INDEX.md](#documentation), [api-reference.md](api-reference.md) y [.github/workflows/release.yml](.github/workflows/release.yml).

## Licencia

[GPL-3.0](LICENSE). Los avisos originales del proyecto y de terceros permanecen intactos. Los README suministrados/de submódulo describen sus propios componentes; Utilice las guías de esta horquilla para la instalación y operación del panel.


## Bot de ventas de Telegram

Hay un bot opcional de ventas y gestión de servicios VPN-UI con monedero para Ubuntu o Debian. La instalación crea una base de datos local nueva y no importa los datos de Cloudflare. [Guía del bot](#guide-telegram-bot-readme-sales-bot-md).

El bot de ventas independiente usa persa y admite varios paneles, categorías, renovación acumulativa y migración opcional. [API](api-reference.md#representative-and-bot-integration) y [migración](#guide-docs-bot-location-migration-fa-md).

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/scripts/install-telegram-bot.sh -o install-telegram-bot.sh && sudo bash install-telegram-bot.sh
```

<!-- embedded-guides -->
<a id="documentation"></a>
## Documentación y guías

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
<summary>Referencia de opciones del panel</summary>


<a id="panel-template-1"></a>
<details>
<summary>activity.html</summary>

[web/html/activity.html](web/html/activity.html)

Todo · Cancelar · Cerrar · Crear · Eliminar · Deshabilitado · Editar · No hay balanceadores añadidos. · Habilitado · Acceder · Cerrar Sesión · Nombre de la aplicación · Eliminar automáticamente los registros antiguos de actividad · Tráfico bloqueado · Apto para la selección · Última conexión enrutada · Aún no se ha enrutado ninguna conexión · Selección manual · Ruta preferida · Usado recientemente · Última selección no disponible · Estado en directo del balanceador no disponible · Modificado por · Propietario del cliente · Confirmar pago · ¿Ha pagado el cliente por el último cambio? · Fecha y hora · ¿Eliminar los registros de actividad que coinciden? · Eliminar historial de este mes · Eliminar hasta (UTC) · URL de descarga · Evento · Campos modificados · Activa · No hay ninguna salida accesible · Actualizar · Ocultar de mi historial · Filtrar por cuenta · Las últimas 60 entradas y todas las de las últimas 24 horas están protegidas. · Mostrar avisos de cuota baja · Mostrar avisos de caducidad próxima · Mes (UTC) · Mi cuenta · Siguiente · This entry is not hidden · No hay pagos pendientes de confirmación · Sistema operativo · Cuota o vigencia ampliada · Las altas, las renovaciones y las ampliaciones de cuota o vigencia quedan pendientes hasta que confirmes el pago. · Recordarme los pagos de mis clientes · Plataforma · Anterior · Registrar cambios de clientes · Cuota restante · Mostrar avisos de renovación automática · Renovaciones automáticas · Restore to history · Días de conservación · Permitir que esta cuenta vea su historial de inicio y cierre de sesión · Papelera · Indica la nueva cuota de tráfico y el periodo de validez al restaurar un cliente. · Mis clientes · Eliminar definitivamente · ¿Eliminar este elemento definitivamente? · Vaciar papelera · ¿Eliminar permanentemente todos los elementos de esta sección? · Administradores y distribuidores · Restaurar · Propietario desconocido · Correo electrónico · Expiración · Expiración (días) · Renovar · Clientes · Flujo Total · Respaldo · Carga mínima · Menos ping · Aleatorio · Ronda Robin · Días por GB · Salidas · Conmutación por error · Conmutación de puerta de enlace · Salidas de emergencia · Salida principal · Salidas de respaldo ordenadas · Guardar · Éxito · Ilimitado · Nombre de Usuario

</details>

<a id="panel-template-2"></a>
<details>
<summary>admins.html</summary>

[web/html/admins.html](web/html/admins.html)

Todo · Cancelar · Confirmar · Crear · Eliminar · Deshabilitado · Editar · Habilitado · Cargando... · Administradores · Sin datos · Ninguno · ¿Mover esta cuenta y sus clientes a la papelera? Se conservarán la configuración, las cuotas y la vigencia. · Añadir administrador · Permisos personalizados · Eliminar administrador · ¿Eliminar este administrador? Esto no se puede deshacer. · Editar administrador · Apodo · Propietario del panel · Permisos · Reasignar entradas · Mueve todas las entradas de este administrador a otro administrador. · Asigna los administradores a otro rol antes de eliminar este. · ¿Eliminar este rol de administrador? · Nombre del rol · Roles de administradores · Super administrador · Todos los permisos están activos. Las operaciones protegidas son exclusivas del propietario. · Autenticación de dos factores · Nombre de Usuario · Grupos · Estado

</details>

<a id="panel-template-3"></a>
<details>
<summary>client_activity.html</summary>

[web/html/client_activity.html](web/html/client_activity.html)

Cancelar · Cerrar · Eliminar · Deshabilitado · Habilitado · Sin datos · fuera de línea · en línea · Actividad de clientes · Actividad de conexiones locales de los últimos 30 días. Activa el registro en los ajustes del cliente. · Ciudad · Conexiones · Primera observación · Última observación · La ubicación por IP es aproximada. · Consulta de IP en línea · Al activarla, las IP públicas sin datos de ubicación u operador se envían a IPWhois por HTTPS al ver los detalles del cliente. · Provincia o región · Detalles de IP y dominios · Actualizar · Operador de red · Siguiente · No hay actividad de clientes · Intervalo observado · Dominios observados · Direcciones IP observadas · Anterior · Eliminar todos los registros de actividad · ¿Eliminar permanentemente todos los registros de actividad a los que tienes acceso, incluso los que no figuran en la búsqueda? · Eliminar los registros de este cliente · ¿Eliminar permanentemente los registros de actividad seleccionados para este cliente? · Desde (UTC) · Hasta (UTC) · Deja ambas fechas en blanco para eliminar los registros seleccionados de todas las fechas. El intervalo incluye ambas fechas y usa la hora de inicio de la conexión. · Registrar actividad de conexión · Duración · Hora de desconexión · Historial de conexiones · Hora de conexión · Consumo total · Hora de desconexión desconocida · Auto-actualizar · Intervalo · Detalles · Descarga · Subida · Minutos · Segundos · Buscar · Algo salió mal

</details>

<a id="panel-template-4"></a>
<details>
<summary>clients.html</summary>

[web/html/clients.html](web/html/clients.html)

Cancelar · Comentario · Copiado · Copiar · Eliminar · Agotado · Deshabilitado · Editar · Habilitado · Última conexión · Cargando... · Clientes · fuera de línea · en línea · Clientes caducados · Propietario desconocido · Agregar en Lote · Cambiar propietario · Predeterminado · Iniciar después del primer uso · Congelar · Congelado · Propietario / revendedor · La cuenta pasa a la lista del nuevo propietario. El uso anterior sigue cobrando al revendedor anterior. · Cambiar propietario de cuenta · Descongelar · Información de la Cuenta · Agregar Cliente · Renovación automática · Renovaciones restantes · días tras el primer uso · Este cliente se eliminará de todas las entradas que lo atienden: · Eliminar Cliente · Filas más compactas · Correo electrónico · Expiración · Entradas · Velocidad de descarga y subida (~10 segundos) · Sin entradas · La cuenta conserva sus credenciales, su cuota y su historial de consumo, pero nada la sirve: no podrá conectarse hasta que marques una entrada. · clave · Número de protocolos · Cuota de Tráfico · Renovar · Se aplican permisos y saldo del representante. Los paquetes con días por GB se compran completos al renovar. · Duración del paquete (días) · Reinicia el consumo y la duración desde ahora y activa el cliente. Conserva la cuota, las conexiones, los accesos y el historial total. · No se registró la duración original. Indica los días una vez para futuras renovaciones. · Filas más espaciadas · Buscar por email, comentario o entrada · seleccionado(s) · Enlace · enlace · compartido · Esta cifra incluye uso cuya entrada de origen no se registró. Esa parte compartida ya está incluida en el total de la cuenta. · Ordenar por · Días restantes (menor primero) · Nombre · Cliente más reciente · Cliente más antiguo · Tráfico restante % (menor primero) · días · Caducada · Nunca · nombre de usuario de VPN · usuario · Tráfico Total · Auto-actualizar · Intervalo · Operaciones masivas · Borrar · Eliminar Clientes Agotados · Eliminar clientes agotados · Todos los clientes del panel · Solo mis clientes · ¿Eliminar los clientes caducados del ámbito seleccionado? · Habilitar · Exportar PDF · Exportar TXT · Información · Restablecer Tráfico de Todos los Clientes · Restablecer Tráfico · ¿Confirmar restablecimiento de tráfico? · Suscripción · Contraseña · Restablecer · Ilimitado

</details>

<a id="panel-template-5"></a>
<details>
<summary>common/client_audit.html</summary>

[web/html/common/client_audit.html](web/html/common/client_audit.html)

Comentario · Deshabilitado · Habilitar · Habilitado · Entradas · Propietario del cliente · Credenciales · Grupos · Validez inicial · Cuota inicial · Límites · Cuota restante · Período de renovación · Renovaciones automáticas · El consumo actual se reinició a cero · Iniciar después del primer uso · Congelado · Correo electrónico · Tráfico Total · Restablecer · Estado · Descargado · Caducidad · Sin caducidad · Cuota total · Subido · Ilimitado · Uso

</details>

<a id="panel-template-6"></a>
<details>
<summary>common/device_lock.html</summary>

[web/html/common/device_lock.html](web/html/common/device_lock.html)

Cerrar Sesión · Contraseña Actual · ¿Olvidaste el PIN? · Panel bloqueado · Restablecer el PIN del dispositivo · Desbloquear · Código

</details>

<a id="panel-template-7"></a>
<details>
<summary>common/page.html</summary>

[web/html/common/page.html](web/html/common/page.html)

Cerrar · Descarga de aplicaciones para la suscripción · Estado de los balanceadores · Historial de cambios de clientes · Actividad de clientes · Clientes caducados · Historial de inicio y cierre de sesión · Clientes con menos de 1 GB · Clientes que caducan en 1 día · Pagos pendientes · Renovaciones automáticas · Actividad · Papelera · Bloquear panel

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

Administradores · Clientes · Contraer barra lateral · Ajustes de núcleos · Estado del Sistema · Expandir barra lateral · Entradas · Cerrar Sesión · Navegación principal · Revendedores · Configuraciones · Ajustes Xray · Seguridad de la cuenta · Grupos · Nodos y ubicaciones · Configuraciones de Bot de Telegram

</details>

<a id="panel-template-10"></a>
<details>
<summary>component/aSubBlock.html</summary>

[web/html/component/aSubBlock.html](web/html/component/aSubBlock.html)

Suscripción

</details>

<a id="panel-template-11"></a>
<details>
<summary>component/aTableSortable.html</summary>

[web/html/component/aTableSortable.html](web/html/component/aTableSortable.html)

Confirmar · Sin datos · Restablecer

</details>

<a id="panel-template-12"></a>
<details>
<summary>component/aThemeSwitch.html</summary>

[web/html/component/aThemeSwitch.html](web/html/component/aThemeSwitch.html)

Oscuro · Tema · Ultra Oscuro

</details>

<a id="panel-template-13"></a>
<details>
<summary>component/bulkOpsModal.html</summary>

[web/html/component/bulkOpsModal.html](web/html/component/bulkOpsModal.html)

Cerrar · Seleccionar todo · Añadir a grupos · Grupo de destino · Los cambios del grupo se aplican a todos sus usuarios. Añade las nuevas entradas a un grupo antes de usarlas. · Mover miembros del grupo · Todos los usuarios del grupo de origen se moverán al grupo de destino y conservarán sus demás grupos. · Quitar de grupos · Grupo de origen · Grupos · Cantidad · Aplicar · Operaciones masivas · Cuentas seleccionadas · días · ETA · Una cuenta solo puede estar en un entrante l2tp, pptp o ikev2 a la vez. Cada uno de ellos se autentica a través de un demonio compartido que no nombra el entrante, por lo que nunca se usaría un segundo silenciosamente. · Agregar días · Agregar tráfico · Eliminar · Desactivar · Habilitar · Congelar · Restar días · Restar tráfico · Descongelar · Operación · Saltar cuentas deshabilitadas · Omitir cuentas de inicio después del primer uso · Saltar cuentas ilimitadas

</details>

<a id="panel-template-14"></a>
<details>
<summary>component/clientActionIcons.html</summary>

[web/html/component/clientActionIcons.html](web/html/component/clientActionIcons.html)

Cancelar · Eliminar · Más Información · Quitar de esta entrada · La cuenta sigue funcionando en todas las demás entradas que la atienden. · Exportar PDF · Exportar TXT · Configuración AmneziaWG · Configuración GRE · Configuración SSH · Configuración WireGuard · Código QR

</details>

<a id="panel-template-15"></a>
<details>
<summary>component/clientActions.html</summary>

[web/html/component/clientActions.html](web/html/component/clientActions.html)

Cancelar · Confirmar · Eliminar · fuera de línea · en línea · Congelar · Descongelar · En línea, en una de las entradas Xray de esta cuenta. Xray no indica en cuál. · Afectado · ¿Eliminar permanentemente las cuentas %INBOUNDS% entrantes y %CLIENTS%? Al eliminar un entrante se eliminan todas sus cuentas. Esto no se puede deshacer. · Bulk update applied / skipped · Seleccione al menos una entrada. · Operaciones masivas · omitido · ¿Estás seguro de que deseas eliminar todos los clientes agotados? · Eliminar clientes agotados · Eliminar cliente · ¿Está seguro de que desea eliminar el cliente? · No hay cuentas seleccionadas · Servido en %COUNT% entrantes · Una cuenta solo puede estar en un entrante l2tp, pptp o ikev2 a la vez. Cada uno de ellos se autentica a través de un demonio compartido que no nombra el entrante, por lo que nunca se usaría un segundo silenciosamente. · ¿Estás seguro de que deseas restablecer todo el tráfico para todos los clientes? · Restablecer todo el tráfico de clientes · ¿Estás seguro de que deseas restablecer todo el tráfico para los clientes de esta entrada? · Restablecer Tráfico · ¿Confirmar restablecimiento de tráfico? · Exportación fallida · Disponible · Cuentas que se procesaran · No hay trafico suficiente para todo el lote. Te faltan · Código QR · Restablecer

</details>

<a id="panel-template-16"></a>
<details>
<summary>component/trusted_devices.html</summary>

[web/html/component/trusted_devices.html](web/html/component/trusted_devices.html)

Configuración guardada · Contraseña Actual · Guardar · Administrador · Permitir desactivar el bloqueo automático · Aplicar la duración a los dispositivos existentes · Bloqueo automático por inactividad · Cambiar el PIN del dispositivo · Confirmar el PIN · Este dispositivo · Días restantes · Habilitar dispositivos de confianza · Confiar en este dispositivo · Este dispositivo ya es de confianza y tiene un PIN configurado. · Caducado · Caducidad de la confianza · Primer inicio de sesión · Última actividad · Inactividad máxima (s) · Inactividad mínima (s) · Minutos · Desactivar el bloqueo automático · PIN actual · Propietario del panel · Revendedor · Restablecer el PIN del dispositivo · Revocar la confianza del dispositivo · Revocar todos los dispositivos de esta cuenta · Revocado · Buscar por nombre o ID de cuenta · Segundos · Dispositivos de confianza · Validez de la confianza (días) · De confianza · De confianza desde · Código

</details>

<a id="panel-template-17"></a>
<details>
<summary>core.html</summary>

[web/html/core.html](web/html/core.html)

Cancelar · Cerrar · Confirmar · Descargar · Cargando... · Ajustes de núcleos · ausente · Agregar núcleo · Ya instalado en este host. · Estos núcleos aún no están instalados en este host: · Más núcleos disponibles · Servidor · Integrado en VPN-UI · Verificar todo · Este archivo se genera automáticamente. Una edición incorrecta detiene el núcleo y todos sus clientes se quedan sin conexión. · Archivo · El núcleo no ha vuelto a arrancar con esta configuración. · El panel escribe este archivo a partir de los ajustes de las entradas. Guardar una edición lo congela: las entradas y los clientes que añadas después no aparecerán en él, y en los núcleos que leen de él su lista de clientes no podrán conectarse, hasta que vuelvas al valor predeterminado. El panel comprueba lo que puede y restaura el texto anterior si el núcleo no arranca, pero una configuración que arranca y luego se comporta mal no la puede detectar. · Este núcleo no tiene archivo de configuración. Su estado está en netlink del kernel, o se ejecuta dentro del propio panel. · Este núcleo todavía no tiene ninguna entrada. Añade una entrada primero y vuelve después para editar su configuración. · Anulado · Restablecer al valor predeterminado · Guardar y aplicar · ¿Guardar esta anulación, reescribir el archivo y reiniciar el núcleo ahora? · Editor avanzado de configuración · consola de configuración · WireGuard ofuscado, creado con DKMS · Túneles de enrutador con IPsec opcional · IKEv2/IPsec para clientes nativos · Acceso telefónico L2TP/IPsec para clientes nativos · Proxy Telegrama MTProto · VPN TLS compatible con AnyConnect · OpenVPN sobre TCP/UDP con perfiles .ovpn · PPTP heredado para clientes más antiguos · Servicio de autenticación incorporado · Pasarela SSH integrada en el panel · SSTP sobre HTTPS · Núcleo WireGuard · motor de enrutamiento de tráfico Xray · deshabilitado · Editar configuración · habilitado · Todavía lo utilizan los entrantes %d. Bórralos primero. · Ocultar registro de pasos · Entradas · Inicializar configuración · Instalado · reenvío de IP · iproute2 · Módulos del núcleo · Núcleo del sistema · Registros · nftables · Aún no hay registros disponibles. · Instale más núcleos en este host. Todo lo que ya está instalado sigue funcionando intacto. · Agregar núcleos · No hay nada que mostrar aquí. · Instalación seleccionada · elija los núcleos VPN que este servidor debe ejecutar. Solo se instala lo que usted elige y puede agregar o eliminar núcleos más adelante en cualquier momento. Xray, RADIUS y SSH están integrados en el panel y están siempre disponibles. · Elige los núcleos a instalar · Desinstalación seleccionada · Elimine núcleos de este host. Los requisitos compartidos con un núcleo que usted conserva (IPsec, por ejemplo, es compartido por L2TP y IKEv2) se dejan vigentes. Un núcleo con entradas no se puede eliminar hasta que se eliminen. · Desinstalar núcleos · presente · cargue los módulos del kernel necesarios y habilite el reenvío de IP. Es seguro ejecutarlo repetidamente. · Vuelva a ejecutar la configuración · ¿Reiniciar el servidor ahora? Cada conexión se interrumpirá durante aproximadamente un minuto mientras se reinicia. · Detalles · Xray, OpenVPN, OpenConnect, SSTP y RADIUS no se ven afectados y continúan ejecutándose. L2TP y PPTP permanecen desconectados hasta que reinicie. · Más tarde · Cargas después del reinicio · Reiniciar ahora · Paquete instalado · Es necesario reiniciar para finalizar la configuración · este kernel no incluye los módulos PPP/L2TP que necesitan L2TP y PPTP. El programa de instalación instaló un kernel que lo hace y lo configuró como el arranque predeterminado. Linux solo carga módulos nuevos desde un inicio nuevo, por lo que es necesario reiniciar para finalizar. · El servidor se está reiniciando · No se podrá acceder al panel durante aproximadamente un minuto y luego volverá automáticamente. Esta página se volverá a conectar por sí sola. · Actualizar · Reiniciar · Ejecutar configuración · Configuración completa · La instalación finalizó con errores; revisar los pasos fallidos · Antes de que los núcleos VPN puedan ejecutarse, el host necesita una configuración única. Es seguro ejecutarlo en cualquier distribución de Linux y puede repetirse en cualquier momento. · El backend de VPN aún no está configurado · Configurando el backend de VPN… · Comparte requisitos de host con · Mostrar registro de pasos · Error · Inactivo (sin límites) · No instalado · En ejecución · Detenido · Extraer demonios incluidos · Habilitar reenvío de IP · Configurar IPsec (caronte) · Cargar módulos del kernel · Detener · Estado y control de cada núcleo backend · Sistema/Aprovisionamiento · Configuración de núcleos · Desmarcar todo · desinstalar consola · Desinstalar el núcleo · Núcleos eliminados · las entradas son atendidas por los núcleos que está eliminando. Elige qué hacer con ellos: · Eliminar los límites también · Las entradas y sus clientes se eliminan junto con el núcleo. · Mantener los límites · Permanecen en la lista pero dejan de funcionar hasta que se vuelve a instalar el núcleo. · Estos núcleos todavía tienen límites · Se mantiene porque un núcleo que todavía tienes lo necesita · Eliminando núcleos... · Versión · Bloqueado · Registro en Vivo · este panel incluye un núcleo Xray parcheado y fijado incluido en el binario. No se permite cambiar o actualizar la versión principal. · Reiniciar todos los núcleos

</details>

<a id="panel-template-18"></a>
<details>
<summary>form/client.html</summary>

[web/html/form/client.html](web/html/form/client.html)

Comentario · Anfitrión · Iniciar después del primer uso · Duración · Renovación automática · Renovación automática después de la expiración. (0 = desactivar) (unidad: día) · Secreto · Proxy externo · Límite de IP · Desactiva la entrada si la cantidad supera el valor ingresado (ingresa 0 para desactivar el límite de IP). · Registro de IP · Registro de historial de IPs (antes de habilitar la entrada después de que haya sido desactivada por el límite de IP, debes borrar el registro). · Limpiar el Registro · Correo electrónico · Por favor proporciona una dirección de correo electrónico única. · Habilitar · Fecha de Expiración · Dejar en Blanco para Nunca Expirar · = illimitata. (unidad: GB) · Puerto · Restablecer Tráfico · Puedes encontrar tu enlace de suscripción en Detalles, también puedes usar el mismo nombre para varias configuraciones. · Por favor, proporciona el ID de Chat de Telegram. (usa el comando '/id' en el bot) o (@userinfobot) · Flujo Total · Contraseña de autenticación · en blanco = dirección dinámica · Haga clic para obtener IP · Utilice una dirección de retransmisión o CDN en los enlaces exportados de esta cuenta. Esto cambia los enlaces, no el escucha del servidor. Déjelo deshabilitado para usar la dirección del servidor. · etiqueta (opcional), p.e. sucursal · Proxy MTProto · Cambiar el nombre de usuario cambia las credenciales de autenticación. · Telegram ID de chat · Actualice la configuración en cada dispositivo después de cambiar este nombre de usuario. · Dirección IPv4 pública del enrutador del cliente. Déjelo en blanco para una dirección dinámica en el túnel compartido. · Nombre de usuario de autenticación NaiveProxy opcional. Déjelo en blanco para utilizar el correo electrónico de la cuenta. El nombre de usuario debe ser único dentro de este entrante. · Días por GB · La cuenta más pequeña que este revendedor puede crear. · Seleccionar fecha · Caducado · Suscripciones · Contraseña · Notas · Restablecer · Seguridad · Uso · Nombre de Usuario

</details>

<a id="panel-template-19"></a>
<details>
<summary>form/inbound.html</summary>

[web/html/form/inbound.html](web/html/form/inbound.html)

Habilitar · Listening IP · Aceptar · Límites de acceso · Cuentas · anunciar a los clientes un host o puerto diferente al que escucha. · Deshabilitado · Proxy externo · Cuántos dispositivos o direcciones puede tener una cuenta aquí y qué sucede con el límite. · Cómo se mueven los bytes, además de las opciones de socket y la máscara final que los acompañan. · Identidad · puerto IKE (UDP), estándar 500. Los clientes personalizados pueden utilizar un puerto diferente; cada entrante podrá utilizar el suyo propio. · Límite de IP · Estrategia de límite de IP · Escucha en · Número máximo de IP de clientes simultáneos por cuenta en este entrante. 0 = sin límite. El propio límite de IP de un cliente anula este valor predeterminado. Los dispositivos detrás de una NAT comparten una IP y cuentan como uno, por lo que esto limita las direcciones, no los dispositivos. · La mayoría de los clientes utilizan el puerto 1701 · La mayoría de los clientes utilizan el puerto 1723 · movido · Puerto NAT-T · Puerto NAT-Traversal (UDP), estándar 4500. Se utiliza una vez que se detecta una NAT entre el cliente y el servidor. · Red · Nuevo entrante · Aún no creado. Esto es lo que estás escribiendo. · Puerto · Protocolo · Opciones específicas de · Cuotas y facturación · Rechazar · Seguridad · Puertos separados · Configuración · Olfateando · SSTP túneles PPP sobre TLS; el cliente se conecta a través de TLS en este puerto TCP. La mayoría de los clientes utilizan el puerto 443 (el puerto HTTPS). · almacenado en la fila entrante e igual en todos los protocolos. · TCP y UDP son transportes diferentes, por lo que ambos pueden vincular el mismo número de puerto. Apagado (predeterminado): comparten un puerto. Activado: proporcione a TCP su propio puerto. · Las direcciones y solucionadores que este entrante entrega a sus clientes. · El certificado y los secretos con los que se autentica este protocolo. · TLS, REALIDAD y el certificado que presenta este entrante. · Transporte · puerto UDP en el que escucha esta interfaz AmneziaWG. 51821 es la convención, pero cada entrada awg es su propia interfaz y necesita su PROPIO puerto, por lo que las entradas adicionales deben diferir. · puerto UDP en el que escucha esta interfaz WireGuard. 51820 es la convención, pero cada entrada wg-c es su propia interfaz y necesita su PROPIO puerto, por lo que las entradas adicionales deben diferir. · Lo que el núcleo lee de una conexión para enrutarla. · Cómo se llama este entrante y dónde escucha. · Cuando una cuenta ya está en su Límite de IP y se conecta una nueva IP de cliente: rechazar la nueva, o aceptarla y desconectar la IP más antigua de esa cuenta (todas sus conexiones). Se aplica a todas las cuentas en este entrante. · Fecha de Expiración · Último reinicio · Dejar en Blanco para Nunca Expirar · = illimitata. (unidad: GB) · Dejar en blanco por defecto · Diariamente · Cada hora · Mensualmente · Nunca · Semanalmente · Reiniciar automáticamente el contador de tráfico en intervalos especificados · Reset de Tráfico · Aplicar después de · Limita cada cuenta de esta entrada a una velocidad fija. El límite es por cuenta: cada cliente dispone de esa velocidad por separado, no es un total compartido. · Bajada · Velocidad de bajada por cuenta, en KB/s. 0 = sin límite. · = Limitar desde el principio. (unidad: GB) · Define las velocidades de bajada y subida por separado. Si está desactivado, una sola velocidad limita cada dirección por su cuenta (no es un total combinado). · Separar direcciones · Límite de velocidad · Subida · Velocidad de subida por cuenta, en KB/s. 0 = sin límite. · Velocidad · Velocidad por cuenta, en KB/s. Limita la bajada y la subida por separado, cada una a esta velocidad. 0 = sin límite. · Flujo Total · Contabiliza el tráfico a un ritmo mayor cuando un cliente supera un umbral. El tráfico por debajo del umbral se cuenta con normalidad. · = Aplicar a todo el tráfico. (unidad: GB) · Multiplicador de tráfico · Multiplicador · Cuántas veces cuenta el tráfico que supera el umbral en la cuota del cliente. Por ejemplo, 2 contabiliza 10 MB de uso como 20 MB. · Puerto TCP · Puerto UDP · Este servidor · Servidor/ubicación · Seleccionar fecha · Notas

</details>

<a id="panel-template-20"></a>
<details>
<summary>form/inbound_legacy.html</summary>

[web/html/form/inbound_legacy.html](web/html/form/inbound_legacy.html)

Habilitar · Listening IP · Aceptar · Deshabilitado · puerto IKE (UDP), estándar 500. Los clientes personalizados pueden utilizar un puerto diferente; cada entrante podrá utilizar el suyo propio. · Límite de IP · Estrategia de límite de IP · Número máximo de IP de clientes simultáneos por cuenta en este entrante. 0 = sin límite. El propio límite de IP de un cliente anula este valor predeterminado. Los dispositivos detrás de una NAT comparten una IP y cuentan como uno, por lo que esto limita las direcciones, no los dispositivos. · La mayoría de los clientes utilizan el puerto 1701 · La mayoría de los clientes utilizan el puerto 1723 · Puerto NAT-T · Puerto NAT-Traversal (UDP), estándar 4500. Se utiliza una vez que se detecta una NAT entre el cliente y el servidor. · Puerto · Rechazar · Puertos separados · SSTP túneles PPP sobre TLS; el cliente se conecta a través de TLS en este puerto TCP. La mayoría de los clientes utilizan el puerto 443 (el puerto HTTPS). · TCP y UDP son transportes diferentes, por lo que ambos pueden vincular el mismo número de puerto. Apagado (predeterminado): comparten un puerto. Activado: proporcione a TCP su propio puerto. · puerto UDP en el que escucha esta interfaz AmneziaWG. 51821 es la convención, pero cada entrada awg es su propia interfaz y necesita su PROPIO puerto, por lo que las entradas adicionales deben diferir. · puerto UDP en el que escucha esta interfaz WireGuard. 51820 es la convención, pero cada entrada wg-c es su propia interfaz y necesita su PROPIO puerto, por lo que las entradas adicionales deben diferir. · Cuando una cuenta ya está en su Límite de IP y se conecta una nueva IP de cliente: rechazar la nueva, o aceptarla y desconectar la IP más antigua de esa cuenta (todas sus conexiones). Se aplica a todas las cuentas en este entrante. · Fecha de Expiración · Último reinicio · Dejar en Blanco para Nunca Expirar · = illimitata. (unidad: GB) · Dejar en blanco por defecto · Diariamente · Cada hora · Mensualmente · Nunca · Semanalmente · Reiniciar automáticamente el contador de tráfico en intervalos especificados · Reset de Tráfico · Aplicar después de · Limita cada cuenta de esta entrada a una velocidad fija. El límite es por cuenta: cada cliente dispone de esa velocidad por separado, no es un total compartido. · Bajada · Velocidad de bajada por cuenta, en KB/s. 0 = sin límite. · = Limitar desde el principio. (unidad: GB) · Define las velocidades de bajada y subida por separado. Si está desactivado, una sola velocidad limita cada dirección por su cuenta (no es un total combinado). · Separar direcciones · Límite de velocidad · Subida · Velocidad de subida por cuenta, en KB/s. 0 = sin límite. · Velocidad · Velocidad por cuenta, en KB/s. Limita la bajada y la subida por separado, cada una a esta velocidad. 0 = sin límite. · Flujo Total · Contabiliza el tráfico a un ritmo mayor cuando un cliente supera un umbral. El tráfico por debajo del umbral se cuenta con normalidad. · = Aplicar a todo el tráfico. (unidad: GB) · Multiplicador de tráfico · Multiplicador · Cuántas veces cuenta el tráfico que supera el umbral en la cuota del cliente. Por ejemplo, 2 contabiliza 10 MB de uso como 20 MB. · Puerto TCP · Puerto UDP · Este servidor · Servidor/ubicación · Seleccionar fecha · Protocolo · Notas

</details>

<a id="panel-template-21"></a>
<details>
<summary>form/outbound.html</summary>

[web/html/form/outbound.html](web/html/form/outbound.html)

Camuflaje · Clientes · Encriptación · Anfitrión · Ninguno · Correo electrónico · UUID · Versión · Flujo · Latido del corazón · Nombre de la interfaz · Aleatorio · TCP keepalive inactivo (segundos) · Intervalo de mantenimiento de actividad TCP (segundos) · TCP tiempo de espera de datos no reconocido (milisegundos) · Tipo · Dirección · Intervalo · Cliente · Red · Puerto · Clave Pública · Sin cabecera gRPC · Concurrencia máxima · Conexiones máximas · acción · Dirección Puerto Estrategia · TUIC requiere un ALPN que no esté vacío. Utilice h3. · Aplicar a · matriz · Contraseña de autenticación · autoridad · BBR (automático) · datos binarios · Velocidad de bajada Brutal · Velocidad de subida Brutal · Reglas de dominio separadas por comas, p. dominio:example.com,completo:example.com · concurrencia · Congestión · Tabla personalizada · Tablas personalizadas · CWND Multiplicador · Depurar · Retraso · Retraso (ms) · Proxy del marcador · Deshabilitar ruta MTU Dis · Enlace descendente (MB/s) · Velocidad de descarga · Lista de configuración ECH · Ingrese las huellas digitales SHA256 (base64) · Forzar Brutal · Fragmento · Encabezado personalizado · Encabezado DNS · Encabezado DTLS 1.2 · Encabezado SRTP · Encabezado uTP · Vídeo de WeChat de encabezado · Encabezado WireGuard · Período de latidos del corazón · Intervalo de salto (s) · Puertos de salto · Tiempo de espera de sesión inactiva, en segundos. Déjelo en blanco para 30. El valor debe exceder 5; la biblioteca de sesiones reemplaza los valores más pequeños con 30. · Número mínimo de sesiones inactivas para mantenerlas listas para su reutilización. Cada uno consume memoria y una conexión. Déjelo en blanco para el valor predeterminado. · Intervalo para comprobar sesiones inactivas, en segundos. Déjelo en blanco para 30. El valor debe exceder 5. No es necesario que esta configuración del cliente coincida con la del servidor. · Comprobación inactiva · Tiempo de inactividad · Ventana de inicio de conexión · Iniciar conexión recibir · Recibir flujo inicial · Ventana de inicio de flujo · IP bloqueadas · Mantener vivo · Período de mantenimiento vivo · Período(s) de mantenimiento · Intervalo de mantenimiento de actividad, en segundos. Déjelo en blanco para el valor predeterminado principal de 10. · Longitud · Ventana de conexión máxima · Recepción de conexión máxima · Máximo de bytes de cada publicación · Tiempo máximo de inactividad (s) · Flujos entrantes máximos · Tiempos máximos de solicitud · Segundos máximos reutilizables · Tiempos máximos de reutilización · Ventana máxima de envío · División máxima · Recepción máxima de transmisión · Ventana de transmisión máxima · Inactivo mínimo · Intervalo mínimo de carga (Ms) · mKCPOriginal · mldsa65 Verificar · Modo · Modo múltiple · ALPN debe coincidir con el servidor. Utilice h3 a menos que el servidor esté configurado de otra manera. Una discrepancia provoca un error en el protocolo de enlace TLS. · El modo nativo utiliza datagramas QUIC para UDP. El modo quic transmite UDP a través de flujos QUIC confiables; la pérdida de paquetes puede retrasar los paquetes posteriores. · Sin túnel de núcleo · Sin reutilización · Ruido · Ruidos · Contraseña de ofuscación · Nombre de usuario NaiveProxy separado opcional. Déjelo en blanco para utilizar el correo electrónico de la cuenta como nombre de usuario HTTP básico. · Abra una nueva sesión para cada conexión en lugar de reutilizar una sesión inactiva. Esto agrega un protocolo de enlace y puede ayudar cuando un servidor o dispositivo de red maneja incorrectamente la reutilización de la sesión. · paquete · Paquetes · Relleno máximo · Relleno mínimo · Compañeros · penetrar · Fije la clave del host del servidor SSH con su huella digital SHA256 o MD5 heredada. Déjelo en blanco para confiar en la primera clave observada, que se registra para fijarla más adelante. Una clave fijada que no coincide rechaza la conexión. · Certificado de pares fijado Sha256 · Algoritmo de control de congestión QUIC. El servidor debe soportarlo; Los algoritmos seleccionados pueden diferir según la dirección. · Parámetros QUIC · Gama de rands · Redirigir · Reservado · Resolutores · Tipo de respuesta · Marca de ruta · Reglas · Envíe la primera solicitud con el protocolo de enlace TLS para ahorrar un viaje de ida y vuelta. Esta primera solicitud se puede reproducir. Habilítelo solo cuando el servidor lo admita. · Indicación del nombre del servidor · Servidores · Corto ID · Tipo q único (por ejemplo, 28) o lista/range (por ejemplo, 1,3,23-24) · cuerda · TCP Máscaras · Cuenta de correo electrónico en el servidor, utilizada para la contabilidad del tráfico. También es el nombre de usuario HTTP básico predeterminado. · UDP Salto · UDP Intervalo de salto máximo (s) · UDP Intervalo de salto mínimo (s) · Puerto de salto UDP · UDP Máscaras · UDP sobre TCP · UDP Relé · Enlace ascendente (MB/s) · Velocidad de carga · 0 (modo BBR), por ejemplo, 100 mbps · 0 = predeterminado · verificar certificado de pares por nombre · Vision Preconexión · Vision Semilla · Transporte HTTP del cliente: TCP utiliza HTTP/2 sobre TLS; UDP utiliza HTTP/3 sobre QUIC y requiere UDP en funcionamiento. El servidor debe soportar los transportes seleccionados. Esto también actualiza la configuración de transporte y ALPN. · Trabajadores · X-Bytes de relleno · Objeto XHTTP · concurrencia xudp · conservar el almacenado · Mux · Nombre del servicio · Estrategia · Dominio · Se ignora mientras se establece un proxy de marcador: el proxy de marcador tiene prioridad y la interfaz nunca está vinculada. · Enlace · Enviar a través de · Servidor · Dirección del servidor SSH · Configuraciones de Seguridad · Clave Privada · PIN de clave de host · Frase de contraseña clave · Contraseña · Puerto SSH · Estado · Nombre de Usuario · Etiqueta · etiqueta única · Eliminar el secreto almacenado · Importar desde archivo · Elige un archivo · Cambiar el tipo de túnel reemplaza este túnel. Se deben ingresar nuevamente todos los campos, incluidas las claves y contraseñas, porque las almacenadas pertenecen al protocolo anterior. · Abrir configuración principal · Este saliente ya está anclado al dispositivo del túnel, así que déjelo vacío a menos que necesite una dirección de origen específica. Entonces debe ser una dirección que contenga el propio túnel; cualquier otra cosa, incluido el nombre de host, se ignora y el túnel se utiliza tal como está. · Estado del túnel · Elementos separados por comas · IP permitidas · Estrategia de dominio · Punto final · Clave precompartida · Llave pública · Llave secreta · Camino · Protocolo · Restablecer · Seguridad · Transmisión

</details>

<a id="panel-template-22"></a>
<details>
<summary>form/protocol/anytls.html</summary>

[web/html/form/protocol/anytls.html](web/html/form/protocol/anytls.html)

Número de Clientes · Camuflaje para los tamaños de registro TLS de los primeros registros de una sesión, que es la parte que un censor puede medir sin descifrar nada. Cada línea es una regla: "stop=N" finaliza el relleno después del enésimo registro, y "N=min-max" proporciona el rango de tamaño en el que se rellena el registro N (las comas dividen un registro en varios). El esquema del servidor es el autorizado, por lo que un cliente que se conecta con un esquema diferente recibe este durante el protocolo de enlace. Déjelo vacío a menos que tenga una razón: el valor predeterminado incorporado es el esquema que todos los demás usan, y un esquema único es en sí mismo una huella digital. · Una regla por línea. Vacío no significa "sin relleno": significa el esquema predeterminado integrado, que es en el que deberían permanecer la mayoría de las implementaciones. · Esquema de relleno · Contraseña · Cliente · Correo electrónico · AnyTLS requiere cifrado TLS. El detector de texto sin formato A es apropiado solo detrás de un terminador TLS confiable. Exponerlo directamente a Internet elimina el cifrado y el camuflaje. · Clash y mihomo no exportan esta combinación AnyTLS no compatible. Utilice TCP con TLS para esos clientes. Las suscripciones sin formato siguen estando disponibles para clientes compatibles. · Este entrante no está haciendo TLS

</details>

<a id="panel-template-23"></a>
<details>
<summary>form/protocol/awg.html</summary>

[web/html/form/protocol/awg.html](web/html/form/protocol/awg.html)

Anfitrión · Aceptar · Permitir que los clientes conectados se comuniquen entre sí · Llegar también a clientes de otros entrantes (ambos entrantes deben habilitar esto) · Puntos finales alternativos (un host de retransmisión/CDN: puerto) escritos en la configuración del cliente generada y en el QR en lugar de la dirección de este servidor. Los clientes marcan el primero que funciona. Deje de utilizar el host del panel. · Asignado automáticamente al guardar · Bloque contiguo gestionado automáticamente. Crece automáticamente a medida que se agregan clientes. · Cliente a Cliente · Entrante cruzado · Parámetros de ofuscación de DPI. Estos deben coincidir en el cliente, que la configuración generada y el QR incrustan automáticamente, por lo que rara vez es necesario tocarlos. Los encabezados mágicos (H1-H4) los crea el servidor. · Proxy externo · Rango IP · Clave previamente compartida · Rechazar · Clave pública del servidor · Limite de usuario · Estrategia de límite de usuarios · Cuando una cuenta ya está en su límite de dispositivos y se conecta otro dispositivo: rechace el nuevo o acéptelo y desconecte el dispositivo más antiguo de esa cuenta. · Puerto · Protección extra simétrica opcional. El servidor genera una clave previamente compartida por cuenta; no se requiere llave manual. · Espacios para dispositivos por cuenta. Cada ranura tiene sus propias claves, configuración e IP del túnel. Utilice una configuración separada en cada dispositivo; La reutilización de una configuración comparte una única ranura. · Número de paquetes basura enviados antes del apretón de manos de AmneziaWG. · Datos basura antepuestos al paquete de protocolo de enlace inicial. · Datos basura antepuestos a la respuesta del apretón de manos. · Encabezado generado por el servidor para el paquete de cookies. · Encabezado generado por el servidor para el protocolo de enlace inicial. · Encabezado generado por el servidor para la respuesta del protocolo de enlace. · Encabezado generado por el servidor para paquetes de transporte. · Tamaño máximo de paquete basura, en bytes. · Tamaño mínimo de paquete basura, en bytes. · La clave pública del servidor se genera automáticamente cuando se guarda el entrante. · Notas

</details>

<a id="panel-template-24"></a>
<details>
<summary>form/protocol/dokodemo.html</summary>

[web/html/form/protocol/dokodemo.html](web/html/form/protocol/dokodemo.html)

Puerto de Destino · Red · Puerto · Puertos de Destino · Dirección de Destino · Seguir redireccionamiento

</details>

<a id="panel-template-25"></a>
<details>
<summary>form/protocol/gre.html</summary>

[web/html/form/protocol/gre.html](web/html/form/protocol/gre.html)

0 = valor predeterminado del kernel · Permitir que los clientes conectados se comuniquen entre sí · Permitir sin cifrar · también acepte GRE incluido en UDP (FOU), para pares detrás de un NAT que no puede pasar el protocolo 47. SÓLO LINUX Y OPENWRT: MikroTik, Cisco y Keenetic no implementan FOU, por lo que está separado del conmutador IPsec en lugar de estar incluido con él. Los compañeros que no lo utilizan no se ven afectados. Requiere que se complete la IP pública del par en la cuenta: un par que se deja en blanco (dinámico) siempre se sirve a través de GRE simple, porque el tráfico empaquetado en UDP no lleva nada del que el servidor pueda aprender una dirección cambiante. · Llegar también a clientes de otros entrantes (ambos entrantes deben habilitar esto) · Asignado automáticamente al guardar · Bloque contiguo gestionado automáticamente. Crece automáticamente a medida que se agregan clientes. · Cliente a Cliente · Entrante cruzado · Puerto FOU · Rango IP · IPsec PSK · Seguir aceptando túneles que llegan SIN IPsec. Desactive esto para requerir cifrado: los paquetes del protocolo básico 47 se descartan, por lo que cualquier enrutador que aún esté configurado para GRE simple deja de funcionar. Déjelo activado mientras migra los clientes existentes. · déjelo en 0 para permitir que el kernel elija, lo cual casi siempre es correcto: el valor correcto difiere según el modo (1476 para GRE simple, menos bajo FOU o IPsec) y el kernel ya sabe cuál se aplica. GRE no negocia MTU, así que configúrelo también en el enrutador si lo anula. · TTL externo de los paquetes encapsulados. · enrutadores pares · Encapsulación UDP · puerto UDP al que se vincula el escucha FOU. Debe coincidir con encap-dport en el par. · Limite de usuario · Envuelva el túnel en IPsec (modo de transporte ESP) en el demonio strongSwan compartido del panel. En el enrutador, este es un par IPsec más una política para el protocolo GRE con túnel=no. · Se permiten enrutadores pares por cuenta. Cada uno utiliza una dirección de túnel. Configure la IP pública de cada par en la cuenta del cliente. Zero reserva 16 plazas; máximo 64. · Clave previamente compartida para la autenticación del enrutador. Una clave se genera automáticamente; reemplácela si necesita una clave diferente. · FOU (encapsulación UDP) · Clave IPsec precompartida · IPsec

</details>

<a id="panel-template-26"></a>
<details>
<summary>form/protocol/http.html</summary>

[web/html/form/protocol/http.html](web/html/form/protocol/http.html)

Permitir transparente · Contraseña · Nombre de Usuario

</details>

<a id="panel-template-27"></a>
<details>
<summary>form/protocol/hysteria.html</summary>

[web/html/form/protocol/hysteria.html](web/html/form/protocol/hysteria.html)

Número de Clientes · Autenticación · Cliente · Correo electrónico · Versión

</details>

<a id="panel-template-28"></a>
<details>
<summary>form/protocol/ikev2.html</summary>

[web/html/form/protocol/ikev2.html](web/html/form/protocol/ikev2.html)

Anfitrión · Ninguno · Aceptar · Anuncie una dirección de servidor alternativa (un host de retransmisión/reenvío de puerto) en las credenciales exportadas y la información de la cuenta en lugar del host del panel. Agregue una entrada por punto final. · Permitir que los clientes conectados se comuniquen entre sí · Llegar también a clientes de otros entrantes (ambos entrantes deben habilitar esto) · Asignado automáticamente al guardar · Modo de autenticación · Bloque contiguo administrado automáticamente (10.6.x). Crece automáticamente a medida que se agregan clientes. · Fuente del certificado · Cliente a Cliente · Contenido · Entrante cruzado · EAP-MSCHAPv2 (nombre de usuario/contraseña) · Proxy externo · Generar · Generar certificado autofirmado · Cómo se autentican los clientes. EAP-MSCHAPv2 utiliza el nombre de usuario/contraseña de cada cuenta. PSK utiliza un secreto compartido para todos. EAP-TLS requiere un certificado de cliente por dispositivo. · Rango IP · Certificado mutuo (EAP-TLS) · Camino · PSK (secreto compartido) · Rechazar · Certificado TLS · Limite de usuario · Estrategia de límite de usuarios · Cuando una cuenta ya está en su límite de dispositivos y se conecta otro dispositivo: rechace el nuevo o acéptelo y desconecte el dispositivo más antiguo de esa cuenta. · Puerto · Certificado · servidor de detección automática IP · Ruta del certificado · Ruta clave · Dirección del servidor (SAN) · Certificado de servidor · Clave del servidor · secreto compartido para todos los clientes · Máximo de dispositivos simultáneos por cuenta, cada uno con su propia IP de túnel. Predeterminado 10, máximo 64. Cero reserva 16 direcciones IP por cuenta y no significa ilimitadas. · Utilice las rutas de certificado TLS del panel · Todos los dispositivos utilizan la misma clave previamente compartida. Este entrante tiene una cuenta que posee enrutamiento, cuota de tráfico y límites de dispositivo. Edite esa cuenta normalmente; Los dispositivos no ingresan nombres de usuario o contraseñas separados. · PSK usa una clave compartida para cada dispositivo · Caducado · Autofirmado · Clave previamente compartida · Notas

</details>

<a id="panel-template-29"></a>
<details>
<summary>form/protocol/l2tp.html</summary>

[web/html/form/protocol/l2tp.html](web/html/form/protocol/l2tp.html)

Anfitrión · Aceptar · Anuncie una dirección de servidor alternativa (un host de retransmisión/reenvío de puerto) en las credenciales exportadas y la información de la cuenta en lugar del host del panel. Agregue una entrada por punto final. · permitir que los clientes se conecten sin cifrado IPsec (L2TP sin formato en el puerto 1701) · Permitir que los clientes conectados se comuniquen entre sí · Permitir sin formato (sin PSK) · Llegar también a clientes de otros entrantes (ambos entrantes deben habilitar esto) · Cliente a Cliente · Entrante cruzado · Proxy externo · Rango IP · IPsec PSK · Rechazar · Limite de usuario · Estrategia de límite de usuarios · Cuando una cuenta ya está en su límite de dispositivos y se conecta otro dispositivo: rechace el nuevo o acéptelo y desconecte el dispositivo más antiguo de esa cuenta. · Puerto · Déjelo en blanco para asignar un rango automáticamente. Se agrega un nuevo rango cuando el rango actual está lleno. · Máximo de dispositivos simultáneos por cuenta, cada uno con su propia IP de túnel. Predeterminado 10, máximo 64. Cero reserva 16 direcciones IP por cuenta y no significa ilimitadas. · IPsec · Clave previamente compartida · Notas

</details>

<a id="panel-template-30"></a>
<details>
<summary>form/protocol/mtproto.html</summary>

[web/html/form/protocol/mtproto.html](web/html/form/protocol/mtproto.html)

Anfitrión · Puntos finales alternativos (un host de retransmisión/CDN: puerto) escritos en los enlaces tg:// de cada cuenta en lugar de la dirección de este servidor. Una cuenta con su propio conjunto de proxy externo usa eso en lugar de esto. Deje de utilizar el host del panel. · Proxy externo · Puerto · Una etiqueta de anuncio solo cuenta si el trafico pasa por los reles intermedios de Telegram, y esa ruta es una propiedad del proceso del proxy. Mientras este definida, todas las cuentas de esta entrada salen directamente desde este servidor y sus reglas de enrutamiento de salida no se aplican a ninguna. Telegram deriva la clave de sesion del proxy intermedio de la IP y el puerto de salida de este servidor, de modo que enviar ese trafico por Xray cambiaria el puerto y romperia el saludo. Borre la etiqueta de anuncio para enrutar esta entrada por Xray. · La etiqueta de anuncio desactiva el enrutamiento de Xray en esta entrada · Modo clasico · El transporte ofuscado original (sin prefijo en el secreto). Muy compatible, pero el mas facil de identificar para el DPI. Desactivado significa que el proxy rechaza el secreto simple. · Modo seguro (dd) · Modo de relleno aleatorio (prefijo dd en el secreto). Oculta al DPI los patrones de longitud de los paquetes. · Modo FakeTLS (ee) · FakeTLS (prefijo ee en el secreto): el trafico parece una sesion HTTPS normal hacia el dominio de abajo. Es el modo mas resistente a la censura. · Dominio FakeTLS · El dominio que suplantan los enlaces FakeTLS, codificado en cada secreto ee de esta entrada. Elija un sitio HTTPS real y accesible, creible y que no este bloqueado. Cambiarlo invalida los enlaces ee ya entregados. · Limite de usuario · Maximo de IP de cliente simultaneas por cuenta, aplicado por el propio proxy (la conexion sobrante se rechaza). El valor predeterminado es 10; 0 no significa sin limite, permite 16. Los dispositivos que comparten una IP tras NAT cuentan como uno. · Notas

</details>

<a id="panel-template-31"></a>
<details>
<summary>form/protocol/naive.html</summary>

[web/html/form/protocol/naive.html](web/html/form/protocol/naive.html)

Número de Clientes · 404 no encontrado · un directorio en este servidor que sirve como sitio estático. Necesita un index.html o la ruta raíz devuelve una lista de directorio, lo que ningún sitio web real hace. Todo el contenido del directorio es de lectura pública, así que no apunte a nada que no publicaría. · Directorio · Cadena fija · Mascarada · Red · Contraseña · Cuerpo de respuesta · Devuelto palabra por palabra para cada ruta, por lo que todo el sitio es una página. Bien como marcador de posición rápido, débil como camuflaje: un host que responde a cada URL con bytes idénticos es fácil de detectar. · Proxy inverso · Archivos estáticos · TCP, UDP (ambos) · El sitio a retransmitir. Elija uno que sea plausible para el nombre de host de este servidor, que se cargue rápidamente y que no esté bloqueado donde están sus usuarios: cada solicitud no autenticada, incluida la de un censor, se obtiene en vivo de él. Las solicitudes se realizan desde este servidor, por lo que su dirección es la que ve el sitio ascendente. · Tipo · URL ascendente · Nombre de Usuario · Qué obtienen los visitantes no autenticados. 404 devuelve un simple No encontrado. Static Files sirve un directorio desde el disco de este servidor. Reverse Proxy busca un sitio real y lo transmite, que es la opción más convincente y la que debe elegir si tiene un sitio al que apuntar. Cadena fija devuelve un cuerpo enlatado para cada ruta. · Qué versión de HTTP habla el oyente. TCP sirve a HTTP/2 sobre TLS, que es lo que el cliente ingenuo usa de forma predeterminada y lo que se integra en todas partes. UDP sirve HTTP/3 sobre QUIC: más rápido en una ruta con pérdidas, pero algunas redes aceleran o bloquean UDP/443 por completo. Servir a ambos permite al cliente elegir y recurrir por sí solo. · Cliente · Correo electrónico · NaiveProxy utiliza la autenticación básica HTTP. La codificación Base64 no es encriptación. El detector de texto sin formato A pertenece únicamente detrás de un terminador TLS confiable; exponerlo a Internet revela las contraseñas de las cuentas. · Sin TLS, cada contraseña de cuenta se envía sin cifrar

</details>

<a id="panel-template-32"></a>
<details>
<summary>form/protocol/openconnect.html</summary>

[web/html/form/protocol/openconnect.html](web/html/form/protocol/openconnect.html)

Anfitrión · Ninguno · Aceptar · Anuncie una dirección de servidor alternativa (un host de retransmisión/reenvío de puerto) en las credenciales exportadas y la información de la cuenta en lugar del host del panel. Agregue una entrada por punto final. · Permitir que los clientes conectados se comuniquen entre sí · Llegar también a clientes de otros entrantes (ambos entrantes deben habilitar esto) · Asignado automáticamente al guardar · Bloque contiguo administrado automáticamente (10.4.x). Crece automáticamente a medida que se agregan clientes. · Fuente del certificado · Cliente a Cliente · Contenido · Entrante cruzado · Proxy externo · Generar certificado autofirmado · Rango IP · Camino · Rechazar · Certificado TLS · Limite de usuario · Estrategia de límite de usuarios · Cuando una cuenta ya está en su límite de dispositivos y se conecta otro dispositivo: rechace el nuevo o acéptelo y desconecte el dispositivo más antiguo de esa cuenta. · Puerto · Certificado · Ruta del certificado · Ruta clave · Certificado de servidor · Clave del servidor · Máximo de dispositivos simultáneos por cuenta, cada uno con su propia IP de túnel. Predeterminado 10, máximo 64. Cero reserva 16 direcciones IP por cuenta y no significa ilimitadas. · Utilice las rutas de certificado TLS del panel · Caducado · Autofirmado · Notas

</details>

<a id="panel-template-33"></a>
<details>
<summary>form/protocol/openvpn.html</summary>

[web/html/form/protocol/openvpn.html](web/html/form/protocol/openvpn.html)

Anfitrión · Aceptar · AEAD, moderno · Todos los dispositivos · Permitir que los clientes conectados se comuniquen entre sí · Llegar también a clientes de otros entrantes (ambos entrantes deben habilitar esto) · Asignado automáticamente al guardar · CBC, heredado · Fuente del certificado · Certificados · Configuración del cliente · Cliente a Cliente · Contenido · Contenido: pegar o generar PEM almacenado en el panel. Rutas de archivos: apunte OpenVPN a los archivos de certificados existentes que ya se encuentran en el servidor; no se genera ni escribe nada. · Entrante cruzado · Personalizado · Proxy externo · Rutas de archivo · Nombre descriptivo · Generar CA autofirmada · Rango IP · Nombre que se muestra para el perfil importado en OpenVPN Connect, escrito en el .ovpn como `setenv FRIENDLY_NAME`. Déjelo en blanco para omitirlo y la aplicación volverá al nombre del archivo. · Nuevos dispositivos · Dispositivos antiguos · Rechazar · Configuración TCP (.ovpn) · Configuración UDP (.ovpn) · Limite de usuario · Estrategia de límite de usuarios · Cuando una cuenta ya está en su límite de dispositivos y se conecta otro dispositivo: rechace el nuevo o acéptelo y desconecte el dispositivo más antiguo de esa cuenta. · envuelva el canal de control TLS en una clave previamente compartida, que oculta el protocolo de enlace de las sondas. Opcional: apágalo y no se necesita llave. Cambiar esto en una entrada en vivo significa que cada cliente debe volver a importar su perfil. · Puerto · Generado automáticamente · Generado automáticamente a partir de CA · Bloque de direcciones administrado automáticamente. UDP usa 10.2.x y TCP usa el rango 10.3.x correspondiente. El bloque crece a medida que se agregan clientes. · Archivo de certificado CA · CA Clave · Modo · Certificado de servidor · Archivo de certificado de servidor · Clave del servidor · Archivo de clave del servidor · Máximo de dispositivos simultáneos por cuenta, cada uno con su propia IP de túnel. Predeterminado 10, máximo 64. Cero reserva 16 direcciones IP por cuenta y no significa ilimitadas. · TLS-Archivo de clave de cripta · Certificado CA · clave tls-crypt · Notas

</details>

<a id="panel-template-34"></a>
<details>
<summary>form/protocol/pptp.html</summary>

[web/html/form/protocol/pptp.html](web/html/form/protocol/pptp.html)

Anfitrión · Aceptar · Anuncie una dirección de servidor alternativa (un host de retransmisión/reenvío de puerto) en las credenciales exportadas y la información de la cuenta en lugar del host del panel. Agregue una entrada por punto final. · Permitir que los clientes conectados se comuniquen entre sí · Llegar también a clientes de otros entrantes (ambos entrantes deben habilitar esto) · Cliente a Cliente · Entrante cruzado · Proxy externo · Rango IP · Rechazar · Limite de usuario · Estrategia de límite de usuarios · Cuando una cuenta ya está en su límite de dispositivos y se conecta otro dispositivo: rechace el nuevo o acéptelo y desconecte el dispositivo más antiguo de esa cuenta. · Puerto · Déjelo en blanco para asignar un rango automáticamente. Se agrega un nuevo rango cuando el rango actual está lleno. · Máximo de dispositivos simultáneos por cuenta, cada uno con su propia IP de túnel. Predeterminado 10, máximo 64. Cero reserva 16 direcciones IP por cuenta y no significa ilimitadas. · Notas

</details>

<a id="panel-template-35"></a>
<details>
<summary>form/protocol/shadowsocks.html</summary>

[web/html/form/protocol/shadowsocks.html](web/html/form/protocol/shadowsocks.html)

Encriptación · Número de Clientes · Contraseña · Cliente · Correo electrónico · Red · Restablecer

</details>

<a id="panel-template-36"></a>
<details>
<summary>form/protocol/socks.html</summary>

[web/html/form/protocol/socks.html](web/html/form/protocol/socks.html)

Habilitar · Contraseña · Nombre de Usuario

</details>

<a id="panel-template-37"></a>
<details>
<summary>form/protocol/ssh.html</summary>

[web/html/form/protocol/ssh.html](web/html/form/protocol/ssh.html)

Anfitrión · Aceptar · Puntos finales alternativos (un host de retransmisión/CDN: puerto) escritos en la configuración del cliente generada en lugar de la dirección de este servidor. Deje de utilizar el host del panel. · Proxy externo · Límite de IP · Estrategia de límite de IP · Rechazar · Cuando una cuenta ya está en su límite de IP y se conecta una nueva IP de cliente: rechazar la nueva, o aceptarla y desconectar la IP más antigua de esa cuenta (todas sus sesiones). · Puerto · Máximo de IP de origen simultáneo por cuenta: predeterminado 10, máximo 64, cero ilimitado. Los dispositivos detrás de una NAT cuentan como una IP. Al límite, rechazar la nueva IP o desalojar la IP más antigua. · Notas

</details>

<a id="panel-template-38"></a>
<details>
<summary>form/protocol/sstp.html</summary>

[web/html/form/protocol/sstp.html](web/html/form/protocol/sstp.html)

Anfitrión · Ninguno · Aceptar · Anuncie una dirección de servidor alternativa (un host de retransmisión/reenvío de puerto) en las credenciales exportadas y la información de la cuenta en lugar del host del panel. Agregue una entrada por punto final. · Permitir que los clientes conectados se comuniquen entre sí · Llegar también a clientes de otros entrantes (ambos entrantes deben habilitar esto) · Asignado automáticamente al guardar · Bloque contiguo administrado automáticamente (10.5.x). Crece automáticamente a medida que se agregan clientes. · Fuente del certificado · Cliente a Cliente · Contenido · Entrante cruzado · Proxy externo · Generar certificado autofirmado · Rango IP · Camino · Rechazar · Certificado TLS · Limite de usuario · Estrategia de límite de usuarios · Cuando una cuenta ya está en su límite de dispositivos y se conecta otro dispositivo: rechace el nuevo o acéptelo y desconecte el dispositivo más antiguo de esa cuenta. · Puerto · Certificado · Ruta del certificado · Ruta clave · Certificado de servidor · Clave del servidor · Máximo de dispositivos simultáneos por cuenta, cada uno con su propia IP de túnel. Predeterminado 10, máximo 64. Cero reserva 16 direcciones IP por cuenta y no significa ilimitadas. · Utilice las rutas de certificado TLS del panel · Caducado · Autofirmado · Notas

</details>

<a id="panel-template-39"></a>
<details>
<summary>form/protocol/trojan.html</summary>

[web/html/form/protocol/trojan.html](web/html/form/protocol/trojan.html)

Número de Clientes · Contraseña · Cliente · Correo electrónico · Reservas · Camino

</details>

<a id="panel-template-40"></a>
<details>
<summary>form/protocol/tuic.html</summary>

[web/html/form/protocol/tuic.html](web/html/form/protocol/tuic.html)

Número de Clientes · UUID · Apretón de manos 0-RTT · Tiempo de espera de autenticación · Control de congestión · Latido del corazón · cuánto tiempo puede permanecer sin autenticar una conexión recién abierta antes de que el servidor la abandone. Lo corto es bueno: es lo que impide que un par no autenticado mantenga abierto el estado QUIC. Auméntelo solo si los clientes en una ruta muy lenta se desconectan antes de que terminen de autenticarse. · Intervalo entre paquetes keepalive en una conexión inactiva. Estos son los que mantienen vivo un NAT o un mapeo de firewall para que un túnel inactivo no se apague silenciosamente. El más bajo es más robusto detrás de una NAT agresiva y cuesta un poco más de batería y tráfico. · Contraseña · Controlador de congestión QUIC para este oyente. BBR generalmente gana en una ruta con pérdidas o de larga distancia porque acelera el ancho de banda medido en lugar de retroceder en cada paquete perdido, que es lo que hace que valga la pena usar TUIC en primer lugar. Cubic es el valor predeterminado seguro y bien comprendido y coincide con lo que hacen los flujos TCP de la red. New Reno es más antiguo y más suave, útil principalmente cuando BBR desplaza el resto del tráfico en un enlace pequeño. · segundos · UDP Tiempo de espera · Cliente · Correo electrónico · Tiempo de espera de inactividad del lado del servidor para una asociación UDP. Deje suficiente tiempo para juegos inactivos o sesiones de voz. · Permita que un cliente que regresa envíe su primera solicitud con el paquete de apertura. Esto ahorra un viaje de ida y vuelta, pero la primera solicitud se puede volver a reproducir. Habilítelo solo si el cliente lo admite. · Los clientes deben configurar ALPN en h3 · TUIC requiere h3 en ALPN. Los enlaces generados ya lo incluyen. Al ingresar un perfil manualmente, establezca este valor para evitar una falla en el protocolo de enlace TLS.

</details>

<a id="panel-template-41"></a>
<details>
<summary>form/protocol/tun.html</summary>

[web/html/form/protocol/tun.html](web/html/form/protocol/tun.html)

Nombre de la interfaz · MTU IPv4 · Automático · Salidas automáticas · Tabla de enrutamiento automático · Servidores DNS · Puerta de enlace · Unidad Máxima de Transmisión. El tamaño máximo de los paquetes de datos. El valor predeterminado es 1500 · El nombre de la interfaz TUN. El valor predeterminado es 'xray0' · Nivel de Usuario · Todas las conexiones realizadas a través de este entrada utilizarán este nivel de usuario. El valor predeterminado es 0

</details>

<a id="panel-template-42"></a>
<details>
<summary>form/protocol/vless.html</summary>

[web/html/form/protocol/vless.html](web/html/form/protocol/vless.html)

Encriptación · Ninguno · Número de Clientes · Borrar · Flujo · Obtener nuevas claves · ML-KEM-768 (poscuántico) · Aleatorio · Restablecer · VLESS sobre TLS o REALIDAD en un transporte TCP quiere xtls-rprx-vision. Déjelo en Ninguno para cualquier otro transporte. · X25519 (no poscuántico) · Cliente · Configuración del Cliente · Configuración del protocolo que se aplica a todas las cuentas atendidas en esta entrada. · Correo electrónico · Reservas · Vision Semilla · Configuraciones de Seguridad · Camino

</details>

<a id="panel-template-43"></a>
<details>
<summary>form/protocol/vmess.html</summary>

[web/html/form/protocol/vmess.html](web/html/form/protocol/vmess.html)

Número de Clientes · Cliente · Correo electrónico · Seguridad

</details>

<a id="panel-template-44"></a>
<details>
<summary>form/protocol/wgc.html</summary>

[web/html/form/protocol/wgc.html](web/html/form/protocol/wgc.html)

Anfitrión · Aceptar · Permitir que los clientes conectados se comuniquen entre sí · Llegar también a clientes de otros entrantes (ambos entrantes deben habilitar esto) · Puntos finales alternativos (un host de retransmisión/CDN: puerto) escritos en la configuración del cliente generada y en el QR en lugar de la dirección de este servidor. Los clientes marcan el primero que funciona. Deje de utilizar el host del panel. · Asignado automáticamente al guardar · Bloque contiguo administrado automáticamente (10.7.x). Crece automáticamente a medida que se agregan clientes. · Cliente a Cliente · Entrante cruzado · Proxy externo · Rango IP · Clave previamente compartida · Rechazar · Clave pública del servidor · Limite de usuario · Estrategia de límite de usuarios · Cuando una cuenta ya está en su límite de dispositivos y se conecta otro dispositivo: rechace el nuevo o acéptelo y desconecte el dispositivo más antiguo de esa cuenta. · Puerto · Protección extra simétrica opcional. El servidor genera una clave previamente compartida por cuenta; no se requiere llave manual. · Espacios para dispositivos por cuenta. Cada ranura tiene sus propias claves, configuración e IP del túnel. Utilice una configuración separada en cada dispositivo; La reutilización de una configuración comparte una única ranura. · La clave pública del servidor se genera automáticamente cuando se guarda el entrante. · Notas

</details>

<a id="panel-template-45"></a>
<details>
<summary>form/protocol/wireguard.html</summary>

[web/html/form/protocol/wireguard.html](web/html/form/protocol/wireguard.html)

Mantener vivo · Sin túnel de núcleo · Compañeros · IP permitidas · Red de clientes · El grupo del que salen las direcciones de túnel de los clientes. Su primera dirección pertenece a esta entrada, así que un /24 sirve a 253 dispositivos. · Dispositivos por cliente · Cuántos pares de claves recibe cada cuenta. Dos dispositivos WireGuard no pueden compartir uno. · Xray no informa del tráfico por peer de WireGuard, así que un cliente de esta entrada no acumula uso: su cuota nunca se agota y nunca aparece en línea. La caducidad, el interruptor y el borrado sí funcionan. · Clave precompartida · Llave pública · Llave secreta · Restablecer

</details>

<a id="panel-template-46"></a>
<details>
<summary>form/protocol_legacy/awg.html</summary>

[web/html/form/protocol_legacy/awg.html](web/html/form/protocol_legacy/awg.html)

Anfitrión · Aceptar · Permitir que los clientes conectados se comuniquen entre sí · Llegar también a clientes de otros entrantes (ambos entrantes deben habilitar esto) · Puntos finales alternativos (un host de retransmisión/CDN: puerto) escritos en la configuración del cliente generada y en el QR en lugar de la dirección de este servidor. Los clientes marcan el primero que funciona. Deje de utilizar el host del panel. · Asignado automáticamente al guardar · Bloque contiguo gestionado automáticamente. Crece automáticamente a medida que se agregan clientes. · Cliente a Cliente · Entrante cruzado · Parámetros de ofuscación de DPI. Estos deben coincidir en el cliente, que la configuración generada y el QR incrustan automáticamente, por lo que rara vez es necesario tocarlos. Los encabezados mágicos (H1-H4) los crea el servidor. · Proxy externo · Rango IP · Clave previamente compartida · Rechazar · Clave pública del servidor · Limite de usuario · Estrategia de límite de usuarios · Cuando una cuenta ya está en su límite de dispositivos y se conecta otro dispositivo: rechace el nuevo o acéptelo y desconecte el dispositivo más antiguo de esa cuenta. · Puerto · Protección extra simétrica opcional. El servidor genera una clave previamente compartida por cuenta; no se requiere llave manual. · Espacios para dispositivos por cuenta. Cada ranura tiene sus propias claves, configuración e IP del túnel. Utilice una configuración separada en cada dispositivo; La reutilización de una configuración comparte una única ranura. · Número de paquetes basura enviados antes del apretón de manos de AmneziaWG. · Datos basura antepuestos al paquete de protocolo de enlace inicial. · Datos basura antepuestos a la respuesta del apretón de manos. · Encabezado generado por el servidor para el paquete de cookies. · Encabezado generado por el servidor para el protocolo de enlace inicial. · Encabezado generado por el servidor para la respuesta del protocolo de enlace. · Encabezado generado por el servidor para paquetes de transporte. · Tamaño máximo de paquete basura, en bytes. · Tamaño mínimo de paquete basura, en bytes. · La clave pública del servidor se genera automáticamente cuando se guarda el entrante. · Notas

</details>

<a id="panel-template-47"></a>
<details>
<summary>form/protocol_legacy/gre.html</summary>

[web/html/form/protocol_legacy/gre.html](web/html/form/protocol_legacy/gre.html)

0 = valor predeterminado del kernel · Permitir que los clientes conectados se comuniquen entre sí · Permitir sin cifrar · también acepte GRE incluido en UDP (FOU), para pares detrás de un NAT que no puede pasar el protocolo 47. SÓLO LINUX Y OPENWRT: MikroTik, Cisco y Keenetic no implementan FOU, por lo que está separado del conmutador IPsec en lugar de estar incluido con él. Los compañeros que no lo utilizan no se ven afectados. Requiere que se complete la IP pública del par en la cuenta: un par que se deja en blanco (dinámico) siempre se sirve a través de GRE simple, porque el tráfico empaquetado en UDP no lleva nada del que el servidor pueda aprender una dirección cambiante. · Llegar también a clientes de otros entrantes (ambos entrantes deben habilitar esto) · Asignado automáticamente al guardar · Bloque contiguo gestionado automáticamente. Crece automáticamente a medida que se agregan clientes. · Cliente a Cliente · Entrante cruzado · Puerto FOU · Rango IP · IPsec PSK · Seguir aceptando túneles que llegan SIN IPsec. Desactive esto para requerir cifrado: los paquetes del protocolo básico 47 se descartan, por lo que cualquier enrutador que aún esté configurado para GRE simple deja de funcionar. Déjelo activado mientras migra los clientes existentes. · déjelo en 0 para permitir que el kernel elija, lo cual casi siempre es correcto: el valor correcto difiere según el modo (1476 para GRE simple, menos bajo FOU o IPsec) y el kernel ya sabe cuál se aplica. GRE no negocia MTU, así que configúrelo también en el enrutador si lo anula. · TTL externo de los paquetes encapsulados. · enrutadores pares · Encapsulación UDP · puerto UDP al que se vincula el escucha FOU. Debe coincidir con encap-dport en el par. · Limite de usuario · Envuelva el túnel en IPsec (modo de transporte ESP) en el demonio strongSwan compartido del panel. En el enrutador, este es un par IPsec más una política para el protocolo GRE con túnel=no. · Se permiten enrutadores pares por cuenta. Cada uno utiliza una dirección de túnel. Configure la IP pública de cada par en la cuenta del cliente. Zero reserva 16 plazas; máximo 64. · Clave previamente compartida para la autenticación del enrutador. Una clave se genera automáticamente; reemplácela si necesita una clave diferente. · FOU (encapsulación UDP) · Clave IPsec precompartida · IPsec

</details>

<a id="panel-template-48"></a>
<details>
<summary>form/protocol_legacy/ikev2.html</summary>

[web/html/form/protocol_legacy/ikev2.html](web/html/form/protocol_legacy/ikev2.html)

Anfitrión · Ninguno · Aceptar · Anuncie una dirección de servidor alternativa (un host de retransmisión/reenvío de puerto) en las credenciales exportadas y la información de la cuenta en lugar del host del panel. Agregue una entrada por punto final. · Permitir que los clientes conectados se comuniquen entre sí · Llegar también a clientes de otros entrantes (ambos entrantes deben habilitar esto) · Asignado automáticamente al guardar · Modo de autenticación · Bloque contiguo administrado automáticamente (10.6.x). Crece automáticamente a medida que se agregan clientes. · Fuente del certificado · Cliente a Cliente · Contenido · Entrante cruzado · EAP-MSCHAPv2 (nombre de usuario/contraseña) · Proxy externo · Generar · Generar certificado autofirmado · Cómo se autentican los clientes. EAP-MSCHAPv2 utiliza el nombre de usuario/contraseña de cada cuenta. PSK utiliza un secreto compartido para todos. EAP-TLS requiere un certificado de cliente por dispositivo. · Rango IP · Certificado mutuo (EAP-TLS) · Camino · PSK (secreto compartido) · Rechazar · Certificado TLS · Limite de usuario · Estrategia de límite de usuarios · Cuando una cuenta ya está en su límite de dispositivos y se conecta otro dispositivo: rechace el nuevo o acéptelo y desconecte el dispositivo más antiguo de esa cuenta. · Puerto · Certificado · servidor de detección automática IP · Ruta del certificado · Ruta clave · Dirección del servidor (SAN) · Certificado de servidor · Clave del servidor · secreto compartido para todos los clientes · Máximo de dispositivos simultáneos por cuenta, cada uno con su propia IP de túnel. Predeterminado 10, máximo 64. Cero reserva 16 direcciones IP por cuenta y no significa ilimitadas. · Utilice las rutas de certificado TLS del panel · Todos los dispositivos utilizan la misma clave previamente compartida. Este entrante tiene una cuenta que posee enrutamiento, cuota de tráfico y límites de dispositivo. Edite esa cuenta normalmente; Los dispositivos no ingresan nombres de usuario o contraseñas separados. · PSK usa una clave compartida para cada dispositivo · Caducado · Autofirmado · Clave previamente compartida · Notas

</details>

<a id="panel-template-49"></a>
<details>
<summary>form/protocol_legacy/l2tp.html</summary>

[web/html/form/protocol_legacy/l2tp.html](web/html/form/protocol_legacy/l2tp.html)

Anfitrión · Aceptar · Anuncie una dirección de servidor alternativa (un host de retransmisión/reenvío de puerto) en las credenciales exportadas y la información de la cuenta en lugar del host del panel. Agregue una entrada por punto final. · permitir que los clientes se conecten sin cifrado IPsec (L2TP sin formato en el puerto 1701) · Permitir que los clientes conectados se comuniquen entre sí · Permitir sin formato (sin PSK) · Llegar también a clientes de otros entrantes (ambos entrantes deben habilitar esto) · Cliente a Cliente · Entrante cruzado · Proxy externo · Rango IP · IPsec PSK · Rechazar · Limite de usuario · Estrategia de límite de usuarios · Cuando una cuenta ya está en su límite de dispositivos y se conecta otro dispositivo: rechace el nuevo o acéptelo y desconecte el dispositivo más antiguo de esa cuenta. · Puerto · Déjelo en blanco para asignar un rango automáticamente. Se agrega un nuevo rango cuando el rango actual está lleno. · Máximo de dispositivos simultáneos por cuenta, cada uno con su propia IP de túnel. Predeterminado 10, máximo 64. Cero reserva 16 direcciones IP por cuenta y no significa ilimitadas. · IPsec · Clave previamente compartida · Notas

</details>

<a id="panel-template-50"></a>
<details>
<summary>form/protocol_legacy/mtproto.html</summary>

[web/html/form/protocol_legacy/mtproto.html](web/html/form/protocol_legacy/mtproto.html)

Anfitrión · Puntos finales alternativos (un host de retransmisión/CDN: puerto) escritos en los enlaces tg:// de cada cuenta en lugar de la dirección de este servidor. Una cuenta con su propio conjunto de proxy externo usa eso en lugar de esto. Deje de utilizar el host del panel. · Proxy externo · Puerto · Una etiqueta de anuncio solo cuenta si el trafico pasa por los reles intermedios de Telegram, y esa ruta es una propiedad del proceso del proxy. Mientras este definida, todas las cuentas de esta entrada salen directamente desde este servidor y sus reglas de enrutamiento de salida no se aplican a ninguna. Telegram deriva la clave de sesion del proxy intermedio de la IP y el puerto de salida de este servidor, de modo que enviar ese trafico por Xray cambiaria el puerto y romperia el saludo. Borre la etiqueta de anuncio para enrutar esta entrada por Xray. · La etiqueta de anuncio desactiva el enrutamiento de Xray en esta entrada · Modo clasico · El transporte ofuscado original (sin prefijo en el secreto). Muy compatible, pero el mas facil de identificar para el DPI. Desactivado significa que el proxy rechaza el secreto simple. · Modo seguro (dd) · Modo de relleno aleatorio (prefijo dd en el secreto). Oculta al DPI los patrones de longitud de los paquetes. · Modo FakeTLS (ee) · FakeTLS (prefijo ee en el secreto): el trafico parece una sesion HTTPS normal hacia el dominio de abajo. Es el modo mas resistente a la censura. · Dominio FakeTLS · El dominio que suplantan los enlaces FakeTLS, codificado en cada secreto ee de esta entrada. Elija un sitio HTTPS real y accesible, creible y que no este bloqueado. Cambiarlo invalida los enlaces ee ya entregados. · Limite de usuario · Maximo de IP de cliente simultaneas por cuenta, aplicado por el propio proxy (la conexion sobrante se rechaza). El valor predeterminado es 10; 0 no significa sin limite, permite 16. Los dispositivos que comparten una IP tras NAT cuentan como uno. · Notas

</details>

<a id="panel-template-51"></a>
<details>
<summary>form/protocol_legacy/openconnect.html</summary>

[web/html/form/protocol_legacy/openconnect.html](web/html/form/protocol_legacy/openconnect.html)

Anfitrión · Ninguno · Aceptar · Anuncie una dirección de servidor alternativa (un host de retransmisión/reenvío de puerto) en las credenciales exportadas y la información de la cuenta en lugar del host del panel. Agregue una entrada por punto final. · Permitir que los clientes conectados se comuniquen entre sí · Llegar también a clientes de otros entrantes (ambos entrantes deben habilitar esto) · Asignado automáticamente al guardar · Bloque contiguo administrado automáticamente (10.4.x). Crece automáticamente a medida que se agregan clientes. · Fuente del certificado · Cliente a Cliente · Contenido · Entrante cruzado · Proxy externo · Generar certificado autofirmado · Rango IP · Camino · Rechazar · Certificado TLS · Limite de usuario · Estrategia de límite de usuarios · Cuando una cuenta ya está en su límite de dispositivos y se conecta otro dispositivo: rechace el nuevo o acéptelo y desconecte el dispositivo más antiguo de esa cuenta. · Puerto · Certificado · Ruta del certificado · Ruta clave · Certificado de servidor · Clave del servidor · Máximo de dispositivos simultáneos por cuenta, cada uno con su propia IP de túnel. Predeterminado 10, máximo 64. Cero reserva 16 direcciones IP por cuenta y no significa ilimitadas. · Utilice las rutas de certificado TLS del panel · Caducado · Autofirmado · Notas

</details>

<a id="panel-template-52"></a>
<details>
<summary>form/protocol_legacy/openvpn.html</summary>

[web/html/form/protocol_legacy/openvpn.html](web/html/form/protocol_legacy/openvpn.html)

Anfitrión · Aceptar · Todos los dispositivos · Permitir que los clientes conectados se comuniquen entre sí · Llegar también a clientes de otros entrantes (ambos entrantes deben habilitar esto) · Asignado automáticamente al guardar · Fuente del certificado · Certificados · Configuración del cliente · Cliente a Cliente · Contenido · Contenido: pegar o generar PEM almacenado en el panel. Rutas de archivos: apunte OpenVPN a los archivos de certificados existentes que ya se encuentran en el servidor; no se genera ni escribe nada. · Entrante cruzado · Personalizado · Proxy externo · Rutas de archivo · Nombre descriptivo · Generar CA autofirmada · Rango IP · Nombre que se muestra para el perfil importado en OpenVPN Connect, escrito en el .ovpn como `setenv FRIENDLY_NAME`. Déjelo en blanco para omitirlo y la aplicación volverá al nombre del archivo. · Nuevos dispositivos · Dispositivos antiguos · Rechazar · Configuración TCP (.ovpn) · Configuración UDP (.ovpn) · Limite de usuario · Estrategia de límite de usuarios · Cuando una cuenta ya está en su límite de dispositivos y se conecta otro dispositivo: rechace el nuevo o acéptelo y desconecte el dispositivo más antiguo de esa cuenta. · envuelva el canal de control TLS en una clave previamente compartida, que oculta el protocolo de enlace de las sondas. Opcional: apágalo y no se necesita llave. Cambiar esto en una entrada en vivo significa que cada cliente debe volver a importar su perfil. · Puerto · AEAD — moderno · Generado automáticamente · Generado automáticamente a partir de CA · Bloque de direcciones administrado automáticamente. UDP usa 10.2.x y TCP usa el rango 10.3.x correspondiente. El bloque crece a medida que se agregan clientes. · Archivo de certificado CA · CA Clave · CBC — legado · Modo · Certificado de servidor · Archivo de certificado de servidor · Clave del servidor · Archivo de clave del servidor · Máximo de dispositivos simultáneos por cuenta, cada uno con su propia IP de túnel. Predeterminado 10, máximo 64. Cero reserva 16 direcciones IP por cuenta y no significa ilimitadas. · TLS-Archivo de clave de cripta · Certificado CA · clave tls-crypt · Notas

</details>

<a id="panel-template-53"></a>
<details>
<summary>form/protocol_legacy/pptp.html</summary>

[web/html/form/protocol_legacy/pptp.html](web/html/form/protocol_legacy/pptp.html)

Anfitrión · Aceptar · Anuncie una dirección de servidor alternativa (un host de retransmisión/reenvío de puerto) en las credenciales exportadas y la información de la cuenta en lugar del host del panel. Agregue una entrada por punto final. · Permitir que los clientes conectados se comuniquen entre sí · Llegar también a clientes de otros entrantes (ambos entrantes deben habilitar esto) · Cliente a Cliente · Entrante cruzado · Proxy externo · Rango IP · Rechazar · Limite de usuario · Estrategia de límite de usuarios · Cuando una cuenta ya está en su límite de dispositivos y se conecta otro dispositivo: rechace el nuevo o acéptelo y desconecte el dispositivo más antiguo de esa cuenta. · Puerto · Déjelo en blanco para asignar un rango automáticamente. Se agrega un nuevo rango cuando el rango actual está lleno. · Máximo de dispositivos simultáneos por cuenta, cada uno con su propia IP de túnel. Predeterminado 10, máximo 64. Cero reserva 16 direcciones IP por cuenta y no significa ilimitadas. · Notas

</details>

<a id="panel-template-54"></a>
<details>
<summary>form/protocol_legacy/ssh.html</summary>

[web/html/form/protocol_legacy/ssh.html](web/html/form/protocol_legacy/ssh.html)

Anfitrión · Aceptar · Puntos finales alternativos (un host de retransmisión/CDN: puerto) escritos en la configuración del cliente generada en lugar de la dirección de este servidor. Deje de utilizar el host del panel. · Proxy externo · Límite de IP · Estrategia de límite de IP · Rechazar · Cuando una cuenta ya está en su límite de IP y se conecta una nueva IP de cliente: rechazar la nueva, o aceptarla y desconectar la IP más antigua de esa cuenta (todas sus sesiones). · Puerto · Máximo de IP de origen simultáneo por cuenta: predeterminado 10, máximo 64, cero ilimitado. Los dispositivos detrás de una NAT cuentan como una IP. Al límite, rechazar la nueva IP o desalojar la IP más antigua. · Notas

</details>

<a id="panel-template-55"></a>
<details>
<summary>form/protocol_legacy/sstp.html</summary>

[web/html/form/protocol_legacy/sstp.html](web/html/form/protocol_legacy/sstp.html)

Anfitrión · Ninguno · Aceptar · Anuncie una dirección de servidor alternativa (un host de retransmisión/reenvío de puerto) en las credenciales exportadas y la información de la cuenta en lugar del host del panel. Agregue una entrada por punto final. · Permitir que los clientes conectados se comuniquen entre sí · Llegar también a clientes de otros entrantes (ambos entrantes deben habilitar esto) · Asignado automáticamente al guardar · Bloque contiguo administrado automáticamente (10.5.x). Crece automáticamente a medida que se agregan clientes. · Fuente del certificado · Cliente a Cliente · Contenido · Entrante cruzado · Proxy externo · Generar certificado autofirmado · Rango IP · Camino · Rechazar · Certificado TLS · Limite de usuario · Estrategia de límite de usuarios · Cuando una cuenta ya está en su límite de dispositivos y se conecta otro dispositivo: rechace el nuevo o acéptelo y desconecte el dispositivo más antiguo de esa cuenta. · Puerto · Certificado · Ruta del certificado · Ruta clave · Certificado de servidor · Clave del servidor · Máximo de dispositivos simultáneos por cuenta, cada uno con su propia IP de túnel. Predeterminado 10, máximo 64. Cero reserva 16 direcciones IP por cuenta y no significa ilimitadas. · Utilice las rutas de certificado TLS del panel · Caducado · Autofirmado · Notas

</details>

<a id="panel-template-56"></a>
<details>
<summary>form/protocol_legacy/vless.html</summary>

[web/html/form/protocol_legacy/vless.html](web/html/form/protocol_legacy/vless.html)

Encriptación · Ninguno · Número de Clientes · Borrar · Flujo · Obtener nuevas claves · ML-KEM-768 (poscuántico) · Aleatorio · Restablecer · VLESS sobre TLS o REALIDAD en un transporte TCP quiere xtls-rprx-vision. Déjelo en Ninguno para cualquier otro transporte. · X25519 (no poscuántico) · Cliente · Configuración del Cliente · Configuración del protocolo que se aplica a todas las cuentas atendidas en esta entrada. · Correo electrónico · Reservas · Vision Semilla · Configuraciones de Seguridad · Camino

</details>

<a id="panel-template-57"></a>
<details>
<summary>form/protocol_legacy/wgc.html</summary>

[web/html/form/protocol_legacy/wgc.html](web/html/form/protocol_legacy/wgc.html)

Anfitrión · Aceptar · Permitir que los clientes conectados se comuniquen entre sí · Llegar también a clientes de otros entrantes (ambos entrantes deben habilitar esto) · Puntos finales alternativos (un host de retransmisión/CDN: puerto) escritos en la configuración del cliente generada y en el QR en lugar de la dirección de este servidor. Los clientes marcan el primero que funciona. Deje de utilizar el host del panel. · Asignado automáticamente al guardar · Bloque contiguo administrado automáticamente (10.7.x). Crece automáticamente a medida que se agregan clientes. · Cliente a Cliente · Entrante cruzado · Proxy externo · Rango IP · Clave previamente compartida · Rechazar · Clave pública del servidor · Limite de usuario · Estrategia de límite de usuarios · Cuando una cuenta ya está en su límite de dispositivos y se conecta otro dispositivo: rechace el nuevo o acéptelo y desconecte el dispositivo más antiguo de esa cuenta. · Puerto · Protección extra simétrica opcional. El servidor genera una clave previamente compartida por cuenta; no se requiere llave manual. · Espacios para dispositivos por cuenta. Cada ranura tiene sus propias claves, configuración e IP del túnel. Utilice una configuración separada en cada dispositivo; La reutilización de una configuración comparte una única ranura. · La clave pública del servidor se genera automáticamente cuando se guarda el entrante. · Notas

</details>

<a id="panel-template-58"></a>
<details>
<summary>form/reality_settings.html</summary>

[web/html/form/reality_settings.html](web/html/form/reality_settings.html)

Borrar · Clave Privada · Clave Pública · Obtener nuevo certificado · Obtener nueva semilla · Versión máxima de cliente · Diferencia de tiempo máxima (ms) · Versión mínima de cliente · mldsa65 Verificar · identificaciones cortas · Mostrar · Objetivo · Restablecer

</details>

<a id="panel-template-59"></a>
<details>
<summary>form/sniffing.html</summary>

[web/html/form/sniffing.html](web/html/form/sniffing.html)

Habilitado · No hay requisitos especiales para mantener la configuración predeterminada · Dominios excluidos · IP excluidas · Sólo metadatos · Sólo ruta

</details>

<a id="panel-template-60"></a>
<details>
<summary>form/stream/external_proxy.html</summary>

[web/html/form/stream/external_proxy.html](web/html/form/stream/external_proxy.html)

Anfitrión · Ninguno · Proxy externo · Puerto · misma · Fuerza TLS · Notas

</details>

<a id="panel-template-61"></a>
<details>
<summary>form/stream/stream_finalmask.html</summary>

[web/html/form/stream/stream_finalmask.html](web/html/form/stream/stream_finalmask.html)

Clientes · Aleatorio · Cliente · matriz · datos binarios · Velocidad de bajada Brutal · Velocidad de subida Brutal · Congestión · Tabla personalizada · Tablas personalizadas · Depurar · Retraso · Retraso (ms) · Deshabilitar ruta MTU Dis · Forzar Brutal · Fragmento · Encabezado personalizado · Encabezado DNS · Encabezado DTLS 1.2 · Encabezado SRTP · Encabezado uTP · Vídeo de WeChat de encabezado · Encabezado WireGuard · Intervalo de salto (s) · Puertos de salto · Ventana de inicio de conexión · Ventana de inicio de flujo · Período(s) de mantenimiento · Longitud · Ventana de conexión máxima · Tiempo máximo de inactividad (s) · Flujos entrantes máximos · División máxima · Ventana de transmisión máxima · mKCPOriginal · Ruido · Contraseña de ofuscación · paquete · Paquetes · Relleno máximo · Relleno mínimo · Parámetros QUIC · Gama de rands · Servidores · cuerda · TCP Máscaras · UDP Salto · UDP Máscaras · 0 = predeterminado · Dominios · Dominio · Servidor · Tipo · Contraseña · Restablecer

</details>

<a id="panel-template-62"></a>
<details>
<summary>form/stream/stream_grpc.html</summary>

[web/html/form/stream/stream_grpc.html](web/html/form/stream/stream_grpc.html)

autoridad · Modo múltiple · Nombre del servicio

</details>

<a id="panel-template-63"></a>
<details>
<summary>form/stream/stream_httpupgrade.html</summary>

[web/html/form/stream/stream_httpupgrade.html](web/html/form/stream/stream_httpupgrade.html)

Anfitrión · Nombre · Valor · Encabezado de solicitud · Camino

</details>

<a id="panel-template-64"></a>
<details>
<summary>form/stream/stream_hysteria.html</summary>

[web/html/form/stream/stream_hysteria.html](web/html/form/stream/stream_hysteria.html)

Directorio · Cadena fija · Contraseña opcional de Salamander. Déjela vacía para desactivar la ofuscación. · Permitir TLS inseguro · Mascarada · Cuerpo de respuesta · Proxy inverso · Reescribir host · Archivos estáticos · Código de estado HTTP · Tipo · Tiempo de inactividad UDP (segundos) · URL ascendente · Nombre · Valor · Encabezado de solicitud · Contraseña

</details>

<a id="panel-template-65"></a>
<details>
<summary>form/stream/stream_kcp.html</summary>

[web/html/form/stream/stream_kcp.html](web/html/form/stream/stream_kcp.html)

CWND Multiplicador · Enlace descendente (MB/s) · Ventana máxima de envío · Enlace ascendente (MB/s)

</details>

<a id="panel-template-66"></a>
<details>
<summary>form/stream/stream_settings.html</summary>

[web/html/form/stream/stream_settings.html](web/html/form/stream/stream_settings.html)

Este transporte no es compatible con el protocolo seleccionado. Elija un transporte compatible para cambiar la configuración en ejecución. · Transmisión

</details>

<a id="panel-template-67"></a>
<details>
<summary>form/stream/stream_sockopt.html</summary>

[web/html/form/stream/stream_sockopt.html](web/html/form/stream/stream_sockopt.html)

Nombre de la interfaz · TCP keepalive inactivo (segundos) · Intervalo de mantenimiento de actividad TCP (segundos) · TCP tiempo de espera de datos no reconocido (milisegundos) · Proxy del marcador · Apagado · penetrar · Redirigir · Marca de ruta · TCP Congestión · TCP Seg. máx. · V6 solamente · Estrategia de dominio

</details>

<a id="panel-template-68"></a>
<details>
<summary>form/stream/stream_tcp.html</summary>

[web/html/form/stream/stream_tcp.html](web/html/form/stream/stream_tcp.html)

Camuflaje · Nombre · Pedido · Respuesta · Valor · Método · Camino · Encabezado de solicitud · Encabezado de respuesta · Estado · Descripción de la Situación · Versión

</details>

<a id="panel-template-69"></a>
<details>
<summary>form/stream/stream_ws.html</summary>

[web/html/form/stream/stream_ws.html](web/html/form/stream/stream_ws.html)

Anfitrión · Nombre · Valor · Encabezado de solicitud · Período de latidos del corazón · Camino

</details>

<a id="panel-template-70"></a>
<details>
<summary>form/stream/stream_xhttp.html</summary>

[web/html/form/stream/stream_xhttp.html](web/html/form/stream/stream_xhttp.html)

Anfitrión · Nombre · Valor · Encabezado de solicitud · Ajustes de descarga · Ajustes de transporte en JSON (opcional) para traer la bajada por un transporte aparte. Déjalo vacío para que ambos sentidos usen este transporte. · JSON no válido, no se puede guardar la entrada: · El modo stream-one no admite ajustes de descarga. Bórralos o elige otro modo. · Aquí no se admite una cabecera llamada host. Usa el campo Host de arriba. · Sin cabecera gRPC · El relleno no se puede desactivar a medias. Ambos extremos del rango deben superar 0, o deja el campo vacío. · Intervalo mínimo entre envíos (ms) · Tamaño máximo de cabecera (bytes) · Este valor no puede ser negativo. Deja 0 para que decida el núcleo. · Esta ubicación solo funciona en modo packet-up, y el modo ha cambiado. Bórrala para poder guardar. · Aquí solo se admiten body, header y cookie. · GET solo funciona en modo packet-up. Elige otro método o cambia el modo. · XMUX · Reúsos máximos · Conexiones máximas y concurrencia máxima son estrategias alternativas. Configura una y deja la otra en 0. · Periodo Keep-Alive (s) · Peticiones por conexión · Vida máx. conexión (s) · Concurrencia máxima · Conexiones máximas · cuerpo · Predeterminado (body) · Predeterminado (POST) · Predeterminado (path) · Predeterminado (queryInHeader) · Predeterminado (repeat-x) · GET (solo packet-up) · Carga máxima en búfer · Tamaño máximo de carga (Byte) · Modo · Sin encabezado SSE · Bytes de relleno · Encabezado de relleno · Tecla de relleno · Método de relleno · Modo Obfs de relleno · Colocación del acolchado · Clave de secuencia · Colocación de secuencia · Clave de sesión · Ubicación de la sesión · Servidor de transmisión · Tamaño del fragmento de enlace ascendente · Clave de datos de enlace ascendente · Colocación de datos de enlace ascendente · Método de enlace ascendente HTTP · 0 (ilimitado) · x_datos · x_sesión · valor negativo no válido de maxHeaderBytes · Camino · Restablecer

</details>

<a id="panel-template-71"></a>
<details>
<summary>form/tls_settings.html</summary>

[web/html/form/tls_settings.html](web/html/form/tls_settings.html)

Certificado Digital · Ninguno · Borrar · Datos Cert · Ruta Cert · Clave Privada · Clave Pública · Establecer certificado desde el panel · Certificado · Automático · Cadena de construcción · Suites cifradas · Deshabilitar la raíz del sistema · ECH forzar consulta · Obtenga un nuevo certificado ECH · Versión Min/Max · Carga única · Rechazar Desconocido SNI · Indicación del nombre del servidor · Reanudación de sesión · Opción de uso · Caducado · Autofirmado · Seguridad

</details>

<a id="panel-template-72"></a>
<details>
<summary>groups.html</summary>

[web/html/groups.html](web/html/groups.html)

Eliminar · Deshabilitado · Editar · Entradas · Añadir grupo · Los cambios del grupo se aplican a todos sus usuarios. Añade las nuevas entradas a un grupo antes de usarlas. · Usuarios · No hay grupos disponibles. Añade entradas a un grupo primero. · Grupos · Nombre · Algo salió mal

</details>

<a id="panel-template-73"></a>
<details>
<summary>inbounds.html</summary>

[web/html/inbounds.html](web/html/inbounds.html)

Cancelar · Clientes · Cerrar · Confirmar · Copiado · Copiar · Crear · Eliminar · Agotado · Agotándose · Deshabilitado · Editar · Más Información · Cargando... · Entradas · Sin datos · Ninguno · en línea · Caducada · Agregar Entrada · histórico · Uso de datos histórico · Auto-actualizar · Intervalo · Borrar · Clonar · Clonar Entradas · Se aplicarán todas las configuraciones de esta entrada, excepto el Puerto, la IP de Escucha y los Clientes, al clon. · Eliminar Entrada · ¿Confirmar eliminación de entrada? · Habilitar · Punto de conexión · Fecha de Expiración · Exportar Enlaces · Exportación entrante · Acciones Generales · Correcto · Importar · Importar un entrante · Entrante · Número de Entradas · Datos de entrada · Modificar Entrada · Sin límite · Menú · Reset de Tráfico · Restablecer Tráfico de Todas las Entradas · ¿Estás seguro de que deseas restablecer el tráfico de todas las entradas? · Restablecer tráfico de todas las entradas · Restablecer Tráfico · ¿Confirmar restablecimiento de tráfico? · entrantes seleccionados · Este protocolo necesita que se configure primero el backend de VPN. Abra Configuración principal y ejecute Inicializar configuración, luego cree el entrante nuevamente. · El núcleo de este protocolo no está instalado en este servidor y nunca se configuró ni se desinstaló desde entonces. Abra Configuración principal e instálelo, luego cree el entrante nuevamente. Una entrada existente de este protocolo aún se puede desactivar o eliminar. · Abrir configuración principal · El backend de VPN no está configurado · Subidas/Descargas Totales · Uso Total · Tráfico · GRE es el protocolo IP 47 y no tiene puertos · Modificación entrante anterior UI · Configuración del cliente OpenVPN (.ovpn) · Utilice el cuadro de diálogo entrante/editar heredado para todos los administradores. Cambiar esta preferencia recarga la página. · Puerto no válido (debe ser 1-65535) · Puerto TCP no válido (debe ser 1-65535) · Puerto UDP no válido (debe ser 1-65535) · Se requiere certificado OpenVPN: genere un certificado antes de guardar · OpenVPN requiere al menos uno de TCP/UDP habilitado · Disponible · Ilimitado · Caducado · Suscripción · Abajo · Primero · Arriba · Código QR · Restante · Restablecer · Buscar · No volver a mostrar · Esta conexión no es segura. Por favor, evite ingresar información sensible hasta que se active TLS para la protección de datos. · Alerta de Seguridad · Actualizar

</details>

<a id="panel-template-74"></a>
<details>
<summary>index.html</summary>

[web/html/index.html](web/html/index.html)

Todo · Cancelar · Clientes · Cerrar · Confirmar · Deshabilitado · Editar · Cargando... · Estado del Sistema · Gestionar · en línea · Verificar todo · Núcleos · Error · Inactivo (sin límites) · No instalado · En ejecución · Detenido · Desmarcar todo · Información · Usuarios totales · Сopia de Seguridad · Fecha · Elige los componentes del nombre del archivo. La vista previa muestra el nombre final. · Dominio · Nombre del panel · Nombre del archivo · Hora · Nombre del archivo de copia de seguridad · Copia de Seguridad y Restauración de la Base de Datos · Buscar actualización · Configuración · Número de Conexiones · CPU · Acciones · Añadir · Alias · a-z 0-9 _ - · Eliminar · ¿Eliminar esta fuente geo personalizada? · Actualizar ahora · Enrutamiento (ext:…) · Última actualización · Añadir geo personalizado · Editar geo personalizado · Guardar · En reglas de enrutamiento use la columna de valor como ext:archivo.dat:etiqueta (sustituya la etiqueta). · GeoSite / GeoIP personalizados · Tipo · URL · El alias solo puede contener letras minúsculas, dígitos, - y _ · La URL debe comenzar con http:// o https:// · La instalación está en progreso, por favor no actualices esta página. · Descarga · Establecido TCP · Copia de seguridad · Descarga la copia de seguridad del panel en formato .zip. · Actualizar automáticamente · actualice estos archivos una vez al día. Si se dejan, siguen funcionando, pero las categorías que nombran sus reglas de enrutamiento poco a poco dejan de coincidir con lo que espera. · Estas bases de datos son la base de las reglas de enrutamiento. Actualízalas aquí para tener los datos más recientes. Lo que no esté instalado se descarga automáticamente la primera vez que una regla lo necesita. · Instalado · Reiniciando Xray · Actualizado · La actualización no finalizó · Iniciando · ¿Realmente deseas actualizar el geofichero? · Esto actualizará el archivo #filename#. · Geoarchivos · Actualizar todo · Esto actualizará todos los archivos. · Restaurar · Selecciona una copia de seguridad .zip para restaurarla. · La base de datos se ha importado correctamente · Esto reemplaza los datos actuales con la copia de seguridad 3x-ui cargada. La dirección y el certificado de este panel siguen siendo los mismos, pero sus cuentas y entradas se reemplazan y usted iniciará sesión con el nombre de usuario y la contraseña del panel importado. ¿Continuar? · Traiga entradas, clientes y tráfico desde una base de datos de respaldo 3x-ui. Se conservan el puerto, la ruta y el certificado de este panel; inicia sesión con el inicio de sesión del panel importado. · Importar desde 3x-ui · Direcciones IP · Registro en Vivo · Registros · Actualización manual · Instale una compilación que usted mismo proporcione en lugar de la que encontró el panel. De cualquier manera, verá ambas versiones y confirmará antes de reemplazar algo. · RAM · Tiempo de Funcionamiento · Velocidad general · Ubicación del panel · Error al obtener información de ubicación · Tiempo del Panel · Recibido · Reiniciar · Enviado · Tiempo del Servidor · Detener · Almacenamiento · Memoria Virtual · Estado del sistema · Alternar visibilidad de la IP · Zócalos UDP · Nueva versión disponible: · Cancelar actualización · Cancelando... · Comprobando el binario · Una copia de la base de datos de la versión · El panel se reinició y ahora ejecuta la versión · Actualizado desde · Actualización completada · Volver a una versión anterior puede causar problemas: es posible que la configuración y la base de datos ya hayan sido migradas por la versión más nueva, y un panel más antiguo no sepa cómo leerlos. Se realiza una copia de seguridad de la base de datos antes del intercambio. · Para continuar, escriba la versión que está instalando: · ¿Reemplazar %FROM% con el anterior %TO%? · Bajar de categoría de todos modos · Esta es una degradación · Descargando · Descargar · Actualización desde archivo · Elija un binario en esta computadora. Su navegador lo sube al panel. · Actualización desde URL · Da una dirección y el panel la descarga solo, desde el servidor. Úselo cuando el servidor pueda acceder al archivo pero no pueda cargarlo. · El panel lo descarga por sí mismo, por lo que la dirección debe ser accesible desde el servidor. Proporcione el enlace directo al binario vpn-ui, no a una página al respecto. · Instalando · Reemplaza el binario en ejecución y reinicia el panel. · Actualización disponible · Esta versión no incluye notas. · Notas de la versión · Reiniciando · Este binario es la misma versión que el panel ya está ejecutando. · Subido, esperando confirmación · Actualizando. El panel se está reiniciando, así que recarga esta página en un momento. · La versión de este binario no se pudo comparar con la que se está ejecutando. · Subiendo · Subida · contenedor · No · Sí · Virtualizado · Servicios VPN · este panel incluye un núcleo Xray parcheado y fijado incluido en el binario. No se permite cambiar o actualizar la versión principal. · Xray Núcleo bloqueado · Se produjo un error al ejecutar Xray · Xray · Desconocido · Versión · Elige sabiamente, ya que las versiones anteriores pueden no ser compatibles con las configuraciones actuales. · ¿Realmente deseas cambiar la versión de Xray? · Esto cambiará la versión de Xray a #version#. · Bloqueado · Cerrar y no volver a mostrar · CPU Historia · Intervalo de muestreo: {{ .Seconds }} segundos; {{ .Points }} puntos de datos. · Depurar · directo · Esta distribución está fuera de los objetivos de implementación recomendados. Es posible que los paquetes de host o los módulos del kernel requeridos por algunos protocolos no estén disponibles. · Filtro: · Núcleo · Aviso · apoderado · Distribuciones objetivo · Distribución no compatible · Advertencia · Disponible · Saldo de tráfico · Ilimitado · Usado · Registro de acceso · No volver a mostrar · Esta conexión no es segura. Por favor, evite ingresar información sensible hasta que se active TLS para la protección de datos. · Alerta de Seguridad

</details>

<a id="panel-template-75"></a>
<details>
<summary>login.html</summary>

[web/html/login.html](web/html/login.html)

Acceder · Configuraciones · Hola · Ocultar contraseña · Mostrar contraseña · Bienvenido · Introduce el código de tu aplicación de autenticación para completar el inicio de sesión. · Idioma · Contraseña · Código · Nombre de Usuario

</details>

<a id="panel-template-76"></a>
<details>
<summary>modals/account_info_modal.html</summary>

[web/html/modals/account_info_modal.html](web/html/modals/account_info_modal.html)

Copiar · Deshabilitado · Descargar · Habilitar · Más Información · Entradas · en línea · Modificado por · Congelado · Información de la Cuenta · Uso atribuido a la entrada · Renovación automática · Eventos anteriores · No hay eventos registrados. Los cambios anteriores al registro no están disponibles. · Cuenta actualizada · Límite de IP · Última renovación · Velocidad de descarga y subida (~10 segundos) · Sin entradas · No hay nada que entregar para este protocolo. · Cuota de Tráfico · Cliente renovado. · GRE no está incluido en la suscripción. · días · Vence · dentro de límites · Nunca · Ilimitado · ID de chat de Telegram · Uso con entrada desconocida · Este uso ya está incluido en el total de la cuenta. La entrada es desconocida; súmalo una sola vez al uso atribuido a las entradas. · Creado · Exportar PDF · Exportar TXT · Protocolo · Registros · Remoto ID · Más información · Caducado · Suscripción · Dirección · Contraseña · Transmisión · Nombre de Usuario

</details>

<a id="panel-template-77"></a>
<details>
<summary>modals/admin_modal.html</summary>

[web/html/modals/admin_modal.html](web/html/modals/admin_modal.html)

Cerrar · Deshabilitado · Habilitar · Actividad de clientes · Acceder a ajustes de núcleos · Acceder a entradas · Permitir Estado del Sistema · Acceder a configuraciones del panel · Acceder a ajustes Xray · Operación masiva · Crear cliente · Crear entrada · Permisos personalizados · Eliminar cliente · Eliminar entrada · Editar cliente · Editar entrada · Permitir congelar cuentas de clientes · Mantén un propietario activo o designa otro superadministrador primero. · Administrar nodos y ubicaciones · Administrar descripción general · Gestionar revendedores · Apodo · El propietario conserva la gestión de administradores y roles sin permisos de superadministrador. · Contraseña · Déjalo en blanco para mantener la contraseña actual · Permisos · Los permisos se heredan de este rol y se actualizan al modificarlo. · Nombre del rol · Seleccionar todo · Super administrador · Todos los permisos están activos. Las operaciones protegidas son exclusivas del propietario. · Nombre de Usuario · Ver grupos · Selecciona los grupos del administrador. El acceso a las entradas se deriva automáticamente de estos grupos. Los permisos controlan las operaciones permitidas. · Crear grupos · Eliminar grupos · Editar grupos · No hay grupos disponibles. Añade entradas a un grupo primero. · Grupos · Seguro

</details>

<a id="panel-template-78"></a>
<details>
<summary>modals/awg_config_modal.html</summary>

[web/html/modals/awg_config_modal.html](web/html/modals/awg_config_modal.html)

Copiado · Copiar · Descargar · Configuración AmneziaWG · Aún no hay ninguna configuración AmneziaWG disponible para esta cuenta. · Configuración de AmneziaWG

</details>

<a id="panel-template-79"></a>
<details>
<summary>modals/client_bulk_modal.html</summary>

[web/html/modals/client_bulk_modal.html](web/html/modals/client_bulk_modal.html)

Clientes · Cerrar · Comentario · Número de Clientes · Iniciar después del primer uso · Duración · Primero · Último · Método · Sufijo · Prefijo · Agregado a todas las cuentas del lote. · El servidor asigna a cada cuenta sus propias credenciales. Cámbielos uno a la vez desde la lista de clientes. · Selecciona al menos una entrada en la pestaña Entradas. · El reloj comienza cuando se conectan por primera vez, no cuando guardas. · Entradas · tomado · de estos nombres ya pertenecen a una cuenta. Un correo electrónico debe ser único en cada entrada, por lo que el servidor rechazará todo el lote. · Este lote no crearía nada. Verifique el conteo, o el primer y último número. · más · Cuota de Tráfico · Los ocho caracteres x representan el nombre aleatorio que se le da a cada cuenta cuando se crea. · El tráfico se restablece en este ciclo. 0 lo apaga. · Renovar cada · Un cliente no puede estar en dos entradas l2tp, pptp o ikev2 a la vez. Esos protocolos comparten un mismo daemon que no indica a qué entrada pertenece el inicio de sesión, por lo que el cliente siempre sería atendido por la de menor id. · Seleccionar todo · días · Vence · Nunca · Ilimitado · Identidad · Vista previa · ID de chat de Telegram · No vinculado · Usar una duración · Elige una fecha · 0 = nunca expira · 0 = ilimitado (unidad: GB) · Los cambios del grupo se aplican a todos sus usuarios. Añade las nuevas entradas a un grupo antes de usarlas. · No hay grupos disponibles. Añade entradas a un grupo primero. · Grupos · Flujo Total · Prefijo+Núm+Posfijo · Aleatorio · Aleatorio+Prefijo · Aleatorio+Prefijo+Núm · Aleatorio+Prefijo+Núm+Posfijo · Días por GB · Seguro

</details>

<a id="panel-template-80"></a>
<details>
<summary>modals/client_membership_modal.html</summary>

[web/html/modals/client_membership_modal.html](web/html/modals/client_membership_modal.html)

Cancelar · Cerrar · Comentario · Descarga tras el umbral · El uso justo requiere un plan ilimitado, un umbral positivo y velocidades de descarga y subida. · Mostrar el uso justo en la página de suscripción · La velocidad habitual se aplica hasta alcanzar el umbral del ciclo. Después se aplica el límite más bajo en cada sentido. · Umbral de tráfico · Uso justo · Datos ilimitados · Subida tras el umbral · Registrar actividad de conexión · Registra las IP de origen y los dominios visibles de este cliente al usar Xray local. · Iniciar después del primer uso · Duración · Agregar Cliente · Esta cuenta ya ha caducado. Escribe un nuevo número de días para darle otra fecha límite; si no tocas el campo, se conserva la anterior. · Autenticación · Renovación automática · Después de guardar, la suscripción se renueva automáticamente cuando se agota la cuota o vence la validez. · Límite de renovaciones automáticas · 0 permite renovaciones automáticas ilimitadas · Deja un campo vacío para usar la cuota o la duración del plan actual. Usa 0 para indicar que no hay límite. · Renovaciones restantes · Restablecer el contador de renovaciones correctas · Renovaciones utilizadas · Cambiar uno de estos cierra la cuenta de cada entrada que lo usa, hasta que el suscriptor actualice su configuración. · Credenciales · Un conjunto por cuenta, compartido por cada entrante que lo atiende. Un campo sólo lo utilizan los protocolos que figuran a su lado. · El reloj comienza cuando se conectan por primera vez, no cuando guardas. · Editar Cliente · Desactivado suspende la cuenta en cada entrada a la vez. · Entradas · Límite de dispositivos · El límite de dispositivos solo puede ser menor que el de la entrada. Un número mayor se recorta al valor de la entrada, porque las direcciones de cada cuenta se reservan en un bloque de ese tamaño. · Dispositivos simultáneos de esta cuenta. Vacío sigue a la entrada. · Límite de bajada · Hereda la entrada · Límite de IP · Direcciones de origen simultáneas. 0 sigue a la entrada. · 0 = sin límite, lo que en una entrada limitada exime a esta cuenta. Déjalo vacío para seguir a la entrada. Si la cuenta está en varias entradas, se aplica el límite más restrictivo. KB/s y MB/s son bytes por segundo (base 1024); Mbps son megabits por segundo. · Los límites solo se aplican a los protocolos seleccionados compatibles. El límite de IP cuenta direcciones de origen simultáneas, no dispositivos detrás del mismo NAT. · Límite de subida · Todas las casillas de aquí están vacías de forma predeterminada, lo que significa que esta cuenta sigue lo que fijan sus entradas. Rellena una para anular la entrada solo en esta cuenta. · nombre de usuario Naive · Sin entradas · La cuenta conserva sus credenciales, su cuota y su historial de consumo, pero nada la sirve: no podrá conectarse hasta que marques una entrada. · Regenerar · Duración del paquete (días) · El tráfico se restablece en este ciclo. 0 lo apaga. · Renovar cada · Un cliente no puede estar en dos entradas l2tp, pptp o ikev2 a la vez. Esos protocolos comparten un mismo daemon que no indica a qué entrada pertenece el inicio de sesión, por lo que el cliente siempre sería atendido por la de menor id. · Secreto · Seleccionar todo · Una entrada 2022-blake3 tiene su propia clave, generada por membresía, y no usa la contraseña de arriba. Abre su configuración o su QR para dar al cliente la correcta. · La contraseña es base64 de la longitud de clave que requiere una entrada de Shadowsocks-2022. Todos los demás protocolos lo aceptan como una cadena ordinaria. · días · Caducada · Vence · dentro de límites · Izquierda · Meses · Nunca · Nuevo cliente · Completa a medida que escribes. · Ilimitado · Usado · Años · Identidad · Límites · Conectado · Conexión con Telegram · Enlace de conexión copiado · Copiar enlace de conexión · Selecciona y copia el enlace de conexión del campo · Desconectar Telegram · Sin conexión · Generar nuevo enlace · ID de chat de Telegram · El enlace caduca · No vinculado · Actualizar el estado de Telegram · no utilizado por ningún entrante seleccionado · Usar una duración · Elige una fecha · UUID · nombre de usuario de VPN · 0 = nunca expira · 0 = ilimitado (unidad: GB) · Los cambios del grupo se aplican a todos sus usuarios. Añade las nuevas entradas a un grupo antes de usarlas. · No hay grupos disponibles. Añade entradas a un grupo primero. · Grupos · Correo electrónico · Habilitar · Restablecer Tráfico · ¿Confirmar restablecimiento de tráfico? · Flujo Total · Días por GB · Etiqueta de anuncio · Definir una etiqueta para ESTA sola cuenta pone TODA la entrada en los reles intermedios de Telegram. Las demas cuentas de esa entrada tambien salen directamente desde este servidor y sus reglas de enrutamiento de Xray dejan de aplicarse a todas ellas. Quite la etiqueta de todas las cuentas de aqui para recuperar el enrutamiento. · Promocione un canal patrocinado con una etiqueta de @MTProxybot. Lea el aviso antes de activarla: desactiva el enrutamiento de Xray para todas las cuentas de esta entrada. · 32 caracteres hexadecimales de @MTProxybot · Contraseña · Guardar · ID de suscripción · Seguro

</details>

<a id="panel-template-81"></a>
<details>
<summary>modals/dns_presets_modal.html</summary>

[web/html/modals/dns_presets_modal.html](web/html/modals/dns_presets_modal.html)

Instalar · Familiar

</details>

<a id="panel-template-82"></a>
<details>
<summary>modals/gre_config_modal.html</summary>

[web/html/modals/gre_config_modal.html](web/html/modals/gre_config_modal.html)

Copiado · Deshabilitado · IPv4 pública del router · Introduce la IPv4 pública del router de este cliente. Déjalo vacío para una dirección dinámica. Guarda para regenerar las configuraciones. · Descargar .txt · Puerta de enlace (su ruta predeterminada) · su forma de salida, caja por caja · Configuración de Linux (haga clic para copiar) · Configuración de MikroTik RouterOS (haga clic para copiar) · Dirección del servidor (su "remoto") · La dirección de su túnel. · Aún no existen espacios para pares GRE. Edite la cuenta del cliente, ingrese la IP pública del enrutador o déjela en blanco para una dirección dinámica, luego guárdela. · Utilice este entrante como saliente · un /32 fuera del bloqueo de esta cuenta, no un par /30 · Encapsulación FOU · Puerto FOU · Configuración GRE · Versión IKE · ID local de IPsec · IPsec opcional: se aceptan tanto GRE cifrado como desnudo. · Clave IPsec precompartida · ID remoto de IPsec · Se requiere IPsec: se eliminará el GRE simple de este cliente. · dejar en blanco · déjelo en blanco, ambos lados obtienen el mismo valor · dejar en blanco en un host de un solo alojamiento · Dirección local · El TTL externo es por lado y no tiene que coincidir · Dirección del túnel del mismo nivel · Dirección del servidor · la identidad que presenta ESTE panel · La dirección pública del servidor remoto pertenece al campo Peer IP de esta cuenta. Deje ambas direcciones en blanco solo para GRE sin formato dinámico; FOU requiere un par anclado. · este entrante acepta cualquier identidad del par · este entrante acepta cualquiera de los dos, por lo que dentro o fuera de ambos funcionan · este entrante espera GRE desnudo · este entrante no utiliza FOU para este par · este entrante requiere IKEv2 · MTU efectiva de este entrante · este panel, cuando el lado más alejado lo alcanza · esta ranura de pares está fijada y envuelta en UDP · Dirección del túnel · Sin cifrar: este túnel transporta texto sin cifrar. · Clave precompartida IPsec · Guardar

</details>

<a id="panel-template-83"></a>
<details>
<summary>modals/inbound_info_modal.html</summary>

[web/html/modals/inbound_info_modal.html](web/html/modals/inbound_info_modal.html)

Comentario · Copiado · Copiar · Agotado · Deshabilitado · Nombre de dominio · Descargar · Habilitado · Encriptación · Anfitrión · Última conexión · Ninguno · Día(s) · Congelado · Proxy externo · Flujo · Límite de IP · Registro de IP · Limpiar el Registro · Dirección · Cliente · Creado · Puerto de Destino · Detalles · Correo electrónico · Habilitar · Fecha de Expiración · Red · Puerto · Dirección de Destino · Flujo Total · Actualizado · Configuración · URL · Enlace json · Mantener vivo · Modo · Sin túnel de núcleo · Enlace de suscripción · Suscripción URL · Telegram ID de chat · Error al cargar IP · Enlace · Configuraciones de Seguridad · IP permitidas · Clave precompartida · Llave pública · Llave secreta · Contraseña · Camino · Protocolo · Restante · Seguridad · Estado · Transmisión · Uso · Nombre de Usuario

</details>

<a id="panel-template-84"></a>
<details>
<summary>modals/inbound_modal.html</summary>

[web/html/modals/inbound_modal.html](web/html/modals/inbound_modal.html)

Cancelar · Cerrar · Duración · Límites de acceso · la CA, el certificado del servidor y las rutas de la clave del servidor son necesarias · se requieren un certificado de CA y un certificado de servidor · habilitar TCP, UDP o ambos · Proxy externo · Identidad · Oyente · Red · Política · el puerto debe ser 1 a 65535 · El modo PSK necesita una clave previamente compartida · Cuota de Tráfico · Seguridad · este protocolo no se iniciará sin un certificado y una clave de servidor · Configuración · Olfateando · el puerto TCP debe ser 1 a 65535 · TLS-Crypt está activado, por lo que se requiere su clave · TLS-Crypt está activado, por lo que se requiere su ruta clave · Transporte · el puerto UDP debe ser 1 a 65535 · esta combinación XHTTP es una que el núcleo rechaza rotundamente · Nada bloquea esto. · Se debe seleccionar al menos un cifrado · Los clientes de Clash y Mihomo no recibirán este mensaje entrante. · Generar de todos modos · El puerto debe ser un número entero entre 1 y 65535 · Certificado autofirmado: advertencia del cliente IKEv2 · Certificado autofirmado: advertencia SSTP de Windows · El cliente SSTP de Windows integrado rechaza los certificados autofirmados a menos que importe la CA al almacén de autoridades de certificación raíz de confianza de la máquina Y establezca NoCertRevocationCheck=1 en el registro. No existe la opción "ignorar certificado" en el cliente nativo de Windows. Para usuarios reales, prefiera un certificado firmado por una CA vinculado a un nombre de host. ¿Generar un certificado autofirmado de todos modos? · Los clientes IKEv2 nativos de Windows/iOS/Android rechazan los certificados autofirmados a menos que importe la CA generada a las raíces confiables del dispositivo. Prefiera un certificado firmado por una CA vinculado a un nombre de host para usuarios reales. ¿Generar un certificado de servidor CA + autofirmado de todos modos? · Seguro

</details>

<a id="panel-template-85"></a>
<details>
<summary>modals/membership_info_modal.html</summary>

[web/html/modals/membership_info_modal.html](web/html/modals/membership_info_modal.html)

Copiar · Deshabilitado · Descargar · Habilitar · Más Información · fuera de línea · Uso atribuido a la entrada · No hay nada que entregar para este protocolo. · Vence · Uso con entrada desconocida · Este uso ya está incluido en el total de la cuenta. La entrada es desconocida; súmalo una sola vez al uso atribuido a las entradas. · Exportar PDF · Exportar TXT · Protocolo · Remoto ID · Dirección · Contraseña · Transmisión · Nombre de Usuario

</details>

<a id="panel-template-86"></a>
<details>
<summary>modals/nord_modal.html</summary>

[web/html/modals/nord_modal.html](web/html/modals/nord_modal.html)

Deshabilitado · Habilitado · Acceder · Cerrar Sesión · No se encontraron servidores para el país seleccionado · Se agregó NordVPN saliente · Salida de NordVPN actualizada · Token de acceso · Agregar salida · Todas las ciudades · Ciudad · País · Carga · Estado de Salida · Clave privada · Servidor · Configuración · Restablecer · Guardar

</details>

<a id="panel-template-87"></a>
<details>
<summary>modals/prompt_modal.html</summary>

[web/html/modals/prompt_modal.html](web/html/modals/prompt_modal.html)

Cancelar · Seguro

</details>

<a id="panel-template-88"></a>
<details>
<summary>modals/qrcode_modal.html</summary>

[web/html/modals/qrcode_modal.html](web/html/modals/qrcode_modal.html)

Copiado · Suscripción · Usar IPv4 para el host

</details>

<a id="panel-template-89"></a>
<details>
<summary>modals/representative_role_modal.html</summary>

[web/html/modals/representative_role_modal.html](web/html/modals/representative_role_modal.html)

Permitir todos los grupos · Grupos permitidos · Rol representativo · Todos los usuarios · Crear · Eliminar · Desactivar el permiso de lectura cuando se agote la cuota · Desconectar a los usuarios cuando se desactive al revendedor · Desconectar a los usuarios cuando se agote la cuota del revendedor · Cuota máxima de tráfico por usuario (GB) · Usuarios máximos · Cuota mínima de tráfico por usuario (GB) · Nombre · Usuarios propios · Lectura · Restablecer uso · Revocar suscripción · Editar · Permisos de administración de usuarios

</details>

<a id="panel-template-90"></a>
<details>
<summary>modals/reseller_modal.html</summary>

[web/html/modals/reseller_modal.html](web/html/modals/reseller_modal.html)

Cerrar · Editar · El representante debe configurar su propio autenticador antes de usar el panel. Quitar este requisito mantiene activa la autenticación ya configurada. · Exigir autenticación de dos factores · Actividad de clientes · Permitir congelar cuentas de clientes · No hay grupos disponibles. Añade entradas a un grupo primero. · Selecciona los grupos del representante. Los cambios de entradas del grupo se aplican automáticamente. El rol limita los grupos que se pueden asignar. · Grupos · Recarga mínima (GB) · Permitir Estado del Sistema · La página Estado del Sistema describe la máquina anfitriona: kernel, CPU, disco, IP pública y actualizaciones del panel. Nada de eso corresponde a un revendedor, así que de forma predeterminada no la recibe. Activa esto para que este revendedor pueda abrir la página y aparezca en su barra lateral. · Administrar descripción general · Si la descripción general es de solo lectura o también puede actuar. Necesita Permitir descripción general, que es la página en la que se encuentran estos controles. Tenga en cuenta que cada uno de ellos (cambiar el nombre del panel, los botones Xray, los archivos geográficos) también necesita un permiso que el rol de revendedor no tiene, por lo que por sí solo este cambio no revela nada que un revendedor pueda usar actualmente. Es aquí que la subvención ya existe el día en que una de esas acciones pasa a ser suya. · Habilitar · Apodo · Contraseña · Déjalo en blanco para mantener la contraseña actual · Añade GB al saldo de este revendedor. La cantidad pasa directamente al tráfico que tiene disponible para vender. · Rol representativo · Seleccionar todo · Saldo de tráfico · El saldo en GB con el que este revendedor crea cuentas. Crear una cuenta de 10 GB gasta 10 GB de ese saldo. Al eliminar una cuenta, o al restarle tráfico, solo se devuelve la parte que el cliente nunca llegó a usar. · Ilimitado · Omite la comprobación de saldo. El gasto se sigue contando, así que si más adelante activas un límite, este incluirá todo lo que ya haya vendido. · Nombre de Usuario · Agregar rol · Aún no hay roles. Primero agregue un rol. · Seleccione un rol · Algo salió mal · Seguro

</details>

<a id="panel-template-91"></a>
<details>
<summary>modals/ssh_config_modal.html</summary>

[web/html/modals/ssh_config_modal.html](web/html/modals/ssh_config_modal.html)

Copiado · Copiar · Descargar · Detalles de conexión · Aún no hay ninguna configuración SSH disponible para esta cuenta. · Compartir enlace (escanear o importar) · sing-box saliente · Configuración SSH

</details>

<a id="panel-template-92"></a>
<details>
<summary>modals/text_modal.html</summary>

[web/html/modals/text_modal.html](web/html/modals/text_modal.html)

Copiado · Copiar

</details>

<a id="panel-template-93"></a>
<details>
<summary>modals/two_factor_modal.html</summary>

[web/html/modals/two_factor_modal.html](web/html/modals/two_factor_modal.html)

Cancelar · Confirmar · Copiado · Contraseña Actual · 1. Escanea este código QR en la aplicación de autenticación o copia el token cerca del código QR y pégalo en la aplicación · 2. Ingresa el código de la aplicación · Para configurar la autenticación de dos factores, sigue estos pasos:

</details>

<a id="panel-template-94"></a>
<details>
<summary>modals/warp_modal.html</summary>

[web/html/modals/warp_modal.html](web/html/modals/warp_modal.html)

Crear · Eliminar · Deshabilitado · Habilitado · Más Información · Cuota de Tráfico · Clave Privada · Tipo de cuenta · Dispositivo habilitado · Dispositivo ID · Modelo de dispositivo · Nombre del dispositivo · clave · Clave de licencia · Rol · WARP+ Datos · Clave de licencia WARP/WARP+ · Token de acceso · Información de la Cuenta · Agregar salida · Estado de Salida · Configuración · Restablecer · Actualizar · Uso

</details>

<a id="panel-template-95"></a>
<details>
<summary>modals/warp_socks_modal.html</summary>

[web/html/modals/warp_socks_modal.html](web/html/modals/warp_socks_modal.html)

Cerrar · Elija cómo enrutar a través de Cloudflare WARP: · Calcetines WARP (Oficial WARP-CLI) · Agregar SOCKS saliente · SOCKS outbound added — Xray now routes through the local WARP proxy. · Instala el warp-cli oficial Cloudflare en el servidor y lo ejecuta en modo proxy SOCKS5 en el puerto elegido. Luego agregue la salida a la ruta Xray hasta 127.0.0.1:&lt;port&gt;. · Instalar y conectar · Puerto SOCKS5 · Reinstalar · Desinstalar · WARP WireGuard · Éxito

</details>

<a id="panel-template-96"></a>
<details>
<summary>modals/wgc_config_modal.html</summary>

[web/html/modals/wgc_config_modal.html](web/html/modals/wgc_config_modal.html)

Copiado · Copiar · Descargar · Aún no hay ninguna configuración WireGuard disponible para esta cuenta. · Configuración WireGuard · Configuración de WireGuard

</details>

<a id="panel-template-97"></a>
<details>
<summary>modals/xray_balancer_modal.html</summary>

[web/html/modals/xray_balancer_modal.html](web/html/modals/xray_balancer_modal.html)

Cerrar · Respaldo · Carga mínima · Menos ping · Aleatorio · Ronda Robin · Selectores · Estrategia · Conmutación por error · Salidas de respaldo · Usa la salida principal mientras esté operativa. Si falla, elige la salida de respaldo operativa con menor latencia. · Salida principal · Conmutación de puerta de enlace · Pruebas normales por ronda · Salidas de emergencia · Pruebas de emergencia por ronda · Intervalo de pruebas de emergencia · Intervalo de pruebas normales · Límite de latencia (ms) · Minutos · Segundos · Salidas de respaldo ordenadas · Etiqueta · etiqueta única · Seguro

</details>

<a id="panel-template-98"></a>
<details>
<summary>modals/xray_dns_modal.html</summary>

[web/html/modals/xray_dns_modal.html](web/html/modals/xray_dns_modal.html)

Cerrar · Confirmar · Puerto · Consulta final · Saltar respaldo · Desactivar caché · Dominios · IPs esperadas · Estrategia de Consulta · IPs inesperadas · Dirección

</details>

<a id="panel-template-99"></a>
<details>
<summary>modals/xray_fakedns_modal.html</summary>

[web/html/modals/xray_fakedns_modal.html](web/html/modals/xray_fakedns_modal.html)

Cerrar · Confirmar · Subred del grupo de IP · Tamaño del grupo

</details>

<a id="panel-template-100"></a>
<details>
<summary>modals/xray_outbound_modal.html</summary>

[web/html/modals/xray_outbound_modal.html](web/html/modals/xray_outbound_modal.html)

Cerrar · Clave IPsec precompartida · Enlace importado exitosamente... · Enlace equivocado! · El objeto XHTTP debe ser un objeto JSON · Reconectando · Conectado · Grupo de autenticación · Modo de autenticación · Autenticación PPP · Establezca los cuatro encabezados o ninguno: reemplazan los cuatro tipos de paquetes juntos, por lo que un conjunto parcial divide la mitad de ellos. · Certificado CA · Ruta del certificado CA · Certificado de cliente · Ruta del certificado del cliente · Abajo · Punto de conexión · Directivas adicionales · Directivas adjuntas palabra por palabra. Nunca pegue aquí una clave en línea, un bloque tls-auth o tls-crypt: este campo no se trata como un secreto, por lo que cualquier persona que pueda enumerar los límites puede leerlo. Utilice los campos de arriba. · Encapsulación FOU · Puerto FOU · Versión IKE · Importado al formulario. No se guarda nada hasta que confirmes. · Ese archivo está vacío. · Claves para las que el formulario de túnel no tiene campo, omitidas: · No está en el archivo, por lo que se conserva el valor almacenado: · No es una configuración de WireGuard: se esperaba una sección o un par clave = valor en línea · No es una configuración WireGuard: no lleva ni una clave privada de [interfaz] ni una clave pública de [pares]. · Ese archivo no se pudo leer. · Omitir verificación de certificado · IPsec · IPsec ID local · Clave precompartida IPsec · La clave es el interruptor: déjelo en blanco para un túnel simple sin IPsec. · IPsec Identificación remota · Déjelo en blanco para mantener el secreto almacenado · Mantener activo (segundos) · Clave de cliente · Ruta de clave del cliente · Contraseña de clave de cliente · Dirección local · ID local · Cifrado MPPE · PPTP sin MPPE es un túnel de texto sin cifrar. También es el único entorno en el que funcionan PAP o CHAP, porque las claves MPPE provienen del intercambio MS-CHAP. · Esta compilación no tiene controlador. · Desactivar DTLS (solo TLS) · Protocolo de cliente · Contraseña · Dirección del túnel del mismo nivel · Clave pública del mismo nivel · Puerto · Clave previamente compartida · Clave Privada · Perfil OpenVPN (.ovpn) · Transporte · Proxy HTTP · Requerir certificado de servidor EKU · Selector de tráfico remoto · Dirección del servidor · PIN de certificado de servidor · ID de servidor esperado · Proxy SOCKS5 · Marque el servidor VPN a través de este proxy. Sólo la conexión externa es proxy; la dirección de salida sigue siendo la de la VPN. Un perfil UDP necesita el proxy para permitir UDP ASSOCIATE; si no es así, utilice el perfil TCP del proveedor. · Contraseña de proxy · Puerto proxy · Nombre de usuario del proxy · clave de autenticación tls · clave tls-crypt · Certificados de archivos · TOTP secreto · Dirección del túnel · Arriba · Nombre de Usuario · Se eliminará cuando guardes · Seguro

</details>

<a id="panel-template-101"></a>
<details>
<summary>modals/xray_reverse_modal.html</summary>

[web/html/modals/xray_reverse_modal.html](web/html/modals/xray_reverse_modal.html)

Cerrar · puente · Dominio · Interconexión · portal · Etiqueta · Tipo · Entrante · Saliente · Seguro

</details>

<a id="panel-template-102"></a>
<details>
<summary>modals/xray_rule_modal.html</summary>

[web/html/modals/xray_rule_modal.html](web/html/modals/xray_rule_modal.html)

Cerrar · usuario · Red · Puerto · Nombre · Valor · Atributos · Etiqueta equilibradora · por ej. dirección de correo electrónico · Etiquetas entrantes · Etiqueta saliente · IP de origen · Puerto de origen · Ruta VLESS · No es posible utilizar balancerTag y outboundTag al mismo tiempo. Si se utilizan al mismo tiempo, sólo funcionará outboundTag. · Dominio · Elementos separados por comas · Protocolo · Seguro

</details>

<a id="panel-template-103"></a>
<details>
<summary>nodes.html</summary>

[web/html/nodes.html](web/html/nodes.html)

Cancelar · Confirmar · Eliminar · Editar · Habilitar · Anulado · ¿Guardar esta anulación, reescribir el archivo y reiniciar el núcleo ahora? · Es necesario reiniciar para finalizar la configuración · este kernel no incluye los módulos PPP/L2TP que necesitan L2TP y PPTP. El programa de instalación instaló un kernel que lo hace y lo configuró como el arranque predeterminado. Linux solo carga módulos nuevos desde un inicio nuevo, por lo que es necesario reiniciar para finalizar. · Mostrar registro de pasos · Agregar nodo · Dominio público o IP del nodo · Actualice el agente de nodo para habilitar los controles de tiempo de ejecución y la edición de configuración. · Los cambios se aplican al nodo seleccionado. Reemplazar un archivo completo sustituye la configuración generada; al añadir usuarios puede ser necesario restablecerla. Detener los servicios VPN mantiene conectado al agente de administración. · Configuración del núcleo · Comando copiado · Comando copiar · seleccione solo los núcleos necesarios en este nodo. Xray se instala como dependencia de enrutamiento/contabilidad cuando un núcleo VPN lo necesita. Los paquetes de kernel necesarios pueden necesitar acceso a la red. · Administrar núcleos · ¿Eliminar este nodo? Primero elimine sus límites. · No hay nodos conectados · Error · agregue un nodo, ejecute su comando de instalación en el servidor remoto y luego instale los núcleos necesarios aquí. Asigne entradas a ese nodo y agréguelas a la misma cuenta de cliente. · Abra el panel central con HTTPS antes de conectar los nodos. Para un certificado privado, utilice la opción de archivo CA del instalador. · Instalado, no hay entrada activa · Comando de instalación de nodo · Error de instalación · Instalar núcleos seleccionados · Núcleos instalados · Instalando · Nombre de ubicación · Alemania / Fráncfort · Aún no existe ningún archivo entrante o de configuración para este núcleo. Primero cree un entrante. · No instalado · Desconectado/deshabilitado · Conectado · Ejecute este comando como root en el servidor remoto. El código de emparejamiento de un solo uso caduca en 15 minutos. No se instala ningún núcleo VPN hasta que solicite uno aquí. · Esperando que el nodo reciba la solicitud · Una dependencia del kernel requiere un reinicio manual en este nodo. · Reconectar · Reiniciar · En ejecución · Guardar y aplicar · Seleccionar todo · Seleccione y copie el comando · Las dependencias compartidas pueden servir a otros núcleos. Detenga los núcleos dependientes antes de detener una dependencia compartida; elimine los núcleos dependientes antes de eliminar Xray. RADIUS y SSH están integrados en el agente: la eliminación desactiva su función. · Inicio · Detener · Detenido · Nodos y ubicaciones · Desinstalar núcleo · ¿Eliminar este núcleo? Se conservarán sus entradas, usuarios y contadores; Las conexiones VPN afectadas se detendrán. · Restablecer

</details>

<a id="panel-template-104"></a>
<details>
<summary>resellers.html</summary>

[web/html/resellers.html](web/html/resellers.html)

Cancelar · Cerrar · Confirmar · Eliminar · Deshabilitado · Editar · Habilitado · Cargando... · Sin datos · Pendiente de configuración · Exigir autenticación de dos factores · ¿Mover esta cuenta y sus clientes a la papelera? Se conservarán la configuración, las cuotas y la vigencia. · Autenticación de dos factores · Grupos · Cuentas · Añadir revendedor · Permitir Estado del Sistema · Administrar descripción general · Disponible · Eliminar revendedor · Eliminar el revendedor y eliminar sus cuentas · ¿Eliminar este revendedor? Esto no se puede deshacer. · las cuentas se verán afectadas. Elige qué hacer con ellos: · Eliminar el revendedor, conservar las cuentas · Las cuentas siguen funcionando y pasan al administrador. Dejan de contar contra cualquier saldo de revendedor. · Editar revendedor · Recargar · Cantidad (GB) · Añade GB al saldo de este revendedor. La cantidad pasa directamente al tráfico que tiene disponible para vender. · Recargar saldo de tráfico · Revendedores · Ilimitado · Usado · Nombre de Usuario · Agregar rol · ¿Eliminar este rol no utilizado? · Aún no hay roles. Primero agregue un rol. · Roles de revendedores

</details>

<a id="panel-template-105"></a>
<details>
<summary>security.html</summary>

[web/html/security.html](web/html/security.html)

Deshabilitado · Editar · Habilitado · Exigir autenticación de dos factores · El administrador exige autenticación de dos factores. Configúrala antes de usar el panel. No puede desactivarse mientras sea obligatoria. · Abre Telegram y confirma la conexión · Desconectar · Generar enlace de Telegram · Sin conectar · Telegram · Seguridad de la cuenta · Copiar enlace de conexión · Configuración guardada · Configuraciones de Bot de Telegram · Contraseña Actual · Nueva Contraseña · Autenticación de dos factores · Añade una capa adicional de autenticación para mayor seguridad. · Desactivar autenticación de dos factores · Ingresa el código de la aplicación para eliminar la autenticación de dos factores. · Activar autenticación de dos factores · Publicidad de la marca · Nombre de la marca · Contactar con soporte · Guardar · 🔄 Actualizar · Código

</details>

<a id="panel-template-106"></a>
<details>
<summary>settings/panel/general.html</summary>

[web/html/settings/panel/general.html](web/html/settings/panel/general.html)

Crear clientes automáticamente · Eliminar automáticamente clientes · Separados por comas; predeterminado: verdadero, 1, sí, activado · cadena tipo cron, p. @every 1m · Vencimiento predeterminado (días) · Límite predeterminado IP · Total predeterminado (GB) · Habilitar sincronización LDAP · Habilitar cuando el atributo significa deshabilitado (por ejemplo, shadowInactive) · Atributo de bandera genérica (opcional) · Si se establece, anula el indicador VLESS; p.ej. shadowInactive · Etiquetas entrantes · bandera invertida · Anfitrión LDAP · Puerto LDAP · No se encontraron límites. Cree uno en Inbounds. · Seleccione entradas para administrar (creación automática/delete) · Horario de sincronización · Valores de verdad · Utilice TLS (LDAPS) · Atributo de usuario (nombre de usuario/email) · Filtro de usuario · VLESS atributo de bandera · Nombre de marca · Se muestra en el inicio de sesión, el panel y el título del navegador. Déjelo vacío para usar el nombre predeterminado. · Certificados · Fecha y Hora · selector de fechas · El tipo de calendario selector especifica la fecha de vencimiento · Umbral de Expiración para Notificación · Reciba notificaciones sobre la expiración de la cuenta antes del umbral (unidad: días). · Tráfico Externo · Informe de tráfico externo · Informar a la API externa sobre cada actualización de tráfico. · URI de información de tráfico externo · Las actualizaciones de tráfico se envían a este URI. · Idioma · Notificaciones · Tamaño de paginación · Defina el tamaño de página para la tabla de entradas. Establezca 0 para desactivar · Dominio de Escucha del Panel · Dejar en blanco por defecto para monitorear todos los dominios e IPs. · IP de Escucha del Panel · Dejar en blanco por defecto para monitorear todas las IPs. · Puerto del Panel · El puerto utilizado para mostrar este panel. · Ruta Raíz de la URL del Panel · Debe empezar con '/' y terminar con. · Ruta del Archivo de Clave Privada del Certificado del Panel · Complete con una ruta absoluta que comience con. · Ruta del Archivo de Clave Pública del Certificado del Panel · Modelo de observación y carácter de separación · Observación de muestra · Edad Máxima de Sesión · La duración de una sesión de inicio de sesión (unidad: minutos). · Zona Horaria · Las tareas programadas se ejecutan de acuerdo con la hora en esta zona horaria. · Umbral de Tráfico para Notificación · Reciba notificaciones sobre el agotamiento del tráfico antes de alcanzar el umbral (unidad: GB). · Configuraciones Generales · Contraseña

</details>

<a id="panel-template-107"></a>
<details>
<summary>settings/panel/security.html</summary>

[web/html/settings/panel/security.html](web/html/settings/panel/security.html)

Confirmar · Contraseña Actual · Nueva Contraseña · Nuevo Nombre de Usuario · Nombre de Usuario Actual · Credenciales de administrador · Autenticación de dos factores · Habilitar 2FA · Añade una capa adicional de autenticación para mayor seguridad.

</details>

<a id="panel-template-108"></a>
<details>
<summary>settings/panel/service.html</summary>

[web/html/settings/panel/service.html](web/html/settings/panel/service.html)

En ejecución · Detenido · Aplicar · Auto-actualizar · Iniciar al arrancar · Habilite el servicio para que el panel se inicie automáticamente después de reiniciar. · instalado · Estado del servicio · Salida en vivo del estado de systemctl y el diario de la unidad. · Cargar valor predeterminado · Nombre del servicio · El nombre de la unidad systemd para el panel (sin .service). Valor predeterminado: vpn-ui. · Aún no hay estado. · este host no tiene systemctl (no es un sistema systemd), por lo que el servicio no se puede administrar aquí. · en el arranque · Ejecutar ahora · Inicie el servicio inmediatamente. Si el panel se está ejecutando manualmente en el mismo puerto, detenga esa instancia primero (o reinicie) para que el servicio pueda tomar el control. · Estado · Estado actual de la unidad. · Archivo de unidad de servicio · La unidad systemd escrita en /etc/systemd/system/&lt;name&gt;.service. Edite si necesita opciones personalizadas y luego Aplicar. · Servicio Systemd

</details>

<a id="panel-template-109"></a>
<details>
<summary>settings/panel/ssl.html</summary>

[web/html/settings/panel/ssl.html](web/html/settings/panel/ssl.html)

Cancelar · Estos servicios leen su certificado solo al arrancar, así que solo pueden coger uno nuevo reiniciando. Si lo dejas apagado, seguirán sirviendo el certificado anterior hasta que se reinicien por su cuenta. · Antes de gastar un intento · Token de API de Cloudflare · Necesita Zone:DNS:Edit sobre esta zona y Zone:Zone:Read. Se pasa a acme.sh por el entorno, nunca se guarda en un ajuste y nunca se devuelve a esta página. · (solo el final, sin emisor) · Renovación automática · Emitido por · Vida restante · Nombre · Alias · Copiar · Eliminar este certificado · Gestionado fuera de este panel · Obtener SSL · Escribe la dirección con la que la gente llega a este servidor. Nosotros averiguamos cómo demostrar que es tuya y te lo decimos antes de contactar con Let's Encrypt. · Predeterminado · Qué tipo de clave lleva el próximo certificado. Queda fijado al emitir el certificado y después no se puede cambiar sin obtener uno nuevo. · La clave privada no corresponde a este certificado · Una renovación conserva aquello con lo que se emitió el certificado, así que esto solo afecta a los certificados nuevos. · Tu propia etiqueta para este certificado. Se muestra junto a los nombres que cubre el certificado, nunca en su lugar. · A este servidor se llega por HTTP sin cifrar, así que los navegadores avisan. Escribe la dirección con la que se llega a él y conseguiremos un certificado gratuito de Let's Encrypt. · Todavía no hay certificado · Renovar · Autofirmado · Certificado de pruebas, no lo acepta nadie · Panel · Suscripciones · Cubre un solo nivel: app.example.com queda cubierto, api.app.example.com no. · Un comodín solo se puede demostrar con un registro DNS, así que necesita un token de API de Cloudflare. No hay manera de hacerlo por el puerto 80. · Sobre los certificados comodín · El token necesita Zone:DNS:Edit sobre esta zona y Zone:Zone:Read, y la zona tiene que estar activa en Cloudflare, es decir, con sus servidores de nombres apuntando allí.

</details>

<a id="panel-template-110"></a>
<details>
<summary>settings/panel/subscription/general.html</summary>

[web/html/settings/panel/subscription/general.html](web/html/settings/panel/subscription/general.html)

Suscripción Clash / Mihomo · Habilite las suscripciones directas Clash y Mihomo YAML. · Suscripción JSON · Certificados · Información · Intervalos · Anuncio · El texto del anuncio mostrado en el cliente VPN · Ruta del Archivo de Clave Pública del Certificado de Suscripción · Complete con una ruta absoluta que comience con '/' · Dominio de Escucha · Dejar en blanco por defecto para monitorear todos los dominios e IPs. · Habilitar Servicio · Función de suscripción con configuración separada. · Habilitar enrutamiento · Configuración global para habilitar el enrutamiento en el cliente VPN. (Solo para Happ) · Encriptar configuraciones · Encriptar las configuraciones devueltas en la suscripción. · Habilitar/Deshabilitar el endpoint de suscripción JSON de forma independiente. · Ruta del Archivo de Clave Privada del Certificado de Suscripción · Listening IP · Dejar en blanco por defecto para monitorear todas las IPs. · Ruta Raíz de la URL de Suscripción · Debe empezar con '/' y terminar con '/' · Puerto de Suscripción · El número de puerto para el servicio de suscripción debe estar sin usar en el servidor. · URL del perfil · Un enlace a tu sitio web mostrado en el cliente VPN · Reglas de enrutamiento · Reglas de enrutamiento globales para el cliente VPN. (Solo para Happ) · Mostrar información de uso · Mostrar tráfico restante y fecha después del nombre de configuración. · URL de soporte · Enlace de soporte técnico mostrado en el cliente VPN · Título de la Suscripción · Título mostrado en el cliente VPN · URI de proxy inverso · Cambiar el URI base de la URL de suscripción para usar detrás de los servidores proxy · Intervalos de Actualización de Suscripción · Horas de intervalo entre actualizaciones en la aplicación del cliente. · Perfil Avanzado · Perfil Básico · Configuraciones Generales

</details>

<a id="panel-template-111"></a>
<details>
<summary>settings/panel/subscription/json.html</summary>

[web/html/settings/panel/subscription/json.html](web/html/settings/panel/subscription/json.html)

Tipo · Intervalo · Agregar ruido · concurrencia · Retraso (ms) · Longitud · Ruidos · paquete · Paquetes · Quitar · concurrencia xudp · Conexión Directa · Establece conexiones directas con dominios o rangos de IP de un país específico. · Fragmentación · Habilitar la fragmentación para el paquete de saludo de TLS · Configuración de Fragmentación · Mux · Transmite múltiples flujos de datos independientes dentro de un flujo de datos establecido. · Configuración Mux · Activar Sonidos · Ruta Raíz de la URL de Suscripción · Debe empezar con '/' y terminar con '/' · URI de proxy inverso · Cambiar el URI base de la URL de suscripción para usar detrás de los servidores proxy · Dominios Directos · IPs Directas · Configuraciones Generales

</details>

<a id="panel-template-112"></a>
<details>
<summary>settings/panel/subscription/subpage.html</summary>

[web/html/settings/panel/subscription/subpage.html](web/html/settings/panel/subscription/subpage.html)

Copiar · Velocidad reducida activa · Descarga tras el umbral · Umbral aún sin alcanzar · Umbral de tráfico · Uso justo · Subida tras el umbral · Anfitrión · Última conexión · Configuraciones · Descarga de aplicaciones para la suscripción · Credenciales · Datos de conexión VPN nativa · Renovación automática · Límite de renovaciones automáticas · Renovaciones utilizadas · Duración del paquete (días) · Puerto · Idioma · Suscripción · Contraseña · Restante · Activo · Archivos de configuración · Descargado · Caducidad · Inactivo · Sin caducidad · Estado · ID de suscripción · Información de suscripción · Cuota total · Ilimitado · Subido · Uso · Nombre de Usuario

</details>

<a id="panel-template-113"></a>
<details>
<summary>settings/panel/telegram.html</summary>

[web/html/settings/panel/telegram.html](web/html/settings/panel/telegram.html)

Informes de entrega de mensajes · Generar enlace de Telegram · Enviar mensajes masivos · Enviar mensajes individuales · Permisos · Notificaciones · Proxy y Servidor · API Server de Telegram · El servidor API de Telegram a utilizar. Déjelo en blanco para utilizar el servidor predeterminado. · Habilitar bot de Telegram · Conéctese a las funciones de este panel a través del bot de Telegram. · Idioma del Bot de Telegram · IDs de Chat de Telegram para Administradores · IDs de Chat múltiples separados por comas. Use @userinfobot o use el comando '/id' en el bot para obtener sus IDs de Chat. · Hora de Notificación del Bot de Telegram · Usar el formato de tiempo de Crontab. · Salida de Xray · Socks5 Proxy · Conecta con Telegram mediante un proxy SOCKS5 o una salida de Xray seleccionada. Reinicia el panel después de guardar. · Configuración avanzada de crontab · Cada día a medianoche · Fijar hora diaria (zona horaria del panel) · Cada hora · El día 1 de cada mes a las 00:00 · Cada 6 horas · Cada 12 horas · Cada domingo a las 00:00 · Token de Telegram · Debe obtener el token del administrador de bots de Telegram @botfather. · Publicidad de la marca · Nombre de la marca · Aviso de vigencia restante (días) · Respaldo de Base de Datos · Incluir archivo de respaldo de base de datos con notificación de informe. · Umbral de Alerta de Porcentaje de CPU · Reciba notificaciones si el uso de la CPU supera este umbral (unidad: %). · Notificación de Inicio de Sesión · Muestra el nombre de usuario, dirección IP y hora cuando alguien intenta iniciar sesión en su panel. · Aviso de tráfico restante (GB) · Contactar con soporte · Nombre de usuario de Telegram para consultas de clientes. Deja el campo vacío para ocultarlo en los mensajes. · Configuraciones Generales

</details>

<a id="panel-template-114"></a>
<details>
<summary>settings/xray/advanced.html</summary>

[web/html/settings/xray/advanced.html](web/html/settings/xray/advanced.html)

Entrante · Salidas · Reglas de enrutamiento · Plantilla de Configuración de Xray · Genera el archivo de configuración final de Xray basado en esta plantilla. · Todos · Configuración final del nodo · Configuración de ejecución de solo lectura, incluidas las entradas del nodo. Edita los ajustes mediante la plantilla y los formularios de entradas. · El archivo de ejecución no está disponible o supera el límite de visualización. Actualiza el agente y vuelve a cargar tras iniciar Xray.

</details>

<a id="panel-template-115"></a>
<details>
<summary>settings/xray/balancers.html</summary>

[web/html/settings/xray/balancers.html](web/html/settings/xray/balancers.html)

Confirmar · Eliminar · Editar · No hay balanceadores añadidos. · Observatorio de ráfagas · Carga mínima · Menos ping · Observatorio · Aleatorio · Ronda Robin · Agregar equilibrador · Conmutación por error · Conmutación de puerta de enlace · Restablecer

</details>

<a id="panel-template-116"></a>
<details>
<summary>settings/xray/basics.html</summary>

[web/html/settings/xray/basics.html](web/html/settings/xray/basics.html)

vacio · Restablecer a Configuración Predeterminada · Configurar Estrategia para el Protocolo Freedom · Establece la estrategia de salida de la red en el Protocolo Freedom. · Configurar Estrategia de Enrutamiento de Dominios · Establece la estrategia general de enrutamiento para la resolución de DNS. · Prohibir Uso de BitTorrent · Registro de acceso · La ruta del archivo para el registro de acceso. El valor especial 'ninguno' deshabilita los registros de acceso · Enrutamiento Básico · Estas opciones evitarán que los usuarios se conecten a protocolos y sitios web específicos. · Estas opciones bloquearán el tráfico según el país solicitado específico. · Bloquear Dominios · Bloquear IPs · Una conexión directa asegura que el tráfico específico no sea enrutado a través de otro servidor. · Dominios Directos · IPs Directas · Registro DNS · Si habilitar los registros de consulta DNS · Registro de Errores · La ruta del archivo para el registro de errores. El valor especial 'none' desactiva los registros de errores. · Configuraciones Generales · Estas opciones proporcionarán ajustes generales. · Enrutamiento IPv4 · Estas opciones solo enrutarán a los dominios objetivo a través de IPv4. · Registro · Los registros pueden afectar la eficiencia de su servidor. Se recomienda habilitarlos sabiamente solo en caso de sus necesidades. · Nivel de registro · El nivel de registro para registros de errores, que indica la información que debe registrarse. · Enmascarar Dirección · Máscara de dirección IP, cuando se habilita, reemplazará automáticamente la dirección IP que aparece en el registro. · Enrutamiento NordVPN · NordVPN · URL de prueba de outbound · URL usada al probar la conectividad del outbound · Estadísticas · Estadísticas de Bajada de Entrada · Habilita la recopilación de estadísticas para el tráfico descendente de todos los proxies de entrada. · Estadísticas de Subida de Entrada · Habilita la recopilación de estadísticas para el tráfico ascendente de todos los proxies de entrada. · Estadísticas de Bajada de Salida · Habilita la recopilación de estadísticas para el tráfico descendente de todos los proxies de salida. · Bloqueado porque un túnel VPN saliente está activo: los túneles necesitan estos contadores, por lo que el panel habilita ambos en la configuración que crea. Los contadores son globales, por lo que son "directos" y también se cuentan todas las salidas escritas a mano. Elimine los túneles para recuperar esta configuración. · Estadísticas de Subida de Salida · Habilita la recopilación de estadísticas para el tráfico ascendente de todos los proxies de salida. · Enrutamiento WARP · Precaución: Antes de usar estas opciones, instale WARP en modo de proxy socks5 en su servidor siguiendo los pasos en el GitHub del panel. WARP enrutará el tráfico a los sitios web a través de los servidores de Cloudflare.

</details>

<a id="panel-template-117"></a>
<details>
<summary>settings/xray/dns.html</summary>

[web/html/settings/xray/dns.html](web/html/settings/xray/dns.html)

Confirmar · Eliminar · Editar · No hay servidores DNS añadidos. · No hay servidores Fake DNS añadidos. · Agregar Servidor · IP del cliente · Se utiliza para notificar al servidor la ubicación IP especificada durante las consultas DNS · Desactivar caché · Desactiva el almacenamiento en caché de DNS · Desactivar respaldo · Desactiva las consultas DNS de respaldo · Desactivar respaldo si coincide · Desactiva las consultas DNS de respaldo cuando se acierta en la lista de dominios coincidentes del servidor DNS · Habilitar DNS · Habilitar servidor DNS incorporado · Habilitar consulta paralela · Habilitar consultas DNS paralelas a múltiples servidores para una resolución más rápida · Estrategia de Consulta · Estrategia general para resolver nombres de dominio · Etiqueta de Entrada DNS · Esta etiqueta estará disponible como una etiqueta de entrada en las reglas de enrutamiento. · Usar Hosts del sistema · Usar el archivo hosts de un sistema instalado · Agregar DNS Falso · Configuraciones Generales · Restablecer

</details>

<a id="panel-template-118"></a>
<details>
<summary>settings/xray/outbounds.html</summary>

[web/html/settings/xray/outbounds.html](web/html/settings/xray/outbounds.html)

Cancelar · Confirmar · Eliminar · Editar · Falló · Restablecer Tráfico · ¿Confirmar restablecimiento de tráfico? · Salidas · Agregar salida · NordVPN · Probar · No existe ninguna cifra de tráfico para este saliente: los interruptores de Estadísticas de carga y descarga salientes en la pestaña Básicos están desactivados, por lo que el núcleo no cuenta los bytes salientes en absoluto. Esta no es una medida de cero. · Abajo · Arriba · Primero · Restablecer

</details>

<a id="panel-template-119"></a>
<details>
<summary>settings/xray/reverse.html</summary>

[web/html/settings/xray/reverse.html](web/html/settings/xray/reverse.html)

Confirmar · Eliminar · Editar · No hay proxies inversos añadidos. · Agregar reverso · Restablecer

</details>

<a id="panel-template-120"></a>
<details>
<summary>settings/xray/routing.html</summary>

[web/html/settings/xray/routing.html](web/html/settings/xray/routing.html)

Eliminar · Editar · Red · Puerto · Etiqueta equilibradora · Fuente IP · Puerto de origen · Ruta VLESS · Dominio · Agregar Regla · Abajo · Primero · Último · Arriba · Protocolo

</details>

<a id="panel-template-121"></a>
<details>
<summary>settings.html</summary>

[web/html/settings.html](web/html/settings.html)

Cancelar · Copiado · Cargando... · Configuraciones · Ocultar registro de pasos · Mostrar registro de pasos · Configuraciones de Bot de Telegram · Cada cambio realizado aquí debe ser guardado. Por favor, reinicie el panel para aplicar los cambios. · Configuraciones del Panel · Reiniciar Panel · ¿Está seguro de que desea reiniciar el panel? Haga clic en Aceptar para reiniciar después de 3 segundos. Si no puede acceder al panel después de reiniciar, por favor, consulte la información de registro del panel en el servidor. · Guardar · Ingrese el código de la aplicación para cambiar las credenciales del administrador. · Cambiar credenciales · Desactivar autenticación de dos factores · Ingresa el código de la aplicación para eliminar la autenticación de dos factores. · Activar autenticación de dos factores · Configuraciones de Seguridad · Servicio Systemd · Reiniciar también, desconectando a todo el mundo en: · +{n} nombres más · Progreso · ¿Eliminar el certificado {name} y todas las versiones guardadas en él? Esto no se puede deshacer. · Lo elimina junto con todas sus versiones guardadas. Se rechaza mientras algo lo siga sirviendo. · Caducado · Obtener SSL · Caduca en {days} días · Caduca hoy · Caduca mañana · Válido {days} días más · Let's Encrypt permite 5 certificados cada 7 días para este mismo conjunto exacto de nombres, y un intento fallido también cuenta. · Más pequeña y más rápida que RSA. Todos los clientes actuales la admiten; los muy antiguos puede que no. · Una curva mayor que P-256. Más lenta y admitida por menos clientes. · Funciona con todo, incluidos los clientes antiguos de Windows que usan SSTP e IKEv2. Elige este salvo que tengas un motivo para no hacerlo. · La misma compatibilidad que RSA 2048, con negociaciones más lentas y sin ninguna ganancia práctica de seguridad hoy en día. · Algoritmo de clave · Qué ha pasado · Nombre de host o dirección IP · Añadir un alias · Cambiar el alias · Lo que sea que te ayude a reconocerlo · Alias · Renovar · Una renovación se coordina con Let's Encrypt y está exenta de todos los límites, así que no cuesta nada. · Renovar ahora · Sustituye el certificado con el mismo método con el que se emitió la primera vez, así que no hay nada que volver a elegir. · Listo · No ha funcionado · Obteniendo tu certificado · Renovando tu certificado · Ver el registro · Todavía no se ha registrado nada · Preparando el cliente de certificados · Comprobando cuántos certificados quedan esta semana · Comprobando el token de Cloudflare · Comprobando el reloj de este servidor · Pidiendo el certificado a Let's Encrypt · Comprobando lo que necesita este servidor · Revisando el certificado que ya tienes · Comprobando los intentos recientes · Escribiendo el certificado en disco · Comprobando que el puerto 80 está libre · Comprobando que {name} apunta a este servidor · Comprobando los nombres que has pedido · Panel · Suscripciones · El nuevo certificado ya se está sirviendo. · ¿Dejar de servir este certificado en {target}? · Ese servicio volverá a HTTP sin cifrar tras el próximo reinicio y los navegadores avisarán de ello. Ahora mismo no se corta nada. · Añadir también {apex} · {apex} en sí NO queda cubierto. Un comodín cubre una sola etiqueta, así que cubre app.{apex} pero no {apex}. · {apex} también está en la lista, así que quedan cubiertos tanto el nombre a secas como sus subdominios. · Gestor SSL · Suscripción · Ciertas configuraciones son vulnerables a ataques. Se recomienda reforzar los protocolos de seguridad para prevenir posibles violaciones. · El puerto predeterminado del panel es vulnerable. Por favor, configure un puerto aleatorio o específico. · La ruta URI predeterminada del panel no es segura. Por favor, configure una ruta URI compleja. · El panel carece de una conexión segura. Por favor, instale un certificado TLS para la protección de datos. · La ruta URI JSON predeterminada de la suscripción no es segura. Por favor, configure una ruta URI compleja. · La ruta URI predeterminada de la suscripción no es segura. Por favor, configure una ruta URI compleja. · Alerta de Seguridad · Seguro · Dispositivos de confianza

</details>

<a id="panel-template-122"></a>
<details>
<summary>xray.html</summary>

[web/html/xray.html](web/html/xray.html)

Cargando... · Ajustes Xray · Actualizar · Cliente · Red · Puerto · Tráfico · (personalizado) · Se produjo un error al ejecutar Xray · Anuncios todos · IP privadas · Ruta VLESS · Configuración del núcleo · Aún no existe ningún archivo entrante o de configuración para este núcleo. Primero cree un entrante. · Desconectado/deshabilitado · Esperando que el nodo reciba la solicitud · Nodos y ubicaciones · Cada cambio realizado aquí debe ser guardado. Por favor, reinicie el panel para aplicar los cambios. · Equilibradores · Salidas · Reglas de enrutamiento · Perfil Avanzado · Agregar equilibrador · Selectores · Estrategia · Editar balanceador · Retira esta salida de su puerta de enlace antes de eliminarla. · Etiqueta · Perfil Básico · Agregar Servidor · Plantillas DNS · Dominios · Editar Servidor · IPs esperadas · Agregar DNS Falso · Editar DNS Falso · Subred del grupo de IP · Tamaño del grupo · Agregar salida · Agregar reverso · Dirección · Dominio · Editar salida · Editar reverso · Reverso · Probar · Error al probar la salida · Prueba fallida · Resultado de la prueba · Prueba exitosa · No contado · Tipo · Reiniciar Xray · Agregar Regla · Equilibrador · Destino · Editar Regla · Entrante · Información · Saliente · Fuente · Guardar configuración · Protocolo · No volver a mostrar · Esta conexión no es segura. Por favor, evite ingresar información sensible hasta que se active TLS para la protección de datos. · Alerta de Seguridad · Algo salió mal · Seguro

</details>

</details>
