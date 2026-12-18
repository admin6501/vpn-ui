# Panel option reference / مرجع گزینه‌های پنل

Start with the [panel guide](PANEL-GUIDE.md), [راهنمای فارسی](PANEL-GUIDE.fa.md)
or the [documentation index](INDEX.md).

This reference lists the translated labels and form bindings in the shipped
panel templates, including shared dialogs, protocol-specific and legacy forms.
Availability depends on permissions, protocol, location and configuration.
A form binding identifies a control in source and is not an API parameter.
Run `python3 scripts/panel-option-reference.py` to refresh this page.

این مرجع برچسب‌ها و فیلدهای فرم را بر اساس قالب‌های همین نسخه فهرست می‌کند.
دسترسی به گزینه‌ها به نقش، پروتکل، محل اجرا و تنظیمات بستگی دارد.

## Template index

- [activity.html](#template-1)
- [admins.html](#template-2)
- [client_activity.html](#template-3)
- [clients.html](#template-4)
- [common/client_audit.html](#template-5)
- [common/device_lock.html](#template-6)
- [common/page.html](#template-7)
- [component/aPersianDatepicker.html](#template-9)
- [component/aSidebar.html](#template-11)
- [component/aSubBlock.html](#template-12)
- [component/aTableSortable.html](#template-13)
- [component/aThemeSwitch.html](#template-14)
- [component/bulkOpsModal.html](#template-15)
- [component/clientActionIcons.html](#template-16)
- [component/clientActions.html](#template-17)
- [component/trusted_devices.html](#template-18)
- [core.html](#template-19)
- [form/client.html](#template-21)
- [form/inbound.html](#template-22)
- [form/inbound_legacy.html](#template-23)
- [form/outbound.html](#template-24)
- [form/protocol/anytls.html](#template-25)
- [form/protocol/awg.html](#template-26)
- [form/protocol/dokodemo.html](#template-27)
- [form/protocol/gre.html](#template-28)
- [form/protocol/http.html](#template-29)
- [form/protocol/hysteria.html](#template-30)
- [form/protocol/ikev2.html](#template-31)
- [form/protocol/l2tp.html](#template-32)
- [form/protocol/mtproto.html](#template-33)
- [form/protocol/naive.html](#template-34)
- [form/protocol/openconnect.html](#template-35)
- [form/protocol/openvpn.html](#template-36)
- [form/protocol/pptp.html](#template-37)
- [form/protocol/shadowsocks.html](#template-38)
- [form/protocol/socks.html](#template-39)
- [form/protocol/ssh.html](#template-40)
- [form/protocol/sstp.html](#template-41)
- [form/protocol/trojan.html](#template-42)
- [form/protocol/tuic.html](#template-43)
- [form/protocol/tun.html](#template-44)
- [form/protocol/vless.html](#template-45)
- [form/protocol/vmess.html](#template-46)
- [form/protocol/wgc.html](#template-47)
- [form/protocol/wireguard.html](#template-48)
- [form/protocol_legacy/awg.html](#template-49)
- [form/protocol_legacy/gre.html](#template-50)
- [form/protocol_legacy/ikev2.html](#template-51)
- [form/protocol_legacy/l2tp.html](#template-52)
- [form/protocol_legacy/mtproto.html](#template-53)
- [form/protocol_legacy/openconnect.html](#template-54)
- [form/protocol_legacy/openvpn.html](#template-55)
- [form/protocol_legacy/pptp.html](#template-56)
- [form/protocol_legacy/ssh.html](#template-57)
- [form/protocol_legacy/sstp.html](#template-58)
- [form/protocol_legacy/vless.html](#template-59)
- [form/protocol_legacy/wgc.html](#template-60)
- [form/reality_settings.html](#template-61)
- [form/sniffing.html](#template-62)
- [form/stream/external_proxy.html](#template-63)
- [form/stream/stream_finalmask.html](#template-64)
- [form/stream/stream_grpc.html](#template-65)
- [form/stream/stream_httpupgrade.html](#template-66)
- [form/stream/stream_hysteria.html](#template-67)
- [form/stream/stream_kcp.html](#template-68)
- [form/stream/stream_settings.html](#template-69)
- [form/stream/stream_sockopt.html](#template-70)
- [form/stream/stream_tcp.html](#template-71)
- [form/stream/stream_ws.html](#template-72)
- [form/stream/stream_xhttp.html](#template-73)
- [form/tls_settings.html](#template-74)
- [groups.html](#template-75)
- [inbounds.html](#template-76)
- [index.html](#template-77)
- [login.html](#template-78)
- [modals/account_info_modal.html](#template-79)
- [modals/admin_modal.html](#template-80)
- [modals/awg_config_modal.html](#template-81)
- [modals/client_bulk_modal.html](#template-82)
- [modals/client_membership_modal.html](#template-83)
- [modals/dns_presets_modal.html](#template-84)
- [modals/gre_config_modal.html](#template-85)
- [modals/inbound_info_modal.html](#template-86)
- [modals/inbound_modal.html](#template-87)
- [modals/membership_info_modal.html](#template-88)
- [modals/nord_modal.html](#template-89)
- [modals/prompt_modal.html](#template-90)
- [modals/qrcode_modal.html](#template-91)
- [modals/representative_role_modal.html](#template-92)
- [modals/reseller_modal.html](#template-93)
- [modals/ssh_config_modal.html](#template-94)
- [modals/text_modal.html](#template-95)
- [modals/two_factor_modal.html](#template-96)
- [modals/warp_modal.html](#template-97)
- [modals/warp_socks_modal.html](#template-98)
- [modals/wgc_config_modal.html](#template-99)
- [modals/xray_balancer_modal.html](#template-100)
- [modals/xray_dns_modal.html](#template-101)
- [modals/xray_fakedns_modal.html](#template-102)
- [modals/xray_outbound_modal.html](#template-103)
- [modals/xray_reverse_modal.html](#template-104)
- [modals/xray_rule_modal.html](#template-105)
- [nodes.html](#template-106)
- [resellers.html](#template-107)
- [security.html](#template-108)
- [settings/panel/general.html](#template-109)
- [settings/panel/security.html](#template-110)
- [settings/panel/service.html](#template-111)
- [settings/panel/ssl.html](#template-112)
- [settings/panel/subscription/general.html](#template-113)
- [settings/panel/subscription/json.html](#template-114)
- [settings/panel/subscription/subpage.html](#template-115)
- [settings/panel/telegram.html](#template-116)
- [settings/xray/advanced.html](#template-117)
- [settings/xray/balancers.html](#template-118)
- [settings/xray/basics.html](#template-119)
- [settings/xray/dns.html](#template-120)
- [settings/xray/outbounds.html](#template-121)
- [settings/xray/reverse.html](#template-122)
- [settings/xray/routing.html](#template-123)
- [settings.html](#template-124)
- [xray.html](#template-125)

<a id="template-1"></a>
## activity.html

[Source template](../web/html/activity.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| All | همه | `all` |
| Cancel | انصراف | `cancel` |
| Close | بستن | `close` |
| Create | ایجاد | `create` |
| Delete | حذف | `delete` |
| Disabled | غیرفعال | `disabled` |
| Edit | ویرایش | `edit` |
| No added balancers. | هیچ بالانسر اضافه نشده است. | `emptyBalancersDesc` |
| Enabled | فعال | `enabled` |
| Log In | ورود | `login` |
| Log Out | خروج | `logout` |
| App name | نام برنامه | `pages.activity.appName` |
| Automatically delete old activity logs | حذف خودکار لاگ‌های قدیمی فعالیت | `pages.activity.autoPurge` |
| Traffic blocked | ترافیک مسدود شد | `pages.activity.balancerBlocked` |
| Eligible | قابل انتخاب | `pages.activity.balancerEligible` |
| Last routed connection | آخرین اتصال مسیریابی‌شده | `pages.activity.balancerLastSelection` |
| No connections routed yet | هنوز اتصالی از این بالانسر عبور نکرده است | `pages.activity.balancerNoSelection` |
| Manual override | انتخاب دستی | `pages.activity.balancerOverride` |
| Preferred route | مسیر ترجیحی | `pages.activity.balancerPreferred` |
| Recently used | اخیراً استفاده شده | `pages.activity.balancerRecent` |
| Last selection unavailable | آخرین انتخاب در دسترس نیست | `pages.activity.balancerSelectionUnavailable` |
| Live balancer status unavailable | وضعیت زندهٔ بالانسر در دسترس نیست | `pages.activity.balancerUnavailable` |
| Changed by | انجام‌دهندهٔ تغییر | `pages.activity.changedBy` |
| Client owner | مالک کلاینت | `pages.activity.clientOwner` |
| Confirm payment | تأیید دریافت پرداخت | `pages.activity.confirmPayment` |
| Has the client paid for the latest change? | آیا پرداخت مربوط به آخرین تغییر این کلاینت را دریافت کرده‌اید؟ | `pages.activity.confirmPaymentPrompt` |
| Date and time | تاریخ و ساعت | `pages.activity.date` |
| Delete the matching activity records? | سابقه‌های مطابق با فیلتر حذف شوند؟ | `pages.activity.deleteHistoryPrompt` |
| Delete this month’s history | حذف لاگ این ماه | `pages.activity.deleteMonth` |
| Delete through (UTC) | حذف تا تاریخ (UTC) | `pages.activity.deleteThrough` |
| Download URL | لینک دانلود | `pages.activity.downloadURL` |
| Event | رویداد | `pages.activity.event` |
| Changed fields | فیلدهای تغییرکرده | `pages.activity.fields` |
| Active | فعال | `pages.activity.gatewayActive` |
| No outbound is currently reachable | هیچ اوت‌باندی در دسترس نیست | `pages.activity.gatewayNoRoute` |
| Refresh | تازه‌سازی | `pages.activity.gatewayRefresh` |
| Hide from my history | پنهان کردن از تاریخچهٔ من | `pages.activity.hideEvent` |
| Filter by account | فیلتر بر اساس حساب | `pages.activity.historyAccount` |
| The latest 60 entries and all entries from the past 24 hours are protected. | ۶۰ رویداد آخر و همهٔ رویدادهای ۲۴ ساعت گذشته از حذف محافظت می‌شوند. | `pages.activity.loginProtection` |
| Show low quota notices | نمایش اعلان حجم کم | `pages.activity.lowQuotaNotices` |
| Show upcoming expiry notices | نمایش اعلان نزدیک‌شدن به انقضا | `pages.activity.lowValidityNotices` |
| Month (UTC) | ماه (UTC) | `pages.activity.month` |
| My account | حساب من | `pages.activity.myAccount` |
| Next | بعدی | `pages.activity.next` |
| This entry is not hidden | این لاگ پنهان نیست | `pages.activity.noHiddenChange` |
| No payments awaiting confirmation | پرداختی در انتظار تأیید نیست | `pages.activity.noPendingPayments` |
| Operating system | سیستم‌عامل | `pages.activity.os` |
| Quota or validity extended | افزایش حجم یا اعتبار | `pages.activity.paymentExtension` |
| New clients, renewals, and quota or validity extensions stay pending until you confirm payment. | پس از ساخت کلاینت، تمدید یا افزایش حجم و اعتبار، یادآوری تا زمان تأیید دریافت پرداخت فعال می‌ماند. | `pages.activity.paymentReminderHelp` |
| Remind me about client payments | یادآوری پرداخت کلاینت‌های من | `pages.activity.paymentReminders` |
| Platform | پلتفرم | `pages.activity.platform` |
| Previous | قبلی | `pages.activity.previous` |
| Record client changes | ثبت تغییرات کلاینت‌ها | `pages.activity.recordChanges` |
| Remaining quota | حجم باقی‌مانده | `pages.activity.remainingQuota` |
| Show automatic renewal notifications | نمایش اعلان‌های تمدید خودکار | `pages.activity.renewalNotices` |
| Automatic renewals | تمدیدهای خودکار | `pages.activity.renewals` |
| Restore to history | بازگرداندن به تاریخچه | `pages.activity.restoreHiddenChange` |
| Keep logs for this many days | مدت نگهداری به روز | `pages.activity.retentionDays` |
| Allow this account to view its sign-in and sign-out history | اجازهٔ مشاهدهٔ سوابق ورود و خروج برای این حساب | `pages.activity.showOwnLoginHistory` |
| Recycle bin | زباله‌دان | `pages.activity.trash` |
| Set a new traffic quota and validity period when restoring a client. | هنگام بازگردانی کلاینت، حجم و مدت اعتبار جدید را تعیین کنید. | `pages.activity.trashClientNote` |
| My clients | کلاینت‌های من | `pages.activity.trashClients` |
| Delete permanently | حذف دائمی | `pages.activity.trashDelete` |
| Permanently delete this entry? | این مورد برای همیشه حذف شود؟ | `pages.activity.trashDeletePrompt` |
| Empty recycle bin | خالی‌کردن زباله‌دان | `pages.activity.trashEmpty` |
| Permanently delete all entries in this section? | همهٔ موارد این بخش برای همیشه حذف شوند؟ | `pages.activity.trashEmptyPrompt` |
| Administrators and representatives | مدیران و نمایندگان | `pages.activity.trashManagers` |
| Restore | بازگردانی | `pages.activity.trashRestore` |
| Unknown owner | مالک نامشخص | `pages.activity.unknownClientOwner` |
| Email | ایمیل | `pages.clients.email` |
| Expiry | انقضا | `pages.clients.expiry` |
| Expiry (days) | انقضا (روز) | `pages.clients.expiryDays` |
| Renew | تمدید | `pages.clients.renew` |
| Clients | کاربران | `pages.clients.title` |
| Total Flow | ترافیک کل | `pages.inbounds.totalFlow` |
| Fallback | بازگشت به عقب | `pages.interface.fallback` |
| Least Load | کمترین بار | `pages.interface.leastLoad` |
| Least Ping | حداقل پینگ | `pages.interface.leastPing` |
| Random | تصادفی | `pages.interface.random` |
| Round Robin | راند رابین | `pages.interface.roundRobin` |
| Days per GB | روز به ازای هر گیگابایت | `pages.resellers.daysPerGb` |
| Outbounds | خروجی‌ها | `pages.xray.Outbounds` |
| Failover | جابه‌جایی خودکار | `pages.xray.balancer.failover` |
| Gateway failover | جابه‌جایی گیت‌وی | `pages.xray.balancer.gateway` |
| Emergency outbounds | اوت‌باندهای اضطراری | `pages.xray.balancer.gatewayEmergency` |
| Master outbound | اوت‌باند اصلی | `pages.xray.balancer.gatewayMaster` |
| Ordered backup outbounds | اوت‌باندهای پشتیبان به‌ترتیب | `pages.xray.balancer.gatewaySlaves` |
| Save | ذخیره | `save` |
| Successfully | موفق | `success` |
| Unlimited | نامحدود | `unlimited` |
| Update | به‌روزرسانی | `update` |
| Username | نام‌کاربری | `username` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `autoPurge`
- `clientOwner`
- `date`
- `historyUserID`
- `item.name`
- `item.platform`
- `item.url`
- `loginAccountID`
- `month`
- `retentionDays`
- `scope`
- `trashRestore.days`
- `trashRestore.quota`
- `trashRestore.unit`
- `trashRestore.visible`

</details>

<a id="template-2"></a>
## admins.html

[Source template](../web/html/admins.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| All | همه | `all` |
| Cancel | انصراف | `cancel` |
| Confirm | تایید | `confirm` |
| Create | ایجاد | `create` |
| Delete | حذف | `delete` |
| Disabled | غیرفعال | `disabled` |
| Edit | ویرایش | `edit` |
| Enabled | فعال | `enabled` |
| Loading... | ...در حال بارگذاری | `loading` |
| Admins | ادمین‌ها | `menu.admins` |
| No data. | داده‌ای وجود ندارد. | `noData` |
| None | هیچ | `none` |
| Move this account and its clients to the recycle bin? Their settings, quotas and validity will be preserved. | این حساب و کلاینت‌هایش به زباله‌دان منتقل شوند؟ تنظیمات، حجم و اعتبار آن‌ها حفظ می‌شود. | `pages.activity.trashManagerPrompt` |
| Add Admin | افزودن ادمین | `pages.admins.add` |
| Custom permissions | مجوزهای اختصاصی | `pages.admins.customPermissions` |
| Delete Admin | حذف ادمین | `pages.admins.del` |
| Delete this admin? This cannot be undone. | این ادمین حذف شود؟ این کار قابل بازگشت نیست. | `pages.admins.deleteConfirm` |
| Edit Admin | ویرایش ادمین | `pages.admins.edit` |
| Nickname | نام مستعار | `pages.admins.nickname` |
| Panel owner | مالک اصلی پنل | `pages.admins.owner` |
| Permissions | دسترسی‌ها | `pages.admins.permissions` |
| Reassign Inbounds | واگذاری ورودی‌ها | `pages.admins.reassign` |
| Move every inbound owned by this admin to another admin. | همه ورودی‌های متعلق به این ادمین را به ادمین دیگری منتقل کنید. | `pages.admins.reassignDesc` |
| Assign the administrators to another role before deleting this role. | پیش از حذف نقش، ادمین‌های عضو را به نقش دیگری اختصاص دهید. | `pages.admins.roleAssigned` |
| Delete this administrator role? | این نقش ادمین حذف شود؟ | `pages.admins.roleDeleteConfirm` |
| Role name | نام نقش | `pages.admins.roleName` |
| Administrator roles | نقش‌های ادمین | `pages.admins.roles` |
| Super Admin | سوپر ادمین | `pages.admins.superAdmin` |
| All permission boxes are active. Ownership-protected operations remain owner-only. | همهٔ مجوزها فعال‌اند. عملیات محافظت‌شدهٔ مالکیت فقط برای مالک اصلی مجاز است. | `pages.admins.superAdminDesc` |
| Two-Factor Auth | احراز هویت دو مرحله‌ای | `pages.admins.twoFactor` |
| Username | نام‌کاربری | `pages.admins.username` |
| Groups | گروه‌ها | `pages.groups.title` |
| Status | وضعیت | `status` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `roleModal.name`
- `roleModal.permissions`
- `roleModal.visible`

</details>

<a id="template-3"></a>
## client_activity.html

[Source template](../web/html/client_activity.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Cancel | انصراف | `cancel` |
| Close | بستن | `close` |
| Delete | حذف | `delete` |
| Disabled | غیرفعال | `disabled` |
| Enabled | فعال | `enabled` |
| No data. | داده‌ای وجود ندارد. | `noData` |
| Offline | آفلاین | `offline` |
| Online | آنلاین | `online` |
| Client activity | فعالیت کاربران | `pages.activity.clientConnections` |
| Local connection activity from the past 30 days. Enable recording in the client’s settings. | فعالیت اتصال‌های محلی در ۳۰ روز گذشته. ثبت فعالیت را از تنظیمات همان کلاینت فعال کنید. | `pages.activity.connectionActivityHelp` |
| City | شهر | `pages.activity.connectionCity` |
| Connections | تعداد اتصال‌ها | `pages.activity.connectionCount` |
| First observed | اولین مشاهده | `pages.activity.connectionFirstSeen` |
| Last observed | آخرین مشاهده | `pages.activity.connectionLastSeen` |
| IP-based location is approximate. | موقعیت بر اساس IP تقریبی است. | `pages.activity.connectionLocationHelp` |
| Online IP lookup | استعلام آنلاین IP | `pages.activity.connectionOnlineGeo` |
| When enabled, public IP addresses missing location or operator data are sent to IPWhois over HTTPS when viewing client details. | با فعال شدن این گزینه، هنگام مشاهدهٔ جزئیات کلاینت، IPهای عمومی که اطلاعات موقعیت یا اپراتورشان در دسترس نیست از طریق HTTPS به IPWhois ارسال می‌شوند. | `pages.activity.connectionOnlineGeoHelp` |
| Province or region | استان یا منطقه | `pages.activity.connectionProvince` |
| IP and domain details | جزئیات IP و دامنه | `pages.activity.destinationHistory` |
| Refresh | تازه‌سازی | `pages.activity.gatewayRefresh` |
| Network operator | اپراتور شبکه | `pages.activity.networkOperator` |
| Next | بعدی | `pages.activity.next` |
| No client activity to display | فعالیتی برای نمایش وجود ندارد | `pages.activity.noClientConnections` |
| Observed window | بازهٔ مشاهده‌شده | `pages.activity.observedConnectionWindow` |
| Observed domains | دامنه‌های مشاهده‌شده | `pages.activity.observedDomains` |
| Observed IP addresses | آدرس‌های IP مشاهده‌شده | `pages.activity.observedIPs` |
| Previous | قبلی | `pages.activity.previous` |
| Delete all activity logs | حذف همهٔ لاگ‌های فعالیت | `pages.activity.purgeAllConnections` |
| Permanently delete all client activity logs you can access, including those outside the current search? | همهٔ لاگ‌های فعالیت در محدودهٔ دسترسی شما، از جمله موارد خارج از جستجوی فعلی، برای همیشه حذف شوند؟ | `pages.activity.purgeAllConnectionsPrompt` |
| Delete this client's logs | حذف لاگ‌های این کلاینت | `pages.activity.purgeClientConnections` |
| Permanently delete the selected activity logs for this client? | لاگ‌های فعالیت انتخاب‌شدهٔ این کلاینت برای همیشه حذف شوند؟ | `pages.activity.purgeClientConnectionsPrompt` |
| From (UTC) | از تاریخ (UTC) | `pages.activity.purgeDateFrom` |
| Through (UTC) | تا تاریخ (UTC) | `pages.activity.purgeDateThrough` |
| Leave both dates empty to delete the selected logs for all dates. The range includes both dates and uses the connection start time. | برای حذف نوع‌های انتخاب‌شده در همهٔ تاریخ‌ها، هر دو کادر را خالی بگذارید. بازه شامل هر دو تاریخ است و بر اساس زمان شروع اتصال محاسبه می‌شود. | `pages.activity.purgeDatesHelp` |
| Record connection activity | ثبت فعالیت اتصال | `pages.activity.recordClientConnections` |
| Duration | مدت اتصال | `pages.activity.sessionDuration` |
| Disconnected at | زمان آفلاین شدن | `pages.activity.sessionEnded` |
| Connection history | سابقهٔ اتصال | `pages.activity.sessionHistory` |
| Connected at | زمان آنلاین شدن | `pages.activity.sessionStarted` |
| Total usage | مصرف کل | `pages.activity.sessionTotal` |
| End time unknown | زمان قطع نامشخص | `pages.activity.unknownSessionEnd` |
| Auto-refresh | تازه‌سازی خودکار | `pages.inbounds.autoRefresh` |
| Interval | فاصله | `pages.inbounds.autoRefreshInterval` |
| Details | توضیحات | `pages.inbounds.details` |
| Download | دانلود | `pages.index.download` |
| Upload | آپلود | `pages.index.upload` |
| Minutes | دقیقه | `pages.xray.balancer.gatewayMinutes` |
| Seconds | ثانیه | `pages.xray.balancer.gatewaySeconds` |
| Search | جستجو | `search` |
| Something went wrong | مشکلی پیش آمد | `somethingWentWrong` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `detail.purge.details`
- `detail.purge.from`
- `detail.purge.sessions`
- `detail.purge.through`
- `refreshOptions[detail.tab].enabled`
- `refreshOptions[detail.tab].interval`
- `refreshOptions[detail.tab].unit`
- `search`

</details>

<a id="template-4"></a>
## clients.html

[Source template](../web/html/clients.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Cancel | انصراف | `cancel` |
| Comment | توضیحات | `comment` |
| Copied | کپی شد | `copied` |
| Copy | کپی | `copy` |
| Delete | حذف | `delete` |
| Ended | منقضی | `depleted` |
| Disabled | غیرفعال | `disabled` |
| Edit | ویرایش | `edit` |
| Enabled | فعال | `enabled` |
| Last Online | آخرین فعالیت | `lastOnline` |
| Loading... | ...در حال بارگذاری | `loading` |
| Clients | کاربران | `menu.clients` |
| Offline | آفلاین | `offline` |
| Online | آنلاین | `online` |
| Expired clients | کلاینت‌های منقضی‌شده | `pages.activity.expired` |
| Unknown owner | مالک نامشخص | `pages.activity.unknownClientOwner` |
| Add Bulk | انبوه‌سازی | `pages.client.bulk` |
| Change owner | تغییر مالک | `pages.client.changeOwner` |
| Default | پیش‌فرض | `pages.client.defaultOwner` |
| Start After First Use | شروع‌پس‌از‌اولین‌استفاده | `pages.client.delayedStart` |
| Freeze | مسدودکردن | `pages.client.freeze` |
| Frozen | مسدود | `pages.client.frozen` |
| Owner / reseller | مالک / نماینده | `pages.client.owner` |
| The account moves to the new owner’s list. Previous usage remains charged to the previous reseller. | کاربر پس از انتقال در فهرست مالک جدید نمایش داده می‌شود. مصرف قبلی برای نماینده قبلی محفوظ می‌ماند. | `pages.client.ownerDescription` |
| Change account owner | تغییر مالک کاربر | `pages.client.ownerTitle` |
| Unfreeze | رفع مسدودی | `pages.client.unfreeze` |
| Account Info | اطلاعات حساب | `pages.clients.accountInfo` |
| Add Client | کاربر جدید | `pages.clients.add` |
| Automatic renewal | تمدید خودکار | `pages.clients.autoRenew` |
| Renewals remaining | دفعات تمدید باقی‌مانده | `pages.clients.autoRenewRemaining` |
| days after first use | روز پس از اولین استفاده | `pages.clients.daysAfterFirstUse` |
| This client will be deleted from every inbound serving it: | این کاربر از تمام ورودی‌هایی که به او سرویس می‌دهند حذف می‌شود: | `pages.clients.deleteContent` |
| Delete Client | حذف کاربر | `pages.clients.deleteTitle` |
| Denser rows | ردیف‌های فشرده‌تر | `pages.clients.denser` |
| Email | ایمیل | `pages.clients.email` |
| Expiry | انقضا | `pages.clients.expiry` |
| Inbounds | ورودی‌ها | `pages.clients.inbounds` |
| Download / upload rate (~10 seconds) | نرخ دانلود و آپلود (حدود ۱۰ ثانیه) | `pages.clients.liveRate` |
| No inbounds | بدون ورودی | `pages.clients.noInbounds` |
| The account keeps its credentials, quota and usage history, but nothing serves it: it cannot connect until an inbound is ticked. | حساب اعتبارنامه‌ها، سهمیه و تاریخچه مصرفش را نگه می‌دارد، اما هیچ ورودی‌ای آن را سرو نمی‌کند: تا وقتی ورودی انتخاب نشود نمی‌تواند وصل شود. | `pages.clients.noInboundsHint` |
| pass | رمز | `pages.clients.passwordShort` |
| Protocol count | تعداد پروتکل | `pages.clients.protocolCount` |
| Quota | حجم کل | `pages.clients.quota` |
| Renew | تمدید | `pages.clients.renew` |
| Representative permissions and balance rules apply. For a days-per-GB package, renewal purchases the full package. | مجوزها و قواعد موجودی نماینده اعمال می‌شوند. در بسته‌های روز به‌ازای گیگ، تمدید هزینهٔ کل بسته را دارد. | `pages.clients.renewBalanceHint` |
| Package duration (days) | مدت بسته (روز) | `pages.clients.renewDays` |
| Reset upload and download, restart the package duration from now, and enable the client. Keep the quota, connection details and inbound access unchanged. Lifetime accounting is retained. | مصرف آپلود و دانلود صفر می‌شود، زمان بسته از همین لحظه شروع می‌شود و کلاینت فعال می‌شود. حجم بسته، اطلاعات اتصال و دسترسی اینباندها حفظ می‌شوند. سابقهٔ مصرف کل برای حسابداری باقی می‌ماند. | `pages.clients.renewHint` |
| The original duration is not recorded. Enter the package duration in days once; future renewals will reuse it. | مدت اصلی این بسته ثبت نشده است. تعداد روز بسته را یک بار وارد کنید؛ تمدیدهای بعدی همین مدت را استفاده می‌کنند. | `pages.clients.renewUnknown` |
| Roomier rows | ردیف‌های بازتر | `pages.clients.roomier` |
| Search by email, comment or inbound | جستجو بر اساس ایمیل، توضیحات یا ورودی | `pages.clients.searchPlaceholder` |
| selected | انتخاب‌شده | `pages.clients.selected` |
| Share link | لینک اشتراک | `pages.clients.shareLink` |
| link | لینک | `pages.clients.shareLinkShort` |
| shared | مشترک | `pages.clients.sharedUsage` |
| This figure includes usage whose source inbound was not recorded. That shared portion is already included in the account total. | بخشی از این عدد مصرفی است که ورودی آن ثبت نشده و بین چند ورودی مشترک نمایش داده می‌شود. این بخش در مصرف کل حساب لحاظ شده است. | `pages.clients.sharedUsageHint` |
| Sort by | مرتب‌سازی | `pages.clients.sortBy` |
| Days remaining (soonest first) | روزهای باقی‌مانده (کمترین اول) | `pages.clients.sortDays` |
| Name | نام | `pages.clients.sortName` |
| Newest client | جدیدترین کاربر | `pages.clients.sortNewest` |
| Oldest client | قدیمی‌ترین کاربر | `pages.clients.sortOldest` |
| Remaining traffic % (lowest first) | درصد حجم باقی‌مانده (کمترین اول) | `pages.clients.sortTraffic` |
| days | روز | `pages.clients.summaryDays` |
| Expired | منقضی شده | `pages.clients.summaryExpired` |
| Never | هرگز | `pages.clients.summaryNever` |
| Clients | کاربران | `pages.clients.title` |
| VPN username | نام کاربری VPN | `pages.clients.vpnUsername` |
| user | کاربر | `pages.clients.vpnUsernameShort` |
| All-time Traffic | کل ترافیک | `pages.inbounds.allTimeTraffic` |
| Auto-refresh | تازه‌سازی خودکار | `pages.inbounds.autoRefresh` |
| Interval | فاصله | `pages.inbounds.autoRefreshInterval` |
| Bulk Operations | عملیات گروهی | `pages.inbounds.bulkOperations` |
| Clear | پاک‌کردن | `pages.inbounds.clearSelection` |
| Delete Depleted Clients | حذف کاربران منقضی | `pages.inbounds.delDepletedClients` |
| Delete Depleted Clients | حذف کاربران منقضی | `pages.inbounds.delDepletedClientsTitle` |
| All panel clients | همهٔ کلاینت‌های پنل | `pages.inbounds.delExpiredAll` |
| My clients only | فقط کلاینت‌های خودم | `pages.inbounds.delExpiredOwn` |
| Delete expired clients in the selected scope? | کلاینت‌های منقضی در محدودهٔ انتخابی حذف شوند؟ | `pages.inbounds.delExpiredScopeConfirm` |
| Enabled | فعال | `pages.inbounds.enable` |
| Export PDF | خروجی PDF | `pages.inbounds.exportPdf` |
| Export TXT | خروجی TXT | `pages.inbounds.exportTxt` |
| Info | اطلاعات | `pages.inbounds.info` |
| Reset All Clients Traffic | ریست ترافیک کل کاربران | `pages.inbounds.resetAllClientTraffics` |
| Reset Traffic | ریست ترافیک | `pages.inbounds.resetTraffic` |
| Are you sure you want to reset traffic? | آیا مطمئن به ریست ترافیک هستید؟ | `pages.inbounds.resetTrafficContent` |
| Subscription | سابسکریپشن | `pages.settings.subSettings` |
| Password | رمزعبور | `password` |
| Reset | ریست | `reset` |
| Unlimited | نامحدود | `unlimited` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `expiredDelete.target`
- `expiredDelete.visible`
- `isRefreshEnabled`
- `ownerTransfer.ownerId`
- `ownerTransfer.visible`
- `refreshInterval`
- `renewal.days`
- `renewal.visible`
- `search`

</details>

<a id="template-5"></a>
## common/client_audit.html

[Source template](../web/html/common/client_audit.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Comment | توضیحات | `comment` |
| Disabled | غیرفعال | `disabled` |
| Enabled | فعال | `enable` |
| Enabled | فعال | `enabled` |
| Inbounds | ورودی‌ها | `menu.inbounds` |
| Client owner | مالک کلاینت | `pages.activity.clientOwner` |
| Credentials | اطلاعات احراز هویت | `pages.activity.credentials` |
| Groups | گروه‌ها | `pages.activity.groups` |
| Initial validity | اعتبار اولیه | `pages.activity.initialPeriod` |
| Initial quota | حجم اولیه | `pages.activity.initialQuota` |
| Limits | محدودیت‌ها | `pages.activity.limits` |
| Remaining quota | حجم باقی‌مانده | `pages.activity.remainingQuota` |
| Renewal period | مدت تمدید | `pages.activity.renewalPeriod` |
| Automatic renewals | تمدیدهای خودکار | `pages.activity.renewals` |
| Current usage reset to zero | مصرف دوره صفر شد | `pages.activity.usageCleared` |
| Start After First Use | شروع‌پس‌از‌اولین‌استفاده | `pages.client.delayedStart` |
| Frozen | مسدود | `pages.client.frozen` |
| Email | ایمیل | `pages.clients.email` |
| All-time Traffic | کل ترافیک | `pages.inbounds.allTimeTraffic` |
| Reset | ریست | `reset` |
| Status | وضعیت | `status` |
| Downloaded | دانلود | `subscription.downloaded` |
| Expiry | تاریخ پایان | `subscription.expiry` |
| No expiry | بدون انقضا | `subscription.noExpiry` |
| Total quota | حجم کلی | `subscription.totalQuota` |
| Uploaded | آپلود | `subscription.uploaded` |
| Unlimited | نامحدود | `unlimited` |
| Usage | استفاده | `usage` |


<a id="template-6"></a>
## common/device_lock.html

[Source template](../web/html/common/device_lock.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Log Out | خروج | `menu.logout` |
| Current Password | رمز‌عبور فعلی | `pages.settings.currentPassword` |
| Forgot your PIN? | PIN را فراموش کرده‌اید؟ | `trustedDevice.forgot` |
| Panel locked | پنل قفل است | `trustedDevice.locked` |
| Reset device PIN | بازنشانی PIN دستگاه | `trustedDevice.reset` |
| Unlock | باز کردن قفل | `trustedDevice.unlock` |
| Code | کد | `twoFactorCode` |


<a id="template-7"></a>
## common/page.html

[Source template](../web/html/common/page.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Close | بستن | `close` |
| Subscription app downloads | دانلود برنامه‌های اشتراک | `pages.activity.apps` |
| Balancer status | وضعیت بالانسرها | `pages.activity.balancers` |
| Client change history | لاگ تغییرات کلاینت‌ها | `pages.activity.changes` |
| Client activity | فعالیت کاربران | `pages.activity.clientConnections` |
| Expired clients | کلاینت‌های منقضی‌شده | `pages.activity.expired` |
| Login and logout history | لاگ ورود و خروج | `pages.activity.logins` |
| Clients below 1 GB | کلاینت‌های زیر ۱ گیگابایت | `pages.activity.lowQuota` |
| Clients expiring within 1 day | کلاینت‌ها با حداکثر ۱ روز اعتبار | `pages.activity.lowValidity` |
| Pending payments | پرداخت‌های در انتظار تأیید | `pages.activity.payments` |
| Automatic renewals | تمدیدهای خودکار | `pages.activity.renewals` |
| Activity | فعالیت‌ها | `pages.activity.title` |
| Recycle bin | زباله‌دان | `pages.activity.trash` |
| Lock panel | قفل پنل | `trustedDevice.lock` |


<a id="template-9"></a>
## component/aPersianDatepicker.html

[Source template](../web/html/component/aPersianDatepicker.html)

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `date`

</details>

<a id="template-11"></a>
## component/aSidebar.html

[Source template](../web/html/component/aSidebar.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Admins | ادمین‌ها | `menu.admins` |
| Clients | کاربران | `menu.clients` |
| Collapse sidebar | جمع کردن نوار کناری | `menu.collapse` |
| Core Settings | تنظیمات هسته | `menu.core` |
| Overview | نمای کلی | `menu.dashboard` |
| Expand sidebar | باز کردن نوار کناری | `menu.expand` |
| Inbounds | ورودی‌ها | `menu.inbounds` |
| Log Out | خروج | `menu.logout` |
| Main navigation | ناوبری اصلی | `menu.navigation` |
| Resellers | نماینده‌ها | `menu.resellers` |
| Panel Settings | تنظیمات پنل | `menu.settings` |
| Xray Configs | پیکربندی ایکس‌ری | `menu.xray` |
| Account security | امنیت حساب | `pages.accountSecurity.title` |
| Groups | گروه‌ها | `pages.groups.title` |
| Nodes / locations | نودها و لوکیشن‌ها | `pages.nodes.title` |
| Telegram Bot | ربات تلگرام | `pages.settings.TGBotSettings` |


<a id="template-12"></a>
## component/aSubBlock.html

[Source template](../web/html/component/aSubBlock.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Subscription | سابسکریپشن | `pages.settings.subSettings` |


<a id="template-13"></a>
## component/aTableSortable.html

[Source template](../web/html/component/aTableSortable.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Confirm | تایید | `confirm` |
| No data. | داده‌ای وجود ندارد. | `noData` |
| Reset | ریست | `reset` |


<a id="template-14"></a>
## component/aThemeSwitch.html

[Source template](../web/html/component/aThemeSwitch.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Dark | تیره | `menu.dark` |
| Theme | تم | `menu.theme` |
| Ultra Dark | فوق تیره | `menu.ultraDark` |


<a id="template-15"></a>
## component/bulkOpsModal.html

[Source template](../web/html/component/bulkOpsModal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Close | بستن | `close` |
| Select all | انتخاب همه | `pages.clients.selectAll` |
| Add to groups | افزودن به گروه‌ها | `pages.groups.addMembership` |
| Destination group | گروه مقصد | `pages.groups.destinationGroup` |
| Changes to a group apply to all its users. New inbounds must be added to a group before use. | تغییر اینباندهای گروه برای همهٔ کاربران آن اعمال می‌شود. اینباند جدید را پیش از استفاده به یک گروه اضافه کنید. | `pages.groups.hint` |
| Move group members | انتقال کاربران گروه | `pages.groups.moveMembers` |
| All users in the source group will move to the destination. Their other groups will be kept. | همهٔ کاربران گروه مبدأ به گروه مقصد منتقل می‌شوند و عضویتشان در گروه‌های دیگر حفظ می‌شود. | `pages.groups.moveMembersHint` |
| Remove from groups | حذف از گروه‌ها | `pages.groups.removeMembership` |
| Source group | گروه مبدأ | `pages.groups.sourceGroup` |
| Groups | گروه‌ها | `pages.groups.title` |
| Amount | مقدار | `pages.inbounds.amount` |
| Apply | اعمال | `pages.inbounds.apply` |
| Bulk Operations | عملیات گروهی | `pages.inbounds.bulkOperations` |
| Selected accounts | حساب‌های انتخاب‌شده | `pages.inbounds.bulkTargetCount` |
| days | روز | `pages.inbounds.days` |
| ETA | ETA | `pages.inbounds.eta` |
| An account can only be on one l2tp, pptp or ikev2 inbound at a time. Each of those authenticates through a shared daemon that does not name the inbound, so a second one would silently never be used. | هر حساب فقط می‌تواند روی یک ورودی l2tp، pptp یا ikev2 باشد. این پروتکل‌ها از یک سرویس مشترک احراز هویت می‌گیرند که نام ورودی را نمی‌فرستد، پس ورودی دوم هیچ‌وقت استفاده نمی‌شود. | `pages.inbounds.membershipSameProtocol` |
| Add days | افزودن روز | `pages.inbounds.opAddDays` |
| Add traffic | افزودن حجم | `pages.inbounds.opAddTraffic` |
| Delete | حذف | `pages.inbounds.opDelete` |
| Disable | غیرفعال‌کردن | `pages.inbounds.opDisable` |
| Enable | فعال‌کردن | `pages.inbounds.opEnable` |
| Freeze | مسدودکردن | `pages.inbounds.opFreeze` |
| Subtract days | کسر روز | `pages.inbounds.opSubDays` |
| Subtract traffic | کسر حجم | `pages.inbounds.opSubTraffic` |
| Unfreeze | رفع مسدودی | `pages.inbounds.opUnfreeze` |
| Operation | عملیات | `pages.inbounds.operation` |
| Skip disabled accounts | ردکردن حساب‌های غیرفعال | `pages.inbounds.skipDisabled` |
| Skip start-after-first-use accounts | ردکردن حساب‌های با شروع پس از اولین اتصال | `pages.inbounds.skipFirstUse` |
| Skip unlimited accounts | ردکردن حساب‌های نامحدود | `pages.inbounds.skipUnlimited` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `bulkOps.amount`
- `bulkOps.destinationGroupId`
- `bulkOps.inboundIds`
- `bulkOps.op`
- `bulkOps.skipDisabled`
- `bulkOps.skipFirstUse`
- `bulkOps.skipUnlimited`
- `bulkOps.sourceGroupId`
- `bulkOps.unit`

</details>

<a id="template-16"></a>
## component/clientActionIcons.html

[Source template](../web/html/component/clientActionIcons.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Cancel | انصراف | `cancel` |
| Delete | حذف | `delete` |
| More Information | اطلاعات بیشتر | `info` |
| Remove from this inbound | حذف از این ورودی | `pages.clients.removeFromInbound` |
| The account keeps working on every other inbound serving it. | این حساب روی بقیه ورودی‌هایی که به آن سرویس می‌دهند فعال می‌ماند. | `pages.clients.removeFromInboundContent` |
| Export PDF | خروجی PDF | `pages.inbounds.exportPdf` |
| Export TXT | خروجی TXT | `pages.inbounds.exportTxt` |
| AmneziaWG Config | پیکربندی AmneziaWG | `pages.interface.amneziawgConfig` |
| GRE Setup | راه اندازی GRE | `pages.interface.greSetup` |
| SSH Config | پیکربندی SSH | `pages.interface.sshConfig` |
| WireGuard Config | پیکربندی WireGuard | `pages.interface.wireguardConfig` |
| QR Code | QRکد | `qrCode` |


<a id="template-17"></a>
## component/clientActions.html

[Source template](../web/html/component/clientActions.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Cancel | انصراف | `cancel` |
| Confirm | تایید | `confirm` |
| Delete | حذف | `delete` |
| Offline | آفلاین | `offline` |
| Online | آنلاین | `online` |
| Freeze | مسدودکردن | `pages.client.freeze` |
| Unfreeze | رفع مسدودی | `pages.client.unfreeze` |
| Online, on one of this account's Xray inbounds. Xray does not report which one. | آنلاین، روی یکی از ورودی‌های Xray این حساب. Xray مشخص نمی‌کند کدام یک. | `pages.clients.onlineShared` |
| Affected | موارد تحت تأثیر | `pages.inbounds.bulkAffected` |
| Permanently delete %INBOUNDS% inbound(s) and %CLIENTS% account(s)? Deleting an inbound removes all of its accounts. This cannot be undone. | %INBOUNDS% ورودی و %CLIENTS% حساب برای همیشه حذف شود؟ حذف ورودی، تمام حساب‌های وابسته را حذف می‌کند. این عملیات قابل بازگشت نیست. | `pages.inbounds.bulkDeleteConfirm` |
| Bulk update applied. | Bulk update applied / skipped | `pages.inbounds.bulkDone` |
| Select at least one inbound. | حداقل یک ورودی انتخاب کنید. | `pages.inbounds.bulkMembershipNoInbound` |
| Bulk Operations | عملیات گروهی | `pages.inbounds.bulkOperations` |
| Skipped | موارد ردشده | `pages.inbounds.bulkSkipped` |
| Are you sure you want to delete all the depleted clients? | آیا مطمئن به حذف تمام کاربران منقضی‌شده ‌هستید؟ | `pages.inbounds.delDepletedClientsContent` |
| Delete Depleted Clients | حذف کاربران منقضی | `pages.inbounds.delDepletedClientsTitle` |
| Delete Client | حذف کاربر | `pages.inbounds.deleteClient` |
| Are you sure you want to delete client? | آیا مطمئن به حذف کاربر هستید؟ | `pages.inbounds.deleteClientContent` |
| No accounts selected | هیچ حسابی انتخاب نشده | `pages.inbounds.exportNoneSelected` |
| Served on %COUNT% inbounds | روی %COUNT% ورودی | `pages.inbounds.membershipOnInbounds` |
| An account can only be on one l2tp, pptp or ikev2 inbound at a time. Each of those authenticates through a shared daemon that does not name the inbound, so a second one would silently never be used. | هر حساب فقط می‌تواند روی یک ورودی l2tp، pptp یا ikev2 باشد. این پروتکل‌ها از یک سرویس مشترک احراز هویت می‌گیرند که نام ورودی را نمی‌فرستد، پس ورودی دوم هیچ‌وقت استفاده نمی‌شود. | `pages.inbounds.membershipSameProtocol` |
| Delete | حذف | `pages.inbounds.opDelete` |
| Are you sure you want to reset the traffic of all clients? | آیا مطمئن به ریست ترافیک تمام کاربران هستید؟ | `pages.inbounds.resetAllClientTrafficContent` |
| Reset All Clients Traffic | ریست ترافیک کل کاربران | `pages.inbounds.resetAllClientTrafficTitle` |
| Are you sure you want to reset the traffic of this inbound's clients? | آیا مطمئن به ریست ترافیک تمام کاربران این‌ ورودی هستید؟ | `pages.inbounds.resetInboundClientTrafficContent` |
| Reset Clients Traffic | ریست ترافیک کاربران | `pages.inbounds.resetInboundClientTrafficTitle` |
| Reset Traffic | ریست ترافیک | `pages.inbounds.resetTraffic` |
| Are you sure you want to reset traffic? | آیا مطمئن به ریست ترافیک هستید؟ | `pages.inbounds.resetTrafficContent` |
| Export failed | گرفتن خروجی ناموفق بود | `pages.interfaceExtra.exportFailed` |
| Available | در دسترس | `pages.resellers.available` |
| Accounts that will be processed | حساب‌هایی که پردازش می‌شوند | `pages.resellers.bulkPartial` |
| Not enough traffic for the whole batch. You are short | حجم کافی برای کل عملیات وجود ندارد. کمبود شما | `pages.resellers.bulkShort` |
| QR Code | QRکد | `qrCode` |
| Reset | ریست | `reset` |


<a id="template-18"></a>
## component/trusted_devices.html

[Source template](../web/html/component/trusted_devices.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Config saved | پیکربندی ذخیره شد | `pages.core.toasts.configSaved` |
| Current Password | رمز‌عبور فعلی | `pages.settings.currentPassword` |
| Save | ذخیره | `save` |
| Admin | ادمین | `trustedDevice.admin` |
| Allow users to turn off auto-lock | اجازه خاموش کردن قفل خودکار | `trustedDevice.allowOff` |
| Apply the trust duration to existing devices | اعمال مدت اعتبار روی دستگاه‌های قبلی | `trustedDevice.applyExisting` |
| Auto-lock after inactivity | قفل خودکار پس از عدم فعالیت | `trustedDevice.autoLock` |
| Change device PIN | تغییر PIN دستگاه | `trustedDevice.change` |
| Confirm PIN | تأیید PIN | `trustedDevice.confirmPIN` |
| This device | این دستگاه | `trustedDevice.current` |
| Days remaining | روزهای باقی‌مانده | `trustedDevice.daysLeft` |
| Enable trusted devices | فعال‌سازی دستگاه‌های مورد اعتماد | `trustedDevice.enable` |
| Trust this device | Trusted کردن این دستگاه | `trustedDevice.enroll` |
| This device is now trusted and its PIN is set. | این دستگاه با موفقیت Trusted شد و PIN امنیتی آن ثبت گردید. | `trustedDevice.enrolled` |
| Expired | منقضی | `trustedDevice.expired` |
| Trust expires | پایان اعتبار اعتماد | `trustedDevice.expiresAt` |
| First sign-in | اولین ورود | `trustedDevice.firstSeen` |
| Last activity | آخرین فعالیت | `trustedDevice.lastActive` |
| Maximum idle time (s) | حداکثر زمان عدم فعالیت (ثانیه) | `trustedDevice.maxSeconds` |
| Minimum idle time (s) | حداقل زمان عدم فعالیت (ثانیه) | `trustedDevice.minSeconds` |
| Minutes | دقیقه | `trustedDevice.minutes` |
| Turn off auto-lock | خاموش کردن قفل خودکار | `trustedDevice.noIdle` |
| Current PIN | PIN فعلی | `trustedDevice.oldPIN` |
| Panel owner | مالک پنل | `trustedDevice.owner` |
| Reseller | نماینده | `trustedDevice.reseller` |
| Reset device PIN | بازنشانی PIN دستگاه | `trustedDevice.reset` |
| Revoke device | لغو اعتماد دستگاه | `trustedDevice.revoke` |
| Revoke all for this account | لغو اعتماد همه دستگاه‌های این حساب | `trustedDevice.revokeAll` |
| Revoked | اعتماد لغو شده | `trustedDevice.revoked` |
| Search by account name or ID | جست‌وجو با نام یا شناسه حساب | `trustedDevice.search` |
| Seconds | ثانیه | `trustedDevice.seconds` |
| Trusted devices | دستگاه‌های مورد اعتماد | `trustedDevice.title` |
| Trust validity (days) | مدت اعتبار اعتماد (روز) | `trustedDevice.trustDays` |
| Trusted | مورد اعتماد | `trustedDevice.trusted` |
| Trusted since | زمان ثبت اعتماد | `trustedDevice.trustedAt` |
| Code | کد | `twoFactorCode` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `editing`
- `form.code`
- `form.confirm`
- `form.oldPin`
- `form.password`
- `form.pin`
- `idleValue`
- `policyDraft.allowNoIdle`
- `policyDraft.applyExisting`
- `policyDraft.days`
- `policyDraft.enabled`
- `policyDraft.maxSeconds`
- `policyDraft.minSeconds`
- `pref.idleOff`
- `search`

</details>

<a id="template-19"></a>
## core.html

[Source template](../web/html/core.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Cancel | انصراف | `cancel` |
| Close | بستن | `close` |
| Confirm | تایید | `confirm` |
| Download | دانلود | `download` |
| Loading... | ...در حال بارگذاری | `loading` |
| Core Settings | تنظیمات هسته | `menu.core` |
| absent | ناموجود | `pages.core.absent` |
| Add Core | افزودن هسته | `pages.core.addCore` |
| Already installed on this host. | قبلاً روی این سرور نصب شده است. | `pages.core.alreadyInstalled` |
| These cores are not installed on this host yet: | این هسته‌ها هنوز روی سرور نصب نشده‌اند: | `pages.core.availableCoresDesc` |
| More cores available | هسته‌های بیشتری در دسترس است | `pages.core.availableCoresTitle` |
| Backend | موتور اجرا | `pages.core.backend` |
| Built into VPN-UI | تعبیه‌شده در VPN-UI | `pages.core.builtinRuntime` |
| Check all | انتخاب همه | `pages.core.checkAll` |
| This file is generated. A bad edit stops the core and every client on it goes offline. | این فایل تولیدشده است. یک ویرایش نادرست هسته را متوقف می‌کند و همه کاربران آن قطع می‌شوند. | `pages.core.configDanger` |
| File | فایل | `pages.core.configFile` |
| The core did not come back up with this config. | هسته با این پیکربندی بالا نیامد. | `pages.core.configHealthBad` |
| The panel writes this file from your inbound settings. Saving an edit freezes it: inbounds and clients you add later will not appear in this file, and where the core reads its client list from it they will not be able to connect, until you reset to default. The panel checks what it can and puts the old text back if the core will not start, but a config that starts and then misbehaves is not something it can catch. | پنل این فایل را از تنظیمات ورودی‌ها می‌سازد. ذخیره هر ویرایشی این فایل را ثابت می‌کند: ورودی‌ها و کاربرانی که بعد از آن اضافه می‌کنید در این فایل نخواهند بود، و در هسته‌هایی که فهرست کاربران را از همین فایل می‌خوانند نمی‌توانند متصل شوند، تا زمانی که به حالت پیش‌فرض بازگردید. پنل تا جایی که بتواند بررسی می‌کند و اگر هسته بالا نیاید متن قبلی را برمی‌گرداند، اما پیکربندی‌ای که اجرا شود و بد کار کند قابل تشخیص نیست. | `pages.core.configIntro` |
| This core has no config file. Its state is kernel netlink, or it runs inside the panel binary. | این هسته فایل پیکربندی ندارد. وضعیت آن در کرنل (netlink) است یا داخل خود پنل اجرا می‌شود. | `pages.core.configNoFile` |
| This core has no inbound yet. Add an inbound for it first, then come back to edit its config. | این هسته هنوز ورودی‌ای ندارد. ابتدا یک ورودی برایش اضافه کنید، سپس برای ویرایش پیکربندی آن بازگردید. | `pages.core.configNoTargets` |
| Overridden | بازنویسی‌شده | `pages.core.configOverridden` |
| Reset to default | بازگشت به حالت پیش‌فرض | `pages.core.configReset` |
| Save and apply | ذخیره و اعمال | `pages.core.configSave` |
| Save this override, rewrite the file and restart the core now? | این بازنویسی ذخیره شود، فایل بازنویسی و هسته اکنون راه‌اندازی مجدد شود؟ | `pages.core.configSaveConfirm` |
| Advanced config editor | ویرایشگر پیشرفته پیکربندی | `pages.core.configTitle` |
| setup console | گزارش راه‌اندازی | `pages.core.consoleTitle` |
| Obfuscated WireGuard, built using DKMS | WireGuard با مبهم‌سازی ارتباط و ساخت با DKMS روی سرور | `pages.core.descawg` |
| Router tunnels with optional IPsec | تونل بین روترها با امکان استفاده از IPsec | `pages.core.descgre` |
| IKEv2/IPsec for native clients | اتصال IKEv2/IPsec برای کلاینت‌های داخلی | `pages.core.descikev2` |
| L2TP/IPsec dial-in for native clients | اتصال L2TP/IPsec با پشتیبانی کلاینت‌های داخلی سیستم‌عامل‌ها | `pages.core.descl2tp` |
| Telegram MTProto proxy | پراکسی MTProto تلگرام | `pages.core.descmtproto` |
| AnyConnect-compatible TLS VPN | اتصال TLS سازگار با AnyConnect | `pages.core.descopenconnect` |
| OpenVPN over TCP/UDP with .ovpn profiles | اتصال OpenVPN روی TCP و UDP با پروفایل .ovpn | `pages.core.descopenvpn` |
| Legacy PPTP for older clients | اتصال PPTP برای کلاینت‌های قدیمی | `pages.core.descpptp` |
| Built-in authentication service | سرویس داخلی احراز هویت | `pages.core.descradius` |
| SSH gateway built into the panel | درگاه SSH داخلی پنل | `pages.core.descssh` |
| SSTP over HTTPS | اتصال SSTP روی HTTPS | `pages.core.descsstp` |
| Kernel WireGuard | WireGuard در کرنل | `pages.core.descwgc` |
| Xray traffic routing engine | موتور مسیریابی ترافیک Xray | `pages.core.descxray` |
| disabled | غیرفعال | `pages.core.disabled` |
| Edit config | ویرایش پیکربندی | `pages.core.editConfig` |
| enabled | فعال | `pages.core.enabled` |
| Still used by %d inbound(s). Delete them first. | هنوز %d ورودی از آن استفاده می‌کند. ابتدا آن‌ها را حذف کنید. | `pages.core.hasInbounds` |
| Hide step log | پنهان‌کردن گزارش مرحله | `pages.core.hideLog` |
| Inbounds | ورودی‌ها | `pages.core.inbounds` |
| Initialize Setup | راه‌اندازی اولیه | `pages.core.initSetup` |
| Installed | نصب‌شده | `pages.core.installedTag` |
| IP forwarding | هدایت IP | `pages.core.ipForward` |
| iproute2 | iproute2 | `pages.core.iproute` |
| Kernel modules | ماژول‌های کرنل | `pages.core.kernelModules` |
| OS kernel | کرنل سیستم‌عامل | `pages.core.kernelRuntime` |
| Logs | گزارش‌ها | `pages.core.logs` |
| nftables | nftables | `pages.core.nftables` |
| No logs available yet. | هنوز گزارشی موجود نیست. | `pages.core.noLogs` |
| Install more cores on this host. Anything already installed keeps running untouched. | هسته‌های بیشتری نصب کنید. هسته‌های قبلی باقی می‌مانند. | `pages.core.pickerAddDesc` |
| Add cores | افزودن هسته‌ها | `pages.core.pickerAddTitle` |
| Nothing to show here. | موردی برای نمایش وجود ندارد. | `pages.core.pickerEmpty` |
| Install selected | نصب موارد انتخابی | `pages.core.pickerInstall` |
| Pick the VPN cores this server should run. Only what you choose is installed, and you can add or remove cores later at any time. Xray, RADIUS and SSH are built into the panel and are always available. | هسته‌های موردنیاز سرور را انتخاب کنید. تنها موارد انتخابی نصب می‌شوند و بعداً می‌توانید آن‌ها را اضافه یا حذف کنید. Xray، RADIUS و SSH همراه پنل هستند و همیشه در دسترس‌اند. | `pages.core.pickerSetupDesc` |
| Choose the cores to install | هسته‌های موردنظر برای نصب را انتخاب کنید | `pages.core.pickerSetupTitle` |
| Uninstall selected | حذف موارد انتخابی | `pages.core.pickerUninstall` |
| Remove cores from this host. Requirements shared with a core you keep (IPsec, for instance, is shared by L2TP and IKEv2) are left in place. A core with inbounds cannot be removed until they are deleted. | هسته‌ها را از سرور حذف کنید. نیازمندی‌های مشترک با هسته‌های باقی‌مانده، مانند IPsec مشترک L2TP و IKEv2، حفظ می‌شوند. ابتدا وضعیت ورودی‌های وابسته را مشخص کنید. | `pages.core.pickerUninstallDesc` |
| Uninstall cores | حذف هسته‌ها | `pages.core.pickerUninstallTitle` |
| present | موجود | `pages.core.present` |
| Load the required kernel modules and enable IP forwarding. Safe to run repeatedly. | ماژول‌های موردنیاز را بارگذاری و هدایت IP را فعال کنید. امکان اجرای دوباره وجود دارد. | `pages.core.provisionDesc` |
| Re-run Setup | اجرای دوباره راه‌اندازی | `pages.core.reRunSetup` |
| Reboot the server now? Every connection will drop for about a minute while it restarts. | سرور ریبوت شود؟ همه اتصال‌ها در زمان راه‌اندازی مجدد حدود یک دقیقه قطع می‌شوند. | `pages.core.rebootConfirm` |
| Details | جزئیات | `pages.core.rebootDetails` |
| Xray, OpenVPN, OpenConnect, SSTP and RADIUS are unaffected and keep running. L2TP and PPTP stay offline until you reboot. | Xray، OpenVPN، OpenConnect، SSTP و RADIUS به کار ادامه می‌دهند. L2TP و PPTP تا ریبوت سرور غیرفعال می‌مانند. | `pages.core.rebootImpact` |
| Later | بعداً | `pages.core.rebootLater` |
| Loads after reboot | ماژول‌های قابل بارگذاری پس از ریبوت | `pages.core.rebootModulesLabel` |
| Reboot now | ریبوت اکنون | `pages.core.rebootNow` |
| Installed package | بسته نصب‌شده | `pages.core.rebootPkgLabel` |
| Reboot required to finish setup | برای تکمیل راه‌اندازی سرور را ریبوت کنید | `pages.core.rebootTitle` |
| This kernel doesn't ship the PPP/L2TP modules that L2TP and PPTP need. Setup installed a kernel that does and set it as the boot default. Linux only loads brand-new modules from a fresh boot, so one reboot is required to finish. | کرنل فعلی ماژول‌های PPP/L2TP موردنیاز را ندارد. کرنل مناسب نصب و به‌عنوان پیش‌فرض بوت تنظیم شده است. برای بارگذاری ماژول‌های جدید، یک بار سرور را ریبوت کنید. | `pages.core.rebootWhat` |
| Server is rebooting | سرور در حال ریبوت است | `pages.core.rebooting` |
| The panel will be unreachable for about a minute, then come back automatically. This page will reconnect on its own. | پنل حدود یک دقیقه در دسترس نیست و سپس خودکار برمی‌گردد. این صفحه دوباره متصل می‌شود. | `pages.core.rebootingDesc` |
| Refresh | تازه‌سازی | `pages.core.refresh` |
| Restart | راه‌اندازی مجدد | `pages.core.restart` |
| Run Setup | اجرای راه‌اندازی | `pages.core.runSetup` |
| Setup complete | راه‌اندازی کامل شد | `pages.core.setupDone` |
| Setup finished with errors; review the failed steps | راه‌اندازی با خطا پایان یافت؛ مراحل ناموفق را بررسی کنید | `pages.core.setupFailed` |
| Before the VPN cores can run, the host needs a one-time setup. It is safe to run on any Linux distribution and can be repeated at any time. | برای اجرای هسته‌های VPN، سرور به راه‌اندازی اولیه نیاز دارد. در صورت نیاز می‌توانید آن را دوباره اجرا کنید. | `pages.core.setupNeededDesc` |
| VPN backend not set up yet | سرویس‌های VPN هنوز راه‌اندازی نشده‌اند | `pages.core.setupNeededTitle` |
| Setting up the VPN backend… | در حال راه‌اندازی سرویس‌های VPN… | `pages.core.setupRunning` |
| Shares host requirements with | نیازمندی‌های مشترک با | `pages.core.sharesWith` |
| Show step log | نمایش گزارش مرحله | `pages.core.showLog` |
| Error | خطا | `pages.core.stateError` |
| Idle (no inbounds) | آماده؛ بدون ورودی | `pages.core.stateIdle` |
| Not installed | نصب‌نشده | `pages.core.stateNotInstalled` |
| Running | در حال اجرا | `pages.core.stateRunning` |
| Stopped | متوقف | `pages.core.stateStopped` |
| Extract bundled daemons | استخراج سرویس‌های همراه پنل | `pages.core.stepDaemons` |
| Enable IP forwarding | فعال‌سازی هدایت IP | `pages.core.stepForward` |
| Set up IPsec (charon) | راه‌اندازی IPsec (charon) | `pages.core.stepIpsec` |
| Load kernel modules | بارگذاری ماژول‌های کرنل | `pages.core.stepModules` |
| Stop | توقف | `pages.core.stop` |
| Status and control of every backend core | وضعیت و مدیریت تمام هسته‌های سرویس | `pages.core.subtitle` |
| System / Provisioning | سیستم / راه‌اندازی | `pages.core.system` |
| Core Settings | تنظیمات هسته‌ها | `pages.core.title` |
| Uncheck all | لغو انتخاب همه | `pages.core.uncheckAll` |
| uninstall console | گزارش حذف | `pages.core.uninstallConsoleTitle` |
| Uninstall Core | حذف هسته | `pages.core.uninstallCore` |
| Cores removed | هسته‌ها حذف شدند | `pages.core.uninstallDone` |
| inbound(s) are served by the cores you are removing. Choose what to do with them: | ورودی به هسته‌های انتخاب‌شده وابسته است. نحوه رسیدگی به آن‌ها را انتخاب کنید: | `pages.core.uninstallInboundsBody` |
| Delete the inbounds too | حذف ورودی‌ها همراه هسته | `pages.core.uninstallInboundsDelete` |
| The inbounds and their clients are removed along with the core. | ورودی‌ها و کاربران آن‌ها همراه هسته حذف می‌شوند. | `pages.core.uninstallInboundsDeleteDesc` |
| Keep the inbounds | نگه‌داشتن ورودی‌ها | `pages.core.uninstallInboundsKeep` |
| They stay in the list but stop working until the core is installed again. | ورودی‌ها باقی می‌مانند، اما تا نصب دوباره هسته کار نمی‌کنند. | `pages.core.uninstallInboundsKeepDesc` |
| These cores still have inbounds | این هسته‌ها هنوز ورودی دارند | `pages.core.uninstallInboundsTitle` |
| Kept, because a core you still have needs it | به دلیل نیاز هسته‌های باقی‌مانده حفظ شد | `pages.core.uninstallKept` |
| Removing cores... | در حال حذف هسته‌ها… | `pages.core.uninstallRunning` |
| Version | نسخه | `pages.core.version` |
| Locked | قفل‌شده | `pages.index.coreLockedTag` |
| Live Log | لاگ زنده | `pages.index.liveLog` |
| This panel ships a pinned, patched Xray core bundled into the binary. Changing or updating the core version is not allowed. | هسته Xray اصلاح‌شده با نسخه ثابت همراه این پنل است. تغییر یا به‌روزرسانی مستقل نسخه هسته مجاز نیست. | `pages.index.xrayCoreLocked` |
| Restart All Cores | همه هسته ها را مجددا راه اندازی کنید | `pages.interface.restartAllCores` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `cfgIndex`
- `cfgVisible`
- `inboundChoice.mode`
- `inboundChoice.visible`
- `logsVisible`
- `pickerVisible`
- `provisionVisible`

</details>

<a id="template-21"></a>
## form/client.html

[Source template](../web/html/form/client.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Comment | توضیحات | `comment` |
| Host | آدرس | `host` |
| Start After First Use | شروع‌پس‌از‌اولین‌استفاده | `pages.client.delayedStart` |
| Duration | مدت زمان | `pages.client.expireDays` |
| Auto Renew | تمدید خودکار | `pages.client.renew` |
| Auto-renewal after expiration. (0 = disable)(unit: day) | تمدید خودکار پس‌از ‌انقضا. (0 = غیرفعال)(واحد: روز) | `pages.client.renewDesc` |
| Secret | مقدار محرمانه | `pages.clients.secret` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| IP Limit | محدودیت آی‌پی | `pages.inbounds.IPLimit` |
| Disables inbound if the count exceeds the set value. (0 = disable) | (اگر تعداد از مقدار تنظیم شده بیشتر شود، ورودی را غیرفعال می کند. (0 = غیرفعال | `pages.inbounds.IPLimitDesc` |
| IP Log | گزارش‌ها | `pages.inbounds.IPLimitlog` |
| The IPs history log. (to enable inbound after disabling, clear the log) | گزارش تاریخچه آی‌پی. برای فعال کردن ورودی پس از غیرفعال شدن، گزارش را پاک کنید | `pages.inbounds.IPLimitlogDesc` |
| Clear The Log | پاک کردن گزارش‌ها | `pages.inbounds.IPLimitlogclear` |
| Email | ایمیل | `pages.inbounds.email` |
| Please provide a unique email address. | باید یک ایمیل یکتا باشد | `pages.inbounds.emailDesc` |
| Enabled | فعال | `pages.inbounds.enable` |
| Duration | مدت زمان | `pages.inbounds.expireDate` |
| Leave blank to never expire | برای منقضی‌نشدن خالی‌بگذارید | `pages.inbounds.leaveBlankToNeverExpire` |
| = Unlimited. (unit: GB) | 0 = واحد: گیگابایت) نامحدود) | `pages.inbounds.meansNoLimit` |
| Port | پورت | `pages.inbounds.port` |
| Reset Traffic | ریست ترافیک | `pages.inbounds.resetTraffic` |
| To find your subscription URL, navigate to the 'Details'. Additionally, you can use the same name for several clients. | شما می‌توانید لینک سابسکربپشن خودرا در 'جزئیات' پیدا کنید، همچنین می‌توانید از همین نام برای چندین کاربر استفاده‌کنید | `pages.inbounds.subscriptionDesc` |
| Please provide Telegram Chat ID. (use '/id' command in the bot) or (@userinfobot) | لطفا شناسه گفتگوی تلگرام را وارد کنید. (از دستور '/id' در ربات استفاده کنید) یا (@userinfobot) | `pages.inbounds.telegramDesc` |
| Total Flow | ترافیک کل | `pages.inbounds.totalFlow` |
| Auth Password | رمز عبور تایید | `pages.interface.authPassword` |
| blank = dynamic address | خالی = آدرس پویا | `pages.interface.blankDynamicAddress` |
| Click To Get IPs | برای دریافت IP کلیک کنید | `pages.interface.clickToGetIPs` |
| Use a relay or CDN address in this account’s exported links. This changes the links, not the server listener. Leave disabled to use the server address. | استفاده از آدرس واسط یا CDN در لینک‌های خروجی این حساب. فقط لینک‌ها تغییر می‌کنند. برای استفاده از آدرس سرور، خاموش بگذارید. | `pages.interface.handOutLinksPointingAtARelayCDN` |
| label (optional), e.g. branch office | برچسب (اختیاری)، به عنوان مثال. شعبه | `pages.interface.labelOptionalEGBranchOffice` |
| MTProto Proxy | پروکسی MTProto | `pages.interface.mtprotoProxy` |
| Changing the username changes the authentication credentials. | با تغییر نام کاربری، اطلاعات احراز هویت تغییر می‌کند. | `pages.interface.settingOneOnAnExistingAccountRevokesIts` |
| Telegram ChatID | شناسهٔ چت تلگرام | `pages.interface.telegramChatID` |
| Update the configuration on every device after changing this username. | پس از تغییر نام کاربری، کانفیگ همهٔ دستگاه‌ها را به‌روز کنید. | `pages.interface.theAccountThenLogsInOnlyUnderThis` |
| Public IPv4 address of the customer router. Leave blank for a dynamic address on the shared tunnel. | IPv4 عمومی روتر کاربر. برای آدرس پویا روی تونل مشترک، خالی بگذارید. | `pages.interface.thePublicIPOfThisCustomerSRouter` |
| Optional NaiveProxy authentication username. Leave blank to use the account email. The username must be unique within this inbound. | نام کاربری اختیاری NaiveProxy. اگر خالی باشد، ایمیل حساب استفاده می‌شود. این نام باید در همین اینباند یکتا باشد. | `pages.interface.theUsernameHalfOfNaiveSBasicCredential` |
| Days per GB | روز به ازای هر گیگابایت | `pages.resellers.daysPerGb` |
| The smallest account this reseller may create. | کوچک‌ترین حسابی که این نماینده می‌تواند بسازد. | `pages.resellers.minCreateGbDesc` |
| Select date | انتخاب تاریخ | `pages.settings.datepickerPlaceholder` |
| Expired | منقضی شده | `pages.settings.ssl.expired` |
| Subscription | اشتراک | `pages.settings.ssl.tagSub` |
| Password | رمزعبور | `password` |
| Remark | نام | `remark` |
| Reset | ریست | `reset` |
| Security | امنیت | `security` |
| Usage | استفاده | `usage` |
| Username | نام‌کاربری | `username` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `client._expiryTime`
- `client._quotaAmount`
- `client.auth`
- `client.comment`
- `client.email`
- `client.enable`
- `client.id`
- `client.limitIp`
- `client.password`
- `client.quotaUnit`
- `client.reset`
- `client.secret`
- `client.security`
- `client.subId`
- `client.tgId`
- `client.username`
- `delayedExpireDays`
- `delayedStart`
- `row.dest`
- `row.port`
- `row.remark`

</details>

<a id="template-22"></a>
## form/inbound.html

[Source template](../web/html/form/inbound.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Enabled | فعال | `enable` |
| Listen IP | آی‌پی اتصال | `monitor` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| Access limits | محدودیت دسترسی | `pages.inboundForm.accessLimits` |
| Accounts | حساب‌ها | `pages.inboundForm.accounts` |
| Advertise a different host or port to clients than the one this listens on. | نمایش آدرس یا پورت دیگری به کاربران به‌جای محل اتصال واقعی این ورودی | `pages.inboundForm.advertiseADifferentHostOrPortTo` |
| Disabled | غیرفعال | `pages.inboundForm.disabled` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| How many devices or addresses one account may hold here, and what happens at the cap. | تعداد دستگاه‌ها یا آدرس‌های مجاز هر حساب و رفتار هنگام رسیدن به محدودیت | `pages.inboundForm.howManyDevicesOrAddressesOneAccount` |
| How the bytes move, plus the socket options and final mask that ride with it. | روش انتقال داده، گزینه‌های سوکت و پوشش نهایی ارتباط | `pages.inboundForm.howTheBytesMovePlusTheSocket` |
| Identity | مشخصات | `pages.inboundForm.identity` |
| IKE port (UDP), standard 500. Custom clients can use a different port; each inbound may use its own. | پورت UDP برای IKE، معمولاً ۵۰۰؛ کلاینت سازگار می‌تواند از پورت دیگری استفاده کند و هر ورودی می‌تواند پورت جدا داشته باشد. | `pages.inboundForm.ikePortHint` |
| IP Limit | محدودیت IP | `pages.inboundForm.ipLimit` |
| IP Limit Strategy | روش اعمال محدودیت IP | `pages.inboundForm.ipLimitStrategy` |
| Listens on | پورت‌های اتصال | `pages.inboundForm.listensOn` |
| Max simultaneous client IPs per account on this inbound. 0 = no limit. A client's own IP Limit overrides this default. Devices behind one NAT share one IP and count as one, so this caps addresses, not devices. | حداکثر آدرس IP هم‌زمان هر حساب؛ صفر یعنی نامحدود. محدودیت اختصاصی کاربر بر این مقدار مقدم است. دستگاه‌های پشت یک NAT یک IP محسوب می‌شوند؛ این گزینه تعداد آدرس‌ها را محدود می‌کند، نه تعداد دستگاه‌ها را. | `pages.inboundForm.maxSimultaneousClientIpsPerAccountOn` |
| Most clients use port 1701 | بیشتر کلاینت‌ها از پورت ۱۷۰۱ استفاده می‌کنند | `pages.inboundForm.mostClientsUsePort1701` |
| Most clients use port 1723 | بیشتر کلاینت‌ها از پورت ۱۷۲۳ استفاده می‌کنند | `pages.inboundForm.mostClientsUsePort1723` |
| Moved | ترافیک مصرف‌شده | `pages.inboundForm.moved` |
| NAT-T Port | پورت NAT-T | `pages.inboundForm.natTPort` |
| NAT-Traversal port (UDP), standard 4500. Used once a NAT is detected between client and server. | پورت UDP برای عبور از NAT، معمولاً ۴۵۰۰؛ هنگام وجود NAT میان کاربر و سرور استفاده می‌شود. | `pages.inboundForm.natTraversalPortUdpStandard4500Used` |
| Network | شبکه | `pages.inboundForm.network` |
| New inbound | ورودی جدید | `pages.inboundForm.newInbound` |
| Not created yet. This is what you are typing. | هنوز ایجاد نشده؛ این اطلاعات در حال واردشدن است. | `pages.inboundForm.notCreatedYetThisIsWhatYou` |
| Port | پورت | `pages.inboundForm.port` |
| Protocol | پروتکل | `pages.inboundForm.protocol` |
| Options specific to | تنظیمات اختصاصی | `pages.inboundForm.protocolOptions` |
| Quota and billing | حجم و محاسبه مصرف | `pages.inboundForm.quotaAndBilling` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| Security | امنیت | `pages.inboundForm.security` |
| Separate Ports | پورت‌های جداگانه | `pages.inboundForm.separatePorts` |
| Settings | تنظیمات | `pages.inboundForm.settings` |
| Sniffing | تشخیص ترافیک | `pages.inboundForm.sniffing` |
| SSTP tunnels PPP over TLS; the client connects over TLS on this TCP port. Most clients use port 443 (the HTTPS port). | SSTP اتصال PPP را روی TLS عبور می‌دهد. کلاینت از این پورت TCP متصل می‌شود؛ معمولاً پورت ۴۴۳ برای HTTPS استفاده می‌شود. | `pages.inboundForm.sstpPortHint` |
| Stored on the inbound row, and the same on every protocol. | روی خود ورودی ذخیره می‌شود و برای همه پروتکل‌ها یکسان است. | `pages.inboundForm.storedOnTheInboundRowAndThe` |
| TCP and UDP are different transports, so both can bind the same port number. Off (default): they share one port. On: give TCP its own port. | TCP و UDP می‌توانند شماره پورت مشترک داشته باشند. در حالت خاموش پورت مشترک است؛ در حالت روشن پورت TCP جدا تعیین می‌شود. | `pages.inboundForm.tcpAndUdpAreDifferentTransportsSo` |
| The addresses and resolvers this inbound hands its clients. | آدرس‌ها و سرورهای DNS اختصاص‌یافته به کاربران این ورودی | `pages.inboundForm.theAddressesAndResolversThisInboundHands` |
| The certificate and secrets this protocol authenticates with. | گواهی و کلیدهای مورد استفاده برای احراز هویت این پروتکل | `pages.inboundForm.theCertificateAndSecretsThisProtocolAuthenticates` |
| TLS, REALITY and the certificate this inbound presents. | تنظیمات TLS، REALITY و گواهی ارائه‌شده توسط این ورودی | `pages.inboundForm.tlsRealityAndTheCertificateThisInbound` |
| Transport | انتقال | `pages.inboundForm.transport` |
| UDP port this AmneziaWG interface listens on. 51821 is the convention, but each awg inbound is its own interface and needs its OWN port, so additional inbounds must differ. | پورت UDP رابط AmneziaWG؛ مقدار معمول ۵۱۸۲۱ است. هر ورودی رابط جداگانه‌ای دارد و به پورت اختصاصی نیاز دارد. | `pages.inboundForm.udpPortThisAmneziawgInterfaceListensOn` |
| UDP port this WireGuard interface listens on. 51820 is the convention, but each wg-c inbound is its own interface and needs its OWN port, so additional inbounds must differ. | پورت UDP رابط WireGuard؛ مقدار معمول ۵۱۸۲۰ است. هر ورودی رابط جداگانه‌ای دارد و به پورت اختصاصی نیاز دارد. | `pages.inboundForm.udpPortThisWireguardInterfaceListensOn` |
| What the core reads out of a connection to route it. | اطلاعاتی که هسته از اتصال می‌خواند تا مسیر آن را تعیین کند | `pages.inboundForm.whatTheCoreReadsOutOfA` |
| What this inbound is called and where it listens. | نام ورودی و آدرس و پورت اتصال آن | `pages.inboundForm.whatThisInboundIsCalledAndWhere` |
| When an account is already at its IP Limit and a new client IP connects: reject the new one, or accept it and disconnect that account's oldest IP (all of its connections). Applies to every account on this inbound. | هنگام رسیدن حساب به محدودیت IP، اتصال آدرس جدید رد شود یا پذیرفته و همه اتصال‌های قدیمی‌ترین IP همان حساب قطع شوند. برای تمام حساب‌های این ورودی اعمال می‌شود. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts` |
| Duration | مدت زمان | `pages.inbounds.expireDate` |
| Last Reset | آخرین بازنشانی | `pages.inbounds.lastReset` |
| Leave blank to never expire | برای منقضی‌نشدن خالی‌بگذارید | `pages.inbounds.leaveBlankToNeverExpire` |
| = Unlimited. (unit: GB) | 0 = واحد: گیگابایت) نامحدود) | `pages.inbounds.meansNoLimit` |
| Leave blank to listen on all IPs | به‌طور پیش‌فرض خالی‌بگذارید | `pages.inbounds.monitorDesc` |
| Daily | روزانه | `pages.inbounds.periodicTrafficReset.daily` |
| Hourly | هر ساعت | `pages.inbounds.periodicTrafficReset.hourly` |
| Monthly | ماهانه | `pages.inbounds.periodicTrafficReset.monthly` |
| Never | هرگز | `pages.inbounds.periodicTrafficReset.never` |
| Weekly | هفتگی | `pages.inbounds.periodicTrafficReset.weekly` |
| Automatically reset traffic counter at specified intervals | بازنشانی خودکار شمارنده ترافیک در فواصل زمانی مشخص | `pages.inbounds.periodicTrafficResetDesc` |
| Traffic Reset | بازنشانی ترافیک | `pages.inbounds.periodicTrafficResetTitle` |
| Port | پورت | `pages.inbounds.port` |
| Apply After | اعمال پس از | `pages.inbounds.speedLimitApplyAfter` |
| Throttle each account on this inbound to a fixed rate. The limit is per account: every client gets its own allowance at this rate, it is not a pool shared between them. | سرعت هر حساب روی این ورودی را به مقدار ثابتی محدود می‌کند. محدودیت برای هر حساب جداگانه است: هر کاربر سهم خودش را با این سرعت دارد و سهمیه مشترک نیست. | `pages.inbounds.speedLimitDesc` |
| Download | دانلود | `pages.inbounds.speedLimitDown` |
| Download rate per account, in KB/s. 0 = unlimited. | سرعت دانلود هر حساب، بر حسب KB/s. 0 = بدون محدودیت. | `pages.inbounds.speedLimitDownDesc` |
| = Limit from the start. (unit: GB) | = محدودسازی از ابتدا. (واحد: GB) | `pages.inbounds.speedLimitFromStart` |
| Set download and upload rates separately. When off, one rate caps each direction on its own (it is not a combined total). | سرعت دانلود و آپلود را جداگانه تنظیم کنید. وقتی خاموش باشد، یک سرعت هر جهت را به‌صورت مستقل محدود می‌کند (مجموع دو جهت نیست). | `pages.inbounds.speedLimitSeparateDesc` |
| Separate Directions | تفکیک جهت‌ها | `pages.inbounds.speedLimitSeparateTitle` |
| Speed Limit | محدودیت سرعت | `pages.inbounds.speedLimitTitle` |
| Upload | آپلود | `pages.inbounds.speedLimitUp` |
| Upload rate per account, in KB/s. 0 = unlimited. | سرعت آپلود هر حساب، بر حسب KB/s. 0 = بدون محدودیت. | `pages.inbounds.speedLimitUpDesc` |
| Rate | سرعت | `pages.inbounds.speedLimitValue` |
| Rate per account, in KB/s. Caps download and upload separately, each at this rate. 0 = unlimited. | سرعت هر حساب، بر حسب KB/s. دانلود و آپلود را جداگانه و هرکدام با همین سرعت محدود می‌کند. 0 = بدون محدودیت. | `pages.inbounds.speedLimitValueDesc` |
| Total Flow | ترافیک کل | `pages.inbounds.totalFlow` |
| Apply After | اعمال پس از | `pages.inbounds.trafficMultiplierApplyAfter` |
| Count traffic at a higher rate once a client passes a threshold. Traffic below the threshold counts normally. | پس از عبور کاربر از یک آستانه، ترافیک با نرخ بالاتری محاسبه می‌شود. ترافیک کمتر از آستانه به‌صورت عادی حساب می‌شود. | `pages.inbounds.trafficMultiplierDesc` |
| = Apply to all traffic. (unit: GB) | = اعمال روی تمام ترافیک. (واحد: GB) | `pages.inbounds.trafficMultiplierFromStart` |
| Traffic Multiplier | ضریب ترافیک | `pages.inbounds.trafficMultiplierTitle` |
| Multiplier | ضریب | `pages.inbounds.trafficMultiplierValue` |
| How many times traffic past the threshold counts against the client's quota. For example, 2 counts 10 MB of usage as 20 MB. | ترافیک بعد از آستانه چند برابر از سهمیه کاربر کم می‌شود. برای مثال، 2 یعنی 10 MB مصرف به‌عنوان 20 MB حساب می‌شود. | `pages.inbounds.trafficMultiplierValueDesc` |
| TCP Port | پورت TCP | `pages.interface.tcpPort` |
| UDP Port | پورت UDP | `pages.interfaceExtra.udpPort` |
| This server | همین سرور | `pages.nodes.local` |
| Server / location | سرور / لوکیشن | `pages.nodes.server` |
| Select date | انتخاب تاریخ | `pages.settings.datepickerPlaceholder` |
| Protocol | پروتکل | `protocol` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `dbInbound._expiryTime`
- `dbInbound.enable`
- `dbInbound.ipLimitStrategy`
- `dbInbound.nodeId`
- `dbInbound.remark`
- `dbInbound.speedLimitAfterGB`
- `dbInbound.speedLimitEnable`
- `dbInbound.speedLimitSeparate`
- `dbInbound.totalGB`
- `dbInbound.trafficMultiplier`
- `dbInbound.trafficMultiplierAfterGB`
- `dbInbound.trafficMultiplierEnable`
- `dbInbound.trafficReset`
- `inModal.speedDownUnit`
- `inModal.speedUpUnit`
- `inbound.listen`
- `inbound.port`
- `inbound.protocol`
- `inbound.settings.nattPort`
- `inboundSpeedDown`
- `inboundSpeedUp`

</details>

<a id="template-23"></a>
## form/inbound_legacy.html

[Source template](../web/html/form/inbound_legacy.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Enabled | فعال | `enable` |
| Listen IP | آی‌پی اتصال | `monitor` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| Disabled | غیرفعال | `pages.inboundForm.disabled` |
| IKE port (UDP), standard 500. Custom clients can use a different port; each inbound may use its own. | پورت UDP برای IKE، معمولاً ۵۰۰؛ کلاینت سازگار می‌تواند از پورت دیگری استفاده کند و هر ورودی می‌تواند پورت جدا داشته باشد. | `pages.inboundForm.ikePortHint` |
| IP Limit | محدودیت IP | `pages.inboundForm.ipLimit` |
| IP Limit Strategy | روش اعمال محدودیت IP | `pages.inboundForm.ipLimitStrategy` |
| Max simultaneous client IPs per account on this inbound. 0 = no limit. A client's own IP Limit overrides this default. Devices behind one NAT share one IP and count as one, so this caps addresses, not devices. | حداکثر آدرس IP هم‌زمان هر حساب؛ صفر یعنی نامحدود. محدودیت اختصاصی کاربر بر این مقدار مقدم است. دستگاه‌های پشت یک NAT یک IP محسوب می‌شوند؛ این گزینه تعداد آدرس‌ها را محدود می‌کند، نه تعداد دستگاه‌ها را. | `pages.inboundForm.maxSimultaneousClientIpsPerAccountOn` |
| Most clients use port 1701 | بیشتر کلاینت‌ها از پورت ۱۷۰۱ استفاده می‌کنند | `pages.inboundForm.mostClientsUsePort1701` |
| Most clients use port 1723 | بیشتر کلاینت‌ها از پورت ۱۷۲۳ استفاده می‌کنند | `pages.inboundForm.mostClientsUsePort1723` |
| NAT-T Port | پورت NAT-T | `pages.inboundForm.natTPort` |
| NAT-Traversal port (UDP), standard 4500. Used once a NAT is detected between client and server. | پورت UDP برای عبور از NAT، معمولاً ۴۵۰۰؛ هنگام وجود NAT میان کاربر و سرور استفاده می‌شود. | `pages.inboundForm.natTraversalPortUdpStandard4500Used` |
| Port | پورت | `pages.inboundForm.port` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| Separate Ports | پورت‌های جداگانه | `pages.inboundForm.separatePorts` |
| SSTP tunnels PPP over TLS; the client connects over TLS on this TCP port. Most clients use port 443 (the HTTPS port). | SSTP اتصال PPP را روی TLS عبور می‌دهد. کلاینت از این پورت TCP متصل می‌شود؛ معمولاً پورت ۴۴۳ برای HTTPS استفاده می‌شود. | `pages.inboundForm.sstpPortHint` |
| TCP and UDP are different transports, so both can bind the same port number. Off (default): they share one port. On: give TCP its own port. | TCP و UDP می‌توانند شماره پورت مشترک داشته باشند. در حالت خاموش پورت مشترک است؛ در حالت روشن پورت TCP جدا تعیین می‌شود. | `pages.inboundForm.tcpAndUdpAreDifferentTransportsSo` |
| UDP port this AmneziaWG interface listens on. 51821 is the convention, but each awg inbound is its own interface and needs its OWN port, so additional inbounds must differ. | پورت UDP رابط AmneziaWG؛ مقدار معمول ۵۱۸۲۱ است. هر ورودی رابط جداگانه‌ای دارد و به پورت اختصاصی نیاز دارد. | `pages.inboundForm.udpPortThisAmneziawgInterfaceListensOn` |
| UDP port this WireGuard interface listens on. 51820 is the convention, but each wg-c inbound is its own interface and needs its OWN port, so additional inbounds must differ. | پورت UDP رابط WireGuard؛ مقدار معمول ۵۱۸۲۰ است. هر ورودی رابط جداگانه‌ای دارد و به پورت اختصاصی نیاز دارد. | `pages.inboundForm.udpPortThisWireguardInterfaceListensOn` |
| When an account is already at its IP Limit and a new client IP connects: reject the new one, or accept it and disconnect that account's oldest IP (all of its connections). Applies to every account on this inbound. | هنگام رسیدن حساب به محدودیت IP، اتصال آدرس جدید رد شود یا پذیرفته و همه اتصال‌های قدیمی‌ترین IP همان حساب قطع شوند. برای تمام حساب‌های این ورودی اعمال می‌شود. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts` |
| Duration | مدت زمان | `pages.inbounds.expireDate` |
| Last Reset | آخرین بازنشانی | `pages.inbounds.lastReset` |
| Leave blank to never expire | برای منقضی‌نشدن خالی‌بگذارید | `pages.inbounds.leaveBlankToNeverExpire` |
| = Unlimited. (unit: GB) | 0 = واحد: گیگابایت) نامحدود) | `pages.inbounds.meansNoLimit` |
| Leave blank to listen on all IPs | به‌طور پیش‌فرض خالی‌بگذارید | `pages.inbounds.monitorDesc` |
| Daily | روزانه | `pages.inbounds.periodicTrafficReset.daily` |
| Hourly | هر ساعت | `pages.inbounds.periodicTrafficReset.hourly` |
| Monthly | ماهانه | `pages.inbounds.periodicTrafficReset.monthly` |
| Never | هرگز | `pages.inbounds.periodicTrafficReset.never` |
| Weekly | هفتگی | `pages.inbounds.periodicTrafficReset.weekly` |
| Automatically reset traffic counter at specified intervals | بازنشانی خودکار شمارنده ترافیک در فواصل زمانی مشخص | `pages.inbounds.periodicTrafficResetDesc` |
| Traffic Reset | بازنشانی ترافیک | `pages.inbounds.periodicTrafficResetTitle` |
| Port | پورت | `pages.inbounds.port` |
| Apply After | اعمال پس از | `pages.inbounds.speedLimitApplyAfter` |
| Throttle each account on this inbound to a fixed rate. The limit is per account: every client gets its own allowance at this rate, it is not a pool shared between them. | سرعت هر حساب روی این ورودی را به مقدار ثابتی محدود می‌کند. محدودیت برای هر حساب جداگانه است: هر کاربر سهم خودش را با این سرعت دارد و سهمیه مشترک نیست. | `pages.inbounds.speedLimitDesc` |
| Download | دانلود | `pages.inbounds.speedLimitDown` |
| Download rate per account, in KB/s. 0 = unlimited. | سرعت دانلود هر حساب، بر حسب KB/s. 0 = بدون محدودیت. | `pages.inbounds.speedLimitDownDesc` |
| = Limit from the start. (unit: GB) | = محدودسازی از ابتدا. (واحد: GB) | `pages.inbounds.speedLimitFromStart` |
| Set download and upload rates separately. When off, one rate caps each direction on its own (it is not a combined total). | سرعت دانلود و آپلود را جداگانه تنظیم کنید. وقتی خاموش باشد، یک سرعت هر جهت را به‌صورت مستقل محدود می‌کند (مجموع دو جهت نیست). | `pages.inbounds.speedLimitSeparateDesc` |
| Separate Directions | تفکیک جهت‌ها | `pages.inbounds.speedLimitSeparateTitle` |
| Speed Limit | محدودیت سرعت | `pages.inbounds.speedLimitTitle` |
| Upload | آپلود | `pages.inbounds.speedLimitUp` |
| Upload rate per account, in KB/s. 0 = unlimited. | سرعت آپلود هر حساب، بر حسب KB/s. 0 = بدون محدودیت. | `pages.inbounds.speedLimitUpDesc` |
| Rate | سرعت | `pages.inbounds.speedLimitValue` |
| Rate per account, in KB/s. Caps download and upload separately, each at this rate. 0 = unlimited. | سرعت هر حساب، بر حسب KB/s. دانلود و آپلود را جداگانه و هرکدام با همین سرعت محدود می‌کند. 0 = بدون محدودیت. | `pages.inbounds.speedLimitValueDesc` |
| Total Flow | ترافیک کل | `pages.inbounds.totalFlow` |
| Apply After | اعمال پس از | `pages.inbounds.trafficMultiplierApplyAfter` |
| Count traffic at a higher rate once a client passes a threshold. Traffic below the threshold counts normally. | پس از عبور کاربر از یک آستانه، ترافیک با نرخ بالاتری محاسبه می‌شود. ترافیک کمتر از آستانه به‌صورت عادی حساب می‌شود. | `pages.inbounds.trafficMultiplierDesc` |
| = Apply to all traffic. (unit: GB) | = اعمال روی تمام ترافیک. (واحد: GB) | `pages.inbounds.trafficMultiplierFromStart` |
| Traffic Multiplier | ضریب ترافیک | `pages.inbounds.trafficMultiplierTitle` |
| Multiplier | ضریب | `pages.inbounds.trafficMultiplierValue` |
| How many times traffic past the threshold counts against the client's quota. For example, 2 counts 10 MB of usage as 20 MB. | ترافیک بعد از آستانه چند برابر از سهمیه کاربر کم می‌شود. برای مثال، 2 یعنی 10 MB مصرف به‌عنوان 20 MB حساب می‌شود. | `pages.inbounds.trafficMultiplierValueDesc` |
| TCP Port | پورت TCP | `pages.interface.tcpPort` |
| UDP Port | پورت UDP | `pages.interfaceExtra.udpPort` |
| This server | همین سرور | `pages.nodes.local` |
| Server / location | سرور / لوکیشن | `pages.nodes.server` |
| Select date | انتخاب تاریخ | `pages.settings.datepickerPlaceholder` |
| Protocol | پروتکل | `protocol` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `dbInbound._expiryTime`
- `dbInbound.enable`
- `dbInbound.ipLimitStrategy`
- `dbInbound.nodeId`
- `dbInbound.remark`
- `dbInbound.speedLimitAfterGB`
- `dbInbound.speedLimitEnable`
- `dbInbound.speedLimitSeparate`
- `dbInbound.totalGB`
- `dbInbound.trafficMultiplier`
- `dbInbound.trafficMultiplierAfterGB`
- `dbInbound.trafficMultiplierEnable`
- `dbInbound.trafficReset`
- `inModal.speedDownUnit`
- `inModal.speedUpUnit`
- `inbound.listen`
- `inbound.port`
- `inbound.protocol`
- `inbound.settings.nattPort`
- `inboundSpeedDown`
- `inboundSpeedUp`

</details>

<a id="template-24"></a>
## form/outbound.html

[Source template](../web/html/form/outbound.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Obfuscation | مبهم‌سازی | `camouflage` |
| Clients | کاربران | `clients` |
| Encryption | رمزگذاری | `encryption` |
| Host | آدرس | `host` |
| None | هیچ | `none` |
| Email | ایمیل | `pages.clients.email` |
| UUID | UUID | `pages.clients.uuid` |
| Version | نسخه | `pages.core.version` |
| Flow | جریان | `pages.inboundForm.flow` |
| Heartbeat | فاصله حفظ اتصال | `pages.inboundForm.heartbeat` |
| Interface Name | نام رابط | `pages.inboundForm.interfaceName` |
| Rand | تصادفی | `pages.inboundForm.rand` |
| TCP keepalive idle (seconds) | شروع بررسی TCP پس از بی‌فعالیتی (ثانیه) | `pages.inboundForm.tcpKeepAliveIdle` |
| TCP keepalive interval (seconds) | فاصلهٔ بررسی اتصال TCP (ثانیه) | `pages.inboundForm.tcpKeepAliveInterval` |
| TCP unacknowledged data timeout (milliseconds) | مهلت دادهٔ تأییدنشدهٔ TCP (میلی‌ثانیه) | `pages.inboundForm.tcpUserTimeout` |
| Type | نوع | `pages.inboundForm.type` |
| Address | آدرس | `pages.inbounds.address` |
| Interval | فاصله | `pages.inbounds.autoRefreshInterval` |
| Client | کاربر | `pages.inbounds.client` |
| Network | شبکه | `pages.inbounds.network` |
| Port | پورت | `pages.inbounds.port` |
| Public Key | کلید عمومی | `pages.inbounds.publicKey` |
| No gRPC Header | بدون هدر gRPC | `pages.inbounds.stream.xhttp.noGRPCHeader` |
| Max Concurrency | بیشترین هم‌زمانی | `pages.inbounds.stream.xhttp.xmuxMaxConcurrency` |
| Max Connections | بیشترین تعداد اتصال | `pages.inbounds.stream.xhttp.xmuxMaxConnections` |
| Action | اقدام | `pages.interface.action` |
| Address Port Strategy | سیاست آدرس و پورت | `pages.interface.addressPortStrategy` |
| TUIC requires a nonempty ALPN. Use h3. | TUIC به ALPN غیرخالی نیاز دارد. از h3 استفاده کنید. | `pages.interface.anEmptyALPNWillNotConnectToA` |
| Apply To | درخواست به | `pages.interface.applyTo` |
| Array | آرایه | `pages.interface.array` |
| Auth Password | رمز عبور تایید | `pages.interface.authPassword` |
| Authority | اختیار | `pages.interface.authority` |
| BBR (Auto) | BBR (خودکار) | `pages.interface.bbrAuto` |
| binary data | داده های باینری | `pages.interface.binaryData` |
| Brutal download rate | سرعت دانلود Brutal | `pages.interface.brutalDown` |
| Brutal upload rate | سرعت آپلود Brutal | `pages.interface.brutalUp` |
| Comma-separated domain rules, e.g. domain:example.com,full:example.com | قوانین دامنه جدا شده با کاما، به عنوان مثال. دامنه:example.com،کامل:example.com | `pages.interface.commaSeparatedDomainRulesEGDomainExample` |
| Concurrency | همزمانی | `pages.interface.concurrency` |
| Congestion | ازدحام | `pages.interface.congestion` |
| Custom Table | جدول سفارشی | `pages.interface.customTable` |
| Custom Tables | جداول سفارشی | `pages.interface.customTables` |
| CWND Multiplier | ضرب کننده CWND | `pages.interface.cwndMultiplier` |
| Debug | اشکال زدایی | `pages.interface.debug` |
| Delay | تاخیر | `pages.interface.delay` |
| Delay (ms) | تاخیر (ms) | `pages.interface.delayMs` |
| Dialer Proxy | پراکسی شماره گیر | `pages.interface.dialerProxy` |
| Disable Path MTU Dis | مسیر MTU Dis را غیرفعال کنید | `pages.interface.disablePathMTUDis` |
| Downlink (MB/s) | دانلود (MB/s) | `pages.interface.downlinkMBS` |
| Download Speed | سرعت دانلود | `pages.interface.downloadSpeed` |
| ECH Config List | لیست پیکربندی ECH | `pages.interface.echConfigList` |
| Enter SHA256 fingerprints (base64) | اثر انگشت SHA256 را وارد کنید (base64) | `pages.interface.enterSHA256FingerprintsBase64` |
| Force Brutal | الزام الگوریتم Brutal | `pages.interface.forceBrutal` |
| Fragment | قطعه | `pages.interface.fragment` |
| Header Custom | هدر سفارشی | `pages.interface.headerCustom` |
| Header DNS | هدر DNS | `pages.interface.headerDNS` |
| Header DTLS 1.2 | هدر DTLS 1.2 | `pages.interface.headerDTLS12` |
| Header SRTP | هدر SRTP | `pages.interface.headerSRTP` |
| Header uTP | هدر uTP | `pages.interface.headerUTP` |
| Header WeChat Video | هدر ویچت ویدیو | `pages.interface.headerWeChatVideo` |
| Header WireGuard | هدر WireGuard | `pages.interface.headerWireGuard` |
| Heartbeat Period | دوره ضربان قلب | `pages.interface.heartbeatPeriod` |
| Hop Interval (s) | فاصله (های) پرش | `pages.interface.hopIntervalS` |
| Hop Ports | پورت هاپ | `pages.interface.hopPorts` |
| Idle session timeout, in seconds. Leave blank for 30. The value must exceed 5; the session library replaces smaller values with 30. | مهلت نشست بیکار به ثانیه؛ پیش‌فرض 30 و باید بیشتر از 5 باشد. کتابخانهٔ نشست مقادیر کوچک‌تر را به 30 تغییر می‌دهد. | `pages.interface.howLongASessionMaySitIdleBefore` |
| Minimum number of idle sessions to keep ready for reuse. Each consumes memory and a connection. Leave blank for the default. | حداقل نشست‌های بیکارِ آماده برای استفادهٔ مجدد. هر نشست حافظه و یک اتصال مصرف می‌کند. برای پیش‌فرض خالی بگذارید. | `pages.interface.howManyIdleSessionsToKeepOpenReady` |
| Interval for checking idle sessions, in seconds. Leave blank for 30. The value must exceed 5. This client setting need not match the server. | فاصلهٔ بررسی نشست‌های بیکار به ثانیه؛ پیش‌فرض 30 و باید بیشتر از 5 باشد. لازم نیست با مقدار سرور یکسان باشد. | `pages.interface.howOftenIdleSessionsAreSweptInSeconds` |
| Idle Check | بررسی بیکار | `pages.interface.idleCheck` |
| Idle Timeout | زمان بیکار | `pages.interface.idleTimeout` |
| Init Conn Window | پنجرهٔ اولیهٔ اتصال | `pages.interface.initConnWindow` |
| Init Connection Receive | پنجرهٔ دریافت اولیهٔ اتصال | `pages.interface.initConnectionReceive` |
| Init Stream Receive | شروع دریافت جریان | `pages.interface.initStreamReceive` |
| Init Stream Window | راه اندازی پنجره جریان | `pages.interface.initStreamWindow` |
| IPs Blocked | آی پی های مسدود شده | `pages.interface.ipsBlocked` |
| Keep Alive | حفظ اتصال | `pages.interface.keepAlive` |
| Keep Alive Period | فاصلهٔ حفظ اتصال | `pages.interface.keepAlivePeriod` |
| Keep Alive Period (s) | فاصلهٔ حفظ اتصال (ثانیه) | `pages.interface.keepAlivePeriodS` |
| Keepalive interval, in seconds. Leave blank for the core default of 10. | فاصلهٔ پیام‌های Keepalive به ثانیه؛ برای پیش‌فرض هسته یعنی 10 خالی بگذارید. | `pages.interface.keepaliveIntervalInSecondsBlankForTheCore` |
| Length | طول | `pages.interface.length` |
| Max Conn Window | پنجره Max Conn | `pages.interface.maxConnWindow` |
| Max Connection Receive | حداکثر اتصال دریافت کنید | `pages.interface.maxConnectionReceive` |
| Max Each Post Bytes | حداکثر بایت هر پست | `pages.interface.maxEachPostBytes` |
| Max Idle Timeout (s) | حداکثر زمان بیکاری (های) | `pages.interface.maxIdleTimeoutS` |
| Max Incoming Streams | حداکثر جریان های ورودی | `pages.interface.maxIncomingStreams` |
| Max Request Times | حداکثر زمان درخواست | `pages.interface.maxRequestTimes` |
| Max Reusable Secs | حداکثر ثانیه قابل استفاده مجدد | `pages.interface.maxReusableSecs` |
| Max Reuse Times | حداکثر زمان استفاده مجدد | `pages.interface.maxReuseTimes` |
| Max Sending Window | حداکثر پنجره ارسال | `pages.interface.maxSendingWindow` |
| Max Split | مکس اسپلیت | `pages.interface.maxSplit` |
| Max Stream Receive | حداکثر جریان دریافت | `pages.interface.maxStreamReceive` |
| Max Stream Window | پنجره حداکثر جریان | `pages.interface.maxStreamWindow` |
| Min Idle | حداقل بیکار | `pages.interface.minIdle` |
| Min Upload Interval (Ms) | حداقل فاصله بارگذاری (خانم) | `pages.interface.minUploadIntervalMs` |
| mKCP Original | mKCP اصل | `pages.interface.mkcpOriginal` |
| mldsa65 Verify | mldsa65 تأیید کنید | `pages.interface.mldsa65Verify` |
| Mode | حالت | `pages.interface.mode` |
| Multi Mode | حالت چندگانه | `pages.interface.multiMode` |
| ALPN must match the server. Use h3 unless the server is configured otherwise. A mismatch causes a TLS handshake failure. | ALPN باید با سرور یکسان باشد. معمولاً h3 است؛ مقدار ناسازگار باعث شکست دست‌دهی TLS می‌شود. | `pages.interface.mustMatchTheServerEXACTLYLeaveItAt` |
| The native mode uses QUIC datagrams for UDP. The quic mode carries UDP over reliable QUIC streams; packet loss may delay later packets. | حالت native از دیتاگرام QUIC برای UDP استفاده می‌کند. حالت quic، ترافیک UDP را در جریان‌های مطمئن QUIC می‌فرستد؛ ازدست‌رفتن بسته می‌تواند بسته‌های بعدی را معطل کند. | `pages.interface.nativeSendsEachUDPPacketAsItsOwn` |
| No Kernel Tun | بدون کرنل تون | `pages.interface.noKernelTun` |
| No Reuse | بدون استفاده مجدد | `pages.interface.noReuse` |
| Noise | سر و صدا | `pages.interface.noise` |
| Noises | صداها | `pages.interface.noises` |
| Obfuscation password | رمز عبور مبهم | `pages.interface.obfuscationPassword` |
| Optional separate NaiveProxy username. Leave blank to use the account email as the HTTP Basic username. | نام کاربری جداگانهٔ NaiveProxy؛ اگر خالی باشد، ایمیل حساب نام کاربری HTTP Basic می‌شود. | `pages.interface.onlyIfTheAccountOnTheServerHas` |
| Open a new session for each connection instead of reusing an idle session. This adds a handshake and can help when a server or network device handles session reuse incorrectly. | برای هر اتصال، نشست تازه‌ای بسازید. این کار یک مرحلهٔ دست‌دهی اضافه می‌کند و ممکن است مشکل استفادهٔ مجدد از نشست در سرور یا تجهیزات شبکه را رفع کند. | `pages.interface.opensAFreshSessionForEveryConnectionInstead` |
| Packet | بسته | `pages.interface.packet` |
| Packets | بسته ها | `pages.interface.packets` |
| Padding Max | حداکثر دادهٔ پوششی | `pages.interface.paddingMax` |
| Padding Min | حداقل بالشتک | `pages.interface.paddingMin` |
| Peers | همتایان | `pages.interface.peers` |
| Penetrate | نفوذ کند | `pages.interface.penetrate` |
| Pin the SSH server host key with its SHA256 or legacy MD5 fingerprint. Leave blank to trust the first observed key, which is logged for later pinning. A mismatched pinned key refuses the connection. | اثر انگشت SHA256 یا MD5 کلید میزبان SSH. اگر خالی باشد، اولین کلید مشاهده‌شده پذیرفته و در لاگ ثبت می‌شود. کلیدی که با اثر انگشت ثبت‌شده مطابقت نداشته باشد، رد می‌شود. | `pages.interface.pinTheSSHServerSHostKeyPaste` |
| pinned Peer Cert Sha256 | Peer Cert Sha256 پین شده است | `pages.interface.pinnedPeerCertSha256` |
| QUIC congestion control algorithm. The server must support it; the selected algorithms may differ by direction. | الگوریتم کنترل ازدحام QUIC؛ سرور باید آن را پشتیبانی کند. الگوریتم هر جهت می‌تواند متفاوت باشد. | `pages.interface.quicCongestionControllerMustBeSupportedByThe` |
| QUIC Params | پارامترهای QUIC | `pages.interface.quicParams` |
| Rand Range | محدوده رند | `pages.interface.randRange` |
| Redirect | تغییر مسیر | `pages.interface.redirect` |
| Reserved | رزرو شده است | `pages.interface.reserved` |
| Resolvers | حل کننده ها | `pages.interface.resolvers` |
| Response Type | نوع پاسخ | `pages.interface.responseType` |
| Route Mark | علامت گذاری مسیر | `pages.interface.routeMark` |
| Rules | قوانین | `pages.interface.rules` |
| Send the first request with the TLS handshake to save one round trip. This first request is replayable. Enable only when the server supports it. | ارسال اولین درخواست همراه دست‌دهی TLS برای کاهش یک رفت‌وبرگشت. درخواست اول قابل بازپخش است؛ فقط با پشتیبانی سرور فعال کنید. | `pages.interface.sendsTheFirstRequestWithTheTLSHandshake` |
| Server Name Indication | نشانگر نام سرور | `pages.interface.serverNameIndication` |
| Servers | سرورها | `pages.interface.servers` |
| Short ID | کوتاه ID | `pages.interface.shortID` |
| Single qtype (e.g. 28) or list/range (e.g. 1,3,23-24) | تک نوع (مثلاً 28) یا لیست/range (مثلاً 1، 3، 23-24) | `pages.interface.singleQtypeEG28OrListRange` |
| String | رشته | `pages.interface.string` |
| TCP Masks | ماسک های TCP | `pages.interface.tcpMasks` |
| Account email on the server, used for traffic accounting. It is also the default HTTP Basic username. | ایمیل حساب در سرور برای محاسبهٔ ترافیک؛ نام کاربری پیش‌فرض HTTP Basic نیز همین است. | `pages.interface.theAccountSEmailOnTheServerIt` |
| UDP Hop | UDP هاپ | `pages.interface.udpHop` |
| UDP Hop Interval Max (s) | UDP حداکثر فاصله پرش (ها) | `pages.interface.udpHopIntervalMaxS` |
| UDP Hop Interval Min (s) | UDP فاصله پرش حداقل (s) | `pages.interface.udpHopIntervalMinS` |
| UDP Hop Port | پورت هاپ UDP | `pages.interface.udpHopPort` |
| UDP Masks | ماسک های UDP | `pages.interface.udpMasks` |
| UDP over TCP | UDP بیش از TCP | `pages.interface.udpOverTCP` |
| UDP Relay | رله UDP | `pages.interface.udpRelay` |
| Uplink (MB/s) | آپلود (MB/s) | `pages.interface.uplinkMBS` |
| Upload Speed | سرعت آپلود | `pages.interface.uploadSpeed` |
| 0 (BBR mode), e.g., 100 mbps | 0 (حالت BBR)، به عنوان مثال، 100 مگابیت بر ثانیه | `pages.interface.value0BBRModeEG100Mbps` |
| 0 = default | 0 = پیش فرض | `pages.interface.value0Default` |
| verify Peer Cert By Name | گواهی همتا را با نام تأیید کنید | `pages.interface.verifyPeerCertByName` |
| Vision Pre-Connect | Vision پیش اتصال | `pages.interface.visionPreConnect` |
| Vision Seed | دانه Vision | `pages.interface.visionSeed` |
| Client HTTP transport: TCP uses HTTP/2 over TLS; UDP uses HTTP/3 over QUIC and requires working UDP. The server must support the selected transports. This also updates transport and ALPN settings. | انتقال HTTP کلاینت: TCP از HTTP/2 روی TLS و UDP از HTTP/3 روی QUIC استفاده می‌کند. حالت UDP به شبکه‌ای با UDP فعال نیاز دارد. سرور باید انتقال انتخاب‌شده را پشتیبانی کند. این گزینه، انتقال و ALPN را هم به‌روز می‌کند. | `pages.interface.whichHTTPTheDialerSpeaksTCPIsHTTP` |
| Workers | کارگران | `pages.interface.workers` |
| X-Padding Bytes | بایت‌های X-Padding | `pages.interface.xPaddingBytes` |
| XHTTP Object | شیء XHTTP | `pages.interface.xhttpObject` |
| xudp Concurrency | xudp همزمانی | `pages.interface.xudpConcurrency` |
| keep the stored one | ذخیره شده را نگه دارید | `pages.interfaceExtra.keepTheStoredOne` |
| Mux | ماکس | `pages.settings.mux` |
| Service name | نام سرویس | `pages.settings.service.name` |
| Strategy | استراتژی | `pages.xray.balancer.balancerStrategy` |
| Address | آدرس | `pages.xray.outbound.address` |
| Domain | دامنه | `pages.xray.outbound.domain` |
| Ignored while a dialer proxy is set: the dialer proxy takes precedence and the interface is never bound. | هنگام تنظیم پراکسی اتصال، این گزینه نادیده گرفته می‌شود و رابط شبکه به اتصال متصل نمی‌شود. | `pages.xray.outbound.interfaceIgnoredByDialerProxy` |
| Link | لینک | `pages.xray.outbound.link` |
| Send Through | ارسال با | `pages.xray.outbound.sendThrough` |
| Server | سرور | `pages.xray.outbound.server` |
| SSH Server Address | آدرس سرور SSH | `pages.xray.outbound.sshOutAddress` |
| Authentication | احراز هویت | `pages.xray.outbound.sshOutAuth` |
| Private Key | کلید خصوصی | `pages.xray.outbound.sshOutKey` |
| Host Key Pin | کلید ثابت میزبان | `pages.xray.outbound.sshOutKnownHost` |
| Key Passphrase | رمز کلید | `pages.xray.outbound.sshOutPassphrase` |
| Password | رمز عبور | `pages.xray.outbound.sshOutPassword` |
| SSH Port | پورت SSH | `pages.xray.outbound.sshOutPort` |
| Status | وضعیت | `pages.xray.outbound.sshOutStatus` |
| Username | نام کاربری | `pages.xray.outbound.sshOutUsername` |
| Tag | برچسب | `pages.xray.outbound.tag` |
| Unique Tag | برچسب یگانه | `pages.xray.outbound.tagDesc` |
| Type | نوع | `pages.xray.outbound.type` |
| Remove the stored secret | حذف مقدار محرمانه ذخیره‌شده | `pages.xray.outbound.vpnOutClear` |
| Import From File | واردکردن از فایل | `pages.xray.outbound.vpnOutImport` |
| Choose a file | انتخاب فایل | `pages.xray.outbound.vpnOutImportPick` |
| Changing the tunnel type replaces this tunnel. Every field has to be entered again, including the keys and passwords, because the stored ones belong to the previous protocol. | تغییر نوع تونل، تونل را جایگزین می‌کند. همه فیلدها، از جمله کلیدها و رمزها، باید دوباره وارد شوند؛ مقادیر قبلی متعلق به پروتکل قبلی‌اند. | `pages.xray.outbound.vpnOutKindChanged` |
| Open Core Settings | بازکردن تنظیمات هسته‌ها | `pages.xray.outbound.vpnOutOpenCore` |
| This outbound is already pinned to the tunnel's device, so leave this empty unless you need a specific source address. It must then be an address the tunnel itself holds; anything else, including a hostname, is ignored and the tunnel is used as it is. | این خروجی به رابط تونل متصل است. جز در صورت نیاز به آدرس مبدأ مشخص، خالی بگذارید. آدرس باید متعلق به همان تونل باشد؛ مقادیر دیگر، از جمله نام میزبان، نادیده گرفته می‌شوند. | `pages.xray.outbound.vpnOutSendThroughHelp` |
| Tunnel Status | وضعیت تونل | `pages.xray.outbound.vpnOutStatus` |
| Comma-separated items | موارد جدا شده با کاما | `pages.xray.rules.useComma` |
| Allowed IPs | آی‌پی‌های مجاز | `pages.xray.wireguard.allowedIPs` |
| Domain Strategy | استراتژی حل دامنه | `pages.xray.wireguard.domainStrategy` |
| Endpoint | نقطه پایانی | `pages.xray.wireguard.endpoint` |
| PreShared Key | کلید مشترک | `pages.xray.wireguard.psk` |
| Public Key | کلید عمومی | `pages.xray.wireguard.publicKey` |
| Secret Key | کلید شخصی | `pages.xray.wireguard.secretKey` |
| Password | رمزعبور | `password` |
| Path | مسیر | `path` |
| Protocol | پروتکل | `protocol` |
| Reset | ریست | `reset` |
| Security | امنیت | `security` |
| Transmission | راه‌اتصال | `transmission` |
| Username | نام‌کاربری | `username` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `c.packet`
- `c.rand`
- `c.randRange`
- `c.type`
- `item.delay`
- `item.packet`
- `item.rand`
- `item.randRange`
- `item.type`
- `mask.settings.ascii`
- `mask.settings.customTable`
- `mask.settings.customTables`
- `mask.settings.delay`
- `mask.settings.domain`
- `mask.settings.id`
- `mask.settings.ip`
- `mask.settings.length`
- `mask.settings.maxSplit`
- `mask.settings.packets`
- `mask.settings.paddingMax`
- `mask.settings.paddingMin`
- `mask.settings.password`
- `mask.settings.reset`
- `mask.settings.resolvers`
- `mask.type`
- `n.delay`
- `n.packet`
- `n.rand`
- `n.randRange`
- `n.type`
- `noise.applyTo`
- `noise.delay`
- `noise.packet`
- `noise.type`
- `outModal.link`
- `outbound.mux.concurrency`
- `outbound.mux.enabled`
- `outbound.mux.xudpConcurrency`
- `outbound.mux.xudpProxyUDP443`
- `outbound.sendThrough`
- `outbound.settings.UoTVersion`
- `outbound.settings.address`
- `outbound.settings.authType`
- `outbound.settings.congestionControl`
- `outbound.settings.disableReuse`
- `outbound.settings.domainStrategy`
- `outbound.settings.email`
- `outbound.settings.encryption`
- `outbound.settings.flow`
- `outbound.settings.fragment.interval`
- `outbound.settings.fragment.length`
- `outbound.settings.fragment.maxSplit`
- `outbound.settings.fragment.packets`
- `outbound.settings.heartbeat`
- `outbound.settings.id`
- `outbound.settings.idleSessionCheckInterval`
- `outbound.settings.idleSessionTimeout`
- `outbound.settings.ipsBlocked`
- `outbound.settings.knownHost`
- `outbound.settings.method`
- `outbound.settings.minIdleSession`
- `outbound.settings.mtu`
- `outbound.settings.network`
- `outbound.settings.noKernelTun`
- `outbound.settings.params[f.name]`
- `outbound.settings.pass`
- `outbound.settings.passphrase`
- `outbound.settings.password`
- `outbound.settings.port`
- `outbound.settings.privateKey`
- `outbound.settings.pubKey`
- `outbound.settings.redirect`
- `outbound.settings.reserved`
- `outbound.settings.secretKey`
- `outbound.settings.security`
- `outbound.settings.testpre`
- `outbound.settings.testseed[0]`
- `outbound.settings.testseed[1]`
- `outbound.settings.testseed[2]`
- `outbound.settings.testseed[3]`
- `outbound.settings.type`
- `outbound.settings.udpRelayMode`
- `outbound.settings.uot`
- `outbound.settings.user`
- `outbound.settings.username`
- `outbound.settings.version`
- `outbound.settings.workers`
- `outbound.settings.zeroRttHandshake`
- `outbound.stream.finalmask.enableQuicParams`
- `outbound.stream.finalmask.quicParams.brutalDown`
- `outbound.stream.finalmask.quicParams.brutalUp`
- `outbound.stream.finalmask.quicParams.congestion`
- `outbound.stream.finalmask.quicParams.debug`
- `outbound.stream.finalmask.quicParams.disablePathMTUDiscovery`
- `outbound.stream.finalmask.quicParams.hasUdpHop`
- `outbound.stream.finalmask.quicParams.initConnectionReceiveWindow`
- `outbound.stream.finalmask.quicParams.initStreamReceiveWindow`
- `outbound.stream.finalmask.quicParams.keepAlivePeriod`
- `outbound.stream.finalmask.quicParams.maxConnectionReceiveWindow`
- `outbound.stream.finalmask.quicParams.maxIdleTimeout`
- `outbound.stream.finalmask.quicParams.maxIncomingStreams`
- `outbound.stream.finalmask.quicParams.maxStreamReceiveWindow`
- `outbound.stream.finalmask.quicParams.udpHop.interval`
- `outbound.stream.finalmask.quicParams.udpHop.ports`
- `outbound.stream.grpc.authority`
- `outbound.stream.grpc.multiMode`
- `outbound.stream.grpc.serviceName`
- `outbound.stream.httpupgrade.host`
- `outbound.stream.httpupgrade.path`
- `outbound.stream.hysteria.auth`
- `outbound.stream.hysteria.congestion`
- `outbound.stream.hysteria.disablePathMTUDiscovery`
- `outbound.stream.hysteria.down`
- `outbound.stream.hysteria.initConnectionReceiveWindow`
- `outbound.stream.hysteria.initStreamReceiveWindow`
- `outbound.stream.hysteria.keepAlivePeriod`
- `outbound.stream.hysteria.maxConnectionReceiveWindow`
- `outbound.stream.hysteria.maxIdleTimeout`
- `outbound.stream.hysteria.maxStreamReceiveWindow`
- `outbound.stream.hysteria.udphopIntervalMax`
- `outbound.stream.hysteria.udphopIntervalMin`
- `outbound.stream.hysteria.udphopPort`
- `outbound.stream.hysteria.up`
- `outbound.stream.kcp.cwndMultiplier`
- `outbound.stream.kcp.downCap`
- `outbound.stream.kcp.maxSendingWindow`
- `outbound.stream.kcp.mtu`
- `outbound.stream.kcp.tti`
- `outbound.stream.kcp.upCap`
- `outbound.stream.network`
- `outbound.stream.reality.fingerprint`
- `outbound.stream.reality.mldsa65Verify`
- `outbound.stream.reality.publicKey`
- `outbound.stream.reality.serverName`
- `outbound.stream.reality.shortId`
- `outbound.stream.reality.spiderX`
- `outbound.stream.security`
- `outbound.stream.sockopt.addressPortStrategy`
- `outbound.stream.sockopt.dialerProxy`
- `outbound.stream.sockopt.interfaceName`
- `outbound.stream.sockopt.mark`
- `outbound.stream.sockopt.penetrate`
- `outbound.stream.sockopt.tcpFastOpen`
- `outbound.stream.sockopt.tcpKeepAliveIdle`
- `outbound.stream.sockopt.tcpKeepAliveInterval`
- `outbound.stream.sockopt.tcpMptcp`
- `outbound.stream.sockopt.tcpUserTimeout`
- `outbound.stream.sockopt.trustedXForwardedFor`
- `outbound.stream.sockoptSwitch`
- `outbound.stream.tcp.host`
- `outbound.stream.tcp.path`
- `outbound.stream.tls.alpn`
- `outbound.stream.tls.echConfigList`
- `outbound.stream.tls.fingerprint`
- `outbound.stream.tls.pinnedPeerCertSha256`
- `outbound.stream.tls.serverName`
- `outbound.stream.tls.verifyPeerCertByName`
- `outbound.stream.ws.heartbeatPeriod`
- `outbound.stream.ws.host`
- `outbound.stream.ws.path`
- `outbound.stream.xhttp.host`
- `outbound.stream.xhttp.mode`
- `outbound.stream.xhttp.noGRPCHeader`
- `outbound.stream.xhttp.path`
- `outbound.stream.xhttp.scMaxEachPostBytes`
- `outbound.stream.xhttp.scMinPostsIntervalMs`
- `outbound.stream.xhttp.xPaddingBytes`
- `outbound.stream.xhttp.xmux.cMaxReuseTimes`
- `outbound.stream.xhttp.xmux.hKeepAlivePeriod`
- `outbound.stream.xhttp.xmux.hMaxRequestTimes`
- `outbound.stream.xhttp.xmux.hMaxReusableSecs`
- `outbound.stream.xhttp.xmux.maxConcurrency`
- `outbound.stream.xhttp.xmux.maxConnections`
- `outbound.tag`
- `peer.allowedIPs[index]`
- `peer.endpoint`
- `peer.keepAlive`
- `peer.psk`
- `peer.publicKey`
- `rule.action`
- `rule.domain`
- `rule.qtype`
- `s.packet`
- `s.rand`
- `s.randRange`
- `s.type`

</details>

<a id="template-25"></a>
## form/protocol/anytls.html

[Source template](../web/html/form/protocol/anytls.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Number of Clients | تعداد کاربران | `pages.client.clientCount` |
| Camouflage for the TLS record sizes of the first few records of a session, which is the part a censor can measure without decrypting anything. Each line is one rule: "stop=N" ends padding after the Nth record, and "N=min-max" gives the size range record N is padded into (commas split one record into several). The server's scheme is the authoritative one, so a client connecting with a different scheme is handed this one during the handshake. Leave it empty unless you have a reason: the built-in default is the scheme everyone else uses, and a unique scheme is itself a fingerprint. | پوشاندن اندازه رکوردهای اولیه TLS: هر خط یک قانون است. stop=N پس از رکورد N پوشش را متوقف می‌کند و N=min-max بازه اندازه رکورد را تعیین می‌کند؛ ویرگول یک رکورد را به چند بخش تقسیم می‌کند. الگوی سرور به کلاینت داده می‌شود. معمولاً خالی بگذارید تا الگوی پیش‌فرض استفاده شود؛ الگوی خاص خودش می‌تواند مشخصه قابل تشخیص باشد. | `pages.inboundForm.camouflageForTheTlsRecordSizesOf` |
| One rule per line. Empty is not "no padding": it means the built-in default scheme, which is what most deployments should stay on. | هر خط یک قانون؛ خالی‌بودن یعنی استفاده از الگوی پیش‌فرض، نه حذف پوشش. | `pages.inboundForm.oneRulePerLineEmptyIsNot` |
| Padding Scheme | الگوی پوشش اندازه | `pages.inboundForm.paddingScheme` |
| Password | رمز عبور | `pages.inboundForm.password` |
| Client | کاربر | `pages.inbounds.client` |
| Email | ایمیل | `pages.inbounds.email` |
| AnyTLS requires TLS encryption. A plaintext listener is appropriate only behind a trusted TLS terminator. Exposing it directly to the internet removes encryption and camouflage. | AnyTLS به رمزنگاری TLS نیاز دارد. شنود بدون TLS فقط پشت واسطِ معتبرِ خاتمه‌دهندهٔ TLS مناسب است. دسترسی مستقیم اینترنت به این پورت، رمزنگاری و پوشش ترافیک را حذف می‌کند. | `pages.interfaceExtra.anytlsRequiresTLSEncryptionAPlaintextListenerIs` |
| Clash and mihomo do not export this unsupported AnyTLS combination. Use TCP with TLS for those clients. Raw subscriptions remain available for compatible clients. | این ترکیب AnyTLS در خروجی Clash و mihomo پشتیبانی نمی‌شود. برای این کلاینت‌ها TCP همراه TLS استفاده کنید. ساب خام برای کلاینت سازگار باقی می‌ماند. | `pages.interfaceExtra.clashAndMihomoDoNotExportThisUnsupported` |
| This inbound is not doing TLS | TLS روی این اینباند فعال نیست. | `pages.interfaceExtra.thisInboundIsNotDoingTLS` |


<a id="template-26"></a>
## form/protocol/awg.html

[Source template](../web/html/form/protocol/awg.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| Allow connected clients to reach each other | اجازه ارتباط کاربران متصل با یکدیگر | `pages.inboundForm.allowConnectedClientsToReachEachOther` |
| Also reach clients of other inbounds (both inbounds must enable this) | اجازه ارتباط با کاربران سایر ورودی‌ها؛ باید در هر دو ورودی فعال باشد | `pages.inboundForm.alsoReachClientsOfOtherInboundsBoth` |
| Alternate Endpoint(s) (a relay/CDN host:port) written into the generated client config and QR instead of this server's address. Clients dial the first that works. Leave off to use the panel host. | مقصدهای جایگزین در پیکربندی و کد QR قرار می‌گیرند. کلاینت اولین مقصد قابل اتصال را انتخاب می‌کند. برای استفاده از آدرس پنل، خاموش بگذارید. | `pages.inboundForm.alternateEndpointSARelayCdnHost65` |
| Assigned automatically on save | هنگام ذخیره خودکار تعیین می‌شود | `pages.inboundForm.assignedAutomaticallyOnSave` |
| Auto-managed contiguous block. Grows automatically as clients are added. | بازه پیوسته آدرس‌ها خودکار مدیریت و با افزودن کاربران بزرگ‌تر می‌شود. | `pages.inboundForm.autoManagedContiguousBlockGrowsAutomaticallyAs` |
| Client to Client | ارتباط کاربران با هم | `pages.inboundForm.clientToClient` |
| Cross Inbound | ارتباط بین ورودی‌ها | `pages.inboundForm.crossInbound` |
| DPI-obfuscation parameters. These must match on the client, which the generated config and QR embed automatically, so you rarely need to touch them. The magic headers (H1-H4) are minted by the server. | پارامترهای مبهم‌سازی در برابر DPI باید در کلاینت یکسان باشند. پیکربندی و QR تولیدشده آن‌ها را خودکار دارند؛ معمولاً نیاز به تغییر نیست. سربرگ‌های H1 تا H4 توسط سرور ساخته می‌شوند. | `pages.inboundForm.dpiObfuscationParametersTheseMustMatchOn` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| IP Range | بازه IP | `pages.inboundForm.ipRange` |
| Preshared Key | کلید مشترک | `pages.inboundForm.presharedKey` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| Server Public Key | کلید عمومی سرور | `pages.inboundForm.serverPublicKey` |
| User Limit | محدودیت دستگاه | `pages.inboundForm.userLimit` |
| User Limit Strategy | روش اعمال محدودیت دستگاه | `pages.inboundForm.userLimitStrategy` |
| When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. | وقتی حساب به محدودیت دستگاه رسیده و دستگاه جدید متصل می‌شود، اتصال جدید رد شود یا پذیرفته و قدیمی‌ترین دستگاه همان حساب قطع شود. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts51` |
| Port | پورت | `pages.inbounds.port` |
| Optional extra symmetric protection. The server generates a preshared key per account; no manual key is required. | محافظت متقارنِ اضافی. سرور برای هر حساب کلید مشترک تولید می‌کند؛ نیازی به ورود دستی نیست. | `pages.interface.addAPresharedKeyAnExtraSymmetricLayer` |
| Device slots per account. Each slot gets its own keys, configuration and tunnel IP. Use a separate configuration on each device; reusing one configuration shares a single slot. | تعداد جایگاه دستگاه در هر حساب. هر جایگاه کلید، کانفیگ و IP تونل جدا دارد. روی هر دستگاه از کانفیگ خودش استفاده کنید؛ کپی یک کانفیگ یعنی اشتراک یک جایگاه. | `pages.interface.howManyDEVICESEachAccountMayRunAt` |
| Number of junk packets sent before the AmneziaWG handshake. | تعداد بسته‌های پوششی پیش از دست‌دهی AmneziaWG. | `pages.interface.junkPacketCountSentBeforeTheHandshake` |
| Junk data prepended to the initial handshake packet. | دادهٔ پوششیِ افزوده‌شده به ابتدای بستهٔ آغاز دست‌دهی. | `pages.interface.junkPrependedToTheFirstInitHandshakePacket` |
| Junk data prepended to the handshake response. | دادهٔ پوششیِ افزوده‌شده به پاسخ دست‌دهی. | `pages.interface.junkPrependedToTheSecondResponseHandshakePacket` |
| Server-generated header for the cookie packet. | هدر بستهٔ کوکی؛ سرور تولید می‌کند. | `pages.interface.magicHeaderForTheCookiePacketServerMinted` |
| Server-generated header for the initial handshake. | هدر بستهٔ آغاز دست‌دهی؛ سرور تولید می‌کند. | `pages.interface.magicHeaderForTheInitPacketServerMinted` |
| Server-generated header for the handshake response. | هدر پاسخ دست‌دهی؛ سرور تولید می‌کند. | `pages.interface.magicHeaderForTheResponsePacketServerMinted` |
| Server-generated header for transport packets. | هدر بسته‌های انتقال داده؛ سرور تولید می‌کند. | `pages.interface.magicHeaderForTheTransportPacketServerMinted` |
| Maximum junk packet size, in bytes. | حداکثر اندازهٔ بستهٔ پوششی به بایت. | `pages.interface.maximumSizeBytesOfAJunkPacket` |
| Minimum junk packet size, in bytes. | حداقل اندازهٔ بستهٔ پوششی به بایت. | `pages.interface.minimumSizeBytesOfAJunkPacket` |
| The server public key is generated automatically when the inbound is saved. | کلید عمومی سرور هنگام ذخیرهٔ اینباند خودکار تولید می‌شود. | `pages.interface.theServerSPublicKeyGeneratedAutomaticallyOn` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.clientToClient`
- `inbound.settings.crossInbound`
- `inbound.settings.dns1`
- `inbound.settings.dns2`
- `inbound.settings.jc`
- `inbound.settings.jmax`
- `inbound.settings.jmin`
- `inbound.settings.mtu`
- `inbound.settings.pskEnable`
- `inbound.settings.s1`
- `inbound.settings.s2`
- `inbound.settings.userLimitStrategy`
- `row.dest`
- `row.port`
- `row.remark`
- `vpnExternalProxy`

</details>

<a id="template-27"></a>
## form/protocol/dokodemo.html

[Source template](../web/html/form/protocol/dokodemo.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Destination Port | پورت مقصد | `pages.inbounds.destinationPort` |
| Network | شبکه | `pages.inbounds.network` |
| Port | پورت | `pages.inbounds.port` |
| Port Mapping | پورت‌های نظیر | `pages.inbounds.portMap` |
| Target Address | آدرس مقصد | `pages.inbounds.targetAddress` |
| Follow Redirect | ریدایرکت را دنبال کنید | `pages.interface.followRedirect` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.address`
- `inbound.settings.followRedirect`
- `inbound.settings.network`
- `inbound.settings.port`
- `pm.name`
- `pm.value`

</details>

<a id="template-28"></a>
## form/protocol/gre.html

[Source template](../web/html/form/protocol/gre.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| 0 = kernel default | صفر = پیش‌فرض کرنل | `pages.inboundForm.0KernelDefault` |
| Allow connected clients to reach each other | اجازه ارتباط کاربران متصل با یکدیگر | `pages.inboundForm.allowConnectedClientsToReachEachOther` |
| Allow Unencrypted | اجازه اتصال بدون رمزنگاری | `pages.inboundForm.allowUnencrypted` |
| Also accept GRE wrapped in UDP (FOU), for peers behind a NAT that cannot pass protocol 47. LINUX AND OPENWRT ONLY: MikroTik, Cisco and Keenetic do not implement FOU, which is why this is separate from the IPsec switch rather than bundled with it. Peers that do not use it are unaffected. Requires the peer's public IP to be filled in on the account: a peer left blank (dynamic) is always served over plain GRE, because UDP-wrapped traffic carries nothing the server can learn a changing address from. | پذیرش GRE درون UDP با FOU برای NATهایی که پروتکل ۴۷ را عبور نمی‌دهند؛ فقط Linux و OpenWrt پشتیبانی می‌شوند. MikroTik، Cisco و Keenetic آن را ندارند. آدرس عمومی روتر مقابل باید در حساب مشخص باشد؛ مقصد با آدرس پویا همچنان GRE ساده خواهد بود. | `pages.inboundForm.alsoAcceptGreWrappedInUdpFou` |
| Also reach clients of other inbounds (both inbounds must enable this) | اجازه ارتباط با کاربران سایر ورودی‌ها؛ باید در هر دو ورودی فعال باشد | `pages.inboundForm.alsoReachClientsOfOtherInboundsBoth` |
| Assigned automatically on save | هنگام ذخیره خودکار تعیین می‌شود | `pages.inboundForm.assignedAutomaticallyOnSave` |
| Auto-managed contiguous block. Grows automatically as clients are added. | بازه پیوسته آدرس‌ها خودکار مدیریت و با افزودن کاربران بزرگ‌تر می‌شود. | `pages.inboundForm.autoManagedContiguousBlockGrowsAutomaticallyAs` |
| Client to Client | ارتباط کاربران با هم | `pages.inboundForm.clientToClient` |
| Cross Inbound | ارتباط بین ورودی‌ها | `pages.inboundForm.crossInbound` |
| FOU Port | پورت FOU | `pages.inboundForm.fouPort` |
| IP Range | بازه IP | `pages.inboundForm.ipRange` |
| IPsec PSK | کلید مشترک IPsec | `pages.inboundForm.ipsecPsk` |
| Keep accepting tunnels that arrive WITHOUT IPsec. Turn this off to require encryption: bare protocol-47 packets are then dropped, so any router still configured for plain GRE stops working. Leave it on while migrating existing customers over. | پذیرش تونل‌های بدون IPsec؛ اگر خاموش شود، بسته‌های ساده پروتکل ۴۷ رد می‌شوند و روترهای GRE بدون رمزنگاری قطع خواهند شد. هنگام انتقال کاربران فعلی، روشن نگه دارید. | `pages.inboundForm.keepAcceptingTunnelsThatArriveWithoutIpsec` |
| Leave at 0 to let the kernel pick, which is almost always right: the correct value differs per mode (1476 for plain GRE, less under FOU or IPsec) and the kernel already knows which one applies. GRE does not negotiate MTU, so set it on the router too if you override it. | صفر یعنی انتخاب توسط کرنل. مقدار مناسب به GRE ساده، FOU یا IPsec بستگی دارد و معمولاً انتخاب خودکار مناسب است. در صورت تعیین دستی، همان MTU را روی روتر هم تنظیم کنید؛ GRE آن را مذاکره نمی‌کند. | `pages.inboundForm.leaveAt0ToLetTheKernel` |
| Outer TTL of the encapsulated packets. | TTL بسته بیرونی تونل | `pages.inboundForm.outerTtlOfTheEncapsulatedPackets` |
| peer routers | روترهای مقابل | `pages.inboundForm.peerRouters` |
| UDP encapsulation | کپسوله‌سازی UDP | `pages.inboundForm.udpEncapsulation` |
| UDP port the FOU listener binds. Must match encap-dport on the peer. | پورت UDP سرویس FOU؛ باید با encap-dport روتر مقابل یکسان باشد. | `pages.inboundForm.udpPortTheFouListenerBindsMust` |
| User Limit | محدودیت دستگاه | `pages.inboundForm.userLimit` |
| Wrap the tunnel in IPsec (ESP transport mode) on the panel's shared strongSwan daemon. On the router this is an IPsec peer plus a policy for protocol GRE with tunnel=no. | پوشاندن تونل با IPsec در حالت انتقال ESP روی strongSwan مشترک پنل. روی روتر، یک طرف IPsec و قانون GRE با tunnel=no لازم است. | `pages.inboundForm.wrapTheTunnelInIpsecEspTransport` |
| Peer routers allowed per account. Each uses one tunnel address. Configure each peer’s public IP on the client account. Zero reserves 16 slots; maximum 64. | تعداد روترهای مجاز در هر حساب؛ هرکدام یک IP تونل می‌گیرند. IP عمومی هر روتر را در حساب وارد کنید. مقدار صفر 16 جایگاه رزرو می‌کند؛ حداکثر 64. | `pages.interface.howManyPeerROUTERSEachAccountMayAttach` |
| Preshared key for router authentication. A key is generated automatically; replace it if you need a different key. | کلید مشترک برای احراز هویت روتر. خودکار ساخته می‌شود؛ در صورت نیاز تغییرش دهید. | `pages.interface.thePreSharedKeyTheRouterMustPresent` |
| FOU (UDP encapsulation) | FOU (کپسوله کردن UDP) | `pages.interfaceExtra.fouUDPEncapsulation` |
| IPsec Pre-Shared Key | کلید از پیش مشترک IPsec | `pages.interfaceExtra.ipsecPreSharedKey` |
| IPsec | IPsec | `pages.xray.outbound.vpnOutIpsec` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.allowRaw`
- `inbound.settings.clientToClient`
- `inbound.settings.crossInbound`
- `inbound.settings.fouEnable`
- `inbound.settings.fouPort`
- `inbound.settings.ipsecEnable`
- `inbound.settings.ipsecPsk`
- `inbound.settings.mtu`
- `inbound.settings.ttl`

</details>

<a id="template-29"></a>
## form/protocol/http.html

[Source template](../web/html/form/protocol/http.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Allow Transparent | شفافیت مجاز است | `pages.interface.allowTransparent` |
| Password | رمزعبور | `password` |
| Username | نام‌کاربری | `username` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `account.pass`
- `account.user`
- `inbound.settings.allowTransparent`

</details>

<a id="template-30"></a>
## form/protocol/hysteria.html

[Source template](../web/html/form/protocol/hysteria.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Number of Clients | تعداد کاربران | `pages.client.clientCount` |
| Auth | احراز هویت | `pages.inboundForm.auth` |
| Client | کاربر | `pages.inbounds.client` |
| Email | ایمیل | `pages.inbounds.email` |
| Version | نسخه | `pages.inbounds.stream.tcp.version` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.version`

</details>

<a id="template-31"></a>
## form/protocol/ikev2.html

[Source template](../web/html/form/protocol/ikev2.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| None | هیچ | `none` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. | نمایش آدرس جایگزین سرور، مانند میزبان رله یا فوروارد پورت، در مشخصات اتصال و اطلاعات حساب؛ برای هر مقصد یک مورد اضافه کنید. | `pages.inboundForm.advertiseAnAlternateServerAddressARelay` |
| Allow connected clients to reach each other | اجازه ارتباط کاربران متصل با یکدیگر | `pages.inboundForm.allowConnectedClientsToReachEachOther` |
| Also reach clients of other inbounds (both inbounds must enable this) | اجازه ارتباط با کاربران سایر ورودی‌ها؛ باید در هر دو ورودی فعال باشد | `pages.inboundForm.alsoReachClientsOfOtherInboundsBoth` |
| Assigned automatically on save | هنگام ذخیره خودکار تعیین می‌شود | `pages.inboundForm.assignedAutomaticallyOnSave` |
| Authentication Mode | روش احراز هویت | `pages.inboundForm.authenticationMode` |
| Auto-managed contiguous block (10.6.x). Grows automatically as clients are added. | بازه پیوسته آدرس‌ها در 10.6.x به‌صورت خودکار مدیریت و با افزودن کاربران بزرگ‌تر می‌شود. | `pages.inboundForm.autoManagedContiguousBlock106X` |
| Certificate Source | منبع گواهی | `pages.inboundForm.certificateSource` |
| Client to Client | ارتباط کاربران با هم | `pages.inboundForm.clientToClient` |
| Content | محتوا | `pages.inboundForm.content` |
| Cross Inbound | ارتباط بین ورودی‌ها | `pages.inboundForm.crossInbound` |
| EAP-MSCHAPv2 (username/password) | EAP-MSCHAPv2؛ نام کاربری و رمز | `pages.inboundForm.eapMschapv2UsernamePassword` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| Generate | تولید | `pages.inboundForm.generate` |
| Generate Self-Signed Cert | ساخت گواهی خودامضا | `pages.inboundForm.generateSelfSignedCert` |
| How clients authenticate. EAP-MSCHAPv2 uses each account's username/password. PSK uses one shared secret for everyone. EAP-TLS requires a client certificate per device. | EAP-MSCHAPv2 از نام کاربری و رمز هر حساب استفاده می‌کند. PSK یک کلید مشترک برای همه دارد. EAP-TLS به گواهی کاربر برای هر دستگاه نیاز دارد. | `pages.inboundForm.howClientsAuthenticateEapMschapv2UsesEach` |
| IP Range | بازه IP | `pages.inboundForm.ipRange` |
| Mutual certificate (EAP-TLS) | گواهی دوطرفه؛ EAP-TLS | `pages.inboundForm.mutualCertificateEapTls` |
| Path | مسیر فایل | `pages.inboundForm.path` |
| PSK (shared secret) | PSK؛ کلید مشترک | `pages.inboundForm.pskSharedSecret` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| TLS Certificate | گواهی TLS | `pages.inboundForm.tlsCertificate` |
| User Limit | محدودیت دستگاه | `pages.inboundForm.userLimit` |
| User Limit Strategy | روش اعمال محدودیت دستگاه | `pages.inboundForm.userLimitStrategy` |
| When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. | وقتی حساب به محدودیت دستگاه رسیده و دستگاه جدید متصل می‌شود، اتصال جدید رد شود یا پذیرفته و قدیمی‌ترین دستگاه همان حساب قطع شود. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts51` |
| Port | پورت | `pages.inbounds.port` |
| Certificate | گواهی | `pages.inbounds.useManagedCert` |
| auto-detect server IP | سرور تشخیص خودکار IP | `pages.interface.autoDetectServerIP` |
| Certificate Path | مسیر گواهینامه | `pages.interface.certificatePath` |
| Key Path | مسیر کلیدی | `pages.interface.keyPath` |
| Server Address (SAN) | آدرس سرور (SAN) | `pages.interface.serverAddressSAN` |
| Server Certificate | گواهی سرور | `pages.interface.serverCertificate` |
| Server Key | کلید سرور | `pages.interface.serverKey` |
| shared secret for all clients | راز مشترک برای همه مشتریان | `pages.interface.sharedSecretForAllClients` |
| Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. | حداکثر دستگاه‌های هم‌زمان هر حساب، هرکدام با IP تونل جدا. پیش‌فرض 10 و حداکثر 64 است. صفر یعنی رزرو 16 آدرس، نه نامحدود. | `pages.interface.simultaneousDevicesPerAccountEachGetsItsOwn` |
| Use the panel's TLS certificate paths | از مسیرهای گواهی TLS پانل استفاده کنید | `pages.interface.useThePanelSTLSCertificatePaths` |
| All devices use the same preshared key. This inbound has one account that owns routing, traffic quota and device limits. Edit that account normally; devices do not enter separate usernames or passwords. | همهٔ دستگاه‌ها کلید مشترک یکسان دارند. مسیریابی، مصرف، سهمیه و سقف دستگاه به همان یک حساب اینباند تعلق دارد. حساب را عادی ویرایش کنید؛ دستگاه‌ها نام کاربری یا رمز جدا وارد نمی‌کنند. | `pages.interfaceExtra.allDevicesUseTheSamePresharedKeyThis` |
| PSK uses one shared key for every device | در حالت PSK، همهٔ دستگاه‌ها از یک کلید مشترک استفاده می‌کنند. | `pages.interfaceExtra.pskUsesOneSharedKeyForEveryDevice` |
| Expired | منقضی شده | `pages.settings.ssl.expired` |
| Self-signed | خودامضا | `pages.settings.ssl.selfSigned` |
| Pre-Shared Key | کلید مشترک | `pages.xray.outbound.vpnOutPsk` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.authMode`
- `inbound.settings.certificate`
- `inbound.settings.certificateFile`
- `inbound.settings.clientToClient`
- `inbound.settings.crossInbound`
- `inbound.settings.dns1`
- `inbound.settings.dns2`
- `inbound.settings.key`
- `inbound.settings.keyFile`
- `inbound.settings.mtu`
- `inbound.settings.psk`
- `inbound.settings.serverAddr`
- `inbound.settings.tlsUseFile`
- `inbound.settings.userLimitStrategy`
- `row.dest`
- `row.port`
- `row.remark`
- `vpnExternalProxy`

</details>

<a id="template-32"></a>
## form/protocol/l2tp.html

[Source template](../web/html/form/protocol/l2tp.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. | نمایش آدرس جایگزین سرور، مانند میزبان رله یا فوروارد پورت، در مشخصات اتصال و اطلاعات حساب؛ برای هر مقصد یک مورد اضافه کنید. | `pages.inboundForm.advertiseAnAlternateServerAddressARelay` |
| Allow clients to connect without IPsec encryption (raw L2TP on port 1701) | اجازه اتصال بدون رمزنگاری IPsec؛ اتصال L2TP ساده روی پورت ۱۷۰۱ | `pages.inboundForm.allowClientsToConnectWithoutIpsecEncryption` |
| Allow connected clients to reach each other | اجازه ارتباط کاربران متصل با یکدیگر | `pages.inboundForm.allowConnectedClientsToReachEachOther` |
| Allow Raw (no PSK) | اجازه اتصال ساده؛ بدون PSK | `pages.inboundForm.allowRawNoPsk` |
| Also reach clients of other inbounds (both inbounds must enable this) | اجازه ارتباط با کاربران سایر ورودی‌ها؛ باید در هر دو ورودی فعال باشد | `pages.inboundForm.alsoReachClientsOfOtherInboundsBoth` |
| Client to Client | ارتباط کاربران با هم | `pages.inboundForm.clientToClient` |
| Cross Inbound | ارتباط بین ورودی‌ها | `pages.inboundForm.crossInbound` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| IP Range | بازه IP | `pages.inboundForm.ipRange` |
| IPsec PSK | کلید مشترک IPsec | `pages.inboundForm.ipsecPsk` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| User Limit | محدودیت دستگاه | `pages.inboundForm.userLimit` |
| User Limit Strategy | روش اعمال محدودیت دستگاه | `pages.inboundForm.userLimitStrategy` |
| When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. | وقتی حساب به محدودیت دستگاه رسیده و دستگاه جدید متصل می‌شود، اتصال جدید رد شود یا پذیرفته و قدیمی‌ترین دستگاه همان حساب قطع شود. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts51` |
| Port | پورت | `pages.inbounds.port` |
| Leave blank to assign a range automatically. A new range is added when the current range is full. | برای اختصاص خودکار محدوده، خالی بگذارید. با پرشدن محدودهٔ فعلی، محدودهٔ تازه اضافه می‌شود. | `pages.interface.leaveEmptyToAutoAssignANewRange` |
| Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. | حداکثر دستگاه‌های هم‌زمان هر حساب، هرکدام با IP تونل جدا. پیش‌فرض 10 و حداکثر 64 است. صفر یعنی رزرو 16 آدرس، نه نامحدود. | `pages.interface.simultaneousDevicesPerAccountEachGetsItsOwn` |
| IPsec | IPsec | `pages.xray.outbound.vpnOutIpsec` |
| Pre-Shared Key | کلید مشترک | `pages.xray.outbound.vpnOutPsk` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.allowRaw`
- `inbound.settings.clientToClient`
- `inbound.settings.crossInbound`
- `inbound.settings.dns1`
- `inbound.settings.dns2`
- `inbound.settings.ipRanges[index]`
- `inbound.settings.ipsecEnable`
- `inbound.settings.ipsecPsk`
- `inbound.settings.mtu`
- `inbound.settings.userLimitStrategy`
- `row.dest`
- `row.port`
- `row.remark`
- `vpnExternalProxy`

</details>

<a id="template-33"></a>
## form/protocol/mtproto.html

[Source template](../web/html/form/protocol/mtproto.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| Alternate Endpoint(s) (a relay/CDN host:port) written into every account's tg:// links instead of this server's address. An account with its own External Proxy set uses that instead of this. Leave off to use the panel host. | مقصدهای جایگزین به شکل میزبان و پورت رله یا CDN در لینک‌های tg:// قرار می‌گیرند. پراکسی خارجی اختصاصی حساب اولویت دارد. برای استفاده از آدرس پنل، خاموش بگذارید. | `pages.inboundForm.alternateEndpointSARelayCdnHost` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| Port | پورت | `pages.inbounds.port` |
| An ad tag only counts if traffic goes through the Telegram middle-proxy relays, and that path is a property of the proxy process. While it is set, every account on this inbound egresses directly from this server and your outbound routing rules do not apply to any of them. Telegram derives the middle-proxy session key from the outgoing IP and port of this server, so sending that traffic through Xray would change the port and break the handshake. Clear the Ad Tag to route this inbound through Xray. | برچسب تبلیغ تنها زمانی شمرده می‌شود که ترافیک از رله‌های میانی تلگرام عبور کند و این مسیر ویژگی خود پروسه پروکسی است. تا وقتی برچسب تنظیم شده، همه حساب‌های این ورودی مستقیم از همین سرور خارج می‌شوند و قواعد مسیریابی خروجی شما روی هیچ‌کدام اعمال نمی‌شود. تلگرام کلید نشست پروکسی میانی را از آی‌پی و پورت خروجی همین سرور می‌سازد، بنابراین عبور دادن آن ترافیک از Xray پورت را عوض می‌کند و دست‌دهی را می‌شکند. برای مسیریابی این ورودی از طریق Xray برچسب تبلیغ را پاک کنید. | `pages.xray.mtproto.adtagRoutingOffDesc` |
| Ad Tag turns off Xray routing for this inbound | برچسب تبلیغ مسیریابی Xray را برای این ورودی خاموش می‌کند | `pages.xray.mtproto.adtagRoutingOffTitle` |
| Classic Mode | حالت کلاسیک | `pages.xray.mtproto.modeClassic` |
| The original obfuscated transport (no secret prefix). Widely supported but the easiest for DPI to fingerprint. Off means the proxy refuses the plain secret. | ترابری مبهم‌سازی‌شده اصلی (بدون پیشوند در سکرت). پشتیبانی گسترده‌ای دارد اما شناسایی آن برای DPI از همه ساده‌تر است. خاموش یعنی پروکسی سکرت ساده را نمی‌پذیرد. | `pages.xray.mtproto.modeClassicDesc` |
| Secure Mode (dd) | حالت امن (dd) | `pages.xray.mtproto.modeSecure` |
| Random-padding mode (dd secret prefix). Hides packet-length patterns from DPI. | حالت لایه‌گذاری تصادفی (پیشوند dd در سکرت). الگوی طول بسته‌ها را از دید DPI پنهان می‌کند. | `pages.xray.mtproto.modeSecureDesc` |
| FakeTLS Mode (ee) | حالت FakeTLS (ee) | `pages.xray.mtproto.modeTls` |
| FakeTLS (ee secret prefix): traffic looks like an ordinary HTTPS session to the domain below. The most censorship-resistant mode. | FakeTLS (پیشوند ee در سکرت): ترافیک شبیه یک نشست معمولی HTTPS به دامنه زیر دیده می‌شود. مقاوم‌ترین حالت در برابر سانسور. | `pages.xray.mtproto.modeTlsDesc` |
| FakeTLS Domain | دامنه FakeTLS | `pages.xray.mtproto.tlsDomain` |
| The domain the FakeTLS links impersonate, encoded into every ee secret on this inbound. Pick a real, reachable HTTPS site that is plausible and not itself blocked. Changing it invalidates the ee links already handed out. | دامنه‌ای که لینک‌های FakeTLS خود را جای آن جا می‌زنند و درون هر سکرت ee این ورودی کدگذاری می‌شود. یک سایت HTTPS واقعی، در دسترس، باورپذیر و فیلترنشده انتخاب کنید. تغییر آن لینک‌های ee که قبلا داده‌اید را باطل می‌کند. | `pages.xray.mtproto.tlsDomainDesc` |
| User Limit | محدودیت کاربر | `pages.xray.mtproto.userLimit` |
| Max simultaneous client IPs per account, enforced by the proxy itself (the excess connection is refused). The default is 10; 0 is not unlimited, it allows 16. Devices sharing one IP behind NAT count as one. | بیشترین آی‌پی همزمان برای هر حساب که خود پروکسی آن را اعمال می‌کند (اتصال اضافی رد می‌شود). مقدار پیش‌فرض ۱۰ است؛ مقدار ۰ بدون محدودیت نیست و ۱۶ را مجاز می‌کند. دستگاه‌هایی که پشت NAT یک آی‌پی مشترک دارند یکی حساب می‌شوند. | `pages.xray.mtproto.userLimitDesc` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.tlsDomain`
- `mtprotoExternalProxy`
- `row.dest`
- `row.port`
- `row.remark`

</details>

<a id="template-34"></a>
## form/protocol/naive.html

[Source template](../web/html/form/protocol/naive.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Number of Clients | تعداد کاربران | `pages.client.clientCount` |
| 404 Not Found | ۴۰۴؛ صفحه پیدا نشد | `pages.inboundForm.404NotFound` |
| A directory on this server, served as a static site. It needs an index.html or the root path returns a directory listing, which no real website does. Everything in the directory is publicly readable, so do not point it at anything you would not publish. | پوشه سایت روی این سرور؛ بهتر است index.html داشته باشد تا به‌جای صفحه اصلی فهرست فایل‌ها نمایش داده نشود. همه فایل‌های پوشه عمومی خواهند بود؛ فقط محتوای قابل انتشار را انتخاب کنید. | `pages.inboundForm.aDirectoryOnThisServerServedAs` |
| Directory | پوشه | `pages.inboundForm.directory` |
| Fixed String | متن ثابت | `pages.inboundForm.fixedString` |
| Masquerade | پوشش ظاهری | `pages.inboundForm.masquerade` |
| Network | شبکه | `pages.inboundForm.network` |
| Password | رمز عبور | `pages.inboundForm.password` |
| Response Body | محتوای پاسخ | `pages.inboundForm.responseBody` |
| Returned verbatim for every path, so the whole site is one page. Fine as a quick placeholder, weak as camouflage: a host that answers every URL with identical bytes is easy to spot. | متن بدون تغییر برای همه مسیرها نمایش داده می‌شود. برای آزمایش مناسب است، اما یکسان‌بودن پاسخ همه آدرس‌ها پوشش قابل تشخیصی ایجاد می‌کند. | `pages.inboundForm.returnedVerbatimForEveryPathSoThe` |
| Reverse Proxy | پراکسی معکوس | `pages.inboundForm.reverseProxy` |
| Static Files | فایل‌های ثابت | `pages.inboundForm.staticFiles` |
| TCP,UDP (both) | TCP و UDP؛ هر دو | `pages.inboundForm.tcpUdpBoth` |
| The site to relay. Pick one that is plausible for this server's hostname, loads quickly and is not itself blocked where your users are: every unauthenticated request, including a censor's, is fetched live from it. Requests are made from this server, so its address is what the upstream site sees. | سایتی برای نمایش از طریق پراکسی؛ بهتر است با دامنه سرور سازگار، سریع و برای کاربران قابل دسترسی باشد. هر درخواست بدون احراز هویت به‌صورت زنده از آن دریافت می‌شود و سایت مقصد آدرس این سرور را می‌بیند. | `pages.inboundForm.theSiteToRelayPickOneThat` |
| Type | نوع | `pages.inboundForm.type` |
| Upstream URL | آدرس سایت مقصد | `pages.inboundForm.upstreamUrl` |
| Username | نام کاربری | `pages.inboundForm.username` |
| What unauthenticated visitors get. 404 returns a plain Not Found. Static Files serves a directory from this server's disk. Reverse Proxy fetches a real site and relays it, which is the most convincing option and the one to pick if you have a site to point at. Fixed String returns one canned body for every path. | پاسخ به بازدیدکننده بدون احراز هویت: خطای ۴۰۴، فایل‌های یک پوشه روی سرور، پراکسی معکوس به سایت واقعی، یا متن ثابت برای تمام مسیرها. پراکسی معکوس به سایت مناسب، ظاهر طبیعی‌تری دارد. | `pages.inboundForm.whatUnauthenticatedVisitorsGet404ReturnsA` |
| Which HTTP version the listener speaks. TCP serves HTTP/2 over TLS, which is what the naive client uses by default and what blends in everywhere. UDP serves HTTP/3 over QUIC: faster on a lossy path, but some networks throttle or block UDP/443 outright. Serving both lets a client pick and fall back on its own. | TCP از HTTP/2 روی TLS استفاده می‌کند و پیش‌فرض کلاینت Naive است. UDP از HTTP/3 روی QUIC استفاده می‌کند که روی مسیرهای دارای افت بسته سریع‌تر است؛ برخی شبکه‌ها UDP/443 را محدود می‌کنند. فعال‌بودن هر دو، انتخاب و جایگزینی خودکار را ممکن می‌کند. | `pages.inboundForm.whichHttpVersionTheListenerSpeaksTcp` |
| Client | کاربر | `pages.inbounds.client` |
| Email | ایمیل | `pages.inbounds.email` |
| NaiveProxy uses HTTP Basic authentication. Base64 encoding is not encryption. A plaintext listener belongs only behind a trusted TLS terminator; exposing it to the internet reveals account passwords. | NaiveProxy از HTTP Basic استفاده می‌کند. Base64 فقط کدگذاری است، نه رمزنگاری. پورت بدون TLS را فقط پشت واسط معتبرِ TLS قرار دهید؛ دسترسی مستقیم اینترنت، رمز حساب‌ها را آشکار می‌کند. | `pages.interfaceExtra.naiveproxyUsesHTTPBasicAuthenticationBase64EncodingIs` |
| Without TLS, every account password is sent in the clear | بدون TLS، رمز همهٔ حساب‌ها بدون رمزنگاری فرستاده می‌شود. | `pages.interfaceExtra.withoutTLSEveryAccountPasswordIsSentIn` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.masquerade.file`
- `inbound.settings.masquerade.string`
- `inbound.settings.masquerade.type`
- `inbound.settings.masquerade.url`
- `inbound.settings.network`

</details>

<a id="template-35"></a>
## form/protocol/openconnect.html

[Source template](../web/html/form/protocol/openconnect.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| None | هیچ | `none` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. | نمایش آدرس جایگزین سرور، مانند میزبان رله یا فوروارد پورت، در مشخصات اتصال و اطلاعات حساب؛ برای هر مقصد یک مورد اضافه کنید. | `pages.inboundForm.advertiseAnAlternateServerAddressARelay` |
| Allow connected clients to reach each other | اجازه ارتباط کاربران متصل با یکدیگر | `pages.inboundForm.allowConnectedClientsToReachEachOther` |
| Also reach clients of other inbounds (both inbounds must enable this) | اجازه ارتباط با کاربران سایر ورودی‌ها؛ باید در هر دو ورودی فعال باشد | `pages.inboundForm.alsoReachClientsOfOtherInboundsBoth` |
| Assigned automatically on save | هنگام ذخیره خودکار تعیین می‌شود | `pages.inboundForm.assignedAutomaticallyOnSave` |
| Auto-managed contiguous block (10.4.x). Grows automatically as clients are added. | بازه پیوسته آدرس‌ها در 10.4.x به‌صورت خودکار مدیریت و با افزودن کاربران بزرگ‌تر می‌شود. | `pages.inboundForm.autoManagedContiguousBlock104X` |
| Certificate Source | منبع گواهی | `pages.inboundForm.certificateSource` |
| Client to Client | ارتباط کاربران با هم | `pages.inboundForm.clientToClient` |
| Content | محتوا | `pages.inboundForm.content` |
| Cross Inbound | ارتباط بین ورودی‌ها | `pages.inboundForm.crossInbound` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| Generate Self-Signed Cert | ساخت گواهی خودامضا | `pages.inboundForm.generateSelfSignedCert` |
| IP Range | بازه IP | `pages.inboundForm.ipRange` |
| Path | مسیر فایل | `pages.inboundForm.path` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| TLS Certificate | گواهی TLS | `pages.inboundForm.tlsCertificate` |
| User Limit | محدودیت دستگاه | `pages.inboundForm.userLimit` |
| User Limit Strategy | روش اعمال محدودیت دستگاه | `pages.inboundForm.userLimitStrategy` |
| When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. | وقتی حساب به محدودیت دستگاه رسیده و دستگاه جدید متصل می‌شود، اتصال جدید رد شود یا پذیرفته و قدیمی‌ترین دستگاه همان حساب قطع شود. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts51` |
| Port | پورت | `pages.inbounds.port` |
| Certificate | گواهی | `pages.inbounds.useManagedCert` |
| Certificate Path | مسیر گواهینامه | `pages.interface.certificatePath` |
| Key Path | مسیر کلیدی | `pages.interface.keyPath` |
| Server Certificate | گواهی سرور | `pages.interface.serverCertificate` |
| Server Key | کلید سرور | `pages.interface.serverKey` |
| Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. | حداکثر دستگاه‌های هم‌زمان هر حساب، هرکدام با IP تونل جدا. پیش‌فرض 10 و حداکثر 64 است. صفر یعنی رزرو 16 آدرس، نه نامحدود. | `pages.interface.simultaneousDevicesPerAccountEachGetsItsOwn` |
| Use the panel's TLS certificate paths | از مسیرهای گواهی TLS پانل استفاده کنید | `pages.interface.useThePanelSTLSCertificatePaths` |
| Expired | منقضی شده | `pages.settings.ssl.expired` |
| Self-signed | خودامضا | `pages.settings.ssl.selfSigned` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.certificate`
- `inbound.settings.certificateFile`
- `inbound.settings.clientToClient`
- `inbound.settings.crossInbound`
- `inbound.settings.dns1`
- `inbound.settings.dns2`
- `inbound.settings.key`
- `inbound.settings.keyFile`
- `inbound.settings.mtu`
- `inbound.settings.tlsUseFile`
- `inbound.settings.userLimitStrategy`
- `row.dest`
- `row.port`
- `row.remark`
- `vpnExternalProxy`

</details>

<a id="template-36"></a>
## form/protocol/openvpn.html

[Source template](../web/html/form/protocol/openvpn.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| AEAD, modern | AEAD؛ جدید | `pages.inboundForm.aeadModern` |
| All Devices | همه دستگاه‌ها | `pages.inboundForm.allDevices` |
| Allow connected clients to reach each other | اجازه ارتباط کاربران متصل با یکدیگر | `pages.inboundForm.allowConnectedClientsToReachEachOther` |
| Also reach clients of other inbounds (both inbounds must enable this) | اجازه ارتباط با کاربران سایر ورودی‌ها؛ باید در هر دو ورودی فعال باشد | `pages.inboundForm.alsoReachClientsOfOtherInboundsBoth` |
| Assigned automatically on save | هنگام ذخیره خودکار تعیین می‌شود | `pages.inboundForm.assignedAutomaticallyOnSave` |
| CBC, legacy | CBC؛ قدیمی | `pages.inboundForm.cbcLegacy` |
| Certificate Source | منبع گواهی | `pages.inboundForm.certificateSource` |
| Certificates | گواهی‌ها | `pages.inboundForm.certificates` |
| Client Config | پیکربندی کاربر | `pages.inboundForm.clientConfig` |
| Client to Client | ارتباط کاربران با هم | `pages.inboundForm.clientToClient` |
| Content | محتوا | `pages.inboundForm.content` |
| Content: paste or generate PEM stored in the panel. File Paths: point OpenVPN at existing cert files already on the server — nothing is generated or written. | محتوا: گواهی PEM را وارد یا تولید کنید تا در پنل ذخیره شود. مسیر فایل: از گواهی‌های موجود روی سرور استفاده می‌شود و چیزی تولید یا نوشته نمی‌شود. | `pages.inboundForm.contentPasteOrGeneratePemStoredIn` |
| Cross Inbound | ارتباط بین ورودی‌ها | `pages.inboundForm.crossInbound` |
| Custom | سفارشی | `pages.inboundForm.custom` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| File Paths | مسیر فایل‌ها | `pages.inboundForm.filePaths` |
| Friendly Name | نام نمایشی | `pages.inboundForm.friendlyName` |
| Generate Self-Signed CA | ساخت CA خودامضا | `pages.inboundForm.generateSelfSignedCa` |
| IP Range | بازه IP | `pages.inboundForm.ipRange` |
| Name shown for the imported profile in OpenVPN Connect, written into the .ovpn as `setenv FRIENDLY_NAME`. Leave blank to omit it, and the app falls back to the file name. | نام پروفایل در OpenVPN Connect با دستور setenv FRIENDLY_NAME داخل فایل .ovpn نوشته می‌شود. اگر خالی بماند، برنامه نام فایل را نمایش می‌دهد. | `pages.inboundForm.nameShownForTheImportedProfileIn` |
| New Devices | دستگاه‌های جدید | `pages.inboundForm.newDevices` |
| Old Devices | دستگاه‌های قدیمی | `pages.inboundForm.oldDevices` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| TCP Config (.ovpn) | پیکربندی TCP (.ovpn) | `pages.inboundForm.tcpConfigOvpn` |
| UDP Config (.ovpn) | پیکربندی UDP (.ovpn) | `pages.inboundForm.udpConfigOvpn` |
| User Limit | محدودیت دستگاه | `pages.inboundForm.userLimit` |
| User Limit Strategy | روش اعمال محدودیت دستگاه | `pages.inboundForm.userLimitStrategy` |
| When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. | وقتی حساب به محدودیت دستگاه رسیده و دستگاه جدید متصل می‌شود، اتصال جدید رد شود یا پذیرفته و قدیمی‌ترین دستگاه همان حساب قطع شود. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts51` |
| Wrap the TLS control channel in a pre-shared key, which hides the handshake from probes. Optional: turn it off and no key is needed. Changing this on a live inbound means every client must re-import its profile. | کانال کنترل TLS با کلید مشترک پوشانده می‌شود تا دست‌دهی کمتر قابل تشخیص باشد. اختیاری است؛ در حالت خاموش کلید لازم نیست. تغییر آن روی ورودی فعال، نیاز به واردکردن دوباره پروفایل در تمام کلاینت‌ها دارد. | `pages.inboundForm.wrapTheTlsControlChannelInA` |
| Port | پورت | `pages.inbounds.port` |
| Auto-generated | به صورت خودکار تولید می شود | `pages.interface.autoGenerated` |
| Auto-generated from CA | تولید خودکار از CA | `pages.interface.autoGeneratedFromCA` |
| Automatically managed address block. UDP uses 10.2.x and TCP uses the corresponding 10.3.x range. The block grows as clients are added. | محدودهٔ آدرس خودکار است. UDP از 10.2.x و TCP از محدودهٔ متناظر 10.3.x استفاده می‌کند. با افزودن کاربر، محدوده بزرگ‌تر می‌شود. | `pages.interface.autoManagedContiguousBlockUDPShownTCPMirrors` |
| CA Certificate File | فایل گواهی CA | `pages.interface.caCertificateFile` |
| CA Key | کلید CA | `pages.interface.caKey` |
| Mode | حالت | `pages.interface.mode` |
| Server Certificate | گواهی سرور | `pages.interface.serverCertificate` |
| Server Certificate File | فایل گواهی سرور | `pages.interface.serverCertificateFile` |
| Server Key | کلید سرور | `pages.interface.serverKey` |
| Server Key File | فایل کلید سرور | `pages.interface.serverKeyFile` |
| Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. | حداکثر دستگاه‌های هم‌زمان هر حساب، هرکدام با IP تونل جدا. پیش‌فرض 10 و حداکثر 64 است. صفر یعنی رزرو 16 آدرس، نه نامحدود. | `pages.interface.simultaneousDevicesPerAccountEachGetsItsOwn` |
| TLS-Crypt Key File | فایل کلید TLS-Crypt | `pages.interface.tlsCryptKeyFile` |
| CA Certificate | گواهی CA | `pages.xray.outbound.vpnOutCaCert` |
| tls-crypt Key | کلید tls-crypt | `pages.xray.outbound.vpnOutTlsCrypt` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.caCert`
- `inbound.settings.caCertFile`
- `inbound.settings.caKey`
- `inbound.settings.clientToClient`
- `inbound.settings.crossInbound`
- `inbound.settings.dns1`
- `inbound.settings.dns2`
- `inbound.settings.friendlyName`
- `inbound.settings.mtu`
- `inbound.settings.serverCert`
- `inbound.settings.serverCertFile`
- `inbound.settings.serverKey`
- `inbound.settings.serverKeyFile`
- `inbound.settings.tlsCrypt`
- `inbound.settings.tlsCryptEnable`
- `inbound.settings.tlsCryptFile`
- `inbound.settings.userLimitStrategy`
- `ovpnExternalProxy`
- `row.dest`
- `row.port`
- `row.remark`

</details>

<a id="template-37"></a>
## form/protocol/pptp.html

[Source template](../web/html/form/protocol/pptp.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. | نمایش آدرس جایگزین سرور، مانند میزبان رله یا فوروارد پورت، در مشخصات اتصال و اطلاعات حساب؛ برای هر مقصد یک مورد اضافه کنید. | `pages.inboundForm.advertiseAnAlternateServerAddressARelay` |
| Allow connected clients to reach each other | اجازه ارتباط کاربران متصل با یکدیگر | `pages.inboundForm.allowConnectedClientsToReachEachOther` |
| Also reach clients of other inbounds (both inbounds must enable this) | اجازه ارتباط با کاربران سایر ورودی‌ها؛ باید در هر دو ورودی فعال باشد | `pages.inboundForm.alsoReachClientsOfOtherInboundsBoth` |
| Client to Client | ارتباط کاربران با هم | `pages.inboundForm.clientToClient` |
| Cross Inbound | ارتباط بین ورودی‌ها | `pages.inboundForm.crossInbound` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| IP Range | بازه IP | `pages.inboundForm.ipRange` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| User Limit | محدودیت دستگاه | `pages.inboundForm.userLimit` |
| User Limit Strategy | روش اعمال محدودیت دستگاه | `pages.inboundForm.userLimitStrategy` |
| When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. | وقتی حساب به محدودیت دستگاه رسیده و دستگاه جدید متصل می‌شود، اتصال جدید رد شود یا پذیرفته و قدیمی‌ترین دستگاه همان حساب قطع شود. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts51` |
| Port | پورت | `pages.inbounds.port` |
| Leave blank to assign a range automatically. A new range is added when the current range is full. | برای اختصاص خودکار محدوده، خالی بگذارید. با پرشدن محدودهٔ فعلی، محدودهٔ تازه اضافه می‌شود. | `pages.interface.leaveEmptyToAutoAssignANewRange` |
| Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. | حداکثر دستگاه‌های هم‌زمان هر حساب، هرکدام با IP تونل جدا. پیش‌فرض 10 و حداکثر 64 است. صفر یعنی رزرو 16 آدرس، نه نامحدود. | `pages.interface.simultaneousDevicesPerAccountEachGetsItsOwn` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.clientToClient`
- `inbound.settings.crossInbound`
- `inbound.settings.dns1`
- `inbound.settings.dns2`
- `inbound.settings.ipRanges[index]`
- `inbound.settings.mtu`
- `inbound.settings.userLimitStrategy`
- `row.dest`
- `row.port`
- `row.remark`
- `vpnExternalProxy`

</details>

<a id="template-38"></a>
## form/protocol/shadowsocks.html

[Source template](../web/html/form/protocol/shadowsocks.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Encryption | رمزگذاری | `encryption` |
| Number of Clients | تعداد کاربران | `pages.client.clientCount` |
| Password | رمز عبور | `pages.inboundForm.password` |
| Client | کاربر | `pages.inbounds.client` |
| Email | ایمیل | `pages.inbounds.email` |
| Network | شبکه | `pages.inbounds.network` |
| Reset | ریست | `reset` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.ivCheck`
- `inbound.settings.method`
- `inbound.settings.network`
- `inbound.settings.password`

</details>

<a id="template-39"></a>
## form/protocol/socks.html

[Source template](../web/html/form/protocol/socks.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Enabled | فعال | `pages.inbounds.enable` |
| Password | رمزعبور | `password` |
| Username | نام‌کاربری | `username` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `account.pass`
- `account.user`
- `inbound.settings.ip`
- `inbound.settings.udp`

</details>

<a id="template-40"></a>
## form/protocol/ssh.html

[Source template](../web/html/form/protocol/ssh.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| Alternate Endpoint(s) (a relay/CDN host:port) written into the generated client config instead of this server's address. Leave off to use the panel host. | مقصدهای جایگزین به شکل میزبان و پورت رله یا CDN در پیکربندی کاربر قرار می‌گیرند. برای استفاده از آدرس پنل، خاموش بگذارید. | `pages.inboundForm.alternateEndpointSARelayCdnHost61` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| IP Limit | محدودیت IP | `pages.inboundForm.ipLimit` |
| IP Limit Strategy | روش اعمال محدودیت IP | `pages.inboundForm.ipLimitStrategy` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| When an account is already at its IP limit and a new client IP connects: reject the new one, or accept it and disconnect that account's oldest IP (all of its sessions). | هنگام رسیدن حساب به محدودیت IP، اتصال IP جدید رد شود یا پذیرفته و تمام نشست‌های قدیمی‌ترین IP همان حساب قطع شوند. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts60` |
| Port | پورت | `pages.inbounds.port` |
| Maximum simultaneous source IPs per account: default 10, maximum 64, zero unlimited. Devices behind one NAT count as one IP. At the limit, reject the new IP or evict the oldest IP. | حداکثر IP مبدأ هم‌زمان هر حساب: پیش‌فرض 10، حداکثر 64 و صفر نامحدود. دستگاه‌های پشت یک NAT یک IP حساب می‌شوند. با رسیدن به سقف، IP تازه رد یا قدیمی‌ترین IP خارج می‌شود. | `pages.interface.maxSimultaneousClientIPsPerAccountOnThis` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.userLimitStrategy`
- `row.dest`
- `row.port`
- `row.remark`
- `wgcExternalProxy`

</details>

<a id="template-41"></a>
## form/protocol/sstp.html

[Source template](../web/html/form/protocol/sstp.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| None | هیچ | `none` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. | نمایش آدرس جایگزین سرور، مانند میزبان رله یا فوروارد پورت، در مشخصات اتصال و اطلاعات حساب؛ برای هر مقصد یک مورد اضافه کنید. | `pages.inboundForm.advertiseAnAlternateServerAddressARelay` |
| Allow connected clients to reach each other | اجازه ارتباط کاربران متصل با یکدیگر | `pages.inboundForm.allowConnectedClientsToReachEachOther` |
| Also reach clients of other inbounds (both inbounds must enable this) | اجازه ارتباط با کاربران سایر ورودی‌ها؛ باید در هر دو ورودی فعال باشد | `pages.inboundForm.alsoReachClientsOfOtherInboundsBoth` |
| Assigned automatically on save | هنگام ذخیره خودکار تعیین می‌شود | `pages.inboundForm.assignedAutomaticallyOnSave` |
| Auto-managed contiguous block (10.5.x). Grows automatically as clients are added. | بازه پیوسته آدرس‌ها در 10.5.x به‌صورت خودکار مدیریت و با افزودن کاربران بزرگ‌تر می‌شود. | `pages.inboundForm.autoManagedContiguousBlock105X` |
| Certificate Source | منبع گواهی | `pages.inboundForm.certificateSource` |
| Client to Client | ارتباط کاربران با هم | `pages.inboundForm.clientToClient` |
| Content | محتوا | `pages.inboundForm.content` |
| Cross Inbound | ارتباط بین ورودی‌ها | `pages.inboundForm.crossInbound` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| Generate Self-Signed Cert | ساخت گواهی خودامضا | `pages.inboundForm.generateSelfSignedCert` |
| IP Range | بازه IP | `pages.inboundForm.ipRange` |
| Path | مسیر فایل | `pages.inboundForm.path` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| TLS Certificate | گواهی TLS | `pages.inboundForm.tlsCertificate` |
| User Limit | محدودیت دستگاه | `pages.inboundForm.userLimit` |
| User Limit Strategy | روش اعمال محدودیت دستگاه | `pages.inboundForm.userLimitStrategy` |
| When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. | وقتی حساب به محدودیت دستگاه رسیده و دستگاه جدید متصل می‌شود، اتصال جدید رد شود یا پذیرفته و قدیمی‌ترین دستگاه همان حساب قطع شود. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts51` |
| Port | پورت | `pages.inbounds.port` |
| Certificate | گواهی | `pages.inbounds.useManagedCert` |
| Certificate Path | مسیر گواهینامه | `pages.interface.certificatePath` |
| Key Path | مسیر کلیدی | `pages.interface.keyPath` |
| Server Certificate | گواهی سرور | `pages.interface.serverCertificate` |
| Server Key | کلید سرور | `pages.interface.serverKey` |
| Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. | حداکثر دستگاه‌های هم‌زمان هر حساب، هرکدام با IP تونل جدا. پیش‌فرض 10 و حداکثر 64 است. صفر یعنی رزرو 16 آدرس، نه نامحدود. | `pages.interface.simultaneousDevicesPerAccountEachGetsItsOwn` |
| Use the panel's TLS certificate paths | از مسیرهای گواهی TLS پانل استفاده کنید | `pages.interface.useThePanelSTLSCertificatePaths` |
| Expired | منقضی شده | `pages.settings.ssl.expired` |
| Self-signed | خودامضا | `pages.settings.ssl.selfSigned` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.certificate`
- `inbound.settings.certificateFile`
- `inbound.settings.clientToClient`
- `inbound.settings.crossInbound`
- `inbound.settings.dns1`
- `inbound.settings.dns2`
- `inbound.settings.key`
- `inbound.settings.keyFile`
- `inbound.settings.mtu`
- `inbound.settings.tlsUseFile`
- `inbound.settings.userLimitStrategy`
- `row.dest`
- `row.port`
- `row.remark`
- `vpnExternalProxy`

</details>

<a id="template-42"></a>
## form/protocol/trojan.html

[Source template](../web/html/form/protocol/trojan.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Number of Clients | تعداد کاربران | `pages.client.clientCount` |
| Password | رمز عبور | `pages.inboundForm.password` |
| Client | کاربر | `pages.inbounds.client` |
| Email | ایمیل | `pages.inbounds.email` |
| Fallbacks | بازگشت به عقب | `pages.interface.fallbacks` |
| Path | مسیر | `path` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `fallback.alpn`
- `fallback.dest`
- `fallback.name`
- `fallback.path`
- `fallback.xver`

</details>

<a id="template-43"></a>
## form/protocol/tuic.html

[Source template](../web/html/form/protocol/tuic.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Number of Clients | تعداد کاربران | `pages.client.clientCount` |
| UUID | UUID | `pages.clients.uuid` |
| 0-RTT Handshake | دست‌دهی 0-RTT | `pages.inboundForm.0RttHandshake` |
| Auth Timeout | مهلت احراز هویت | `pages.inboundForm.authTimeout` |
| Congestion Control | کنترل ازدحام | `pages.inboundForm.congestionControl` |
| Heartbeat | فاصله حفظ اتصال | `pages.inboundForm.heartbeat` |
| How long a freshly opened connection may stay unauthenticated before the server drops it. Short is good: it is what stops an unauthenticated peer from holding QUIC state open. Raise it only if clients on a very slow path are being disconnected before they finish authenticating. | مهلت احراز هویت اتصال جدید؛ مقدار کوتاه از نگه‌داشتن منابع QUIC توسط اتصال ناشناس جلوگیری می‌کند. فقط اگر کاربران روی مسیر کند قبل از تکمیل احراز هویت قطع می‌شوند، افزایش دهید. | `pages.inboundForm.howLongAFreshlyOpenedConnectionMay` |
| Interval between keepalive packets on an idle connection. These are what keep a NAT or firewall mapping alive so an idle tunnel does not silently go dead. Lower is more robust behind aggressive NAT and costs a little more battery and traffic. | فاصله بسته‌های حفظ اتصال هنگام بیکاری؛ نگاشت NAT یا فایروال را زنده نگه می‌دارد. مقدار کوتاه‌تر مطمئن‌تر است، اما مصرف باتری و ترافیک را کمی بیشتر می‌کند. | `pages.inboundForm.intervalBetweenKeepalivePacketsOnAnIdle` |
| Password | رمز عبور | `pages.inboundForm.password` |
| QUIC congestion controller for this listener. BBR usually wins on a lossy or long-haul path because it paces on measured bandwidth instead of backing off on every lost packet, which is what makes TUIC worth using in the first place. Cubic is the safe, well-understood default and matches what the network's TCP flows do. New Reno is older and gentler, useful mainly when BBR crowds out other traffic on a small link. | کنترل ازدحام QUIC: معمولاً BBR برای مسیر طولانی یا دارای افت بسته مناسب است؛ Cubic انتخاب متداول و سازگار با رفتار TCP است. New Reno قدیمی‌تر و ملایم‌تر است و وقتی BBR روی مسیر کوچک سایر ترافیک را محدود می‌کند می‌تواند مناسب باشد. | `pages.inboundForm.quicCongestionControllerForThisListenerBbr` |
| seconds | ثانیه | `pages.inboundForm.seconds` |
| UDP Timeout | مهلت UDP | `pages.inboundForm.udpTimeout` |
| Client | کاربر | `pages.inbounds.client` |
| Email | ایمیل | `pages.inbounds.email` |
| Server-side idle timeout for a UDP association. Allow enough time for idle game or voice sessions. | مهلت بیکاری ارتباط UDP در سرور. برای نشست‌های بازی یا صوت، زمان کافی در نظر بگیرید. | `pages.interface.howLongTheServerKeepsTheStateFor` |
| Allow a returning client to send its first request with the opening packet. This saves one round trip, but the first request is replayable. Enable only if the client supports it. | کلاینتِ بازگشته می‌تواند اولین درخواست را همراه بستهٔ آغازین بفرستد تا یک رفت‌وبرگشت کم شود. درخواست اول قابل بازپخش است؛ فقط با پشتیبانی کلاینت فعال کنید. | `pages.interface.letAReturningClientSendItsFirstRequest` |
| Clients must set ALPN to h3 | کلاینت باید ALPN را روی h3 تنظیم کند. | `pages.interfaceExtra.clientsMustSetALPNToH3` |
| TUIC requires h3 in ALPN. Generated links already include it. When entering a profile manually, set this value to avoid a TLS handshake failure. | TUIC به h3 در ALPN نیاز دارد. لینک‌های تولیدشده این مقدار را دارند. در کانفیگ دستی هم h3 وارد کنید تا دست‌دهی TLS شکست نخورد. | `pages.interfaceExtra.tuicRequiresH3InALPNGeneratedLinksAlready` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.authTimeout`
- `inbound.settings.congestionControl`
- `inbound.settings.heartbeat`
- `inbound.settings.udpTimeout`
- `inbound.settings.zeroRttHandshake`

</details>

<a id="template-44"></a>
## form/protocol/tun.html

[Source template](../web/html/form/protocol/tun.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Interface Name | نام رابط | `pages.inboundForm.interfaceName` |
| MTU IPv4 | MTU برای IPv4 | `pages.inboundForm.mtuIpv4` |
| Auto | خودکار | `pages.interface.auto` |
| Auto Outbounds | خروجی خودکار | `pages.interface.autoOutbounds` |
| Auto Routing Table | جدول مسیریابی خودکار | `pages.interface.autoRoutingTable` |
| DNS servers | سرورهای DNS | `pages.interface.dnsServers` |
| Gateway | دروازه | `pages.interface.gateway` |
| Maximum Transmission Unit. The maximum size of data packets. Default is 1500 | واحد انتقال حداکثر. بیشترین اندازه بسته‌های داده. مقدار پیش‌فرض 1500 است | `pages.xray.tun.mtuDesc` |
| The name of the TUN interface. Default is 'xray0' | نام رابط TUN. مقدار پیش‌فرض 'xray0' است | `pages.xray.tun.nameDesc` |
| User Level | سطح کاربر | `pages.xray.tun.userLevel` |
| All connections made through this inbound will use this user level. Default is 0 | تمام اتصالات انجام‌شده از طریق این ورودی از این سطح کاربری استفاده خواهند کرد. مقدار پیش‌فرض 0 است | `pages.xray.tun.userLevelDesc` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.autoSystemRoutingTable`
- `inbound.settings.dns`
- `inbound.settings.gateway`
- `inbound.settings.mtu[0]`
- `inbound.settings.mtu[1]`
- `inbound.settings.name`
- `inbound.settings.userLevel`
- `inbound.settings.{{ i18n `

</details>

<a id="template-45"></a>
## form/protocol/vless.html

[Source template](../web/html/form/protocol/vless.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Encryption | رمزگذاری | `encryption` |
| None | هیچ | `none` |
| Number of Clients | تعداد کاربران | `pages.client.clientCount` |
| Clear | پاک‌کردن | `pages.inboundForm.clear` |
| Flow | جریان | `pages.inboundForm.flow` |
| Get New keys | ساخت کلیدهای جدید | `pages.inboundForm.getNewKeys` |
| ML-KEM-768 (Post-Quantum) | ML-KEM-768؛ پساکوانتومی | `pages.inboundForm.mlKem768PostQuantum` |
| None | هیچ‌کدام | `pages.inboundForm.none` |
| Rand | تصادفی | `pages.inboundForm.rand` |
| Reset | بازنشانی | `pages.inboundForm.reset` |
| VLESS over TLS or REALITY on a TCP transport wants xtls-rprx-vision. Leave it on None for any other transport. | برای VLESS با TLS یا REALITY روی TCP از xtls-rprx-vision استفاده کنید؛ برای سایر روش‌های انتقال روی هیچ‌کدام بگذارید. | `pages.inboundForm.vlessOverTlsOrRealityOnA` |
| X25519 (not Post-Quantum) | X25519؛ بدون مقاومت پساکوانتومی | `pages.inboundForm.x25519NotPostQuantum` |
| Client | کاربر | `pages.inbounds.client` |
| Client Settings | تنظیمات کاربر | `pages.inbounds.clientSettings` |
| Protocol settings that apply to every account served on this inbound. | تنظیمات پروتکل که برای همه حساب‌های این ورودی اعمال می‌شود. | `pages.inbounds.clientSettingsDesc` |
| Email | ایمیل | `pages.inbounds.email` |
| Fallbacks | بازگشت به عقب | `pages.interface.fallbacks` |
| Vision Seed | دانه Vision | `pages.interface.visionSeed` |
| Authentication | احراز هویت | `pages.xray.outbound.sshOutAuth` |
| Path | مسیر | `path` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `fallback.alpn`
- `fallback.dest`
- `fallback.name`
- `fallback.path`
- `fallback.xver`
- `inbound.settings.decryption`
- `inbound.settings.encryption`
- `inbound.settings.flow`
- `inbound.settings.selectedAuth`

</details>

<a id="template-46"></a>
## form/protocol/vmess.html

[Source template](../web/html/form/protocol/vmess.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Number of Clients | تعداد کاربران | `pages.client.clientCount` |
| Client | کاربر | `pages.inbounds.client` |
| Email | ایمیل | `pages.inbounds.email` |
| Security | امنیت | `security` |


<a id="template-47"></a>
## form/protocol/wgc.html

[Source template](../web/html/form/protocol/wgc.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| Allow connected clients to reach each other | اجازه ارتباط کاربران متصل با یکدیگر | `pages.inboundForm.allowConnectedClientsToReachEachOther` |
| Also reach clients of other inbounds (both inbounds must enable this) | اجازه ارتباط با کاربران سایر ورودی‌ها؛ باید در هر دو ورودی فعال باشد | `pages.inboundForm.alsoReachClientsOfOtherInboundsBoth` |
| Alternate Endpoint(s) (a relay/CDN host:port) written into the generated client config and QR instead of this server's address. Clients dial the first that works. Leave off to use the panel host. | مقصدهای جایگزین در پیکربندی و کد QR قرار می‌گیرند. کلاینت اولین مقصد قابل اتصال را انتخاب می‌کند. برای استفاده از آدرس پنل، خاموش بگذارید. | `pages.inboundForm.alternateEndpointSARelayCdnHost65` |
| Assigned automatically on save | هنگام ذخیره خودکار تعیین می‌شود | `pages.inboundForm.assignedAutomaticallyOnSave` |
| Auto-managed contiguous block (10.7.x). Grows automatically as clients are added. | بازه پیوسته آدرس‌ها در 10.7.x به‌صورت خودکار مدیریت و با افزودن کاربران بزرگ‌تر می‌شود. | `pages.inboundForm.autoManagedContiguousBlock107X` |
| Client to Client | ارتباط کاربران با هم | `pages.inboundForm.clientToClient` |
| Cross Inbound | ارتباط بین ورودی‌ها | `pages.inboundForm.crossInbound` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| IP Range | بازه IP | `pages.inboundForm.ipRange` |
| Preshared Key | کلید مشترک | `pages.inboundForm.presharedKey` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| Server Public Key | کلید عمومی سرور | `pages.inboundForm.serverPublicKey` |
| User Limit | محدودیت دستگاه | `pages.inboundForm.userLimit` |
| User Limit Strategy | روش اعمال محدودیت دستگاه | `pages.inboundForm.userLimitStrategy` |
| When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. | وقتی حساب به محدودیت دستگاه رسیده و دستگاه جدید متصل می‌شود، اتصال جدید رد شود یا پذیرفته و قدیمی‌ترین دستگاه همان حساب قطع شود. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts51` |
| Port | پورت | `pages.inbounds.port` |
| Optional extra symmetric protection. The server generates a preshared key per account; no manual key is required. | محافظت متقارنِ اضافی. سرور برای هر حساب کلید مشترک تولید می‌کند؛ نیازی به ورود دستی نیست. | `pages.interface.addAPresharedKeyAnExtraSymmetricLayer` |
| Device slots per account. Each slot gets its own keys, configuration and tunnel IP. Use a separate configuration on each device; reusing one configuration shares a single slot. | تعداد جایگاه دستگاه در هر حساب. هر جایگاه کلید، کانفیگ و IP تونل جدا دارد. روی هر دستگاه از کانفیگ خودش استفاده کنید؛ کپی یک کانفیگ یعنی اشتراک یک جایگاه. | `pages.interface.howManyDEVICESEachAccountMayRunAt` |
| The server public key is generated automatically when the inbound is saved. | کلید عمومی سرور هنگام ذخیرهٔ اینباند خودکار تولید می‌شود. | `pages.interface.theServerSPublicKeyGeneratedAutomaticallyOn` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.clientToClient`
- `inbound.settings.crossInbound`
- `inbound.settings.dns1`
- `inbound.settings.dns2`
- `inbound.settings.mtu`
- `inbound.settings.pskEnable`
- `inbound.settings.userLimitStrategy`
- `row.dest`
- `row.port`
- `row.remark`
- `wgcExternalProxy`

</details>

<a id="template-48"></a>
## form/protocol/wireguard.html

[Source template](../web/html/form/protocol/wireguard.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Keep Alive | حفظ اتصال | `pages.interface.keepAlive` |
| No Kernel Tun | بدون کرنل تون | `pages.interface.noKernelTun` |
| Peers | همتایان | `pages.interface.peers` |
| Allowed IPs | آی‌پی‌های مجاز | `pages.xray.wireguard.allowedIPs` |
| Client Network | شبکه کلاینت‌ها | `pages.xray.wireguard.clientNetwork` |
| The pool client tunnel addresses come out of. Its first host is this inbound's own address, so a /24 serves 253 devices. | استخری که آدرس تونل کلاینت‌ها از آن گرفته می‌شود. اولین آدرس آن متعلق به خود این ورودی است، بنابراین یک /24 به ۲۵۳ دستگاه سرویس می‌دهد. | `pages.xray.wireguard.clientNetworkDesc` |
| Devices per Client | دستگاه به ازای هر کلاینت | `pages.xray.wireguard.devicesPerClient` |
| How many keypairs each account gets. Two WireGuard devices cannot share one, so a customer with a phone and a laptop needs two. | هر حساب چند جفت‌کلید می‌گیرد. دو دستگاه WireGuard نمی‌توانند یک جفت‌کلید مشترک داشته باشند، پس مشتری با گوشی و لپ‌تاپ به دو تا نیاز دارد. | `pages.xray.wireguard.devicesPerClientDesc` |
| Xray reports no traffic per WireGuard peer, so a client on this inbound accrues no usage: its quota can never trip and it is never shown online. Expiry, the enable switch and deletion all work. | Xray برای هر peer وایرگارد ترافیکی گزارش نمی‌کند، بنابراین کلاینت این ورودی مصرفی ثبت نمی‌کند: سهمیه‌اش هرگز تمام نمی‌شود و هیچ‌گاه آنلاین نشان داده نمی‌شود. انقضا، کلید فعال‌سازی و حذف همگی کار می‌کنند. | `pages.xray.wireguard.noAccounting` |
| PreShared Key | کلید مشترک | `pages.xray.wireguard.psk` |
| Public Key | کلید عمومی | `pages.xray.wireguard.publicKey` |
| Secret Key | کلید شخصی | `pages.xray.wireguard.secretKey` |
| Reset | ریست | `reset` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.clientNetwork`
- `inbound.settings.mtu`
- `inbound.settings.noKernelTun`
- `inbound.settings.pubKey`
- `inbound.settings.secretKey`
- `inbound.settings.userLimit`
- `peer.allowedIPs[index]`
- `peer.keepAlive`
- `peer.privateKey`
- `peer.psk`
- `peer.publicKey`

</details>

<a id="template-49"></a>
## form/protocol_legacy/awg.html

[Source template](../web/html/form/protocol_legacy/awg.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| Allow connected clients to reach each other | اجازه ارتباط کاربران متصل با یکدیگر | `pages.inboundForm.allowConnectedClientsToReachEachOther` |
| Also reach clients of other inbounds (both inbounds must enable this) | اجازه ارتباط با کاربران سایر ورودی‌ها؛ باید در هر دو ورودی فعال باشد | `pages.inboundForm.alsoReachClientsOfOtherInboundsBoth` |
| Alternate Endpoint(s) (a relay/CDN host:port) written into the generated client config and QR instead of this server's address. Clients dial the first that works. Leave off to use the panel host. | مقصدهای جایگزین در پیکربندی و کد QR قرار می‌گیرند. کلاینت اولین مقصد قابل اتصال را انتخاب می‌کند. برای استفاده از آدرس پنل، خاموش بگذارید. | `pages.inboundForm.alternateEndpointSARelayCdnHost65` |
| Assigned automatically on save | هنگام ذخیره خودکار تعیین می‌شود | `pages.inboundForm.assignedAutomaticallyOnSave` |
| Auto-managed contiguous block. Grows automatically as clients are added. | بازه پیوسته آدرس‌ها خودکار مدیریت و با افزودن کاربران بزرگ‌تر می‌شود. | `pages.inboundForm.autoManagedContiguousBlockGrowsAutomaticallyAs` |
| Client to Client | ارتباط کاربران با هم | `pages.inboundForm.clientToClient` |
| Cross Inbound | ارتباط بین ورودی‌ها | `pages.inboundForm.crossInbound` |
| DPI-obfuscation parameters. These must match on the client, which the generated config and QR embed automatically, so you rarely need to touch them. The magic headers (H1-H4) are minted by the server. | پارامترهای مبهم‌سازی در برابر DPI باید در کلاینت یکسان باشند. پیکربندی و QR تولیدشده آن‌ها را خودکار دارند؛ معمولاً نیاز به تغییر نیست. سربرگ‌های H1 تا H4 توسط سرور ساخته می‌شوند. | `pages.inboundForm.dpiObfuscationParametersTheseMustMatchOn` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| IP Range | بازه IP | `pages.inboundForm.ipRange` |
| Preshared Key | کلید مشترک | `pages.inboundForm.presharedKey` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| Server Public Key | کلید عمومی سرور | `pages.inboundForm.serverPublicKey` |
| User Limit | محدودیت دستگاه | `pages.inboundForm.userLimit` |
| User Limit Strategy | روش اعمال محدودیت دستگاه | `pages.inboundForm.userLimitStrategy` |
| When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. | وقتی حساب به محدودیت دستگاه رسیده و دستگاه جدید متصل می‌شود، اتصال جدید رد شود یا پذیرفته و قدیمی‌ترین دستگاه همان حساب قطع شود. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts51` |
| Port | پورت | `pages.inbounds.port` |
| Optional extra symmetric protection. The server generates a preshared key per account; no manual key is required. | محافظت متقارنِ اضافی. سرور برای هر حساب کلید مشترک تولید می‌کند؛ نیازی به ورود دستی نیست. | `pages.interface.addAPresharedKeyAnExtraSymmetricLayer` |
| Device slots per account. Each slot gets its own keys, configuration and tunnel IP. Use a separate configuration on each device; reusing one configuration shares a single slot. | تعداد جایگاه دستگاه در هر حساب. هر جایگاه کلید، کانفیگ و IP تونل جدا دارد. روی هر دستگاه از کانفیگ خودش استفاده کنید؛ کپی یک کانفیگ یعنی اشتراک یک جایگاه. | `pages.interface.howManyDEVICESEachAccountMayRunAt` |
| Number of junk packets sent before the AmneziaWG handshake. | تعداد بسته‌های پوششی پیش از دست‌دهی AmneziaWG. | `pages.interface.junkPacketCountSentBeforeTheHandshake` |
| Junk data prepended to the initial handshake packet. | دادهٔ پوششیِ افزوده‌شده به ابتدای بستهٔ آغاز دست‌دهی. | `pages.interface.junkPrependedToTheFirstInitHandshakePacket` |
| Junk data prepended to the handshake response. | دادهٔ پوششیِ افزوده‌شده به پاسخ دست‌دهی. | `pages.interface.junkPrependedToTheSecondResponseHandshakePacket` |
| Server-generated header for the cookie packet. | هدر بستهٔ کوکی؛ سرور تولید می‌کند. | `pages.interface.magicHeaderForTheCookiePacketServerMinted` |
| Server-generated header for the initial handshake. | هدر بستهٔ آغاز دست‌دهی؛ سرور تولید می‌کند. | `pages.interface.magicHeaderForTheInitPacketServerMinted` |
| Server-generated header for the handshake response. | هدر پاسخ دست‌دهی؛ سرور تولید می‌کند. | `pages.interface.magicHeaderForTheResponsePacketServerMinted` |
| Server-generated header for transport packets. | هدر بسته‌های انتقال داده؛ سرور تولید می‌کند. | `pages.interface.magicHeaderForTheTransportPacketServerMinted` |
| Maximum junk packet size, in bytes. | حداکثر اندازهٔ بستهٔ پوششی به بایت. | `pages.interface.maximumSizeBytesOfAJunkPacket` |
| Minimum junk packet size, in bytes. | حداقل اندازهٔ بستهٔ پوششی به بایت. | `pages.interface.minimumSizeBytesOfAJunkPacket` |
| The server public key is generated automatically when the inbound is saved. | کلید عمومی سرور هنگام ذخیرهٔ اینباند خودکار تولید می‌شود. | `pages.interface.theServerSPublicKeyGeneratedAutomaticallyOn` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.clientToClient`
- `inbound.settings.crossInbound`
- `inbound.settings.dns1`
- `inbound.settings.dns2`
- `inbound.settings.jc`
- `inbound.settings.jmax`
- `inbound.settings.jmin`
- `inbound.settings.mtu`
- `inbound.settings.pskEnable`
- `inbound.settings.s1`
- `inbound.settings.s2`
- `inbound.settings.userLimitStrategy`
- `row.dest`
- `row.port`
- `row.remark`
- `vpnExternalProxy`

</details>

<a id="template-50"></a>
## form/protocol_legacy/gre.html

[Source template](../web/html/form/protocol_legacy/gre.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| 0 = kernel default | صفر = پیش‌فرض کرنل | `pages.inboundForm.0KernelDefault` |
| Allow connected clients to reach each other | اجازه ارتباط کاربران متصل با یکدیگر | `pages.inboundForm.allowConnectedClientsToReachEachOther` |
| Allow Unencrypted | اجازه اتصال بدون رمزنگاری | `pages.inboundForm.allowUnencrypted` |
| Also accept GRE wrapped in UDP (FOU), for peers behind a NAT that cannot pass protocol 47. LINUX AND OPENWRT ONLY: MikroTik, Cisco and Keenetic do not implement FOU, which is why this is separate from the IPsec switch rather than bundled with it. Peers that do not use it are unaffected. Requires the peer's public IP to be filled in on the account: a peer left blank (dynamic) is always served over plain GRE, because UDP-wrapped traffic carries nothing the server can learn a changing address from. | پذیرش GRE درون UDP با FOU برای NATهایی که پروتکل ۴۷ را عبور نمی‌دهند؛ فقط Linux و OpenWrt پشتیبانی می‌شوند. MikroTik، Cisco و Keenetic آن را ندارند. آدرس عمومی روتر مقابل باید در حساب مشخص باشد؛ مقصد با آدرس پویا همچنان GRE ساده خواهد بود. | `pages.inboundForm.alsoAcceptGreWrappedInUdpFou` |
| Also reach clients of other inbounds (both inbounds must enable this) | اجازه ارتباط با کاربران سایر ورودی‌ها؛ باید در هر دو ورودی فعال باشد | `pages.inboundForm.alsoReachClientsOfOtherInboundsBoth` |
| Assigned automatically on save | هنگام ذخیره خودکار تعیین می‌شود | `pages.inboundForm.assignedAutomaticallyOnSave` |
| Auto-managed contiguous block. Grows automatically as clients are added. | بازه پیوسته آدرس‌ها خودکار مدیریت و با افزودن کاربران بزرگ‌تر می‌شود. | `pages.inboundForm.autoManagedContiguousBlockGrowsAutomaticallyAs` |
| Client to Client | ارتباط کاربران با هم | `pages.inboundForm.clientToClient` |
| Cross Inbound | ارتباط بین ورودی‌ها | `pages.inboundForm.crossInbound` |
| FOU Port | پورت FOU | `pages.inboundForm.fouPort` |
| IP Range | بازه IP | `pages.inboundForm.ipRange` |
| IPsec PSK | کلید مشترک IPsec | `pages.inboundForm.ipsecPsk` |
| Keep accepting tunnels that arrive WITHOUT IPsec. Turn this off to require encryption: bare protocol-47 packets are then dropped, so any router still configured for plain GRE stops working. Leave it on while migrating existing customers over. | پذیرش تونل‌های بدون IPsec؛ اگر خاموش شود، بسته‌های ساده پروتکل ۴۷ رد می‌شوند و روترهای GRE بدون رمزنگاری قطع خواهند شد. هنگام انتقال کاربران فعلی، روشن نگه دارید. | `pages.inboundForm.keepAcceptingTunnelsThatArriveWithoutIpsec` |
| Leave at 0 to let the kernel pick, which is almost always right: the correct value differs per mode (1476 for plain GRE, less under FOU or IPsec) and the kernel already knows which one applies. GRE does not negotiate MTU, so set it on the router too if you override it. | صفر یعنی انتخاب توسط کرنل. مقدار مناسب به GRE ساده، FOU یا IPsec بستگی دارد و معمولاً انتخاب خودکار مناسب است. در صورت تعیین دستی، همان MTU را روی روتر هم تنظیم کنید؛ GRE آن را مذاکره نمی‌کند. | `pages.inboundForm.leaveAt0ToLetTheKernel` |
| Outer TTL of the encapsulated packets. | TTL بسته بیرونی تونل | `pages.inboundForm.outerTtlOfTheEncapsulatedPackets` |
| peer routers | روترهای مقابل | `pages.inboundForm.peerRouters` |
| UDP encapsulation | کپسوله‌سازی UDP | `pages.inboundForm.udpEncapsulation` |
| UDP port the FOU listener binds. Must match encap-dport on the peer. | پورت UDP سرویس FOU؛ باید با encap-dport روتر مقابل یکسان باشد. | `pages.inboundForm.udpPortTheFouListenerBindsMust` |
| User Limit | محدودیت دستگاه | `pages.inboundForm.userLimit` |
| Wrap the tunnel in IPsec (ESP transport mode) on the panel's shared strongSwan daemon. On the router this is an IPsec peer plus a policy for protocol GRE with tunnel=no. | پوشاندن تونل با IPsec در حالت انتقال ESP روی strongSwan مشترک پنل. روی روتر، یک طرف IPsec و قانون GRE با tunnel=no لازم است. | `pages.inboundForm.wrapTheTunnelInIpsecEspTransport` |
| Peer routers allowed per account. Each uses one tunnel address. Configure each peer’s public IP on the client account. Zero reserves 16 slots; maximum 64. | تعداد روترهای مجاز در هر حساب؛ هرکدام یک IP تونل می‌گیرند. IP عمومی هر روتر را در حساب وارد کنید. مقدار صفر 16 جایگاه رزرو می‌کند؛ حداکثر 64. | `pages.interface.howManyPeerROUTERSEachAccountMayAttach` |
| Preshared key for router authentication. A key is generated automatically; replace it if you need a different key. | کلید مشترک برای احراز هویت روتر. خودکار ساخته می‌شود؛ در صورت نیاز تغییرش دهید. | `pages.interface.thePreSharedKeyTheRouterMustPresent` |
| FOU (UDP encapsulation) | FOU (کپسوله کردن UDP) | `pages.interfaceExtra.fouUDPEncapsulation` |
| IPsec Pre-Shared Key | کلید از پیش مشترک IPsec | `pages.interfaceExtra.ipsecPreSharedKey` |
| IPsec | IPsec | `pages.xray.outbound.vpnOutIpsec` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.allowRaw`
- `inbound.settings.clientToClient`
- `inbound.settings.crossInbound`
- `inbound.settings.fouEnable`
- `inbound.settings.fouPort`
- `inbound.settings.ipsecEnable`
- `inbound.settings.ipsecPsk`
- `inbound.settings.mtu`
- `inbound.settings.ttl`

</details>

<a id="template-51"></a>
## form/protocol_legacy/ikev2.html

[Source template](../web/html/form/protocol_legacy/ikev2.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| None | هیچ | `none` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. | نمایش آدرس جایگزین سرور، مانند میزبان رله یا فوروارد پورت، در مشخصات اتصال و اطلاعات حساب؛ برای هر مقصد یک مورد اضافه کنید. | `pages.inboundForm.advertiseAnAlternateServerAddressARelay` |
| Allow connected clients to reach each other | اجازه ارتباط کاربران متصل با یکدیگر | `pages.inboundForm.allowConnectedClientsToReachEachOther` |
| Also reach clients of other inbounds (both inbounds must enable this) | اجازه ارتباط با کاربران سایر ورودی‌ها؛ باید در هر دو ورودی فعال باشد | `pages.inboundForm.alsoReachClientsOfOtherInboundsBoth` |
| Assigned automatically on save | هنگام ذخیره خودکار تعیین می‌شود | `pages.inboundForm.assignedAutomaticallyOnSave` |
| Authentication Mode | روش احراز هویت | `pages.inboundForm.authenticationMode` |
| Auto-managed contiguous block (10.6.x). Grows automatically as clients are added. | بازه پیوسته آدرس‌ها در 10.6.x به‌صورت خودکار مدیریت و با افزودن کاربران بزرگ‌تر می‌شود. | `pages.inboundForm.autoManagedContiguousBlock106X` |
| Certificate Source | منبع گواهی | `pages.inboundForm.certificateSource` |
| Client to Client | ارتباط کاربران با هم | `pages.inboundForm.clientToClient` |
| Content | محتوا | `pages.inboundForm.content` |
| Cross Inbound | ارتباط بین ورودی‌ها | `pages.inboundForm.crossInbound` |
| EAP-MSCHAPv2 (username/password) | EAP-MSCHAPv2؛ نام کاربری و رمز | `pages.inboundForm.eapMschapv2UsernamePassword` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| Generate | تولید | `pages.inboundForm.generate` |
| Generate Self-Signed Cert | ساخت گواهی خودامضا | `pages.inboundForm.generateSelfSignedCert` |
| How clients authenticate. EAP-MSCHAPv2 uses each account's username/password. PSK uses one shared secret for everyone. EAP-TLS requires a client certificate per device. | EAP-MSCHAPv2 از نام کاربری و رمز هر حساب استفاده می‌کند. PSK یک کلید مشترک برای همه دارد. EAP-TLS به گواهی کاربر برای هر دستگاه نیاز دارد. | `pages.inboundForm.howClientsAuthenticateEapMschapv2UsesEach` |
| IP Range | بازه IP | `pages.inboundForm.ipRange` |
| Mutual certificate (EAP-TLS) | گواهی دوطرفه؛ EAP-TLS | `pages.inboundForm.mutualCertificateEapTls` |
| Path | مسیر فایل | `pages.inboundForm.path` |
| PSK (shared secret) | PSK؛ کلید مشترک | `pages.inboundForm.pskSharedSecret` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| TLS Certificate | گواهی TLS | `pages.inboundForm.tlsCertificate` |
| User Limit | محدودیت دستگاه | `pages.inboundForm.userLimit` |
| User Limit Strategy | روش اعمال محدودیت دستگاه | `pages.inboundForm.userLimitStrategy` |
| When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. | وقتی حساب به محدودیت دستگاه رسیده و دستگاه جدید متصل می‌شود، اتصال جدید رد شود یا پذیرفته و قدیمی‌ترین دستگاه همان حساب قطع شود. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts51` |
| Port | پورت | `pages.inbounds.port` |
| Certificate | گواهی | `pages.inbounds.useManagedCert` |
| auto-detect server IP | سرور تشخیص خودکار IP | `pages.interface.autoDetectServerIP` |
| Certificate Path | مسیر گواهینامه | `pages.interface.certificatePath` |
| Key Path | مسیر کلیدی | `pages.interface.keyPath` |
| Server Address (SAN) | آدرس سرور (SAN) | `pages.interface.serverAddressSAN` |
| Server Certificate | گواهی سرور | `pages.interface.serverCertificate` |
| Server Key | کلید سرور | `pages.interface.serverKey` |
| shared secret for all clients | راز مشترک برای همه مشتریان | `pages.interface.sharedSecretForAllClients` |
| Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. | حداکثر دستگاه‌های هم‌زمان هر حساب، هرکدام با IP تونل جدا. پیش‌فرض 10 و حداکثر 64 است. صفر یعنی رزرو 16 آدرس، نه نامحدود. | `pages.interface.simultaneousDevicesPerAccountEachGetsItsOwn` |
| Use the panel's TLS certificate paths | از مسیرهای گواهی TLS پانل استفاده کنید | `pages.interface.useThePanelSTLSCertificatePaths` |
| All devices use the same preshared key. This inbound has one account that owns routing, traffic quota and device limits. Edit that account normally; devices do not enter separate usernames or passwords. | همهٔ دستگاه‌ها کلید مشترک یکسان دارند. مسیریابی، مصرف، سهمیه و سقف دستگاه به همان یک حساب اینباند تعلق دارد. حساب را عادی ویرایش کنید؛ دستگاه‌ها نام کاربری یا رمز جدا وارد نمی‌کنند. | `pages.interfaceExtra.allDevicesUseTheSamePresharedKeyThis` |
| PSK uses one shared key for every device | در حالت PSK، همهٔ دستگاه‌ها از یک کلید مشترک استفاده می‌کنند. | `pages.interfaceExtra.pskUsesOneSharedKeyForEveryDevice` |
| Expired | منقضی شده | `pages.settings.ssl.expired` |
| Self-signed | خودامضا | `pages.settings.ssl.selfSigned` |
| Pre-Shared Key | کلید مشترک | `pages.xray.outbound.vpnOutPsk` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.authMode`
- `inbound.settings.certificate`
- `inbound.settings.certificateFile`
- `inbound.settings.clientToClient`
- `inbound.settings.crossInbound`
- `inbound.settings.dns1`
- `inbound.settings.dns2`
- `inbound.settings.key`
- `inbound.settings.keyFile`
- `inbound.settings.mtu`
- `inbound.settings.psk`
- `inbound.settings.serverAddr`
- `inbound.settings.tlsUseFile`
- `inbound.settings.userLimitStrategy`
- `row.dest`
- `row.port`
- `row.remark`
- `vpnExternalProxy`

</details>

<a id="template-52"></a>
## form/protocol_legacy/l2tp.html

[Source template](../web/html/form/protocol_legacy/l2tp.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. | نمایش آدرس جایگزین سرور، مانند میزبان رله یا فوروارد پورت، در مشخصات اتصال و اطلاعات حساب؛ برای هر مقصد یک مورد اضافه کنید. | `pages.inboundForm.advertiseAnAlternateServerAddressARelay` |
| Allow clients to connect without IPsec encryption (raw L2TP on port 1701) | اجازه اتصال بدون رمزنگاری IPsec؛ اتصال L2TP ساده روی پورت ۱۷۰۱ | `pages.inboundForm.allowClientsToConnectWithoutIpsecEncryption` |
| Allow connected clients to reach each other | اجازه ارتباط کاربران متصل با یکدیگر | `pages.inboundForm.allowConnectedClientsToReachEachOther` |
| Allow Raw (no PSK) | اجازه اتصال ساده؛ بدون PSK | `pages.inboundForm.allowRawNoPsk` |
| Also reach clients of other inbounds (both inbounds must enable this) | اجازه ارتباط با کاربران سایر ورودی‌ها؛ باید در هر دو ورودی فعال باشد | `pages.inboundForm.alsoReachClientsOfOtherInboundsBoth` |
| Client to Client | ارتباط کاربران با هم | `pages.inboundForm.clientToClient` |
| Cross Inbound | ارتباط بین ورودی‌ها | `pages.inboundForm.crossInbound` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| IP Range | بازه IP | `pages.inboundForm.ipRange` |
| IPsec PSK | کلید مشترک IPsec | `pages.inboundForm.ipsecPsk` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| User Limit | محدودیت دستگاه | `pages.inboundForm.userLimit` |
| User Limit Strategy | روش اعمال محدودیت دستگاه | `pages.inboundForm.userLimitStrategy` |
| When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. | وقتی حساب به محدودیت دستگاه رسیده و دستگاه جدید متصل می‌شود، اتصال جدید رد شود یا پذیرفته و قدیمی‌ترین دستگاه همان حساب قطع شود. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts51` |
| Port | پورت | `pages.inbounds.port` |
| Leave blank to assign a range automatically. A new range is added when the current range is full. | برای اختصاص خودکار محدوده، خالی بگذارید. با پرشدن محدودهٔ فعلی، محدودهٔ تازه اضافه می‌شود. | `pages.interface.leaveEmptyToAutoAssignANewRange` |
| Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. | حداکثر دستگاه‌های هم‌زمان هر حساب، هرکدام با IP تونل جدا. پیش‌فرض 10 و حداکثر 64 است. صفر یعنی رزرو 16 آدرس، نه نامحدود. | `pages.interface.simultaneousDevicesPerAccountEachGetsItsOwn` |
| IPsec | IPsec | `pages.xray.outbound.vpnOutIpsec` |
| Pre-Shared Key | کلید مشترک | `pages.xray.outbound.vpnOutPsk` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.allowRaw`
- `inbound.settings.clientToClient`
- `inbound.settings.crossInbound`
- `inbound.settings.dns1`
- `inbound.settings.dns2`
- `inbound.settings.ipRanges[index]`
- `inbound.settings.ipsecEnable`
- `inbound.settings.ipsecPsk`
- `inbound.settings.mtu`
- `inbound.settings.userLimitStrategy`
- `row.dest`
- `row.port`
- `row.remark`
- `vpnExternalProxy`

</details>

<a id="template-53"></a>
## form/protocol_legacy/mtproto.html

[Source template](../web/html/form/protocol_legacy/mtproto.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| Alternate Endpoint(s) (a relay/CDN host:port) written into every account's tg:// links instead of this server's address. An account with its own External Proxy set uses that instead of this. Leave off to use the panel host. | مقصدهای جایگزین به شکل میزبان و پورت رله یا CDN در لینک‌های tg:// قرار می‌گیرند. پراکسی خارجی اختصاصی حساب اولویت دارد. برای استفاده از آدرس پنل، خاموش بگذارید. | `pages.inboundForm.alternateEndpointSARelayCdnHost` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| Port | پورت | `pages.inbounds.port` |
| An ad tag only counts if traffic goes through the Telegram middle-proxy relays, and that path is a property of the proxy process. While it is set, every account on this inbound egresses directly from this server and your outbound routing rules do not apply to any of them. Telegram derives the middle-proxy session key from the outgoing IP and port of this server, so sending that traffic through Xray would change the port and break the handshake. Clear the Ad Tag to route this inbound through Xray. | برچسب تبلیغ تنها زمانی شمرده می‌شود که ترافیک از رله‌های میانی تلگرام عبور کند و این مسیر ویژگی خود پروسه پروکسی است. تا وقتی برچسب تنظیم شده، همه حساب‌های این ورودی مستقیم از همین سرور خارج می‌شوند و قواعد مسیریابی خروجی شما روی هیچ‌کدام اعمال نمی‌شود. تلگرام کلید نشست پروکسی میانی را از آی‌پی و پورت خروجی همین سرور می‌سازد، بنابراین عبور دادن آن ترافیک از Xray پورت را عوض می‌کند و دست‌دهی را می‌شکند. برای مسیریابی این ورودی از طریق Xray برچسب تبلیغ را پاک کنید. | `pages.xray.mtproto.adtagRoutingOffDesc` |
| Ad Tag turns off Xray routing for this inbound | برچسب تبلیغ مسیریابی Xray را برای این ورودی خاموش می‌کند | `pages.xray.mtproto.adtagRoutingOffTitle` |
| Classic Mode | حالت کلاسیک | `pages.xray.mtproto.modeClassic` |
| The original obfuscated transport (no secret prefix). Widely supported but the easiest for DPI to fingerprint. Off means the proxy refuses the plain secret. | ترابری مبهم‌سازی‌شده اصلی (بدون پیشوند در سکرت). پشتیبانی گسترده‌ای دارد اما شناسایی آن برای DPI از همه ساده‌تر است. خاموش یعنی پروکسی سکرت ساده را نمی‌پذیرد. | `pages.xray.mtproto.modeClassicDesc` |
| Secure Mode (dd) | حالت امن (dd) | `pages.xray.mtproto.modeSecure` |
| Random-padding mode (dd secret prefix). Hides packet-length patterns from DPI. | حالت لایه‌گذاری تصادفی (پیشوند dd در سکرت). الگوی طول بسته‌ها را از دید DPI پنهان می‌کند. | `pages.xray.mtproto.modeSecureDesc` |
| FakeTLS Mode (ee) | حالت FakeTLS (ee) | `pages.xray.mtproto.modeTls` |
| FakeTLS (ee secret prefix): traffic looks like an ordinary HTTPS session to the domain below. The most censorship-resistant mode. | FakeTLS (پیشوند ee در سکرت): ترافیک شبیه یک نشست معمولی HTTPS به دامنه زیر دیده می‌شود. مقاوم‌ترین حالت در برابر سانسور. | `pages.xray.mtproto.modeTlsDesc` |
| FakeTLS Domain | دامنه FakeTLS | `pages.xray.mtproto.tlsDomain` |
| The domain the FakeTLS links impersonate, encoded into every ee secret on this inbound. Pick a real, reachable HTTPS site that is plausible and not itself blocked. Changing it invalidates the ee links already handed out. | دامنه‌ای که لینک‌های FakeTLS خود را جای آن جا می‌زنند و درون هر سکرت ee این ورودی کدگذاری می‌شود. یک سایت HTTPS واقعی، در دسترس، باورپذیر و فیلترنشده انتخاب کنید. تغییر آن لینک‌های ee که قبلا داده‌اید را باطل می‌کند. | `pages.xray.mtproto.tlsDomainDesc` |
| User Limit | محدودیت کاربر | `pages.xray.mtproto.userLimit` |
| Max simultaneous client IPs per account, enforced by the proxy itself (the excess connection is refused). The default is 10; 0 is not unlimited, it allows 16. Devices sharing one IP behind NAT count as one. | بیشترین آی‌پی همزمان برای هر حساب که خود پروکسی آن را اعمال می‌کند (اتصال اضافی رد می‌شود). مقدار پیش‌فرض ۱۰ است؛ مقدار ۰ بدون محدودیت نیست و ۱۶ را مجاز می‌کند. دستگاه‌هایی که پشت NAT یک آی‌پی مشترک دارند یکی حساب می‌شوند. | `pages.xray.mtproto.userLimitDesc` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.tlsDomain`
- `mtprotoExternalProxy`
- `row.dest`
- `row.port`
- `row.remark`

</details>

<a id="template-54"></a>
## form/protocol_legacy/openconnect.html

[Source template](../web/html/form/protocol_legacy/openconnect.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| None | هیچ | `none` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. | نمایش آدرس جایگزین سرور، مانند میزبان رله یا فوروارد پورت، در مشخصات اتصال و اطلاعات حساب؛ برای هر مقصد یک مورد اضافه کنید. | `pages.inboundForm.advertiseAnAlternateServerAddressARelay` |
| Allow connected clients to reach each other | اجازه ارتباط کاربران متصل با یکدیگر | `pages.inboundForm.allowConnectedClientsToReachEachOther` |
| Also reach clients of other inbounds (both inbounds must enable this) | اجازه ارتباط با کاربران سایر ورودی‌ها؛ باید در هر دو ورودی فعال باشد | `pages.inboundForm.alsoReachClientsOfOtherInboundsBoth` |
| Assigned automatically on save | هنگام ذخیره خودکار تعیین می‌شود | `pages.inboundForm.assignedAutomaticallyOnSave` |
| Auto-managed contiguous block (10.4.x). Grows automatically as clients are added. | بازه پیوسته آدرس‌ها در 10.4.x به‌صورت خودکار مدیریت و با افزودن کاربران بزرگ‌تر می‌شود. | `pages.inboundForm.autoManagedContiguousBlock104X` |
| Certificate Source | منبع گواهی | `pages.inboundForm.certificateSource` |
| Client to Client | ارتباط کاربران با هم | `pages.inboundForm.clientToClient` |
| Content | محتوا | `pages.inboundForm.content` |
| Cross Inbound | ارتباط بین ورودی‌ها | `pages.inboundForm.crossInbound` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| Generate Self-Signed Cert | ساخت گواهی خودامضا | `pages.inboundForm.generateSelfSignedCert` |
| IP Range | بازه IP | `pages.inboundForm.ipRange` |
| Path | مسیر فایل | `pages.inboundForm.path` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| TLS Certificate | گواهی TLS | `pages.inboundForm.tlsCertificate` |
| User Limit | محدودیت دستگاه | `pages.inboundForm.userLimit` |
| User Limit Strategy | روش اعمال محدودیت دستگاه | `pages.inboundForm.userLimitStrategy` |
| When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. | وقتی حساب به محدودیت دستگاه رسیده و دستگاه جدید متصل می‌شود، اتصال جدید رد شود یا پذیرفته و قدیمی‌ترین دستگاه همان حساب قطع شود. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts51` |
| Port | پورت | `pages.inbounds.port` |
| Certificate | گواهی | `pages.inbounds.useManagedCert` |
| Certificate Path | مسیر گواهینامه | `pages.interface.certificatePath` |
| Key Path | مسیر کلیدی | `pages.interface.keyPath` |
| Server Certificate | گواهی سرور | `pages.interface.serverCertificate` |
| Server Key | کلید سرور | `pages.interface.serverKey` |
| Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. | حداکثر دستگاه‌های هم‌زمان هر حساب، هرکدام با IP تونل جدا. پیش‌فرض 10 و حداکثر 64 است. صفر یعنی رزرو 16 آدرس، نه نامحدود. | `pages.interface.simultaneousDevicesPerAccountEachGetsItsOwn` |
| Use the panel's TLS certificate paths | از مسیرهای گواهی TLS پانل استفاده کنید | `pages.interface.useThePanelSTLSCertificatePaths` |
| Expired | منقضی شده | `pages.settings.ssl.expired` |
| Self-signed | خودامضا | `pages.settings.ssl.selfSigned` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.certificate`
- `inbound.settings.certificateFile`
- `inbound.settings.clientToClient`
- `inbound.settings.crossInbound`
- `inbound.settings.dns1`
- `inbound.settings.dns2`
- `inbound.settings.key`
- `inbound.settings.keyFile`
- `inbound.settings.mtu`
- `inbound.settings.tlsUseFile`
- `inbound.settings.userLimitStrategy`
- `row.dest`
- `row.port`
- `row.remark`
- `vpnExternalProxy`

</details>

<a id="template-55"></a>
## form/protocol_legacy/openvpn.html

[Source template](../web/html/form/protocol_legacy/openvpn.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| All Devices | همه دستگاه‌ها | `pages.inboundForm.allDevices` |
| Allow connected clients to reach each other | اجازه ارتباط کاربران متصل با یکدیگر | `pages.inboundForm.allowConnectedClientsToReachEachOther` |
| Also reach clients of other inbounds (both inbounds must enable this) | اجازه ارتباط با کاربران سایر ورودی‌ها؛ باید در هر دو ورودی فعال باشد | `pages.inboundForm.alsoReachClientsOfOtherInboundsBoth` |
| Assigned automatically on save | هنگام ذخیره خودکار تعیین می‌شود | `pages.inboundForm.assignedAutomaticallyOnSave` |
| Certificate Source | منبع گواهی | `pages.inboundForm.certificateSource` |
| Certificates | گواهی‌ها | `pages.inboundForm.certificates` |
| Client Config | پیکربندی کاربر | `pages.inboundForm.clientConfig` |
| Client to Client | ارتباط کاربران با هم | `pages.inboundForm.clientToClient` |
| Content | محتوا | `pages.inboundForm.content` |
| Content: paste or generate PEM stored in the panel. File Paths: point OpenVPN at existing cert files already on the server — nothing is generated or written. | محتوا: گواهی PEM را وارد یا تولید کنید تا در پنل ذخیره شود. مسیر فایل: از گواهی‌های موجود روی سرور استفاده می‌شود و چیزی تولید یا نوشته نمی‌شود. | `pages.inboundForm.contentPasteOrGeneratePemStoredIn` |
| Cross Inbound | ارتباط بین ورودی‌ها | `pages.inboundForm.crossInbound` |
| Custom | سفارشی | `pages.inboundForm.custom` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| File Paths | مسیر فایل‌ها | `pages.inboundForm.filePaths` |
| Friendly Name | نام نمایشی | `pages.inboundForm.friendlyName` |
| Generate Self-Signed CA | ساخت CA خودامضا | `pages.inboundForm.generateSelfSignedCa` |
| IP Range | بازه IP | `pages.inboundForm.ipRange` |
| Name shown for the imported profile in OpenVPN Connect, written into the .ovpn as `setenv FRIENDLY_NAME`. Leave blank to omit it, and the app falls back to the file name. | نام پروفایل در OpenVPN Connect با دستور setenv FRIENDLY_NAME داخل فایل .ovpn نوشته می‌شود. اگر خالی بماند، برنامه نام فایل را نمایش می‌دهد. | `pages.inboundForm.nameShownForTheImportedProfileIn` |
| New Devices | دستگاه‌های جدید | `pages.inboundForm.newDevices` |
| Old Devices | دستگاه‌های قدیمی | `pages.inboundForm.oldDevices` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| TCP Config (.ovpn) | پیکربندی TCP (.ovpn) | `pages.inboundForm.tcpConfigOvpn` |
| UDP Config (.ovpn) | پیکربندی UDP (.ovpn) | `pages.inboundForm.udpConfigOvpn` |
| User Limit | محدودیت دستگاه | `pages.inboundForm.userLimit` |
| User Limit Strategy | روش اعمال محدودیت دستگاه | `pages.inboundForm.userLimitStrategy` |
| When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. | وقتی حساب به محدودیت دستگاه رسیده و دستگاه جدید متصل می‌شود، اتصال جدید رد شود یا پذیرفته و قدیمی‌ترین دستگاه همان حساب قطع شود. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts51` |
| Wrap the TLS control channel in a pre-shared key, which hides the handshake from probes. Optional: turn it off and no key is needed. Changing this on a live inbound means every client must re-import its profile. | کانال کنترل TLS با کلید مشترک پوشانده می‌شود تا دست‌دهی کمتر قابل تشخیص باشد. اختیاری است؛ در حالت خاموش کلید لازم نیست. تغییر آن روی ورودی فعال، نیاز به واردکردن دوباره پروفایل در تمام کلاینت‌ها دارد. | `pages.inboundForm.wrapTheTlsControlChannelInA` |
| Port | پورت | `pages.inbounds.port` |
| AEAD — modern | AEAD - مدرن | `pages.interface.aeadModern` |
| Auto-generated | به صورت خودکار تولید می شود | `pages.interface.autoGenerated` |
| Auto-generated from CA | تولید خودکار از CA | `pages.interface.autoGeneratedFromCA` |
| Automatically managed address block. UDP uses 10.2.x and TCP uses the corresponding 10.3.x range. The block grows as clients are added. | محدودهٔ آدرس خودکار است. UDP از 10.2.x و TCP از محدودهٔ متناظر 10.3.x استفاده می‌کند. با افزودن کاربر، محدوده بزرگ‌تر می‌شود. | `pages.interface.autoManagedContiguousBlockUDPShownTCPMirrors` |
| CA Certificate File | فایل گواهی CA | `pages.interface.caCertificateFile` |
| CA Key | کلید CA | `pages.interface.caKey` |
| CBC — legacy | CBC - میراث | `pages.interface.cbcLegacy` |
| Mode | حالت | `pages.interface.mode` |
| Server Certificate | گواهی سرور | `pages.interface.serverCertificate` |
| Server Certificate File | فایل گواهی سرور | `pages.interface.serverCertificateFile` |
| Server Key | کلید سرور | `pages.interface.serverKey` |
| Server Key File | فایل کلید سرور | `pages.interface.serverKeyFile` |
| Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. | حداکثر دستگاه‌های هم‌زمان هر حساب، هرکدام با IP تونل جدا. پیش‌فرض 10 و حداکثر 64 است. صفر یعنی رزرو 16 آدرس، نه نامحدود. | `pages.interface.simultaneousDevicesPerAccountEachGetsItsOwn` |
| TLS-Crypt Key File | فایل کلید TLS-Crypt | `pages.interface.tlsCryptKeyFile` |
| CA Certificate | گواهی CA | `pages.xray.outbound.vpnOutCaCert` |
| tls-crypt Key | کلید tls-crypt | `pages.xray.outbound.vpnOutTlsCrypt` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.caCert`
- `inbound.settings.caCertFile`
- `inbound.settings.caKey`
- `inbound.settings.clientToClient`
- `inbound.settings.crossInbound`
- `inbound.settings.dns1`
- `inbound.settings.dns2`
- `inbound.settings.friendlyName`
- `inbound.settings.mtu`
- `inbound.settings.serverCert`
- `inbound.settings.serverCertFile`
- `inbound.settings.serverKey`
- `inbound.settings.serverKeyFile`
- `inbound.settings.tlsCrypt`
- `inbound.settings.tlsCryptEnable`
- `inbound.settings.tlsCryptFile`
- `inbound.settings.userLimitStrategy`
- `ovpnExternalProxy`
- `row.dest`
- `row.port`
- `row.remark`

</details>

<a id="template-56"></a>
## form/protocol_legacy/pptp.html

[Source template](../web/html/form/protocol_legacy/pptp.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. | نمایش آدرس جایگزین سرور، مانند میزبان رله یا فوروارد پورت، در مشخصات اتصال و اطلاعات حساب؛ برای هر مقصد یک مورد اضافه کنید. | `pages.inboundForm.advertiseAnAlternateServerAddressARelay` |
| Allow connected clients to reach each other | اجازه ارتباط کاربران متصل با یکدیگر | `pages.inboundForm.allowConnectedClientsToReachEachOther` |
| Also reach clients of other inbounds (both inbounds must enable this) | اجازه ارتباط با کاربران سایر ورودی‌ها؛ باید در هر دو ورودی فعال باشد | `pages.inboundForm.alsoReachClientsOfOtherInboundsBoth` |
| Client to Client | ارتباط کاربران با هم | `pages.inboundForm.clientToClient` |
| Cross Inbound | ارتباط بین ورودی‌ها | `pages.inboundForm.crossInbound` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| IP Range | بازه IP | `pages.inboundForm.ipRange` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| User Limit | محدودیت دستگاه | `pages.inboundForm.userLimit` |
| User Limit Strategy | روش اعمال محدودیت دستگاه | `pages.inboundForm.userLimitStrategy` |
| When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. | وقتی حساب به محدودیت دستگاه رسیده و دستگاه جدید متصل می‌شود، اتصال جدید رد شود یا پذیرفته و قدیمی‌ترین دستگاه همان حساب قطع شود. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts51` |
| Port | پورت | `pages.inbounds.port` |
| Leave blank to assign a range automatically. A new range is added when the current range is full. | برای اختصاص خودکار محدوده، خالی بگذارید. با پرشدن محدودهٔ فعلی، محدودهٔ تازه اضافه می‌شود. | `pages.interface.leaveEmptyToAutoAssignANewRange` |
| Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. | حداکثر دستگاه‌های هم‌زمان هر حساب، هرکدام با IP تونل جدا. پیش‌فرض 10 و حداکثر 64 است. صفر یعنی رزرو 16 آدرس، نه نامحدود. | `pages.interface.simultaneousDevicesPerAccountEachGetsItsOwn` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.clientToClient`
- `inbound.settings.crossInbound`
- `inbound.settings.dns1`
- `inbound.settings.dns2`
- `inbound.settings.ipRanges[index]`
- `inbound.settings.mtu`
- `inbound.settings.userLimitStrategy`
- `row.dest`
- `row.port`
- `row.remark`
- `vpnExternalProxy`

</details>

<a id="template-57"></a>
## form/protocol_legacy/ssh.html

[Source template](../web/html/form/protocol_legacy/ssh.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| Alternate Endpoint(s) (a relay/CDN host:port) written into the generated client config instead of this server's address. Leave off to use the panel host. | مقصدهای جایگزین به شکل میزبان و پورت رله یا CDN در پیکربندی کاربر قرار می‌گیرند. برای استفاده از آدرس پنل، خاموش بگذارید. | `pages.inboundForm.alternateEndpointSARelayCdnHost61` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| IP Limit | محدودیت IP | `pages.inboundForm.ipLimit` |
| IP Limit Strategy | روش اعمال محدودیت IP | `pages.inboundForm.ipLimitStrategy` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| When an account is already at its IP limit and a new client IP connects: reject the new one, or accept it and disconnect that account's oldest IP (all of its sessions). | هنگام رسیدن حساب به محدودیت IP، اتصال IP جدید رد شود یا پذیرفته و تمام نشست‌های قدیمی‌ترین IP همان حساب قطع شوند. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts60` |
| Port | پورت | `pages.inbounds.port` |
| Maximum simultaneous source IPs per account: default 10, maximum 64, zero unlimited. Devices behind one NAT count as one IP. At the limit, reject the new IP or evict the oldest IP. | حداکثر IP مبدأ هم‌زمان هر حساب: پیش‌فرض 10، حداکثر 64 و صفر نامحدود. دستگاه‌های پشت یک NAT یک IP حساب می‌شوند. با رسیدن به سقف، IP تازه رد یا قدیمی‌ترین IP خارج می‌شود. | `pages.interface.maxSimultaneousClientIPsPerAccountOnThis` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.userLimitStrategy`
- `row.dest`
- `row.port`
- `row.remark`
- `wgcExternalProxy`

</details>

<a id="template-58"></a>
## form/protocol_legacy/sstp.html

[Source template](../web/html/form/protocol_legacy/sstp.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| None | هیچ | `none` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| Advertise an alternate server address (a relay / port-forward host) in the exported credentials and account info instead of the panel host. Add one entry per endpoint. | نمایش آدرس جایگزین سرور، مانند میزبان رله یا فوروارد پورت، در مشخصات اتصال و اطلاعات حساب؛ برای هر مقصد یک مورد اضافه کنید. | `pages.inboundForm.advertiseAnAlternateServerAddressARelay` |
| Allow connected clients to reach each other | اجازه ارتباط کاربران متصل با یکدیگر | `pages.inboundForm.allowConnectedClientsToReachEachOther` |
| Also reach clients of other inbounds (both inbounds must enable this) | اجازه ارتباط با کاربران سایر ورودی‌ها؛ باید در هر دو ورودی فعال باشد | `pages.inboundForm.alsoReachClientsOfOtherInboundsBoth` |
| Assigned automatically on save | هنگام ذخیره خودکار تعیین می‌شود | `pages.inboundForm.assignedAutomaticallyOnSave` |
| Auto-managed contiguous block (10.5.x). Grows automatically as clients are added. | بازه پیوسته آدرس‌ها در 10.5.x به‌صورت خودکار مدیریت و با افزودن کاربران بزرگ‌تر می‌شود. | `pages.inboundForm.autoManagedContiguousBlock105X` |
| Certificate Source | منبع گواهی | `pages.inboundForm.certificateSource` |
| Client to Client | ارتباط کاربران با هم | `pages.inboundForm.clientToClient` |
| Content | محتوا | `pages.inboundForm.content` |
| Cross Inbound | ارتباط بین ورودی‌ها | `pages.inboundForm.crossInbound` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| Generate Self-Signed Cert | ساخت گواهی خودامضا | `pages.inboundForm.generateSelfSignedCert` |
| IP Range | بازه IP | `pages.inboundForm.ipRange` |
| Path | مسیر فایل | `pages.inboundForm.path` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| TLS Certificate | گواهی TLS | `pages.inboundForm.tlsCertificate` |
| User Limit | محدودیت دستگاه | `pages.inboundForm.userLimit` |
| User Limit Strategy | روش اعمال محدودیت دستگاه | `pages.inboundForm.userLimitStrategy` |
| When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. | وقتی حساب به محدودیت دستگاه رسیده و دستگاه جدید متصل می‌شود، اتصال جدید رد شود یا پذیرفته و قدیمی‌ترین دستگاه همان حساب قطع شود. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts51` |
| Port | پورت | `pages.inbounds.port` |
| Certificate | گواهی | `pages.inbounds.useManagedCert` |
| Certificate Path | مسیر گواهینامه | `pages.interface.certificatePath` |
| Key Path | مسیر کلیدی | `pages.interface.keyPath` |
| Server Certificate | گواهی سرور | `pages.interface.serverCertificate` |
| Server Key | کلید سرور | `pages.interface.serverKey` |
| Maximum simultaneous devices per account, each with its own tunnel IP. Default 10, maximum 64. Zero reserves 16 IP addresses per account and does not mean unlimited. | حداکثر دستگاه‌های هم‌زمان هر حساب، هرکدام با IP تونل جدا. پیش‌فرض 10 و حداکثر 64 است. صفر یعنی رزرو 16 آدرس، نه نامحدود. | `pages.interface.simultaneousDevicesPerAccountEachGetsItsOwn` |
| Use the panel's TLS certificate paths | از مسیرهای گواهی TLS پانل استفاده کنید | `pages.interface.useThePanelSTLSCertificatePaths` |
| Expired | منقضی شده | `pages.settings.ssl.expired` |
| Self-signed | خودامضا | `pages.settings.ssl.selfSigned` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.certificate`
- `inbound.settings.certificateFile`
- `inbound.settings.clientToClient`
- `inbound.settings.crossInbound`
- `inbound.settings.dns1`
- `inbound.settings.dns2`
- `inbound.settings.key`
- `inbound.settings.keyFile`
- `inbound.settings.mtu`
- `inbound.settings.tlsUseFile`
- `inbound.settings.userLimitStrategy`
- `row.dest`
- `row.port`
- `row.remark`
- `vpnExternalProxy`

</details>

<a id="template-59"></a>
## form/protocol_legacy/vless.html

[Source template](../web/html/form/protocol_legacy/vless.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Encryption | رمزگذاری | `encryption` |
| None | هیچ | `none` |
| Number of Clients | تعداد کاربران | `pages.client.clientCount` |
| Clear | پاک‌کردن | `pages.inboundForm.clear` |
| Flow | جریان | `pages.inboundForm.flow` |
| Get New keys | ساخت کلیدهای جدید | `pages.inboundForm.getNewKeys` |
| ML-KEM-768 (Post-Quantum) | ML-KEM-768؛ پساکوانتومی | `pages.inboundForm.mlKem768PostQuantum` |
| None | هیچ‌کدام | `pages.inboundForm.none` |
| Rand | تصادفی | `pages.inboundForm.rand` |
| Reset | بازنشانی | `pages.inboundForm.reset` |
| VLESS over TLS or REALITY on a TCP transport wants xtls-rprx-vision. Leave it on None for any other transport. | برای VLESS با TLS یا REALITY روی TCP از xtls-rprx-vision استفاده کنید؛ برای سایر روش‌های انتقال روی هیچ‌کدام بگذارید. | `pages.inboundForm.vlessOverTlsOrRealityOnA` |
| X25519 (not Post-Quantum) | X25519؛ بدون مقاومت پساکوانتومی | `pages.inboundForm.x25519NotPostQuantum` |
| Client | کاربر | `pages.inbounds.client` |
| Client Settings | تنظیمات کاربر | `pages.inbounds.clientSettings` |
| Protocol settings that apply to every account served on this inbound. | تنظیمات پروتکل که برای همه حساب‌های این ورودی اعمال می‌شود. | `pages.inbounds.clientSettingsDesc` |
| Email | ایمیل | `pages.inbounds.email` |
| Fallbacks | بازگشت به عقب | `pages.interface.fallbacks` |
| Vision Seed | دانه Vision | `pages.interface.visionSeed` |
| Authentication | احراز هویت | `pages.xray.outbound.sshOutAuth` |
| Path | مسیر | `path` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `fallback.alpn`
- `fallback.dest`
- `fallback.name`
- `fallback.path`
- `fallback.xver`
- `inbound.settings.decryption`
- `inbound.settings.encryption`
- `inbound.settings.flow`
- `inbound.settings.selectedAuth`

</details>

<a id="template-60"></a>
## form/protocol_legacy/wgc.html

[Source template](../web/html/form/protocol_legacy/wgc.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| Accept | پذیرش | `pages.inboundForm.accept` |
| Allow connected clients to reach each other | اجازه ارتباط کاربران متصل با یکدیگر | `pages.inboundForm.allowConnectedClientsToReachEachOther` |
| Also reach clients of other inbounds (both inbounds must enable this) | اجازه ارتباط با کاربران سایر ورودی‌ها؛ باید در هر دو ورودی فعال باشد | `pages.inboundForm.alsoReachClientsOfOtherInboundsBoth` |
| Alternate Endpoint(s) (a relay/CDN host:port) written into the generated client config and QR instead of this server's address. Clients dial the first that works. Leave off to use the panel host. | مقصدهای جایگزین در پیکربندی و کد QR قرار می‌گیرند. کلاینت اولین مقصد قابل اتصال را انتخاب می‌کند. برای استفاده از آدرس پنل، خاموش بگذارید. | `pages.inboundForm.alternateEndpointSARelayCdnHost65` |
| Assigned automatically on save | هنگام ذخیره خودکار تعیین می‌شود | `pages.inboundForm.assignedAutomaticallyOnSave` |
| Auto-managed contiguous block (10.7.x). Grows automatically as clients are added. | بازه پیوسته آدرس‌ها در 10.7.x به‌صورت خودکار مدیریت و با افزودن کاربران بزرگ‌تر می‌شود. | `pages.inboundForm.autoManagedContiguousBlock107X` |
| Client to Client | ارتباط کاربران با هم | `pages.inboundForm.clientToClient` |
| Cross Inbound | ارتباط بین ورودی‌ها | `pages.inboundForm.crossInbound` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| IP Range | بازه IP | `pages.inboundForm.ipRange` |
| Preshared Key | کلید مشترک | `pages.inboundForm.presharedKey` |
| Reject | ردکردن | `pages.inboundForm.reject` |
| Server Public Key | کلید عمومی سرور | `pages.inboundForm.serverPublicKey` |
| User Limit | محدودیت دستگاه | `pages.inboundForm.userLimit` |
| User Limit Strategy | روش اعمال محدودیت دستگاه | `pages.inboundForm.userLimitStrategy` |
| When an account is already at its device limit and another device connects: reject the new one, or accept it and disconnect that account's oldest device. | وقتی حساب به محدودیت دستگاه رسیده و دستگاه جدید متصل می‌شود، اتصال جدید رد شود یا پذیرفته و قدیمی‌ترین دستگاه همان حساب قطع شود. | `pages.inboundForm.whenAnAccountIsAlreadyAtIts51` |
| Port | پورت | `pages.inbounds.port` |
| Optional extra symmetric protection. The server generates a preshared key per account; no manual key is required. | محافظت متقارنِ اضافی. سرور برای هر حساب کلید مشترک تولید می‌کند؛ نیازی به ورود دستی نیست. | `pages.interface.addAPresharedKeyAnExtraSymmetricLayer` |
| Device slots per account. Each slot gets its own keys, configuration and tunnel IP. Use a separate configuration on each device; reusing one configuration shares a single slot. | تعداد جایگاه دستگاه در هر حساب. هر جایگاه کلید، کانفیگ و IP تونل جدا دارد. روی هر دستگاه از کانفیگ خودش استفاده کنید؛ کپی یک کانفیگ یعنی اشتراک یک جایگاه. | `pages.interface.howManyDEVICESEachAccountMayRunAt` |
| The server public key is generated automatically when the inbound is saved. | کلید عمومی سرور هنگام ذخیرهٔ اینباند خودکار تولید می‌شود. | `pages.interface.theServerSPublicKeyGeneratedAutomaticallyOn` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.settings.clientToClient`
- `inbound.settings.crossInbound`
- `inbound.settings.dns1`
- `inbound.settings.dns2`
- `inbound.settings.mtu`
- `inbound.settings.pskEnable`
- `inbound.settings.userLimitStrategy`
- `row.dest`
- `row.port`
- `row.remark`
- `wgcExternalProxy`

</details>

<a id="template-61"></a>
## form/reality_settings.html

[Source template](../web/html/form/reality_settings.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Clear | پاک‌کردن | `pages.inboundForm.clear` |
| Private Key | کلید خصوصی | `pages.inbounds.privatekey` |
| Public Key | کلید عمومی | `pages.inbounds.publicKey` |
| Get New Cert | گواهی جدید دریافت کنید | `pages.interface.getNewCert` |
| Get New Seed | بذر جدید بگیرید | `pages.interface.getNewSeed` |
| Max Client Ver | نسخه Max Client | `pages.interface.maxClientVer` |
| Max Time Diff (ms) | حداکثر اختلاف زمانی (میلی‌ثانیه) | `pages.interface.maxTimeDiffMs` |
| Min Client Ver | نسخه حداقل مشتری | `pages.interface.minClientVer` |
| mldsa65 Verify | mldsa65 تأیید کنید | `pages.interface.mldsa65Verify` |
| Short IDs | شناسه های کوتاه | `pages.interface.shortIDs` |
| Show | نمایش دهید | `pages.interface.show` |
| Target | هدف | `pages.interface.target` |
| Reset | ریست | `reset` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.stream.reality.maxClientVer`
- `inbound.stream.reality.maxTimediff`
- `inbound.stream.reality.minClientVer`
- `inbound.stream.reality.mldsa65Seed`
- `inbound.stream.reality.privateKey`
- `inbound.stream.reality.serverNames`
- `inbound.stream.reality.settings.fingerprint`
- `inbound.stream.reality.settings.mldsa65Verify`
- `inbound.stream.reality.settings.publicKey`
- `inbound.stream.reality.settings.spiderX`
- `inbound.stream.reality.shortIds`
- `inbound.stream.reality.show`
- `inbound.stream.reality.target`
- `inbound.stream.reality.xver`

</details>

<a id="template-62"></a>
## form/sniffing.html

[Source template](../web/html/form/sniffing.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Enabled | فعال | `enabled` |
| It is recommended to keep the default | توصیه‌می‌شود به‌طور پیش‌فرض حفظ‌شود | `pages.inbounds.noRecommendKeepDefault` |
| Domains Excluded | دامنه ها مستثنی شدند | `pages.interface.domainsExcluded` |
| IPs Excluded | IP ها مستثنی شدند | `pages.interface.ipsExcluded` |
| Metadata Only | فقط فراداده | `pages.interface.metadataOnly` |
| Route Only | فقط مسیر | `pages.interface.routeOnly` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.sniffing.destOverride`
- `inbound.sniffing.domainsExcluded`
- `inbound.sniffing.enabled`
- `inbound.sniffing.ipsExcluded`
- `inbound.sniffing.metadataOnly`
- `inbound.sniffing.routeOnly`

</details>

<a id="template-63"></a>
## form/stream/external_proxy.html

[Source template](../web/html/form/stream/external_proxy.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| None | هیچ | `none` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| Port | پورت | `pages.inbounds.port` |
| Same | همسان | `pages.inbounds.same` |
| Force TLS | زور TLS | `pages.interface.forceTLS` |
| Remark | نام | `remark` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `externalProxy`
- `row.dest`
- `row.forceTls`
- `row.port`
- `row.remark`

</details>

<a id="template-64"></a>
## form/stream/stream_finalmask.html

[Source template](../web/html/form/stream/stream_finalmask.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Clients | کاربران | `clients` |
| Rand | تصادفی | `pages.inboundForm.rand` |
| Client | کاربر | `pages.inbounds.client` |
| Array | آرایه | `pages.interface.array` |
| binary data | داده های باینری | `pages.interface.binaryData` |
| Brutal download rate | سرعت دانلود Brutal | `pages.interface.brutalDown` |
| Brutal upload rate | سرعت آپلود Brutal | `pages.interface.brutalUp` |
| Congestion | ازدحام | `pages.interface.congestion` |
| Custom Table | جدول سفارشی | `pages.interface.customTable` |
| Custom Tables | جداول سفارشی | `pages.interface.customTables` |
| Debug | اشکال زدایی | `pages.interface.debug` |
| Delay | تاخیر | `pages.interface.delay` |
| Delay (ms) | تاخیر (ms) | `pages.interface.delayMs` |
| Disable Path MTU Dis | مسیر MTU Dis را غیرفعال کنید | `pages.interface.disablePathMTUDis` |
| Force Brutal | الزام الگوریتم Brutal | `pages.interface.forceBrutal` |
| Fragment | قطعه | `pages.interface.fragment` |
| Header Custom | هدر سفارشی | `pages.interface.headerCustom` |
| Header DNS | هدر DNS | `pages.interface.headerDNS` |
| Header DTLS 1.2 | هدر DTLS 1.2 | `pages.interface.headerDTLS12` |
| Header SRTP | هدر SRTP | `pages.interface.headerSRTP` |
| Header uTP | هدر uTP | `pages.interface.headerUTP` |
| Header WeChat Video | هدر ویچت ویدیو | `pages.interface.headerWeChatVideo` |
| Header WireGuard | هدر WireGuard | `pages.interface.headerWireGuard` |
| Hop Interval (s) | فاصله (های) پرش | `pages.interface.hopIntervalS` |
| Hop Ports | پورت هاپ | `pages.interface.hopPorts` |
| Init Conn Window | پنجرهٔ اولیهٔ اتصال | `pages.interface.initConnWindow` |
| Init Stream Window | راه اندازی پنجره جریان | `pages.interface.initStreamWindow` |
| Keep Alive Period (s) | فاصلهٔ حفظ اتصال (ثانیه) | `pages.interface.keepAlivePeriodS` |
| Length | طول | `pages.interface.length` |
| Max Conn Window | پنجره Max Conn | `pages.interface.maxConnWindow` |
| Max Idle Timeout (s) | حداکثر زمان بیکاری (های) | `pages.interface.maxIdleTimeoutS` |
| Max Incoming Streams | حداکثر جریان های ورودی | `pages.interface.maxIncomingStreams` |
| Max Split | مکس اسپلیت | `pages.interface.maxSplit` |
| Max Stream Window | پنجره حداکثر جریان | `pages.interface.maxStreamWindow` |
| mKCP Original | mKCP اصل | `pages.interface.mkcpOriginal` |
| Noise | سر و صدا | `pages.interface.noise` |
| Obfuscation password | رمز عبور مبهم | `pages.interface.obfuscationPassword` |
| Packet | بسته | `pages.interface.packet` |
| Packets | بسته ها | `pages.interface.packets` |
| Padding Max | حداکثر دادهٔ پوششی | `pages.interface.paddingMax` |
| Padding Min | حداقل بالشتک | `pages.interface.paddingMin` |
| QUIC Params | پارامترهای QUIC | `pages.interface.quicParams` |
| Rand Range | محدوده رند | `pages.interface.randRange` |
| Servers | سرورها | `pages.interface.servers` |
| String | رشته | `pages.interface.string` |
| TCP Masks | ماسک های TCP | `pages.interface.tcpMasks` |
| UDP Hop | UDP هاپ | `pages.interface.udpHop` |
| UDP Masks | ماسک های UDP | `pages.interface.udpMasks` |
| 0 = default | 0 = پیش فرض | `pages.interface.value0Default` |
| Domains | دامنه‌ها | `pages.xray.dns.domains` |
| Domain | دامنه | `pages.xray.outbound.domain` |
| Server | سرور | `pages.xray.outbound.server` |
| Type | نوع | `pages.xray.outbound.type` |
| Password | رمزعبور | `password` |
| Reset | ریست | `reset` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `c.packet`
- `c.rand`
- `c.randRange`
- `c.type`
- `inbound.stream.finalmask.enableQuicParams`
- `inbound.stream.finalmask.quicParams.brutalDown`
- `inbound.stream.finalmask.quicParams.brutalUp`
- `inbound.stream.finalmask.quicParams.congestion`
- `inbound.stream.finalmask.quicParams.debug`
- `inbound.stream.finalmask.quicParams.disablePathMTUDiscovery`
- `inbound.stream.finalmask.quicParams.hasUdpHop`
- `inbound.stream.finalmask.quicParams.initConnectionReceiveWindow`
- `inbound.stream.finalmask.quicParams.initStreamReceiveWindow`
- `inbound.stream.finalmask.quicParams.keepAlivePeriod`
- `inbound.stream.finalmask.quicParams.maxConnectionReceiveWindow`
- `inbound.stream.finalmask.quicParams.maxIdleTimeout`
- `inbound.stream.finalmask.quicParams.maxIncomingStreams`
- `inbound.stream.finalmask.quicParams.maxStreamReceiveWindow`
- `inbound.stream.finalmask.quicParams.udpHop.interval`
- `inbound.stream.finalmask.quicParams.udpHop.ports`
- `item.delay`
- `item.packet`
- `item.rand`
- `item.randRange`
- `item.type`
- `mask.settings.ascii`
- `mask.settings.customTable`
- `mask.settings.customTables`
- `mask.settings.delay`
- `mask.settings.domain`
- `mask.settings.domains`
- `mask.settings.id`
- `mask.settings.ip`
- `mask.settings.length`
- `mask.settings.maxSplit`
- `mask.settings.packets`
- `mask.settings.paddingMax`
- `mask.settings.paddingMin`
- `mask.settings.password`
- `mask.settings.reset`
- `mask.type`
- `n.delay`
- `n.packet`
- `n.rand`
- `n.randRange`
- `n.type`
- `s.packet`
- `s.rand`
- `s.randRange`
- `s.type`

</details>

<a id="template-65"></a>
## form/stream/stream_grpc.html

[Source template](../web/html/form/stream/stream_grpc.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Authority | اختیار | `pages.interface.authority` |
| Multi Mode | حالت چندگانه | `pages.interface.multiMode` |
| Service name | نام سرویس | `pages.settings.service.name` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.stream.grpc.authority`
- `inbound.stream.grpc.multiMode`
- `inbound.stream.grpc.serviceName`

</details>

<a id="template-66"></a>
## form/stream/stream_httpupgrade.html

[Source template](../web/html/form/stream/stream_httpupgrade.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| Name | نام | `pages.inbounds.stream.general.name` |
| Value | مقدار | `pages.inbounds.stream.general.value` |
| Request Header | سربرگ درخواست | `pages.inbounds.stream.tcp.requestHeader` |
| Path | مسیر | `path` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `header.name`
- `header.value`
- `inbound.stream.httpupgrade.acceptProxyProtocol`
- `inbound.stream.httpupgrade.host`
- `inbound.stream.httpupgrade.path`

</details>

<a id="template-67"></a>
## form/stream/stream_hysteria.html

[Source template](../web/html/form/stream/stream_hysteria.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Directory | پوشه | `pages.inboundForm.directory` |
| Fixed String | متن ثابت | `pages.inboundForm.fixedString` |
| Optional Salamander password. Leave empty to disable obfuscation. | رمز اختیاری Salamander؛ برای غیرفعال کردن مبهم‌سازی، خالی بگذارید. | `pages.inboundForm.hysteriaObfsHint` |
| Allow insecure TLS | اجازهٔ TLS ناامن | `pages.inboundForm.insecure` |
| Masquerade | پوشش ظاهری | `pages.inboundForm.masquerade` |
| Response Body | محتوای پاسخ | `pages.inboundForm.responseBody` |
| Reverse Proxy | پراکسی معکوس | `pages.inboundForm.reverseProxy` |
| Rewrite host | بازنویسی میزبان | `pages.inboundForm.rewriteHost` |
| Static Files | فایل‌های ثابت | `pages.inboundForm.staticFiles` |
| HTTP status code | کد وضعیت HTTP | `pages.inboundForm.statusCode` |
| Type | نوع | `pages.inboundForm.type` |
| UDP idle timeout (seconds) | مهلت بی‌فعالیتی UDP (ثانیه) | `pages.inboundForm.udpIdleTimeout` |
| Upstream URL | آدرس سایت مقصد | `pages.inboundForm.upstreamUrl` |
| Name | نام | `pages.inbounds.stream.general.name` |
| Value | مقدار | `pages.inbounds.stream.general.value` |
| Request Header | سربرگ درخواست | `pages.inbounds.stream.tcp.requestHeader` |
| Password | رمزعبور | `password` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `header.name`
- `header.value`
- `inbound.stream.hysteria.masquerade.content`
- `inbound.stream.hysteria.masquerade.dir`
- `inbound.stream.hysteria.masquerade.insecure`
- `inbound.stream.hysteria.masquerade.rewriteHost`
- `inbound.stream.hysteria.masquerade.statusCode`
- `inbound.stream.hysteria.masquerade.type`
- `inbound.stream.hysteria.masquerade.url`
- `inbound.stream.hysteria.masqueradeSwitch`
- `inbound.stream.hysteria.udpIdleTimeout`
- `inbound.stream.hysteriaObfsPassword`

</details>

<a id="template-68"></a>
## form/stream/stream_kcp.html

[Source template](../web/html/form/stream/stream_kcp.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| CWND Multiplier | ضرب کننده CWND | `pages.interface.cwndMultiplier` |
| Downlink (MB/s) | دانلود (MB/s) | `pages.interface.downlinkMBS` |
| Max Sending Window | حداکثر پنجره ارسال | `pages.interface.maxSendingWindow` |
| Uplink (MB/s) | آپلود (MB/s) | `pages.interface.uplinkMBS` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.stream.kcp.cwndMultiplier`
- `inbound.stream.kcp.downCap`
- `inbound.stream.kcp.maxSendingWindow`
- `inbound.stream.kcp.mtu`
- `inbound.stream.kcp.tti`
- `inbound.stream.kcp.upCap`

</details>

<a id="template-69"></a>
## form/stream/stream_settings.html

[Source template](../web/html/form/stream/stream_settings.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| This transport is unsupported by the selected protocol. Choose a compatible transport to change the running configuration. | این انتقال با پروتکل انتخاب‌شده سازگار نیست. برای تغییر تنظیمات جاری، انتقال سازگار انتخاب کنید. | `pages.interface.thisInboundIsRunningATransportThisProtocol` |
| Transmission | راه‌اتصال | `transmission` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.stream.network`

</details>

<a id="template-70"></a>
## form/stream/stream_sockopt.html

[Source template](../web/html/form/stream/stream_sockopt.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Interface Name | نام رابط | `pages.inboundForm.interfaceName` |
| TCP keepalive idle (seconds) | شروع بررسی TCP پس از بی‌فعالیتی (ثانیه) | `pages.inboundForm.tcpKeepAliveIdle` |
| TCP keepalive interval (seconds) | فاصلهٔ بررسی اتصال TCP (ثانیه) | `pages.inboundForm.tcpKeepAliveInterval` |
| TCP unacknowledged data timeout (milliseconds) | مهلت دادهٔ تأییدنشدهٔ TCP (میلی‌ثانیه) | `pages.inboundForm.tcpUserTimeout` |
| Dialer Proxy | پراکسی شماره گیر | `pages.interface.dialerProxy` |
| Off | خاموش | `pages.interface.off` |
| Penetrate | نفوذ کند | `pages.interface.penetrate` |
| Redirect | تغییر مسیر | `pages.interface.redirect` |
| Route Mark | علامت گذاری مسیر | `pages.interface.routeMark` |
| TCP Congestion | TCP ازدحام | `pages.interface.tcpCongestion` |
| TCP Max Seg | حداکثر اندازهٔ قطعهٔ TCP | `pages.interface.tcpMaxSeg` |
| V6 Only | فقط V6 | `pages.interface.v6Only` |
| Domain Strategy | استراتژی حل دامنه | `pages.xray.wireguard.domainStrategy` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inbound.stream.sockopt.V6Only`
- `inbound.stream.sockopt.acceptProxyProtocol`
- `inbound.stream.sockopt.dialerProxy`
- `inbound.stream.sockopt.domainStrategy`
- `inbound.stream.sockopt.interfaceName`
- `inbound.stream.sockopt.mark`
- `inbound.stream.sockopt.penetrate`
- `inbound.stream.sockopt.tcpFastOpen`
- `inbound.stream.sockopt.tcpKeepAliveIdle`
- `inbound.stream.sockopt.tcpKeepAliveInterval`
- `inbound.stream.sockopt.tcpMaxSeg`
- `inbound.stream.sockopt.tcpMptcp`
- `inbound.stream.sockopt.tcpUserTimeout`
- `inbound.stream.sockopt.tcpWindowClamp`
- `inbound.stream.sockopt.tcpcongestion`
- `inbound.stream.sockopt.tproxy`
- `inbound.stream.sockopt.trustedXForwardedFor`
- `inbound.stream.sockoptSwitch`

</details>

<a id="template-71"></a>
## form/stream/stream_tcp.html

[Source template](../web/html/form/stream/stream_tcp.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Obfuscation | مبهم‌سازی | `camouflage` |
| Name | نام | `pages.inbounds.stream.general.name` |
| Request | درخواست | `pages.inbounds.stream.general.request` |
| Response | پاسخ | `pages.inbounds.stream.general.response` |
| Value | مقدار | `pages.inbounds.stream.general.value` |
| Method | متد | `pages.inbounds.stream.tcp.method` |
| Path | مسیر | `pages.inbounds.stream.tcp.path` |
| Request Header | سربرگ درخواست | `pages.inbounds.stream.tcp.requestHeader` |
| Response Header | سربرگ پاسخ | `pages.inbounds.stream.tcp.responseHeader` |
| Status | وضعیت | `pages.inbounds.stream.tcp.status` |
| Status Desc | توضیحات وضعیت | `pages.inbounds.stream.tcp.statusDescription` |
| Version | نسخه | `pages.inbounds.stream.tcp.version` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `header.name`
- `header.value`
- `inbound.stream.tcp.acceptProxyProtocol`
- `inbound.stream.tcp.request.method`
- `inbound.stream.tcp.request.path[index]`
- `inbound.stream.tcp.request.version`
- `inbound.stream.tcp.response.reason`
- `inbound.stream.tcp.response.status`
- `inbound.stream.tcp.response.version`

</details>

<a id="template-72"></a>
## form/stream/stream_ws.html

[Source template](../web/html/form/stream/stream_ws.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| Name | نام | `pages.inbounds.stream.general.name` |
| Value | مقدار | `pages.inbounds.stream.general.value` |
| Request Header | سربرگ درخواست | `pages.inbounds.stream.tcp.requestHeader` |
| Heartbeat Period | دوره ضربان قلب | `pages.interface.heartbeatPeriod` |
| Path | مسیر | `path` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `header.name`
- `header.value`
- `inbound.stream.ws.acceptProxyProtocol`
- `inbound.stream.ws.heartbeatPeriod`
- `inbound.stream.ws.host`
- `inbound.stream.ws.path`

</details>

<a id="template-73"></a>
## form/stream/stream_xhttp.html

[Source template](../web/html/form/stream/stream_xhttp.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Host | آدرس | `host` |
| Name | نام | `pages.inbounds.stream.general.name` |
| Value | مقدار | `pages.inbounds.stream.general.value` |
| Request Header | سربرگ درخواست | `pages.inbounds.stream.tcp.requestHeader` |
| Download Settings | تنظیمات دانلود | `pages.inbounds.stream.xhttp.downloadSettings` |
| Optional stream settings, as JSON, for pulling the downlink over a separate transport. Leave empty to carry both directions over this one. | تنظیمات جریان به شکل JSON برای دریافت مسیر دانلود از یک ترنسپورت جدا. خالی بگذارید تا هر دو جهت از همین ترنسپورت عبور کنند. | `pages.inbounds.stream.xhttp.downloadSettingsDesc` |
| Invalid JSON, so the inbound cannot be saved: | JSON نامعتبر است و اینباند ذخیره نمی‌شود: | `pages.inbounds.stream.xhttp.downloadSettingsInvalid` |
| stream-one mode does not allow Download Settings. Clear it or pick another mode. | حالت stream-one از تنظیمات دانلود پشتیبانی نمی‌کند. آن را پاک کنید یا حالت دیگری انتخاب کنید. | `pages.inbounds.stream.xhttp.downloadSettingsStreamOne` |
| A header named host is not allowed here. Use the Host field above. | هدری با نام host اینجا مجاز نیست. از فیلد Host بالا استفاده کنید. | `pages.inbounds.stream.xhttp.headersHost` |
| No gRPC Header | بدون هدر gRPC | `pages.inbounds.stream.xhttp.noGRPCHeader` |
| Padding cannot be half off. Give both ends of the range a value above 0, or leave it empty. | پدینگ را نمی‌توان نیمه‌فعال کرد. هر دو سر بازه باید بزرگ‌تر از ۰ باشند، یا فیلد را خالی بگذارید. | `pages.inbounds.stream.xhttp.paddingBytesInvalid` |
| Min Post Interval (ms) | کمترین فاصله بین درخواست‌ها (میلی‌ثانیه) | `pages.inbounds.stream.xhttp.scMinPostsIntervalMs` |
| Max Header Size (Byte) | بیشترین اندازه هدر (بایت) | `pages.inbounds.stream.xhttp.serverMaxHeaderBytes` |
| This cannot be negative. Use 0 to let the core decide. | این مقدار نمی‌تواند منفی باشد. برای واگذاری به هسته، ۰ بگذارید. | `pages.inbounds.stream.xhttp.serverMaxHeaderBytesNegative` |
| This placement works only in packet-up mode, and the mode has changed. Clear it to save. | این گزینه فقط در حالت packet-up کار می‌کند و حالت تغییر کرده است. برای ذخیره آن را پاک کنید. | `pages.inbounds.stream.xhttp.uplinkDataPlacementMode` |
| Only body, header and cookie are supported here. | فقط body و header و cookie اینجا پشتیبانی می‌شوند. | `pages.inbounds.stream.xhttp.uplinkDataPlacementUnsupported` |
| GET works only in packet-up mode. Pick another method or switch the mode. | GET فقط در حالت packet-up کار می‌کند. متد دیگری انتخاب کنید یا حالت را عوض کنید. | `pages.inbounds.stream.xhttp.uplinkMethodGetMode` |
| XMUX | XMUX | `pages.inbounds.stream.xhttp.xmux` |
| Max Conn Reuses | بیشترین استفاده مجدد | `pages.inbounds.stream.xhttp.xmuxCMaxReuseTimes` |
| Max Connections and Max Concurrency are alternative strategies. Set one and leave the other at 0. | بیشترین تعداد اتصال و بیشترین هم‌زمانی دو راهکار متفاوت هستند. یکی را تنظیم کنید و دیگری را روی ۰ بگذارید. | `pages.inbounds.stream.xhttp.xmuxConflict` |
| Keep-Alive Period (sec) | دوره Keep-Alive (ث) | `pages.inbounds.stream.xhttp.xmuxHKeepAlivePeriod` |
| Max Requests/Conn | بیشترین درخواست/اتصال | `pages.inbounds.stream.xhttp.xmuxHMaxRequestTimes` |
| Max Conn Age (sec) | بیشترین عمر اتصال (ث) | `pages.inbounds.stream.xhttp.xmuxHMaxReusableSecs` |
| Max Concurrency | بیشترین هم‌زمانی | `pages.inbounds.stream.xhttp.xmuxMaxConcurrency` |
| Max Connections | بیشترین تعداد اتصال | `pages.inbounds.stream.xhttp.xmuxMaxConnections` |
| body | بدن | `pages.interface.body` |
| Default (body) | پیش‌فرض (body) | `pages.interface.defaultBody` |
| Default (POST) | پیش‌فرض (POST) | `pages.interface.defaultPOST` |
| Default (path) | پیش‌فرض (path) | `pages.interface.defaultPath` |
| Default (queryInHeader) | پیش‌فرض (queryInHeader) | `pages.interface.defaultQueryInHeader` |
| Default (repeat-x) | پیش‌فرض (repeat-x) | `pages.interface.defaultRepeatX` |
| GET (packet-up only) | GET (فقط packet-up) | `pages.interface.getPacketUpOnly` |
| Max Buffered Upload | حداکثر بارگذاری بافر | `pages.interface.maxBufferedUpload` |
| Max Upload Size (Byte) | حداکثر اندازه آپلود (بایت) | `pages.interface.maxUploadSizeByte` |
| Mode | حالت | `pages.interface.mode` |
| No SSE Header | بدون سربرگ SSE | `pages.interface.noSSEHeader` |
| Padding Bytes | بایت های پد | `pages.interface.paddingBytes` |
| Padding Header | هدر پد | `pages.interface.paddingHeader` |
| Padding Key | کلید پد | `pages.interface.paddingKey` |
| Padding Method | روش padding | `pages.interface.paddingMethod` |
| Padding Obfs Mode | حالت Obfs Padding | `pages.interface.paddingObfsMode` |
| Padding Placement | قرار دادن بالشتک | `pages.interface.paddingPlacement` |
| Sequence Key | کلید دنباله | `pages.interface.sequenceKey` |
| Sequence Placement | قرار دادن توالی | `pages.interface.sequencePlacement` |
| Session Key | کلید جلسه | `pages.interface.sessionKey` |
| Session Placement | محل قرارگیری جلسه | `pages.interface.sessionPlacement` |
| Stream-Up Server | سرور استریم آپ | `pages.interface.streamUpServer` |
| Uplink Chunk Size | اندازه تکه آپلینک | `pages.interface.uplinkChunkSize` |
| Uplink Data Key | کلید دادهٔ آپلود | `pages.interface.uplinkDataKey` |
| Uplink Data Placement | محل قرارگیری دادهٔ آپلود | `pages.interface.uplinkDataPlacement` |
| Uplink HTTP Method | روش آپلینک HTTP | `pages.interface.uplinkHTTPMethod` |
| 0 (unlimited) | 0 (نامحدود) | `pages.interface.value0Unlimited` |
| x_data | x_data | `pages.interface.xData` |
| x_session | x_session | `pages.interface.xSession` |
| invalid negative value of maxHeaderBytes | مقدار منفی maxHeaderBytes نامعتبر است | `pages.interfaceExtra.invalidNegativeValueOfMaxHeaderBytes` |
| Path | مسیر | `path` |
| Reset | ریست | `reset` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `header.name`
- `header.value`
- `inbound.stream.xhttp.downloadSettingsText`
- `inbound.stream.xhttp.host`
- `inbound.stream.xhttp.mode`
- `inbound.stream.xhttp.noGRPCHeader`
- `inbound.stream.xhttp.noSSEHeader`
- `inbound.stream.xhttp.path`
- `inbound.stream.xhttp.scMaxBufferedPosts`
- `inbound.stream.xhttp.scMaxEachPostBytes`
- `inbound.stream.xhttp.scMinPostsIntervalMs`
- `inbound.stream.xhttp.scStreamUpServerSecs`
- `inbound.stream.xhttp.seqKey`
- `inbound.stream.xhttp.seqPlacement`
- `inbound.stream.xhttp.serverMaxHeaderBytes`
- `inbound.stream.xhttp.sessionKey`
- `inbound.stream.xhttp.sessionPlacement`
- `inbound.stream.xhttp.uplinkChunkSize`
- `inbound.stream.xhttp.uplinkDataKey`
- `inbound.stream.xhttp.uplinkDataPlacement`
- `inbound.stream.xhttp.uplinkHTTPMethod`
- `inbound.stream.xhttp.xPaddingBytes`
- `inbound.stream.xhttp.xPaddingHeader`
- `inbound.stream.xhttp.xPaddingKey`
- `inbound.stream.xhttp.xPaddingMethod`
- `inbound.stream.xhttp.xPaddingObfsMode`
- `inbound.stream.xhttp.xPaddingPlacement`
- `inbound.stream.xhttp.xmux.cMaxReuseTimes`
- `inbound.stream.xhttp.xmux.hKeepAlivePeriod`
- `inbound.stream.xhttp.xmux.hMaxRequestTimes`
- `inbound.stream.xhttp.xmux.hMaxReusableSecs`
- `inbound.stream.xhttp.xmux.maxConcurrency`
- `inbound.stream.xhttp.xmux.maxConnections`

</details>

<a id="template-74"></a>
## form/tls_settings.html

[Source template](../web/html/form/tls_settings.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Digital Certificate | گواهی دیجیتال | `certificate` |
| None | هیچ | `none` |
| Clear | پاک‌کردن | `pages.inboundForm.clear` |
| File Content | محتوای فایل | `pages.inbounds.certificateContent` |
| File Path | مسیر فایل | `pages.inbounds.certificatePath` |
| Private Key | کلید خصوصی | `pages.inbounds.privatekey` |
| Public Key | کلید عمومی | `pages.inbounds.publicKey` |
| Set Cert from Panel | استفاده از گواهی پنل | `pages.inbounds.setDefaultCert` |
| Certificate | گواهی | `pages.inbounds.useManagedCert` |
| Auto | خودکار | `pages.interface.auto` |
| Build Chain | ساخت زنجیره | `pages.interface.buildChain` |
| Cipher Suites | مجموعهٔ الگوریتم‌های رمز | `pages.interface.cipherSuites` |
| Disable System Root | ریشه سیستم را غیرفعال کنید | `pages.interface.disableSystemRoot` |
| ECH force query | درخواست اجباری ECH | `pages.interface.echForceQuery` |
| Get New ECH Cert | گواهی ECH جدید را دریافت کنید | `pages.interface.getNewECHCert` |
| Min/Max Version | نسخه Min/Max | `pages.interface.minMaxVersion` |
| One Time Loading | بارگذاری یک‌باره | `pages.interface.oneTimeLoading` |
| Reject Unknown SNI | رد ناشناخته SNI | `pages.interface.rejectUnknownSNI` |
| Server Name Indication | نشانگر نام سرور | `pages.interface.serverNameIndication` |
| Session Resumption | ازسرگیری نشست | `pages.interface.sessionResumption` |
| Usage Option | گزینه استفاده | `pages.interface.usageOption` |
| Expired | منقضی شده | `pages.settings.ssl.expired` |
| Self-signed | خودامضا | `pages.settings.ssl.selfSigned` |
| Security | امنیت | `security` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `cert.buildChain`
- `cert.cert`
- `cert.certFile`
- `cert.key`
- `cert.keyFile`
- `cert.oneTimeLoading`
- `cert.usage`
- `cert.useFile`
- `inbound.stream.security`
- `inbound.stream.tls.alpn`
- `inbound.stream.tls.cipherSuites`
- `inbound.stream.tls.disableSystemRoot`
- `inbound.stream.tls.echForceQuery`
- `inbound.stream.tls.echServerKeys`
- `inbound.stream.tls.enableSessionResumption`
- `inbound.stream.tls.maxVersion`
- `inbound.stream.tls.minVersion`
- `inbound.stream.tls.rejectUnknownSni`
- `inbound.stream.tls.settings.echConfigList`
- `inbound.stream.tls.settings.fingerprint`
- `inbound.stream.tls.sni`

</details>

<a id="template-75"></a>
## groups.html

[Source template](../web/html/groups.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Delete | حذف | `delete` |
| Disabled | غیرفعال | `disabled` |
| Edit | ویرایش | `edit` |
| Inbounds | ورودی‌ها | `pages.clients.inbounds` |
| Add group | افزودن گروه | `pages.groups.add` |
| Changes to a group apply to all its users. New inbounds must be added to a group before use. | تغییر اینباندهای گروه برای همهٔ کاربران آن اعمال می‌شود. اینباند جدید را پیش از استفاده به یک گروه اضافه کنید. | `pages.groups.hint` |
| Users | کاربران | `pages.groups.members` |
| No groups available. Add inbounds to a group first. | گروهی در دسترس نیست؛ ابتدا اینباندها را به گروه اضافه کنید. | `pages.groups.noGroups` |
| Groups | گروه‌ها | `pages.groups.title` |
| Name | نام | `pages.roles.name` |
| Something went wrong | مشکلی پیش آمد | `somethingWentWrong` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `form.disabled`
- `form.inboundIds`
- `form.name`
- `form.visible`

</details>

<a id="template-76"></a>
## inbounds.html

[Source template](../web/html/inbounds.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Cancel | انصراف | `cancel` |
| Clients | کاربران | `clients` |
| Close | بستن | `close` |
| Confirm | تایید | `confirm` |
| Copied | کپی شد | `copied` |
| Copy | کپی | `copy` |
| Create | ایجاد | `create` |
| Delete | حذف | `delete` |
| Ended | منقضی | `depleted` |
| Depleting | در‌حال‌انقضا | `depletingSoon` |
| Disabled | غیرفعال | `disabled` |
| Edit | ویرایش | `edit` |
| More Information | اطلاعات بیشتر | `info` |
| Loading... | ...در حال بارگذاری | `loading` |
| Inbounds | ورودی‌ها | `menu.inbounds` |
| No data. | داده‌ای وجود ندارد. | `noData` |
| None | هیچ | `none` |
| Online | آنلاین | `online` |
| Expired | منقضی شده | `pages.clients.summaryExpired` |
| Add Inbound | افزودن ورودی | `pages.inbounds.addInbound` |
| all time | از ابتدا | `pages.inbounds.allTimeShort` |
| All Time Total Usage | کل استفاده در تمام مدت | `pages.inbounds.allTimeTrafficUsage` |
| Auto-refresh | تازه‌سازی خودکار | `pages.inbounds.autoRefresh` |
| Interval | فاصله | `pages.inbounds.autoRefreshInterval` |
| Clear | پاک‌کردن | `pages.inbounds.clearSelection` |
| Clone | شبیه‌سازی | `pages.inbounds.clone` |
| Clone | شبیه‌سازی ورودی | `pages.inbounds.cloneInbound` |
| All settings of this inbound, except Port, Listening IP, and Clients, will be applied to the clone. | همه موارد این ورودی بجز پورت، آی‌پی و کاربر‌ها شبیه‌سازی خواهند شد | `pages.inbounds.cloneInboundContent` |
| Clone | ساختن شبیه ساز | `pages.inbounds.cloneInboundOk` |
| Delete Inbound | حذف ورودی | `pages.inbounds.deleteInbound` |
| Are you sure you want to delete inbound? | آیا مطمئن به حذف ورودی هستید؟ | `pages.inbounds.deleteInboundContent` |
| Enabled | فعال | `pages.inbounds.enable` |
| Endpoint | نشانی اتصال | `pages.inbounds.endpoint` |
| Duration | مدت زمان | `pages.inbounds.expireDate` |
| Export All URLs | استخراج لینک‌ها | `pages.inbounds.export` |
| Export Inbound | استخراج ورودی | `pages.inbounds.exportInbound` |
| General Actions | عملیات کلی | `pages.inbounds.generalActions` |
| Healthy | سالم | `pages.inbounds.healthy` |
| Import | افزودن | `pages.inbounds.import` |
| Import an Inbound | افزودن یک ورودی | `pages.inbounds.importInbound` |
| Inbound | ورودی | `pages.inbounds.inbound` |
| Total Inbounds | کل ورودی‌ها | `pages.inbounds.inboundCount` |
| Inbound's Data | داده‌های ورودی | `pages.inbounds.inboundData` |
| Modify Inbound | ویرایش ورودی | `pages.inbounds.modifyInbound` |
| No limit | بدون محدودیت | `pages.inbounds.noLimit` |
| Delete | حذف | `pages.inbounds.opDelete` |
| Menu | عملیات | `pages.inbounds.operate` |
| Traffic Reset | بازنشانی ترافیک | `pages.inbounds.periodicTrafficResetTitle` |
| Reset All Inbounds Traffic | ریست ترافیک کل ورودی‌ها | `pages.inbounds.resetAllTraffic` |
| Are you sure you want to reset the traffic of all inbounds? | آیا مطمئن به ریست ترافیک تمام ورودی‌ها هستید؟ | `pages.inbounds.resetAllTrafficContent` |
| Reset All Inbounds Traffic | ریست ترافیک کل ورودی‌ها | `pages.inbounds.resetAllTrafficTitle` |
| Reset Traffic | ریست ترافیک | `pages.inbounds.resetTraffic` |
| Are you sure you want to reset traffic? | آیا مطمئن به ریست ترافیک هستید؟ | `pages.inbounds.resetTrafficContent` |
| inbound(s) selected | ورودی انتخاب‌شده | `pages.inbounds.selectedInbounds` |
| This protocol needs the VPN backend to be set up first. Open Core Settings and run Initialize Setup, then create the inbound again. | ابتدا از تنظیمات هسته‌ها، راه‌اندازی اولیه را اجرا و سپس ورودی را ایجاد کنید. | `pages.inbounds.toasts.setupRequired` |
| This protocol's core is not installed on this server, either never set up or uninstalled since. Open Core Settings and install it, then create the inbound again. An existing inbound of this protocol can still be turned off or deleted. | هسته این پروتکل روی سرور نصب نشده یا حذف شده است. ابتدا آن را در تنظیمات هسته‌ها نصب کنید. ورودی موجود همچنان قابل غیرفعال‌کردن یا حذف است. | `pages.inbounds.toasts.setupRequiredForProtocol` |
| Open Core Settings | بازکردن تنظیمات هسته‌ها | `pages.inbounds.toasts.setupRequiredOk` |
| VPN backend not set up | سرویس‌های VPN راه‌اندازی نشده‌اند | `pages.inbounds.toasts.setupRequiredTitle` |
| Total Sent/Received | دریافت/ارسال کل | `pages.inbounds.totalDownUp` |
| Total Usage | ‌‌‌مصرف کل | `pages.inbounds.totalUsage` |
| Traffic | ترافیک | `pages.inbounds.traffic` |
| GRE is IP protocol 47 and has no ports | GRE پروتکل IP 47 است و هیچ پورتی ندارد | `pages.interface.greIsIPProtocol47AndHasNo` |
| Old inbound modify UI | فرم قدیمی ویرایش اینباند | `pages.interface.oldInboundModifyUI` |
| OpenVPN client config (.ovpn) | کانفیگ کلاینت OpenVPN (.ovpn) | `pages.interface.openvpnClientConfigOvpn` |
| Use the legacy inbound add/edit dialog for all administrators. Changing this preference reloads the page. | استفاده از فرم قدیمی افزودن/ویرایش اینباند برای همهٔ مدیران. تغییر این تنظیم صفحه را دوباره بارگذاری می‌کند. | `pages.interface.servesTheAddAndEditInboundDialogAs` |
| Invalid port (must be 1-65535) | پورت نامعتبر (باید 1-65535 باشد) | `pages.interfaceExtra.invalidPortMustBe165535` |
| Invalid TCP port (must be 1-65535) | پورت TCP نامعتبر (باید 1-65535 باشد) | `pages.interfaceExtra.invalidTCPPortMustBe165535` |
| Invalid UDP port (must be 1-65535) | پورت UDP نامعتبر (باید 1-65535 باشد) | `pages.interfaceExtra.invalidUDPPortMustBe165535` |
| OpenVPN certificate is required — generate a certificate before saving | پیش از ذخیره، گواهی OpenVPN را ایجاد کنید. | `pages.interfaceExtra.openvpnCertificateIsRequiredGenerateACertificateBefore` |
| OpenVPN requires at least one of TCP/UDP enabled | حداقل یکی از TCP یا UDP را برای OpenVPN فعال کنید. | `pages.interfaceExtra.openvpnRequiresAtLeastOneOfTCPUDP` |
| Available | در دسترس | `pages.resellers.available` |
| Unlimited | نامحدود | `pages.resellers.unlimited` |
| Expired | منقضی شده | `pages.settings.ssl.expired` |
| Subscription | سابسکریپشن | `pages.settings.subSettings` |
| Down | پایین | `pages.xray.rules.down` |
| First | اولین | `pages.xray.rules.first` |
| Up | بالا | `pages.xray.rules.up` |
| QR Code | QRکد | `qrCode` |
| Remained | باقی‌مانده | `remained` |
| Reset | ریست | `reset` |
| Search | جستجو | `search` |
| Don't show this again | دیگر نمایش داده نشود | `secAlertDismiss` |
| This connection is not secure. Please avoid entering sensitive information until TLS is activated for data protection. | این‌اتصال‌امن نیست. لطفا‌ تازمانی‌که تی‌ال‌اس برای محافظت از‌ داده‌ها فعال نشده‌است، از وارد کردن اطلاعات حساس خودداری کنید | `secAlertSsl` |
| Security Alert | هشدار‌امنیتی | `secAlertTitle` |
| Update | به‌روزرسانی | `update` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `dbInbound.enable`
- `enableFilter`
- `filterBy`
- `isRefreshEnabled`
- `refreshInterval`
- `searchKey`

</details>

<a id="template-77"></a>
## index.html

[Source template](../web/html/index.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| All | همه | `all` |
| Cancel | انصراف | `cancel` |
| Clients | کاربران | `clients` |
| Close | بستن | `close` |
| Confirm | تایید | `confirm` |
| Disabled | غیرفعال | `disabled` |
| Edit | ویرایش | `edit` |
| Loading... | ...در حال بارگذاری | `loading` |
| Overview | نمای کلی | `menu.dashboard` |
| Manage | مدیریت | `menu.link` |
| Online | آنلاین | `online` |
| Check all | انتخاب همه | `pages.core.checkAll` |
| Cores | هسته‌ها | `pages.core.cores` |
| Error | خطا | `pages.core.stateError` |
| Idle (no inbounds) | آماده؛ بدون ورودی | `pages.core.stateIdle` |
| Not installed | نصب‌نشده | `pages.core.stateNotInstalled` |
| Running | در حال اجرا | `pages.core.stateRunning` |
| Stopped | متوقف | `pages.core.stateStopped` |
| Uncheck all | لغو انتخاب همه | `pages.core.uncheckAll` |
| Info | اطلاعات | `pages.inbounds.info` |
| Total Users | کل کاربران | `pages.inbounds.totalUsers` |
| Backup | پشتیبان‌گیری | `pages.index.backup` |
| Date | تاریخ | `pages.index.backupNameDate` |
| Choose the parts of the backup filename. The preview shows the final name. | بخش‌های نام فایل بکاپ را انتخاب کنید. نام نهایی در پیش‌نمایش نمایش داده می‌شود. | `pages.index.backupNameDesc` |
| Domain | دامنه | `pages.index.backupNameDomain` |
| Panel name | نام پنل | `pages.index.backupNamePanel` |
| File name | نام فایل | `pages.index.backupNamePreview` |
| Time | زمان | `pages.index.backupNameTime` |
| Backup File Name | نام فایل پشتیبان | `pages.index.backupNameTitle` |
| Database Backup & Restore | پشتیبان‌گیری دیتابیس | `pages.index.backupTitle` |
| Check for Update | بررسی به‌روزرسانی | `pages.index.checkUpdate` |
| Config | پیکربندی | `pages.index.config` |
| Connection Stats | تعداد کانکشن ها | `pages.index.connectionCount` |
| CPU | پردازنده | `pages.index.cpu` |
| Actions | اقدامات | `pages.index.customGeoActions` |
| Add | افزودن | `pages.index.customGeoAdd` |
| Alias | نام مستعار | `pages.index.customGeoAlias` |
| a-z 0-9 _ - | a-z 0-9 _ - | `pages.index.customGeoAliasPlaceholder` |
| Delete | حذف | `pages.index.customGeoDelete` |
| Delete this custom geo source? | این منبع geo سفارشی حذف شود؟ | `pages.index.customGeoDeleteConfirm` |
| Update now | به‌روزرسانی اکنون | `pages.index.customGeoDownload` |
| Edit | ویرایش | `pages.index.customGeoEdit` |
| Routing (ext:…) | مسیریابی (ext:…) | `pages.index.customGeoExtColumn` |
| Last updated | آخرین به‌روزرسانی | `pages.index.customGeoLastUpdated` |
| Add custom geo | افزودن geo سفارشی | `pages.index.customGeoModalAdd` |
| Edit custom geo | ویرایش geo سفارشی | `pages.index.customGeoModalEdit` |
| Save | ذخیره | `pages.index.customGeoModalSave` |
| In routing rules use the value column as ext:file.dat:tag (replace tag). | در قوانین مسیریابی مقدار را به صورت ext:file.dat:tag استفاده کنید (tag را جایگزین کنید). | `pages.index.customGeoRoutingHint` |
| Custom GeoSite / GeoIP | GeoSite / GeoIP سفارشی | `pages.index.customGeoTitle` |
| Type | نوع | `pages.index.customGeoType` |
| URL | URL | `pages.index.customGeoUrl` |
| Alias may only contain lowercase letters, digits, - and _ | نام مستعار فقط حروف کوچک، اعداد، - و _ | `pages.index.customGeoValidationAlias` |
| URL must start with http:// or https:// | URL باید با http:// یا https:// شروع شود | `pages.index.customGeoValidationUrl` |
| Installation is in progress, please do not refresh this page | در حال نصب، لطفا صفحه را رفرش نکنید | `pages.index.dontRefresh` |
| Download | دانلود | `pages.index.download` |
| Established TCP | TCP برقرار | `pages.index.establishedTcp` |
| Back Up | پشتیبان‌گیری | `pages.index.exportDatabase` |
| Download the panel backup as a .zip file. | بکاپ پنل را با پسوند .zip دانلود کنید. | `pages.index.exportDatabaseDesc` |
| Update automatically | به‌روزرسانی خودکار | `pages.index.geofileAutoUpdate` |
| Refresh these files once a day. Left off they keep working, but the categories your routing rules name slowly stop matching what you expect. | این فایل‌ها هر روز به‌روز می‌شوند. در صورت غیرفعال‌کردن، سرویس ادامه دارد، اما دسته‌بندی قوانین مسیریابی ممکن است به‌مرور قدیمی شود. | `pages.index.geofileAutoUpdateDesc` |
| These databases back the routing rules. Refresh them here for the latest data. Anything not installed is downloaded automatically the first time a rule needs it. | قوانین مسیریابی بر پایه این پایگاه‌های داده کار می‌کنند. برای داشتن تازه‌ترین داده‌ها، آن‌ها را از همین‌جا به‌روزرسانی کنید. هر موردی که نصب نشده باشد، نخستین باری که یک قانون به آن نیاز پیدا کند، به‌طور خودکار دانلود می‌شود. | `pages.index.geofileBundledHint` |
| Installed | نصب‌شده | `pages.index.geofileInstalled` |
| Not installed | نصب‌نشده | `pages.index.geofileNotInstalled` |
| Restarting Xray | در حال راه‌اندازی مجدد Xray | `pages.index.geofileRestarting` |
| Up to date | به‌روز شد | `pages.index.geofileRunDone` |
| The update did not finish | به‌روزرسانی کامل نشد | `pages.index.geofileRunFailed` |
| Starting | در حال شروع | `pages.index.geofileRunStarting` |
| Do you really want to update the geofile? | آیا واقعاً می‌خواهید فایل جغرافیایی را به‌روز کنید؟ | `pages.index.geofileUpdateDialog` |
| This will update the #filename# file. | این عمل فایل #filename# را به‌روز می‌کند. | `pages.index.geofileUpdateDialogDesc` |
| Geofiles | فایل‌های جغرافیایی | `pages.index.geofiles` |
| Update all | همه را به‌روزرسانی کنید | `pages.index.geofilesUpdateAll` |
| This will update all geofiles. | با این کار همه فایل‌ها به‌روزرسانی می‌شوند. | `pages.index.geofilesUpdateDialogDesc` |
| Restore | بازیابی | `pages.index.importDatabase` |
| Select a .zip panel backup to restore. | برای بازیابی، فایل بکاپ .zip پنل را بارگذاری کنید. | `pages.index.importDatabaseDesc` |
| The database has been successfully imported. | پایگاه داده با موفقیت وارد شد | `pages.index.importDatabaseSuccess` |
| This replaces the current data with the uploaded 3x-ui backup. This panel's address and certificate stay the same, but its accounts and inbounds are replaced, and you will sign in with the imported panel's username and password. Continue? | اطلاعات فعلی با بکاپ 3x-ui جایگزین شود؟ آدرس و گواهی فعلی حفظ می‌شوند، اما کاربران و ورودی‌ها جایگزین و ورود با نام کاربری و رمز پنل واردشده انجام می‌شود. | `pages.index.importForeignConfirm` |
| Bring inbounds, clients and traffic from a 3x-ui backup database. This panel's port, path and certificate are kept; you sign in with the imported panel's login. | ورودی‌ها، کاربران و مصرف را از بکاپ 3x-ui وارد کنید. پورت، مسیر و گواهی پنل فعلی حفظ می‌شوند؛ ورود با مشخصات پنل واردشده است. | `pages.index.importForeignDesc` |
| Import from 3x-ui | واردکردن از 3x-ui | `pages.index.importForeignTitle` |
| IP Addresses | آدرس‌های IP | `pages.index.ipAddresses` |
| Live Log | لاگ زنده | `pages.index.liveLog` |
| Cores | هسته‌ها | `pages.index.logCores` |
| Logs | گزارش‌ها | `pages.index.logs` |
| Manual Update | به‌روزرسانی دستی | `pages.index.manualUpdate` |
| Install a build you supply yourself instead of the one the panel found. Either way you see both versions and confirm before anything is replaced. | نسخه دلخواه خود را نصب کنید. قبل از جایگزینی، نسخه فعلی و جدید نمایش داده می‌شود و تأیید شما لازم است. | `pages.index.manualUpdateIntro` |
| RAM | حافظه رم | `pages.index.memory` |
| Uptime | مدت‌کارکرد | `pages.index.operationHours` |
| Overall Speed | سرعت کلی | `pages.index.overallSpeed` |
| Panel Location | موقعیت پنل | `pages.index.panelLocation` |
| Error getting location info | دریافت موقعیت ناموفق بود | `pages.index.panelLocationError` |
| Panel Uptime | مدت‌کارکرد پنل | `pages.index.panelUptime` |
| Received | دریافت شده | `pages.index.received` |
| Restart | شروع‌مجدد | `pages.index.restartXray` |
| Restore | بازیابی | `pages.index.restore` |
| Sent | ارسال شده | `pages.index.sent` |
| Server Uptime | مدت‌کارکرد سرور | `pages.index.serverUptime` |
| Stop | توقف | `pages.index.stopXray` |
| Storage | ذخیره‌سازی | `pages.index.storage` |
| Swap | سواپ | `pages.index.swap` |
| System Status | وضعیت سیستم | `pages.index.systemStatus` |
| Toggle visibility of the IP | تغییر وضعیت نمایش IP | `pages.index.toggleIpVisibility` |
| UDP sockets | سوکت‌های UDP | `pages.index.udpSockets` |
| Up to date | به‌روز است | `pages.index.upToDate` |
| New version available: | نسخه جدید موجود است: | `pages.index.updateAvailable` |
| Cancel Update | لغو به‌روزرسانی | `pages.index.updateCancel` |
| Cancelling... | در حال لغو… | `pages.index.updateCancelling` |
| Checking the binary | در حال بررسی فایل اجرایی | `pages.index.updateChecking` |
| A copy of the database from | یک نسخه از دیتابیس نسخهٔ | `pages.index.updateDoneBackup` |
| The panel restarted and is now running | پنل دوباره راه‌اندازی شد و اکنون این نسخه را اجرا می‌کند | `pages.index.updateDoneBody` |
| Updated from | به‌روزرسانی از | `pages.index.updateDoneFrom` |
| Update complete | به‌روزرسانی کامل شد | `pages.index.updateDoneTitle` |
| Going back to an older build can cause problems: settings and the database may already have been migrated by the newer one, and an older panel does not know how to read them. A backup of the database is taken before the swap. | نسخه قدیمی ممکن است نتواند تنظیمات و دیتابیس تغییرکرده توسط نسخه جدید را بخواند. پیش از جایگزینی، از دیتابیس بکاپ گرفته می‌شود. | `pages.index.updateDowngradeBody` |
| To continue, type the version you are installing: | برای ادامه، نسخه موردنظر برای نصب را وارد کنید: | `pages.index.updateDowngradeConfirmLabel` |
| Replace %FROM% with the older %TO%? | نسخه %FROM% با نسخه قدیمی %TO% جایگزین شود؟ | `pages.index.updateDowngradeFinal` |
| Downgrade anyway | بازگشت به نسخه قدیمی | `pages.index.updateDowngradeNow` |
| This is a downgrade | بازگشت به نسخه قدیمی | `pages.index.updateDowngradeTitle` |
| Downloading | در حال دانلود | `pages.index.updateDownloading` |
| The update did not finish | به‌روزرسانی کامل نشد | `pages.index.updateFailed` |
| Download | دانلود | `pages.index.updateFetch` |
| Update from file | به‌روزرسانی از فایل | `pages.index.updateFromFile` |
| Pick a binary on this computer. Your browser uploads it to the panel. | فایل اجرایی روی دستگاه خود را انتخاب کنید تا مرورگر آن را به پنل بفرستد. | `pages.index.updateFromFileDesc` |
| Update from URL | به‌روزرسانی از آدرس | `pages.index.updateFromUrl` |
| Give an address and the panel downloads it itself, from the server. Use this when the server can reach the file but you cannot upload it. | آدرس مستقیم فایل را بدهید تا سرور آن را دانلود کند. این روش زمانی مناسب است که سرور به فایل دسترسی دارد اما آپلود ممکن نیست. | `pages.index.updateFromUrlDesc` |
| The panel downloads this itself, so the address has to be reachable from the server. Give the direct link to the vpn-ui binary, not to a page about it. | آدرس باید از سرور قابل دسترسی و لینک مستقیم فایل اجرایی vpn-ui باشد. | `pages.index.updateFromUrlIntro` |
| Installing | در حال نصب | `pages.index.updateInstalling` |
| Replaces the running binary and restarts the panel. | فایل اجرایی جایگزین و پنل دوباره راه‌اندازی می‌شود. | `pages.index.updateModalIntro` |
| Update available | به‌روزرسانی موجود است | `pages.index.updateModalTitle` |
| This release ships no notes. | این نسخه توضیحات انتشار ندارد. | `pages.index.updateNoNotes` |
| Update Now | به‌روزرسانی اکنون | `pages.index.updateNow` |
| Release notes | توضیحات انتشار | `pages.index.updateReleaseNotes` |
| Restarting | در حال راه‌اندازی مجدد | `pages.index.updateRestarting` |
| This binary is the same version the panel is already running. | این فایل همان نسخه فعلی پنل است. | `pages.index.updateSameVersion` |
| Uploaded, waiting for confirmation | آپلود شد؛ منتظر تأیید | `pages.index.updateStaged` |
| Updating. The panel is restarting, so reload this page in a moment. | در حال به‌روزرسانی و راه‌اندازی مجدد پنل. کمی بعد صفحه را تازه کنید. | `pages.index.updateStarted` |
| This binary's version could not be compared with the running one. | نسخه این فایل با نسخه فعلی قابل مقایسه نیست. | `pages.index.updateUnknownVersion` |
| Uploading | در حال آپلود | `pages.index.updateUploading` |
| Upload | آپلود | `pages.index.upload` |
| container | کانتینر | `pages.index.virtContainer` |
| No | خیر | `pages.index.virtNo` |
| Yes | بله | `pages.index.virtYes` |
| Virtualized | مجازی‌سازی | `pages.index.virtualized` |
| VPN Services | سرویس‌های VPN | `pages.index.vpnServices` |
| This panel ships a pinned, patched Xray core bundled into the binary. Changing or updating the core version is not allowed. | هسته Xray اصلاح‌شده با نسخه ثابت همراه این پنل است. تغییر یا به‌روزرسانی مستقل نسخه هسته مجاز نیست. | `pages.index.xrayCoreLocked` |
| Xray Core Locked | هسته Xray ثابت است | `pages.index.xrayCoreLockedTitle` |
| An error occurred while running Xray | خطا در هنگام اجرای Xray رخ داد | `pages.index.xrayErrorPopoverTitle` |
| Xray | ایکس‌ری | `pages.index.xrayStatus` |
| Error | خطا | `pages.index.xrayStatusError` |
| Running | در حال اجرا | `pages.index.xrayStatusRunning` |
| Stop | متوقف | `pages.index.xrayStatusStop` |
| Unknown | ناشناخته | `pages.index.xrayStatusUnknown` |
| Version | ‌نسخه | `pages.index.xraySwitch` |
| Choose carefully, as older versions may not be compatible with current configurations. | لطفا بادقت انتخاب کنید. درصورت انتخاب نسخه قدیمی‌تر، امکان ناهماهنگی با پیکربندی فعلی وجود دارد | `pages.index.xraySwitchClickDesk` |
| Do you really want to change the Xray version? | آیا واقعاً می‌خواهید نسخه Xray را تغییر دهید؟ | `pages.index.xraySwitchVersionDialog` |
| This will change the Xray version to #version#. | این کار نسخه Xray را به #version# تغییر می‌دهد. | `pages.index.xraySwitchVersionDialogDesc` |
| Blocked | مسدود شده است | `pages.interface.blocked` |
| Close and don't show again | ببندید و دیگر نشان ندهید | `pages.interface.closeAndDonTShowAgain` |
| CPU History | تاریخچه CPU | `pages.interface.cpuHistory` |
| Sampling interval: {{ .Seconds }} seconds; {{ .Points }} data points. | فاصله نمونه برداری: {{ .Seconds }} ثانیه؛ {{ .Points }} نقاط داده. | `pages.interface.cpuSampling` |
| Debug | اشکال زدایی | `pages.interface.debug` |
| Direct | مستقیم | `pages.interface.direct` |
| This distribution is outside the recommended deployment targets. Host packages or kernel modules required by some protocols may be unavailable. | این توزیع خارج از اهداف استقرار توصیه شده است. بسته‌های میزبان یا ماژول‌های هسته مورد نیاز برخی از پروتکل‌ها ممکن است در دسترس نباشند. | `pages.interface.distributionTargetHint` |
| Filter: | فیلتر: | `pages.interface.filter` |
| Kernel | هسته | `pages.interface.kernel` |
| Notice | توجه کنید | `pages.interface.notice` |
| Proxy | پروکسی | `pages.interface.proxy` |
| Target distributions | توزیع های هدف | `pages.interface.targetDistributions` |
| Unsupported distribution | توزیع پشتیبانی نشده | `pages.interface.unsupportedDistribution` |
| Warning | هشدار | `pages.interface.warning` |
| Available | در دسترس | `pages.resellers.available` |
| Traffic Balance | موجودی ترافیک | `pages.resellers.totalTraffic` |
| Unlimited | نامحدود | `pages.resellers.unlimited` |
| Used | مصرف‌شده | `pages.resellers.used` |
| Access Log | مسیر گزارش | `pages.xray.accessLog` |
| Don't show this again | دیگر نمایش داده نشود | `secAlertDismiss` |
| This connection is not secure. Please avoid entering sensitive information until TLS is activated for data protection. | این‌اتصال‌امن نیست. لطفا‌ تازمانی‌که تی‌ال‌اس برای محافظت از‌ داده‌ها فعال نشده‌است، از وارد کردن اطلاعات حساس خودداری کنید | `secAlertSsl` |
| Security Alert | هشدار‌امنیتی | `secAlertTitle` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `backupModal.visible`
- `backupNameModal.parts`
- `backupNameModal.visible`
- `cpuHistoryModal.bucket`
- `cpuHistoryModal.visible`
- `customGeoModal.form.alias`
- `customGeoModal.form.type`
- `customGeoModal.form.url`
- `customGeoModal.visible`
- `distroModal.visible`
- `geofilesModal.visible`
- `ifaceFilter`
- `logModal.level`
- `logModal.rows`
- `logModal.syslog`
- `logModal.visible`
- `manualModal.visible`
- `updateModal.visible`
- `updatedModal.visible`
- `uploadModal.typed`
- `uploadModal.visible`
- `urlModal.url`
- `urlModal.visible`
- `versionModal.visible`
- `xraylogModal.filter`
- `xraylogModal.rows`
- `xraylogModal.showBlocked`
- `xraylogModal.showDirect`
- `xraylogModal.showProxy`
- `xraylogModal.visible`

</details>

<a id="template-78"></a>
## login.html

[Source template](../web/html/login.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Log In | ورود | `login` |
| Panel Settings | تنظیمات پنل | `menu.settings` |
| Hello | سلام | `pages.login.hello` |
| Hide password | پنهان کردن رمزعبور | `pages.login.hidePassword` |
| Show password | نمایش رمزعبور | `pages.login.showPassword` |
| Welcome | خوش‌آمدید | `pages.login.title` |
| Enter the code from your authenticator app to finish signing in. | برای تکمیل ورود، کد را از برنامه احرازهویت خود وارد کنید. | `pages.login.toasts.twoFactorRequired` |
| Language | زبان | `pages.settings.language` |
| Password | رمزعبور | `password` |
| Code | کد | `twoFactorCode` |
| Username | نام‌کاربری | `username` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `lang`
- `user.password`
- `user.twoFactorCode`
- `user.username`

</details>

<a id="template-79"></a>
## modals/account_info_modal.html

[Source template](../web/html/modals/account_info_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Copy | کپی | `copy` |
| Disabled | غیرفعال | `disabled` |
| Download | دانلود | `download` |
| Enabled | فعال | `enable` |
| More Information | اطلاعات بیشتر | `info` |
| Inbounds | ورودی‌ها | `menu.inbounds` |
| Online | آنلاین | `online` |
| Changed by | انجام‌دهندهٔ تغییر | `pages.activity.changedBy` |
| Frozen | مسدود | `pages.client.frozen` |
| Account Info | اطلاعات حساب | `pages.clients.accountInfo` |
| Attributed inbound usage | مصرف تفکیک‌شدهٔ ورودی | `pages.clients.attributedUsage` |
| Automatic renewal | تمدید خودکار | `pages.clients.autoRenew` |
| Older events | رویدادهای قدیمی‌تر | `pages.clients.historyMore` |
| No recorded events. Changes before tracking began are unavailable. | رویدادی ثبت نشده است. تغییرات قبل از شروع ثبت در دسترس نیستند. | `pages.clients.historyUnavailable` |
| Account updated | حساب ویرایش شد | `pages.clients.historyUpdated` |
| IP Limit | محدودیت آی‌پی | `pages.clients.ipLimit` |
| Last renewal | آخرین تمدید | `pages.clients.lastRenewal` |
| Download / upload rate (~10 seconds) | نرخ دانلود و آپلود (حدود ۱۰ ثانیه) | `pages.clients.liveRate` |
| No inbounds | بدون ورودی | `pages.clients.noInbounds` |
| Nothing to hand over for this protocol. | برای این پروتکل چیزی برای تحویل وجود ندارد. | `pages.clients.nothingToHandOver` |
| Quota | حجم کل | `pages.clients.quota` |
| Client renewed. | کلاینت تمدید شد. | `pages.clients.renewSuccess` |
| GRE is not covered by the subscription. | GRE توسط اشتراک پوشش داده نمی‌شود. | `pages.clients.subGap` |
| days | روز | `pages.clients.summaryDays` |
| Expires | انقضا | `pages.clients.summaryExpires` |
| inbounds | ورودی‌ها | `pages.clients.summaryInbounds` |
| Never | هرگز | `pages.clients.summaryNever` |
| Unlimited | نامحدود | `pages.clients.summaryUnlimited` |
| Telegram chat ID | شناسه گفت‌وگوی تلگرام | `pages.clients.telegramId` |
| Usage with unknown inbound | مصرف با ورودی نامشخص | `pages.clients.unattributedUsage` |
| This usage is already included in the account total. Its inbound is unknown; add it only once to the attributed inbound usage. | این مصرف در مجموع حساب لحاظ شده است. ورودی دقیق آن مشخص نیست؛ فقط یک‌بار به مصرف‌های تفکیک‌شده اضافه می‌شود. | `pages.clients.unattributedUsageHint` |
| Created | ایجاد | `pages.inbounds.createdAt` |
| Export PDF | خروجی PDF | `pages.inbounds.exportPdf` |
| Export TXT | خروجی TXT | `pages.inbounds.exportTxt` |
| Protocol | پروتکل | `pages.inbounds.protocol` |
| Logs | گزارش‌ها | `pages.index.logs` |
| Remote ID | شناسهٔ سمت مقابل | `pages.interface.remoteID` |
| More Information | اطلاعات بیشتر | `pages.interfaceExtra.moreInformation` |
| Expired | منقضی شده | `pages.settings.ssl.expired` |
| Subscription | سابسکریپشن | `pages.settings.subSettings` |
| Address | آدرس | `pages.xray.outbound.address` |
| Password | رمزعبور | `password` |
| Transmission | راه‌اتصال | `transmission` |
| Username | نام‌کاربری | `username` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `accountInfoModal.history.visible`
- `accountInfoModal.visible`
- `accountInfoModal.zoom.visible`

</details>

<a id="template-80"></a>
## modals/admin_modal.html

[Source template](../web/html/modals/admin_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Close | بستن | `close` |
| Disabled | غیرفعال | `disabled` |
| Enabled | فعال | `enable` |
| Client activity | فعالیت کاربران | `pages.activity.clientConnections` |
| Access Core Settings | دسترسی به تنظیمات هسته | `pages.admins.accessCoreSettings` |
| Access Inbounds | دسترسی به ورودی‌ها | `pages.admins.accessInbounds` |
| Access Overview | دسترسی به نمای کلی | `pages.admins.accessOverview` |
| Access Panel Settings | دسترسی به تنظیمات پنل | `pages.admins.accessPanelSettings` |
| Access Xray Settings | دسترسی به پیکربندی ایکس‌ری | `pages.admins.accessXraySettings` |
| Bulk Operation | عملیات گروهی | `pages.admins.bulkOperation` |
| Create Client | ساخت کاربر | `pages.admins.createClient` |
| Create Inbound | ساخت ورودی | `pages.admins.createInbound` |
| Custom permissions | مجوزهای اختصاصی | `pages.admins.customPermissions` |
| Delete Client | حذف کاربر | `pages.admins.deleteClient` |
| Delete Inbound | حذف ورودی | `pages.admins.deleteInbound` |
| Edit Client | ویرایش کاربر | `pages.admins.editClient` |
| Edit Inbound | ویرایش ورودی | `pages.admins.editInbound` |
| Allow freezing client accounts | اجازهٔ توقف موقت حساب کلاینت‌ها | `pages.admins.freezeClient` |
| Keep an active panel owner or promote another super administrator first. | ابتدا یک مالک اصلی فعال نگه دارید یا سوپرادمین دیگری تعیین کنید. | `pages.admins.lastSuperHint` |
| Manage nodes and locations | مدیریت نودها و لوکیشن‌ها | `pages.admins.manageNodes` |
| Manage Overview | مدیریت نمای کلی | `pages.admins.manageOverview` |
| Manage Resellers | مدیریت نماینده‌ها | `pages.admins.manageResellers` |
| Nickname | نام مستعار | `pages.admins.nickname` |
| The panel owner retains administrator and role management without super-admin permissions. | مالک اصلی، حتی بدون سوپرادمین بودن، مدیریت ادمین‌ها و نقش‌ها را حفظ می‌کند. | `pages.admins.ownerDesc` |
| Password | رمزعبور | `pages.admins.password` |
| Leave blank to keep the current password | برای حفظ رمزعبور فعلی، خالی بگذارید | `pages.admins.passwordUnchangedHint` |
| Permissions | دسترسی‌ها | `pages.admins.permissions` |
| Permissions are inherited from this role and update when the role changes. | مجوزها از این نقش گرفته می‌شوند و با تغییر نقش به‌روز می‌شوند. | `pages.admins.roleInherited` |
| Role name | نام نقش | `pages.admins.roleName` |
| Select all | انتخاب همه | `pages.admins.selectAllInbounds` |
| Super Admin | سوپر ادمین | `pages.admins.superAdmin` |
| All permission boxes are active. Ownership-protected operations remain owner-only. | همهٔ مجوزها فعال‌اند. عملیات محافظت‌شدهٔ مالکیت فقط برای مالک اصلی مجاز است. | `pages.admins.superAdminDesc` |
| Username | نام‌کاربری | `pages.admins.username` |
| View groups | مشاهدهٔ گروه‌ها | `pages.groups.access` |
| Select the groups this administrator can access. Inbound access follows these groups automatically. Permissions separately control which operations are allowed. | گروه‌های قابل دسترسی ادمین را انتخاب کنید. دسترسی اینباندها خودکار از این گروه‌ها محاسبه می‌شود؛ مجوزها تعیین می‌کنند ادمین چه عملیاتی انجام دهد. | `pages.groups.adminHint` |
| Create groups | ساخت گروه | `pages.groups.create` |
| Delete groups | حذف گروه | `pages.groups.delete` |
| Edit groups | ویرایش گروه | `pages.groups.edit` |
| No groups available. Add inbounds to a group first. | گروهی در دسترس نیست؛ ابتدا اینباندها را به گروه اضافه کنید. | `pages.groups.noGroups` |
| Groups | گروه‌ها | `pages.groups.title` |
| Sure | مطمئن | `sure` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `adminModal.admin.adminRoleId`
- `adminModal.admin.allowClientActivity`
- `adminModal.admin.allowFreezeClient`
- `adminModal.admin.enable`
- `adminModal.admin.groupIds`
- `adminModal.admin.isSuperAdmin`
- `adminModal.admin.nickname`
- `adminModal.admin.password`
- `adminModal.admin.permissions`
- `adminModal.admin.username`
- `adminModal.visible`

</details>

<a id="template-81"></a>
## modals/awg_config_modal.html

[Source template](../web/html/modals/awg_config_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Copied | کپی شد | `copied` |
| Copy | کپی | `copy` |
| Download | دانلود | `download` |
| AmneziaWG Config | پیکربندی AmneziaWG | `pages.interface.amneziawgConfig` |
| No AmneziaWG configuration is available for this account yet. | هنوز هیچ پیکربندی AmneziaWG برای این حساب موجود نیست. | `pages.interface.noAmneziaWGConfigurationIsAvailableForThisAccount` |
| AmneziaWG Config | پیکربندی AmneziaWG | `pages.interfaceExtra.amneziawgConfig` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `awgConfigModal.visible`

</details>

<a id="template-82"></a>
## modals/client_bulk_modal.html

[Source template](../web/html/modals/client_bulk_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Clients | کاربران | `clients` |
| Close | بستن | `close` |
| Comment | توضیحات | `comment` |
| Number of Clients | تعداد کاربران | `pages.client.clientCount` |
| Start After First Use | شروع‌پس‌از‌اولین‌استفاده | `pages.client.delayedStart` |
| Duration | مدت زمان | `pages.client.expireDays` |
| First | از | `pages.client.first` |
| Last | تا | `pages.client.last` |
| Method | روش | `pages.client.method` |
| Postfix | پسوند | `pages.client.postfix` |
| Prefix | پیشوند | `pages.client.prefix` |
| Added to every account in the batch. | به تمام حساب‌های گروه افزوده می‌شود. | `pages.clients.bulkCommentHint` |
| The server mints each account its own credentials. Change them one at a time from the client list. | سرور برای هر حساب مشخصات اتصال اختصاصی می‌سازد. می‌توانید آن‌ها را جداگانه در فهرست کاربران تغییر دهید. | `pages.clients.bulkCredentialsHint` |
| Pick at least one inbound on the Inbounds tab. | در تب ورودی‌ها دست‌کم یک ورودی انتخاب کنید. | `pages.clients.bulkNoInbound` |
| The clock begins when they first connect, not when you save. | زمان از اولین اتصال آغاز می‌شود، نه از زمان ذخیره. | `pages.clients.delayedStartDesc` |
| Inbounds | ورودی‌ها | `pages.clients.inbounds` |
| taken | گرفته شده است | `pages.clients.nameTaken` |
| of these names already belong to an account. An email has to be unique across every inbound, so the server would refuse the whole batch. | مورد از این نام‌ها قبلاً استفاده شده‌اند. ایمیل باید میان تمام ورودی‌ها یکتا باشد؛ در غیر این صورت سرور کل گروه را رد می‌کند. | `pages.clients.nameTakenAlert` |
| This batch would create nothing. Check the count, or the first and last numbers. | این گروه حسابی ایجاد نمی‌کند. تعداد یا اولین و آخرین شماره را بررسی کنید. | `pages.clients.previewEmpty` |
| more | بیشتر | `pages.clients.previewMore` |
| Quota | حجم کل | `pages.clients.quota` |
| The eight x characters stand for the random name each account is given when it is created. | هشت حرف x نماینده نام تصادفی هر حساب هنگام ایجاد است. | `pages.clients.randomStemHint` |
| Traffic resets on this cycle. 0 turns it off. | مصرف در این دوره بازنشانی می‌شود. صفر یعنی غیرفعال. | `pages.clients.renewDesc` |
| Renew every | تمدید هر | `pages.clients.renewEvery` |
| A client cannot be on two l2tp, pptp or ikev2 inbounds at once. Those protocols share one daemon that does not report which inbound a login belongs to, so the client would always be served by the one with the lower id. | یک کاربر نمی‌تواند هم‌زمان روی دو ورودی l2tp، pptp یا ikev2 باشد. این پروتکل‌ها از یک سرویس مشترک استفاده می‌کنند که مشخص نمی‌کند هر ورود به کدام ورودی تعلق دارد، بنابراین کاربر همیشه توسط ورودی با شناسه کوچک‌تر سرویس داده می‌شود. | `pages.clients.sameProtocolRefused` |
| Select all | انتخاب همه | `pages.clients.selectAll` |
| days | روز | `pages.clients.summaryDays` |
| Expires | انقضا | `pages.clients.summaryExpires` |
| Never | هرگز | `pages.clients.summaryNever` |
| Unlimited | نامحدود | `pages.clients.summaryUnlimited` |
| Identity | مشخصات | `pages.clients.tabIdentity` |
| Preview | پیش‌نمایش | `pages.clients.tabPreview` |
| Telegram chat ID | شناسه گفت‌وگوی تلگرام | `pages.clients.telegramId` |
| Not linked | متصل نشده | `pages.clients.telegramNotLinked` |
| Use a duration | استفاده از مدت | `pages.clients.useDuration` |
| Pick a date | انتخاب تاریخ | `pages.clients.usePickDate` |
| 0 = never expires | 0 = بدون انقضا | `pages.clients.zeroNoExpiry` |
| 0 = unlimited (unit: GB) | 0 = نامحدود (واحد: گیگابایت) | `pages.clients.zeroUnlimited` |
| Changes to a group apply to all its users. New inbounds must be added to a group before use. | تغییر اینباندهای گروه برای همهٔ کاربران آن اعمال می‌شود. اینباند جدید را پیش از استفاده به یک گروه اضافه کنید. | `pages.groups.hint` |
| No groups available. Add inbounds to a group first. | گروهی در دسترس نیست؛ ابتدا اینباندها را به گروه اضافه کنید. | `pages.groups.noGroups` |
| Groups | گروه‌ها | `pages.groups.title` |
| Total Flow | ترافیک کل | `pages.inbounds.totalFlow` |
| Prefix+Num+Postfix | پیشوند + شماره + پسوند | `pages.interface.prefixNumPostfix` |
| Random | تصادفی | `pages.interface.random` |
| Random+Prefix | تصادفی + پیشوند | `pages.interface.randomPrefix` |
| Random+Prefix+Num | تصادفی + پیشوند + شماره | `pages.interface.randomPrefixNum` |
| Random+Prefix+Num+Postfix | تصادفی + پیشوند + تعداد + پسوند | `pages.interface.randomPrefixNumPostfix` |
| Days per GB | روز به ازای هر گیگابایت | `pages.resellers.daysPerGb` |
| Sure | مطمئن | `sure` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `clientsBulkModal.comment`
- `clientsBulkModal.days`
- `clientsBulkModal.emailMethod`
- `clientsBulkModal.emailPostfix`
- `clientsBulkModal.emailPrefix`
- `clientsBulkModal.firstNum`
- `clientsBulkModal.lastNum`
- `clientsBulkModal.quantity`
- `clientsBulkModal.reset`
- `clientsBulkModal.selectedGroups`
- `clientsBulkModal.tgId`
- `clientsBulkModal.totalGb`
- `clientsBulkModal.visible`

</details>

<a id="template-83"></a>
## modals/client_membership_modal.html

[Source template](../web/html/modals/client_membership_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Cancel | انصراف | `cancel` |
| Close | بستن | `close` |
| Comment | توضیحات | `comment` |
| Download after threshold | دانلود بعد از آستانه | `fairUse.download` |
| Fair use requires an unlimited data package, a positive threshold, and download and upload rates. | برای مصرف منصفانه، حجم را نامحدود کنید و آستانه و سرعت دانلود و آپلود را وارد کنید. | `fairUse.invalid` |
| Show fair use on the subscription page | نمایش مصرف منصفانه در صفحه اشتراک | `fairUse.showOnSub` |
| Use the normal speed limits until this cycle reaches the threshold. After that, the lower active limit applies in each direction. | تا آستانه مصرف این دوره، محدودیت‌های عادی فعال‌اند. بعد از آستانه، در هر جهت سقف سخت‌گیرانه‌تر اعمال می‌شود. | `fairUse.summary` |
| Traffic threshold | آستانه مصرف | `fairUse.threshold` |
| Fair use | مصرف منصفانه | `fairUse.title` |
| Unlimited data | حجم نامحدود | `fairUse.unlimited` |
| Upload after threshold | آپلود بعد از آستانه | `fairUse.upload` |
| Record connection activity | ثبت فعالیت اتصال | `pages.activity.recordClientConnections` |
| Record this client's source IPs and visible destination domains when using the local Xray core. | آدرس‌های IP مبدأ و دامنه‌های قابل مشاهدهٔ این کلاینت هنگام استفاده از Xray محلی ثبت شوند. | `pages.activity.recordClientConnectionsHelp` |
| Start After First Use | شروع‌پس‌از‌اولین‌استفاده | `pages.client.delayedStart` |
| Duration | مدت زمان | `pages.client.expireDays` |
| Add Client | کاربر جدید | `pages.clients.add` |
| Add Client | افزودن کاربر | `pages.clients.addTitle` |
| This account has already expired. Enter a new number of days to give it a fresh deadline; leaving the box alone keeps the old one. | این حساب منقضی شده است. برای تعیین مهلت تازه، تعداد روز جدیدی وارد کنید؛ اگر این فیلد را دست نزنید مهلت قبلی حفظ می‌شود. | `pages.clients.alreadyExpired` |
| Auth | احراز هویت | `pages.clients.auth` |
| Automatic renewal | تمدید خودکار | `pages.clients.autoRenew` |
| After saving, the subscription renews automatically when its quota or validity runs out. | پس از ذخیره، با پایان حجم یا اعتبار، اشتراک به‌صورت خودکار تمدید می‌شود. | `pages.clients.autoRenewHelp` |
| Automatic renewal limit | سقف دفعات تمدید خودکار | `pages.clients.autoRenewLimit` |
| 0 allows unlimited automatic renewals | ۰ یعنی تمدید خودکار نامحدود | `pages.clients.autoRenewLimitHelp` |
| Leave a field blank to use the current package quota or duration. Enter 0 for no limit. | برای استفاده از حجم یا اعتبار بستهٔ فعلی، کادر مربوط را خالی بگذارید. صفر یعنی بدون محدودیت. | `pages.clients.autoRenewPlanHelp` |
| Renewals remaining | دفعات تمدید باقی‌مانده | `pages.clients.autoRenewRemaining` |
| Reset the successful renewal counter | بازنشانی شمارندهٔ تمدیدهای انجام‌شده | `pages.clients.autoRenewResetCount` |
| Renewals used | دفعات تمدید انجام‌شده | `pages.clients.autoRenewUsed` |
| Changing one of these logs the account out of every inbound that uses it, until the subscriber updates their config. | تغییر این مشخصات، اتصال حساب به ورودی‌های مربوط را تا به‌روزرسانی پیکربندی اشتراک قطع می‌کند. | `pages.clients.credentialWarn` |
| Credentials | مشخصات اتصال | `pages.clients.credentials` |
| One set per account, shared by every inbound serving it. A field is only used by the protocols listed beside it. | هر حساب یک مجموعه مشخصات دارد که میان ورودی‌هایش مشترک است. هر فیلد فقط در پروتکل‌های نوشته‌شده کنار آن استفاده می‌شود. | `pages.clients.credentialsHint` |
| The clock begins when they first connect, not when you save. | زمان از اولین اتصال آغاز می‌شود، نه از زمان ذخیره. | `pages.clients.delayedStartDesc` |
| Edit Client | ویرایش کاربر | `pages.clients.editTitle` |
| Off suspends the account on every inbound at once. | خاموش‌کردن، حساب را هم‌زمان روی تمام ورودی‌ها غیرفعال می‌کند. | `pages.clients.enabledDesc` |
| Inbounds | ورودی‌ها | `pages.clients.inbounds` |
| Device limit | محدودیت دستگاه | `pages.clients.limitDevices` |
| The device limit can only go lower than the inbound sets. A larger number is capped at the inbound value, because the addresses for each account are laid out in a block of that size. | محدودیت دستگاه فقط می‌تواند کمتر از مقدار ورودی باشد. عدد بزرگ‌تر تا مقدار ورودی کاهش می‌یابد، چون آدرس‌های هر حساب در بلوکی به همان اندازه چیده می‌شوند. | `pages.clients.limitDevicesClamp` |
| Simultaneous devices for this account. Empty follows the inbound. | تعداد دستگاه‌های هم‌زمان این حساب. خالی بودن یعنی پیروی از ورودی. | `pages.clients.limitDevicesDesc` |
| Download limit | محدودیت دانلود | `pages.clients.limitDown` |
| Inherits the inbound | از ورودی پیروی می‌کند | `pages.clients.limitInherit` |
| IP limit | محدودیت آی‌پی | `pages.clients.limitIp` |
| Concurrent source addresses. 0 follows the inbound. | تعداد آدرس‌های مبدأ هم‌زمان. مقدار 0 از ورودی پیروی می‌کند. | `pages.clients.limitIpDesc` |
| 0 = unlimited, which on a throttled inbound exempts this account. Leave empty to follow the inbound. Where an account is on several inbounds, the most restrictive limit applies. Speed units: KB/s and MB/s are bytes per second (1024-based); Mbps is megabits per second. | 0 = بدون محدودیت، که روی ورودی محدودشده این حساب را از محدودیت سرعت معاف می‌کند. برای پیروی از ورودی، خالی بگذارید. اگر حساب روی چند ورودی باشد، سخت‌گیرانه‌ترین محدودیت اعمال می‌شود. واحد سرعت: KB/s و MB/s کیلوبایت و مگابایت بر ثانیه با مبنای ۱۰۲۴ هستند؛ Mbps مگابیت بر ثانیه است. | `pages.clients.limitSpeedDesc` |
| Limits apply only to supported selected protocols. IP limits count simultaneous source addresses, not physical devices behind the same NAT. | محدودیت‌ها فقط روی پروتکل‌های انتخاب‌شده‌ای اعمال می‌شوند که پشتیبانی دارند. محدودیت IP آدرس‌های مبدأ هم‌زمان را می‌شمارد، نه دستگاه‌های فیزیکی پشت یک NAT. | `pages.clients.limitSupportHint` |
| Upload limit | محدودیت آپلود | `pages.clients.limitUp` |
| Every box here is empty by default, which means this account follows whatever its inbounds set. Fill one in to override the inbound for this account alone. | همه کادرهای اینجا به‌صورت پیش‌فرض خالی هستند، یعنی این حساب از چیزی که ورودی‌هایش تعیین می‌کنند پیروی می‌کند. برای اینکه فقط برای همین حساب مقدار ورودی نادیده گرفته شود، یکی از کادرها را پر کنید. | `pages.clients.limitsHint` |
| Naive username | نام کاربری Naive | `pages.clients.naiveUsername` |
| No inbounds | بدون ورودی | `pages.clients.noInbounds` |
| The account keeps its credentials, quota and usage history, but nothing serves it: it cannot connect until an inbound is ticked. | حساب اعتبارنامه‌ها، سهمیه و تاریخچه مصرفش را نگه می‌دارد، اما هیچ ورودی‌ای آن را سرو نمی‌کند: تا وقتی ورودی انتخاب نشود نمی‌تواند وصل شود. | `pages.clients.noInboundsHint` |
| Regenerate | تولید دوباره | `pages.clients.regenerate` |
| Package duration (days) | مدت بسته (روز) | `pages.clients.renewDays` |
| Traffic resets on this cycle. 0 turns it off. | مصرف در این دوره بازنشانی می‌شود. صفر یعنی غیرفعال. | `pages.clients.renewDesc` |
| Renew every | تمدید هر | `pages.clients.renewEvery` |
| A client cannot be on two l2tp, pptp or ikev2 inbounds at once. Those protocols share one daemon that does not report which inbound a login belongs to, so the client would always be served by the one with the lower id. | یک کاربر نمی‌تواند هم‌زمان روی دو ورودی l2tp، pptp یا ikev2 باشد. این پروتکل‌ها از یک سرویس مشترک استفاده می‌کنند که مشخص نمی‌کند هر ورود به کدام ورودی تعلق دارد، بنابراین کاربر همیشه توسط ورودی با شناسه کوچک‌تر سرویس داده می‌شود. | `pages.clients.sameProtocolRefused` |
| Secret | مقدار محرمانه | `pages.clients.secret` |
| Select all | انتخاب همه | `pages.clients.selectAll` |
| A 2022-blake3 inbound holds its own key, minted per membership, and does not use the password above. Open its config or QR to give the customer the right one. | ورودی 2022-blake3 کلید مخصوص خودش را دارد که برای همان عضویت ساخته می‌شود و از رمز بالا استفاده نمی‌کند. برای دادن مقدار درست به مشتری، پیکربندی یا QR آن را باز کنید. | `pages.clients.ssOwnKey` |
| The password is base64 of the key length a shadowsocks-2022 inbound requires. Every other protocol accepts it as an ordinary string. | رمز، کلیدی با طول موردنیاز ورودی shadowsocks-2022 در قالب base64 است. سایر پروتکل‌ها آن را به‌عنوان رمز عادی می‌پذیرند. | `pages.clients.ssStrictPassword` |
| days | روز | `pages.clients.summaryDays` |
| Expired | منقضی شده | `pages.clients.summaryExpired` |
| Expires | انقضا | `pages.clients.summaryExpires` |
| inbounds | ورودی‌ها | `pages.clients.summaryInbounds` |
| Left | سمت چپ | `pages.clients.summaryLeft` |
| Months | ماه | `pages.clients.summaryMonths` |
| Never | هرگز | `pages.clients.summaryNever` |
| New client | کاربر جدید | `pages.clients.summaryNew` |
| Fills in as you type. | با واردکردن اطلاعات تکمیل می‌شود. | `pages.clients.summaryNewHint` |
| Unlimited | نامحدود | `pages.clients.summaryUnlimited` |
| Used | مصرف‌شده | `pages.clients.summaryUsed` |
| Years | سال | `pages.clients.summaryYears` |
| Identity | مشخصات | `pages.clients.tabIdentity` |
| Limits | محدودیت‌ها | `pages.clients.tabLimits` |
| Connected | متصل | `pages.clients.telegramConnected` |
| Telegram Connection | اتصال تلگرام | `pages.clients.telegramConnection` |
| Connection link copied | لینک اتصال کپی شد | `pages.clients.telegramCopied` |
| Copy Connection Link | کپی لینک اتصال | `pages.clients.telegramCopy` |
| Select and copy the connection link from the field | لینک اتصال را از کادر انتخاب و کپی کنید | `pages.clients.telegramCopyManually` |
| Disconnect Telegram | قطع اتصال تلگرام | `pages.clients.telegramDisconnect` |
| Not Connected | متصل نیست | `pages.clients.telegramDisconnected` |
| Generate New Link | تولید لینک جدید | `pages.clients.telegramGenerate` |
| Telegram chat ID | شناسه گفت‌وگوی تلگرام | `pages.clients.telegramId` |
| Link expires | انقضای لینک | `pages.clients.telegramLinkExpires` |
| Not linked | متصل نشده | `pages.clients.telegramNotLinked` |
| Refresh Telegram status | به‌روزرسانی وضعیت تلگرام | `pages.clients.telegramRefresh` |
| not used by any selected inbound | در هیچ ورودی انتخاب‌شده استفاده نمی‌شود | `pages.clients.unusedHere` |
| Use a duration | استفاده از مدت | `pages.clients.useDuration` |
| Pick a date | انتخاب تاریخ | `pages.clients.usePickDate` |
| UUID | UUID | `pages.clients.uuid` |
| VPN username | نام کاربری VPN | `pages.clients.vpnUsername` |
| 0 = never expires | 0 = بدون انقضا | `pages.clients.zeroNoExpiry` |
| 0 = unlimited (unit: GB) | 0 = نامحدود (واحد: گیگابایت) | `pages.clients.zeroUnlimited` |
| Changes to a group apply to all its users. New inbounds must be added to a group before use. | تغییر اینباندهای گروه برای همهٔ کاربران آن اعمال می‌شود. اینباند جدید را پیش از استفاده به یک گروه اضافه کنید. | `pages.groups.hint` |
| No groups available. Add inbounds to a group first. | گروهی در دسترس نیست؛ ابتدا اینباندها را به گروه اضافه کنید. | `pages.groups.noGroups` |
| Groups | گروه‌ها | `pages.groups.title` |
| Email | ایمیل | `pages.inbounds.email` |
| Enabled | فعال | `pages.inbounds.enable` |
| Reset Traffic | ریست ترافیک | `pages.inbounds.resetTraffic` |
| Are you sure you want to reset traffic? | آیا مطمئن به ریست ترافیک هستید؟ | `pages.inbounds.resetTrafficContent` |
| Total Flow | ترافیک کل | `pages.inbounds.totalFlow` |
| Days per GB | روز به ازای هر گیگابایت | `pages.resellers.daysPerGb` |
| Ad Tag | برچسب تبلیغ | `pages.xray.mtproto.adtag` |
| Setting a tag for this ONE account puts the WHOLE inbound on Telegram middle-proxy relays. Every other account on it egresses directly from this server too, and your Xray routing rules stop applying to any of them. Untag every account here to get that routing back. | تنظیم برچسب برای همین یک حساب، کل ورودی را روی رله‌های میانی تلگرام می‌برد. هر حساب دیگری روی این ورودی هم مستقیم از همین سرور خارج می‌شود و قواعد مسیریابی Xray شما دیگر روی هیچ‌کدام اعمال نمی‌شود. برای بازگشت مسیریابی، برچسب همه حساب‌های اینجا را بردارید. | `pages.xray.mtproto.adtagClientWarn` |
| Promote a sponsored channel with a tag from @MTProxybot. Read the warning before enabling: it turns Xray routing off for every account on this inbound. | معرفی یک کانال حامی با برچسبی از @MTProxybot. پیش از فعال‌سازی هشدار را بخوانید: مسیریابی Xray را برای همه حساب‌های این ورودی خاموش می‌کند. | `pages.xray.mtproto.adtagDesc` |
| 32 hex characters from @MTProxybot | ۳۲ کاراکتر هگز از @MTProxybot | `pages.xray.mtproto.adtagPlaceholder` |
| Password | رمزعبور | `password` |
| Save | ذخیره | `save` |
| Subscription ID | شناسه اشتراک | `subscription.subId` |
| Sure | مطمئن | `sure` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `clientAutoRenew.days`
- `clientAutoRenew.limit`
- `clientAutoRenew.quotaGB`
- `clientAutoRenew.resetCount`
- `clientAutoRenew.visible`
- `clientMembershipModal.activityPreference`
- `clientMembershipModal.client.adtag`
- `clientMembershipModal.client.adtagEnable`
- `clientMembershipModal.client.comment`
- `clientMembershipModal.client.email`
- `clientMembershipModal.client.enable`
- `clientMembershipModal.client.limitIp`
- `clientMembershipModal.client.reset`
- `clientMembershipModal.client.subId`
- `clientMembershipModal.client.tgId`
- `clientMembershipModal.client[f.key]`
- `clientMembershipModal.fairUse.down`
- `clientMembershipModal.fairUse.enabled`
- `clientMembershipModal.fairUse.showOnSub`
- `clientMembershipModal.fairUse.threshold`
- `clientMembershipModal.fairUse.up`
- `clientMembershipModal.limitDevices`
- `clientMembershipModal.limitDown`
- `clientMembershipModal.limitUp`
- `clientMembershipModal.selectedGroups`
- `clientMembershipModal.totalGb`
- `clientMembershipModal.unlimitedTraffic`
- `clientMembershipModal.visible`

</details>

<a id="template-84"></a>
## modals/dns_presets_modal.html

[Source template](../web/html/modals/dns_presets_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Install | نصب | `install` |
| Family | خانوادگی | `pages.xray.dns.dnsPresetFamily` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `dnsPresetsModal.visible`

</details>

<a id="template-85"></a>
## modals/gre_config_modal.html

[Source template](../web/html/modals/gre_config_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Copied | کپی شد | `copied` |
| Disabled | غیرفعال | `disabled` |
| Router public IPv4 | IPv4 عمومی روتر مشتری | `pages.inboundForm.greRouterPublicIP` |
| Enter this customer router’s public IPv4 address. Leave blank for a dynamic address. Save to regenerate the configs. | IP عمومی روتر همین مشتری را وارد کنید. برای IP پویا خالی بگذارید. با ذخیره، کانفیگ‌ها دوباره ساخته می‌شوند. | `pages.inboundForm.greRouterPublicIPHint` |
| Download .txt | txt را دانلود کنید | `pages.interface.downloadTxt` |
| Gateway (their default route) | دروازه (مسیر پیش فرض آنها) | `pages.interface.gatewayTheirDefaultRoute` |
| its Outbound form, box by box | شکل خروجی آن، جعبه به جعبه | `pages.interface.itsOutboundFormBoxByBox` |
| Linux setup (click to copy) | راه اندازی Linux (برای کپی کلیک کنید) | `pages.interface.linuxSetupClickToCopy` |
| MikroTik RouterOS setup (click to copy) | راه اندازی MikroTik RouterOS (برای کپی کلیک کنید) | `pages.interface.mikrotikRouterOSSetupClickToCopy` |
| Server address (their "remote") | آدرس سرور ("راه دور" آنها) | `pages.interface.serverAddressTheirRemote` |
| Their tunnel address | آدرس تونل آنها | `pages.interface.theirTunnelAddress` |
| No GRE peer slots exist yet. Edit the client account, enter the router’s public IP or leave it blank for a dynamic address, then save. | هنوز جایگاه GRE ساخته نشده است. حساب را ویرایش کنید، IP عمومی روتر را وارد کنید یا برای آدرس پویا خالی بگذارید و ذخیره کنید. | `pages.interface.thisAccountHasNoPeerSlotsYetAdd` |
| Use this inbound as an outbound | از این ورودی به عنوان خروجی استفاده کنید | `pages.interface.useInboundAsOutbound` |
| a /32 out of this account’s block, not a /30 pair | یک آدرس /32 از محدودهٔ همین حساب؛ نه یک جفت /30 | `pages.interfaceExtra.a32OutOfThisAccountSBlock` |
| FOU Encapsulation | کپسولاسیون FOU | `pages.interfaceExtra.fouEncapsulation` |
| FOU Port | پورت FOU | `pages.interfaceExtra.fouPort` |
| GRE Setup | راه اندازی GRE | `pages.interfaceExtra.greSetup` |
| IKE Version | نسخه IKE | `pages.interfaceExtra.ikeVersion` |
| IPsec Local ID | شناسهٔ محلی IPsec | `pages.interfaceExtra.ipsecLocalID` |
| IPsec optional: both encrypted and bare GRE are accepted. | IPsec اختیاری است؛ GRE با رمزنگاری یا بدون آن پذیرفته می‌شود. | `pages.interfaceExtra.ipsecOptionalBothEncryptedAndBareGREAre` |
| IPsec Pre-Shared Key | کلید از پیش مشترک IPsec | `pages.interfaceExtra.ipsecPreSharedKey` |
| IPsec Remote ID | شناسهٔ IPsec سرور مقابل | `pages.interfaceExtra.ipsecRemoteID` |
| IPsec required: bare GRE from this customer will be dropped. | IPsec اجباری است؛ GRE بدون IPsec این کاربر رد می‌شود. | `pages.interfaceExtra.ipsecRequiredBareGREFromThisCustomerWill` |
| leave blank | خالی بگذارید | `pages.interfaceExtra.leaveBlank` |
| leave blank, both sides derive the same value | خالی بگذارید، هر دو طرف یک مقدار را استخراج می کنند | `pages.interfaceExtra.leaveBlankBothSidesDeriveTheSameValue` |
| leave blank on a single-homed host | روی میزبان با یک آدرس شبکه، خالی بگذارید. | `pages.interfaceExtra.leaveBlankOnASingleHomedHost` |
| Local Address | آدرس محلی | `pages.interfaceExtra.localAddress` |
| outer TTL is per-side and does not have to match | TTL بیرونی هر سمت مستقل است و لازم نیست یکسان باشد. | `pages.interfaceExtra.outerTTLIsPerSideAndDoesNot` |
| Peer Tunnel Address | آدرس تونل همتا | `pages.interfaceExtra.peerTunnelAddress` |
| Server Address | آدرس سرور | `pages.interfaceExtra.serverAddress` |
| the identity THIS panel presents | شناسه‌ای که این پنل ارائه می‌کند | `pages.interfaceExtra.theIdentityTHISPanelPresents` |
| The remote server’s public address belongs in this account’s Peer IP field. Leave both addresses blank only for dynamic raw GRE; FOU requires a pinned peer. | آدرس عمومی سرور مقابل را در فیلد IP همتای این حساب وارد کنید. فقط برای GRE خام و پویا می‌توانید هر دو آدرس را خالی بگذارید؛ FOU به IP ثابت همتا نیاز دارد. | `pages.interfaceExtra.theRemoteServerSPublicAddressBelongsIn` |
| this inbound accepts any identity from the peer | این اینباند هر شناسه‌ای از همتا را می‌پذیرد. | `pages.interfaceExtra.thisInboundAcceptsAnyIdentityFromThePeer` |
| this inbound accepts either, so on or off both work | این اینباند هر دو حالت را می‌پذیرد؛ روشن یا خاموش قابل استفاده است. | `pages.interfaceExtra.thisInboundAcceptsEitherSoOnOrOff` |
| this inbound expects bare GRE | این اینباند GRE بدون IPsec می‌پذیرد. | `pages.interfaceExtra.thisInboundExpectsBareGRE` |
| this inbound is not using FOU for this peer | برای این همتا از FOU استفاده نمی‌شود. | `pages.interfaceExtra.thisInboundIsNotUsingFOUForThis` |
| this inbound requires IKEv2 | این ورودی به IKEv2 نیاز دارد | `pages.interfaceExtra.thisInboundRequiresIKEv2` |
| this inbound’s effective MTU | MTU مؤثر این اینباند | `pages.interfaceExtra.thisInboundSEffectiveMTU` |
| this panel, as the far side reaches it | آدرس قابل دسترس این پنل از سرور مقابل | `pages.interfaceExtra.thisPanelAsTheFarSideReachesIt` |
| this peer slot is pinned and wrapped in UDP | IP این همتا ثابت شده و ترافیک در UDP بسته‌بندی می‌شود. | `pages.interfaceExtra.thisPeerSlotIsPinnedAndWrappedIn` |
| Tunnel Address | آدرس تونل | `pages.interfaceExtra.tunnelAddress` |
| Unencrypted: this tunnel carries cleartext. | بدون رمزنگاری: ترافیک این تونل قابل مشاهده است. | `pages.interfaceExtra.unencryptedThisTunnelCarriesCleartext` |
| IPsec Pre-Shared Key | کلید مشترک IPsec | `pages.xray.outbound.vpnOutIpsecPsk` |
| Save | ذخیره | `save` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `greConfigModal.visible`
- `peer.draftIp`

</details>

<a id="template-86"></a>
## modals/inbound_info_modal.html

[Source template](../web/html/modals/inbound_info_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Comment | توضیحات | `comment` |
| Copied | کپی شد | `copied` |
| Copy | کپی | `copy` |
| Ended | منقضی | `depleted` |
| Disabled | غیرفعال | `disabled` |
| Domain Name | آدرس دامنه | `domainName` |
| Download | دانلود | `download` |
| Enabled | فعال | `enabled` |
| Encryption | رمزگذاری | `encryption` |
| Host | آدرس | `host` |
| Last Online | آخرین فعالیت | `lastOnline` |
| None | هیچ | `none` |
| Day(s) | (روز) | `pages.client.days` |
| Frozen | مسدود | `pages.client.frozen` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| Flow | جریان | `pages.inboundForm.flow` |
| IP Limit | محدودیت آی‌پی | `pages.inbounds.IPLimit` |
| IP Log | گزارش‌ها | `pages.inbounds.IPLimitlog` |
| Clear The Log | پاک کردن گزارش‌ها | `pages.inbounds.IPLimitlogclear` |
| Address | آدرس | `pages.inbounds.address` |
| Client | کاربر | `pages.inbounds.client` |
| Created | ایجاد | `pages.inbounds.createdAt` |
| Destination Port | پورت مقصد | `pages.inbounds.destinationPort` |
| Details | توضیحات | `pages.inbounds.details` |
| Email | ایمیل | `pages.inbounds.email` |
| Enabled | فعال | `pages.inbounds.enable` |
| Duration | مدت زمان | `pages.inbounds.expireDate` |
| Network | شبکه | `pages.inbounds.network` |
| Port | پورت | `pages.inbounds.port` |
| Target Address | آدرس مقصد | `pages.inbounds.targetAddress` |
| Total Flow | ترافیک کل | `pages.inbounds.totalFlow` |
| Updated | به‌روزرسانی | `pages.inbounds.updatedAt` |
| Config | پیکربندی | `pages.index.config` |
| URL | URL | `pages.index.customGeoUrl` |
| Json Link | لینک جیسون | `pages.interface.jsonLink` |
| Keep Alive | حفظ اتصال | `pages.interface.keepAlive` |
| Mode | حالت | `pages.interface.mode` |
| No Kernel Tun | بدون کرنل تون | `pages.interface.noKernelTun` |
| Subscription Link | لینک اشتراک | `pages.interface.subscriptionLink` |
| Subscription URL | اشتراک URL | `pages.interface.subscriptionURL` |
| Telegram ChatID | شناسهٔ چت تلگرام | `pages.interface.telegramChatID` |
| Error loading IPs | خطا در بارگیری IP ها | `pages.interfaceExtra.errorLoadingIPs` |
| Link | لینک | `pages.xray.outbound.link` |
| Authentication | احراز هویت | `pages.xray.outbound.sshOutAuth` |
| Allowed IPs | آی‌پی‌های مجاز | `pages.xray.wireguard.allowedIPs` |
| PreShared Key | کلید مشترک | `pages.xray.wireguard.psk` |
| Public Key | کلید عمومی | `pages.xray.wireguard.publicKey` |
| Secret Key | کلید شخصی | `pages.xray.wireguard.secretKey` |
| Password | رمزعبور | `password` |
| Path | مسیر | `path` |
| Protocol | پروتکل | `protocol` |
| Remained | باقی‌مانده | `remained` |
| Security | امنیت | `security` |
| Status | وضعیت | `status` |
| Transmission | راه‌اتصال | `transmission` |
| Usage | استفاده | `usage` |
| Username | نام‌کاربری | `username` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `infoModal.visible`

</details>

<a id="template-87"></a>
## modals/inbound_modal.html

[Source template](../web/html/modals/inbound_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Cancel | انصراف | `cancel` |
| Close | بستن | `close` |
| Duration | مدت زمان | `pages.client.expireDays` |
| Access limits | محدودیت دسترسی | `pages.inboundForm.accessLimits` |
| the CA, server certificate and server key paths are all required | مسیر CA، گواهی سرور و کلید سرور همگی لازم‌اند | `pages.inboundForm.certPathsRequired` |
| a CA certificate and a server certificate are required | گواهی CA و گواهی سرور لازم‌اند | `pages.inboundForm.certRequired` |
| enable TCP, UDP or both | TCP، UDP یا هر دو را فعال کنید | `pages.inboundForm.enableTransport` |
| External Proxy | پراکسی خارجی | `pages.inboundForm.externalProxy` |
| Identity | مشخصات | `pages.inboundForm.identity` |
| Listener | اتصال | `pages.inboundForm.listener` |
| Network | شبکه | `pages.inboundForm.network` |
| Policy | قوانین | `pages.inboundForm.policy` |
| the port must be 1 to 65535 | پورت باید بین ۱ و ۶۵۵۳۵ باشد | `pages.inboundForm.portInvalid` |
| PSK mode needs a pre-shared key | حالت PSK به کلید مشترک نیاز دارد | `pages.inboundForm.pskRequired` |
| Quota | حجم | `pages.inboundForm.quota` |
| Security | امنیت | `pages.inboundForm.security` |
| this protocol will not start without a server certificate and key | این پروتکل بدون گواهی و کلید سرور اجرا نمی‌شود | `pages.inboundForm.serverCertRequired` |
| Settings | تنظیمات | `pages.inboundForm.settings` |
| Sniffing | تشخیص ترافیک | `pages.inboundForm.sniffing` |
| the TCP port must be 1 to 65535 | پورت TCP باید بین ۱ و ۶۵۵۳۵ باشد | `pages.inboundForm.tcpPortInvalid` |
| TLS-Crypt is on, so its key is required | TLS-Crypt فعال است؛ کلید آن لازم است | `pages.inboundForm.tlsCryptKeyRequired` |
| TLS-Crypt is on, so its key path is required | TLS-Crypt فعال است؛ مسیر کلید آن لازم است | `pages.inboundForm.tlsCryptPathRequired` |
| Transport | انتقال | `pages.inboundForm.transport` |
| the UDP port must be 1 to 65535 | پورت UDP باید بین ۱ و ۶۵۵۳۵ باشد | `pages.inboundForm.udpPortInvalid` |
| this XHTTP combination is one the core refuses outright | این ترکیب تنظیمات XHTTP توسط هسته پذیرفته نمی‌شود | `pages.inboundForm.xhttpInvalid` |
| Nothing is blocking this. | هیچ چیز این را مسدود نمی کند. | `pages.interface.nothingIsBlockingThis` |
| At least one cipher must be selected | حداقل یک الگوریتم رمز را انتخاب کنید. | `pages.interfaceExtra.atLeastOneCipherMustBeSelected` |
| Clash and mihomo clients will not receive this inbound | این اینباند در خروجی Clash و mihomo قرار نمی‌گیرد. | `pages.interfaceExtra.clashAndMihomoClientsWillNotReceiveThis` |
| Generate anyway | به هر حال تولید کنید | `pages.interfaceExtra.generateAnyway` |
| Port must be a whole number between 1 and 65535 | پورت باید عدد صحیح بین 1 و 65535 باشد. | `pages.interfaceExtra.portMustBeAWholeNumberBetween1` |
| Self-signed certificate — IKEv2 client caveat | گواهی خودامضا — محدودیت کلاینت IKEv2 | `pages.interfaceExtra.selfSignedCertificateIKEv2ClientCaveat` |
| Self-signed certificate — Windows SSTP caveat | گواهی خودامضا - هشدار SSTP ویندوز | `pages.interfaceExtra.selfSignedCertificateWindowsSSTPCaveat` |
| The built-in Windows SSTP client rejects self-signed certificates unless you import the CA into the machine's Trusted Root Certification Authorities store AND set NoCertRevocationCheck=1 in the registry. There is no 'ignore certificate' option in the native Windows client. For real users, prefer a CA-signed certificate bound to a hostname. Generate a self-signed certificate anyway? | سرویس گیرنده Windows SSTP داخلی گواهینامه های خودامضا را رد می کند مگر اینکه CA را به فروشگاه Trusted Root Certification Authorities دستگاه وارد کنید و NoCertRevocationCheck=1 را در رجیستری تنظیم کنید. هیچ گزینه «نادیده گرفتن گواهی» در کلاینت اصلی ویندوز وجود ندارد. برای کاربران واقعی، گواهینامه امضا شده با CA را که به نام میزبان محدود شده است ترجیح دهند. به هر حال یک گواهی خودامضا تولید کنید؟ | `pages.interfaceExtra.theBuiltInWindowsSSTPClientRejectsSelf` |
| The native Windows/iOS/Android IKEv2 clients reject self-signed certificates unless you import the generated CA into the device's trusted roots. Prefer a CA-signed cert bound to a hostname for real users. Generate a self-signed CA + server cert anyway? | کلاینت‌های اصلی Windows/iOS/Android IKEv2 گواهی‌های خودامضا را رد می‌کنند مگر اینکه CA تولید شده را به ریشه‌های مورد اعتماد دستگاه وارد کنید. برای کاربران واقعی یک گواهی امضا شده با CA که به نام میزبان متصل شده است را ترجیح دهید. به هر حال یک گواهی CA + سرور با امضای خود ایجاد کنید؟ | `pages.interfaceExtra.theNativeWindowsIOSAndroidIKEv2ClientsReject` |
| Sure | مطمئن | `sure` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `inModal.visible`

</details>

<a id="template-88"></a>
## modals/membership_info_modal.html

[Source template](../web/html/modals/membership_info_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Copy | کپی | `copy` |
| Disabled | غیرفعال | `disabled` |
| Download | دانلود | `download` |
| Enabled | فعال | `enable` |
| More Information | اطلاعات بیشتر | `info` |
| Offline | آفلاین | `offline` |
| Attributed inbound usage | مصرف تفکیک‌شدهٔ ورودی | `pages.clients.attributedUsage` |
| Nothing to hand over for this protocol. | برای این پروتکل چیزی برای تحویل وجود ندارد. | `pages.clients.nothingToHandOver` |
| Expires | انقضا | `pages.clients.summaryExpires` |
| Usage with unknown inbound | مصرف با ورودی نامشخص | `pages.clients.unattributedUsage` |
| This usage is already included in the account total. Its inbound is unknown; add it only once to the attributed inbound usage. | این مصرف در مجموع حساب لحاظ شده است. ورودی دقیق آن مشخص نیست؛ فقط یک‌بار به مصرف‌های تفکیک‌شده اضافه می‌شود. | `pages.clients.unattributedUsageHint` |
| Export PDF | خروجی PDF | `pages.inbounds.exportPdf` |
| Export TXT | خروجی TXT | `pages.inbounds.exportTxt` |
| Protocol | پروتکل | `pages.inbounds.protocol` |
| Remote ID | شناسهٔ سمت مقابل | `pages.interface.remoteID` |
| Address | آدرس | `pages.xray.outbound.address` |
| Password | رمزعبور | `password` |
| Transmission | راه‌اتصال | `transmission` |
| Username | نام‌کاربری | `username` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `membershipInfoModal.visible`
- `membershipInfoModal.zoom.visible`

</details>

<a id="template-89"></a>
## modals/nord_modal.html

[Source template](../web/html/modals/nord_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Disabled | غیرفعال | `disabled` |
| Enabled | فعال | `enabled` |
| Log In | ورود | `login` |
| Log Out | خروج | `logout` |
| No servers found for the selected country | هیچ سروری برای کشور انتخابی یافت نشد | `pages.interfaceExtra.noServersFoundForTheSelectedCountry` |
| NordVPN outbound added | خروجی NordVPN اضافه شد | `pages.interfaceExtra.nordvpnOutboundAdded` |
| NordVPN outbound updated | خروجی NordVPN به‌روز شد | `pages.interfaceExtra.nordvpnOutboundUpdated` |
| Access Token | توکن دسترسی | `pages.xray.outbound.accessToken` |
| Add Outbound | افزودن خروجی | `pages.xray.outbound.addOutbound` |
| All Cities | همه شهرها | `pages.xray.outbound.allCities` |
| City | شهر | `pages.xray.outbound.city` |
| Country | کشور | `pages.xray.outbound.country` |
| Load | فشار سرور | `pages.xray.outbound.load` |
| Outbound Status | وضعیت خروجی | `pages.xray.outbound.outboundStatus` |
| Private Key | کلید خصوصی | `pages.xray.outbound.privateKey` |
| Server | سرور | `pages.xray.outbound.server` |
| Settings | تنظیمات | `pages.xray.outbound.settings` |
| Reset | ریست | `reset` |
| Save | ذخیره | `save` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `nordModal.cityId`
- `nordModal.countryId`
- `nordModal.manualKey`
- `nordModal.serverId`
- `nordModal.token`
- `nordModal.visible`

</details>

<a id="template-90"></a>
## modals/prompt_modal.html

[Source template](../web/html/modals/prompt_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Cancel | انصراف | `cancel` |
| Sure | مطمئن | `sure` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `promptModal.value`
- `promptModal.visible`

</details>

<a id="template-91"></a>
## modals/qrcode_modal.html

[Source template](../web/html/modals/qrcode_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Copied | کپی شد | `copied` |
| Subscription | سابسکریپشن | `pages.settings.subSettings` |
| Use IPv4 for host | از IPv4 برای میزبان استفاده کنید | `useIPv4ForHost` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `qrModal.visible`

</details>

<a id="template-92"></a>
## modals/representative_role_modal.html

[Source template](../web/html/modals/representative_role_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Allow all groups | اجازهٔ همهٔ گروه‌ها | `pages.groups.all` |
| Allowed groups | گروه‌های مجاز | `pages.groups.allowed` |
| Representative role | نقش نماینده | `pages.resellers.role` |
| All users | همهٔ کاربران | `pages.roles.allUsers` |
| Create | ساخت | `pages.roles.create` |
| Delete | حذف | `pages.roles.delete` |
| Disable read access when the quota is exhausted | غیرفعال کردن دسترسی مشاهده هنگام اتمام سهمیه | `pages.roles.disabledLimited` |
| Disconnect users when the reseller is disabled | قطع اتصال کاربران هنگام غیرفعال شدن نماینده | `pages.roles.disconnectDisabled` |
| Disconnect users when the reseller quota is exhausted | قطع اتصال کاربران هنگام اتمام سهمیهٔ نماینده | `pages.roles.disconnectLimited` |
| Maximum traffic quota per user (GB) | حداکثر سهمیهٔ ترافیک هر کاربر (GB) | `pages.roles.maxGB` |
| Maximum users | حداکثر تعداد کاربران | `pages.roles.maxUsers` |
| Minimum traffic quota per user (GB) | حداقل سهمیهٔ ترافیک هر کاربر (GB) | `pages.roles.minGB` |
| Name | نام | `pages.roles.name` |
| Own users | کاربران خود نماینده | `pages.roles.ownUsers` |
| Read | مشاهده | `pages.roles.read` |
| Reset usage | ریست مصرف | `pages.roles.resetUsage` |
| Revoke subscription | لغو لینک اشتراک | `pages.roles.revokeSub` |
| Edit | ویرایش | `pages.roles.update` |
| User management permissions | مجوزهای مدیریت کاربران | `pages.roles.userPermissions` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `pgRole.allGroups`
- `pgRole.allowed[action.key]`
- `pgRole.disabledLimited`
- `pgRole.disconnectDisabled`
- `pgRole.disconnectLimited`
- `pgRole.groupIDs`
- `pgRole.maxGB`
- `pgRole.maxUsers`
- `pgRole.minGB`
- `pgRole.name`
- `pgRole.scopes[action.key]`
- `pgRole.visible`

</details>

<a id="template-93"></a>
## modals/reseller_modal.html

[Source template](../web/html/modals/reseller_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Close | بستن | `close` |
| Edit | ویرایش | `edit` |
| The representative must set up their own authenticator before using the panel. Removing this requirement keeps any existing two-factor authentication enabled. | نماینده باید پیش از استفاده از پنل، برنامهٔ احراز هویت خودش را راه‌اندازی کند. لغو این الزام، تأیید دومرحله‌ای فعال‌شده را خاموش نمی‌کند. | `pages.accountSecurity.requireDesc` |
| Require two-factor authentication | الزام تأیید دومرحله‌ای | `pages.accountSecurity.requireTwoFactor` |
| Client activity | فعالیت کاربران | `pages.activity.clientConnections` |
| Allow freezing client accounts | اجازهٔ توقف موقت حساب کلاینت‌ها | `pages.admins.freezeClient` |
| No groups available. Add inbounds to a group first. | گروهی در دسترس نیست؛ ابتدا اینباندها را به گروه اضافه کنید. | `pages.groups.noGroups` |
| Select the representative's groups. Changes to a group's inbounds apply automatically. The representative role limits which groups can be assigned. | گروه‌های قابل استفادهٔ نماینده را انتخاب کنید. تغییر ورودی‌های گروه خودکار اعمال می‌شود؛ سقف دسترسی را نقش نماینده تعیین می‌کند. | `pages.groups.representativeHint` |
| Groups | گروه‌ها | `pages.groups.title` |
| Minimum Top-Up (GB) | حداقل شارژ (GB) | `pages.interfaceExtra.minimumTopUpGB` |
| Access Overview | اجازه نمای کلی | `pages.resellers.allowOverview` |
| The overview page describes the host machine: kernel, CPU, disk, public IP, panel updates. None of it is theirs to act on, so resellers do not get it by default. Turn this on to let this reseller open the overview page and show it in their sidebar. | صفحه نمای کلی وضعیت خود سرور را نشان می‌دهد: کرنل، پردازنده، دیسک، آی‌پی عمومی و به‌روزرسانی‌های پنل. هیچ‌کدام از این‌ها به نماینده مربوط نیست، پس به‌طور پیش‌فرض برای او پنهان است. این را روشن کنید تا این نماینده بتواند صفحه نمای کلی را باز کند و در نوار کناری او هم نشان داده شود. | `pages.resellers.allowOverviewDesc` |
| Manage Overview | مدیریت نمای کلی | `pages.resellers.allowOverviewManage` |
| Whether the overview is theirs to read only, or may also act. Needs Allow Overview, which is the page these controls live on. Note that every one of them (renaming the panel, the Xray buttons, the geo files) also needs a permission the reseller role does not carry, so on its own this switch reveals nothing a reseller can currently use. It is here so the grant already exists the day one of those actions becomes theirs. | اجازه انجام عملیات در نمای کلی را مشخص می‌کند و به مجوز دسترسی نمای کلی نیاز دارد. هر عملیات، مانند تغییر نام پنل، کنترل Xray و فایل‌های جغرافیایی، مجوز مخصوص خود را نیز لازم دارد. | `pages.resellers.allowOverviewManageDesc` |
| Enabled | فعال | `pages.resellers.enable` |
| Nickname | نام مستعار | `pages.resellers.nickname` |
| Password | رمزعبور | `pages.resellers.password` |
| Leave blank to keep the current password | برای حفظ رمزعبور فعلی، خالی بگذارید | `pages.resellers.passwordUnchangedHint` |
| Add GB to this reseller's balance. The amount goes straight to what they have available to sell. | گیگابایت به موجودی این نماینده اضافه کنید. این مقدار مستقیم به ترافیک قابل فروش او افزوده می‌شود. | `pages.resellers.rechargeDesc` |
| Representative role | نقش نماینده | `pages.resellers.role` |
| Select all | انتخاب همه | `pages.resellers.selectAllInbounds` |
| Traffic Balance | موجودی ترافیک | `pages.resellers.totalTraffic` |
| The balance in GB this reseller creates accounts out of. Creating a 10 GB account spends 10 GB of it. Deleting an account, or deducting its traffic, credits back only the part the customer never used. | موجودی به گیگابایت که این نماینده از آن حساب می‌سازد. ساخت یک حساب 10 گیگابایتی، 10 گیگابایت از آن کم می‌کند. با حذف یک حساب یا کم کردن ترافیک آن، فقط بخشی که مشتری هرگز مصرف نکرده برگردانده می‌شود. | `pages.resellers.totalTrafficDesc` |
| Unlimited | نامحدود | `pages.resellers.unlimited` |
| Skips the balance check. Spending is still counted, so turning a limit on later accounts for what they have already sold. | بررسی موجودی را نادیده می‌گیرد. مصرف همچنان شمرده می‌شود، پس اگر بعداً محدودیت را فعال کنید، هرچه تا آن زمان فروخته هم به حساب می‌آید. | `pages.resellers.unlimitedDesc` |
| Username | نام‌کاربری | `pages.resellers.username` |
| Add role | افزودن نقش | `pages.roles.add` |
| No roles yet. Add a role first. | هنوز نقشی وجود ندارد؛ ابتدا نقش بسازید. | `pages.roles.empty` |
| Select a role | انتخاب نقش | `pages.roles.select` |
| Something went wrong | مشکلی پیش آمد | `somethingWentWrong` |
| Sure | مطمئن | `sure` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `resellerModal.reseller.allowClientActivity`
- `resellerModal.reseller.allowFreezeClient`
- `resellerModal.reseller.allowOverview`
- `resellerModal.reseller.allowOverviewManage`
- `resellerModal.reseller.allowanceGb`
- `resellerModal.reseller.enable`
- `resellerModal.reseller.groupIds`
- `resellerModal.reseller.nickname`
- `resellerModal.reseller.password`
- `resellerModal.reseller.representativeRoleId`
- `resellerModal.reseller.twoFactorRequired`
- `resellerModal.reseller.unlimited`
- `resellerModal.reseller.username`
- `resellerModal.visible`

</details>

<a id="template-94"></a>
## modals/ssh_config_modal.html

[Source template](../web/html/modals/ssh_config_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Copied | کپی شد | `copied` |
| Copy | کپی | `copy` |
| Download | دانلود | `download` |
| Connection details | جزئیات اتصال | `pages.interface.connectionDetails` |
| No SSH configuration is available for this account yet. | هنوز هیچ پیکربندی SSH برای این حساب موجود نیست. | `pages.interface.noSSHConfigurationIsAvailableForThisAccount` |
| Share link (scan or import) | اشتراک گذاری پیوند (اسکن یا وارد کردن) | `pages.interface.shareLinkScanOrImport` |
| sing-box outbound | خروجی sing-box | `pages.interface.singBoxOutbound` |
| SSH Config | پیکربندی SSH | `pages.interface.sshConfig` |
| SSH Config | پیکربندی SSH | `pages.interfaceExtra.sshConfig` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `sshConfigModal.visible`

</details>

<a id="template-95"></a>
## modals/text_modal.html

[Source template](../web/html/modals/text_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Copied | کپی شد | `copied` |
| Copy | کپی | `copy` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `txtModal.content`
- `txtModal.visible`

</details>

<a id="template-96"></a>
## modals/two_factor_modal.html

[Source template](../web/html/modals/two_factor_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Cancel | انصراف | `cancel` |
| Confirm | تایید | `confirm` |
| Copied | کپی شد | `copied` |
| Current Password | رمز‌عبور فعلی | `pages.settings.currentPassword` |
| 1. Scan this QR code in the app for authentication or copy the token near the QR code and paste it into the app | 1. این کد QR را در برنامه احراز هویت اسکن کنید یا توکن کنار کد QR را کپی کرده و در برنامه بچسبانید | `pages.settings.security.twoFactorModalFirstStep` |
| 2. Enter the code from the app | 2. کد را از برنامه وارد کنید | `pages.settings.security.twoFactorModalSecondStep` |
| To set up two-factor authentication, perform a few steps: | برای راه‌اندازی احراز هویت دو مرحله‌ای، مراحل زیر را انجام دهید: | `pages.settings.security.twoFactorModalSteps` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `twoFactorModal.enteredCode`
- `twoFactorModal.enteredPassword`
- `twoFactorModal.visible`

</details>

<a id="template-97"></a>
## modals/warp_modal.html

[Source template](../web/html/modals/warp_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Create | ایجاد | `create` |
| Delete | حذف | `delete` |
| Disabled | غیرفعال | `disabled` |
| Enabled | فعال | `enabled` |
| More Information | اطلاعات بیشتر | `info` |
| Quota | حجم کل | `pages.clients.quota` |
| Private Key | کلید خصوصی | `pages.inbounds.privatekey` |
| Account Type | نوع حساب | `pages.interface.accountType` |
| Device Enabled | دستگاه فعال شد | `pages.interface.deviceEnabled` |
| Device ID | دستگاه ID | `pages.interface.deviceID` |
| Device Model | مدل دستگاه | `pages.interface.deviceModel` |
| Device Name | نام دستگاه | `pages.interface.deviceName` |
| Key | کلید | `pages.interface.key` |
| License Key | کلید مجوز | `pages.interface.licenseKey` |
| Role | نقش | `pages.interface.role` |
| WARP+ Data | داده های WARP+ | `pages.interface.warpData` |
| WARP/WARP+ License Key | کلید مجوز WARP/WARP+ | `pages.interfaceExtra.warpWARPLicenseKey` |
| Access Token | توکن دسترسی | `pages.xray.outbound.accessToken` |
| Account Information | اطلاعات حساب | `pages.xray.outbound.accountInfo` |
| Add Outbound | افزودن خروجی | `pages.xray.outbound.addOutbound` |
| Outbound Status | وضعیت خروجی | `pages.xray.outbound.outboundStatus` |
| Settings | تنظیمات | `pages.xray.outbound.settings` |
| Reset | ریست | `reset` |
| Update | به‌روزرسانی | `update` |
| Usage | استفاده | `usage` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `warpModal.visible`
- `warpPlus`

</details>

<a id="template-98"></a>
## modals/warp_socks_modal.html

[Source template](../web/html/modals/warp_socks_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Close | بستن | `close` |
| Choose how to route through Cloudflare WARP: | روش مسیریابی از Cloudflare WARP را انتخاب کنید: | `pages.xray.outbound.warpChooseDesc` |
| WARP Socks (Official WARP-CLI) | پراکسی WARP با ابزار رسمی WARP-CLI | `pages.xray.outbound.warpSocks` |
| Add SOCKS Outbound | افزودن خروجی SOCKS | `pages.xray.outbound.warpSocksAddOutbound` |
| SOCKS outbound added. Xray now routes through the local WARP proxy. | SOCKS outbound added — Xray now routes through the local WARP proxy. | `pages.xray.outbound.warpSocksAdded` |
| Installs the official Cloudflare warp-cli on the server and runs it in SOCKS5 proxy mode on the chosen port. Then add the outbound to route Xray through 127.0.0.1:&lt;port&gt;. | ابزار رسمی Cloudflare warp-cli روی سرور نصب و روی پورت انتخابی در حالت SOCKS5 اجرا می‌شود. سپس خروجی را اضافه کنید تا Xray از 127.0.0.1:&lt;port&gt; عبور کند. | `pages.xray.outbound.warpSocksHint` |
| Install & Connect | نصب و اتصال | `pages.xray.outbound.warpSocksInstall` |
| SOCKS5 Port | پورت SOCKS5 | `pages.xray.outbound.warpSocksPort` |
| Reinstall | نصب دوباره | `pages.xray.outbound.warpSocksReinstall` |
| Uninstall | حذف نصب | `pages.xray.outbound.warpSocksUninstall` |
| WARP WireGuard | WARP WireGuard | `pages.xray.outbound.warpWireguard` |
| Successfully | موفق | `success` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `warpSocksModal.port`
- `warpSocksModal.visible`

</details>

<a id="template-99"></a>
## modals/wgc_config_modal.html

[Source template](../web/html/modals/wgc_config_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Copied | کپی شد | `copied` |
| Copy | کپی | `copy` |
| Download | دانلود | `download` |
| No WireGuard configuration is available for this account yet. | هنوز هیچ پیکربندی WireGuard برای این حساب موجود نیست. | `pages.interface.noWireGuardConfigurationIsAvailableForThisAccount` |
| WireGuard Config | پیکربندی WireGuard | `pages.interface.wireguardConfig` |
| WireGuard Config | پیکربندی WireGuard | `pages.interfaceExtra.wireguardConfig` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `wgcConfigModal.visible`

</details>

<a id="template-100"></a>
## modals/xray_balancer_modal.html

[Source template](../web/html/modals/xray_balancer_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Close | بستن | `close` |
| Fallback | بازگشت به عقب | `pages.interface.fallback` |
| Least Load | کمترین بار | `pages.interface.leastLoad` |
| Least Ping | حداقل پینگ | `pages.interface.leastPing` |
| Random | تصادفی | `pages.interface.random` |
| Round Robin | راند رابین | `pages.interface.roundRobin` |
| Selectors | انتخاب‌گرها | `pages.xray.balancer.balancerSelectors` |
| Strategy | استراتژی | `pages.xray.balancer.balancerStrategy` |
| Failover | جابه‌جایی خودکار | `pages.xray.balancer.failover` |
| Backup outbounds | اوت‌باندهای پشتیبان | `pages.xray.balancer.failoverBackups` |
| Uses the primary while it is healthy and selects the lowest-latency healthy backup if it fails. | تا وقتی مسیر اصلی سالم است از آن استفاده می‌شود. در صورت قطع، مسیر پشتیبان سالم با کمترین تأخیر انتخاب می‌شود. | `pages.xray.balancer.failoverDesc` |
| Primary outbound | اوت‌باند اصلی | `pages.xray.balancer.failoverPrimary` |
| Gateway failover | جابه‌جایی گیت‌وی | `pages.xray.balancer.gateway` |
| Normal probes per round | تعداد تست عادی در هر نوبت | `pages.xray.balancer.gatewayAttempts` |
| Emergency outbounds | اوت‌باندهای اضطراری | `pages.xray.balancer.gatewayEmergency` |
| Emergency probes per round | تعداد تست اضطراری در هر نوبت | `pages.xray.balancer.gatewayEmergencyAttempts` |
| Emergency probe interval | فاصلهٔ تست اضطراری | `pages.xray.balancer.gatewayEmergencyInterval` |
| Normal probe interval | فاصلهٔ تست عادی | `pages.xray.balancer.gatewayInterval` |
| Latency limit (ms) | سقف تأخیر (میلی‌ثانیه) | `pages.xray.balancer.gatewayLatency` |
| Master outbound | اوت‌باند اصلی | `pages.xray.balancer.gatewayMaster` |
| Minutes | دقیقه | `pages.xray.balancer.gatewayMinutes` |
| Seconds | ثانیه | `pages.xray.balancer.gatewaySeconds` |
| Ordered backup outbounds | اوت‌باندهای پشتیبان به‌ترتیب | `pages.xray.balancer.gatewaySlaves` |
| Tag | برچسب | `pages.xray.balancer.tag` |
| Unique Tag | برچسب یگانه | `pages.xray.balancer.tagDesc` |
| Sure | مطمئن | `sure` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `balancerModal.balancer.fallbackTag`
- `balancerModal.balancer.primaryTag`
- `balancerModal.balancer.selector`
- `balancerModal.balancer.strategy`
- `balancerModal.balancer.tag`
- `balancerModal.gateway.attempts`
- `balancerModal.gateway.emergencyAttempts`
- `balancerModal.gateway.emergencyInterval`
- `balancerModal.gateway.emergencyTags`
- `balancerModal.gateway.emergencyUnit`
- `balancerModal.gateway.interval`
- `balancerModal.gateway.latencyMs`
- `balancerModal.gateway.unit`
- `balancerModal.visible`

</details>

<a id="template-101"></a>
## modals/xray_dns_modal.html

[Source template](../web/html/modals/xray_dns_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Close | بستن | `close` |
| Confirm | تایید | `confirm` |
| Port | پورت | `pages.inbounds.port` |
| Final Query | پرس و جو نهایی | `pages.interface.finalQuery` |
| Skip Fallback | از بازگشت به عقب بگذرید | `pages.interface.skipFallback` |
| Disable cache | غیرفعال‌سازی کش | `pages.xray.dns.disableCache` |
| Domains | دامنه‌ها | `pages.xray.dns.domains` |
| Expect IPs | آی‌پی‌های مورد انتظار | `pages.xray.dns.expectIPs` |
| Query Strategy | استراتژی پرس‌وجو | `pages.xray.dns.strategy` |
| Unexpect IPs | آی‌پی‌های غیرمنتظره | `pages.xray.dns.unexpectIPs` |
| Address | آدرس | `pages.xray.outbound.address` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `dnsModal.dnsServer.address`
- `dnsModal.dnsServer.disableCache`
- `dnsModal.dnsServer.domains[index]`
- `dnsModal.dnsServer.expectIPs[index]`
- `dnsModal.dnsServer.finalQuery`
- `dnsModal.dnsServer.port`
- `dnsModal.dnsServer.queryStrategy`
- `dnsModal.dnsServer.skipFallback`
- `dnsModal.dnsServer.unexpectedIPs[index]`
- `dnsModal.visible`

</details>

<a id="template-102"></a>
## modals/xray_fakedns_modal.html

[Source template](../web/html/modals/xray_fakedns_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Close | بستن | `close` |
| Confirm | تایید | `confirm` |
| IP Pool Subnet | زیرشبکه استخر آی‌پی | `pages.xray.fakedns.ipPool` |
| Pool Size | اندازه استخر | `pages.xray.fakedns.poolSize` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `fakednsModal.fakeDns.ipPool`
- `fakednsModal.fakeDns.poolSize`
- `fakednsModal.visible`

</details>

<a id="template-103"></a>
## modals/xray_outbound_modal.html

[Source template](../web/html/modals/xray_outbound_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Close | بستن | `close` |
| IPsec Pre-Shared Key | کلید از پیش مشترک IPsec | `pages.interfaceExtra.ipsecPreSharedKey` |
| Link imported successfully... | پیوند با موفقیت وارد شد... | `pages.interfaceExtra.linkImportedSuccessfully` |
| Wrong Link! | لینک اشتباه! | `pages.interfaceExtra.wrongLink` |
| XHTTP Object must be a JSON object | شی XHTTP باید یک شی JSON باشد | `pages.interfaceExtra.xhttpObjectMustBeAJSONObject` |
| Reconnecting | در حال اتصال مجدد | `pages.xray.outbound.sshOutDown` |
| Connected | متصل | `pages.xray.outbound.sshOutUp` |
| Auth Group | گروه احراز هویت | `pages.xray.outbound.vpnOutAuthGroup` |
| Authentication Mode | روش احراز هویت | `pages.xray.outbound.vpnOutAuthMode` |
| PPP Authentication | احراز هویت PPP | `pages.xray.outbound.vpnOutAuthProto` |
| Set all four headers or none: they replace the four packet types together, so a partial set breaks half of them. | هر چهار سربرگ را تنظیم کنید یا همه را خالی بگذارید؛ تنظیم ناقص باعث اختلال می‌شود. | `pages.xray.outbound.vpnOutAwgHeadersHelp` |
| CA Certificate | گواهی CA | `pages.xray.outbound.vpnOutCaCert` |
| CA Certificate Path | مسیر گواهی CA | `pages.xray.outbound.vpnOutCaCertFile` |
| Client Certificate | گواهی کاربر | `pages.xray.outbound.vpnOutCert` |
| Client Certificate Path | مسیر گواهی کاربر | `pages.xray.outbound.vpnOutCertFile` |
| Down | غیرفعال | `pages.xray.outbound.vpnOutDown` |
| Endpoint | نقطه اتصال | `pages.xray.outbound.vpnOutEndpoint` |
| Extra Directives | دستورهای اضافی | `pages.xray.outbound.vpnOutExtra` |
| Directives appended verbatim. Never paste an inline key, tls-auth or tls-crypt block here: this field is not treated as a secret, so it is readable by anyone who can list the outbounds. Use the fields above. | دستورها عیناً افزوده می‌شوند. کلید یا بلوک tls-auth و tls-crypt را اینجا قرار ندهید؛ این فیلد محرمانه نیست و برای افراد دارای دسترسی به خروجی‌ها قابل مشاهده است. از فیلدهای بالا استفاده کنید. | `pages.xray.outbound.vpnOutExtraHelp` |
| FOU Encapsulation | کپسوله‌سازی FOU | `pages.xray.outbound.vpnOutFou` |
| FOU Port | پورت FOU | `pages.xray.outbound.vpnOutFouPort` |
| IKE Version | نسخه IKE | `pages.xray.outbound.vpnOutIkeVersion` |
| Imported into the form. Nothing is saved until you confirm. | اطلاعات وارد فرم شد؛ تا تأیید شما چیزی ذخیره نمی‌شود. | `pages.xray.outbound.vpnOutImportDone` |
| That file is empty. | فایل خالی است. | `pages.xray.outbound.vpnOutImportEmpty` |
| Keys the tunnel form has no field for, left out: | کلیدهای بدون فیلد متناظر در فرم وارد نشدند: | `pages.xray.outbound.vpnOutImportIgnored` |
| Not in the file, so the stored value is kept: | این مقادیر در فایل نیستند؛ مقدار ذخیره‌شده حفظ شد: | `pages.xray.outbound.vpnOutImportKept` |
| Not a WireGuard configuration: expected a section or a key = value pair on line | پیکربندی WireGuard نیست؛ انتظار بخش یا جفت کلید = مقدار در خط | `pages.xray.outbound.vpnOutImportMalformed` |
| Not a WireGuard configuration: it carries neither an [Interface] PrivateKey nor a [Peer] PublicKey. | پیکربندی WireGuard نیست؛ کلید PrivateKey در [Interface] و PublicKey در [Peer] وجود ندارد. | `pages.xray.outbound.vpnOutImportNotWg` |
| That file could not be read. | فایل قابل خواندن نیست. | `pages.xray.outbound.vpnOutImportUnreadable` |
| Skip Certificate Check | ردکردن بررسی گواهی | `pages.xray.outbound.vpnOutInsecure` |
| IPsec | IPsec | `pages.xray.outbound.vpnOutIpsec` |
| IPsec Local ID | شناسه محلی IPsec | `pages.xray.outbound.vpnOutIpsecLocalId` |
| IPsec Pre-Shared Key | کلید مشترک IPsec | `pages.xray.outbound.vpnOutIpsecPsk` |
| The key is the switch: leave it blank for a plain tunnel with no IPsec. | برای تونل بدون IPsec، کلید را خالی بگذارید. | `pages.xray.outbound.vpnOutIpsecPskHelp` |
| IPsec Remote ID | شناسه راه دور IPsec | `pages.xray.outbound.vpnOutIpsecRemoteId` |
| Leave blank to keep the stored secret | برای حفظ مقدار ذخیره‌شده، خالی بگذارید | `pages.xray.outbound.vpnOutKeep` |
| Keepalive (seconds) | فاصله حفظ اتصال (ثانیه) | `pages.xray.outbound.vpnOutKeepAlive` |
| Client Key | کلید کاربر | `pages.xray.outbound.vpnOutKey` |
| Client Key Path | مسیر کلید کاربر | `pages.xray.outbound.vpnOutKeyFile` |
| Client Key Password | رمز کلید کاربر | `pages.xray.outbound.vpnOutKeyPassword` |
| Local Address | آدرس محلی | `pages.xray.outbound.vpnOutLocalAddress` |
| Local ID | شناسه محلی | `pages.xray.outbound.vpnOutLocalId` |
| MPPE Encryption | رمزنگاری MPPE | `pages.xray.outbound.vpnOutMppe` |
| PPTP without MPPE is a cleartext tunnel. It is also the only setting in which PAP or CHAP work, because the MPPE keys come from the MS-CHAP exchange. | PPTP بدون MPPE رمزنگاری ندارد. PAP و CHAP فقط در این حالت کار می‌کنند، چون کلیدهای MPPE از تبادل MS-CHAP ساخته می‌شوند. | `pages.xray.outbound.vpnOutMppeHelp` |
| This build has no driver for it. | این نسخه درایور این پروتکل را ندارد. | `pages.xray.outbound.vpnOutNoDriver` |
| Disable DTLS (TLS only) | غیرفعال‌کردن DTLS؛ فقط TLS | `pages.xray.outbound.vpnOutNoDtls` |
| Client Protocol | پروتکل کاربر | `pages.xray.outbound.vpnOutOcProtocol` |
| Password | رمز عبور | `pages.xray.outbound.vpnOutPassword` |
| Peer Tunnel Address | آدرس تونل طرف مقابل | `pages.xray.outbound.vpnOutPeerAddress` |
| Peer Public Key | کلید عمومی طرف مقابل | `pages.xray.outbound.vpnOutPeerKey` |
| Port | پورت | `pages.xray.outbound.vpnOutPort` |
| Preshared Key | کلید مشترک | `pages.xray.outbound.vpnOutPresharedKey` |
| Private Key | کلید خصوصی | `pages.xray.outbound.vpnOutPrivateKey` |
| OpenVPN Profile (.ovpn) | پروفایل OpenVPN (.ovpn) | `pages.xray.outbound.vpnOutProfile` |
| Transport | روش انتقال | `pages.xray.outbound.vpnOutProto` |
| HTTP Proxy | پراکسی HTTP | `pages.xray.outbound.vpnOutProxy` |
| Pre-Shared Key | کلید مشترک | `pages.xray.outbound.vpnOutPsk` |
| Require Server Certificate EKU | الزام گواهی سرور با EKU مناسب | `pages.xray.outbound.vpnOutRemoteCertTls` |
| Remote Traffic Selector | انتخابگر ترافیک راه دور | `pages.xray.outbound.vpnOutRemoteTs` |
| Server Address | آدرس سرور | `pages.xray.outbound.vpnOutServer` |
| Server Certificate Pin | گواهی ثابت سرور | `pages.xray.outbound.vpnOutServerCert` |
| Expected Server ID | شناسه موردانتظار سرور | `pages.xray.outbound.vpnOutServerId` |
| SOCKS5 Proxy | پراکسی SOCKS5 | `pages.xray.outbound.vpnOutSocksProxy` |
| Dial the VPN server through this proxy. Only the outer connection is proxied; the exit address stays the VPN's. A UDP profile needs the proxy to allow UDP ASSOCIATE - if it does not, use the provider's TCP profile. | اتصال به سرور VPN از پراکسی عبور می‌کند و آدرس خروجی VPN حفظ می‌شود. پروفایل UDP به پشتیبانی UDP ASSOCIATE نیاز دارد؛ در غیر این صورت پروفایل TCP را استفاده کنید. | `pages.xray.outbound.vpnOutSocksProxyHelp` |
| Proxy Password | رمز پراکسی | `pages.xray.outbound.vpnOutSocksProxyPass` |
| Proxy Port | پورت پراکسی | `pages.xray.outbound.vpnOutSocksProxyPort` |
| Proxy Username | نام کاربری پراکسی | `pages.xray.outbound.vpnOutSocksProxyUser` |
| tls-auth Key | کلید tls-auth | `pages.xray.outbound.vpnOutTlsAuth` |
| tls-crypt Key | کلید tls-crypt | `pages.xray.outbound.vpnOutTlsCrypt` |
| Certificates From Files | گواهی‌ها از فایل | `pages.xray.outbound.vpnOutTlsUseFile` |
| TOTP Secret | کلید محرمانه TOTP | `pages.xray.outbound.vpnOutTotpSecret` |
| Tunnel Address | آدرس تونل | `pages.xray.outbound.vpnOutTunAddress` |
| Up | فعال | `pages.xray.outbound.vpnOutUp` |
| Username | نام کاربری | `pages.xray.outbound.vpnOutUsername` |
| Will be removed when you save | هنگام ذخیره حذف می‌شود | `pages.xray.outbound.vpnOutWillClear` |
| Sure | مطمئن | `sure` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `outModal.visible`

</details>

<a id="template-104"></a>
## modals/xray_reverse_modal.html

[Source template](../web/html/modals/xray_reverse_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Close | بستن | `close` |
| Bridge | پل | `pages.xray.outbound.bridge` |
| Domain | دامنه | `pages.xray.outbound.domain` |
| Interconnection | اتصال میانی | `pages.xray.outbound.intercon` |
| Portal | پورتال | `pages.xray.outbound.portal` |
| Tag | برچسب | `pages.xray.outbound.tag` |
| Type | نوع | `pages.xray.outbound.type` |
| Inbound | ورودی | `pages.xray.rules.inbound` |
| Outbound | خروجی | `pages.xray.rules.outbound` |
| Sure | مطمئن | `sure` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `reverseModal.reverse.domain`
- `reverseModal.reverse.tag`
- `reverseModal.reverse.type`
- `reverseModal.rules[0].inboundTag`
- `reverseModal.rules[0].outboundTag`
- `reverseModal.rules[1].inboundTag`
- `reverseModal.rules[1].outboundTag`
- `reverseModal.visible`

</details>

<a id="template-105"></a>
## modals/xray_rule_modal.html

[Source template](../web/html/modals/xray_rule_modal.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Close | بستن | `close` |
| user | کاربر | `pages.clients.vpnUsernameShort` |
| Network | شبکه | `pages.inbounds.network` |
| Port | پورت | `pages.inbounds.port` |
| Name | نام | `pages.inbounds.stream.general.name` |
| Value | مقدار | `pages.inbounds.stream.general.value` |
| Attributes | صفات | `pages.interface.attributes` |
| Balancer Tag | تگ متعادل کننده | `pages.interface.balancerTag` |
| e.g. email address | به عنوان مثال آدرس ایمیل | `pages.interface.eGEmailAddress` |
| Inbound tags | برچسب های ورودی | `pages.interface.inboundTags` |
| Outbound Tag | برچسب خروجی | `pages.interface.outboundTag` |
| Source IPs | آی پی های منبع | `pages.interface.sourceIPs` |
| Source Port | پورت منبع | `pages.interface.sourcePort` |
| VLESS Route | مسیر VLESS | `pages.interface.vlessRoute` |
| It is not possible to use balancerTag and outboundTag at the same time. If used at the same time, only outboundTag will work. | امکان استفاده همزمان balancerTag و outboundTag باهم وجود ندارد. درصورت استفاده همزمان فقط outboundTag عمل خواهد کرد. | `pages.xray.balancer.balancerDesc` |
| Domain | دامنه | `pages.xray.outbound.domain` |
| Comma-separated items | موارد جدا شده با کاما | `pages.xray.rules.useComma` |
| Protocol | پروتکل | `protocol` |
| Sure | مطمئن | `sure` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `attr[0]`
- `attr[1]`
- `ruleModal.rule.balancerTag`
- `ruleModal.rule.domain`
- `ruleModal.rule.inboundTag`
- `ruleModal.rule.ip`
- `ruleModal.rule.network`
- `ruleModal.rule.outboundTag`
- `ruleModal.rule.port`
- `ruleModal.rule.protocol`
- `ruleModal.rule.sourceIP`
- `ruleModal.rule.sourcePort`
- `ruleModal.rule.user`
- `ruleModal.rule.vlessRoute`
- `ruleModal.visible`

</details>

<a id="template-106"></a>
## nodes.html

[Source template](../web/html/nodes.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Cancel | انصراف | `cancel` |
| Confirm | تایید | `confirm` |
| Delete | حذف | `delete` |
| Edit | ویرایش | `edit` |
| Enabled | فعال | `enable` |
| Overridden | بازنویسی‌شده | `pages.core.configOverridden` |
| Save this override, rewrite the file and restart the core now? | این بازنویسی ذخیره شود، فایل بازنویسی و هسته اکنون راه‌اندازی مجدد شود؟ | `pages.core.configSaveConfirm` |
| Reboot required to finish setup | برای تکمیل راه‌اندازی سرور را ریبوت کنید | `pages.core.rebootTitle` |
| This kernel doesn't ship the PPP/L2TP modules that L2TP and PPTP need. Setup installed a kernel that does and set it as the boot default. Linux only loads brand-new modules from a fresh boot, so one reboot is required to finish. | کرنل فعلی ماژول‌های PPP/L2TP موردنیاز را ندارد. کرنل مناسب نصب و به‌عنوان پیش‌فرض بوت تنظیم شده است. برای بارگذاری ماژول‌های جدید، یک بار سرور را ریبوت کنید. | `pages.core.rebootWhat` |
| Show step log | نمایش گزارش مرحله | `pages.core.showLog` |
| Add node | افزودن نود | `pages.nodes.add` |
| Public domain or IP of the node | دامنه یا آی‌پی عمومی نود | `pages.nodes.address` |
| Update the node agent to enable runtime controls and configuration editing. | برای فعال شدن کنترل سرویس و ویرایش پیکربندی، عامل نود را به‌روزرسانی کنید. | `pages.nodes.agentUpdate` |
| Changes apply on the selected node. Full file overrides replace generated settings; new users may require resetting the override. Stop keeps the management agent connected. | تغییرات روی همین نود اعمال می‌شوند. جایگزینی کامل فایل، تنظیمات تولیدشده را ثابت می‌کند؛ برای کاربران جدید ممکن است حذف جایگزین لازم باشد. توقف سرویس، ارتباط مدیریتی نود را قطع نمی‌کند. | `pages.nodes.configHelp` |
| Core configuration | پیکربندی هسته‌ها | `pages.nodes.configuration` |
| Command copied | دستور کپی شد | `pages.nodes.copied` |
| Copy command | کپی دستور | `pages.nodes.copy` |
| Select only the cores needed on this node. Xray is installed as the routing/accounting dependency when a VPN core needs it. Required kernel packages may need network access. | فقط هسته‌های موردنیاز همین نود را انتخاب کنید. ایکس‌ری در صورت نیاز به‌عنوان پیش‌نیاز مسیریابی و محاسبه مصرف نصب می‌شود. بسته‌های موردنیاز کرنل ممکن است به اینترنت نیاز داشته باشند. | `pages.nodes.coreHelp` |
| Manage cores | مدیریت هسته‌ها | `pages.nodes.cores` |
| Delete this node? Remove its inbounds first. | نود حذف شود؟ ابتدا ورودی‌های آن را حذف کنید. | `pages.nodes.deleteConfirm` |
| No nodes connected | هنوز نودی اضافه نشده | `pages.nodes.empty` |
| Error | خطا | `pages.nodes.error` |
| Add a node, run its installation command on the remote server, then install the required cores here. Assign inbounds to that node and add them to the same customer account. | نود را اضافه کنید، دستور نصبش را روی سرور لوکیشن اجرا کنید و سپس هسته‌های لازم را همین‌جا نصب کنید. ورودی‌های نود را به همان حساب کاربر اضافه کنید. | `pages.nodes.help` |
| Open the central panel with HTTPS before connecting nodes. For a private certificate, use the installer CA-file option. | برای اتصال نود، پنل مرکزی را با HTTPS باز کنید. برای گواهی خصوصی، گزینه CA-file اسکریپت نصب را استفاده کنید. | `pages.nodes.https` |
| Installed, no active inbound | نصب شده؛ بدون ورودی فعال | `pages.nodes.idle` |
| Node installation command | دستور نصب نود | `pages.nodes.installCommand` |
| Installation failed | نصب ناموفق | `pages.nodes.installFailed` |
| Install selected cores | نصب هسته‌های انتخاب‌شده | `pages.nodes.installSelected` |
| Installed cores | هسته‌های نصب‌شده | `pages.nodes.installed` |
| Installing | در حال نصب | `pages.nodes.installing` |
| Location name | نام لوکیشن | `pages.nodes.name` |
| Germany / Frankfurt | آلمان / فرانکفورت | `pages.nodes.nameExample` |
| No inbound or configuration file exists for this core yet. Create an inbound first. | برای این هسته هنوز ورودی یا فایل پیکربندی وجود ندارد؛ ابتدا ورودی آن را بسازید. | `pages.nodes.noConfig` |
| Not installed | نصب نشده | `pages.nodes.notInstalled` |
| Disconnected / disabled | قطع ارتباط یا غیرفعال | `pages.nodes.offline` |
| Connected | متصل | `pages.nodes.online` |
| Run this command as root on the remote server. The single-use pairing code expires in 15 minutes. No VPN core is installed until you request one here. | این دستور را با دسترسی روت روی سرور لوکیشن اجرا کنید. کد اتصال یک‌بارمصرف است و ۱۵ دقیقه اعتبار دارد. تا انتخاب شما در پنل، هسته‌ای نصب نمی‌شود. | `pages.nodes.pairHelp` |
| Waiting for the node to receive the request | در انتظار دریافت درخواست توسط نود | `pages.nodes.queued` |
| A kernel dependency requires a manual reboot on this node. | یکی از پیش‌نیازهای کرنل نیاز به ریبوت دستی همین نود دارد. | `pages.nodes.reboot` |
| Reconnect | اتصال مجدد | `pages.nodes.reconnect` |
| Restart | راه‌اندازی مجدد | `pages.nodes.restart` |
| Running | در حال اجرا | `pages.nodes.running` |
| Save and apply | ذخیره و اعمال | `pages.nodes.saveApply` |
| Select all | انتخاب همه | `pages.nodes.selectAllCores` |
| Select and copy the command | دستور را انتخاب و کپی کنید | `pages.nodes.selectCopy` |
| Shared dependencies may serve other cores. Stop dependent cores before stopping a shared dependency; remove dependent cores before removing Xray. RADIUS and SSH are built into the agent: removal disables their feature. | برخی هسته‌ها وابستگی مشترک دارند. پیش از توقف وابستگی، هسته‌های وابسته را متوقف کنید؛ برای حذف Xray ابتدا هسته‌های وابسته حذف شوند. حذف RADIUS و SSH داخلی، قابلیت آن‌ها را غیرفعال می‌کند. | `pages.nodes.sharedCores` |
| Start | شروع | `pages.nodes.start` |
| Stop | توقف | `pages.nodes.stop` |
| Stopped | متوقف | `pages.nodes.stopped` |
| Nodes / locations | نودها و لوکیشن‌ها | `pages.nodes.title` |
| Remove core | حذف هسته | `pages.nodes.uninstall` |
| Remove this core? Its inbounds, users and counters will be kept; affected VPN connections will stop. | این هسته حذف شود؟ ورودی‌ها، کاربران و مصرف حفظ می‌شوند؛ اتصال‌های وابسته قطع خواهند شد. | `pages.nodes.uninstallConfirm` |
| Reset | ریست | `reset` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `commandVisible`
- `configCore`
- `configIndex`
- `configVisible`
- `coresVisible`
- `form.address`
- `form.enable`
- `form.name`
- `formVisible`
- `selected`

</details>

<a id="template-107"></a>
## resellers.html

[Source template](../web/html/resellers.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Cancel | انصراف | `cancel` |
| Close | بستن | `close` |
| Confirm | تایید | `confirm` |
| Delete | حذف | `delete` |
| Disabled | غیرفعال | `disabled` |
| Edit | ویرایش | `edit` |
| Enabled | فعال | `enabled` |
| Loading... | ...در حال بارگذاری | `loading` |
| No data. | داده‌ای وجود ندارد. | `noData` |
| Awaiting setup | در انتظار راه‌اندازی | `pages.accountSecurity.pending` |
| Require two-factor authentication | الزام تأیید دومرحله‌ای | `pages.accountSecurity.requireTwoFactor` |
| Move this account and its clients to the recycle bin? Their settings, quotas and validity will be preserved. | این حساب و کلاینت‌هایش به زباله‌دان منتقل شوند؟ تنظیمات، حجم و اعتبار آن‌ها حفظ می‌شود. | `pages.activity.trashManagerPrompt` |
| Two-Factor Auth | احراز هویت دو مرحله‌ای | `pages.admins.twoFactor` |
| Groups | گروه‌ها | `pages.groups.title` |
| Accounts | حساب‌ها | `pages.resellers.accounts` |
| Add Reseller | افزودن نماینده | `pages.resellers.add` |
| Access Overview | اجازه نمای کلی | `pages.resellers.allowOverview` |
| Manage Overview | مدیریت نمای کلی | `pages.resellers.allowOverviewManage` |
| Available | در دسترس | `pages.resellers.available` |
| Delete Reseller | حذف نماینده | `pages.resellers.del` |
| Remove the reseller and delete its accounts | حذف نماینده همراه حساب‌هایش | `pages.resellers.deleteCascade` |
| Delete this reseller? This cannot be undone. | این نماینده حذف شود؟ این کار قابل بازگشت نیست. | `pages.resellers.deleteConfirm` |
| account(s) will be affected. Choose what to do with them: | حساب تحت تأثیر قرار می‌گیرد. نحوه رسیدگی را انتخاب کنید: | `pages.resellers.deleteHasAccounts` |
| Remove the reseller, keep the accounts | حذف نماینده و حفظ حساب‌ها | `pages.resellers.deleteKeep` |
| The accounts keep working and move to the admin. They stop counting against any reseller balance. | حساب‌ها فعال می‌مانند و به مدیر منتقل می‌شوند؛ دیگر از موجودی نماینده کسر نمی‌شوند. | `pages.resellers.deleteKeepDesc` |
| Edit Reseller | ویرایش نماینده | `pages.resellers.edit` |
| Recharge | شارژ | `pages.resellers.recharge` |
| Amount (GB) | مقدار (گیگابایت) | `pages.resellers.rechargeAmount` |
| Add GB to this reseller's balance. The amount goes straight to what they have available to sell. | گیگابایت به موجودی این نماینده اضافه کنید. این مقدار مستقیم به ترافیک قابل فروش او افزوده می‌شود. | `pages.resellers.rechargeDesc` |
| Recharge Traffic Balance | شارژ موجودی ترافیک | `pages.resellers.rechargeTitle` |
| Resellers | نماینده‌ها | `pages.resellers.title` |
| Unlimited | نامحدود | `pages.resellers.unlimited` |
| Used | مصرف‌شده | `pages.resellers.used` |
| Username | نام‌کاربری | `pages.resellers.username` |
| Add role | افزودن نقش | `pages.roles.add` |
| Delete this unused role? | این نقش بدون نماینده حذف شود؟ | `pages.roles.deleteConfirm` |
| No roles yet. Add a role first. | هنوز نقشی وجود ندارد؛ ابتدا نقش بسازید. | `pages.roles.empty` |
| Representative roles | نقش‌های نماینده | `pages.roles.title` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `del.mode`
- `recharge.gb`

</details>

<a id="template-108"></a>
## security.html

[Source template](../web/html/security.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Disabled | غیرفعال | `disabled` |
| Edit | ویرایش | `edit` |
| Enabled | فعال | `enabled` |
| Require two-factor authentication | الزام تأیید دومرحله‌ای | `pages.accountSecurity.requireTwoFactor` |
| Your administrator requires two-factor authentication. Set it up before using the panel. Once enabled, it cannot be disabled while this requirement is active. | مدیر، تأیید دومرحله‌ای را برای حساب شما الزامی کرده است. پیش از استفاده از پنل آن را راه‌اندازی کنید. تا زمان لغو این الزام، امکان غیرفعال کردن آن وجود ندارد. | `pages.accountSecurity.required` |
| Open Telegram and confirm the connection | تلگرام را باز کنید و اتصال را تأیید کنید | `pages.accountSecurity.telegramConfirmConnection` |
| Disconnect | قطع اتصال | `pages.accountSecurity.telegramDisconnect` |
| Generate Telegram link | ساخت لینک اتصال تلگرام | `pages.accountSecurity.telegramGenerateLink` |
| Not connected | متصل نیست | `pages.accountSecurity.telegramNotConnected` |
| Telegram | تلگرام | `pages.accountSecurity.telegramTitle` |
| Account security | امنیت حساب | `pages.accountSecurity.title` |
| Copy Connection Link | کپی لینک اتصال | `pages.clients.telegramCopy` |
| Config saved | پیکربندی ذخیره شد | `pages.core.toasts.configSaved` |
| Telegram Bot | ربات تلگرام | `pages.settings.TGBotSettings` |
| Current Password | رمز‌عبور فعلی | `pages.settings.currentPassword` |
| New Password | رمزعبور جدید | `pages.settings.newPassword` |
| Two-factor authentication | احراز هویت دو مرحله‌ای | `pages.settings.security.twoFactor` |
| Adds an additional layer of authentication to provide more security. | یک لایه اضافی امنیتی برای احراز هویت فراهم می‌کند. | `pages.settings.security.twoFactorEnableDesc` |
| Disable two-factor authentication | غیرفعال‌سازی احراز هویت دو مرحله‌ای | `pages.settings.security.twoFactorModalDeleteTitle` |
| Enter the code from the application to remove two-factor authentication. | برای حذف احراز هویت دو مرحله‌ای، کد را از برنامه وارد کنید. | `pages.settings.security.twoFactorModalRemoveStep` |
| Enable two-factor authentication | فعال‌سازی احراز هویت دو مرحله‌ای | `pages.settings.security.twoFactorModalSetTitle` |
| Brand Advertisement | معرفی و تبلیغات برند | `pages.settings.tgBrandAdvertisement` |
| Brand Name | نام برند ربات | `pages.settings.tgBrandName` |
| Contact support | شناسه پشتیبانی | `pages.settings.tgSupportUsername` |
| Save | ذخیره | `save` |
| 🔄 Refresh | 🔄 تازه‌سازی | `tgbot.buttons.refresh` |
| Code | کد | `twoFactorCode` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `code`
- `newPassword`
- `oldPassword`
- `telegramBrandDraft.advertisement`
- `telegramBrandDraft.name`
- `telegramBrandDraft.support`

</details>

<a id="template-109"></a>
## settings/panel/general.html

[Source template](../web/html/settings/panel/general.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Auto create clients | ایجاد خودکار مشتریان | `pages.interface.autoCreateClients` |
| Auto delete clients | حذف خودکار مشتریان | `pages.interface.autoDeleteClients` |
| Comma-separated; default: true,1,yes,on | جدا شده با کاما؛ پیش فرض: درست، 1، بله، روشن | `pages.interface.commaSeparatedDefaultTrue1YesOn` |
| cron-like string, e.g. @every 1m | رشته کرون مانند، به عنوان مثال. @every 1m | `pages.interface.cronLikeStringEGEvery1m` |
| Default expiry (days) | انقضای پیش‌فرض (روزها) | `pages.interface.defaultExpiryDays` |
| Default Limit IP | حد پیش فرض IP | `pages.interface.defaultLimitIP` |
| Default total (GB) | کل پیش فرض (GB) | `pages.interface.defaultTotalGB` |
| Enable LDAP sync | همگام سازی LDAP را فعال کنید | `pages.interface.enableLDAPSync` |
| Enable when attribute means disabled (e.g., shadowInactive) | زمانی که مشخصه به معنای غیرفعال است، فعال شود (به عنوان مثال، shadowInactive) | `pages.interface.enableWhenAttributeMeansDisabledEGShadowInactive` |
| Generic flag attribute (optional) | ویژگی پرچم عمومی (اختیاری) | `pages.interface.genericFlagAttributeOptional` |
| If set, overrides VLESS flag; e.g. shadowInactive | اگر تنظیم شود، پرچم VLESS را لغو می کند. به عنوان مثال shadowInactive | `pages.interface.ifSetOverridesVLESSFlagEGShadowInactive` |
| Inbound tags | برچسب های ورودی | `pages.interface.inboundTags` |
| Invert flag | پرچم معکوس | `pages.interface.invertFlag` |
| LDAP Host | میزبان LDAP | `pages.interface.ldapHost` |
| LDAP Port | پورت LDAP | `pages.interface.ldapPort` |
| No inbounds found. Please create one in Inbounds. | هیچ ورودی پیدا نشد. لطفاً یکی در Inbounds ایجاد کنید. | `pages.interface.noInboundsFoundPleaseCreateOneInInbounds` |
| Select inbounds to manage (auto create/delete) | ورودی‌ها را برای مدیریت انتخاب کنید (ایجاد خودکار/delete) | `pages.interface.selectInboundsToManageAutoCreateDelete` |
| Sync schedule | برنامه همگام سازی | `pages.interface.syncSchedule` |
| Truthy values | ارزش های واقعی | `pages.interface.truthyValues` |
| Use TLS (LDAPS) | استفاده از TLS (LDAPS) | `pages.interface.useTLSLDAPS` |
| User attribute (username/email) | ویژگی کاربر (نام کاربری/email) | `pages.interface.userAttributeUsernameEmail` |
| User filter | فیلتر کاربر | `pages.interface.userFilter` |
| VLESS flag attribute | ویژگی پرچم VLESS | `pages.interface.vlessFlagAttribute` |
| Brand name | نام برند | `pages.settings.brandName` |
| Shown on the login page, panel pages and browser titles. Leave empty to use the default name. | در صفحهٔ ورود، بخش‌های پنل و عنوان مرورگر نمایش داده می‌شود. برای نام پیش‌فرض خالی بگذارید. | `pages.settings.brandNameDesc` |
| Certificaties | گواهی‌ها | `pages.settings.certs` |
| Date and Time | تاریخ و زمان | `pages.settings.dateAndTime` |
| Calendar Type | نوع تقویم | `pages.settings.datepicker` |
| Scheduled tasks will run based on this calendar. | وظایف برنامه ریزی شده بر اساس این تقویم اجرا می‌شود | `pages.settings.datepickerDescription` |
| Expiration Date Notification | آستانه زمان باقی مانده | `pages.settings.expireTimeDiff` |
| Get notified about expiration date when reaching this threshold. (unit: day) | (فاصله زمانی هشدار تا رسیدن به زمان انقضا. (واحد: روز | `pages.settings.expireTimeDiffDesc` |
| External Traffic | ترافیک خارجی | `pages.settings.externalTraffic` |
| External Traffic Inform | اطلاع رسانی خارجی مصرف ترافیک | `pages.settings.externalTrafficInformEnable` |
| Inform external API on every traffic update. | مصرف ترافیک به سرویس خارجی ارسال می شود | `pages.settings.externalTrafficInformEnableDesc` |
| External Traffic Inform URI | لینک اطلاع رسانی خارجی مصرف ترافیک | `pages.settings.externalTrafficInformURI` |
| Traffic updates are sent to this URI. | ترافیک های مصرفی به این لینک هم ارسال می شود | `pages.settings.externalTrafficInformURIDesc` |
| Language | زبان | `pages.settings.language` |
| Notifications | اعلان‌ها | `pages.settings.notifications` |
| Pagination Size | اندازه صفحه بندی جدول | `pages.settings.pageSize` |
| Define page size for inbounds table. (0 = disable) | (اندازه صفحه برای جدول ورودی‌ها.(0 = غیرفعال | `pages.settings.pageSizeDesc` |
| Listen Domain | نام دامنه | `pages.settings.panelListeningDomain` |
| The domain name for the web panel. (leave blank to listen on all domains and IPs) | آدرس دامنه برای وب پنل. برای گوش دادن به‌تمام دامنه‌ها و آی‌پی‌ها خالی‌بگذارید | `pages.settings.panelListeningDomainDesc` |
| Listen IP | آدرس آی‌پی | `pages.settings.panelListeningIP` |
| The IP address for the web panel. (leave blank to listen on all IPs) | آدرس آی‌پی برای وب پنل. برای گوش‌دادن به‌تمام آی‌پی‌ها خالی‌بگذارید | `pages.settings.panelListeningIPDesc` |
| Listen Port | پورت | `pages.settings.panelPort` |
| The port number for the web panel. (must be an unused port) | شماره پورت برای وب پنل. باید پورت استفاده نشده‌باشد | `pages.settings.panelPortDesc` |
| URI Path | URI مسیر | `pages.settings.panelUrlPath` |
| The URI path for the web panel. (begins with ‘/‘ and concludes with ‘/‘) | برای وب پنل. با '/' شروع‌ و با '/' خاتمه‌ می‌یابد URI مسیر | `pages.settings.panelUrlPathDesc` |
| Private Key Path | مسیر کلید خصوصی | `pages.settings.privateKeyPath` |
| The private key file path for the web panel. (begins with ‘/‘) | مسیر فایل کلیدخصوصی برای وب پنل. با '/' شروع‌می‌شود | `pages.settings.privateKeyPathDesc` |
| Public Key Path | مسیر کلید عمومی | `pages.settings.publicKeyPath` |
| The public key file path for the web panel. (begins with ‘/‘) | مسیر فایل کلیدعمومی برای وب پنل. با '/' شروع‌می‌شود | `pages.settings.publicKeyPathDesc` |
| Remark Model & Separation Character | نام‌کانفیگ و جداکننده | `pages.settings.remarkModel` |
| Sample Remark | نمونه‌نام | `pages.settings.sampleRemark` |
| Session Duration | بیشینه زمان جلسه وب | `pages.settings.sessionMaxAge` |
| The duration for which you can stay logged in. (unit: minute) | (بیشینه زمانی که می‌توانید لاگین بمانید. (واحد: دقیقه | `pages.settings.sessionMaxAgeDesc` |
| Time Zone | منطقه زمانی | `pages.settings.timeZone` |
| Scheduled tasks will run based on this time zone. | وظایف برنامه ریزی شده بر اساس این منطقه‌زمانی اجرا می‌شود | `pages.settings.timeZoneDesc` |
| Traffic Cap Notification | آستانه ترافیک باقی مانده | `pages.settings.trafficDiff` |
| Get notified about traffic cap when reaching this threshold. (unit: GB) | (فاصله زمانی هشدار تا رسیدن به اتمام ترافیک. (واحد: گیگابایت | `pages.settings.trafficDiffDesc` |
| General | استراتژی‌ کلی | `pages.xray.generalConfigs` |
| Password | رمزعبور | `password` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `allSetting.brandName`
- `allSetting.expireDiff`
- `allSetting.externalTrafficInformEnable`
- `allSetting.externalTrafficInformURI`
- `allSetting.ldapAutoCreate`
- `allSetting.ldapAutoDelete`
- `allSetting.ldapBaseDN`
- `allSetting.ldapBindDN`
- `allSetting.ldapDefaultExpiryDays`
- `allSetting.ldapDefaultLimitIP`
- `allSetting.ldapDefaultTotalGB`
- `allSetting.ldapEnable`
- `allSetting.ldapFlagField`
- `allSetting.ldapHost`
- `allSetting.ldapInvertFlag`
- `allSetting.ldapPassword`
- `allSetting.ldapPort`
- `allSetting.ldapSyncCron`
- `allSetting.ldapTruthyValues`
- `allSetting.ldapUseTLS`
- `allSetting.ldapUserAttr`
- `allSetting.ldapUserFilter`
- `allSetting.ldapVlessField`
- `allSetting.pageSize`
- `allSetting.sessionMaxAge`
- `allSetting.timeLocation`
- `allSetting.trafficDiff`
- `allSetting.webBasePath`
- `allSetting.webCertFile`
- `allSetting.webDomain`
- `allSetting.webKeyFile`
- `allSetting.webListen`
- `allSetting.webPort`
- `datepicker`
- `lang`
- `ldapInboundTagList`
- `remarkModel`
- `remarkSeparator`

</details>

<a id="template-110"></a>
## settings/panel/security.html

[Source template](../web/html/settings/panel/security.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Confirm | تایید | `confirm` |
| Current Password | رمز‌عبور فعلی | `pages.settings.currentPassword` |
| New Password | رمزعبور جدید | `pages.settings.newPassword` |
| New Username | نام‌کاربری جدید | `pages.settings.newUsername` |
| Current Username | نام‌کاربری فعلی | `pages.settings.oldUsername` |
| Admin credentials | اعتبارنامه‌های ادمین | `pages.settings.security.admin` |
| Two-factor authentication | احراز هویت دو مرحله‌ای | `pages.settings.security.twoFactor` |
| Enable 2FA | فعال‌سازی 2FA | `pages.settings.security.twoFactorEnable` |
| Adds an additional layer of authentication to provide more security. | یک لایه اضافی امنیتی برای احراز هویت فراهم می‌کند. | `pages.settings.security.twoFactorEnableDesc` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `user.newPassword`
- `user.newUsername`
- `user.oldPassword`
- `user.oldUsername`

</details>

<a id="template-111"></a>
## settings/panel/service.html

[Source template](../web/html/settings/panel/service.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Running | در حال اجرا | `pages.core.stateRunning` |
| Stopped | متوقف | `pages.core.stateStopped` |
| Apply | اعمال | `pages.settings.service.apply` |
| Auto-refresh | تازه‌سازی خودکار | `pages.settings.service.autoRefresh` |
| Start on boot | اجرا هنگام بوت | `pages.settings.service.enable` |
| Enable the service so the panel starts automatically after a reboot. | سرویس را فعال کنید تا پنل پس از ریبوت خودکار اجرا شود. | `pages.settings.service.enableDesc` |
| installed | نصب‌شده | `pages.settings.service.installed` |
| Service status | وضعیت سرویس | `pages.settings.service.liveLog` |
| Live output of systemctl status and the unit's journal. | خروجی زنده systemctl status و گزارش سرویس | `pages.settings.service.liveLogDesc` |
| Load default | بارگذاری پیش‌فرض | `pages.settings.service.loadDefault` |
| Service name | نام سرویس | `pages.settings.service.name` |
| The systemd unit name for the panel (without .service). Default: vpn-ui. | نام واحد systemd پنل بدون پسوند .service؛ پیش‌فرض vpn-ui است. | `pages.settings.service.nameDesc` |
| No status yet. | هنوز وضعیتی موجود نیست. | `pages.settings.service.noLog` |
| This host doesn't have systemctl (not a systemd system), so the service can't be managed here. | این سرور systemctl ندارد؛ مدیریت سرویس از این بخش ممکن نیست. | `pages.settings.service.noSystemd` |
| on boot | هنگام بوت | `pages.settings.service.onBoot` |
| Run now | اجرا اکنون | `pages.settings.service.start` |
| Start the service immediately. If the panel is currently running manually on the same port, stop that instance first (or reboot) so the service can take over. | سرویس را اکنون اجرا کنید. اگر پنل دستی روی همین پورت در حال اجراست، ابتدا آن را متوقف کنید یا سرور را ریبوت کنید. | `pages.settings.service.startDesc` |
| Status | وضعیت | `pages.settings.service.status` |
| Current state of the unit. | وضعیت فعلی سرویس | `pages.settings.service.statusDesc` |
| Service unit file | فایل واحد سرویس | `pages.settings.service.unit` |
| The systemd unit written to /etc/systemd/system/&lt;name&gt;.service. Edit if you need custom options, then Apply. | فایل سرویس در /etc/systemd/system/&lt;name&gt;.service قرار می‌گیرد. پس از تغییر گزینه‌ها، اعمال را بزنید. | `pages.settings.service.unitDesc` |
| Systemd Service | سرویس systemd | `pages.settings.serviceSettings` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `serviceLogAuto`
- `serviceState.active`
- `serviceState.enabled`
- `serviceState.name`
- `serviceState.unit`

</details>

<a id="template-112"></a>
## settings/panel/ssl.html

[Source template](../web/html/settings/panel/ssl.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Cancel | انصراف | `cancel` |
| These services read their certificate only when they start, so restarting is the only way they can pick up a new one. Left off, they keep serving the old certificate until they next restart on their own. | این سرویس‌ها گواهی را فقط هنگام شروع می‌خوانند، پس گواهی جدید را تنها با راه‌اندازی مجدد برمی‌دارند. اگر خاموش بماند، تا راه‌اندازی مجدد بعدیِ خودشان همان گواهی قبلی را ارائه می‌دهند. | `pages.settings.ssl.applyDisruptiveDesc` |
| Before you spend an attempt | پیش از مصرف یک تلاش | `pages.settings.ssl.beforeYouSpend` |
| Cloudflare API token | توکن API کلادفلر | `pages.settings.ssl.cfToken` |
| Needs Zone:DNS:Edit on this zone plus Zone:Zone:Read. It is passed to acme.sh through the environment, is never stored in a setting, and is never sent back to this page. | به دسترسی Zone:DNS:Edit روی همین زون و Zone:Zone:Read نیاز دارد. این توکن از راه متغیرهای محیطی به acme.sh داده می‌شود، در تنظیمات ذخیره نمی‌شود و هرگز به این صفحه برنمی‌گردد. | `pages.settings.ssl.cfTokenDesc` |
| (leaf only, no issuer) | (فقط گواهی اصلی، بدون صادرکننده) | `pages.settings.ssl.chainLeafOnly` |
| Auto renew | تمدید خودکار | `pages.settings.ssl.colAutoRenew` |
| Issued by | صادرکننده | `pages.settings.ssl.colIssuer` |
| Life left | زمان باقی‌مانده | `pages.settings.ssl.colLife` |
| Name | نام | `pages.settings.ssl.colName` |
| Nickname | نام دلخواه | `pages.settings.ssl.colNickname` |
| Copy | کپی | `pages.settings.ssl.copyLog` |
| Delete this certificate | حذف این گواهی | `pages.settings.ssl.deleteProfile` |
| Managed outside this panel | مدیریت خارج از پنل | `pages.settings.ssl.externalCertificate` |
| Get SSL | دریافت SSL | `pages.settings.ssl.getCert` |
| Type the address people use to reach this server. We work out how to prove it is yours, and say so before contacting Let's Encrypt. | نشانی‌ای را که کاربران با آن به این سرور می‌رسند بنویسید. ما خودمان روش اثبات مالکیت را تعیین می‌کنیم و پیش از تماس با Let's Encrypt آن را می‌گوییم. | `pages.settings.ssl.getCertNote` |
| Default | پیش‌فرض | `pages.settings.ssl.keyDefault` |
| What kind of key the next certificate carries. It is fixed when the certificate is issued and cannot be changed afterwards without getting a new one. | گواهی بعدی چه نوع کلیدی داشته باشد. این نوع هنگام صدور گواهی تعیین می‌شود و پس از آن جز با گرفتن گواهی تازه قابل تغییر نیست. | `pages.settings.ssl.keyIntro` |
| The private key does not match | کلید خصوصی با این گواهی هم‌خوانی ندارد | `pages.settings.ssl.keyMismatch` |
| A renewal keeps whatever the certificate was issued with, so this only affects new certificates. | تمدید همان چیزی را که گواهی با آن صادر شده نگه می‌دارد، پس این گزینه فقط روی گواهی‌های تازه اثر دارد. | `pages.settings.ssl.keyRenewNote` |
| Your own label for this certificate. It is shown beside the names the certificate covers, never instead of them. | برچسب خودتان برای این گواهی. کنار نام‌هایی که گواهی می‌پوشاند نشان داده می‌شود و هرگز جای آن‌ها را نمی‌گیرد. | `pages.settings.ssl.nicknameDesc` |
| This server is reached over plain HTTP, so browsers warn about it. Type the address people use to reach it and we will get a free certificate from Let's Encrypt. | این سرور با HTTP ساده در دسترس است، بنابراین مرورگرها هشدار می‌دهند. نشانی‌ای را که کاربران با آن به سرور می‌رسند بنویسید تا گواهی رایگان از Let's Encrypt بگیریم. | `pages.settings.ssl.noneDesc` |
| No certificate yet | هنوز گواهی ندارید | `pages.settings.ssl.noneTitle` |
| Renew | تمدید | `pages.settings.ssl.renew` |
| Self-signed | خودامضا | `pages.settings.ssl.selfSigned` |
| Staging certificate, trusted by nothing | گواهی آزمایشی (staging) که هیچ کلاینتی به آن اعتماد نمی‌کند | `pages.settings.ssl.stagingTag` |
| Panel | پنل | `pages.settings.ssl.tagPanel` |
| Subscription | اشتراک | `pages.settings.ssl.tagSub` |
| It covers one level only: app.example.com is covered, api.app.example.com is not. | فقط یک سطح را می‌پوشاند: app.example.com پوشش داده می‌شود، اما api.app.example.com نه. | `pages.settings.ssl.wildcardDepth` |
| A wildcard can only be proved through a DNS record, so it needs a Cloudflare API token. There is no way to do it over port 80. | وایلدکارت را تنها می‌توان با یک رکورد DNS اثبات کرد، پس به توکن API Cloudflare نیاز دارد. هیچ راهی برای انجام آن روی port 80 نیست. | `pages.settings.ssl.wildcardDns` |
| About wildcard certificates | دربارهٔ گواهی‌های وایلدکارت (wildcard) | `pages.settings.ssl.wildcardTitle` |
| The token needs Zone:DNS:Edit on this zone plus Zone:Zone:Read, and the zone has to be active in Cloudflare, meaning its nameservers point there. | توکن به دسترسی Zone:DNS:Edit روی همین زون و Zone:Zone:Read نیاز دارد، و زون باید در Cloudflare فعال باشد، یعنی نیم‌سرورهایش به آنجا اشاره کنند. | `pages.settings.ssl.wildcardToken` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `ssl.keyOpen`
- `ssl.logOpen`
- `ssl.modal.applyDisruptive`
- `ssl.modal.token`
- `ssl.modal.visible`
- `ssl.newNames`
- `ssl.nick.open`
- `ssl.nick.value`

</details>

<a id="template-113"></a>
## settings/panel/subscription/general.html

[Source template](../web/html/settings/panel/subscription/general.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Clash / Mihomo Subscription | اشتراک Clash / Mihomo | `pages.interface.clashMihomoSubscription` |
| Enable direct Clash and Mihomo YAML subscriptions. | اشتراک مستقیم Clash و Mihomo YAML را فعال کنید. | `pages.interface.enableDirectClashAndMihomoYAMLSubscriptions` |
| JSON Subscription | اشتراک JSON | `pages.interface.jsonSubscription` |
| Certificaties | گواهی‌ها | `pages.settings.certs` |
| Information | اطلاعات | `pages.settings.information` |
| Intervals | فواصل | `pages.settings.intervals` |
| Announce | اعلان | `pages.settings.subAnnounce` |
| The text of the announce displayed in the VPN client | متن اعلانی که در کلاینت VPN نمایش داده می‌شود | `pages.settings.subAnnounceDesc` |
| Public Key Path | مسیر کلید عمومی | `pages.settings.subCertPath` |
| The public key file path for the subscription service. (begins with ‘/‘) | مسیر فایل کلیدعمومی برای سرویس سابیکریپشن. با '/' شروع‌می‌شود | `pages.settings.subCertPathDesc` |
| Listen Domain | نام دامنه | `pages.settings.subDomain` |
| The domain name for the subscription service. (leave blank to listen on all domains and IPs) | آدرس دامنه برای سرویس سابسکریپشن. برای گوش دادن به تمام دامنه‌ها و آی‌پی‌ها خالی‌بگذارید‌ | `pages.settings.subDomainDesc` |
| Subscription Service | فعال‌سازی سرویس سابسکریپشن | `pages.settings.subEnable` |
| Enable/Disable the subscription service. | سرویس سابسکریپشن‌ را فعال‌می‌کند | `pages.settings.subEnableDesc` |
| Enable routing | فعال‌سازی مسیریابی | `pages.settings.subEnableRouting` |
| Global setting to enable routing in the VPN client. (Only for Happ) | تنظیمات سراسری برای فعال‌سازی مسیریابی در کلاینت VPN. (فقط برای Happ) | `pages.settings.subEnableRoutingDesc` |
| Encode | کدگذاری | `pages.settings.subEncrypt` |
| The returned content of subscription service will be Base64 encoded. | کدگذاری خواهدشد Base64 محتوای برگشتی سرویس سابسکریپشن برپایه | `pages.settings.subEncryptDesc` |
| Enable/Disable the JSON subscription endpoint independently. | فعال/غیرفعال‌سازی مستقل نقطه دسترسی سابسکریپشن JSON. | `pages.settings.subJsonEnable` |
| Private Key Path | مسیر کلید خصوصی | `pages.settings.subKeyPath` |
| The private key file path for the subscription service. (begins with ‘/‘) | مسیر فایل کلیدخصوصی برای سرویس سابسکریپشن. با '/' شروع‌می‌شود | `pages.settings.subKeyPathDesc` |
| Listen IP | آدرس آی‌پی | `pages.settings.subListen` |
| The IP address for the subscription service. (leave blank to listen on all IPs) | آدرس آی‌پی برای سرویس سابسکریپشن. برای گوش دادن به‌تمام آی‌پی‌ها خالی‌بگذارید | `pages.settings.subListenDesc` |
| URI Path | URI مسیر | `pages.settings.subPath` |
| The URI path for the subscription service. (begins with ‘/‘ and concludes with ‘/‘) | برای سرویس سابسکریپشن. با '/' شروع‌ و با '/' خاتمه‌ می‌یابد URI مسیر | `pages.settings.subPathDesc` |
| Listen Port | پورت | `pages.settings.subPort` |
| The port number for the subscription service. (must be an unused port) | شماره پورت برای سرویس سابسکریپشن. باید پورت استفاده نشده‌باشد | `pages.settings.subPortDesc` |
| Profile URL | آدرس پروفایل | `pages.settings.subProfileUrl` |
| A link to your website displayed in the VPN client | لینک وب‌سایت شما که در کلاینت VPN نمایش داده می‌شود | `pages.settings.subProfileUrlDesc` |
| Routing rules | قوانین مسیریابی | `pages.settings.subRoutingRules` |
| Global routing rules for the VPN client. (Only for Happ) | قوانین مسیریابی سراسری برای کلاینت VPN. (فقط برای Happ) | `pages.settings.subRoutingRulesDesc` |
| Show Usage Info | نمایش اطلاعات مصرف | `pages.settings.subShowInfo` |
| The remaining traffic and date will be displayed in the client apps. | ترافیک و زمان باقی‌مانده را در برنامه‌های کاربری نمایش می‌دهد | `pages.settings.subShowInfoDesc` |
| Support URL | آدرس پشتیبانی | `pages.settings.subSupportUrl` |
| Technical support link shown in the VPN client | لینک پشتیبانی فنی که در کلاینت VPN نمایش داده می‌شود | `pages.settings.subSupportUrlDesc` |
| Subscription Title | عنوان اشتراک | `pages.settings.subTitle` |
| Title shown in VPN client | عنوان نمایش داده شده در کلاینت VPN | `pages.settings.subTitleDesc` |
| Reverse Proxy URI | پروکسی معکوس URI مسیر | `pages.settings.subURI` |
| The URI path of the subscription URL for use behind proxies. | سابسکریپشن را برای استفاده در پشت پراکسی‌ها تغییر می‌دهد URI مسیر | `pages.settings.subURIDesc` |
| Update Intervals | فاصله بروزرسانی‌ سابسکریپشن | `pages.settings.subUpdates` |
| The update intervals of the subscription URL in the client apps. (unit: hour) | (فاصله مابین بروزرسانی در برنامه‌های کاربری. (واحد: ساعت | `pages.settings.subUpdatesDesc` |
| Advanced | پیشرفته | `pages.xray.advancedTemplate` |
| Basics | پایه | `pages.xray.basicTemplate` |
| General | استراتژی‌ کلی | `pages.xray.generalConfigs` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `allSetting.subAnnounce`
- `allSetting.subCertFile`
- `allSetting.subClashEnable`
- `allSetting.subDomain`
- `allSetting.subEnable`
- `allSetting.subEnableRouting`
- `allSetting.subEncrypt`
- `allSetting.subJsonEnable`
- `allSetting.subKeyFile`
- `allSetting.subListen`
- `allSetting.subPath`
- `allSetting.subPort`
- `allSetting.subProfileUrl`
- `allSetting.subRoutingRules`
- `allSetting.subShowInfo`
- `allSetting.subSupportUrl`
- `allSetting.subTitle`
- `allSetting.subURI`
- `allSetting.subUpdates`

</details>

<a id="template-114"></a>
## settings/panel/subscription/json.html

[Source template](../web/html/settings/panel/subscription/json.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Type | نوع | `pages.inboundForm.type` |
| Interval | فاصله | `pages.inbounds.autoRefreshInterval` |
| Add Noise | نویز را اضافه کنید | `pages.interface.addNoise` |
| Concurrency | همزمانی | `pages.interface.concurrency` |
| Delay (ms) | تاخیر (ms) | `pages.interface.delayMs` |
| Length | طول | `pages.interface.length` |
| Noises | صداها | `pages.interface.noises` |
| Packet | بسته | `pages.interface.packet` |
| Packets | بسته ها | `pages.interface.packets` |
| Remove | حذف کنید | `pages.interface.remove` |
| xudp Concurrency | xudp همزمانی | `pages.interface.xudpConcurrency` |
| Direct Connection | اتصال مستقیم | `pages.settings.direct` |
| Directly establishes connections with domains or IP ranges of a specific country. | به طور مستقیم با دامنه ها یا محدوده آی‌پی یک کشور خاص ارتباط برقرار می کند | `pages.settings.directDesc` |
| Fragmentation | فرگمنت | `pages.settings.fragment` |
| Enable fragmentation for TLS hello packet. | فعال کردن فرگمنت برای بسته‌ی نخست تی‌ال‌اس | `pages.settings.fragmentDesc` |
| Fragmentation Settings | تنظیمات فرگمنت | `pages.settings.fragmentSett` |
| Mux | ماکس | `pages.settings.mux` |
| Transmit multiple independent data streams within an established data stream. | چندین جریان داده مستقل را در یک جریان داده ثابت منتقل می کند | `pages.settings.muxDesc` |
| Mux Settings | تنظیمات ماکس | `pages.settings.muxSett` |
| Enable Noises. | فعال کردن Noises. | `pages.settings.noisesDesc` |
| URI Path | URI مسیر | `pages.settings.subPath` |
| The URI path for the subscription service. (begins with ‘/‘ and concludes with ‘/‘) | برای سرویس سابسکریپشن. با '/' شروع‌ و با '/' خاتمه‌ می‌یابد URI مسیر | `pages.settings.subPathDesc` |
| Reverse Proxy URI | پروکسی معکوس URI مسیر | `pages.settings.subURI` |
| The URI path of the subscription URL for use behind proxies. | سابسکریپشن را برای استفاده در پشت پراکسی‌ها تغییر می‌دهد URI مسیر | `pages.settings.subURIDesc` |
| Direct Domains | دامنه‌های مستقیم | `pages.xray.directdomains` |
| Direct IPs | آی‌پی‌های مستقیم | `pages.xray.directips` |
| General | استراتژی‌ کلی | `pages.xray.generalConfigs` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `allSetting.subClashPath`
- `allSetting.subClashURI`
- `allSetting.subJsonPath`
- `allSetting.subJsonURI`
- `directDomains`
- `directIPs`
- `enableDirect`
- `enableMux`
- `fragment`
- `fragmentInterval`
- `fragmentLength`
- `fragmentMaxSplit`
- `fragmentPackets`
- `muxConcurrency`
- `muxXudpConcurrency`
- `muxXudpProxyUDP443`
- `noises`

</details>

<a id="template-115"></a>
## settings/panel/subscription/subpage.html

[Source template](../web/html/settings/panel/subscription/subpage.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Copy | کپی | `copy` |
| Reduced speed active | سرعت کاهش‌یافته فعال است | `fairUse.active` |
| Download after threshold | دانلود بعد از آستانه | `fairUse.download` |
| Threshold not reached | مصرف هنوز به آستانه نرسیده است | `fairUse.inactive` |
| Traffic threshold | آستانه مصرف | `fairUse.threshold` |
| Fair use | مصرف منصفانه | `fairUse.title` |
| Upload after threshold | آپلود بعد از آستانه | `fairUse.upload` |
| Host | آدرس | `host` |
| Last Online | آخرین فعالیت | `lastOnline` |
| Panel Settings | تنظیمات پنل | `menu.settings` |
| Subscription app downloads | دانلود برنامه‌های اشتراک | `pages.activity.apps` |
| Credentials | اطلاعات احراز هویت | `pages.activity.credentials` |
| Native VPN connection details | مشخصات اتصال پروتکل‌های VPN | `pages.activity.nativeVPN` |
| Automatic renewal | تمدید خودکار | `pages.clients.autoRenew` |
| Automatic renewal limit | سقف دفعات تمدید خودکار | `pages.clients.autoRenewLimit` |
| Renewals used | دفعات تمدید انجام‌شده | `pages.clients.autoRenewUsed` |
| Package duration (days) | مدت بسته (روز) | `pages.clients.renewDays` |
| Port | پورت | `pages.inbounds.port` |
| Language | زبان | `pages.settings.language` |
| Subscription | سابسکریپشن | `pages.settings.subSettings` |
| Password | رمزعبور | `password` |
| Remained | باقی‌مانده | `remained` |
| Active | فعال | `subscription.active` |
| Config files | فایل‌های تنظیمات | `subscription.configFiles` |
| Downloaded | دانلود | `subscription.downloaded` |
| Expiry | تاریخ پایان | `subscription.expiry` |
| Inactive | غیرفعال | `subscription.inactive` |
| No expiry | بدون انقضا | `subscription.noExpiry` |
| Status | وضعیت | `subscription.status` |
| Subscription ID | شناسه اشتراک | `subscription.subId` |
| Subscription info | اطلاعات سابسکریپشن | `subscription.title` |
| Total quota | حجم کلی | `subscription.totalQuota` |
| Unlimited | نامحدود | `subscription.unlimited` |
| Uploaded | آپلود | `subscription.uploaded` |
| Usage | استفاده | `usage` |
| Username | نام‌کاربری | `username` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `lang`

</details>

<a id="template-116"></a>
## settings/panel/telegram.html

[Source template](../web/html/settings/panel/telegram.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Message delivery reports | گزارش ارسال پیام | `pages.accountSecurity.telegramDeliveryReports` |
| Generate Telegram link | ساخت لینک اتصال تلگرام | `pages.accountSecurity.telegramGenerateLink` |
| Send bulk messages | ارسال پیام گروهی | `pages.accountSecurity.telegramSendGroup` |
| Send individual messages | ارسال پیام تکی | `pages.accountSecurity.telegramSendSingle` |
| Permissions | دسترسی‌ها | `pages.admins.permissions` |
| Notifications | اعلان‌ها | `pages.settings.notifications` |
| Proxy and Server | پراکسی و سرور | `pages.settings.proxyAndServer` |
| Telegram API Server | سرور API تلگرام | `pages.settings.telegramAPIServer` |
| The Telegram API server to use. Leave blank to use the default server. | API سرور تلگرام برای اتصال را تغییر میدهد. برای استفاده از سرور پیش فرض خالی بگذارید | `pages.settings.telegramAPIServerDesc` |
| Enable Telegram Bot | فعال‌سازی ربات تلگرام | `pages.settings.telegramBotEnable` |
| Enables the Telegram bot. | ربات تلگرام را فعال می‌کند | `pages.settings.telegramBotEnableDesc` |
| Telegram Bot Language | زبان ربات تلگرام | `pages.settings.telegramBotLanguage` |
| Admin Chat ID | آی‌دی چت مدیر | `pages.settings.telegramChatId` |
| The Telegram Admin Chat ID(s). (comma-separated)(get it here @userinfobot) or (use '/id' command in the bot) | دریافت ‌کنید ('/id'یا (دستور (@userinfobot) آی‌دی(های) چت تلگرام مدیر، از | `pages.settings.telegramChatIdDesc` |
| Report and backup schedule | زمان‌بندی گزارش و بکاپ | `pages.settings.telegramNotifyTime` |
| When to send periodic reports and enabled automatic backups. Presets use the panel time zone. | زمان ارسال گزارش دوره‌ای و بکاپ خودکار فعال. زمان‌های انتخابی بر اساس منطقهٔ زمانی پنل هستند. | `pages.settings.telegramNotifyTimeDesc` |
| Xray outbound | اوت‌باند ایکس‌ری | `pages.settings.telegramOutbound` |
| SOCKS Proxy | SOCKS پراکسی | `pages.settings.telegramProxy` |
| Connect to Telegram through a SOCKS5 proxy or a selected Xray outbound. Restart the panel after saving. | برای اتصال به تلگرام از پروکسی SOCKS5 یا اوت‌باند انتخابی ایکس‌ری استفاده کنید. پس از ذخیره، پنل را راه‌اندازی مجدد کنید. | `pages.settings.telegramProxyDesc` |
| Advanced crontab | زمان‌بندی پیشرفتهٔ Cron | `pages.settings.telegramScheduleAdvanced` |
| Daily at midnight | هر روز ساعت ۰۰:۰۰ | `pages.settings.telegramScheduleDaily` |
| Set a daily time (panel time zone) | انتخاب ساعت روزانه (منطقهٔ زمانی پنل) | `pages.settings.telegramScheduleDailyTime` |
| Every hour | هر ساعت | `pages.settings.telegramScheduleHourly` |
| Monthly on day 1 at midnight | روز اول هر ماه ساعت ۰۰:۰۰ | `pages.settings.telegramScheduleMonthly` |
| Every 6 hours | هر ۶ ساعت | `pages.settings.telegramScheduleSixHours` |
| Every 12 hours | هر ۱۲ ساعت | `pages.settings.telegramScheduleTwelveHours` |
| Weekly on Sunday at midnight | هر هفته یکشنبه ساعت ۰۰:۰۰ | `pages.settings.telegramScheduleWeekly` |
| Telegram Token | توکن تلگرام | `pages.settings.telegramToken` |
| The Telegram bot token obtained from '@BotFather'. | دریافت کنید @botfather توکن را می‌توانید از | `pages.settings.telegramTokenDesc` |
| Brand Advertisement | معرفی و تبلیغات برند | `pages.settings.tgBrandAdvertisement` |
| Brand Name | نام برند ربات | `pages.settings.tgBrandName` |
| Remaining validity warning (days) | هشدار اعتبار باقی‌مانده (روز) | `pages.settings.tgExpiryWarningDays` |
| Database Backup | پشتیبان‌گیری از دیتابیس | `pages.settings.tgNotifyBackup` |
| Send a database backup file with a report. | فایل پشتیبان‌دیتابیس را به‌همراه گزارش ارسال می‌کند | `pages.settings.tgNotifyBackupDesc` |
| CPU Load Notification | آستانه هشدار بار پردازنده | `pages.settings.tgNotifyCpu` |
| Get notified if CPU load exceeds this threshold. (unit: %) | (اگر بار روی پردازنده ازاین آستانه فراتر رفت، برای شما پیام ارسال می‌شود. (واحد: درصد | `pages.settings.tgNotifyCpuDesc` |
| Login Notification | اعلان ورود | `pages.settings.tgNotifyLogin` |
| Get notified about the username, IP address, and time whenever someone attempts to log into your web panel. | نام‌کاربری، آدرس آی‌پی، و زمان ورود، فردی که سعی می‌کند وارد پنل شود را نمایش می‌دهد | `pages.settings.tgNotifyLoginDesc` |
| Remaining volume warning (GB) | هشدار حجم باقی‌مانده (گیگابایت) | `pages.settings.tgQuotaWarningGB` |
| Contact support | شناسه پشتیبانی | `pages.settings.tgSupportUsername` |
| Telegram username customers should contact. Leave empty to hide it from messages. | نام کاربری حساب یا تیمی که مشتری باید در تلگرام با آن تماس بگیرد. اگر خالی باشد، این بخش در پیام نمایش داده نمی‌شود. | `pages.settings.tgSupportUsernameDesc` |
| General | استراتژی‌ کلی | `pages.xray.generalConfigs` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `allSetting.tgBotAPIServer`
- `allSetting.tgBotBackup`
- `allSetting.tgBotChatId`
- `allSetting.tgBotEnable`
- `allSetting.tgBotLoginNotify`
- `allSetting.tgBotProxy`
- `allSetting.tgBotToken`
- `allSetting.tgBrandAdvertisement`
- `allSetting.tgBrandName`
- `allSetting.tgCpu`
- `allSetting.tgExpiryWarningDays`
- `allSetting.tgLang`
- `allSetting.tgQuotaWarningGB`
- `allSetting.tgRunTime`
- `allSetting.tgSupportUsername`
- `telegramFeatureDialog.selected`
- `telegramFeatureDialog.userId`
- `telegramFeatureDialog.visible`

</details>

<a id="template-117"></a>
## settings/xray/advanced.html

[Source template](../web/html/settings/xray/advanced.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Inbounds | ورودی‌ها | `pages.xray.Inbounds` |
| Outbounds | خروجی‌ها | `pages.xray.Outbounds` |
| Routing Rules | قوانین مسیریابی | `pages.xray.Routings` |
| Advanced Xray Configuration Template | ‌پیکربندی پیشرفته الگو ایکس‌ری | `pages.xray.Template` |
| The final Xray config file will be generated based on this template. | فایل پیکربندی نهایی ایکس‌ری بر اساس این الگو ایجاد می‌شود | `pages.xray.TemplateDesc` |
| All | کامل | `pages.xray.completeTemplate` |
| Final node configuration | کانفیگ نهایی نود | `pages.xray.generatedConfig` |
| Read-only runtime configuration, including the node’s inbounds. Edit settings using the template and inbound forms. | کانفیگ زمان اجرا، شامل اینباندهای نود، فقط برای مشاهده است. تنظیمات را از قالب و فرم اینباند ویرایش کنید. | `pages.xray.generatedConfigHint` |
| The runtime file is unavailable or exceeds the display limit. Update the node agent and refresh after Xray starts. | فایل زمان اجرا موجود نیست یا از محدودیت نمایش بزرگ‌تر است. عامل نود را آپدیت کنید و پس از شروع Xray صفحه را تازه کنید. | `pages.xray.generatedConfigUnavailable` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `advSettings`

</details>

<a id="template-118"></a>
## settings/xray/balancers.html

[Source template](../web/html/settings/xray/balancers.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Confirm | تایید | `confirm` |
| Delete | حذف | `delete` |
| Edit | ویرایش | `edit` |
| No added balancers. | هیچ بالانسر اضافه نشده است. | `emptyBalancersDesc` |
| Burst Observatory | رصدخانه انفجاری | `pages.interface.burstObservatory` |
| Least Load | کمترین بار | `pages.interface.leastLoad` |
| Least Ping | حداقل پینگ | `pages.interface.leastPing` |
| Observatory | رصدخانه | `pages.interface.observatory` |
| Random | تصادفی | `pages.interface.random` |
| Round Robin | راند رابین | `pages.interface.roundRobin` |
| Add Balancer | افزودن بالانسر | `pages.xray.balancer.addBalancer` |
| Failover | جابه‌جایی خودکار | `pages.xray.balancer.failover` |
| Gateway failover | جابه‌جایی گیت‌وی | `pages.xray.balancer.gateway` |
| Reset | ریست | `reset` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `obsSettings`

</details>

<a id="template-119"></a>
## settings/xray/basics.html

[Source template](../web/html/settings/xray/basics.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Empty | خالی | `pages.interface.empty` |
| Reset to Default | برگشت به پیش‌فرض | `pages.settings.resetDefaultConfig` |
| Freedom Protocol Strategy | Freedom استراتژی پروتکل | `pages.xray.FreedomStrategy` |
| Set the output strategy for the network in the Freedom Protocol. | تعیین می‌کند Freedom استراتژی خروجی شبکه را برای پروتکل | `pages.xray.FreedomStrategyDesc` |
| Overall Routing Strategy | استراتژی کلی مسیریابی | `pages.xray.RoutingStrategy` |
| Set the overall traffic routing strategy for resolving all requests. | استراتژی کلی مسیریابی برای حل تمام درخواست‌ها را تعیین می‌کند | `pages.xray.RoutingStrategyDesc` |
| Block BitTorrent Protocol | مسدودسازی پروتکل بیت‌تورنت | `pages.xray.Torrent` |
| Access Log | مسیر گزارش | `pages.xray.accessLog` |
| The file path for the access log. The special value 'none' disabled access logs | مسیر فایل برای گزارش دسترسی. مقدار ویژه «هیچ» گزارش‌های دسترسی را غیرفعال میکند. | `pages.xray.accessLogDesc` |
| Basic Routing | مسیریابی پایه | `pages.xray.basicRouting` |
| These options will block traffic based on specific requested protocols and websites. | این گزینه‌ها ترافیک را بر اساس پروتکل‌های درخواستی خاص، و وب سایت‌ها مسدود می‌کند | `pages.xray.blockConfigsDesc` |
| These options will block traffic based on the specific requested country. | این گزینه‌ها ترافیک را بر اساس کشور درخواست‌شده خاص مسدود می‌کنند. | `pages.xray.blockConnectionsConfigsDesc` |
| Block Domains | مسدود کردن دامنه‌ها | `pages.xray.blockdomains` |
| Block IPs | مسدود کردن آی‌پی‌ها | `pages.xray.blockips` |
| A direct connection ensures that specific traffic is not routed through another server. | یک اتصال مستقیم تضمین می‌کند که ترافیک خاص از طریق سرور دیگری مسیریابی نشود. | `pages.xray.directConnectionsConfigsDesc` |
| Direct Domains | دامنه‌های مستقیم | `pages.xray.directdomains` |
| Direct IPs | آی‌پی‌های مستقیم | `pages.xray.directips` |
| DNS Log | گزارش DNS | `pages.xray.dnsLog` |
| Whether to enable DNS query logs | آیا ثبت‌های درخواست DNS را فعال کنید | `pages.xray.dnsLogDesc` |
| Error Log | گزارش خطا | `pages.xray.errorLog` |
| The file path for the error log. The special value 'none' disabled error logs | مسیر فایل برای ورود به سیستم خطا. مقدار ویژه «هیچ» گزارش های خطا را غیرفعال میکند | `pages.xray.errorLogDesc` |
| General | استراتژی‌ کلی | `pages.xray.generalConfigs` |
| These options will determine general adjustments. | این گزینه‌ها استراتژی کلی ترافیک را تعیین می‌کنند | `pages.xray.generalConfigsDesc` |
| IPv4 Routing | IPv4 مسیریابی | `pages.xray.ipv4Routing` |
| These options will route traffic based on a specific destination via IPv4. | این گزینه‌ها ترافیک را از طریق آی‌پی نسخه4 سرور، به مقصد هدایت می‌کند | `pages.xray.ipv4RoutingDesc` |
| Log | گزارش | `pages.xray.logConfigs` |
| Logs may affect your server's efficiency. It is recommended to enable it wisely only in case of your needs | گزارش‌ها ممکن است بر کارایی سرور شما تأثیر بگذارد. توصیه می شود فقط در صورت نیاز آن را عاقلانه فعال کنید | `pages.xray.logConfigsDesc` |
| Log Level | سطح گزارش | `pages.xray.logLevel` |
| The log level for error logs, indicating the information that needs to be recorded. | سطح گزارش برای گزارش های خطا، نشان دهنده اطلاعاتی است که باید ثبت شوند. | `pages.xray.logLevelDesc` |
| Mask Address | پنهان کردن آدرس | `pages.xray.maskAddress` |
| IP address mask, when enabled, will automatically replace the IP address that appears in the log. | پوشش آدرس IP، هنگامی که فعال می‌شود، به طور خودکار آدرس IP که در لاگ ظاهر می‌شود را جایگزین می‌کند. | `pages.xray.maskAddressDesc` |
| NordVPN Routing | مسیریابی NordVPN | `pages.xray.nordRouting` |
| NordVPN | NordVPN | `pages.xray.outbound.nordvpn` |
| Outbound Test URL | آدرس تست خروجی | `pages.xray.outboundTestUrl` |
| URL used when testing outbound connectivity. | آدرسی که برای تست اتصال خروجی استفاده می‌شود. | `pages.xray.outboundTestUrlDesc` |
| Statistics | آمار | `pages.xray.statistics` |
| Inbound Download Statistics | آمار دانلود ورودی | `pages.xray.statsInboundDownlink` |
| Enables the statistics collection for downstream traffic of all inbound proxies. | جمع‌آوری آمار برای ترافیک پایین‌رو (دانلود) تمام پروکسی‌های ورودی را فعال می‌کند. | `pages.xray.statsInboundDownlinkDesc` |
| Inbound Upload Statistics | آمار آپلود ورودی | `pages.xray.statsInboundUplink` |
| Enables the statistics collection for upstream traffic of all inbound proxies. | جمع‌آوری آمار برای ترافیک بالارو (آپلود) تمام پروکسی‌های ورودی را فعال می‌کند. | `pages.xray.statsInboundUplinkDesc` |
| Outbound Download Statistics | آمار دانلود خروجی | `pages.xray.statsOutboundDownlink` |
| Enables the statistics collection for downstream traffic of all outbound proxies. | جمع‌آوری آمار برای ترافیک پایین‌رو (دانلود) تمام پروکسی‌های خروجی را فعال می‌کند. | `pages.xray.statsOutboundDownlinkDesc` |
| Locked on because a VPN tunnel outbound is up: the tunnels need these counters, so the panel enables both in the config it builds. The counters are global, so 'direct' and every hand-written outbound is counted too. Delete the tunnels to get this setting back. | به دلیل فعال‌بودن خروجی تونل VPN، شمارنده‌ها اجباری فعال هستند. شمارنده‌ها سراسری‌اند و خروجی مستقیم و دستی را هم حساب می‌کنند. برای آزادشدن این تنظیم، تونل‌ها را حذف کنید. | `pages.xray.statsOutboundForced` |
| Outbound Upload Statistics | آمار آپلود خروجی | `pages.xray.statsOutboundUplink` |
| Enables the statistics collection for upstream traffic of all outbound proxies. | جمع‌آوری آمار برای ترافیک بالارو (آپلود) تمام پروکسی‌های خروجی را فعال می‌کند. | `pages.xray.statsOutboundUplinkDesc` |
| WARP Routing | WARP مسیریابی | `pages.xray.warpRouting` |
| These options will route traffic based on a specific destination via WARP. | این گزینه‌ها ترافیک‌ را از طریق وارپ کلادفلر به مقصد هدایت می‌کند | `pages.xray.warpRoutingDesc` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `accessLog`
- `blockedDomains`
- `blockedIPs`
- `directDomains`
- `directIPs`
- `dnslog`
- `errorLog`
- `freedomStrategy`
- `ipv4Domains`
- `logLevel`
- `maskAddressLog`
- `nordDomains`
- `outboundTestUrl`
- `routingStrategy`
- `statsInboundDownlink`
- `statsInboundUplink`
- `statsOutboundDownlink`
- `statsOutboundUplink`
- `torrentSettings`
- `warpDomains`

</details>

<a id="template-120"></a>
## settings/xray/dns.html

[Source template](../web/html/settings/xray/dns.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Confirm | تایید | `confirm` |
| Delete | حذف | `delete` |
| Edit | ویرایش | `edit` |
| No added DNS servers. | هیچ سرور DNS اضافه نشده است. | `emptyDnsDesc` |
| No added Fake DNS servers. | هیچ سرور Fake DNS اضافه نشده است. | `emptyFakeDnsDesc` |
| Add Server | افزودن سرور | `pages.xray.dns.add` |
| Client IP | آی‌پی کلاینت | `pages.xray.dns.clientIp` |
| Used to notify the server of the specified IP location during DNS queries | برای اطلاع‌رسانی به سرور درباره مکان IP مشخص‌شده در طول درخواست‌های DNS استفاده می‌شود | `pages.xray.dns.clientIpDesc` |
| Disable cache | غیرفعال‌سازی کش | `pages.xray.dns.disableCache` |
| Disables DNS caching | کش DNS را غیرفعال می‌کند | `pages.xray.dns.disableCacheDesc` |
| Disable Fallback | غیرفعال‌سازی Fallback | `pages.xray.dns.disableFallback` |
| Disables fallback DNS queries | درخواست‌های DNS Fallback را غیرفعال می‌کند | `pages.xray.dns.disableFallbackDesc` |
| Disable Fallback If Match | غیرفعال‌سازی Fallback در صورت تطابق | `pages.xray.dns.disableFallbackIfMatch` |
| Disables fallback DNS queries when the matching domain list of the DNS server is hit | درخواست‌های DNS Fallback را زمانی که لیست دامنه‌های مطابقت‌یافته سرور DNS فعال است، غیرفعال می‌کند | `pages.xray.dns.disableFallbackIfMatchDesc` |
| Enable DNS | فعال کردن حل دامنه | `pages.xray.dns.enable` |
| Enable built-in DNS server | سرور حل دامنه داخلی را فعال کنید | `pages.xray.dns.enableDesc` |
| Enable Parallel Query | فعال‌سازی پرس‌وجوی موازی | `pages.xray.dns.enableParallelQuery` |
| Enable parallel DNS queries to multiple servers for faster resolution | فعال‌سازی پرس‌وجوهای DNS موازی به چندین سرور برای وضوح سریع‌تر | `pages.xray.dns.enableParallelQueryDesc` |
| Query Strategy | استراتژی پرس‌وجو | `pages.xray.dns.strategy` |
| Overall strategy to resolve domain names | استراتژی کلی برای حل نام دامنه | `pages.xray.dns.strategyDesc` |
| DNS Inbound Tag | برچسب | `pages.xray.dns.tag` |
| This tag will be available as an Inbound tag in routing rules. | این برچسب در قوانین مسیریابی به عنوان یک برچسب ورودی قابل استفاده خواهد بود | `pages.xray.dns.tagDesc` |
| Use System Hosts | استفاده از Hosts سیستم | `pages.xray.dns.useSystemHosts` |
| Use the hosts file from an installed system | استفاده از فایل hosts یک سیستم نصب‌شده | `pages.xray.dns.useSystemHostsDesc` |
| Add Fake DNS | افزودن دی‌ان‌اس جعلی | `pages.xray.fakedns.add` |
| General | استراتژی‌ کلی | `pages.xray.generalConfigs` |
| Reset | ریست | `reset` |

<details>
<summary>Form bindings / فیلدهای فرم</summary>

- `dnsClientIp`
- `dnsDisableCache`
- `dnsDisableFallback`
- `dnsDisableFallbackIfMatch`
- `dnsEnableParallelQuery`
- `dnsStrategy`
- `dnsTag`
- `dnsUseSystemHosts`
- `enableDNS`

</details>

<a id="template-121"></a>
## settings/xray/outbounds.html

[Source template](../web/html/settings/xray/outbounds.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Cancel | انصراف | `cancel` |
| Confirm | تایید | `confirm` |
| Delete | حذف | `delete` |
| Edit | ویرایش | `edit` |
| Failed | ناموفق | `fail` |
| Reset Traffic | ریست ترافیک | `pages.inbounds.resetTraffic` |
| Are you sure you want to reset traffic? | آیا مطمئن به ریست ترافیک هستید؟ | `pages.inbounds.resetTrafficContent` |
| Outbounds | خروجی‌ها | `pages.xray.Outbounds` |
| Add Outbound | افزودن خروجی | `pages.xray.outbound.addOutbound` |
| NordVPN | NordVPN | `pages.xray.outbound.nordvpn` |
| Test | تست | `pages.xray.outbound.test` |
| No traffic figure exists for this outbound: the Outbound Upload and Download Statistics switches on the Basics tab are both off, so the core is not counting outbound bytes at all. This is not a measurement of zero. | آمار ترافیک این خروجی موجود نیست، چون گزینه‌های آمار آپلود و دانلود خروجی در تب تنظیمات پایه خاموش‌اند. این وضعیت به معنی مصرف صفر نیست. | `pages.xray.outbound.trafficUnmeasuredDesc` |
| Down | غیرفعال | `pages.xray.outbound.vpnOutDown` |
| Up | فعال | `pages.xray.outbound.vpnOutUp` |
| First | اولین | `pages.xray.rules.first` |
| Reset | ریست | `reset` |


<a id="template-122"></a>
## settings/xray/reverse.html

[Source template](../web/html/settings/xray/reverse.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Confirm | تایید | `confirm` |
| Delete | حذف | `delete` |
| Edit | ویرایش | `edit` |
| No added reverse proxies. | هیچ پروکسی معکوس اضافه نشده است. | `emptyReverseDesc` |
| Add Reverse | افزودن معکوس | `pages.xray.outbound.addReverse` |
| Reset | ریست | `reset` |


<a id="template-123"></a>
## settings/xray/routing.html

[Source template](../web/html/settings/xray/routing.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Delete | حذف | `delete` |
| Edit | ویرایش | `edit` |
| Network | شبکه | `pages.inbounds.network` |
| Port | پورت | `pages.inbounds.port` |
| Balancer Tag | تگ متعادل کننده | `pages.interface.balancerTag` |
| Source IP | منبع IP | `pages.interface.sourceIP` |
| Source Port | پورت منبع | `pages.interface.sourcePort` |
| VLESS Route | مسیر VLESS | `pages.interface.vlessRoute` |
| Domain | دامنه | `pages.xray.outbound.domain` |
| Add Rule | افزودن قانون | `pages.xray.rules.add` |
| Down | پایین | `pages.xray.rules.down` |
| First | اولین | `pages.xray.rules.first` |
| Last | آخرین | `pages.xray.rules.last` |
| Up | بالا | `pages.xray.rules.up` |
| Protocol | پروتکل | `protocol` |


<a id="template-124"></a>
## settings.html

[Source template](../web/html/settings.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Cancel | انصراف | `cancel` |
| Copied | کپی شد | `copied` |
| Loading... | ...در حال بارگذاری | `loading` |
| Panel Settings | تنظیمات پنل | `menu.settings` |
| Hide step log | پنهان‌کردن گزارش مرحله | `pages.core.hideLog` |
| Show step log | نمایش گزارش مرحله | `pages.core.showLog` |
| Telegram Bot | ربات تلگرام | `pages.settings.TGBotSettings` |
| Every change made here needs to be saved. Please restart the panel to apply changes. | برای اعمال تغییرات در این بخش باید پس از ذخیره کردن، پنل را ریستارت کنید | `pages.settings.infoDesc` |
| General | پیکربندی | `pages.settings.panelSettings` |
| Restart Panel | ریستارت پنل | `pages.settings.restartPanel` |
| Are you sure you want to restart the panel? If you cannot access the panel after restarting, please view the panel log info on the server. | آیا مطمئن به ریستارت پنل هستید؟ اگر پس‌از ریستارت نمی‌توانید به پنل دسترسی پیدا کنید، لطفاً گزارش‌های موجود در اسکریپت پنل را بررسی کنید | `pages.settings.restartPanelDesc` |
| Save | ذخیره | `pages.settings.save` |
| Enter the code from the application to change administrator credentials. | برای تغییر اعتبارنامه‌های مدیر، کد را از برنامه وارد کنید. | `pages.settings.security.twoFactorModalChangeCredentialsStep` |
| Change credentials | تغییر اعتبارنامه‌ها | `pages.settings.security.twoFactorModalChangeCredentialsTitle` |
| Disable two-factor authentication | غیرفعال‌سازی احراز هویت دو مرحله‌ای | `pages.settings.security.twoFactorModalDeleteTitle` |
| Enter the code from the application to remove two-factor authentication. | برای حذف احراز هویت دو مرحله‌ای، کد را از برنامه وارد کنید. | `pages.settings.security.twoFactorModalRemoveStep` |
| Enable two-factor authentication | فعال‌سازی احراز هویت دو مرحله‌ای | `pages.settings.security.twoFactorModalSetTitle` |
| Authentication | احرازهویت | `pages.settings.securitySettings` |
| Systemd Service | سرویس systemd | `pages.settings.serviceSettings` |
| Also restart, disconnecting everyone using: | این سرویس‌ها هم راه‌اندازی مجدد شوند و کاربران متصل قطع شوند: | `pages.settings.ssl.applyDisruptive` |
| +{n} more names | +{n} نام دیگر | `pages.settings.ssl.cardMoreNames` |
| Progress | پیشرفت | `pages.settings.ssl.consoleTitle` |
| Delete the certificate {name} and every version stored under it? This cannot be undone. | گواهی {name} و همه نسخه‌های ذخیره‌شده زیر آن حذف شوند؟ این کار برگشت‌پذیر نیست. | `pages.settings.ssl.deleteProfileConfirm` |
| Removes it and every stored version. Refused while anything still serves it. | آن را با همه نسخه‌های ذخیره‌شده حذف می‌کند. تا وقتی چیزی از آن استفاده می‌کند رد می‌شود. | `pages.settings.ssl.deleteProfileDesc` |
| Expired | منقضی شده | `pages.settings.ssl.expired` |
| Get SSL | دریافت SSL | `pages.settings.ssl.getCert` |
| Expires in {days} days | تا {days} روز دیگر منقضی می‌شود | `pages.settings.ssl.healthSoon` |
| Expires today | امروز منقضی می‌شود | `pages.settings.ssl.healthToday` |
| Expires tomorrow | فردا منقضی می‌شود | `pages.settings.ssl.healthTomorrow` |
| Valid for {days} more days | تا {days} روز دیگر معتبر است | `pages.settings.ssl.healthValid` |
| Let's Encrypt allows 5 certificates per 7 days for this exact set of names, and a failed attempt counts too. | Let's Encrypt برای همین مجموعهٔ دقیق از نام‌ها ۵ گواهی در هر ۷ روز اجازه می‌دهد و تلاش ناموفق هم شمرده می‌شود. | `pages.settings.ssl.issueCost` |
| Smaller and faster than RSA. Every current client handles it; very old ones may not. | کوچک‌تر و سریع‌تر از RSA است. همه کلاینت‌های امروزی آن را می‌پذیرند؛ کلاینت‌های خیلی قدیمی شاید نه. | `pages.settings.ssl.keyEc256` |
| A larger curve than P-256. Slower, and supported by fewer clients. | منحنی بزرگ‌تری نسبت به P-256 است. کندتر است و کلاینت‌های کمتری آن را پشتیبانی می‌کنند. | `pages.settings.ssl.keyEc384` |
| Works with everything, including the old Windows clients that use SSTP and IKEv2. Choose this unless you have a reason not to. | با همه چیز کار می‌کند، از جمله کلاینت‌های قدیمی Windows که از SSTP و IKEv2 استفاده می‌کنند. تا وقتی دلیلی برای خلاف آن ندارید، همین را انتخاب کنید. | `pages.settings.ssl.keyRsa2048` |
| The same compatibility as RSA 2048, with slower handshakes and no practical security gain today. | همان سازگاری RSA 2048 را دارد، با دست‌دهی کندتر و بدون سود امنیتی عملی در شرایط امروز. | `pages.settings.ssl.keyRsa4096` |
| Key algorithm | الگوریتم کلید | `pages.settings.ssl.keyTitle` |
| What happened | چه اتفاقی افتاد | `pages.settings.ssl.logTitle` |
| Hostname or IP address | نام میزبان یا نشانی IP | `pages.settings.ssl.newPlaceholder` |
| Add a nickname | افزودن نام دلخواه | `pages.settings.ssl.nicknameAdd` |
| Change the nickname | تغییر نام دلخواه | `pages.settings.ssl.nicknameEdit` |
| Anything that helps you recognise it | هر چیزی که کمک می‌کند آن را بشناسید | `pages.settings.ssl.nicknamePlaceholder` |
| Save | ذخیره | `pages.settings.ssl.nicknameSave` |
| Nickname | نام دلخواه | `pages.settings.ssl.nicknameTitle` |
| Renew | تمدید | `pages.settings.ssl.renew` |
| A renewal is coordinated with Let's Encrypt and exempt from every rate limit, so this costs nothing. | تمدید با Let's Encrypt هماهنگ می‌شود و از همهٔ محدودیت‌ها معاف است، پس هزینه‌ای ندارد. | `pages.settings.ssl.renewCost` |
| Renew now | همین حالا تمدید کن | `pages.settings.ssl.renewNow` |
| This replaces the certificate using the same method it was first issued with, so there is nothing to choose again. | گواهی با همان روشی که نخستین بار صادر شده جایگزین می‌شود، پس چیزی برای انتخاب دوباره نیست. | `pages.settings.ssl.renewReason` |
| Done | انجام شد | `pages.settings.ssl.runDone` |
| It did not work | انجام نشد | `pages.settings.ssl.runFailed` |
| Getting your certificate | در حال گرفتن گواهی شما | `pages.settings.ssl.runIssuing` |
| Renewing your certificate | در حال تمدید گواهی شما | `pages.settings.ssl.runRenewing` |
| Show the log | نمایش گزارش | `pages.settings.ssl.showLog` |
| Nothing has been logged yet | هنوز چیزی ثبت نشده است | `pages.settings.ssl.showLogEmpty` |
| Preparing the certificate client | آماده‌سازی کلاینت گواهی | `pages.settings.ssl.stepAcmeHome` |
| Checking how many certificates are left this week | بررسی تعداد گواهی‌های باقی‌مانده در این هفته | `pages.settings.ssl.stepBudget` |
| Checking the Cloudflare token | بررسی توکن Cloudflare | `pages.settings.ssl.stepCfToken` |
| Checking this server's clock | بررسی ساعت این سرور | `pages.settings.ssl.stepClock` |
| Asking Let's Encrypt for the certificate | درخواست گواهی از Let's Encrypt | `pages.settings.ssl.stepContacting` |
| Checking what this server needs | بررسی پیش‌نیازهای این سرور | `pages.settings.ssl.stepDeps` |
| Looking at the certificate you already have | بررسی گواهی فعلی شما | `pages.settings.ssl.stepExisting` |
| Checking recent attempts | بررسی تلاش‌های اخیر | `pages.settings.ssl.stepHistory` |
| Writing the certificate to disk | نوشتن گواهی روی دیسک | `pages.settings.ssl.stepIssue` |
| Checking that port 80 is free | بررسی آزاد بودن port 80 | `pages.settings.ssl.stepPort80` |
| Checking that {name} points at this server | بررسی اینکه {name} به این سرور اشاره می‌کند | `pages.settings.ssl.stepResolves` |
| Checking the names you asked for | بررسی نام‌هایی که خواسته‌اید | `pages.settings.ssl.stepShape` |
| Panel | پنل | `pages.settings.ssl.tagPanel` |
| Subscription | اشتراک | `pages.settings.ssl.tagSub` |
| The new certificate is now being served. | گواهی تازه اکنون ارائه می‌شود. | `pages.settings.ssl.toasts.autoAssigned` |
| Stop serving this certificate on {target}? | ارائهٔ این گواهی روی {target} متوقف شود؟ | `pages.settings.ssl.unassignConfirm` |
| That listener falls back to plain HTTP after the next restart, and browsers will warn about it. Nothing is disconnected now. | آن شنونده پس از راه‌اندازی بعدی به HTTP ساده بازمی‌گردد و مرورگرها هشدار می‌دهند. هم‌اکنون چیزی قطع نمی‌شود. | `pages.settings.ssl.unassignConfirmDesc` |
| Add {apex} as well | {apex} را هم اضافه کن | `pages.settings.ssl.wildcardAddApex` |
| {apex} itself is NOT covered. A wildcard matches one label, so it covers app.{apex} but not {apex}. | خودِ {apex} پوشش داده نمی‌شود. وایلدکارت فقط یک بخش از نام را می‌پوشاند، پس app.{apex} را می‌پوشاند اما {apex} را نه. | `pages.settings.ssl.wildcardApexMissing` |
| {apex} is on the list too, so the bare name and its subdomains are both covered. | {apex} هم در فهرست هست، پس هم خود نام و هم زیردامنه‌هایش پوشش داده می‌شوند. | `pages.settings.ssl.wildcardApexOk` |
| SSL Manager | مدیریت SSL | `pages.settings.sslSettings` |
| Subscription | سابسکریپشن | `pages.settings.subSettings` |
| Certain settings are vulnerable to attacks. It is recommended to reinforce security protocols to prevent potential breaches. | تنظیمات خاصی در برابر حملات آسیب پذیر هستند. توصیه می‌شود پروتکل‌های امنیتی را برای جلوگیری از نفوذ احتمالی تقویت کنید | `secAlertConf` |
| Panel default port is vulnerable. Please configure a random or specific port. | استفاده از پورت پیش‌فرض پنل ناامن است. لطفاً یک پورت تصادفی یا خاص تنظیم کنید | `secAlertPanelPort` |
| Panel default URI path is insecure. Please configure a complex URI path. | مسیر پیش‌فرض لینک پنل ناامن است. لطفاً یک مسیر پیچیده تنظیم کنید | `secAlertPanelURI` |
| Panel lacks secure connection. Please install TLS certificate for data protection. | پنل فاقد ارتباط امن است. لطفاً یک گواهینامه تی‌ال‌اس برای محافظت از داده‌ها نصب کنید | `secAlertSSL` |
| Subscription JSON default URI path is insecure. Please configure a complex URI path. | مسیر پیش‌فرض لینک سابسکریپشن جیسون ناامن است. لطفاً یک مسیر پیچیده تنظیم کنید | `secAlertSubJsonURI` |
| Subscription default URI path is insecure. Please configure a complex URI path. | مسیر پیش‌فرض لینک سابسکریپشن ناامن است. لطفاً یک مسیر پیچیده تنظیم کنید | `secAlertSubURI` |
| Security Alert | هشدار‌امنیتی | `secAlertTitle` |
| Sure | مطمئن | `sure` |
| Trusted devices | دستگاه‌های مورد اعتماد | `trustedDevice.title` |


<a id="template-125"></a>
## xray.html

[Source template](../web/html/xray.html)

| English | فارسی | Translation key |
| --- | --- | --- |
| Loading... | ...در حال بارگذاری | `loading` |
| Xray Configs | پیکربندی ایکس‌ری | `menu.xray` |
| Refresh | تازه‌سازی | `pages.core.refresh` |
| Client | کاربر | `pages.inbounds.client` |
| Network | شبکه | `pages.inbounds.network` |
| Port | پورت | `pages.inbounds.port` |
| Traffic | ترافیک | `pages.inbounds.traffic` |
| (custom) | (سفارشی) | `pages.index.customGeoAliasLabelSuffix` |
| An error occurred while running Xray | خطا در هنگام اجرای Xray رخ داد | `pages.index.xrayErrorPopoverTitle` |
| Ads All | همهٔ تبلیغات | `pages.interfaceExtra.adsAll` |
| Private IPs | آی پی های خصوصی | `pages.interfaceExtra.privateIPs` |
| VLESS Route | مسیر VLESS | `pages.interfaceExtra.vlessRoute` |
| Core configuration | پیکربندی هسته‌ها | `pages.nodes.configuration` |
| No inbound or configuration file exists for this core yet. Create an inbound first. | برای این هسته هنوز ورودی یا فایل پیکربندی وجود ندارد؛ ابتدا ورودی آن را بسازید. | `pages.nodes.noConfig` |
| Disconnected / disabled | قطع ارتباط یا غیرفعال | `pages.nodes.offline` |
| Waiting for the node to receive the request | در انتظار دریافت درخواست توسط نود | `pages.nodes.queued` |
| Nodes / locations | نودها و لوکیشن‌ها | `pages.nodes.title` |
| Every change made here needs to be saved. Please restart the panel to apply changes. | برای اعمال تغییرات در این بخش باید پس از ذخیره کردن، پنل را ریستارت کنید | `pages.settings.infoDesc` |
| Balancers | بالانسرها | `pages.xray.Balancers` |
| Outbounds | خروجی‌ها | `pages.xray.Outbounds` |
| Routing Rules | قوانین مسیریابی | `pages.xray.Routings` |
| Advanced | پیشرفته | `pages.xray.advancedTemplate` |
| Add Balancer | افزودن بالانسر | `pages.xray.balancer.addBalancer` |
| Selectors | انتخاب‌گرها | `pages.xray.balancer.balancerSelectors` |
| Strategy | استراتژی | `pages.xray.balancer.balancerStrategy` |
| Edit Balancer | ویرایش بالانسر | `pages.xray.balancer.editBalancer` |
| Remove this outbound from its gateway before deleting it. | قبل از حذف، این اوت‌باند را از گیت‌وی مربوطه بردارید. | `pages.xray.balancer.gatewayInUse` |
| Tag | برچسب | `pages.xray.balancer.tag` |
| Basics | پایه | `pages.xray.basicTemplate` |
| Add Server | افزودن سرور | `pages.xray.dns.add` |
| DNS Presets | پیش‌تنظیم‌های DNS | `pages.xray.dns.dnsPresetTitle` |
| Domains | دامنه‌ها | `pages.xray.dns.domains` |
| Edit Server | ویرایش سرور | `pages.xray.dns.edit` |
| Expect IPs | آی‌پی‌های مورد انتظار | `pages.xray.dns.expectIPs` |
| Add Fake DNS | افزودن دی‌ان‌اس جعلی | `pages.xray.fakedns.add` |
| Edit Fake DNS | ویرایش دی‌ان‌اس جعلی | `pages.xray.fakedns.edit` |
| IP Pool Subnet | زیرشبکه استخر آی‌پی | `pages.xray.fakedns.ipPool` |
| Pool Size | اندازه استخر | `pages.xray.fakedns.poolSize` |
| Add Outbound | افزودن خروجی | `pages.xray.outbound.addOutbound` |
| Add Reverse | افزودن معکوس | `pages.xray.outbound.addReverse` |
| Address | آدرس | `pages.xray.outbound.address` |
| Domain | دامنه | `pages.xray.outbound.domain` |
| Edit Outbound | ویرایش خروجی | `pages.xray.outbound.editOutbound` |
| Edit Reverse | ویرایش معکوس | `pages.xray.outbound.editReverse` |
| Reverse | معکوس | `pages.xray.outbound.reverse` |
| Tag | برچسب | `pages.xray.outbound.tag` |
| Test | تست | `pages.xray.outbound.test` |
| Failed to test outbound | خطا در تست خروجی | `pages.xray.outbound.testError` |
| Test failed | تست ناموفق | `pages.xray.outbound.testFailed` |
| Test Result | نتیجه تست | `pages.xray.outbound.testResult` |
| Test successful | تست موفقیت‌آمیز | `pages.xray.outbound.testSuccess` |
| Not counted | اندازه‌گیری نشده | `pages.xray.outbound.trafficUnmeasured` |
| Type | نوع | `pages.xray.outbound.type` |
| Restart Xray | ریستارت ایکس‌ری | `pages.xray.restart` |
| Add Rule | افزودن قانون | `pages.xray.rules.add` |
| Balancer | بالانسر | `pages.xray.rules.balancer` |
| Destination | مقصد | `pages.xray.rules.dest` |
| Edit Rule | ویرایش قانون | `pages.xray.rules.edit` |
| Inbound | ورودی | `pages.xray.rules.inbound` |
| Info | اطلاعات | `pages.xray.rules.info` |
| Outbound | خروجی | `pages.xray.rules.outbound` |
| Source | مبدا | `pages.xray.rules.source` |
| Save | ذخیره | `pages.xray.save` |
| Protocol | پروتکل | `protocol` |
| Don't show this again | دیگر نمایش داده نشود | `secAlertDismiss` |
| This connection is not secure. Please avoid entering sensitive information until TLS is activated for data protection. | این‌اتصال‌امن نیست. لطفا‌ تازمانی‌که تی‌ال‌اس برای محافظت از‌ داده‌ها فعال نشده‌است، از وارد کردن اطلاعات حساس خودداری کنید | `secAlertSsl` |
| Security Alert | هشدار‌امنیتی | `secAlertTitle` |
| Something went wrong | مشکلی پیش آمد | `somethingWentWrong` |
| Sure | مطمئن | `sure` |
