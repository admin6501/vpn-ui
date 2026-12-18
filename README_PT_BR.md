# VPN-UI v1.0.0 — Primeira versão estável

[English](README.md) | [فارسی](README_FA.md) | [العربية](README_AR.md) | [Español](README_ES.md) | [Bahasa Indonesia](README_ID.md) | [日本語](README_JA.md) | [Português (Brasil)](README_PT_BR.md) | [Русский](README_RU.md) | [Türkçe](README_TR.md) | [Українська](README_UK.md) | [Tiếng Việt](README_VI.md) | [简体中文](README_ZH.md) | [繁體中文](README_ZH_TW.md)

[**Referência de opções do painel**](#panel-options)

VPN-UI é um painel de gerenciamento VPN multiprotocolo. **v1.0.0 é a primeira versão estável deste fork.** Fonte, instaladores e atualizações vêm de [admin6501/vpn-ui](https://github.com/admin6501/vpn-ui), baseado em [Sir-MmD/vpn-ui](https://github.com/Sir-MmD/vpn-ui) e [3X-UI](https://github.com/MHSanaei/3x-ui).

## Treze idiomas

O painel, a página do navegador de assinatura, o bot integrado do Telegram e os controles de UI compartilhados suportam inglês, persa, árabe, espanhol, indonésio, japonês, português do Brasil, russo, turco, ucraniano, vietnamita, chinês simplificado e chinês tradicional. Escolha o idioma da web no seletor de idiomas; configure o idioma do bot nas configurações do Telegram. O bot usa o idioma configurado, não uma preferência automática separada para cada chat do Telegram.

As solicitações da Web mantêm seu próprio idioma, incluindo painéis simultâneos e solicitações de assinatura. As variantes regionais são resolvidas para localidades suportadas. Diálogos, calendários e paginação usam o idioma selecionado. Identificadores de protocolo, chaves de configuração, nomes de comandos e saída de diagnóstico mantêm sua sintaxe original. Os instaladores de terminal usam inglês; o assistente de migração oferece persa e inglês. Consulte [docs/TRANSLATIONS.md](#guide-docs-translations-md).

## Protocolos e núcleos

| Tempo de execução | Protocolos e implementações |
| --- | --- |
| Raio X empacotado | VLESS, VMess, Trojan, Shadowsocks, Hysteria2, AnyTLS, TUIC, NaiveProxy, WireGuard |
| Back-ends VPN portáteis | OpenVPN (TCP/UDP), OpenConnect (ocserv), L2TP, PPTP, SSTP e IKEv2 |
| Túneis de kernel | WireGuard (`wg-c`), AmneziaWG (`awg`) e GRE, com IPsec ou FOU opcional quando compatível |
| Relés integrados | Proxy MTProto e proxy SSH com autenticação por conta |

O IPsec é selecionável na instalação principal e também é uma dependência compartilhada de L2TP/IKEv2. As dependências necessárias são retidas enquanto outro núcleo instalado precisa delas. Kernel WireGuard e Xray WireGuard nativo são implementações diferentes. O recurso SSH integrado encaminha o tráfego VPN; ele não fornece um shell raiz.

Os binários completos incluem backends portáteis, o núcleo Xray corrigido, um cliente ACME e seis arquivos de geodados: base, geoip/geosite do Irã e da Rússia. Pacotes de sistema operacional, módulos de kernel, cabeçalhos de kernel e DKMS permanecem como requisitos de host. A página Cores mostra o progresso da instalação, os pré-requisitos ausentes e o status real do serviço. O GRE simples não é criptografado, a menos que o IPsec esteja ativado; PPTP é um protocolo legado. Consulte [docs/ARCHITECTURE.md](#guide-docs-architecture-md).

## Usuários, grupos e assinaturas

Gerencie clientes em **Usuários**, infraestrutura em **Entradas** e atribuições de entrada reutilizáveis em **Grupos**. Uma conta pode usar vários locais e entradas compatíveis com uma cota e assinatura compartilhadas. As alterações do grupo atualizam as atribuições sem substituir as credenciais da conta. As trocas de associação individual e a troca de conta global permanecem separadas.

Os limites de tráfego são armazenados em bytes, apesar do nome do campo API `totalGB`. Uma conta com limite de tráfego zero tem tráfego ilimitado; uma expiração de zero significa tempo ilimitado. Os planos de início retardado começam na primeira utilização. Os totais de visão geral contam contas únicas, não um usuário para cada associação. Compartilhar um ID de assinatura entre contas distintas publica suas configurações juntas; ele não mescla suas identidades nem transforma seus limites separados em uma cota de conta compartilhada.

O núcleo agrupado atribui novo uso à sua entrada de origem. As informações da conta mostram as ações medidas e qualquer restante histórico não atribuído separadamente. A atualização preserva o uso existente; registros antigos somente de conta não podem recriar uma divisão histórica. Os pontos de extremidade do proxy externo são usados ​​consistentemente nas exportações de conta/configuração. Perfis OpenVPN e arquivos peer WireGuard podem ser baixados de suas visualizações de configuração correspondentes.

### Renovar, redefinir o tráfego e congelar

**Usuários → menu de três pontos do cliente → Renovar** limpa o upload/download atual em todas as suas assinaturas, inicia a duração completa do pacote a partir de agora e ativa a conta. São suportados planos somente de tráfego, somente por tempo, combinados e totalmente ilimitados. Cota, senha, UUID, ID de assinatura, chaves de dispositivo, endereços de pares e acesso de entrada permanecem inalterados. As durações legadas desconhecidas pedem o número de dias uma vez e lembram-se disso.

**Redefinir tráfego** limpa o uso atual sem reiniciar a expiração ou ativar uma conta desativada manualmente. **Congelar** pausa os dias restantes; o descongelamento restaura o restante. A renovação usa a duração total do pacote registrado. A contabilidade vitalícia e os contadores cumulativos de nós são preservados. Os limites do representante e os acessos a inbounds desativados continuam em vigor. Consulte [docs/CLIENT-RENEWAL.md](#guide-docs-client-renewal-md) e [docs/PANEL-GUIDE.md](#guide-docs-panel-guide-md).

### Limites de velocidade e acesso

As substituições de download/upload aceitam KB/s, MB/s ou Mbps. Vazio herda a configuração de entrada; zero significa ilimitado nessa direção. O armazenamento usa 1.024 bytes KB/s, enquanto Mbps significa megabits decimais. Os MB/s da UI usam bytes baseados em 1.024: **3 MB/s = 24 Mib/s ≈ 25.17 Mbps**. Os valores de velocidade são arredondados para pelo menos 1 KB/s quando positivos.

Os limites do IP de origem contam endereços visíveis, não dispositivos físicos atrás de um NAT. Os limites de sessão e de pares dependem do protocolo. WireGuard/AmneziaWG emitem configurações de dispositivos separadas. Os limites suportados são mostrados em cada formulário; os limites de sessão/IP do nó são locais para cada nó.

## Administradores e representantes

O administrador inicial é o proprietário do painel protegido. As funções de administrador e as concessões personalizadas determinam as operações; atribuições de grupo/entrada determinam seu escopo. Banco de dados sensível ao proprietário, autenticação e operações executáveis ​​mantêm proteção separada. Uma concessão explícita de configurações de painel abre sua página completa de configurações permitidas, incluindo Telegram, LDAP, certificados e configurações de serviço.

Novas contas representativas usam contabilidade baseada em consumo e funções com escopo definido. As contas pré-pagas existentes mantêm suas próprias regras de cobrança. As concessões de atualização, exclusão e redefinição de uso são separadas. A renovação manual requer permissão de atualização e redefinição com escopo mais restrito. A transferência de propriedade preserva as credenciais do cliente e é restrita aos proprietários elegíveis. Um representante cuja franquia se esgote permanece sujeito à política de desligamento configurada.

Cada conta conectada pode gerenciar seu próprio autenticador em **Segurança da conta**. A inscrição requer a senha atual e um código único válido. Os gerentes podem exigir inscrição de dois fatores para representantes; a inscrição pendente permite apenas segurança e logout da conta. Os segredos e links de assinatura devem ser tratados como credenciais.

## Nós com vários locais

Um painel central gerencia agentes de localização dedicados por meio de HTTPS verificado de saída. Um nó é emparelhado com um painel. Instale o agente em um servidor local separado e selecione os núcleos necessários na caixa de diálogo Núcleos do nó; a instalação inicial do agente não ativa nenhum núcleo VPN. Delegue o gerenciamento de nós com **Gerenciar nós e locais**. Os representantes não podem obter esta subvenção de infraestrutura.

A pesquisa do agente e a página de nós visíveis são atualizadas a cada segundo. Os diagnósticos do host são atualizados separadamente, normalmente a cada cinco segundos. Snapshots inalterados evitam reescrever tabelas de clientes; a configuração alterada reconcilia os núcleos afetados. A instalação/remoção principal, os controles de tempo de execução e as edições de configuração mostram progresso e reconhecimentos persistentes.

As contas mantêm uma cota central e assinatura em todos os locais. Os relatórios cumulativos aceitos não são cobrados duas vezes. As alterações são propagadas de forma assíncrona; o tráfego durante o voo e as localizações simultâneas podem exceder brevemente uma cota. Os dados do nó online ficam obsoletos após 35 segundos. A perda da concessão de gerenciamento por 90 segundos interrompe o plano de dados da VPN enquanto retém os contadores; um novo serviço de restauração de instantâneo válido. Consulte [docs/NODES.md](#guide-docs-nodes-md) e [docs/NODES.fa.md](#guide-docs-nodes-md).

## Requisitos do sistema

São necessários Linux amd64 (x86-64) ou arm64 (aarch64), acesso root, Bash e um sistema systemd em execução. Ubuntu 24.04 e Debian 12/13 são alvos de implantação recomendados. Privilégios de rede de host e módulos específicos de protocolo ainda são necessários. Uma instalação bem-sucedida do painel não certifica todos os protocolos em todas as distribuições, kernel ou VPS. Consulte [tabela.md](#guide-table-md).

O diretório de instalação padrão é `/opt/vpn-ui`. O executável instalado mantém o nome de compatibilidade `/opt/vpn-ui/vpn-ui-amd64` em ambas as arquiteturas. Os nomes de arquivos principais agrupados seguem sua arquitetura real. O nó usa `/opt/vpn-ui-node` e seu próprio serviço systemd.

## Instalar ou atualizar on-line

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/deploy.sh -o deploy.sh
sudo bash deploy.sh
```

O mesmo comando atualiza uma instalação padrão existente, mantendo seu banco de dados e configurações de login. Faça backup primeiro. Instalações novas imprimem credenciais aleatórias, porta e caminho da web. Abra o URL exato com o esquema HTTP/HTTPS impresso e substitua um endereço de escuta como `0.0.0.0` pelo endereço acessível do servidor. Instalações novas usam HTTP até que o TLS seja configurado.

Para um nó emparelhado existente, baixe e execute seu instalador; escolha instalar/atualizar no menu. O emparelhamento e os contadores existentes são preservados:

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/install-node.sh -o install-node.sh
sudo bash install-node.sh
```

Um novo nó deve utilizar o comando de emparelhamento gerado no painel central. O menu do nó também fornece status, início, parada, reinicialização, registros recentes e remoção confirmada. `--install` mantém o caminho direto de atualização sem menu. Consulte [management-cli-plan.md](#guide-management-cli-plan-md).

## Instalação e atualização offline

Baixe o binário de correspondência de arquitetura, `install-offline.sh` e `SHA256SUMS` da [versão estável](https://github.com/admin6501/vpn-ui/releases/tag/v1.0.0). Transfira-os juntos e verifique os arquivos disponíveis antes da instalação:

```bash
sha256sum --ignore-missing -c SHA256SUMS
sudo bash install-offline.sh ./vpn-ui-amd64
# ARM64: sudo bash install-offline.sh ./vpn-ui-arm64
```

A pergunta opcional de pré-requisito do apt é padronizada como **Não**, incluindo EOF. Não mantém a instalação do painel local; Sim, requer repositórios apt acessíveis. falhas do apt são relatadas e a instalação local continua. Pré-instale ou transfira os pacotes de sistema operacional e módulos de kernel necessários separadamente. As atualizações preservam o banco de dados, as credenciais e as configurações de TLS e mantêm backups de reversão privados.

O instalador registra `VPNUI_OFFLINE=1`, desativando downloads automáticos de pacotes, pesquisa de IP público e atualizações de geodados. O tráfego VPN ainda funciona; atualizações manuais, emissão/renovação WARP e ACME ainda precisam de internet. Para instalação do nó offline, use o binário do nó correspondente e `install-node.sh` com suas opções de emparelhamento. Consulte [docs/OFFLINE-INSTALL.md](#guide-docs-offline-install-md).

## Migração de backup PasarGuard

Instale primeiro um painel de destino compatível. Suas contas VPN e entradas devem estar vazias; as configurações web/TLS existentes do painel são preservadas. Execute:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/migration/install.sh)
```

Escolha persa ou inglês e forneça o caminho ZIP de backup absoluto. O pacote de migração contém scripts e configuração, e não outro binário do painel. Python 3 e descompactação são necessários. Para conversão offline, transfira e extraia `vpn-ui-auto-migration.zip` e, em seguida, execute seu `migrate.sh` diretamente com o caminho de backup.

Identidades de conta suportadas, propriedade de administrador, grupos/atribuições, hosts, hashes de senha e metadados de compatibilidade de assinatura são importados. Use a senha de administrador anterior; hashes não podem revelar a senha em texto simples. Os nós PasarGuard não são importados. Um domínio/IP alterado requer a atualização do endereço base da assinatura e a verificação dos endpoints exportados. Revise a configuração convertida e teste os protocolos que você realmente usa. Consulte [migration/INSTALL-MIGRATION.fa.md](#guide-migration-install-migration-fa-md).

## Operação, backup e recuperação

```bash
sudo vpn-ui
systemctl status vpn-ui --no-pager
journalctl -u vpn-ui -n 100 --no-pager
```

Use os dados de login privado impressos ou o menu de gerenciamento para recuperar o acesso. Pare o serviço antes de copiar os arquivos SQLite e retenha os sidecars WAL/SHM ou faça um backup SQLite consistente. Preserve material TLS, substituições de serviço e bancos de dados de nós com segurança. Uma redefinição ou renovação de tráfego não é uma restauração de banco de dados. A desinstalação remove dados; inspecione sua confirmação antes de continuar. Consulte [accounts-upgrade-guide.md](#guide-accounts-upgrade-guide-md) e [SECURITY.md](#guide-security-md).

## Liberar ativos

| Arquivo | Objetivo |
| --- | --- |
| `vpn-ui-amd64` | Painel central completo para Linux x86-64 |
| `vpn-ui-arm64` | Painel central completo para Linux aarch64 |
| `vpn-ui-node-amd64` | Agente de localização dedicado para Linux x86-64 |
| `vpn-ui-node-arm64` | Agente de localização dedicado para Linux aarch64 |
| `install-offline.sh` | Instalador/atualização de painel local com suporte para reversão |
| `install-node.sh` | Menu de instalação, atualização e gerenciamento de nós |
| `vpn-ui-auto-migration.zip` | Scripts de conversão e configuração do PasarGuard |
| `SHA256SUMS` | Somas de verificação SHA-256 para os sete artefatos para download acima |

## Construir, testar e documentar

```bash
git clone --recurse-submodules https://github.com/admin6501/vpn-ui.git
cd vpn-ui
./build.sh --help
./build.sh
```

Use o conjunto de ferramentas Go de `go.mod` e os submódulos/patches de segurança fixados. Uma versão completa deve construir seus núcleos, backends e todos os geodados; pacotes ignorados produzem binários de desenvolvimento. A construção requer dependências online, um conjunto de ferramentas C e ferramentas de construção de back-end, incluindo Docker quando necessário. ACME precisa de internet mesmo com seu cliente incluído.

O fluxo de trabalho de lançamento valida arquiteturas nativas, contabilidade focada e comportamento de permissão, caminhos reais de dados Xray/nó, instalação/atualização offline e comportamento do navegador em idiomas suportados. A matriz separada de protocolo/distribuição Incus requer um host VM privilegiado preparado e Internet; sua presença não é evidência de que todas as entradas da matriz foram executadas novamente. Consulte [test_unit/README.md](#guide-test-unit-readme-md), [docs/INDEX.md](#documentation), [api-reference.md](api-reference.md) e [.github/workflows/release.yml](.github/workflows/release.yml).

## Licença

[GPL-3.0](LICENSE). O projeto original e os avisos de terceiros permanecem intactos. READMEs de fornecedores/submódulos descrevem seus próprios componentes; use os guias deste garfo para instalação e operação do painel.


## Bot de vendas no Telegram

Um bot opcional de vendas e gestão de serviços VPN-UI com carteira está disponível para Ubuntu ou Debian. A instalação cria um banco local novo e não importa os dados do Cloudflare. [Guia do bot](#guide-telegram-bot-readme-sales-bot-md).

O bot de vendas independente usa persa e oferece múltiplos painéis, categorias, renovação cumulativa e migração opcional. [API](api-reference.md#representative-and-bot-integration) e [migração](#guide-docs-bot-location-migration-fa-md).

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/scripts/install-telegram-bot.sh -o install-telegram-bot.sh && sudo bash install-telegram-bot.sh
```

<!-- embedded-guides -->
<a id="documentation"></a>
## Documentação e guias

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
<summary>Referência de opções do painel</summary>


<a id="panel-template-1"></a>
<details>
<summary>activity.html</summary>

[web/html/activity.html](web/html/activity.html)

Todos · Cancelar · Fechar · Criar · Excluir · Desativado · Editar · Nenhum balanceador adicionado. · Ativado · Entrar · Sair · Nome do app · Excluir automaticamente os registros antigos de atividade · Tráfego bloqueado · Elegível · Última conexão roteada · Nenhuma conexão roteada ainda · Seleção manual · Rota preferida · Usado recentemente · Última seleção indisponível · Status ao vivo do balanceador indisponível · Alterado por · Responsável pelo cliente · Confirmar pagamento · O cliente pagou pela última alteração? · Data e hora · Excluir os registros de atividade correspondentes? · Excluir o histórico deste mês · Excluir até (UTC) · URL de download · Evento · Campos alterados · Ativa · Nenhuma saída está acessível no momento · Atualizar · Ocultar do meu histórico · Filtrar por conta · Os 60 registros mais recentes e todos os das últimas 24 horas estão protegidos. · Mostrar avisos de cota baixa · Mostrar avisos de expiração próxima · Mês (UTC) · Minha conta · Próximo · This entry is not hidden · Nenhum pagamento aguarda confirmação · Sistema operacional · Cota ou validade ampliada · Novos clientes, renovações e aumentos de cota ou validade ficam pendentes até você confirmar o pagamento. · Lembrar dos pagamentos dos meus clientes · Plataforma · Anterior · Registrar alterações de clientes · Cota restante · Exibir notificações de renovação automática · Renovações automáticas · Restore to history · Dias de retenção · Permitir que esta conta veja seu histórico de login e logout · Lixeira · Defina uma nova cota de tráfego e um prazo de validade ao restaurar um cliente. · Meus clientes · Excluir permanentemente · Excluir este item permanentemente? · Esvaziar lixeira · Excluir permanentemente todos os itens desta seção? · Administradores e revendedores · Restaurar · Proprietário desconhecido · E-mail · Expiração · Expiração (dias) · Renovar · Clientes · Fluxo Total · Alternativa · Menor Carga · Menos ping · Aleatório · Rodada Robin · Dias por GB · Saídas · Failover · Failover do gateway · Saídas de emergência · Saída principal · Saídas de reserva em ordem · Salvar · Com Sucesso · Ilimitado · Nome de Usuário

</details>

<a id="panel-template-2"></a>
<details>
<summary>admins.html</summary>

[web/html/admins.html](web/html/admins.html)

Todos · Cancelar · Confirmar · Criar · Excluir · Desativado · Editar · Ativado · Carregando... · Administradores · Sem dados. · Nada · Mover esta conta e seus clientes para a lixeira? As configurações, as cotas e a validade serão preservadas. · Adicionar Administrador · Permissões personalizadas · Excluir Administrador · Excluir este administrador? Isso não pode ser desfeito. · Editar Administrador · Apelido · Proprietário do painel · Permissões · Reatribuir Inbounds · Mova todos os inbounds pertencentes a este administrador para outro administrador. · Atribua os administradores a outra função antes de excluir esta. · Excluir esta função de administrador? · Nome da função · Funções de administradores · Super Administrador · Todas as permissões estão ativas. As operações protegidas são exclusivas do proprietário. · Autenticação de dois fatores · Nome de Usuário · Grupos · Status

</details>

<a id="panel-template-3"></a>
<details>
<summary>client_activity.html</summary>

[web/html/client_activity.html](web/html/client_activity.html)

Cancelar · Fechar · Excluir · Desativado · Ativado · Sem dados. · off-line · On-line · Atividade dos clientes · Atividade das conexões locais dos últimos 30 dias. Ative o registro nas configurações do cliente. · Cidade · Conexões · Primeira observação · Última observação · A localização por IP é aproximada. · Consulta de IP on-line · Ao ativar, IPs públicos sem dados de localização ou operadora são enviados ao IPWhois via HTTPS ao abrir os detalhes do cliente. · Estado ou região · Detalhes de IP e domínio · Atualizar · Operadora de rede · Próximo · Nenhuma atividade de cliente para exibir · Intervalo observado · Domínios observados · Endereços IP observados · Anterior · Excluir todos os registros de atividade · Excluir permanentemente todos os registros de atividade acessíveis, incluindo os que estão fora da pesquisa? · Excluir registros deste cliente · Excluir permanentemente os registros de atividade selecionados deste cliente? · De (UTC) · Até (UTC) · Deixe as duas datas em branco para excluir os registros selecionados de todas as datas. O intervalo inclui ambas as datas e usa o início da conexão. · Registrar atividade de conexão · Duração · Horário de desconexão · Histórico de conexões · Horário de conexão · Consumo total · Horário de desconexão desconhecido · Atualização automática · Intervalo · Detalhes · Baixar · Carregar · Minutos · Segundos · Pesquisar · Algo deu errado

</details>

<a id="panel-template-4"></a>
<details>
<summary>clients.html</summary>

[web/html/clients.html](web/html/clients.html)

Cancelar · Comentário · Copiado · Copiar · Excluir · Encerrado · Desativado · Editar · Ativado · Última vez online · Carregando... · Clientes · off-line · On-line · Clientes expirados · Proprietário desconhecido · Adicionar Vários · Alterar proprietário · Padrão · Iniciar Após Primeiro Uso · Congelar · Congelado · Proprietário / revendedor · A conta é movida para a lista do novo proprietário. O uso anterior permanece cobrado do revendedor anterior. · Alterar proprietário da conta · descongelar · Informações da Conta · Adicionar Cliente · Renovação automática · Renovações restantes · dias após o primeiro uso · Este cliente será excluído de todos os inbounds que o atendem: · Excluir Cliente · Linhas mais compactas · E-mail · Expiração · Entrada · Taxa de download e upload (~10 segundos) · Nenhum inbound · A conta mantém as credenciais, a cota e o histórico de uso, mas nada a atende: não poderá conectar até que um inbound seja marcado. · senha · Quantidade de protocolos · Cota de Tráfego · Renovar · Aplicam-se as permissões e o saldo do representante. Pacotes de dias por GB são comprados integralmente na renovação. · Duração do pacote (dias) · Zera o envio e recebimento, reinicia o prazo agora e ativa o cliente. Mantém a franquia, conexões, acessos e histórico total. · A duração original não foi registrada. Informe os dias uma vez para as próximas renovações. · Linhas mais espaçadas · Buscar por email, observação ou inbound · selecionado(s) · Link de compartilhamento · ligação · compartilhado · Este valor inclui uso cuja entrada de origem não foi registrada. Essa parte compartilhada já está incluída no total da conta. · Ordenar por · Dias restantes (menor primeiro) · Nome · Cliente mais recente · Cliente mais antigo · Tráfego restante % (menor primeiro) · dias · Expirada · Nunca · nome de usuário VPN · usuário · Tráfego Total · Atualização automática · Intervalo · Operações em massa · Limpar · Excluir Clientes Esgotados · Todos os clientes do painel · Apenas meus clientes · Excluir os clientes expirados no escopo selecionado? · Exportar PDF · Exportar TXT · Informações · Redefinir Tráfego de Todos os Clientes · Redefinir Tráfego · Tem certeza de que deseja redefinir o tráfego? · Assinatura · Senha · Redefinir · Ilimitado

</details>

<a id="panel-template-5"></a>
<details>
<summary>common/client_audit.html</summary>

[web/html/common/client_audit.html](web/html/common/client_audit.html)

Comentário · Desativado · Ativado · Entrada · Responsável pelo cliente · Credenciais · Grupos · Validade inicial · Cota inicial · Limites · Cota restante · Período de renovação · Renovações automáticas · O consumo atual foi zerado · Iniciar Após Primeiro Uso · Congelado · E-mail · Tráfego Total · Redefinir · Status · Baixado · Validade · Sem validade · Cota total · Enviado · Ilimitado · Uso

</details>

<a id="panel-template-6"></a>
<details>
<summary>common/device_lock.html</summary>

[web/html/common/device_lock.html](web/html/common/device_lock.html)

Sair · Senha Atual · Esqueceu o PIN? · Painel bloqueado · Redefinir o PIN do dispositivo · Desbloquear · Código

</details>

<a id="panel-template-7"></a>
<details>
<summary>common/page.html</summary>

[web/html/common/page.html](web/html/common/page.html)

Fechar · Downloads de apps da assinatura · Status dos balanceadores · Histórico de alterações de clientes · Atividade dos clientes · Clientes expirados · Histórico de entrada e saída · Clientes com menos de 1 GB · Clientes que expiram em até 1 dia · Pagamentos pendentes · Renovações automáticas · Atividade · Lixeira · Bloquear painel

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

Administradores · Clientes · Recolher barra lateral · Configurações de núcleo · Visão Geral · Expandir barra lateral · Entrada · Sair · Navegação principal · Revendedores · Configurações do Painel · Configurações Xray · Segurança da conta · Grupos · Nós e localizações · Bot do Telegram

</details>

<a id="panel-template-10"></a>
<details>
<summary>component/aSubBlock.html</summary>

[web/html/component/aSubBlock.html](web/html/component/aSubBlock.html)

Assinatura

</details>

<a id="panel-template-11"></a>
<details>
<summary>component/aTableSortable.html</summary>

[web/html/component/aTableSortable.html](web/html/component/aTableSortable.html)

Confirmar · Sem dados. · Redefinir

</details>

<a id="panel-template-12"></a>
<details>
<summary>component/aThemeSwitch.html</summary>

[web/html/component/aThemeSwitch.html](web/html/component/aThemeSwitch.html)

Escuro · Tema · Ultra Escuro

</details>

<a id="panel-template-13"></a>
<details>
<summary>component/bulkOpsModal.html</summary>

[web/html/component/bulkOpsModal.html](web/html/component/bulkOpsModal.html)

Fechar · Selecionar tudo · Adicionar aos grupos · Grupo de destino · As alterações do grupo se aplicam a todos os seus usuários. Adicione novas entradas a um grupo antes de usá-las. · Mover membros do grupo · Todos os usuários do grupo de origem serão movidos para o grupo de destino e permanecerão nos demais grupos. · Remover dos grupos · Grupo de origem · Grupos · Valor · Aplicar · Operações em massa · contas selecionadas · dias · HEC · Uma conta só pode estar em uma entrada l2tp, pptp ou ikev2 por vez. Cada um deles é autenticado por meio de um daemon compartilhado que não nomeia o de entrada, portanto, um segundo daemon nunca seria usado silenciosamente. · Adicionar dias · Adicionar tráfego · Excluir · Desativar · Ativar · Congelar · Subtrair dias · Subtrair tráfego · descongelar · Operação · Ignorar contas desativadas · Ignorar contas de início após primeiro uso · Ignorar contas ilimitadas

</details>

<a id="panel-template-14"></a>
<details>
<summary>component/clientActionIcons.html</summary>

[web/html/component/clientActionIcons.html](web/html/component/clientActionIcons.html)

Cancelar · Excluir · Mais Informações · Remover deste inbound · A conta continua funcionando em todos os outros inbounds que a atendem. · Exportar PDF · Exportar TXT · Configuração AmneziaWG · Configuração GRE · Configuração SSH · Configuração WireGuard · Código QR

</details>

<a id="panel-template-15"></a>
<details>
<summary>component/clientActions.html</summary>

[web/html/component/clientActions.html](web/html/component/clientActions.html)

Cancelar · Confirmar · Excluir · off-line · On-line · Congelar · descongelar · Online, em uma das entradas Xray desta conta. O Xray não informa qual delas. · Afetado · Excluir permanentemente %INBOUNDS% de entrada(s) e %CLIENTS% conta(s)? Excluir uma entrada remove todas as suas contas. Isto não pode ser desfeito. · Bulk update applied / skipped · Selecione pelo menos uma entrada. · Operações em massa · Ignorado · Tem certeza de que deseja excluir todos os clientes esgotados? · Excluir Clientes Esgotados · Excluir Cliente · Tem certeza de que deseja excluir o cliente? · Nenhuma conta selecionada · veiculado em %COUNT% entradas · Uma conta só pode estar em uma entrada l2tp, pptp ou ikev2 por vez. Cada um deles é autenticado por meio de um daemon compartilhado que não nomeia o de entrada, portanto, um segundo daemon nunca seria usado silenciosamente. · Tem certeza de que deseja redefinir o tráfego de todos os clientes? · Redefinir Tráfego de Todos os Clientes · Tem certeza de que deseja redefinir o tráfego dos clientes deste inbound? · Redefinir Tráfego dos Clientes · Redefinir Tráfego · Tem certeza de que deseja redefinir o tráfego? · Falha na exportação · Disponível · Contas que serao processadas · Trafego insuficiente para todo o lote. Faltam · Código QR · Redefinir

</details>

<a id="panel-template-16"></a>
<details>
<summary>component/trusted_devices.html</summary>

[web/html/component/trusted_devices.html](web/html/component/trusted_devices.html)

Configuração salva · Senha Atual · Salvar · Administrador · Permitir desativar o bloqueio automático · Aplicar a duração aos dispositivos existentes · Bloqueio automático por inatividade · Alterar o PIN do dispositivo · Confirmar PIN · Este dispositivo · Dias restantes · Ativar dispositivos confiáveis · Confiar neste dispositivo · Este dispositivo agora é confiável e tem um PIN configurado. · Expirado · Vencimento da confiança · Primeiro acesso · Última atividade · Inatividade máxima (s) · Inatividade mínima (s) · Minutos · Desativar bloqueio automático · PIN atual · Proprietário do painel · Revendedor · Redefinir o PIN do dispositivo · Revogar confiança do dispositivo · Revogar todos os dispositivos desta conta · Revogado · Buscar por nome ou ID da conta · Segundos · Dispositivos confiáveis · Validade da confiança (dias) · Confiável · Confiável desde · Código

</details>

<a id="panel-template-17"></a>
<details>
<summary>core.html</summary>

[web/html/core.html](web/html/core.html)

Cancelar · Fechar · Confirmar · Baixar · Carregando... · Configurações de núcleo · ausente · Adicionar núcleo · Já instalado neste host. · Esses núcleos ainda não estão instalados neste host: · Mais núcleos disponíveis · back-end · Integrado ao VPN-UI · Verifique tudo · Este arquivo é gerado. Uma edição errada para o núcleo e todos os clientes dele ficam sem conexão. · Arquivo · O núcleo não voltou a subir com esta configuração. · O painel escreve este arquivo a partir das configurações das entradas. Salvar uma edição congela o arquivo: entradas e clientes que você adicionar depois não aparecerão nele, e nos núcleos que leem dele a lista de clientes eles não conseguirão conectar, até você voltar ao padrão. O painel verifica o que consegue e devolve o texto anterior quando o núcleo não sobe, mas uma configuração que sobe e depois se comporta mal ele não tem como detectar. · Este núcleo não tem arquivo de configuração. O estado dele fica no netlink do kernel, ou ele roda dentro do próprio painel. · Este núcleo ainda não tem nenhuma entrada. Adicione uma entrada primeiro e depois volte para editar a configuração. · Substituído · Voltar ao padrão · Salvar e aplicar · Salvar esta substituição, reescrever o arquivo e reiniciar o núcleo agora? · Editor avançado de configuração · console de configuração · WireGuard ofuscado, construído usando DKMS · Túneis de roteador com IPsec opcional · IKEv2/IPsec para clientes nativos · discagem L2TP/IPsec para clientes nativos · proxy MTProto do telegrama · VPN TLS compatível com AnyConnect · OpenVPN sobre TCP/UDP com perfis .ovpn · PPTP legado para clientes mais antigos · serviço de autenticação integrado · Gateway SSH integrado ao painel · SSTP sobre HTTPS · Kernel WireGuard · mecanismo de roteamento de tráfego Xray · desativado · Editar configuração · ativado · ainda usado pela(s) entrada(s) %d. Exclua-os primeiro. · Ocultar registro de etapas · Entrada · Inicializar configuração · Instalado · encaminhamento de IP · iproute2 · Módulos do kernel · Núcleo do sistema · Registros · nftables · Nenhum registro disponível ainda. · Instale mais núcleos neste host. Qualquer coisa já instalada continua funcionando intacta. · Adicionar núcleos · Nada para mostrar aqui. · Instalação selecionada · Escolha os núcleos VPN que este servidor deve executar. Somente o que você escolher será instalado e você poderá adicionar ou remover núcleos posteriormente, a qualquer momento. Xray, RADIUS e SSH estão integrados ao painel e estão sempre disponíveis. · Escolha os núcleos para instalar · Desinstalação selecionada · Remova núcleos deste host. Os requisitos compartilhados com um núcleo que você mantém (IPsec, por exemplo, é compartilhado por L2TP e IKEv2) são mantidos. Um núcleo com entradas não pode ser removido até que seja excluído. · Desinstalar núcleos · presente · Carregue os módulos de kernel necessários e ative o encaminhamento de IP. É seguro executar repetidamente. · Execute novamente a configuração · Reinicializar o servidor agora? Cada conexão cairá por cerca de um minuto enquanto é reiniciada. · Detalhes · Xray, OpenVPN, OpenConnect, SSTP e RADIUS não são afetados e continuam em execução. L2TP e PPTP permanecem off-line até você reinicializar. · Mais tarde · Carrega após reinicialização · Reinicialize agora · Pacote instalado · Reinicialização necessária para concluir a configuração · Este kernel não fornece os módulos PPP/L2TP que L2TP e PPTP precisam. A instalação instalou um kernel que faz isso e o definiu como o padrão de inicialização. O Linux carrega apenas módulos novos a partir de uma nova inicialização, portanto, é necessária uma reinicialização para terminar. · O servidor está reinicializando · O painel ficará inacessível por cerca de um minuto e depois retornará automaticamente. Esta página se reconectará sozinha. · Atualizar · Reiniciar · Executar configuração · Configuração concluída · Configuração concluída com erros; revise as etapas com falha · Antes que os núcleos da VPN possam ser executados, o host precisa de uma configuração única. É seguro rodar em qualquer distribuição Linux e pode ser repetido a qualquer momento. · back-end VPN ainda não configurado · Configurando o back-end VPN… · Compartilha requisitos de host com · Mostrar registro de etapas · Erro · Inativo (sem entrada) · Não instalado · Em execução · Parado · Extrair daemons agrupados · Habilitar encaminhamento de IP · Configurar IPsec (caronte) · Carregar módulos do kernel · Parar · Status e controle de cada núcleo de back-end · Sistema/Provisionamento · Configurações dos núcleos · Desmarque tudo · desinstalar console · Desinstalar núcleo · Núcleos removidos · as entradas são atendidas pelos núcleos que você está removendo. Escolha o que fazer com eles: · Exclua também as entradas · Os inbounds e seus clientes são removidos junto com o núcleo. · Mantenha a entrada · Eles permanecem na lista, mas param de funcionar até que o núcleo seja instalado novamente. · Esses núcleos ainda possuem entradas · Mantido, porque um núcleo que você ainda possui precisa dele · Removendo núcleos... · Versão · Bloqueado · Log ao Vivo · Este painel vem com um núcleo Xray fixado e corrigido incluído no binário. Não é permitido alterar ou atualizar a versão principal. · Reinicie todos os núcleos

</details>

<a id="panel-template-18"></a>
<details>
<summary>form/client.html</summary>

[web/html/form/client.html](web/html/form/client.html)

Comentário · Servidor · Iniciar Após Primeiro Uso · Duração · Renovação Automática · Renovação automática após expiração. (0 = desativado)(unidade: dia) · Segredo · proxy externo · Limite de IP · Desativa o inbound se o número ultrapassar o valor definido. (0 = desativar) · Log de IP · O histórico de IPs. (para ativar o inbound após a desativação, limpe o log) · Limpar o Log · E-mail · Por favor, forneça um endereço de e-mail único. · Ativado · Deixe em branco para nunca expirar · = Ilimitado. (unidade: GB) · Porta · Redefinir Tráfego · Para encontrar seu URL de assinatura, navegue até 'Detalhes'. Além disso, você pode usar o mesmo nome para vários clientes. · Por favor, forneça o ID do Chat do Telegram. (use o comando '/id' no bot) ou (@userinfobot) · Fluxo Total · Senha de autenticação · em branco = endereço dinâmico · Clique para obter IPs · Use um endereço de retransmissão ou CDN nos links exportados desta conta. Isso altera os links, não o ouvinte do servidor. Deixe desativado para usar o endereço do servidor. · rótulo (opcional), por ex. filial · Proxy MTProto · Alterar o nome de usuário altera as credenciais de autenticação. · Telegram ID do bate-papo · Atualize a configuração em cada dispositivo após alterar este nome de usuário. · Endereço IPv4 público do roteador do cliente. Deixe em branco para um endereço dinâmico no túnel compartilhado. · Nome de usuário de autenticação NaiveProxy opcional. Deixe em branco para usar o e-mail da conta. O nome de usuário deve ser exclusivo nesta entrada. · Dias por GB · A menor conta que este revendedor pode criar. · Selecionar data · Expirado · Assinaturas · Senha · Observação · Redefinir · Segurança · Uso · Nome de Usuário

</details>

<a id="panel-template-19"></a>
<details>
<summary>form/inbound.html</summary>

[web/html/form/inbound.html](web/html/form/inbound.html)

Ativado · IP de Escuta · Aceitar · Limites de acesso · Contas · Anuncia aos clientes um host ou porta diferente daquele em que este atende. · Desativado · proxy externo · quantos dispositivos ou endereços uma conta pode conter aqui e o que acontece no limite. · Como os bytes se movem, além das opções de soquete e da máscara final que os acompanham. · Identidade · Porta IKE (UDP), padrão 500. Clientes personalizados podem usar uma porta diferente; cada entrada pode usar o seu próprio. · Limite de IP · Estratégia de limite de IP · escuta em · Máximo de IPs de clientes simultâneos por conta nesta entrada. 0 = sem limite. O limite de IP do próprio cliente substitui esse padrão. Os dispositivos atrás de um NAT compartilham um IP e contam como um, portanto, isso limita os endereços, não os dispositivos. · A maioria dos clientes usa a porta 1701 · A maioria dos clientes usa a porta 1723 · Movido · Porta NAT-T · Porta NAT-Traversal (UDP), padrão 4500. Usada quando um NAT é detectado entre cliente e servidor. · Rede · Nova entrada · Ainda não criado. Isto é o que você está digitando. · Porta · Protocolo · Opções específicas para · Cota e faturamento · Rejeitar · Segurança · Portas separadas · Configurações · Cheirando · SSTP encapsula PPP em TLS; o cliente se conecta por TLS nesta porta TCP. A maioria dos clientes usa a porta 443 (a porta HTTPS). · Armazenado na linha de entrada e igual em todos os protocolos. · TCP e UDP são transportes diferentes, portanto, ambos podem vincular o mesmo número de porta. Desligado (padrão): eles compartilham uma porta. Ativado: forneça ao TCP sua própria porta. · Os endereços e resolvedores que esta entrada entrega aos seus clientes. · O certificado e os segredos com os quais este protocolo é autenticado. · TLS, REALITY e o certificado que esta entrada apresenta. · Transporte · Porta UDP na qual esta interface AmneziaWG escuta. 51821 é a convenção, mas cada entrada awg é sua própria interface e precisa de sua PRÓPRIA porta, portanto, entradas adicionais devem ser diferentes. · Porta UDP na qual esta interface WireGuard escuta. 51820 é a convenção, mas cada entrada wg-c é sua própria interface e precisa de sua PRÓPRIA porta, portanto, entradas adicionais devem ser diferentes. · O que o núcleo lê de uma conexão para roteá-la. · Como é chamada essa entrada e onde ela escuta. · Quando uma conta já está no seu limite de IP e um novo IP do cliente se conecta: rejeite o novo ou aceite-o e desconecte o IP mais antigo dessa conta (todas as suas conexões). Aplica-se a todas as contas nesta entrada. · Duração · Último Reset · Deixe em branco para nunca expirar · = Ilimitado. (unidade: GB) · Deixe em branco para ouvir todos os IPs · Diariamente · A cada hora · Mensalmente · Nunca · Semanalmente · Reinicia automaticamente o contador de tráfego em intervalos especificados · Reset de Tráfego · Aplicar Após · Limita cada conta deste inbound a uma taxa fixa. O limite é por conta: cada cliente recebe sua própria cota nessa taxa, não é um total compartilhado. · Baixar · Taxa de download por conta, em KB/s. 0 = sem limite. · = Limitar desde o início. (unidade: GB) · Define as taxas de download e upload separadamente. Quando desligado, uma taxa limita cada direção por si só (não é um total combinado). · Separar Direções · Limite de Velocidade · Carregar · Taxa de upload por conta, em KB/s. 0 = sem limite. · Taxa · Taxa por conta, em KB/s. Limita download e upload separadamente, cada um nessa taxa. 0 = sem limite. · Fluxo Total · Conta o tráfego a uma taxa maior depois que o cliente ultrapassa um limite. O tráfego abaixo do limite é contado normalmente. · = Aplicar a todo o tráfego. (unidade: GB) · Multiplicador de Tráfego · Multiplicador · Quantas vezes o tráfego acima do limite conta na cota do cliente. Por exemplo, 2 conta 10 MB de uso como 20 MB. · Porta TCP · Porta UDP · Este servidor · Servidor/local · Selecionar data · Observação

</details>

<a id="panel-template-20"></a>
<details>
<summary>form/inbound_legacy.html</summary>

[web/html/form/inbound_legacy.html](web/html/form/inbound_legacy.html)

Ativado · IP de Escuta · Aceitar · Desativado · Porta IKE (UDP), padrão 500. Clientes personalizados podem usar uma porta diferente; cada entrada pode usar o seu próprio. · Limite de IP · Estratégia de limite de IP · Máximo de IPs de clientes simultâneos por conta nesta entrada. 0 = sem limite. O limite de IP do próprio cliente substitui esse padrão. Os dispositivos atrás de um NAT compartilham um IP e contam como um, portanto, isso limita os endereços, não os dispositivos. · A maioria dos clientes usa a porta 1701 · A maioria dos clientes usa a porta 1723 · Porta NAT-T · Porta NAT-Traversal (UDP), padrão 4500. Usada quando um NAT é detectado entre cliente e servidor. · Porta · Rejeitar · Portas separadas · SSTP encapsula PPP em TLS; o cliente se conecta por TLS nesta porta TCP. A maioria dos clientes usa a porta 443 (a porta HTTPS). · TCP e UDP são transportes diferentes, portanto, ambos podem vincular o mesmo número de porta. Desligado (padrão): eles compartilham uma porta. Ativado: forneça ao TCP sua própria porta. · Porta UDP na qual esta interface AmneziaWG escuta. 51821 é a convenção, mas cada entrada awg é sua própria interface e precisa de sua PRÓPRIA porta, portanto, entradas adicionais devem ser diferentes. · Porta UDP na qual esta interface WireGuard escuta. 51820 é a convenção, mas cada entrada wg-c é sua própria interface e precisa de sua PRÓPRIA porta, portanto, entradas adicionais devem ser diferentes. · Quando uma conta já está no seu limite de IP e um novo IP do cliente se conecta: rejeite o novo ou aceite-o e desconecte o IP mais antigo dessa conta (todas as suas conexões). Aplica-se a todas as contas nesta entrada. · Duração · Último Reset · Deixe em branco para nunca expirar · = Ilimitado. (unidade: GB) · Deixe em branco para ouvir todos os IPs · Diariamente · A cada hora · Mensalmente · Nunca · Semanalmente · Reinicia automaticamente o contador de tráfego em intervalos especificados · Reset de Tráfego · Aplicar Após · Limita cada conta deste inbound a uma taxa fixa. O limite é por conta: cada cliente recebe sua própria cota nessa taxa, não é um total compartilhado. · Baixar · Taxa de download por conta, em KB/s. 0 = sem limite. · = Limitar desde o início. (unidade: GB) · Define as taxas de download e upload separadamente. Quando desligado, uma taxa limita cada direção por si só (não é um total combinado). · Separar Direções · Limite de Velocidade · Carregar · Taxa de upload por conta, em KB/s. 0 = sem limite. · Taxa · Taxa por conta, em KB/s. Limita download e upload separadamente, cada um nessa taxa. 0 = sem limite. · Fluxo Total · Conta o tráfego a uma taxa maior depois que o cliente ultrapassa um limite. O tráfego abaixo do limite é contado normalmente. · = Aplicar a todo o tráfego. (unidade: GB) · Multiplicador de Tráfego · Multiplicador · Quantas vezes o tráfego acima do limite conta na cota do cliente. Por exemplo, 2 conta 10 MB de uso como 20 MB. · Porta TCP · Porta UDP · Este servidor · Servidor/local · Selecionar data · Protocolo · Observação

</details>

<a id="panel-template-21"></a>
<details>
<summary>form/outbound.html</summary>

[web/html/form/outbound.html](web/html/form/outbound.html)

Ofuscação · Clientes · Criptografia · Servidor · Nada · E-mail · UUID · Versão · Fluxo · pulsação · Nome da Interface · Aleatório · TCP keepalive inativo (segundos) · intervalo de manutenção de atividade TCP (segundos) · TCP tempo limite de dados não reconhecido (milissegundos) · Tipo · Endereço · Intervalo · Cliente · Rede · Porta · Chave Pública · Sem cabeçalho gRPC · Concorrência máxima · Conexões máximas · Ação · Estratégia de endereço portuário · A TUIC exige um ALPN não vazio. Utilize h3. · Aplicar para · Matriz · Senha de autenticação · Autoridade · BBR (automático) · dados binários · Velocidade de download Brutal · Velocidade de upload Brutal · Regras de domínio separadas por vírgula, por ex. domínio:example.com, completo:example.com · Simultaneidade · Congestionamento · Tabela Personalizada · Tabelas Personalizadas · Multiplicador CWND · Depurar · Atraso · Atraso (ms) · Proxy de discador · Desativar caminho MTU Dis · Link descendente (MB/s) · Velocidade de download · Lista de configurações ECH · Insira as impressões digitais SHA256 (base64) · Forçar Brutal · Fragmento · Cabeçalho personalizado · Cabeçalho DNS · Cabeçalho DTLS 1.2 · Cabeçalho SRTP · Cabeçalho uTP · Cabeçalho do vídeo WeChat · Cabeçalho WireGuard · Período de batimento cardíaco · Intervalo(s) de salto · Portos de salto · Tempo limite da sessão ociosa, em segundos. Deixe em branco para 30. O valor deve ser superior a 5; a biblioteca de sessões substitui valores menores por 30. · Número mínimo de sessões ociosas para manter prontas para reutilização. Cada um consome memória e uma conexão. Deixe em branco para o padrão. · Intervalo para verificação de sessões ociosas, em segundos. Deixe em branco para 30. O valor deve exceder 5. Esta configuração do cliente não precisa corresponder ao servidor. · Verificação de inatividade · Tempo limite ocioso · Janela de inicialização · Recebimento de conexão inicial · Recebimento de fluxo inicial · Janela de fluxo inicial · IPs bloqueados · Mantenha-se vivo · Período de manter vivo · Período(s) de atividade · Intervalo de manutenção de atividade, em segundos. Deixe em branco para o padrão principal de 10. · Comprimento · Janela de conexão máxima · Máximo de recebimento de conexão · Máximo de bytes de cada postagem · Tempo limite máximo de inatividade (s) · Máximo de fluxos de entrada · Tempo máximo de solicitação · Máximo de segundos reutilizáveis · Tempos máximos de reutilização · Janela máxima de envio · Divisão máxima · Máximo de recebimento de fluxo · Janela de fluxo máximo · Mínimo ocioso · Intervalo mínimo de upload (Ms) · mKCP Original · mldsa65 Verificar · Modo · Modo múltiplo · ALPN deve corresponder ao servidor. Use h3, a menos que o servidor esteja configurado de outra forma. Uma incompatibilidade causa uma falha de handshake TLS. · O modo nativo usa datagramas QUIC para UDP. O modo quic transporta UDP em fluxos QUIC confiáveis; a perda de pacotes pode atrasar pacotes posteriores. · Sem ajuste de kernel · Sem reutilização · Ruído · Ruídos · Senha de ofuscação · Nome de usuário NaiveProxy separado opcional. Deixe em branco para usar o e-mail da conta como nome de usuário HTTP Básico. · Abra uma nova sessão para cada conexão em vez de reutilizar uma sessão inativa. Isso adiciona um handshake e pode ajudar quando um servidor ou dispositivo de rede manipula a reutilização de sessão incorretamente. · Pacote · Pacotes · Preenchimento máximo · Preenchimento mínimo · Pares · Penetrar · Fixe a chave do host do servidor SSH com sua impressão digital SHA256 ou MD5 herdada. Deixe em branco para confiar na primeira chave observada, que é registrada para fixação posterior. Uma chave fixada incompatível recusa a conexão. · certificado de peer fixado Sha256 · Algoritmo de controle de congestionamento QUIC. O servidor deve suportá-lo; os algoritmos selecionados podem diferir de acordo com a direção. · Parâmetros QUIC · Faixa Rand · Redirecionar · Reservado · Resolvedores · Tipo de resposta · Marca de rota · Regras · Envie a primeira solicitação com o handshake TLS para economizar uma viagem de ida e volta. Esta primeira solicitação pode ser reproduzida. Habilite somente quando o servidor suportar. · Indicação do nome do servidor · Servidores · ID curto · Qtype único (por exemplo, 28) ou lista/range (por exemplo, 1, 3, 23-24) · Corda · Máscaras TCP · E-mail da conta no servidor, usado para contabilização de tráfego. É também o nome de usuário HTTP básico padrão. · UDP Salto · UDP Intervalo de salto máximo(s) · UDP Intervalo mínimo (s) de salto · Porta de salto UDP · Máscaras UDP · UDP sobre TCP · Relé UDP · Link ascendente (MB/s) · Velocidade de upload · 0 (modo BBR), por exemplo, 100 mbps · 0 = padrão · verificar certificado de peer por nome · Pré-conexão Vision · Semente Vision · Transporte HTTP do cliente: TCP usa HTTP/2 sobre TLS; O UDP usa HTTP/3 sobre QUIC e requer UDP funcional. O servidor deve suportar os transportes selecionados. Isso também atualiza as configurações de transporte e ALPN. · Trabalhadores · X-Bytes de preenchimento · Objeto XHTTP · Simultaneidade xudp · guarde o armazenado · Mux · Nome do serviço · Estratégia · Domínio · Ignorado enquanto um proxy do discador está configurado: o proxy do discador tem precedência e a interface nunca é ligada. · Link · Enviar Através de · Endereço do servidor SSH · Autenticação · Chave Privada · Pino chave do host · senha da chave · Senha · Porta SSH · Status · Nome de Usuário · Etiqueta · Tag Única · Remover o segredo armazenado · Importar do arquivo · Escolha um arquivo · A alteração do tipo de túnel substitui este túnel. Todos os campos devem ser digitados novamente, inclusive as chaves e senhas, pois os armazenados pertencem ao protocolo anterior. · Abrir configurações principais · Esta saída já está fixada no dispositivo do túnel, portanto deixe em branco, a menos que você precise de um endereço de origem específico. Deve então ser um endereço mantido pelo próprio túnel; qualquer outra coisa, incluindo um nome de host, é ignorada e o túnel é usado como está. · Status do túnel · Itens separados por vírgula · IPs Permitidos · Estratégia de Domínio · Ponto Final · Chave Pré-Compartilhada · Chave Secreta · Caminho · Protocolo · Redefinir · Segurança · Transmissão

</details>

<a id="panel-template-22"></a>
<details>
<summary>form/protocol/anytls.html</summary>

[web/html/form/protocol/anytls.html](web/html/form/protocol/anytls.html)

Número de Clientes · Camuflagem para os tamanhos de registro TLS dos primeiros registros de uma sessão, que é a parte que um censor pode medir sem descriptografar nada. Cada linha é uma regra: "stop=N" termina o preenchimento após o enésimo registro e "N=min-max" fornece o intervalo de tamanho em que o registro N é preenchido (vírgulas dividem um registro em vários). O esquema do servidor é autoritativo, portanto, um cliente que se conecta com um esquema diferente recebe este durante o handshake. Deixe-o em branco, a menos que você tenha um motivo: o padrão integrado é o esquema que todo mundo usa, e um esquema exclusivo é em si uma impressão digital. · Uma regra por linha. Vazio não é "sem preenchimento": significa o esquema padrão integrado, que é o que a maioria das implantações deve permanecer. · Esquema de preenchimento · Senha · Cliente · E-mail · AnyTLS requer criptografia TLS. O ouvinte de texto simples A é apropriado apenas atrás de um terminador TLS confiável. A exposição direta à Internet remove a criptografia e a camuflagem. · Clash e mihomo não exportam esta combinação AnyTLS não suportada. Use TCP com TLS para esses clientes. As assinaturas brutas permanecem disponíveis para clientes compatíveis. · Esta entrada não está fazendo TLS

</details>

<a id="panel-template-23"></a>
<details>
<summary>form/protocol/awg.html</summary>

[web/html/form/protocol/awg.html](web/html/form/protocol/awg.html)

Servidor · Aceitar · Permitir que clientes conectados entrem em contato · Alcance também clientes de outros inbounds (ambos os inbounds devem habilitar isso) · Terminais alternativos (um host:porta de retransmissão/CDN) gravados na configuração do cliente gerado e no QR em vez do endereço deste servidor. Os clientes discam o primeiro que funciona. Deixe de usar o host do painel. · Atribuído automaticamente ao salvar · Bloco contíguo gerenciado automaticamente. Cresce automaticamente à medida que os clientes são adicionados. · Cliente para Cliente · entrada cruzada · Parâmetros de ofuscação de DPI. Eles devem corresponder ao cliente, que a configuração gerada e o QR incorporam automaticamente, para que você raramente precise tocá-los. Os cabeçalhos mágicos (H1-H4) são criados pelo servidor. · proxy externo · Faixa de IP · Chave pré-compartilhada · Rejeitar · Chave Pública do Servidor · Limite de usuario · Estratégia de limite de usuário · Quando uma conta já está no limite de dispositivos e outro dispositivo se conecta: rejeite o novo ou aceite-o e desconecte o dispositivo mais antigo dessa conta. · Porta · Proteção extra simétrica opcional. O servidor gera uma chave pré-compartilhada por conta; nenhuma chave manual é necessária. · Slots de dispositivos por conta. Cada slot recebe suas próprias chaves, configuração e IP de túnel. Use uma configuração separada em cada dispositivo; reutilizar uma configuração compartilha um único slot. · Número de pacotes indesejados enviados antes do handshake AmneziaWG. · Dados indesejados anexados ao pacote de handshake inicial. · Dados indesejados anexados à resposta do handshake. · Cabeçalho gerado pelo servidor para o pacote de cookies. · Cabeçalho gerado pelo servidor para o handshake inicial. · Cabeçalho gerado pelo servidor para a resposta do handshake. · Cabeçalho gerado pelo servidor para pacotes de transporte. · Tamanho máximo do pacote indesejado, em bytes. · Tamanho mínimo do pacote indesejado, em bytes. · A chave pública do servidor é gerada automaticamente quando a entrada é salva. · Observação

</details>

<a id="panel-template-24"></a>
<details>
<summary>form/protocol/dokodemo.html</summary>

[web/html/form/protocol/dokodemo.html](web/html/form/protocol/dokodemo.html)

Porta de Destino · Rede · Porta · Porta Mapeada · Endereço de Destino · Seguir redirecionamento

</details>

<a id="panel-template-25"></a>
<details>
<summary>form/protocol/gre.html</summary>

[web/html/form/protocol/gre.html](web/html/form/protocol/gre.html)

0 = padrão do kernel · Permitir que clientes conectados entrem em contato · Permitir não criptografado · Também aceita GRE encapsulado em UDP (FOU), para pares atrás de um NAT que não pode passar o protocolo 47. SOMENTE LINUX E OPENWRT: MikroTik, Cisco e Keenetic não implementam FOU, e é por isso que ele é separado do switch IPsec em vez de empacotado com ele. Os pares que não o utilizam não são afetados. Requer que o IP público do peer seja preenchido na conta: um peer deixado em branco (dinâmico) é sempre servido por GRE simples, porque o tráfego encapsulado em UDP não carrega nada do qual o servidor possa aprender uma mudança de endereço. · Alcance também clientes de outros inbounds (ambos os inbounds devem habilitar isso) · Atribuído automaticamente ao salvar · Bloco contíguo gerenciado automaticamente. Cresce automaticamente à medida que os clientes são adicionados. · Cliente para Cliente · entrada cruzada · Porta FOU · Faixa de IP · IPsec PSK · Continue aceitando túneis que chegam SEM IPsec. Desligue isso para exigir criptografia: os pacotes do protocolo 47 simples são descartados, portanto, qualquer roteador ainda configurado para GRE simples para de funcionar. Deixe-o ativado durante a migração dos clientes existentes. · Deixe em 0 para deixar o kernel escolher, o que quase sempre está certo: o valor correto difere por modo (1476 para GRE simples, menos em FOU ou IPsec) e o kernel já sabe qual deles se aplica. O GRE não negocia MTU, portanto, configure-o também no roteador se você substituí-lo. · TTL externo dos pacotes encapsulados. · roteadores de mesmo nível · encapsulamento UDP · Porta UDP que o listener FOU liga. Deve corresponder ao encap-dport no peer. · Limite de usuario · Enrole o túnel em IPsec (modo de transporte ESP) no daemon strongSwan compartilhado do painel. No roteador, este é um par IPsec mais uma política para o protocolo GRE com túnel=não. · Roteadores peer permitidos por conta. Cada um usa um endereço de túnel. Configure o IP público de cada peer na conta do cliente. Zero reserva 16 vagas; máximo 64. · Chave pré-compartilhada para autenticação do roteador. Uma chave é gerada automaticamente; substitua-a se precisar de uma chave diferente. · FOU (encapsulamento UDP) · Chave pré-compartilhada IPsec · IPsec

</details>

<a id="panel-template-26"></a>
<details>
<summary>form/protocol/http.html</summary>

[web/html/form/protocol/http.html](web/html/form/protocol/http.html)

Permitir transparente · Senha · Nome de Usuário

</details>

<a id="panel-template-27"></a>
<details>
<summary>form/protocol/hysteria.html</summary>

[web/html/form/protocol/hysteria.html](web/html/form/protocol/hysteria.html)

Número de Clientes · Autenticação · Cliente · E-mail · Versão

</details>

<a id="panel-template-28"></a>
<details>
<summary>form/protocol/ikev2.html</summary>

[web/html/form/protocol/ikev2.html](web/html/form/protocol/ikev2.html)

Servidor · Nada · Aceitar · Anuncie um endereço de servidor alternativo (um host de retransmissão/encaminhamento de porta) nas credenciais exportadas e nas informações da conta em vez do host do painel. Adicione uma entrada por endpoint. · Permitir que clientes conectados entrem em contato · Alcance também clientes de outros inbounds (ambos os inbounds devem habilitar isso) · Atribuído automaticamente ao salvar · Modo de autenticação · Bloco contíguo gerenciado automaticamente (10.6.x). Cresce automaticamente à medida que os clientes são adicionados. · Fonte do certificado · Cliente para Cliente · Conteúdo · entrada cruzada · EAP-MSCHAPv2 (nome de usuário/senha) · proxy externo · Gerar · Gerar certificado autoassinado · Como os clientes são autenticados. EAP-MSCHAPv2 usa o nome de usuário/senha de cada conta. PSK usa um segredo compartilhado para todos. EAP-TLS requer um certificado de cliente por dispositivo. · Faixa de IP · Certificado mútuo (EAP-TLS) · Caminho · PSK (segredo compartilhado) · Rejeitar · Certificado TLS · Limite de usuario · Estratégia de limite de usuário · Quando uma conta já está no limite de dispositivos e outro dispositivo se conecta: rejeite o novo ou aceite-o e desconecte o dispositivo mais antigo dessa conta. · Porta · Certificado · servidor de detecção automática IP · Caminho do certificado · Caminho-chave · Endereço do servidor (SAN) · Certificado de servidor · Chave do servidor · segredo compartilhado para todos os clientes · Máximo de dispositivos simultâneos por conta, cada um com seu próprio IP de túnel. Padrão 10, máximo 64. Zero reserva 16 endereços IP por conta e não significa ilimitado. · Use os caminhos de certificado TLS do painel · Todos os dispositivos usam a mesma chave pré-compartilhada. Esta entrada possui uma conta que possui roteamento, cota de tráfego e limites de dispositivos. Edite essa conta normalmente; os dispositivos não inserem nomes de usuário ou senhas separados. · PSK usa uma chave compartilhada para cada dispositivo · Expirado · Autoassinado · chave pré-compartilhada · Observação

</details>

<a id="panel-template-29"></a>
<details>
<summary>form/protocol/l2tp.html</summary>

[web/html/form/protocol/l2tp.html](web/html/form/protocol/l2tp.html)

Servidor · Aceitar · Anuncie um endereço de servidor alternativo (um host de retransmissão/encaminhamento de porta) nas credenciais exportadas e nas informações da conta em vez do host do painel. Adicione uma entrada por endpoint. · Permitir que clientes se conectem sem criptografia IPsec (L2TP bruto na porta 1701) · Permitir que clientes conectados entrem em contato · Permitir Raw (sem PSK) · Alcance também clientes de outros inbounds (ambos os inbounds devem habilitar isso) · Cliente para Cliente · entrada cruzada · proxy externo · Faixa de IP · IPsec PSK · Rejeitar · Limite de usuario · Estratégia de limite de usuário · Quando uma conta já está no limite de dispositivos e outro dispositivo se conecta: rejeite o novo ou aceite-o e desconecte o dispositivo mais antigo dessa conta. · Porta · Deixe em branco para atribuir um intervalo automaticamente. Um novo intervalo é adicionado quando o intervalo atual está cheio. · Máximo de dispositivos simultâneos por conta, cada um com seu próprio IP de túnel. Padrão 10, máximo 64. Zero reserva 16 endereços IP por conta e não significa ilimitado. · IPsec · chave pré-compartilhada · Observação

</details>

<a id="panel-template-30"></a>
<details>
<summary>form/protocol/mtproto.html</summary>

[web/html/form/protocol/mtproto.html](web/html/form/protocol/mtproto.html)

Servidor · Pontos finais alternativos (um host:porta de retransmissão/CDN) gravados nos links tg:// de cada conta em vez do endereço deste servidor. Uma conta com seu próprio conjunto de proxy externo usa isso em vez disso. Deixe de usar o host do painel. · proxy externo · Porta · Uma tag de anuncio so conta se o trafego passar pelos reles intermediarios do Telegram, e esse caminho e uma propriedade do processo do proxy. Enquanto ela estiver definida, todas as contas desta entrada saem diretamente deste servidor e suas regras de roteamento de saida nao se aplicam a nenhuma delas. O Telegram deriva a chave de sessao do proxy intermediario do IP e da porta de saida deste servidor, portanto enviar esse trafego pelo Xray mudaria a porta e quebraria o handshake. Limpe a tag de anuncio para rotear esta entrada pelo Xray. · A tag de anuncio desliga o roteamento do Xray nesta entrada · Modo classico · O transporte ofuscado original (sem prefixo no segredo). Muito compativel, mas o mais facil de identificar pelo DPI. Desligado significa que o proxy recusa o segredo simples. · Modo seguro (dd) · Modo de preenchimento aleatorio (prefixo dd no segredo). Esconde do DPI os padroes de tamanho dos pacotes. · Modo FakeTLS (ee) · FakeTLS (prefixo ee no segredo): o trafego parece uma sessao HTTPS comum para o dominio abaixo. E o modo mais resistente a censura. · Dominio FakeTLS · O dominio que os links FakeTLS imitam, codificado em cada segredo ee desta entrada. Escolha um site HTTPS real e acessivel, plausivel e que nao esteja bloqueado. Alterar isso invalida os links ee ja distribuidos. · Limite de usuario · Maximo de IPs de cliente simultaneos por conta, aplicado pelo proprio proxy (a conexao excedente e recusada). O padrao e 10; 0 nao significa sem limite, permite 16. Dispositivos que compartilham um IP atras de NAT contam como um. · Observação

</details>

<a id="panel-template-31"></a>
<details>
<summary>form/protocol/naive.html</summary>

[web/html/form/protocol/naive.html](web/html/form/protocol/naive.html)

Número de Clientes · 404 não encontrado · Um diretório neste servidor, servido como um site estático. Ele precisa de um index.html ou o caminho raiz retorna uma listagem de diretório, o que nenhum site real faz. Tudo no diretório pode ser lido publicamente, portanto, não aponte para nada que você não publicaria. · Diretório · Sequência Fixa · Máscara · Rede · Senha · Corpo de Resposta · Retornado literalmente para cada caminho, portanto, todo o site é uma página. Bom como um espaço reservado rápido, fraco como uma camuflagem: um host que responde a cada URL com bytes idênticos é fácil de detectar. · proxy reverso · arquivos estáticos · TCP,UDP (ambos) · O site a ser retransmitido. Escolha um que seja plausível para o nome de host deste servidor, carregue rapidamente e não seja bloqueado onde seus usuários estão: cada solicitação não autenticada, incluindo a de um censor, é obtida ao vivo dele. As solicitações são feitas a partir deste servidor, portanto, seu endereço é o que o site upstream vê. · Tipo · URL ascendente · Nome de Usuário · O que os visitantes não autenticados recebem. 404 retorna um não encontrado simples. Static Files serve um diretório do disco deste servidor. O proxy reverso busca um site real e o retransmite, que é a opção mais convincente e a que você deve escolher se você tiver um site para apontar. String fixa retorna um corpo fixo para cada caminho. · Qual versão do HTTP o ouvinte fala. TCP atende HTTP/2 em vez de TLS, que é o que o cliente ingênuo usa por padrão e que combina em todos os lugares. UDP atende HTTP/3 em vez de QUIC: mais rápido em um caminho com perdas, mas algumas redes limitam ou bloqueiam UDP/443 completamente. Servir ambos permite que o cliente escolha e volte por conta própria. · Cliente · E-mail · NaiveProxy usa autenticação básica HTTP. A codificação Base64 não é criptografia. O ouvinte de texto simples A pertence apenas a um terminador TLS confiável; expô-lo à Internet revela senhas de contas. · Sem TLS, todas as senhas de contas são enviadas de forma clara

</details>

<a id="panel-template-32"></a>
<details>
<summary>form/protocol/openconnect.html</summary>

[web/html/form/protocol/openconnect.html](web/html/form/protocol/openconnect.html)

Servidor · Nada · Aceitar · Anuncie um endereço de servidor alternativo (um host de retransmissão/encaminhamento de porta) nas credenciais exportadas e nas informações da conta em vez do host do painel. Adicione uma entrada por endpoint. · Permitir que clientes conectados entrem em contato · Alcance também clientes de outros inbounds (ambos os inbounds devem habilitar isso) · Atribuído automaticamente ao salvar · Bloco contíguo gerenciado automaticamente (10.4.x). Cresce automaticamente à medida que os clientes são adicionados. · Fonte do certificado · Cliente para Cliente · Conteúdo · entrada cruzada · proxy externo · Gerar certificado autoassinado · Faixa de IP · Caminho · Rejeitar · Certificado TLS · Limite de usuario · Estratégia de limite de usuário · Quando uma conta já está no limite de dispositivos e outro dispositivo se conecta: rejeite o novo ou aceite-o e desconecte o dispositivo mais antigo dessa conta. · Porta · Certificado · Caminho do certificado · Caminho-chave · Certificado de servidor · Chave do servidor · Máximo de dispositivos simultâneos por conta, cada um com seu próprio IP de túnel. Padrão 10, máximo 64. Zero reserva 16 endereços IP por conta e não significa ilimitado. · Use os caminhos de certificado TLS do painel · Expirado · Autoassinado · Observação

</details>

<a id="panel-template-33"></a>
<details>
<summary>form/protocol/openvpn.html</summary>

[web/html/form/protocol/openvpn.html](web/html/form/protocol/openvpn.html)

Servidor · Aceitar · AEAD, moderno · Todos os dispositivos · Permitir que clientes conectados entrem em contato · Alcance também clientes de outros inbounds (ambos os inbounds devem habilitar isso) · Atribuído automaticamente ao salvar · CBC, legado · Fonte do certificado · Certificados · Configuração do cliente · Cliente para Cliente · Conteúdo · Conteúdo: cole ou gere PEM armazenado no painel. Caminhos de arquivo: aponte OpenVPN para arquivos de certificado existentes já no servidor - nada é gerado ou gravado. · entrada cruzada · Personalizado · proxy externo · Caminhos de arquivo · Nome amigável · Gerar CA autoassinada · Faixa de IP · Nome mostrado para o perfil importado no OpenVPN Connect, escrito no .ovpn como `setenv FRIENDLY_NAME`. Deixe em branco para omiti-lo e o aplicativo retornará ao nome do arquivo. · Novos dispositivos · dispositivos antigos · Rejeitar · Configuração TCP (.ovpn) · Configuração UDP (.ovpn) · Limite de usuario · Estratégia de limite de usuário · Quando uma conta já está no limite de dispositivos e outro dispositivo se conecta: rejeite o novo ou aceite-o e desconecte o dispositivo mais antigo dessa conta. · Envolva o canal de controle TLS em uma chave pré-compartilhada, que oculta o handshake das análises. Opcional: desligue-o e nenhuma chave será necessária. Alterar isso em uma entrada ao vivo significa que cada cliente deve reimportar seu perfil. · Porta · Gerado automaticamente · Gerado automaticamente a partir de CA · Bloco de endereços gerenciado automaticamente. O UDP usa 10.2.x e o TCP usa o intervalo 10.3.x correspondente. O bloco cresce à medida que os clientes são adicionados. · Arquivo de certificado CA · Chave CA · Modo · Certificado de servidor · Arquivo de certificado de servidor · Chave do servidor · Arquivo de chave do servidor · Máximo de dispositivos simultâneos por conta, cada um com seu próprio IP de túnel. Padrão 10, máximo 64. Zero reserva 16 endereços IP por conta e não significa ilimitado. · TLS-Arquivo de chave criptografada · Certificado CA · chave tls-crypt · Observação

</details>

<a id="panel-template-34"></a>
<details>
<summary>form/protocol/pptp.html</summary>

[web/html/form/protocol/pptp.html](web/html/form/protocol/pptp.html)

Servidor · Aceitar · Anuncie um endereço de servidor alternativo (um host de retransmissão/encaminhamento de porta) nas credenciais exportadas e nas informações da conta em vez do host do painel. Adicione uma entrada por endpoint. · Permitir que clientes conectados entrem em contato · Alcance também clientes de outros inbounds (ambos os inbounds devem habilitar isso) · Cliente para Cliente · entrada cruzada · proxy externo · Faixa de IP · Rejeitar · Limite de usuario · Estratégia de limite de usuário · Quando uma conta já está no limite de dispositivos e outro dispositivo se conecta: rejeite o novo ou aceite-o e desconecte o dispositivo mais antigo dessa conta. · Porta · Deixe em branco para atribuir um intervalo automaticamente. Um novo intervalo é adicionado quando o intervalo atual está cheio. · Máximo de dispositivos simultâneos por conta, cada um com seu próprio IP de túnel. Padrão 10, máximo 64. Zero reserva 16 endereços IP por conta e não significa ilimitado. · Observação

</details>

<a id="panel-template-35"></a>
<details>
<summary>form/protocol/shadowsocks.html</summary>

[web/html/form/protocol/shadowsocks.html](web/html/form/protocol/shadowsocks.html)

Criptografia · Número de Clientes · Senha · Cliente · E-mail · Rede · Redefinir

</details>

<a id="panel-template-36"></a>
<details>
<summary>form/protocol/socks.html</summary>

[web/html/form/protocol/socks.html](web/html/form/protocol/socks.html)

Ativado · Senha · Nome de Usuário

</details>

<a id="panel-template-37"></a>
<details>
<summary>form/protocol/ssh.html</summary>

[web/html/form/protocol/ssh.html](web/html/form/protocol/ssh.html)

Servidor · Aceitar · Terminais alternativos (um host:porta de retransmissão/CDN) gravados na configuração do cliente gerada em vez do endereço deste servidor. Deixe de usar o host do painel. · proxy externo · Limite de IP · Estratégia de limite de IP · Rejeitar · Quando uma conta já está no seu limite de IP e um novo IP do cliente se conecta: rejeite o novo ou aceite-o e desconecte o IP mais antigo dessa conta (todas as suas sessões). · Porta · Máximo de IPs de origem simultâneos por conta: padrão 10, máximo 64, zero ilimitado. Dispositivos atrás de um NAT contam como um IP. No limite, rejeite o novo IP ou despeje o IP mais antigo. · Observação

</details>

<a id="panel-template-38"></a>
<details>
<summary>form/protocol/sstp.html</summary>

[web/html/form/protocol/sstp.html](web/html/form/protocol/sstp.html)

Servidor · Nada · Aceitar · Anuncie um endereço de servidor alternativo (um host de retransmissão/encaminhamento de porta) nas credenciais exportadas e nas informações da conta em vez do host do painel. Adicione uma entrada por endpoint. · Permitir que clientes conectados entrem em contato · Alcance também clientes de outros inbounds (ambos os inbounds devem habilitar isso) · Atribuído automaticamente ao salvar · Bloco contíguo gerenciado automaticamente (10.5.x). Cresce automaticamente à medida que os clientes são adicionados. · Fonte do certificado · Cliente para Cliente · Conteúdo · entrada cruzada · proxy externo · Gerar certificado autoassinado · Faixa de IP · Caminho · Rejeitar · Certificado TLS · Limite de usuario · Estratégia de limite de usuário · Quando uma conta já está no limite de dispositivos e outro dispositivo se conecta: rejeite o novo ou aceite-o e desconecte o dispositivo mais antigo dessa conta. · Porta · Certificado · Caminho do certificado · Caminho-chave · Certificado de servidor · Chave do servidor · Máximo de dispositivos simultâneos por conta, cada um com seu próprio IP de túnel. Padrão 10, máximo 64. Zero reserva 16 endereços IP por conta e não significa ilimitado. · Use os caminhos de certificado TLS do painel · Expirado · Autoassinado · Observação

</details>

<a id="panel-template-39"></a>
<details>
<summary>form/protocol/trojan.html</summary>

[web/html/form/protocol/trojan.html](web/html/form/protocol/trojan.html)

Número de Clientes · Senha · Cliente · E-mail · Alternativos · Caminho

</details>

<a id="panel-template-40"></a>
<details>
<summary>form/protocol/tuic.html</summary>

[web/html/form/protocol/tuic.html](web/html/form/protocol/tuic.html)

Número de Clientes · UUID · Aperto de mão 0-RTT · Tempo limite de autenticação · Controle de congestionamento · pulsação · Por quanto tempo uma conexão recém-aberta pode permanecer não autenticada antes que o servidor a descarte. Curto é bom: é o que impede um peer não autenticado de manter o estado QUIC aberto. Aumente-o apenas se os clientes em um caminho muito lento estiverem sendo desconectados antes de concluírem a autenticação. · Intervalo entre pacotes de manutenção de atividade em uma conexão inativa. São eles que mantêm um mapeamento de NAT ou firewall ativo para que um túnel ocioso não fique inoperante silenciosamente. Lower é mais robusto atrás de NAT agressivo e custa um pouco mais de bateria e tráfego. · Senha · Controlador de congestionamento QUIC para este listener. O BBR geralmente vence em um caminho com perdas ou de longo curso porque ele controla a largura de banda medida em vez de recuar em cada pacote perdido, que é o que faz com que valha a pena usar TUIC em primeiro lugar. Cúbico é o padrão seguro e bem compreendido e corresponde ao que os fluxos TCP da rede fazem. O novo Reno é mais antigo e mais suave, útil principalmente quando o BBR exclui outro tráfego em um link pequeno. · segundos · Tempo limite de UDP · Cliente · E-mail · Tempo limite de inatividade do lado do servidor para uma associação UDP. Reserve tempo suficiente para jogos ociosos ou sessões de voz. · Permitir que um cliente que retorna envie sua primeira solicitação com o pacote de abertura. Isso economiza uma viagem de ida e volta, mas a primeira solicitação pode ser reproduzida. Habilite somente se o cliente suportar. · Os clientes devem definir ALPN como h3 · TUIC requer h3 em ALPN. Os links gerados já o incluem. Ao inserir um perfil manualmente, defina esse valor para evitar uma falha de handshake TLS.

</details>

<a id="panel-template-41"></a>
<details>
<summary>form/protocol/tun.html</summary>

[web/html/form/protocol/tun.html](web/html/form/protocol/tun.html)

Nome da Interface · MTU IPv4 · Automático · Saídas automáticas · Tabela de roteamento automático · Servidores DNS · Portal · Unidade Máxima de Transmissão. O tamanho máximo dos pacotes de dados. O padrão é 1500 · O nome da interface TUN. O padrão é 'xray0' · Nível do Usuário · Todas as conexões feitas através deste inbound usarão este nível de usuário. O padrão é 0

</details>

<a id="panel-template-42"></a>
<details>
<summary>form/protocol/vless.html</summary>

[web/html/form/protocol/vless.html](web/html/form/protocol/vless.html)

Criptografia · Nada · Número de Clientes · Limpar · Fluxo · Obtenha novas chaves · ML-KEM-768 (Pós-Quantum) · Aleatório · Redefinir · VLESS sobre TLS ou REALITY em um transporte TCP deseja xtls-rprx-vision. Deixe ligado Nenhum para qualquer outro transporte. · X25519 (não pós-quântico) · Cliente · Configurações do Cliente · Configurações de protocolo que se aplicam a todas as contas atendidas neste inbound. · E-mail · Alternativos · Semente Vision · Autenticação · Caminho

</details>

<a id="panel-template-43"></a>
<details>
<summary>form/protocol/vmess.html</summary>

[web/html/form/protocol/vmess.html](web/html/form/protocol/vmess.html)

Número de Clientes · Cliente · E-mail · Segurança

</details>

<a id="panel-template-44"></a>
<details>
<summary>form/protocol/wgc.html</summary>

[web/html/form/protocol/wgc.html](web/html/form/protocol/wgc.html)

Servidor · Aceitar · Permitir que clientes conectados entrem em contato · Alcance também clientes de outros inbounds (ambos os inbounds devem habilitar isso) · Terminais alternativos (um host:porta de retransmissão/CDN) gravados na configuração do cliente gerado e no QR em vez do endereço deste servidor. Os clientes discam o primeiro que funciona. Deixe de usar o host do painel. · Atribuído automaticamente ao salvar · Bloco contíguo gerenciado automaticamente (10.7.x). Cresce automaticamente à medida que os clientes são adicionados. · Cliente para Cliente · entrada cruzada · proxy externo · Faixa de IP · Chave pré-compartilhada · Rejeitar · Chave Pública do Servidor · Limite de usuario · Estratégia de limite de usuário · Quando uma conta já está no limite de dispositivos e outro dispositivo se conecta: rejeite o novo ou aceite-o e desconecte o dispositivo mais antigo dessa conta. · Porta · Proteção extra simétrica opcional. O servidor gera uma chave pré-compartilhada por conta; nenhuma chave manual é necessária. · Slots de dispositivos por conta. Cada slot recebe suas próprias chaves, configuração e IP de túnel. Use uma configuração separada em cada dispositivo; reutilizar uma configuração compartilha um único slot. · A chave pública do servidor é gerada automaticamente quando a entrada é salva. · Observação

</details>

<a id="panel-template-45"></a>
<details>
<summary>form/protocol/wireguard.html</summary>

[web/html/form/protocol/wireguard.html](web/html/form/protocol/wireguard.html)

Mantenha-se vivo · Sem ajuste de kernel · Pares · IPs Permitidos · Rede de clientes · O bloco de onde saem os endereços de túnel dos clientes. O primeiro endereço pertence a esta entrada, então um /24 atende 253 dispositivos. · Dispositivos por cliente · Quantos pares de chaves cada conta recebe. Dois dispositivos WireGuard não podem compartilhar um par. · O Xray não informa tráfego por peer do WireGuard, então um cliente desta entrada não acumula uso: a cota nunca se esgota e ele nunca aparece online. Expiração, o botão de ativação e a exclusão funcionam. · Chave Pré-Compartilhada · Chave Pública · Chave Secreta · Redefinir

</details>

<a id="panel-template-46"></a>
<details>
<summary>form/protocol_legacy/awg.html</summary>

[web/html/form/protocol_legacy/awg.html](web/html/form/protocol_legacy/awg.html)

Servidor · Aceitar · Permitir que clientes conectados entrem em contato · Alcance também clientes de outros inbounds (ambos os inbounds devem habilitar isso) · Terminais alternativos (um host:porta de retransmissão/CDN) gravados na configuração do cliente gerado e no QR em vez do endereço deste servidor. Os clientes discam o primeiro que funciona. Deixe de usar o host do painel. · Atribuído automaticamente ao salvar · Bloco contíguo gerenciado automaticamente. Cresce automaticamente à medida que os clientes são adicionados. · Cliente para Cliente · entrada cruzada · Parâmetros de ofuscação de DPI. Eles devem corresponder ao cliente, que a configuração gerada e o QR incorporam automaticamente, para que você raramente precise tocá-los. Os cabeçalhos mágicos (H1-H4) são criados pelo servidor. · proxy externo · Faixa de IP · Chave pré-compartilhada · Rejeitar · Chave Pública do Servidor · Limite de usuario · Estratégia de limite de usuário · Quando uma conta já está no limite de dispositivos e outro dispositivo se conecta: rejeite o novo ou aceite-o e desconecte o dispositivo mais antigo dessa conta. · Porta · Proteção extra simétrica opcional. O servidor gera uma chave pré-compartilhada por conta; nenhuma chave manual é necessária. · Slots de dispositivos por conta. Cada slot recebe suas próprias chaves, configuração e IP de túnel. Use uma configuração separada em cada dispositivo; reutilizar uma configuração compartilha um único slot. · Número de pacotes indesejados enviados antes do handshake AmneziaWG. · Dados indesejados anexados ao pacote de handshake inicial. · Dados indesejados anexados à resposta do handshake. · Cabeçalho gerado pelo servidor para o pacote de cookies. · Cabeçalho gerado pelo servidor para o handshake inicial. · Cabeçalho gerado pelo servidor para a resposta do handshake. · Cabeçalho gerado pelo servidor para pacotes de transporte. · Tamanho máximo do pacote indesejado, em bytes. · Tamanho mínimo do pacote indesejado, em bytes. · A chave pública do servidor é gerada automaticamente quando a entrada é salva. · Observação

</details>

<a id="panel-template-47"></a>
<details>
<summary>form/protocol_legacy/gre.html</summary>

[web/html/form/protocol_legacy/gre.html](web/html/form/protocol_legacy/gre.html)

0 = padrão do kernel · Permitir que clientes conectados entrem em contato · Permitir não criptografado · Também aceita GRE encapsulado em UDP (FOU), para pares atrás de um NAT que não pode passar o protocolo 47. SOMENTE LINUX E OPENWRT: MikroTik, Cisco e Keenetic não implementam FOU, e é por isso que ele é separado do switch IPsec em vez de empacotado com ele. Os pares que não o utilizam não são afetados. Requer que o IP público do peer seja preenchido na conta: um peer deixado em branco (dinâmico) é sempre servido por GRE simples, porque o tráfego encapsulado em UDP não carrega nada do qual o servidor possa aprender uma mudança de endereço. · Alcance também clientes de outros inbounds (ambos os inbounds devem habilitar isso) · Atribuído automaticamente ao salvar · Bloco contíguo gerenciado automaticamente. Cresce automaticamente à medida que os clientes são adicionados. · Cliente para Cliente · entrada cruzada · Porta FOU · Faixa de IP · IPsec PSK · Continue aceitando túneis que chegam SEM IPsec. Desligue isso para exigir criptografia: os pacotes do protocolo 47 simples são descartados, portanto, qualquer roteador ainda configurado para GRE simples para de funcionar. Deixe-o ativado durante a migração dos clientes existentes. · Deixe em 0 para deixar o kernel escolher, o que quase sempre está certo: o valor correto difere por modo (1476 para GRE simples, menos em FOU ou IPsec) e o kernel já sabe qual deles se aplica. O GRE não negocia MTU, portanto, configure-o também no roteador se você substituí-lo. · TTL externo dos pacotes encapsulados. · roteadores de mesmo nível · encapsulamento UDP · Porta UDP que o listener FOU liga. Deve corresponder ao encap-dport no peer. · Limite de usuario · Enrole o túnel em IPsec (modo de transporte ESP) no daemon strongSwan compartilhado do painel. No roteador, este é um par IPsec mais uma política para o protocolo GRE com túnel=não. · Roteadores peer permitidos por conta. Cada um usa um endereço de túnel. Configure o IP público de cada peer na conta do cliente. Zero reserva 16 vagas; máximo 64. · Chave pré-compartilhada para autenticação do roteador. Uma chave é gerada automaticamente; substitua-a se precisar de uma chave diferente. · FOU (encapsulamento UDP) · Chave pré-compartilhada IPsec · IPsec

</details>

<a id="panel-template-48"></a>
<details>
<summary>form/protocol_legacy/ikev2.html</summary>

[web/html/form/protocol_legacy/ikev2.html](web/html/form/protocol_legacy/ikev2.html)

Servidor · Nada · Aceitar · Anuncie um endereço de servidor alternativo (um host de retransmissão/encaminhamento de porta) nas credenciais exportadas e nas informações da conta em vez do host do painel. Adicione uma entrada por endpoint. · Permitir que clientes conectados entrem em contato · Alcance também clientes de outros inbounds (ambos os inbounds devem habilitar isso) · Atribuído automaticamente ao salvar · Modo de autenticação · Bloco contíguo gerenciado automaticamente (10.6.x). Cresce automaticamente à medida que os clientes são adicionados. · Fonte do certificado · Cliente para Cliente · Conteúdo · entrada cruzada · EAP-MSCHAPv2 (nome de usuário/senha) · proxy externo · Gerar · Gerar certificado autoassinado · Como os clientes são autenticados. EAP-MSCHAPv2 usa o nome de usuário/senha de cada conta. PSK usa um segredo compartilhado para todos. EAP-TLS requer um certificado de cliente por dispositivo. · Faixa de IP · Certificado mútuo (EAP-TLS) · Caminho · PSK (segredo compartilhado) · Rejeitar · Certificado TLS · Limite de usuario · Estratégia de limite de usuário · Quando uma conta já está no limite de dispositivos e outro dispositivo se conecta: rejeite o novo ou aceite-o e desconecte o dispositivo mais antigo dessa conta. · Porta · Certificado · servidor de detecção automática IP · Caminho do certificado · Caminho-chave · Endereço do servidor (SAN) · Certificado de servidor · Chave do servidor · segredo compartilhado para todos os clientes · Máximo de dispositivos simultâneos por conta, cada um com seu próprio IP de túnel. Padrão 10, máximo 64. Zero reserva 16 endereços IP por conta e não significa ilimitado. · Use os caminhos de certificado TLS do painel · Todos os dispositivos usam a mesma chave pré-compartilhada. Esta entrada possui uma conta que possui roteamento, cota de tráfego e limites de dispositivos. Edite essa conta normalmente; os dispositivos não inserem nomes de usuário ou senhas separados. · PSK usa uma chave compartilhada para cada dispositivo · Expirado · Autoassinado · chave pré-compartilhada · Observação

</details>

<a id="panel-template-49"></a>
<details>
<summary>form/protocol_legacy/l2tp.html</summary>

[web/html/form/protocol_legacy/l2tp.html](web/html/form/protocol_legacy/l2tp.html)

Servidor · Aceitar · Anuncie um endereço de servidor alternativo (um host de retransmissão/encaminhamento de porta) nas credenciais exportadas e nas informações da conta em vez do host do painel. Adicione uma entrada por endpoint. · Permitir que clientes se conectem sem criptografia IPsec (L2TP bruto na porta 1701) · Permitir que clientes conectados entrem em contato · Permitir Raw (sem PSK) · Alcance também clientes de outros inbounds (ambos os inbounds devem habilitar isso) · Cliente para Cliente · entrada cruzada · proxy externo · Faixa de IP · IPsec PSK · Rejeitar · Limite de usuario · Estratégia de limite de usuário · Quando uma conta já está no limite de dispositivos e outro dispositivo se conecta: rejeite o novo ou aceite-o e desconecte o dispositivo mais antigo dessa conta. · Porta · Deixe em branco para atribuir um intervalo automaticamente. Um novo intervalo é adicionado quando o intervalo atual está cheio. · Máximo de dispositivos simultâneos por conta, cada um com seu próprio IP de túnel. Padrão 10, máximo 64. Zero reserva 16 endereços IP por conta e não significa ilimitado. · IPsec · chave pré-compartilhada · Observação

</details>

<a id="panel-template-50"></a>
<details>
<summary>form/protocol_legacy/mtproto.html</summary>

[web/html/form/protocol_legacy/mtproto.html](web/html/form/protocol_legacy/mtproto.html)

Servidor · Pontos finais alternativos (um host:porta de retransmissão/CDN) gravados nos links tg:// de cada conta em vez do endereço deste servidor. Uma conta com seu próprio conjunto de proxy externo usa isso em vez disso. Deixe de usar o host do painel. · proxy externo · Porta · Uma tag de anuncio so conta se o trafego passar pelos reles intermediarios do Telegram, e esse caminho e uma propriedade do processo do proxy. Enquanto ela estiver definida, todas as contas desta entrada saem diretamente deste servidor e suas regras de roteamento de saida nao se aplicam a nenhuma delas. O Telegram deriva a chave de sessao do proxy intermediario do IP e da porta de saida deste servidor, portanto enviar esse trafego pelo Xray mudaria a porta e quebraria o handshake. Limpe a tag de anuncio para rotear esta entrada pelo Xray. · A tag de anuncio desliga o roteamento do Xray nesta entrada · Modo classico · O transporte ofuscado original (sem prefixo no segredo). Muito compativel, mas o mais facil de identificar pelo DPI. Desligado significa que o proxy recusa o segredo simples. · Modo seguro (dd) · Modo de preenchimento aleatorio (prefixo dd no segredo). Esconde do DPI os padroes de tamanho dos pacotes. · Modo FakeTLS (ee) · FakeTLS (prefixo ee no segredo): o trafego parece uma sessao HTTPS comum para o dominio abaixo. E o modo mais resistente a censura. · Dominio FakeTLS · O dominio que os links FakeTLS imitam, codificado em cada segredo ee desta entrada. Escolha um site HTTPS real e acessivel, plausivel e que nao esteja bloqueado. Alterar isso invalida os links ee ja distribuidos. · Limite de usuario · Maximo de IPs de cliente simultaneos por conta, aplicado pelo proprio proxy (a conexao excedente e recusada). O padrao e 10; 0 nao significa sem limite, permite 16. Dispositivos que compartilham um IP atras de NAT contam como um. · Observação

</details>

<a id="panel-template-51"></a>
<details>
<summary>form/protocol_legacy/openconnect.html</summary>

[web/html/form/protocol_legacy/openconnect.html](web/html/form/protocol_legacy/openconnect.html)

Servidor · Nada · Aceitar · Anuncie um endereço de servidor alternativo (um host de retransmissão/encaminhamento de porta) nas credenciais exportadas e nas informações da conta em vez do host do painel. Adicione uma entrada por endpoint. · Permitir que clientes conectados entrem em contato · Alcance também clientes de outros inbounds (ambos os inbounds devem habilitar isso) · Atribuído automaticamente ao salvar · Bloco contíguo gerenciado automaticamente (10.4.x). Cresce automaticamente à medida que os clientes são adicionados. · Fonte do certificado · Cliente para Cliente · Conteúdo · entrada cruzada · proxy externo · Gerar certificado autoassinado · Faixa de IP · Caminho · Rejeitar · Certificado TLS · Limite de usuario · Estratégia de limite de usuário · Quando uma conta já está no limite de dispositivos e outro dispositivo se conecta: rejeite o novo ou aceite-o e desconecte o dispositivo mais antigo dessa conta. · Porta · Certificado · Caminho do certificado · Caminho-chave · Certificado de servidor · Chave do servidor · Máximo de dispositivos simultâneos por conta, cada um com seu próprio IP de túnel. Padrão 10, máximo 64. Zero reserva 16 endereços IP por conta e não significa ilimitado. · Use os caminhos de certificado TLS do painel · Expirado · Autoassinado · Observação

</details>

<a id="panel-template-52"></a>
<details>
<summary>form/protocol_legacy/openvpn.html</summary>

[web/html/form/protocol_legacy/openvpn.html](web/html/form/protocol_legacy/openvpn.html)

Servidor · Aceitar · Todos os dispositivos · Permitir que clientes conectados entrem em contato · Alcance também clientes de outros inbounds (ambos os inbounds devem habilitar isso) · Atribuído automaticamente ao salvar · Fonte do certificado · Certificados · Configuração do cliente · Cliente para Cliente · Conteúdo · Conteúdo: cole ou gere PEM armazenado no painel. Caminhos de arquivo: aponte OpenVPN para arquivos de certificado existentes já no servidor - nada é gerado ou gravado. · entrada cruzada · Personalizado · proxy externo · Caminhos de arquivo · Nome amigável · Gerar CA autoassinada · Faixa de IP · Nome mostrado para o perfil importado no OpenVPN Connect, escrito no .ovpn como `setenv FRIENDLY_NAME`. Deixe em branco para omiti-lo e o aplicativo retornará ao nome do arquivo. · Novos dispositivos · dispositivos antigos · Rejeitar · Configuração TCP (.ovpn) · Configuração UDP (.ovpn) · Limite de usuario · Estratégia de limite de usuário · Quando uma conta já está no limite de dispositivos e outro dispositivo se conecta: rejeite o novo ou aceite-o e desconecte o dispositivo mais antigo dessa conta. · Envolva o canal de controle TLS em uma chave pré-compartilhada, que oculta o handshake das análises. Opcional: desligue-o e nenhuma chave será necessária. Alterar isso em uma entrada ao vivo significa que cada cliente deve reimportar seu perfil. · Porta · AEAD – moderno · Gerado automaticamente · Gerado automaticamente a partir de CA · Bloco de endereços gerenciado automaticamente. O UDP usa 10.2.x e o TCP usa o intervalo 10.3.x correspondente. O bloco cresce à medida que os clientes são adicionados. · Arquivo de certificado CA · Chave CA · CBC — legado · Modo · Certificado de servidor · Arquivo de certificado de servidor · Chave do servidor · Arquivo de chave do servidor · Máximo de dispositivos simultâneos por conta, cada um com seu próprio IP de túnel. Padrão 10, máximo 64. Zero reserva 16 endereços IP por conta e não significa ilimitado. · TLS-Arquivo de chave criptografada · Certificado CA · chave tls-crypt · Observação

</details>

<a id="panel-template-53"></a>
<details>
<summary>form/protocol_legacy/pptp.html</summary>

[web/html/form/protocol_legacy/pptp.html](web/html/form/protocol_legacy/pptp.html)

Servidor · Aceitar · Anuncie um endereço de servidor alternativo (um host de retransmissão/encaminhamento de porta) nas credenciais exportadas e nas informações da conta em vez do host do painel. Adicione uma entrada por endpoint. · Permitir que clientes conectados entrem em contato · Alcance também clientes de outros inbounds (ambos os inbounds devem habilitar isso) · Cliente para Cliente · entrada cruzada · proxy externo · Faixa de IP · Rejeitar · Limite de usuario · Estratégia de limite de usuário · Quando uma conta já está no limite de dispositivos e outro dispositivo se conecta: rejeite o novo ou aceite-o e desconecte o dispositivo mais antigo dessa conta. · Porta · Deixe em branco para atribuir um intervalo automaticamente. Um novo intervalo é adicionado quando o intervalo atual está cheio. · Máximo de dispositivos simultâneos por conta, cada um com seu próprio IP de túnel. Padrão 10, máximo 64. Zero reserva 16 endereços IP por conta e não significa ilimitado. · Observação

</details>

<a id="panel-template-54"></a>
<details>
<summary>form/protocol_legacy/ssh.html</summary>

[web/html/form/protocol_legacy/ssh.html](web/html/form/protocol_legacy/ssh.html)

Servidor · Aceitar · Terminais alternativos (um host:porta de retransmissão/CDN) gravados na configuração do cliente gerada em vez do endereço deste servidor. Deixe de usar o host do painel. · proxy externo · Limite de IP · Estratégia de limite de IP · Rejeitar · Quando uma conta já está no seu limite de IP e um novo IP do cliente se conecta: rejeite o novo ou aceite-o e desconecte o IP mais antigo dessa conta (todas as suas sessões). · Porta · Máximo de IPs de origem simultâneos por conta: padrão 10, máximo 64, zero ilimitado. Dispositivos atrás de um NAT contam como um IP. No limite, rejeite o novo IP ou despeje o IP mais antigo. · Observação

</details>

<a id="panel-template-55"></a>
<details>
<summary>form/protocol_legacy/sstp.html</summary>

[web/html/form/protocol_legacy/sstp.html](web/html/form/protocol_legacy/sstp.html)

Servidor · Nada · Aceitar · Anuncie um endereço de servidor alternativo (um host de retransmissão/encaminhamento de porta) nas credenciais exportadas e nas informações da conta em vez do host do painel. Adicione uma entrada por endpoint. · Permitir que clientes conectados entrem em contato · Alcance também clientes de outros inbounds (ambos os inbounds devem habilitar isso) · Atribuído automaticamente ao salvar · Bloco contíguo gerenciado automaticamente (10.5.x). Cresce automaticamente à medida que os clientes são adicionados. · Fonte do certificado · Cliente para Cliente · Conteúdo · entrada cruzada · proxy externo · Gerar certificado autoassinado · Faixa de IP · Caminho · Rejeitar · Certificado TLS · Limite de usuario · Estratégia de limite de usuário · Quando uma conta já está no limite de dispositivos e outro dispositivo se conecta: rejeite o novo ou aceite-o e desconecte o dispositivo mais antigo dessa conta. · Porta · Certificado · Caminho do certificado · Caminho-chave · Certificado de servidor · Chave do servidor · Máximo de dispositivos simultâneos por conta, cada um com seu próprio IP de túnel. Padrão 10, máximo 64. Zero reserva 16 endereços IP por conta e não significa ilimitado. · Use os caminhos de certificado TLS do painel · Expirado · Autoassinado · Observação

</details>

<a id="panel-template-56"></a>
<details>
<summary>form/protocol_legacy/vless.html</summary>

[web/html/form/protocol_legacy/vless.html](web/html/form/protocol_legacy/vless.html)

Criptografia · Nada · Número de Clientes · Limpar · Fluxo · Obtenha novas chaves · ML-KEM-768 (Pós-Quantum) · Aleatório · Redefinir · VLESS sobre TLS ou REALITY em um transporte TCP deseja xtls-rprx-vision. Deixe ligado Nenhum para qualquer outro transporte. · X25519 (não pós-quântico) · Cliente · Configurações do Cliente · Configurações de protocolo que se aplicam a todas as contas atendidas neste inbound. · E-mail · Alternativos · Semente Vision · Autenticação · Caminho

</details>

<a id="panel-template-57"></a>
<details>
<summary>form/protocol_legacy/wgc.html</summary>

[web/html/form/protocol_legacy/wgc.html](web/html/form/protocol_legacy/wgc.html)

Servidor · Aceitar · Permitir que clientes conectados entrem em contato · Alcance também clientes de outros inbounds (ambos os inbounds devem habilitar isso) · Terminais alternativos (um host:porta de retransmissão/CDN) gravados na configuração do cliente gerado e no QR em vez do endereço deste servidor. Os clientes discam o primeiro que funciona. Deixe de usar o host do painel. · Atribuído automaticamente ao salvar · Bloco contíguo gerenciado automaticamente (10.7.x). Cresce automaticamente à medida que os clientes são adicionados. · Cliente para Cliente · entrada cruzada · proxy externo · Faixa de IP · Chave pré-compartilhada · Rejeitar · Chave Pública do Servidor · Limite de usuario · Estratégia de limite de usuário · Quando uma conta já está no limite de dispositivos e outro dispositivo se conecta: rejeite o novo ou aceite-o e desconecte o dispositivo mais antigo dessa conta. · Porta · Proteção extra simétrica opcional. O servidor gera uma chave pré-compartilhada por conta; nenhuma chave manual é necessária. · Slots de dispositivos por conta. Cada slot recebe suas próprias chaves, configuração e IP de túnel. Use uma configuração separada em cada dispositivo; reutilizar uma configuração compartilha um único slot. · A chave pública do servidor é gerada automaticamente quando a entrada é salva. · Observação

</details>

<a id="panel-template-58"></a>
<details>
<summary>form/reality_settings.html</summary>

[web/html/form/reality_settings.html](web/html/form/reality_settings.html)

Limpar · Chave Privada · Chave Pública · Obtenha novo certificado · Obtenha uma nova semente · Versão máxima do cliente · Diferença máxima de tempo (ms) · Versão mínima do cliente · mldsa65 Verificar · IDs curtos · Mostrar · Alvo · Redefinir

</details>

<a id="panel-template-59"></a>
<details>
<summary>form/sniffing.html</summary>

[web/html/form/sniffing.html](web/html/form/sniffing.html)

Ativado · Recomenda-se manter o padrão · Domínios excluídos · IPs excluídos · Somente metadados · Somente rota

</details>

<a id="panel-template-60"></a>
<details>
<summary>form/stream/external_proxy.html</summary>

[web/html/form/stream/external_proxy.html](web/html/form/stream/external_proxy.html)

Servidor · Nada · proxy externo · Porta · Igual · Forçar TLS · Observação

</details>

<a id="panel-template-61"></a>
<details>
<summary>form/stream/stream_finalmask.html</summary>

[web/html/form/stream/stream_finalmask.html](web/html/form/stream/stream_finalmask.html)

Clientes · Aleatório · Cliente · Matriz · dados binários · Velocidade de download Brutal · Velocidade de upload Brutal · Congestionamento · Tabela Personalizada · Tabelas Personalizadas · Depurar · Atraso · Atraso (ms) · Desativar caminho MTU Dis · Forçar Brutal · Fragmento · Cabeçalho personalizado · Cabeçalho DNS · Cabeçalho DTLS 1.2 · Cabeçalho SRTP · Cabeçalho uTP · Cabeçalho do vídeo WeChat · Cabeçalho WireGuard · Intervalo(s) de salto · Portos de salto · Janela de inicialização · Janela de fluxo inicial · Período(s) de atividade · Comprimento · Janela de conexão máxima · Tempo limite máximo de inatividade (s) · Máximo de fluxos de entrada · Divisão máxima · Janela de fluxo máximo · mKCP Original · Ruído · Senha de ofuscação · Pacote · Pacotes · Preenchimento máximo · Preenchimento mínimo · Parâmetros QUIC · Faixa Rand · Servidores · Corda · Máscaras TCP · UDP Salto · Máscaras UDP · 0 = padrão · Domínios · Domínio · Servidor · Tipo · Senha · Redefinir

</details>

<a id="panel-template-62"></a>
<details>
<summary>form/stream/stream_grpc.html</summary>

[web/html/form/stream/stream_grpc.html](web/html/form/stream/stream_grpc.html)

Autoridade · Modo múltiplo · Nome do serviço

</details>

<a id="panel-template-63"></a>
<details>
<summary>form/stream/stream_httpupgrade.html</summary>

[web/html/form/stream/stream_httpupgrade.html](web/html/form/stream/stream_httpupgrade.html)

Servidor · Nome · Valor · Cabeçalho da Requisição · Caminho

</details>

<a id="panel-template-64"></a>
<details>
<summary>form/stream/stream_hysteria.html</summary>

[web/html/form/stream/stream_hysteria.html](web/html/form/stream/stream_hysteria.html)

Diretório · Sequência Fixa · Senha opcional do Salamander. Deixe em branco para desativar a ofuscação. · Permitir TLS inseguro · Máscara · Corpo de Resposta · proxy reverso · Reescrever host · arquivos estáticos · Código de status HTTP · Tipo · Tempo de inatividade UDP (segundos) · URL ascendente · Nome · Valor · Cabeçalho da Requisição · Senha

</details>

<a id="panel-template-65"></a>
<details>
<summary>form/stream/stream_kcp.html</summary>

[web/html/form/stream/stream_kcp.html](web/html/form/stream/stream_kcp.html)

Multiplicador CWND · Link descendente (MB/s) · Janela máxima de envio · Link ascendente (MB/s)

</details>

<a id="panel-template-66"></a>
<details>
<summary>form/stream/stream_settings.html</summary>

[web/html/form/stream/stream_settings.html](web/html/form/stream/stream_settings.html)

Este transporte não é suportado pelo protocolo selecionado. Escolha um transporte compatível para alterar a configuração em execução. · Transmissão

</details>

<a id="panel-template-67"></a>
<details>
<summary>form/stream/stream_sockopt.html</summary>

[web/html/form/stream/stream_sockopt.html](web/html/form/stream/stream_sockopt.html)

Nome da Interface · TCP keepalive inativo (segundos) · intervalo de manutenção de atividade TCP (segundos) · TCP tempo limite de dados não reconhecido (milissegundos) · Proxy de discador · Desligado · Penetrar · Redirecionar · Marca de rota · TCP Congestionamento · TCP Segmento Máx. · Somente V6 · Estratégia de Domínio

</details>

<a id="panel-template-68"></a>
<details>
<summary>form/stream/stream_tcp.html</summary>

[web/html/form/stream/stream_tcp.html](web/html/form/stream/stream_tcp.html)

Ofuscação · Nome · Requisição · Resposta · Valor · Método · Caminho · Cabeçalho da Requisição · Cabeçalho da Resposta · Status · Descrição do Status · Versão

</details>

<a id="panel-template-69"></a>
<details>
<summary>form/stream/stream_ws.html</summary>

[web/html/form/stream/stream_ws.html](web/html/form/stream/stream_ws.html)

Servidor · Nome · Valor · Cabeçalho da Requisição · Período de batimento cardíaco · Caminho

</details>

<a id="panel-template-70"></a>
<details>
<summary>form/stream/stream_xhttp.html</summary>

[web/html/form/stream/stream_xhttp.html](web/html/form/stream/stream_xhttp.html)

Servidor · Nome · Valor · Cabeçalho da Requisição · Configurações de download · Configurações de transporte em JSON (opcional) para puxar a descida por um transporte separado. Deixe vazio para que os dois sentidos usem este transporte. · JSON inválido, não é possível salvar a entrada: · O modo stream-one não aceita configurações de download. Limpe o campo ou escolha outro modo. · Um cabeçalho chamado host não é permitido aqui. Use o campo Host acima. · Sem cabeçalho gRPC · O preenchimento não pode ficar pela metade. As duas pontas do intervalo precisam ser maiores que 0, ou deixe o campo vazio. · Intervalo mínimo entre envios (ms) · Tamanho máximo do cabeçalho (bytes) · Este valor não pode ser negativo. Deixe 0 para o núcleo decidir. · Essa colocação só funciona no modo packet-up, e o modo mudou. Limpe o campo para salvar. · Aqui só há suporte para body, header e cookie. · GET só funciona no modo packet-up. Escolha outro método ou mude o modo. · XMUX · Reusos máximos · Conexões máximas e concorrência máxima são estratégias alternativas. Defina uma e deixe a outra em 0. · Período Keep-Alive (s) · Requisições por conexão · Vida máx. conexão (s) · Concorrência máxima · Conexões máximas · corpo · Padrão (body) · Padrão (POST) · Padrão (path) · Padrão (queryInHeader) · Padrão (repeat-x) · GET (somente packet-up) · Carregamento máximo em buffer · Tamanho máximo de upload (byte) · Modo · Nenhum cabeçalho SSE · Bytes de preenchimento · Cabeçalho de preenchimento · Chave de preenchimento · Método de preenchimento · Modo Obfs de preenchimento · Colocação de preenchimento · Chave de sequência · Colocação de sequência · Chave da sessão · Posicionamento da sessão · Servidor de streaming · Tamanho do pedaço de uplink · Chave de dados de uplink · Colocação de dados de uplink · Método de uplink HTTP · 0 (ilimitado) · dados_x · sessão_x · valor negativo inválido de maxHeaderBytes · Caminho · Redefinir

</details>

<a id="panel-template-71"></a>
<details>
<summary>form/tls_settings.html</summary>

[web/html/form/tls_settings.html](web/html/form/tls_settings.html)

Certificado Digital · Nada · Limpar · Conteúdo · Caminho · Chave Privada · Chave Pública · Definir Certificado pelo Painel · Certificado · Automático · Cadeia de construção · Suítes de criptografia · Desativar raiz do sistema · ECH forçar consulta · Obtenha o novo certificado ECH · Versão Min/Max · Carregamento único · Rejeitar SNI desconhecido · Indicação do nome do servidor · Retomada da Sessão · Opção de uso · Expirado · Autoassinado · Segurança

</details>

<a id="panel-template-72"></a>
<details>
<summary>groups.html</summary>

[web/html/groups.html](web/html/groups.html)

Excluir · Desativado · Editar · Entrada · Adicionar grupo · As alterações do grupo se aplicam a todos os seus usuários. Adicione novas entradas a um grupo antes de usá-las. · Usuários · Nenhum grupo disponível. Adicione entradas a um grupo primeiro. · Grupos · Nome · Algo deu errado

</details>

<a id="panel-template-73"></a>
<details>
<summary>inbounds.html</summary>

[web/html/inbounds.html](web/html/inbounds.html)

Cancelar · Clientes · Fechar · Confirmar · Copiado · Copiar · Criar · Excluir · Encerrado · Esgotando · Desativado · Editar · Mais Informações · Carregando... · Entrada · Sem dados. · Nada · On-line · Expirada · Adicionar Inbound · histórico · Uso total de todos os tempos · Atualização automática · Intervalo · Limpar · Clonar · Todas as configurações deste inbound, exceto Porta, IP de Escuta e Clientes, serão aplicadas ao clone. · Excluir Inbound · Tem certeza de que deseja excluir o inbound? · Ativado · Endereço · Duração · Exportar Todos os URLs · Exportar Inbound · Ações Gerais · Saudável · Importar · Importar um Inbound · Total de Inbounds · Dados do Inbound · Modificar Inbound · Sem limite · Menu · Reset de Tráfego · Redefinir Tráfego de Todos os Inbounds · Tem certeza de que deseja redefinir o tráfego de todos os inbounds? · Redefinir Tráfego · Tem certeza de que deseja redefinir o tráfego? · entrada(s) selecionada(s) · Este protocolo precisa que o back-end da VPN seja configurado primeiro. Abra Core Settings e execute Initialize Setup e, em seguida, crie a entrada novamente. · O núcleo deste protocolo não está instalado neste servidor e nunca foi configurado ou desinstalado desde então. Abra Core Settings e instale-o, em seguida, crie o inbound novamente. Uma entrada existente deste protocolo ainda pode ser desativada ou excluída. · Abrir configurações principais · backend VPN não configurado · Total Enviado/Recebido · Uso Total · Tráfego · GRE é o protocolo IP 47 e não possui portas · Modificação de entrada antiga UI · Configuração do cliente OpenVPN (.ovpn) · Use a caixa de diálogo de adição/edição de entrada herdada para todos os administradores. Alterar esta preferência recarrega a página. · Porta inválida (deve ser 1-65535) · Porta TCP inválida (deve ser 1-65535) · Porta UDP inválida (deve ser 1-65535) · O certificado OpenVPN é necessário – gere um certificado antes de salvar · OpenVPN requer pelo menos um TCP/UDP habilitado · Disponível · Ilimitado · Expirado · Assinatura · Baixo · Primeiro · Cima · Código QR · Restante · Redefinir · Pesquisar · Não mostrar novamente · Esta conexão não é segura. Evite inserir informações confidenciais até que o TLS seja ativado para proteção de dados. · Alerta de Segurança · Atualizar

</details>

<a id="panel-template-74"></a>
<details>
<summary>index.html</summary>

[web/html/index.html](web/html/index.html)

Todos · Cancelar · Clientes · Fechar · Confirmar · Desativado · Editar · Carregando... · Visão Geral · Gerenciar · On-line · Verifique tudo · Núcleos · Erro · Inativo (sem entrada) · Não instalado · Em execução · Parado · Desmarque tudo · Informações · Total de usuários · Cópia de segurança · Data · Escolha as partes do nome do arquivo. A prévia mostra o nome final. · Domínio · Nome do painel · Nome do arquivo · Hora · Nome do arquivo de backup · Backup e Restauração do Banco de Dados · Verifique se há atualização · Configuração · Estatísticas de Conexão · CPU · Ações · Adicionar · Alias · a-z 0-9 _ - · Excluir · Excluir esta fonte geo personalizada? · Atualizar agora · Roteamento (ext:…) · Última atualização · Adicionar geo personalizado · Editar geo personalizado · Salvar · Nas regras de roteamento use a coluna de valor como ext:arquivo.dat:tag (substitua a tag). · GeoSite / GeoIP personalizados · Tipo · URL · O alias só pode conter letras minúsculas, dígitos, - e _ · A URL deve começar com http:// ou https:// · Instalação em andamento, por favor não atualize a página · Baixar · TCP estabelecido · Backup · Baixe o backup do painel em formato .zip. · Atualizar automaticamente · Atualize esses arquivos uma vez por dia. Parados, eles continuam funcionando, mas as categorias nomeadas pelas regras de roteamento lentamente param de corresponder ao que você espera. · Estes bancos de dados são a base das regras de roteamento. Atualize-os aqui para obter os dados mais recentes. O que não estiver instalado é baixado automaticamente na primeira vez que uma regra precisar dele. · Instalado · Reiniciando Xray · Atualizado · A atualização não foi concluída · Iniciando · Você realmente deseja atualizar o geofile? · Isso atualizará o arquivo #filename#. · Arquivos geográficos · Atualizar tudo · Isso atualizará todos os arquivos. · Restaurar · Selecione um backup .zip para restaurar. · O banco de dados foi importado com sucesso · Isso substitui os dados atuais pelo backup 3x-ui transferido por upload. O endereço e o certificado deste painel permanecem os mesmos, mas suas contas e entradas são substituídas, e você fará login com o nome de usuário e a senha do painel importado. Continuar? · Traga entradas, clientes e tráfego de um banco de dados de backup 3x-ui. A porta, caminho e certificado deste painel são mantidos; você faz login com o login do painel importado. · Importar de 3x-ui · Endereços IP · Log ao Vivo · Registros · atualização manual · Instale uma construção que você mesmo forneceu em vez daquela que o painel encontrou. De qualquer forma, você vê as duas versões e confirma antes que algo seja substituído. · RAM · Tempo de Atividade · Velocidade geral · Localização do Painel · Erro ao obter informações de localização · Tempo do Painel · Recebido · Reiniciar · Enviado · Tempo do Servidor · Parar · Armazenamento · Troca · Status do sistema · Alternar visibilidade do IP · Soquetes UDP · Nova versão disponível: · Cancelar atualização · Cancelando... · Verificando o binário · Uma cópia do banco de dados da versão · O painel reiniciou e agora executa a versão · Atualizado a partir de · Atualização concluída · Voltar para uma compilação mais antiga pode causar problemas: as configurações e o banco de dados podem já ter sido migrados pela versão mais recente e um painel mais antigo não sabe como lê-los. Um backup do banco de dados é feito antes da troca. · Para continuar, digite a versão que você está instalando: · Substituir %FROM% pelo antigo %TO%? · Downgrade mesmo assim · Este é um downgrade · Baixando · Atualização do arquivo · Escolha um binário neste computador. Seu navegador carrega-o no painel. · Atualização do URL · Forneça um endereço e o painel fará o download sozinho, do servidor. Use isto quando o servidor puder acessar o arquivo, mas você não puder carregá-lo. · O próprio painel faz o download, portanto, o endereço deve ser acessível a partir do servidor. Forneça o link direto para o binário vpn-ui, não para uma página sobre ele. · Instalando · Substitui o binário em execução e reinicia o painel. · Atualização disponível · Esta versão não contém notas. · Notas de versão · Reiniciando · Este binário é a mesma versão que o painel já está executando. · Carregado, aguardando confirmação · Atualizando. O painel está reiniciando, então recarregue esta página em alguns instantes. · A versão deste binário não pôde ser comparada com a versão em execução. · Fazendo upload · Carregar · contêiner · Não · Sim · Virtualizado · Serviços VPN · Este painel vem com um núcleo Xray fixado e corrigido incluído no binário. Não é permitido alterar ou atualizar a versão principal. · Núcleo Xray bloqueado · Ocorreu um erro ao executar o Xray · Xray · Desconhecido · Versão · Escolha com cuidado, pois versões mais antigas podem não ser compatíveis com as configurações atuais. · Você realmente deseja alterar a versão do Xray? · Isso mudará a versão do Xray para #version#. · Bloqueado · Fechar e não mostrar novamente · História CPU · Intervalo de amostragem: {{ .Seconds }} segundos; {{ .Points }} pontos de dados. · Depurar · Direto · Esta distribuição está fora dos alvos de implantação recomendados. Pacotes de host ou módulos de kernel exigidos por alguns protocolos podem estar indisponíveis. · Filtro: · Núcleo · Aviso · Procurador · Distribuições alvo · Distribuição não suportada · Disponível · Saldo de Tráfego · Ilimitado · Usado · Log de Acesso · Não mostrar novamente · Esta conexão não é segura. Evite inserir informações confidenciais até que o TLS seja ativado para proteção de dados. · Alerta de Segurança

</details>

<a id="panel-template-75"></a>
<details>
<summary>login.html</summary>

[web/html/login.html](web/html/login.html)

Entrar · Configurações do Painel · Olá · Ocultar senha · Mostrar senha · Bem-vindo · Digite o código do seu aplicativo autenticador para concluir o login. · Idioma · Senha · Código · Nome de Usuário

</details>

<a id="panel-template-76"></a>
<details>
<summary>modals/account_info_modal.html</summary>

[web/html/modals/account_info_modal.html](web/html/modals/account_info_modal.html)

Copiar · Desativado · Baixar · Ativado · Mais Informações · Entrada · On-line · Alterado por · Congelado · Informações da Conta · Uso atribuído à entrada · Renovação automática · Eventos mais antigos · Nenhum evento registrado. Alterações anteriores ao registro estão indisponíveis. · Conta atualizada · Limite de IP · Última renovação · Taxa de download e upload (~10 segundos) · Nenhum inbound · Não há nada para entregar neste protocolo. · Cota de Tráfego · Cliente renovado. · O GRE não está incluído na assinatura. · dias · Expira · entrada · Nunca · Ilimitado · ID do bate-papo do telegrama · Uso com entrada desconhecida · Este uso já está incluído no total da conta. A entrada é desconhecida; some-o apenas uma vez ao uso atribuído às entradas. · Criado · Exportar PDF · Exportar TXT · Protocolo · Registros · ID remoto · Mais informações · Expirado · Assinatura · Endereço · Senha · Transmissão · Nome de Usuário

</details>

<a id="panel-template-77"></a>
<details>
<summary>modals/admin_modal.html</summary>

[web/html/modals/admin_modal.html](web/html/modals/admin_modal.html)

Fechar · Desativado · Ativado · Atividade dos clientes · Acessar Configurações de núcleo · Acessar Inbounds · Permitir Visão Geral · Acessar Configurações do Painel · Acessar Configurações do Xray · Operação em Massa · Criar Cliente · Criar Inbound · Permissões personalizadas · Excluir Cliente · Excluir Inbound · Editar Cliente · Editar Inbound · Permitir congelar contas de clientes · Mantenha um proprietário ativo ou designe outro superadministrador primeiro. · Gerenciar nós e localizações · Visão geral do gerenciamento · Gerenciar Revendedores · Apelido · O proprietário mantém a gestão de administradores e funções sem permissões de superadministrador. · Senha · Deixe em branco para manter a senha atual · Permissões · As permissões são herdadas desta função e atualizadas quando ela muda. · Nome da função · Selecionar tudo · Super Administrador · Todas as permissões estão ativas. As operações protegidas são exclusivas do proprietário. · Nome de Usuário · Ver grupos · Selecione os grupos do administrador. O acesso às entradas segue esses grupos automaticamente. As permissões controlam as operações permitidas. · Criar grupos · Excluir grupos · Editar grupos · Nenhum grupo disponível. Adicione entradas a um grupo primeiro. · Grupos · Certo

</details>

<a id="panel-template-78"></a>
<details>
<summary>modals/awg_config_modal.html</summary>

[web/html/modals/awg_config_modal.html](web/html/modals/awg_config_modal.html)

Copiado · Copiar · Baixar · Configuração AmneziaWG · Nenhuma configuração AmneziaWG está disponível para esta conta ainda.

</details>

<a id="panel-template-79"></a>
<details>
<summary>modals/client_bulk_modal.html</summary>

[web/html/modals/client_bulk_modal.html](web/html/modals/client_bulk_modal.html)

Clientes · Fechar · Comentário · Número de Clientes · Iniciar Após Primeiro Uso · Duração · Primeiro · Último · Método · Sufixo · Prefixo · Adicionado a todas as contas do lote. · O servidor cria suas próprias credenciais para cada conta. Altere-os um de cada vez na lista de clientes. · Selecione pelo menos um inbound na aba Inbounds. · O relógio começa quando eles se conectam pela primeira vez, não quando você salva. · Entrada · levado · destes nomes já pertencem a uma conta. Um e-mail deve ser único em cada entrada, para que o servidor recuse todo o lote. · Este lote não criaria nada. Verifique a contagem ou o primeiro e o último números. · mais · Cota de Tráfego · Os oito caracteres x representam o nome aleatório que cada conta recebe quando é criada. · O tráfego é redefinido neste ciclo. 0 desliga. · Renovar a cada · Um cliente não pode estar em dois inbounds l2tp, pptp ou ikev2 ao mesmo tempo. Esses protocolos compartilham um único daemon que não informa a qual inbound o login pertence, então o cliente seria sempre atendido pelo de menor id. · Selecionar tudo · dias · Expira · Nunca · Ilimitado · Identidade · Visualização · ID do bate-papo do telegrama · Não vinculado · Use uma duração · Escolha uma data · 0 = nunca expira · 0 = ilimitado (unidade: GB) · As alterações do grupo se aplicam a todos os seus usuários. Adicione novas entradas a um grupo antes de usá-las. · Nenhum grupo disponível. Adicione entradas a um grupo primeiro. · Grupos · Fluxo Total · Prefixo+Num+Posfixo · Aleatório · Aleatório + Prefixo · Aleatório + Prefixo + Num · Aleatório + Prefixo + Num + Postfix · Dias por GB · Certo

</details>

<a id="panel-template-80"></a>
<details>
<summary>modals/client_membership_modal.html</summary>

[web/html/modals/client_membership_modal.html](web/html/modals/client_membership_modal.html)

Cancelar · Fechar · Comentário · Download após o limite · O uso justo exige um plano ilimitado, um limite positivo e velocidades de download e upload. · Mostrar uso justo na página da assinatura · Os limites normais valem até o ciclo atingir o limite de tráfego. Depois, aplica-se o menor limite em cada direção. · Limite de tráfego · Uso justo · Dados ilimitados · Upload após o limite · Registrar atividade de conexão · Registra os IPs de origem e domínios de destino visíveis quando este cliente usa o Xray local. · Iniciar Após Primeiro Uso · Duração · Adicionar Cliente · Esta conta já expirou. Informe um novo número de dias para definir outro prazo; deixar o campo intacto mantém o prazo anterior. · Autenticação · Renovação automática · Após salvar, a assinatura é renovada automaticamente quando a franquia acaba ou a validade expira. · Limite de renovações automáticas · 0 permite renovações automáticas ilimitadas · Deixe um campo em branco para usar a franquia ou a validade do plano atual. Digite 0 para deixar sem limite. · Renovações restantes · Zerar o contador de renovações bem-sucedidas · Renovações utilizadas · Alterar um deles registra a conta de cada entrada que o utiliza, até que o assinante atualize sua configuração. · Credenciais · Um conjunto por conta, compartilhado por cada entrada que o atende. Um campo é usado apenas pelos protocolos listados ao lado dele. · O relógio começa quando eles se conectam pela primeira vez, não quando você salva. · Editar Cliente · Desativado suspende a conta em todas as entradas de uma só vez. · Entrada · Limite de dispositivos · O limite de dispositivos só pode ser menor que o do inbound. Um número maior é reduzido ao valor do inbound, porque os endereços de cada conta são reservados em um bloco desse tamanho. · Dispositivos simultâneos desta conta. Vazio segue o inbound. · Limite de download · Herda do inbound · Limite de IP · Endereços de origem simultâneos. 0 segue o inbound. · 0 = ilimitado, o que em um inbound com limite de velocidade isenta esta conta. Deixe vazio para seguir o inbound. Quando a conta está em vários inbounds, vale o limite mais restritivo. KB/s e MB/s são bytes por segundo (base 1024); Mbps são megabits por segundo. · Os limites se aplicam apenas aos protocolos selecionados compatíveis. O limite de IP conta endereços de origem simultâneos, não dispositivos atrás do mesmo NAT. · Limite de upload · Todos os campos aqui ficam vazios por padrão, o que significa que esta conta segue o que os inbounds dela definem. Preencha um deles para substituir o inbound apenas nesta conta. · nome de usuário Naive · Nenhum inbound · A conta mantém as credenciais, a cota e o histórico de uso, mas nada a atende: não poderá conectar até que um inbound seja marcado. · regenerar · Duração do pacote (dias) · O tráfego é redefinido neste ciclo. 0 desliga. · Renovar a cada · Um cliente não pode estar em dois inbounds l2tp, pptp ou ikev2 ao mesmo tempo. Esses protocolos compartilham um único daemon que não informa a qual inbound o login pertence, então o cliente seria sempre atendido pelo de menor id. · Segredo · Selecionar tudo · Uma entrada 2022-blake3 tem a própria chave, gerada por associação, e não usa a senha acima. Abra a configuração ou o QR dela para entregar a correta ao cliente. · A senha é base64 do comprimento da chave que uma entrada do shadowocks-2022 requer. Todos os outros protocolos o aceitam como uma string comum. · dias · Expirada · Expira · entrada · Esquerda · Meses · Nunca · Novo cliente · Preenche conforme você digita. · Ilimitado · Usado · Anos · Identidade · Limites · Conectado · Conexão com o Telegram · Link de conexão copiado · Copiar link de conexão · Selecione e copie o link de conexão no campo · Desconectar o Telegram · Desconectado · Gerar novo link · ID do bate-papo do telegrama · O link expira em · Não vinculado · Atualizar status do Telegram · não usado por nenhuma entrada selecionada · Use uma duração · Escolha uma data · UUID · nome de usuário VPN · 0 = nunca expira · 0 = ilimitado (unidade: GB) · As alterações do grupo se aplicam a todos os seus usuários. Adicione novas entradas a um grupo antes de usá-las. · Nenhum grupo disponível. Adicione entradas a um grupo primeiro. · Grupos · E-mail · Ativado · Redefinir Tráfego · Tem certeza de que deseja redefinir o tráfego? · Fluxo Total · Dias por GB · Tag de anuncio · Definir uma etiqueta para ESTA unica conta coloca TODA a entrada nos reles intermediarios do Telegram. As outras contas dessa entrada tambem saem diretamente deste servidor e suas regras de roteamento do Xray deixam de valer para qualquer uma delas. Remova a etiqueta de todas as contas daqui para recuperar o roteamento. · Divulgue um canal patrocinado com uma tag do @MTProxybot. Leia o aviso antes de ativar: ela desliga o roteamento do Xray para todas as contas desta entrada. · 32 caracteres hexadecimais do @MTProxybot · Senha · Salvar · ID da assinatura · Certo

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

Copiado · Desativado · IPv4 público do roteador · Informe o IPv4 público do roteador deste cliente. Deixe em branco para um endereço dinâmico. Salve para gerar as configurações novamente. · Baixar .txt · Gateway (sua rota padrão) · seu formulário de saída, caixa por caixa · Configuração Linux (clique para copiar) · Configuração MikroTik RouterOS (clique para copiar) · Endereço do servidor (seu "remoto") · O endereço do túnel · Ainda não existem slots de pares GRE. Edite a conta do cliente, insira o IP público do roteador ou deixe em branco para um endereço dinâmico e salve. · Use esta entrada como uma saída · um /32 do bloco desta conta, não um par /30 · Encapsulamento FOU · Porto FOU · Configuração GRE · Versão IKE · ID local do IPsec · IPsec opcional: GRE criptografado e simples são aceitos. · Chave pré-compartilhada IPsec · ID remoto do IPsec · IPsec necessário: o GRE básico deste cliente será descartado. · deixe em branco · deixe em branco, ambos os lados obtêm o mesmo valor · deixe em branco em um host de hospedagem única · Endereço local · o TTL externo é de cada lado e não precisa corresponder · Endereço do túnel de mesmo nível · Endereço do servidor · a identidade que ESTE painel apresenta · O endereço público do servidor remoto pertence ao campo Peer IP desta conta. Deixe ambos os endereços em branco apenas para GRE bruto dinâmico; FOU requer um peer fixado. · esta entrada aceita qualquer identidade do par · esta entrada aceita ambos, então ambos funcionam · esta entrada espera GRE simples · esta entrada não está usando FOU para este par · esta entrada requer IKEv2 · o MTU efetivo desta entrada · este painel, à medida que o outro lado o alcança · este slot de peer é fixado e encapsulado em UDP · Endereço do túnel · Não criptografado: este túnel transporta texto não criptografado. · Salvar

</details>

<a id="panel-template-83"></a>
<details>
<summary>modals/inbound_info_modal.html</summary>

[web/html/modals/inbound_info_modal.html](web/html/modals/inbound_info_modal.html)

Comentário · Copiado · Copiar · Encerrado · Desativado · Nome de Domínio · Baixar · Ativado · Criptografia · Servidor · Última vez online · Nada · Dia(s) · Congelado · proxy externo · Fluxo · Limite de IP · Log de IP · Limpar o Log · Endereço · Cliente · Criado · Porta de Destino · Detalhes · E-mail · Duração · Rede · Porta · Endereço de Destino · Fluxo Total · Atualizado · Configuração · URL · Link JSON · Mantenha-se vivo · Modo · Sem ajuste de kernel · Link de assinatura · Assinatura URL · Telegram ID do bate-papo · Erro ao carregar IPs · Link · Autenticação · IPs Permitidos · Chave Pré-Compartilhada · Chave Pública · Chave Secreta · Senha · Caminho · Protocolo · Restante · Segurança · Status · Transmissão · Uso · Nome de Usuário

</details>

<a id="panel-template-84"></a>
<details>
<summary>modals/inbound_modal.html</summary>

[web/html/modals/inbound_modal.html](web/html/modals/inbound_modal.html)

Cancelar · Fechar · Duração · Limites de acesso · a CA, o certificado do servidor e os caminhos da chave do servidor são todos obrigatórios · um certificado CA e um certificado de servidor são necessários · habilite TCP, UDP ou ambos · proxy externo · Identidade · Ouvinte · Rede · Política · a porta deve ser de 1 a 65535 · o modo PSK precisa de uma chave pré-compartilhada · Cota de Tráfego · Segurança · este protocolo não será iniciado sem um certificado e chave do servidor · Configurações · Cheirando · a porta TCP deve ser de 1 a 65535 · TLS-Crypt está ativado, portanto sua chave é necessária · TLS-Crypt está ativado, portanto seu caminho de chave é obrigatório · Transporte · a porta UDP deve ser de 1 a 65535 · esta combinação XHTTP é aquela que o núcleo recusa completamente · Nada está bloqueando isso. · Pelo menos uma cifra deve ser selecionada · Os clientes Clash e Mihomo não receberão esta entrada · Gere mesmo assim · A porta deve ser um número inteiro entre 1 e 65535 · Certificado autoassinado – advertência do cliente IKEv2 · Certificado autoassinado – advertência SSTP do Windows · O cliente SSTP interno do Windows rejeita certificados autoassinados, a menos que você importe a CA para o armazenamento de autoridades de certificação raiz confiáveis ​​da máquina E defina NoCertRevocationCheck=1 no registro. Não há opção de 'ignorar certificado' no cliente Windows nativo. Para usuários reais, prefira um certificado assinado por uma CA vinculado a um nome de host. Gerar um certificado autoassinado mesmo assim? · Os clientes IKEv2 nativos do Windows/iOS/Android rejeitam certificados autoassinados, a menos que você importe a CA gerada para as raízes confiáveis ​​do dispositivo. Prefira um certificado assinado por uma CA vinculado a um nome de host para usuários reais. Gerar um certificado de servidor CA + autoassinado mesmo assim? · Certo

</details>

<a id="panel-template-85"></a>
<details>
<summary>modals/membership_info_modal.html</summary>

[web/html/modals/membership_info_modal.html](web/html/modals/membership_info_modal.html)

Copiar · Desativado · Baixar · Ativado · Mais Informações · off-line · Uso atribuído à entrada · Não há nada para entregar neste protocolo. · Expira · Uso com entrada desconhecida · Este uso já está incluído no total da conta. A entrada é desconhecida; some-o apenas uma vez ao uso atribuído às entradas. · Exportar PDF · Exportar TXT · Protocolo · ID remoto · Endereço · Senha · Transmissão · Nome de Usuário

</details>

<a id="panel-template-86"></a>
<details>
<summary>modals/nord_modal.html</summary>

[web/html/modals/nord_modal.html](web/html/modals/nord_modal.html)

Desativado · Ativado · Entrar · Sair · Nenhum servidor encontrado para o país selecionado · Saída NordVPN adicionada · Saída NordVPN atualizada · Token de Acesso · Adicionar Saída · Todas as Cidades · Cidade · País · Carga · Status de Saída · Chave Privada · Servidor · Configurações · Redefinir · Salvar

</details>

<a id="panel-template-87"></a>
<details>
<summary>modals/prompt_modal.html</summary>

[web/html/modals/prompt_modal.html](web/html/modals/prompt_modal.html)

Cancelar · Certo

</details>

<a id="panel-template-88"></a>
<details>
<summary>modals/qrcode_modal.html</summary>

[web/html/modals/qrcode_modal.html](web/html/modals/qrcode_modal.html)

Copiado · Assinatura · Usar IPv4 para o host

</details>

<a id="panel-template-89"></a>
<details>
<summary>modals/representative_role_modal.html</summary>

[web/html/modals/representative_role_modal.html](web/html/modals/representative_role_modal.html)

Permitir todos os grupos · Grupos permitidos · Função representativa · Todos os usuários · Criar · Excluir · Desativar o acesso de leitura quando a cota se esgotar · Desconectar os usuários quando o revendedor for desativado · Desconectar os usuários quando a cota do revendedor se esgotar · Cota máxima de tráfego por usuário (GB) · Máximo de usuários · Cota mínima de tráfego por usuário (GB) · Nome · próprios usuários · Leitura · Redefinir uso · Revogar assinatura · Editar · Permissões de gerenciamento de usuários

</details>

<a id="panel-template-90"></a>
<details>
<summary>modals/reseller_modal.html</summary>

[web/html/modals/reseller_modal.html](web/html/modals/reseller_modal.html)

Fechar · Editar · O representante deve configurar seu próprio autenticador antes de usar o painel. Remover essa exigência mantém ativa a autenticação já configurada. · Exigir autenticação de dois fatores · Atividade dos clientes · Permitir congelar contas de clientes · Nenhum grupo disponível. Adicione entradas a um grupo primeiro. · Selecione os grupos do representante. Alterações nas entradas do grupo são aplicadas automaticamente. A função limita quais grupos podem ser atribuídos. · Grupos · Recarga Mínima (GB) · Permitir Visão Geral · A página Visão Geral descreve a máquina host: kernel, CPU, disco, IP público, atualizações do painel. Nada disso cabe a um revendedor, então ela não é liberada por padrão. Ative isto para que este revendedor possa abrir a Visão Geral e ela apareça na barra lateral. · Visão geral do gerenciamento · Se a visão geral é deles apenas para leitura ou também pode atuar. Precisa da Visão Geral da Permissão, que é a página em que esses controles ficam. Observe que cada um deles (renomear o painel, os botões Xray, os arquivos geográficos) também precisa de uma permissão que a função de revendedor não possui, portanto, por si só, essa opção não revela nada que um revendedor possa usar atualmente. É aqui que a concessão já existe no dia em que uma dessas ações passa a ser deles. · Ativado · Apelido · Senha · Deixe em branco para manter a senha atual · Adicione GB ao saldo deste revendedor. O valor vai direto para o tráfego que ele tem disponível para vender. · Função representativa · Selecionar tudo · Saldo de Tráfego · O saldo em GB do qual este revendedor cria contas. Criar uma conta de 10 GB gasta 10 GB desse saldo. Excluir uma conta, ou descontar o tráfego dela, devolve apenas a parte que o cliente nunca chegou a usar. · Ilimitado · Ignora a verificação de saldo. O consumo continua sendo contado, então ativar um limite depois já leva em conta tudo o que ele já vendeu. · Nome de Usuário · Adicionar função · Nenhuma função ainda. Adicione uma função primeiro. · Selecione uma função · Algo deu errado · Certo

</details>

<a id="panel-template-91"></a>
<details>
<summary>modals/ssh_config_modal.html</summary>

[web/html/modals/ssh_config_modal.html](web/html/modals/ssh_config_modal.html)

Copiado · Copiar · Baixar · Detalhes de conexão · Nenhuma configuração SSH está disponível para esta conta ainda. · Compartilhar link (digitalizar ou importar) · Saída sing-box · Configuração SSH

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

Cancelar · Confirmar · Copiado · Senha Atual · 1. Escaneie este QR code no aplicativo de autenticação ou copie o token próximo ao QR code e cole no aplicativo · 2. Digite o código do aplicativo · Para configurar a autenticação de dois fatores, siga alguns passos:

</details>

<a id="panel-template-94"></a>
<details>
<summary>modals/warp_modal.html</summary>

[web/html/modals/warp_modal.html](web/html/modals/warp_modal.html)

Criar · Excluir · Desativado · Ativado · Mais Informações · Cota de Tráfego · Chave Privada · Tipo de conta · Dispositivo ativado · Dispositivo ID · Modelo do dispositivo · Nome do dispositivo · Chave · Chave de licença · Função · Dados WARP+ · Chave de licença WARP/WARP+ · Token de Acesso · Informações da Conta · Adicionar Saída · Status de Saída · Configurações · Redefinir · Atualizar · Uso

</details>

<a id="panel-template-95"></a>
<details>
<summary>modals/warp_socks_modal.html</summary>

[web/html/modals/warp_socks_modal.html](web/html/modals/warp_socks_modal.html)

Fechar · Escolha como rotear através de Cloudflare WARP: · Meias WARP (Oficiais WARP-CLI) · Adicionar saída SOCKS · SOCKS outbound added — Xray now routes through the local WARP proxy. · Instala o warp-cli Cloudflare oficial no servidor e o executa no modo proxy SOCKS5 na porta escolhida. Em seguida, adicione a saída à rota Xray por meio de 127.0.0.1:&lt;port&gt;. · Instalar e conectar · Porta SOCKS5 · Reinstale · Desinstalar · WARP WireGuard · Com Sucesso

</details>

<a id="panel-template-96"></a>
<details>
<summary>modals/wgc_config_modal.html</summary>

[web/html/modals/wgc_config_modal.html](web/html/modals/wgc_config_modal.html)

Copiado · Copiar · Baixar · Nenhuma configuração WireGuard está disponível para esta conta ainda. · Configuração WireGuard · Configuração do WireGuard

</details>

<a id="panel-template-97"></a>
<details>
<summary>modals/xray_balancer_modal.html</summary>

[web/html/modals/xray_balancer_modal.html](web/html/modals/xray_balancer_modal.html)

Fechar · Alternativa · Menor Carga · Menos ping · Aleatório · Rodada Robin · Seletores · Estratégia · Failover · Saídas de reserva · Usa a saída principal enquanto estiver disponível. Em caso de falha, escolhe a saída de reserva disponível com menor latência. · Saída principal · Failover do gateway · Testes normais por rodada · Saídas de emergência · Testes de emergência por rodada · Intervalo de testes de emergência · Intervalo de testes normais · Limite de latência (ms) · Minutos · Segundos · Saídas de reserva em ordem · Etiqueta · Tag Única · Certo

</details>

<a id="panel-template-98"></a>
<details>
<summary>modals/xray_dns_modal.html</summary>

[web/html/modals/xray_dns_modal.html](web/html/modals/xray_dns_modal.html)

Fechar · Confirmar · Porta · Consulta Final · Pular substituto · Desativar cache · Domínios · IPs Esperadas · Estratégia de Consulta · IPs inesperados · Endereço

</details>

<a id="panel-template-99"></a>
<details>
<summary>modals/xray_fakedns_modal.html</summary>

[web/html/modals/xray_fakedns_modal.html](web/html/modals/xray_fakedns_modal.html)

Fechar · Confirmar · Sub-rede do Pool de IP · Tamanho do Pool

</details>

<a id="panel-template-100"></a>
<details>
<summary>modals/xray_outbound_modal.html</summary>

[web/html/modals/xray_outbound_modal.html](web/html/modals/xray_outbound_modal.html)

Fechar · Chave pré-compartilhada IPsec · Link importado com sucesso... · Link errado! · O objeto XHTTP deve ser um objeto JSON · Reconectando · Conectado · Grupo de autenticação · Modo de autenticação · Autenticação PPP · Defina todos os quatro cabeçalhos ou nenhum: eles substituem os quatro tipos de pacotes juntos, portanto, um conjunto parcial quebra metade deles. · Certificado CA · Caminho do certificado CA · Certificado do Cliente · Caminho do certificado do cliente · Baixo · Endereço · Diretivas Extras · Diretivas anexadas literalmente. Nunca cole uma chave inline, um bloco tls-auth ou tls-crypt aqui: este campo não é tratado como um segredo, portanto pode ser lido por qualquer pessoa que possa listar as saídas. Use os campos acima. · Encapsulamento FOU · Porta FOU · Versão IKE · Importado para o formulário. Nada é salvo até que você confirme. · Esse arquivo está vazio. · Chaves para as quais o formulário de túnel não possui campo, deixadas de fora: · Não está no arquivo, portanto o valor armazenado é mantido: · Não é uma configuração WireGuard: esperava uma seção ou um par chave = valor on-line · Não é uma configuração WireGuard: ela não carrega uma [Interface] PrivateKey nem uma [Peer] PublicKey. · Esse arquivo não pôde ser lido. · Ignorar verificação de certificado · IPsec · ID local IPsec · A chave é a opção: deixe em branco para um túnel simples sem IPsec. · ID remoto IPsec · Deixe em branco para manter o segredo armazenado · Keepalive (segundos) · Chave do cliente · Caminho da chave do cliente · Senha da chave do cliente · Endereço Local · ID local · criptografia MPPE · PPTP sem MPPE é um túnel de texto não criptografado. É também a única configuração em que PAP ou CHAP funcionam, pois as chaves MPPE vêm da troca MS-CHAP. · Esta compilação não possui driver para ela. · Desativar DTLS (somente TLS) · Protocolo do cliente · Senha · Endereço do túnel de mesmo nível · Chave pública de mesmo nível · Porta · Chave pré-compartilhada · Chave Privada · Perfil OpenVPN (.ovpn) · Transporte · Proxy HTTP · chave pré-compartilhada · Exigir certificado de servidor EKU · Seletor de tráfego remoto · Endereço do servidor · PIN do certificado do servidor · ID do servidor esperado · Proxy SOCKS5 · Disque para o servidor VPN por meio deste proxy. Somente a conexão externa é proxy; o endereço de saída permanece o da VPN. Um perfil UDP precisa do proxy para permitir UDP ASSOCIATE - caso contrário, use o perfil TCP do provedor. · Senha do proxy · Porta proxy · nome de usuário proxy · chave tls-auth · chave tls-crypt · Certificados de arquivos · Segredo TOTP · Endereço do túnel · Cima · Nome de Usuário · Será removido quando você salvar · Certo

</details>

<a id="panel-template-101"></a>
<details>
<summary>modals/xray_reverse_modal.html</summary>

[web/html/modals/xray_reverse_modal.html](web/html/modals/xray_reverse_modal.html)

Fechar · Ponte · Domínio · Interconexão · Portal · Etiqueta · Tipo · Entrada · Saída · Certo

</details>

<a id="panel-template-102"></a>
<details>
<summary>modals/xray_rule_modal.html</summary>

[web/html/modals/xray_rule_modal.html](web/html/modals/xray_rule_modal.html)

Fechar · usuário · Rede · Porta · Nome · Valor · Atributos · Etiqueta do balanceador · por exemplo endereço de e-mail · Tags de entrada · Etiqueta de saída · IPs de origem · Porta de origem · Rota VLESS · Não é possível usar balancerTag e outboundTag ao mesmo tempo. Se usados simultaneamente, apenas outboundTag funcionará. · Domínio · Itens separados por vírgula · Protocolo · Certo

</details>

<a id="panel-template-103"></a>
<details>
<summary>nodes.html</summary>

[web/html/nodes.html](web/html/nodes.html)

Cancelar · Confirmar · Excluir · Editar · Ativado · Substituído · Salvar esta substituição, reescrever o arquivo e reiniciar o núcleo agora? · Reinicialização necessária para concluir a configuração · Este kernel não fornece os módulos PPP/L2TP que L2TP e PPTP precisam. A instalação instalou um kernel que faz isso e o definiu como o padrão de inicialização. O Linux carrega apenas módulos novos a partir de uma nova inicialização, portanto, é necessária uma reinicialização para terminar. · Mostrar registro de etapas · Adicionar nó · Domínio público ou IP do nó · Atualize o agente do nó para ativar controles de tempo de execução e edição de configuração. · As alterações são aplicadas ao nó selecionado. A substituição do arquivo inteiro sobrescreve a configuração gerada; ao adicionar usuários, pode ser necessário restaurá-la. Parar os serviços VPN mantém o agente de gerenciamento conectado. · Configuração do núcleo · Comando copiado · Comando de cópia · Selecione apenas os núcleos necessários neste nó. Xray é instalado como dependência de roteamento/contabilidade quando um núcleo VPN precisa dele. Os pacotes de kernel necessários podem precisar de acesso à rede. · Gerenciar núcleos · Excluir este nó? Remova primeiro seus limites. · Nenhum nó conectado · Erro · Adicione um nó, execute seu comando de instalação no servidor remoto e instale os núcleos necessários aqui. Atribua entradas a esse nó e adicione-as à mesma conta do cliente. · Abra o painel central com HTTPS antes de conectar os nós. Para um certificado privado, use a opção de arquivo CA do instalador. · Instalado, nenhuma entrada ativa · Comando de instalação do nó · Falha na instalação · Instalar núcleos selecionados · Núcleos instalados · Instalando · nome do local · Alemanha/Frankfurt · Ainda não existe nenhum arquivo de entrada ou de configuração para este núcleo. Crie uma entrada primeiro. · Não instalado · desconectado/desativado · Conectado · Execute este comando como root no servidor remoto. O código de emparelhamento de uso único expira em 15 minutos. Nenhum núcleo VPN será instalado até que você solicite um aqui. · Aguardando o nó receber a solicitação · Uma dependência do kernel requer uma reinicialização manual neste nó. · Reconectar · Reiniciar · Em execução · Salvar e aplicar · Selecionar tudo · Selecione e copie o comando · Dependências compartilhadas podem servir outros núcleos. Pare os núcleos dependentes antes de parar uma dependência compartilhada; remova os núcleos dependentes antes de remover Xray. RADIUS e SSH estão integrados ao agente: a remoção desativa seu recurso. · Iniciar · Parar · Parado · Nós e localizações · Desinstalar núcleo · Remover este núcleo? Seus inbounds, usuários e contadores serão mantidos; as conexões VPN afetadas serão interrompidas. · Redefinir

</details>

<a id="panel-template-104"></a>
<details>
<summary>resellers.html</summary>

[web/html/resellers.html](web/html/resellers.html)

Cancelar · Fechar · Confirmar · Excluir · Desativado · Editar · Ativado · Carregando... · Sem dados. · Aguardando configuração · Exigir autenticação de dois fatores · Mover esta conta e seus clientes para a lixeira? As configurações, as cotas e a validade serão preservadas. · Autenticação de dois fatores · Grupos · Contas · Adicionar Revendedor · Permitir Visão Geral · Visão geral do gerenciamento · Disponível · Excluir Revendedor · Remova o revendedor e exclua suas contas · Excluir este revendedor? Isso não pode ser desfeito. · as contas serão afetadas. Escolha o que fazer com eles: · Remova o revendedor, mantenha as contas · As contas continuam funcionando e passam para o administrador. Eles param de contar em qualquer saldo do revendedor. · Editar Revendedor · Recarregar · Quantidade (GB) · Adicione GB ao saldo deste revendedor. O valor vai direto para o tráfego que ele tem disponível para vender. · Recarregar Saldo de Tráfego · Revendedores · Ilimitado · Usado · Nome de Usuário · Adicionar função · Excluir esta função não utilizada? · Nenhuma função ainda. Adicione uma função primeiro. · Funções dos revendedores

</details>

<a id="panel-template-105"></a>
<details>
<summary>security.html</summary>

[web/html/security.html](web/html/security.html)

Desativado · Editar · Ativado · Exigir autenticação de dois fatores · O administrador exige autenticação de dois fatores. Configure antes de usar o painel. Ela não pode ser desativada enquanto for obrigatória. · Abra o Telegram e confirme a conexão · Desconectar · Gerar link do Telegram · Não conectado · Telegram · Segurança da conta · Copiar link de conexão · Configuração salva · Bot do Telegram · Senha Atual · Nova Senha · Autenticação de dois fatores · Adiciona uma camada extra de autenticação para mais segurança. · Desativar autenticação de dois fatores · Digite o código do aplicativo para remover a autenticação de dois fatores. · Ativar autenticação de dois fatores · Anúncio da marca · Nome da marca · Contatar suporte · Salvar · 🔄 Atualizar · Código

</details>

<a id="panel-template-106"></a>
<details>
<summary>settings/panel/general.html</summary>

[web/html/settings/panel/general.html](web/html/settings/panel/general.html)

Criar clientes automaticamente · Excluir clientes automaticamente · Separados por vírgula; padrão: verdadeiro, 1, sim, ativado · string semelhante ao cron, por ex. @every 1m · Expiração padrão (dias) · Limite padrão IP · Total padrão (GB) · Ativar sincronização LDAP · Habilitar quando o atributo significa desabilitado (por exemplo, shadowInactive) · Atributo de sinalizador genérico (opcional) · Se definido, substitui o sinalizador VLESS; por exemplo shadowInactive · Tags de entrada · Inverter sinalizador · Anfitrião LDAP · Porta LDAP · Nenhuma entrada encontrada. Por favor, crie um no Inbounds. · Selecione entradas para gerenciar (criação automática /delete) · Agendamento de sincronização · Valores verdadeiros · Usar TLS (LDAPS) · Atributo do usuário (nomedeusuário/email) · Filtro de usuário · Atributo de sinalizador VLESS · Nome da marca · Exibido no login, no painel e no título do navegador. Deixe vazio para usar o nome padrão. · Certificados · Data e Hora · Tipo de Calendário · Tarefas agendadas serão executadas com base neste calendário. · Notificação de Expiração · Receba notificações sobre a data de expiração ao atingir esse limite. (unidade: dia) · Tráfego Externo · Informações de tráfego externo · Informar a API externa sobre cada atualização de tráfego. · URI de informação de tráfego externo · As atualizações de tráfego são enviadas para este URI. · Idioma · Notificações · Tamanho da Paginação · Definir o tamanho da página para a tabela de entradas. (0 = desativado) · Domínio de Escuta · O nome de domínio para o painel web. (deixe em branco para escutar em todos os domínios e IPs) · IP de Escuta · O endereço IP para o painel web. (deixe em branco para escutar em todos os IPs) · Porta de Escuta · O número da porta para o painel web. (deve ser uma porta não usada) · Caminho URI · O caminho URI para o painel web. (começa com ‘/‘ e termina com ‘/‘) · Caminho da Chave Privada · O caminho do arquivo de chave privada para o painel web. (começa com ‘/‘) · Caminho da Chave Pública · O caminho do arquivo de chave pública para o painel web. (começa com ‘/‘) · Modelo de Observação & Caractere de Separação · Exemplo de Observação · Duração da Sessão · A duração pela qual você pode permanecer logado. (unidade: minuto) · Fuso Horário · As tarefas agendadas serão executadas com base nesse fuso horário. · Notificação de Limite de Tráfego · Receba notificações sobre o limite de tráfego ao atingir esse limite. (unidade: GB) · Geral · Senha

</details>

<a id="panel-template-107"></a>
<details>
<summary>settings/panel/security.html</summary>

[web/html/settings/panel/security.html](web/html/settings/panel/security.html)

Confirmar · Senha Atual · Nova Senha · Novo Nome de Usuário · Nome de Usuário Atual · Credenciais de administrador · Autenticação de dois fatores · Ativar 2FA · Adiciona uma camada extra de autenticação para mais segurança.

</details>

<a id="panel-template-108"></a>
<details>
<summary>settings/panel/service.html</summary>

[web/html/settings/panel/service.html](web/html/settings/panel/service.html)

Em execução · Parado · Aplicar · Atualização automática · Iniciar na inicialização · Habilite o serviço para que o painel seja iniciado automaticamente após uma reinicialização. · instalado · Status do serviço · Saída ao vivo do status do systemctl e do diário da unidade. · Carregar padrão · Nome do serviço · O nome da unidade systemd do painel (sem .service). Padrão: vpn-ui. · Nenhum status ainda. · Este host não possui systemctl (não é um sistema systemd), portanto, o serviço não pode ser gerenciado aqui. · na inicialização · Execute agora · Inicie o serviço imediatamente. Se o painel estiver sendo executado manualmente na mesma porta, interrompa a instância primeiro (ou reinicie) para que o serviço possa assumir o controle. · Status · Estado atual da unidade. · Arquivo da unidade de serviço · A unidade systemd gravada em /etc/systemd/system/&lt;name&gt;.service. Edite se precisar de opções personalizadas e aplique. · Serviço Systemd

</details>

<a id="panel-template-109"></a>
<details>
<summary>settings/panel/ssl.html</summary>

[web/html/settings/panel/ssl.html](web/html/settings/panel/ssl.html)

Cancelar · Esses serviços leem o certificado apenas ao iniciar, então só assumem um novo reiniciando. Desligado, eles seguem servindo o certificado anterior até reiniciarem por conta própria. · Antes de gastar uma tentativa · Token de API da Cloudflare · Precisa de Zone:DNS:Edit nesta zona e Zone:Zone:Read. Ele é passado ao acme.sh pelo ambiente, nunca é gravado em uma configuração e nunca volta para esta página. · (apenas o final, sem emissor) · Renovação automática · Emitido por · Validade restante · Nome · Apelido · Copiar · Excluir este certificado · Gerenciado fora deste painel · Obter SSL · Digite o endereço que as pessoas usam para acessar este servidor. Nós descobrimos como comprovar que ele é seu e avisamos antes de contatar a Let's Encrypt. · Padrão · Que tipo de chave o próximo certificado vai carregar. Isso é definido na emissão do certificado e não pode ser mudado depois sem obter um novo. · A chave privada não corresponde a este certificado · Uma renovação mantém aquilo com que o certificado foi emitido, então isso só afeta certificados novos. · Seu próprio rótulo para este certificado. Ele aparece ao lado dos nomes que o certificado cobre, nunca no lugar deles. · Este servidor é acessado por HTTP sem criptografia, então os navegadores avisam. Digite o endereço usado para acessá-lo e vamos obter um certificado gratuito da Let's Encrypt. · Ainda não há certificado · Renovar · Autoassinado · Certificado de teste, ninguém confia nele · Painel · Assinaturas · Ele cobre apenas um nível: app.example.com é coberto, api.app.example.com não. · Um curinga só pode ser comprovado por um registro DNS, então ele precisa de um token de API da Cloudflare. Não há como fazer isso pela porta 80. · Sobre certificados curinga · O token precisa de Zone:DNS:Edit nesta zona e Zone:Zone:Read, e a zona tem que estar ativa na Cloudflare, ou seja, com os nameservers apontando para lá.

</details>

<a id="panel-template-110"></a>
<details>
<summary>settings/panel/subscription/general.html</summary>

[web/html/settings/panel/subscription/general.html](web/html/settings/panel/subscription/general.html)

Assinatura Clash/Mihomo · Habilite assinaturas diretas Clash e Mihomo YAML. · Assinatura JSON · Certificados · Informação · Intervalos · Anúncio · O texto do anúncio exibido no cliente VPN · Caminho da Chave Pública · O caminho do arquivo de chave pública para o serviço de assinatura. (começa com ‘/‘) · Domínio de Escuta · O nome de domínio para o serviço de assinatura. (deixe em branco para escutar em todos os domínios e IPs) · Ativar Serviço de Assinatura · Ativa o serviço de assinatura. · Ativar roteamento · Configuração global para habilitar o roteamento no cliente VPN. (Apenas para Happ) · Codificar · O conteúdo retornado pelo serviço de assinatura será codificado em Base64. · Ativar/Desativar o endpoint de assinatura JSON de forma independente. · Caminho da Chave Privada · O caminho do arquivo de chave privada para o serviço de assinatura. (começa com ‘/‘) · IP de Escuta · O endereço IP para o serviço de assinatura. (deixe em branco para escutar em todos os IPs) · Caminho URI · O caminho URI para o serviço de assinatura. (começa com ‘/‘ e termina com ‘/‘) · Porta de Escuta · O número da porta para o serviço de assinatura. (deve ser uma porta não usada) · URL de Perfil · Um link para o seu site exibido no cliente VPN · Regras de roteamento · Regras de roteamento globais para o cliente VPN. (Apenas para Happ) · Mostrar Informações de Uso · O tráfego restante e a data serão exibidos nos aplicativos de cliente. · URL de Suporte · Link de suporte técnico exibido no cliente VPN · Título da Assinatura · Título exibido no cliente VPN · URI de Proxy Reverso · O caminho URI da URL de assinatura para uso por trás de proxies. · Intervalos de Atualização · Os intervalos de atualização da URL de assinatura nos aplicativos de cliente. (unidade: hora) · Avançado · Básico · Geral

</details>

<a id="panel-template-111"></a>
<details>
<summary>settings/panel/subscription/json.html</summary>

[web/html/settings/panel/subscription/json.html](web/html/settings/panel/subscription/json.html)

Tipo · Intervalo · Adicionar ruído · Simultaneidade · Atraso (ms) · Comprimento · Ruídos · Pacote · Pacotes · Remover · Simultaneidade xudp · Conexão Direta · Estabelece conexões diretamente com domínios ou intervalos de IP de um país específico. · Fragmentação · Ativa a fragmentação para o pacote TLS hello. · Configurações de Fragmentação · Mux · Transmitir múltiplos fluxos de dados independentes dentro de um fluxo de dados estabelecido. · Configurações de Mux · Ativar Noises. · Caminho URI · O caminho URI para o serviço de assinatura. (começa com ‘/‘ e termina com ‘/‘) · URI de Proxy Reverso · O caminho URI da URL de assinatura para uso por trás de proxies. · Domínios Diretos · IPs Diretos · Geral

</details>

<a id="panel-template-112"></a>
<details>
<summary>settings/panel/subscription/subpage.html</summary>

[web/html/settings/panel/subscription/subpage.html](web/html/settings/panel/subscription/subpage.html)

Copiar · Velocidade reduzida ativa · Download após o limite · Limite ainda não atingido · Limite de tráfego · Uso justo · Upload após o limite · Servidor · Última vez online · Configurações do Painel · Downloads de apps da assinatura · Credenciais · Dados de conexão VPN nativa · Renovação automática · Limite de renovações automáticas · Renovações utilizadas · Duração do pacote (dias) · Porta · Idioma · Assinatura · Senha · Restante · Ativo · Arquivos de configuração · Baixado · Validade · Inativo · Sem validade · Status · ID da assinatura · Informações da assinatura · Cota total · Ilimitado · Enviado · Uso · Nome de Usuário

</details>

<a id="panel-template-113"></a>
<details>
<summary>settings/panel/telegram.html</summary>

[web/html/settings/panel/telegram.html](web/html/settings/panel/telegram.html)

Relatórios de entrega de mensagens · Gerar link do Telegram · Enviar mensagens em massa · Enviar mensagens individuais · Permissões · Notificações · Proxy e Servidor · API Server do Telegram · O servidor API do Telegram a ser usado. Deixe em branco para usar o servidor padrão. · Ativar Bot do Telegram · Ativa o bot do Telegram. · Idioma do Bot do Telegram · ID de Chat do Administrador · O(s) ID(s) de Chat do Administrador no Telegram. (separado por vírgulas)(obtenha aqui @userinfobot) ou (use o comando '/id' no bot) · Hora da Notificação · O horário de notificação do bot do Telegram configurado para relatórios periódicos. (use o formato de tempo do crontab) · Saída do Xray · Proxy SOCKS · Conecte-se ao Telegram por um proxy SOCKS5 ou pela saída selecionada do Xray. Reinicie o painel após salvar. · Configuração avançada do crontab · Diariamente à meia-noite · Definir horário diário (fuso horário do painel) · A cada hora · Dia 1 de cada mês à meia-noite · A cada 6 horas · A cada 12 horas · Todo domingo à meia-noite · Token do Telegram · O token do bot do Telegram obtido de '@BotFather'. · Anúncio da marca · Nome da marca · Aviso de validade restante (dias) · Backup do Banco de Dados · Enviar arquivo de backup do banco de dados junto com o relatório. · Notificação de Carga da CPU · Receba notificações se a carga da CPU ultrapassar esse limite. (unidade: %) · Notificação de Login · Receba notificações sobre o nome de usuário, endereço IP e horário sempre que alguém tentar fazer login no seu painel web. · Aviso de tráfego restante (GB) · Contatar suporte · Nome de usuário do Telegram para contato dos clientes. Deixe em branco para ocultá-lo nas mensagens. · Geral

</details>

<a id="panel-template-114"></a>
<details>
<summary>settings/xray/advanced.html</summary>

[web/html/settings/xray/advanced.html](web/html/settings/xray/advanced.html)

Entrada · Saídas · Regras de Roteamento · Modelo de Configuração Avançada do Xray · O arquivo final de configuração do Xray será gerado com base neste modelo. · Todos · Configuração final do nó · Configuração em execução, incluindo as entradas do nó, somente para leitura. Edite os ajustes pelo modelo e pelos formulários de entradas. · O arquivo de execução está indisponível ou excede o limite de exibição. Atualize o agente do nó e recarregue após iniciar o Xray.

</details>

<a id="panel-template-115"></a>
<details>
<summary>settings/xray/balancers.html</summary>

[web/html/settings/xray/balancers.html](web/html/settings/xray/balancers.html)

Confirmar · Excluir · Editar · Nenhum balanceador adicionado. · Observatório de Explosão · Menor Carga · Menos ping · Observatório · Aleatório · Rodada Robin · Adicionar Balanceador · Failover · Failover do gateway · Redefinir

</details>

<a id="panel-template-116"></a>
<details>
<summary>settings/xray/basics.html</summary>

[web/html/settings/xray/basics.html](web/html/settings/xray/basics.html)

Vazio · Redefinir para Padrão · Estratégia do Protocolo Freedom · Definir a estratégia de saída para a rede no Protocolo Freedom. · Estratégia Geral de Roteamento · Definir a estratégia geral de roteamento de tráfego para resolver todas as solicitações. · Bloquear Protocolo BitTorrent · Log de Acesso · O caminho do arquivo para o log de acesso. O valor especial 'none' desativa os logs de acesso. · Roteamento Básico · Essas opções bloqueiam tráfego com base em protocolos e sites específicos solicitados. · Essas opções bloquearão o tráfego com base no país solicitado. · Bloquear Domínios · Bloquear IPs · Uma conexão direta garante que o tráfego específico não seja roteado por outro servidor. · Domínios Diretos · IPs Diretos · Log DNS · Se ativar logs de consulta DNS · Log de Erros · O caminho do arquivo para o log de erros. O valor especial 'none' desativa os logs de erro. · Geral · Essas opções determinam ajustes gerais. · Roteamento IPv4 · Essas opções roteam o tráfego para um destino específico via IPv4. · Registro · Os logs podem afetar a eficiência do servidor. É recomendável habilitá-los com sabedoria apenas se necessário. · Nível de Log · O nível de log para erros, indicando a informação que precisa ser registrada. · Mascarar Endereço · Máscara de endereço IP, quando ativado, substitui automaticamente o endereço IP que aparece no log. · Roteamento NordVPN · NordVPN · URL de teste de outbound · URL usada ao testar conectividade do outbound · Estatísticas · Estatísticas de Download de Entrada · Habilita a coleta de estatísticas para o tráfego de download de todos os proxies de entrada. · Estatísticas de Upload de Entrada · Habilita a coleta de estatísticas para o tráfego de upload de todos os proxies de entrada. · Estatísticas de Download de Saída · Habilita a coleta de estatísticas para o tráfego de download de todos os proxies de saída. · Bloqueado porque a saída de um túnel VPN está ativa: os túneis precisam desses contadores, portanto, o painel habilita ambos na configuração que cria. Os contadores são globais, portanto, 'diretos' e todas as saídas escritas à mão também são contadas. Exclua os túneis para recuperar essa configuração. · Estatísticas de Upload de Saída · Habilita a coleta de estatísticas para o tráfego de upload de todos os proxies de saída. · Roteamento WARP · Essas opções roteam o tráfego para um destino específico via WARP.

</details>

<a id="panel-template-117"></a>
<details>
<summary>settings/xray/dns.html</summary>

[web/html/settings/xray/dns.html](web/html/settings/xray/dns.html)

Confirmar · Excluir · Editar · Nenhum servidor DNS adicionado. · Nenhum servidor Fake DNS adicionado. · Adicionar Servidor · IP do Cliente · Usado para notificar o servidor sobre a localização IP especificada durante consultas DNS · Desativar cache · Desativa o cache de DNS · Desativar Fallback · Desativa consultas DNS de fallback · Desativar Fallback Se Corresponder · Desativa consultas DNS de fallback quando a lista de domínios correspondentes do servidor DNS é atingida · Ativar DNS · Ativar o servidor DNS integrado · Habilitar Consulta Paralela · Habilitar consultas DNS paralelas para múltiplos servidores para resolução mais rápida · Estratégia de Consulta · Estratégia geral para resolver nomes de domínio · Tag de Entrada DNS · Esta tag estará disponível como uma tag de Entrada nas regras de roteamento. · Usar Hosts do sistema · Usar o arquivo hosts de um sistema instalado · Adicionar Fake DNS · Geral · Redefinir

</details>

<a id="panel-template-118"></a>
<details>
<summary>settings/xray/outbounds.html</summary>

[web/html/settings/xray/outbounds.html](web/html/settings/xray/outbounds.html)

Cancelar · Confirmar · Excluir · Editar · Falhou · Redefinir Tráfego · Tem certeza de que deseja redefinir o tráfego? · Saídas · Adicionar Saída · NordVPN · Testar · Não existe nenhum valor de tráfego para esta saída: as opções Estatísticas de upload e download de saída na guia Básico estão desativadas, portanto, o núcleo não está contando bytes de saída. Esta não é uma medida de zero. · Baixo · Cima · Primeiro · Redefinir

</details>

<a id="panel-template-119"></a>
<details>
<summary>settings/xray/reverse.html</summary>

[web/html/settings/xray/reverse.html](web/html/settings/xray/reverse.html)

Confirmar · Excluir · Editar · Nenhum proxy reverso adicionado. · Adicionar Reverso · Redefinir

</details>

<a id="panel-template-120"></a>
<details>
<summary>settings/xray/routing.html</summary>

[web/html/settings/xray/routing.html](web/html/settings/xray/routing.html)

Excluir · Editar · Rede · Porta · Etiqueta do balanceador · Fonte IP · Porta de origem · Rota VLESS · Domínio · Adicionar Regra · Baixo · Primeiro · Último · Cima · Protocolo

</details>

<a id="panel-template-121"></a>
<details>
<summary>settings.html</summary>

[web/html/settings.html](web/html/settings.html)

Cancelar · Copiado · Carregando... · Configurações do Painel · Ocultar registro de etapas · Mostrar registro de etapas · Bot do Telegram · Toda alteração feita aqui precisa ser salva. Reinicie o painel para aplicar as alterações. · Geral · Reiniciar Painel · Tem certeza de que deseja reiniciar o painel? Se não conseguir acessar o painel após reiniciar, consulte os logs do painel no servidor. · Salvar · Insira o código do aplicativo para alterar as credenciais do administrador. · Alterar credenciais · Desativar autenticação de dois fatores · Digite o código do aplicativo para remover a autenticação de dois fatores. · Ativar autenticação de dois fatores · Autenticação · Serviço Systemd · Reiniciar também, derrubando todo mundo em: · +{n} outros nomes · Progresso · Excluir o certificado {name} e todas as versões guardadas nele? Isso não pode ser desfeito. · Remove-o e todas as versões guardadas. É recusado enquanto algo ainda o servir. · Expirado · Obter SSL · Expira em {days} dias · Expira hoje · Expira amanhã · Válido por mais {days} dias · A Let's Encrypt permite 5 certificados a cada 7 dias para este mesmo conjunto exato de nomes, e uma tentativa malsucedida também conta. · Menor e mais rápida que RSA. Todo cliente atual lida com ela; os muito antigos podem não lidar. · Uma curva maior que a P-256. Mais lenta e com suporte em menos clientes. · Funciona com tudo, inclusive com os clientes antigos do Windows que usam SSTP e IKEv2. Escolha esta opção a menos que tenha um motivo para não escolher. · A mesma compatibilidade do RSA 2048, com handshakes mais lentos e nenhum ganho prático de segurança hoje. · Algoritmo da chave · O que aconteceu · Nome de host ou endereço IP · Adicionar um apelido · Alterar o apelido · Qualquer coisa que ajude você a reconhecê-lo · Apelido · Renovar · Uma renovação é coordenada com a Let's Encrypt e fica isenta de todos os limites, portanto não custa nada. · Renovar agora · Substitui o certificado pelo mesmo método com que ele foi emitido na primeira vez, então não há nada a escolher de novo. · Concluído · Não deu certo · Obtendo seu certificado · Renovando seu certificado · Mostrar o log · Ainda não há nada no log · Preparando o cliente de certificados · Verificando quantos certificados restam nesta semana · Verificando o token da Cloudflare · Verificando o relógio deste servidor · Pedindo o certificado à Let's Encrypt · Verificando do que este servidor precisa · Olhando o certificado que você já tem · Verificando as tentativas recentes · Gravando o certificado no disco · Verificando se a porta 80 está livre · Verificando se {name} aponta para este servidor · Verificando os nomes que você pediu · Painel · Assinaturas · O novo certificado já está sendo servido. · Parar de servir este certificado em {target}? · Esse serviço volta a HTTP sem criptografia após a próxima reinicialização e os navegadores vão avisar. Nada é desconectado agora. · Adicionar {apex} também · O próprio {apex} NÃO é coberto. Um curinga corresponde a um único rótulo, então ele cobre app.{apex}, mas não {apex}. · {apex} também está na lista, então tanto o nome puro quanto os subdomínios estão cobertos. · Gerenciador SSL · Assinatura · Algumas configurações estão vulneráveis a ataques. Recomenda-se reforçar os protocolos de segurança para evitar possíveis violações. · A porta padrão do painel é vulnerável. Configure uma porta aleatória ou específica. · O caminho URI padrão do painel não é seguro. Configure um caminho URI complexo. · O painel não possui uma conexão segura. Instale o certificado TLS para proteção de dados. · O caminho URI JSON de inscrição padrão não é seguro. Configure um caminho URI complexo. · O caminho URI padrão de inscrição não é seguro. Configure um caminho URI complexo. · Alerta de Segurança · Certo · Dispositivos confiáveis

</details>

<a id="panel-template-122"></a>
<details>
<summary>xray.html</summary>

[web/html/xray.html](web/html/xray.html)

Carregando... · Configurações Xray · Atualizar · Cliente · Rede · Porta · Tráfego · (personalizado) · Ocorreu um erro ao executar o Xray · Todos os anúncios · IPs privados · Rota VLESS · Configuração do núcleo · Ainda não existe nenhum arquivo de entrada ou de configuração para este núcleo. Crie uma entrada primeiro. · desconectado/desativado · Aguardando o nó receber a solicitação · Nós e localizações · Toda alteração feita aqui precisa ser salva. Reinicie o painel para aplicar as alterações. · Balanceadores · Saídas · Regras de Roteamento · Avançado · Adicionar Balanceador · Seletores · Estratégia · Editar Balanceador · Remova esta saída do gateway antes de excluí-la. · Etiqueta · Básico · Adicionar Servidor · Modelos DNS · Domínios · Editar Servidor · IPs Esperadas · Adicionar Fake DNS · Editar Fake DNS · Sub-rede do Pool de IP · Tamanho do Pool · Adicionar Saída · Adicionar Reverso · Endereço · Domínio · Editar Saída · Editar Reverso · Reverso · Testar · Falha ao testar saída · Teste falhou · Resultado do teste · Teste bem-sucedido · Não contado · Tipo · Reiniciar Xray · Adicionar Regra · Balanceador · Destino · Editar Regra · Entrada · Informações · Saída · Fonte · Salvar · Protocolo · Não mostrar novamente · Esta conexão não é segura. Evite inserir informações confidenciais até que o TLS seja ativado para proteção de dados. · Alerta de Segurança · Algo deu errado · Certo

</details>

</details>
