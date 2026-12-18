# VPN-UI v1.0.0 — أول إصدار مستقر

[English](README.md) | [فارسی](README_FA.md) | [العربية](README_AR.md) | [Español](README_ES.md) | [Bahasa Indonesia](README_ID.md) | [日本語](README_JA.md) | [Português (Brasil)](README_PT_BR.md) | [Русский](README_RU.md) | [Türkçe](README_TR.md) | [Українська](README_UK.md) | [Tiếng Việt](README_VI.md) | [简体中文](README_ZH.md) | [繁體中文](README_ZH_TW.md)

[**مرجع خيارات اللوحة**](#panel-options)

VPN-UI عبارة عن لوحة إدارة VPN متعددة البروتوكولات. **v1.0.0 هو أول إصدار مستقر لهذه الشوكة.** المصدر والمثبتات والتحديثات تأتي من [admin6501/vpn-ui](https://github.com/admin6501/vpn-ui)، استنادًا إلى [Sir-MmD/vpn-ui](https://github.com/Sir-MmD/vpn-ui) و[3X-UI](https://github.com/MHSanaei/3x-ui).

## ثلاث عشرة لغة

تدعم اللوحة وصفحة متصفح الاشتراك وروبوت Telegram المدمج وعناصر التحكم المشتركة في واجهة المستخدم اللغة الإنجليزية والفارسية والعربية والإسبانية والإندونيسية واليابانية والبرتغالية البرازيلية والروسية والتركية والأوكرانية والفيتنامية والصينية المبسطة والصينية التقليدية. اختر لغة الويب في محدد اللغة؛ قم بتكوين لغة الروبوت في إعدادات Telegram. يستخدم الروبوت اللغة التي تم تكوينها، وليس تفضيلًا تلقائيًا منفصلاً لكل دردشة في Telegram.

تحتفظ طلبات الويب بلغتها الخاصة، بما في ذلك اللوحة المتزامنة وطلبات الاشتراك. يتم حل المتغيرات الإقليمية إلى اللغات المدعومة. تستخدم مربعات الحوار والتقويمات وترقيم الصفحات اللغة المحددة. تحتفظ معرفات البروتوكول ومفاتيح التكوين وأسماء الأوامر ومخرجات التشخيص بتركيبتها الأصلية. يستخدم مثبتو الأجهزة الطرفية اللغة الإنجليزية؛ يقدم معالج الترحيل الفارسية والإنجليزية. راجع [docs/TRANSLATIONS.md](#guide-docs-translations-md).

## البروتوكولات والنوى

| وقت التشغيل | البروتوكولات والتطبيقات |
| --- | --- |
| الأشعة السينية المجمعة | VLESS, VMess, Trojan, Shadowsocks, Hysteria2, AnyTLS, TUIC, NaiveProxy, WireGuard |
| واجهات VPN المحمولة | OpenVPN (TCP/UDP)، OpenConnect (ocserv)، L2TP، PPTP، SSTP وIKEv2 |
| أنفاق النواة | WireGuard (`wg-c`)، AmneziaWG (`awg`) وGRE، مع IPsec أو FOU الاختياريين حيثما يكون ذلك مدعومًا |
| المرحلات المدمجة | وكيل MTProto ووكيل SSH مع مصادقة لكل حساب |

يمكن تحديد IPsec في التثبيت الأساسي وهو أيضًا تبعية مشتركة لـ L2TP/IKEv2. يتم الاحتفاظ بالتبعيات المطلوبة بينما يحتاجها مركز آخر مثبت. Kernel WireGuard وXray WireGuard الأصلي هما تطبيقان مختلفان. تقوم ميزة SSH المدمجة بإعادة توجيه حركة مرور VPN؛ لا يوفر غلافًا جذريًا.

تتضمن الثنائيات الكاملة واجهات خلفية محمولة، ونواة Xray المصححة، وعميل ACME وستة ملفات بيانات جغرافية: القاعدة، وموقع Geoip/geosite الخاص بإيران وروسيا. تظل حزم نظام التشغيل ووحدات kernel ورؤوس kernel وDKMS من متطلبات المضيف. تعرض صفحة النوى تقدم التثبيت والمتطلبات الأساسية المفقودة وحالة الخدمة الفعلية. يكون GRE العادي غير مشفر ما لم يتم تمكين IPsec؛ PPTP هو بروتوكول قديم. راجع [docs/ARCHITECTURE.md](#guide-docs-architecture-md).

## المستخدمين والمجموعات والاشتراكات

إدارة العملاء في **المستخدمين**، والبنية التحتية في **الواردات**، والمهام الواردة القابلة لإعادة الاستخدام في **المجموعات**. قد يستخدم حساب واحد العديد من المواقع والواردات المتوافقة مع حصة واشتراك مشتركين. تقوم تغييرات المجموعة بتحديث المهام دون استبدال بيانات اعتماد الحساب. يظل تبديل العضوية الفردية وتبديل الحساب العام منفصلين.

يتم تخزين حدود حركة المرور بالبايت بغض النظر عن اسم حقل API `totalGB`. الحساب ذو الحد الصفري لحركة المرور يكون غير محدود في حركة المرور؛ انتهاء الصلاحية صفر يعني وقتا غير محدود. تبدأ خطط البدء المؤجل عند الاستخدام الأول. إجماليات النظرة العامة تحسب الحسابات الفريدة، وليس مستخدمًا واحدًا لكل عضوية. تؤدي مشاركة معرف الاشتراك بين الحسابات المختلفة إلى نشر التكوينات الخاصة بها معًا؛ ولا يدمج هوياتهم أو يحول حدودهم المنفصلة إلى حصة حساب مشتركة واحدة.

تعزو النواة المجمعة الاستخدام الجديد إلى مصدرها الوارد. تعرض معلومات الحساب الأسهم المقاسة وأي باقي تاريخي غير منسوب بشكل منفصل. الترقية تحافظ على الاستخدام الحالي؛ لا يمكن لسجلات الحساب القديم فقط إعادة إنشاء الانقسام التاريخي. يتم استخدام نقاط نهاية الوكيل الخارجية بشكل متسق في عمليات تصدير الحساب/التكوين. يمكن تنزيل ملفات تعريف OpenVPN وملفات WireGuard النظيرة من عروض التكوين المقابلة لها.

### تجديد وإعادة ضبط حركة المرور وتجميدها

**المستخدمون → قائمة العميل المكونة من ثلاث نقاط → التجديد** يمسح التحميل/التنزيل الحالي عبر عضوياته، ويبدأ مدة الحزمة الكاملة من الآن ويمكّن الحساب. يتم دعم خطط حركة المرور فقط، والوقت فقط، والمجمعة وغير المحدودة بالكامل. تظل الحصة النسبية وكلمة المرور وUUID ومعرف الاشتراك ومفاتيح الجهاز وعناوين النظير والوصول الداخلي دون تغيير. تطلب المدد القديمة غير المعروفة عدد الأيام مرة واحدة وتتذكرها.

**إعادة تعيين حركة المرور** يمسح الاستخدام الحالي دون إعادة تشغيل انتهاء الصلاحية أو تمكين حساب معطل يدويًا. **تجميد** يوقف الأيام المتبقية مؤقتًا؛ يؤدي إلغاء التجميد إلى استعادة الباقي. يستخدم التجديد مدة الحزمة المسجلة الكاملة بدلاً من ذلك. يتم الاحتفاظ بالمحاسبة مدى الحياة وعدادات العقدة التراكمية. لا تزال حدود التمثيل والعضويات المعطلة سارية. راجع [docs/CLIENT-RENEWAL.md](#guide-docs-client-renewal-md) و[docs/PANEL-GUIDE.md](#guide-docs-panel-guide-md).

### حدود السرعة والوصول

تقبل تجاوزات التنزيل/التحميل كيلوبايت/ثانية، أو ميجابايت/ثانية، أو ميجابت/ثانية. فارغ يرث الإعداد الوارد؛ الصفر يعني غير محدود في هذا الاتجاه. يستخدم التخزين 1024 بايت كيلو بايت / ثانية، في حين أن ميغابت في الثانية تعني ميغابت العشرية. تستخدم ميغابايت/ثانية لواجهة المستخدم 1024 بايت: **3 MB/s = 24 Mib/s ≈ 25.17 Mbps**. يتم تقريب قيم السرعة إلى 1 كيلو بايت/ثانية على الأقل عندما تكون إيجابية.

تحسب حدود مصدر IP العناوين المرئية، وليس الأجهزة المادية خلف NAT واحد. تعتمد حدود الجلسة والنظير على البروتوكول. يصدر WireGuard/AmneziaWG تكوينات منفصلة للجهاز. وتظهر الحدود المدعومة في كل نموذج؛ حدود جلسة العقدة/IP محلية لكل عقدة.

## الإداريين والممثلين

المسؤول الأولي هو مالك اللوحة المحمية. تحدد أدوار المسؤول والمنح المخصصة العمليات؛ تحدد المهام الجماعية/الواردة نطاقها. تحتفظ قاعدة البيانات الحساسة للمالك والمصادقة والعمليات القابلة للتنفيذ بحماية منفصلة. تفتح منحة إعدادات اللوحة الصريحة صفحة الإعدادات المسموح بها الكاملة، بما في ذلك Telegram وLDAP والشهادات وإعدادات الخدمة.

تستخدم الحسابات التمثيلية الجديدة المحاسبة القائمة على الاستهلاك والأدوار المحددة. تحتفظ الحسابات المدفوعة مسبقًا الحالية بقواعد الفوترة الخاصة بها. تعتبر منح التحديث والحذف وإعادة تعيين الاستخدام منفصلة. يتطلب التجديد اليدوي إذن التحديث وإعادة التعيين بنطاق أضيق. يحافظ نقل الملكية على بيانات اعتماد العميل ويقتصر على المالكين المؤهلين. يظل الممثل الذي استنفدت مخصصاته خاضعًا لسياسة قطع الاتصال التي تم تكوينها.

يمكن لكل حساب تم تسجيل الدخول إليه إدارة أداة المصادقة الخاصة به في **أمان الحساب**. يتطلب التسجيل كلمة المرور الحالية ورمزًا صالحًا لمرة واحدة. يمكن للمديرين أن يطلبوا التسجيل الثنائي للممثلين؛ يسمح التسجيل المعلق بأمان الحساب وتسجيل الخروج فقط. يجب التعامل مع الأسرار وروابط الاشتراك كبيانات اعتماد.

## العقد متعددة المواقع

تدير لوحة مركزية واحدة وكلاء الموقع المخصصين عبر HTTPS الصادر الذي تم التحقق منه. يتم إقران العقدة بلوحة واحدة. قم بتثبيت الوكيل على خادم موقع منفصل، ثم حدد النوى المطلوبة في مربع حوار النوى الخاص بالعقدة؛ لا يؤدي التثبيت الأولي للوكيل إلى تنشيط أي شبكة VPN أساسية. تفويض إدارة العقدة من خلال **إدارة العقد والمواقع**. لا يمكن للممثلين الحصول على منحة البنية التحتية هذه.

يتم تحديث استقصاء الوكيل وصفحة العقد المرئية كل ثانية. يتم تحديث تشخيصات المضيف بشكل منفصل، عادةً كل خمس ثوانٍ. تتجنب اللقطات غير المتغيرة إعادة كتابة جداول العملاء؛ التكوين المتغير يوفق بين النوى المتأثرة. يُظهر التثبيت/الإزالة الأساسية وعناصر التحكم في وقت التشغيل وتعديلات التكوين التقدم المستمر والإقرارات.

تحتفظ الحسابات بحصة مركزية واحدة واشتراك عبر المواقع. لا تتم محاسبه التقارير التراكمية المقبولة مرتين. يتم نشر التغييرات بشكل غير متزامن؛ يمكن أن تتجاوز حركة المرور على متن الطائرة والمواقع المتزامنة الحصة لفترة وجيزة. تصبح بيانات العقدة عبر الإنترنت قديمة بعد 35 ثانية. يؤدي فقدان عقد الإيجار الإداري لمدة 90 ثانية إلى إيقاف مستوى بيانات VPN مع الاحتفاظ بالعدادات؛ لقطة صالحة جديدة تستعيد الخدمة. راجع [docs/NODES.md](#guide-docs-nodes-md) و[docs/NODES.fa.md](#guide-docs-nodes-md).

## متطلبات النظام

مطلوب Linux AMD64 (x86-64) أو Arm64 (aarch64)، والوصول إلى الجذر، وBash ونظام تشغيل systemd. يوصى باستخدام Ubuntu 24.04 وDebian 12/13 كأهداف نشر. لا تزال امتيازات شبكة المضيف والوحدات الخاصة بالبروتوكول ضرورية. لا يعتمد التثبيت الناجح للوحة على كل بروتوكول في كل توزيعة أو kernel أو VPS. راجع [table.md](#guide-table-md).

دليل التثبيت القياسي هو `/opt/vpn-ui`. يحتفظ الملف القابل للتنفيذ المثبت باسم التوافق `/opt/vpn-ui/vpn-ui-amd64` على كلا البنيتين. تتبع أسماء الملفات الأساسية المجمعة بنيتها الفعلية. تستخدم العقدة `/opt/vpn-ui-node` وخدمة systemd الخاصة بها.

## التثبيت أو التحديث عبر الإنترنت

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/deploy.sh -o deploy.sh
sudo bash deploy.sh
```

يقوم نفس الأمر بتحديث التثبيت القياسي الموجود مع الاحتفاظ بقاعدة البيانات وإعدادات تسجيل الدخول الخاصة به. النسخ الاحتياطي أولا. تقوم عمليات التثبيت الجديدة بطباعة بيانات اعتماد عشوائية ومنفذ ومسار ويب. افتح عنوان URL الدقيق باستخدام نظام HTTP/HTTPS المطبوع واستبدل عنوان الاستماع مثل `0.0.0.0` بعنوان الخادم الذي يمكن الوصول إليه. تستخدم عمليات التثبيت الجديدة HTTP حتى يتم تكوين TLS.

بالنسبة للعقدة المقترنة الموجودة، قم بتنزيل برنامج التثبيت الخاص بها وتشغيله؛ اختر تثبيت/تحديث من القائمة. يتم الحفاظ على الاقتران والعدادات الموجودة:

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/install-node.sh -o install-node.sh
sudo bash install-node.sh
```

يجب أن تستخدم العقدة الجديدة أمر الاقتران الذي تم إنشاؤه في اللوحة المركزية. توفر قائمة العقدة أيضًا الحالة والبدء والإيقاف وإعادة التشغيل والسجلات الحديثة والإزالة المؤكدة. `--install` يحتفظ بمسار التحديث المباشر غير القائمة. راجع [management-cli-plan.md](#guide-management-cli-plan-md).

## التثبيت والتحديث دون اتصال

قم بتنزيل الثنائي المطابق للهندسة المعمارية، `install-offline.sh` و`SHA256SUMS` من [الإصدار المستقر](https://github.com/admin6501/vpn-ui/releases/tag/v1.0.0). انقلها معًا وتحقق من الملفات المتاحة قبل التثبيت:

```bash
sha256sum --ignore-missing -c SHA256SUMS
sudo bash install-offline.sh ./vpn-ui-amd64
# ARM64: sudo bash install-offline.sh ./vpn-ui-arm64
```

يكون السؤال الاختياري للمتطلبات المسبقة افتراضيًا على **لا**، بما في ذلك EOF. لا يحافظ على تركيب اللوحة محليًا؛ نعم يتطلب مستودعات مناسبة يمكن الوصول إليها. يتم الإبلاغ عن حالات فشل ملائمة ويستمر التثبيت المحلي. قم بالتثبيت المسبق أو نقل حزم نظام التشغيل ووحدات kernel المطلوبة بشكل منفصل. تحافظ التحديثات على قاعدة البيانات وبيانات الاعتماد وإعدادات TLS وتحتفظ بنسخ احتياطية خاصة.

يسجل المثبت `VPNUI_OFFLINE=1`، مما يؤدي إلى تعطيل التنزيلات التلقائية للحزمة والبحث عن IP العام وتحديثات البيانات الجغرافية. لا تزال حركة مرور VPN تعمل؛ لا تزال التحديثات اليدوية وإصدار/تجديد WARP وACME بحاجة إلى الإنترنت. لتثبيت العقدة دون اتصال بالإنترنت، استخدم العقدة الثنائية المتطابقة و`install-node.sh` مع خيارات الاقتران الخاصة بها. راجع [docs/OFFLINE-INSTALL.md](#guide-docs-offline-install-md).

## ترحيل النسخ الاحتياطي PasarGuard

قم بتثبيت لوحة وجهة متوافقة أولاً. يجب أن تكون حسابات VPN والواردات الخاصة به فارغة؛ يتم الاحتفاظ بإعدادات الويب/TLS الموجودة باللوحة. تشغيل:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/migration/install.sh)
```

اختر الفارسية أو الإنجليزية وقم بتوفير مسار ZIP الاحتياطي المطلق. تحتوي حزمة الترحيل على نصوص برمجية وتكوينات، وليس على لوحة ثنائية أخرى. مطلوب Python 3 وفك الضغط. للتحويل دون الاتصال بالإنترنت، قم بنقل واستخراج `vpn-ui-auto-migration.zip`، ثم تشغيل `migrate.sh` مباشرة باستخدام مسار النسخ الاحتياطي.

يتم استيراد هويات الحساب المدعومة وملكية المسؤول والمجموعات/المهام والمضيفين وتجزئة كلمة المرور وبيانات تعريف توافق الاشتراك. استخدم كلمة مرور المسؤول السابقة؛ لا يمكن للتجزئة الكشف عن كلمة مرور النص العادي. لا يتم استيراد عقد PasarGuard. يتطلب المجال/IP الذي تم تغييره تحديث عنوان الاشتراك الأساسي والتحقق من نقاط النهاية المصدرة. راجع التكوين المحول واختبر البروتوكولات التي تستخدمها بالفعل. راجع [migration/INSTALL-MIGRATION.fa.md](#guide-migration-install-migration-fa-md).

## التشغيل والنسخ الاحتياطي والاسترداد

```bash
sudo vpn-ui
systemctl status vpn-ui --no-pager
journalctl -u vpn-ui -n 100 --no-pager
```

استخدم تفاصيل تسجيل الدخول الخاصة المطبوعة أو قائمة الإدارة لاستعادة الوصول. أوقف الخدمة قبل نسخ ملفات SQLite واحتفظ بملفات WAL/SHM الجانبية، أو قم بعمل نسخة احتياطية متسقة من SQLite. الحفاظ على مواد TLS وتجاوزات الخدمة وقواعد بيانات العقدة بشكل آمن. لا تعد إعادة تعيين حركة المرور أو تجديدها بمثابة استعادة لقاعدة البيانات. إلغاء التثبيت يزيل البيانات؛ فحص تأكيده قبل المتابعة. راجع [accounts-upgrade-guide.md](#guide-accounts-upgrade-guide-md) و[SECURITY.md](#guide-security-md).

## الافراج عن الأصول

| ملف | الغرض |
| --- | --- |
| `vpn-ui-amd64` | لوحة مركزية كاملة لنظام التشغيل Linux x86-64 |
| `vpn-ui-arm64` | لوحة مركزية كاملة لنظام التشغيل Linux aarch64 |
| `vpn-ui-node-amd64` | وكيل موقع مخصص لنظام التشغيل Linux x86-64 |
| `vpn-ui-node-arm64` | وكيل موقع مخصص لنظام التشغيل Linux aarch64 |
| `install-offline.sh` | مثبت/تحديث اللوحة المحلية مع دعم التراجع |
| `install-node.sh` | قائمة تثبيت العقدة وتحديثها وإدارتها |
| `vpn-ui-auto-migration.zip` | البرامج النصية لتحويل PasarGuard والتكوين |
| `SHA256SUMS` | المجموع الاختباري SHA-256 للعناصر السبعة القابلة للتنزيل أعلاه |

## البناء والاختبار والتوثيق

```bash
git clone --recurse-submodules https://github.com/admin6501/vpn-ui.git
cd vpn-ui
./build.sh --help
./build.sh
```

استخدم سلسلة أدوات Go من `go.mod` والوحدات الفرعية/تصحيحات الأمان المثبتة. يجب أن يبني الإصدار الكامل النوى والواجهات الخلفية وجميع البيانات الجغرافية؛ الحزم التي تم تخطيها تنتج ثنائيات تطوير. يتطلب البناء تبعيات عبر الإنترنت وسلسلة أدوات C وأدوات إنشاء الواجهة الخلفية، بما في ذلك Docker عند الحاجة. تحتاج شركة ACME إلى الإنترنت حتى مع وجود العميل الخاص بها.

يتحقق سير عمل الإصدار من صحة كل من البنى الأصلية، والمحاسبة المركزة وسلوك الأذونات، ومسارات بيانات Xray/العقد الحقيقية، والتثبيت/التحديث دون اتصال، وسلوك المتصفح باللغات المدعومة. تتطلب مصفوفة بروتوكول/توزيع Incus المنفصلة مضيف VM مميز وإنترنت؛ وجوده ليس دليلاً على إعادة تشغيل كل إدخال في المصفوفة. راجع [test_unit/README.md](#guide-test-unit-readme-md)، [docs/INDEX.md](#documentation)، [api-reference.md](api-reference.md) و[.github/workflows/release.yml](.github/workflows/release.yml).

## الترخيص

[GPL-3.0](LICENSE). تظل إشعارات المشروع الأصلي والجهات الخارجية سليمة. تصف وحدات README الموردة/الفرعية مكوناتها الخاصة؛ استخدم أدلة هذه الشوكة لتثبيت اللوحة وتشغيلها.


## بوت المبيعات على تيليجرام

يمكن تثبيت بوت اختياري لبيع خدمات VPN-UI وإدارتها مع محفظة على Ubuntu أو Debian. ينشئ التثبيت قاعدة بيانات محلية جديدة ولا ينقل بيانات Cloudflare. [دليل البوت](#guide-telegram-bot-readme-sales-bot-md).

واجهة بوت المبيعات المستقل بالفارسية، ويدعم عدة لوحات وتصنيفات وتجديداً تراكمياً ونقلاً اختيارياً. [واجهة API](api-reference.md#representative-and-bot-integration) و[دليل النقل](#guide-docs-bot-location-migration-fa-md).

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/scripts/install-telegram-bot.sh -o install-telegram-bot.sh && sudo bash install-telegram-bot.sh
```

<!-- embedded-guides -->
<a id="documentation"></a>
## التوثيق ودليل الاستخدام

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
<summary>مرجع خيارات اللوحة</summary>


<a id="panel-template-1"></a>
<details>
<summary>activity.html</summary>

[web/html/activity.html](web/html/activity.html)

الكل · إلغاء · إغلاق · إنشاء · مسح · معطل · تعديل · مفيش موازن تحميل مضاف. · مفعل · تسجيل الدخول · تسجيل خروج · اسم التطبيق · حذف سجل النشاط القديم تلقائيًا · تم حظر حركة المرور · مؤهل للاختيار · آخر اتصال موجه · لم يتم توجيه أي اتصال بعد · تجاوز يدوي · المسار المفضل · استُخدم مؤخرًا · آخر اختيار غير متاح · حالة الموازن المباشرة غير متاحة · نفّذ التغيير · مالك العميل · تأكيد الدفع · هل دفع العميل مقابل التغيير الأخير؟ · التاريخ والوقت · هل تريد حذف سجلات النشاط المطابقة؟ · حذف سجل هذا الشهر · حذف حتى تاريخ (UTC) · رابط التنزيل · الحدث · الحقول التي تغيّرت · نشط · لا يوجد مسار صادر متاح الآن · تحديث · إخفاء من سجلي · تصفية حسب الحساب · آخر 60 حدثًا وجميع أحداث آخر 24 ساعة محمية من الحذف. · عرض إشعارات انخفاض الحصة · إظهار تنبيهات قرب انتهاء الصلاحية · الشهر (UTC) · حسابي · التالي · This entry is not hidden · لا توجد مدفوعات بانتظار التأكيد · نظام التشغيل · زيادة الحصة أو مدة الصلاحية · تظل الحسابات الجديدة والتجديدات وزيادات الحصة أو الصلاحية معلّقة إلى أن تؤكد استلام الدفع. · ذكّرني بمدفوعات عملائي · المنصة · السابق · تسجيل تغييرات العملاء · الحصة المتبقية · عرض إشعارات التجديد التلقائي · التجديدات التلقائية · Restore to history · مدة الاحتفاظ بالأيام · السماح للحساب بعرض سجل دخوله وخروجه · سلة المحذوفات · حدّد حصة المرور ومدة الصلاحية لاستعادة العميل. · عملائي · حذف نهائي · هل تريد حذف هذا العنصر نهائيًا؟ · إفراغ سلة المحذوفات · هل تريد حذف جميع عناصر هذا القسم نهائيًا؟ · المسؤولون والموزعون · استعادة · مالك غير معروف · الإيميل · تاريخ الانتهاء · الانتهاء (أيام) · تجديد · العملاء · إجمالي التدفق · احتياطي · أقل تحميل · الأقل بينغ · عشوائي · جولة روبن · أيام لكل جيجابايت · المخرجات · التبديل عند الفشل · تبديل البوابة · مسارات الطوارئ · المسار الصادر الرئيسي · المسارات الاحتياطية بالترتيب · حفظ · تم بنجاح · غير محدود · اسم المستخدم

</details>

<a id="panel-template-2"></a>
<details>
<summary>admins.html</summary>

[web/html/admins.html](web/html/admins.html)

الكل · إلغاء · تأكيد · إنشاء · مسح · معطل · تعديل · مفعل · جاري التحميل... · الأدمنز · لا توجد بيانات. · مفيش · هل تريد نقل هذا الحساب وعملائه إلى سلة المحذوفات؟ ستُحفظ إعداداتهم وحصصهم وصلاحيتهم. · إضافة أدمن · أذونات مخصصة · مسح أدمن · تمسح الأدمن ده؟ مش هينفع ترجع فيها. · تعديل أدمن · الاسم المستعار · مالك اللوحة · الصلاحيات · نقل الإدخالات · انقل كل إدخال مملوك للأدمن ده لأدمن تاني. · عيّن المسؤولين إلى دور آخر قبل حذف هذا الدور. · هل تريد حذف دور المسؤول هذا؟ · اسم الدور · أدوار المسؤولين · سوبر أدمن · كل الأذونات مفعلة. العمليات المحمية للملكية متاحة فقط لمالك اللوحة. · المصادقة الثنائية · اسم المستخدم · المجموعات · الحالة

</details>

<a id="panel-template-3"></a>
<details>
<summary>client_activity.html</summary>

[web/html/client_activity.html](web/html/client_activity.html)

إلغاء · إغلاق · مسح · معطل · مفعل · لا توجد بيانات. · أوفلاين · أونلاين · نشاط العملاء · نشاط الاتصالات المحلية خلال آخر 30 يومًا. فعّل التسجيل في إعدادات العميل. · المدينة · الاتصالات · أول رصد · آخر رصد · الموقع حسب IP تقريبي. · استعلام IP عبر الإنترنت · عند التفعيل، تُرسل عناوين IP العامة ناقصة بيانات الموقع أو المشغل إلى IPWhois عبر HTTPS عند عرض تفاصيل العميل. · المحافظة أو المنطقة · تفاصيل IP والنطاقات · تحديث · مشغل الشبكة · التالي · لا يوجد نشاط عملاء للعرض · نافذة مرصودة · النطاقات المرصودة · عناوين IP المرصودة · السابق · حذف كل سجلات النشاط · هل تريد حذف كل سجلات نشاط العملاء المتاحة لك، بما فيها السجلات خارج البحث الحالي، نهائيًا؟ · حذف سجلات هذا العميل · هل تريد حذف سجلات النشاط المحددة لهذا العميل نهائيًا؟ · من (UTC) · حتى (UTC) · اترك التاريخين فارغين لحذف السجلات المحددة لجميع التواريخ. يشمل النطاق كلا التاريخين ويعتمد على وقت بدء الاتصال. · تسجيل نشاط الاتصال · المدة · وقت الانقطاع · سجل الاتصال · وقت الاتصال · إجمالي الاستخدام · وقت الانقطاع غير معروف · تحديث تلقائي · الفاصل · تفاصيل · تنزيل · رفع · دقائق · ثوانٍ · بحث · حدث خطأ ما

</details>

<a id="panel-template-4"></a>
<details>
<summary>clients.html</summary>

[web/html/clients.html](web/html/clients.html)

إلغاء · تعليق · اتنسخ · نسخ · مسح · خلص · معطل · تعديل · مفعل · آخر متصل · جاري التحميل... · العملاء · أوفلاين · أونلاين · العملاء المنتهية صلاحيتهم · مالك غير معروف · إضافة بالجملة · تغيير المالك · افتراضي · ابدأ بعد أول استخدام · تجميد · مجمد · المالك / الموزع · ينتقل الحساب إلى قائمة المالك الجديد. ويظل الاستخدام السابق محمّلًا على البائع السابق. · تغيير مالك الحساب · إلغاء التجميد · معلومات الحساب · أضف عميل · التجديد التلقائي · مرات التجديد المتبقية · يوم بعد أول استخدام · سيتم حذف هذا العميل من كل إدخال يخدمه: · حذف عميل · صفوف أكثر تقاربا · الإيميل · تاريخ الانتهاء · الإدخالات · سرعة التنزيل والرفع (نحو 10 ثوانٍ) · بدون إدخالات · الحساب موجود ويحتفظ ببياناته وحصته وسجل استهلاكه، لكن مفيش أي إدخال بيخدمه، يعني مش هيقدر يوصل لحد ما تختار واحد. · كلمة · عدد البروتوكولات · إجمالي التدفق · تجديد · تطبق صلاحيات ورصيد الممثل. التجديد يشتري الباقة كاملة عند احتساب الأيام لكل جيجابايت. · مدة الباقة (أيام) · تصفير الرفع والتنزيل وبدء مدة الباقة من الآن وتفعيل العميل مع الاحتفاظ بالحصة وبيانات الاتصال وصلاحيات الواردات وسجل الاستهلاك الكلي. · المدة الأصلية غير مسجلة. أدخل عدد أيام الباقة مرة واحدة للتجديدات القادمة. · صفوف أكثر اتساعا · ابحث بالإيميل أو التعليق أو الإدخال · محدد · رابط المشاركة · رابط · مشترك · يتضمن هذا الرقم استهلاكاً لم يُسجَّل الوارد الذي مرّ عبره. هذا الجزء المشترك محسوب بالفعل ضمن إجمالي الحساب. · ترتيب · الأيام المتبقية (الأقل أولاً) · الاسم · أحدث عميل · أقدم عميل · نسبة البيانات المتبقية (الأقل أولاً) · أيام · منتهي · أبداً · اسم مستخدم VPN · مستخدم · إجمالي حركة المرور · تحديث تلقائي · الفاصل · العمليات المجمعة · واضح · حذف العملاء اللي خلصت · جميع عملاء اللوحة · عملائي فقط · هل تريد حذف العملاء منتهي الصلاحية ضمن النطاق المحدد؟ · تصدير PDF · تصدير TXT · معلومات · إعادة ضبط ترافيك كل العملاء · إعادة ضبط الترافيك · متأكد إنك عايز تعيد ضبط الترافيك؟ · الاشتراك · الباسورد · إعادة ضبط · غير محدود

</details>

<a id="panel-template-5"></a>
<details>
<summary>common/client_audit.html</summary>

[web/html/common/client_audit.html](web/html/common/client_audit.html)

تعليق · معطل · مفعل · الإدخالات · مالك العميل · بيانات الاعتماد · المجموعات · المدة الأولية · الحصة الأصلية · الحدود · الحصة المتبقية · مدة التجديد · التجديدات التلقائية · تم تصفير الاستهلاك الحالي · ابدأ بعد أول استخدام · مجمد · الإيميل · إجمالي حركة المرور · إعادة ضبط · الحالة · التنزيل · تاريخ الانتهاء · بدون انتهاء · الحصة الإجمالية · الرفع · غير محدود · استخدام

</details>

<a id="panel-template-6"></a>
<details>
<summary>common/device_lock.html</summary>

[web/html/common/device_lock.html](web/html/common/device_lock.html)

تسجيل خروج · الباسورد الحالي · هل نسيت رمز PIN؟ · اللوحة مقفلة · إعادة تعيين رمز PIN · فتح القفل · الكود

</details>

<a id="panel-template-7"></a>
<details>
<summary>common/page.html</summary>

[web/html/common/page.html](web/html/common/page.html)

إغلاق · تنزيل تطبيقات الاشتراك · حالة موازنات الحمل · سجل تغييرات العملاء · نشاط العملاء · العملاء المنتهية صلاحيتهم · سجل تسجيل الدخول والخروج · عملاء بأقل من ١ غيغابايت · عملاء تنتهي صلاحيتهم خلال يوم · المدفوعات بانتظار التأكيد · التجديدات التلقائية · النشاط · سلة المحذوفات · قفل اللوحة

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

الأدمنز · العملاء · طي الشريط الجانبي · إعدادات النواة · نظرة عامة · توسيع الشريط الجانبي · الإدخالات · تسجيل خروج · التنقل الرئيسي · الموزعين · إعدادات البانل · إعدادات Xray · أمان الحساب · المجموعات · العقد والمواقع · بوت Telegram

</details>

<a id="panel-template-10"></a>
<details>
<summary>component/aSubBlock.html</summary>

[web/html/component/aSubBlock.html](web/html/component/aSubBlock.html)

الاشتراك

</details>

<a id="panel-template-11"></a>
<details>
<summary>component/aTableSortable.html</summary>

[web/html/component/aTableSortable.html](web/html/component/aTableSortable.html)

تأكيد · لا توجد بيانات. · إعادة ضبط

</details>

<a id="panel-template-12"></a>
<details>
<summary>component/aThemeSwitch.html</summary>

[web/html/component/aThemeSwitch.html](web/html/component/aThemeSwitch.html)

داكن · الثيم · داكن جدًا

</details>

<a id="panel-template-13"></a>
<details>
<summary>component/bulkOpsModal.html</summary>

[web/html/component/bulkOpsModal.html](web/html/component/bulkOpsModal.html)

إغلاق · تحديد الكل · إضافة إلى المجموعات · المجموعة الوجهة · تُطبّق تغييرات المجموعة على جميع مستخدميها. أضف الاتصالات الواردة الجديدة إلى مجموعة قبل استخدامها. · نقل أعضاء المجموعة · سيُنقل جميع مستخدمي المجموعة المصدر إلى المجموعة الوجهة، مع الاحتفاظ بعضويتهم في المجموعات الأخرى. · إزالة من المجموعات · المجموعة المصدر · المجموعات · المبلغ · تطبيق · العمليات المجمعة · الحسابات المحددة · أيام · الوقت المتوقع للوصول · يمكن أن يكون الحساب على l2tp أو pptp أو ikev2 واردًا واحدًا فقط في كل مرة. تتم المصادقة على كل واحد من هؤلاء من خلال برنامج خفي مشترك لا يذكر اسم الوارد، لذلك لن يتم استخدام البرنامج الثاني بصمت أبدًا. · إضافة أيام · إضافة حركة المرور · مسح · تعطيل · تمكين · تجميد · طرح الأيام · طرح حركة المرور · إلغاء التجميد · العملية · تخطي الحسابات المعطلة · تخطي حسابات البدء بعد الاستخدام الأول · تخطي الحسابات غير المحدودة

</details>

<a id="panel-template-14"></a>
<details>
<summary>component/clientActionIcons.html</summary>

[web/html/component/clientActionIcons.html](web/html/component/clientActionIcons.html)

إلغاء · مسح · معلومات أكتر · إزالة من هذا الإدخال · يظل الحساب يعمل على كل الإدخالات الأخرى التي تخدمه. · تصدير PDF · تصدير TXT · التكوين AmneziaWG · إعداد GRE · التكوين SSH · التكوين WireGuard · كود QR

</details>

<a id="panel-template-15"></a>
<details>
<summary>component/clientActions.html</summary>

[web/html/component/clientActions.html](web/html/component/clientActions.html)

إلغاء · تأكيد · مسح · أوفلاين · أونلاين · تجميد · إلغاء التجميد · متصل، على أحد مداخل Xray لهذا الحساب. لا يحدد Xray أيها. · متأثر · هل تريد حذف %INBOUNDS% من الحسابات الواردة وحسابات %CLIENTS% نهائيًا؟ يؤدي حذف الوارد إلى إزالة جميع حساباته. لا يمكن التراجع عن هذا. · Bulk update applied / skipped · حدد واردًا واحدًا على الأقل. · العمليات المجمعة · تم تخطيه · متأكد إنك عايز تحذف كل العملاء اللي خلصت؟ · حذف العملاء اللي خلصت · حذف العميل · متأكد إنك عايز تحذف العميل؟ · لم يتم تحديد أي حسابات · يتم تقديمه على %COUNT% من الواردات · يمكن أن يكون الحساب على l2tp أو pptp أو ikev2 واردًا واحدًا فقط في كل مرة. تتم المصادقة على كل واحد من هؤلاء من خلال برنامج خفي مشترك لا يذكر اسم الوارد، لذلك لن يتم استخدام البرنامج الثاني بصمت أبدًا. · متأكد إنك عايز تعيد ضبط ترافيك كل العملاء؟ · إعادة ضبط ترافيك كل العملاء · متأكد إنك عايز تعيد ضبط ترافيك عملاء الإدخال ده؟ · إعادة ضبط ترافيك العملاء · إعادة ضبط الترافيك · متأكد إنك عايز تعيد ضبط الترافيك؟ · فشل التصدير · المتاح · الحسابات التي ستتم معالجتها · لا يوجد حجم كافٍ للدفعة كاملة. ينقصك · كود QR · إعادة ضبط

</details>

<a id="panel-template-16"></a>
<details>
<summary>component/trusted_devices.html</summary>

[web/html/component/trusted_devices.html](web/html/component/trusted_devices.html)

تم حفظ الإعداد · الباسورد الحالي · حفظ · مسؤول · السماح بإيقاف القفل التلقائي · تطبيق المدة على الأجهزة الموجودة · القفل التلقائي بعد الخمول · تغيير رمز PIN · تأكيد رمز PIN · هذا الجهاز · الأيام المتبقية · تفعيل الأجهزة الموثوقة · الوثوق بهذا الجهاز · أصبح هذا الجهاز موثوقًا وتم ضبط رمز PIN الخاص به. · منتهي الصلاحية · انتهاء الثقة · أول تسجيل دخول · آخر نشاط · الحد الأقصى للخمول (ث) · الحد الأدنى للخمول (ث) · دقائق · إيقاف القفل التلقائي · رمز PIN الحالي · مالك اللوحة · موزّع · إعادة تعيين رمز PIN · إلغاء الثقة بالجهاز · إلغاء الثقة بكل أجهزة الحساب · أُلغيت الثقة · البحث باسم الحساب أو معرّفه · ثوانٍ · الأجهزة الموثوقة · مدة الثقة (بالأيام) · موثوق · موثوق منذ · الكود

</details>

<a id="panel-template-17"></a>
<details>
<summary>core.html</summary>

[web/html/core.html](web/html/core.html)

إلغاء · إغلاق · تأكيد · تحميل · جاري التحميل... · إعدادات النواة · غائب · إضافة النواة · مثبت بالفعل على هذا المضيف. · لم يتم تثبيت هذه النوى على هذا المضيف بعد: · يتوفر المزيد من النوى · الواجهة الخلفية · مدمج في VPN-UI · حدد الكل · هذا الملف مُولَّد. أي تعديل خاطئ يوقف النواة وينقطع كل عملائها. · الملف · لم تعُد النواة للعمل بهذا الإعداد. · تكتب اللوحة هذا الملف من إعدادات الاتصالات الواردة. حفظ أي تعديل هنا يُجمّد الملف: الاتصالات الواردة والعملاء الذين تضيفهم بعد ذلك لن يظهروا فيه، وفي النوى التي تقرأ قائمة عملائها منه لن يتمكنوا من الاتصال، إلى أن تعيده إلى الوضع الافتراضي. تتحقق اللوحة مما تستطيع وتعيد النص السابق إذا لم تعمل النواة، لكنها لا تستطيع كشف إعداد يعمل ثم يتصرف بشكل خاطئ. · لا تملك هذه النواة ملف إعدادات. حالتها في نواة النظام عبر netlink أو تعمل داخل برنامج اللوحة نفسه. · لا تملك هذه النواة اتصالًا واردًا بعد. أضف لها اتصالًا واردًا أولًا، ثم عُد لتعديل إعدادها. · متجاوَز · العودة إلى الوضع الافتراضي · حفظ وتطبيق · حفظ هذا التجاوز وإعادة كتابة الملف وإعادة تشغيل النواة الآن؟ · محرر الإعدادات المتقدم · وحدة تحكم الإعداد · WireGuard المبهم، تم إنشاؤه باستخدام DKMS · أنفاق جهاز التوجيه مع IPsec الاختيارية · IKEv2/IPsec للعملاء الأصليين · الاتصال الهاتفي L2TP/IPsec للعملاء المحليين · وكيل Telegram MTProto · AnyConnect متوافق مع TLS VPN · OpenVPN عبر TCP/UDP مع ملفات تعريف ovpn · PPTP القديم للعملاء الأكبر سنًا · خدمة المصادقة المضمنة · بوابة SSH مدمجة في اللوحة · SSTP على HTTPS · النواة WireGuard · محرك توجيه حركة المرور Xray · معطل · تحرير التكوين · ممكّن · لا يزال يستخدم بواسطة %d الواردة. احذفهم أولاً. · إخفاء سجل الخطوات · الإدخالات · تهيئة الإعداد · مثبت · إعادة توجيه IP · iproute2 · وحدات النواة · نواة نظام التشغيل · السجلات · nftables · لا توجد سجلات متاحة حتى الآن. · قم بتثبيت المزيد من النوى على هذا المضيف. أي شيء تم تثبيته بالفعل يظل قيد التشغيل دون تغيير. · إضافة النوى · لا يوجد شيء لإظهاره هنا. · تم تحديد التثبيت · اختر مراكز VPN التي يجب تشغيلها على هذا الخادم. يتم تثبيت ما تختاره فقط، ويمكنك إضافة النوى أو إزالتها لاحقًا في أي وقت. تم تضمين Xray وRADIUS وSSH في اللوحة وهي متاحة دائمًا. · اختر النوى المراد تثبيتها · تم تحديد إلغاء التثبيت · قم بإزالة النوى من هذا المضيف. يتم ترك المتطلبات المشتركة مع المركز الذي تحتفظ به (IPsec، على سبيل المثال، تتم مشاركتها بواسطة L2TP وIKEv2) في مكانها. لا يمكن إزالة النواة ذات العناصر الداخلية حتى يتم حذفها. · إلغاء تثبيت النوى · حاضر · قم بتحميل وحدات kernel المطلوبة وقم بتمكين إعادة توجيه IP. آمنة للتشغيل مرارا وتكرارا. · أعد تشغيل برنامج الإعداد · هل تريد إعادة تشغيل الخادم الآن؟ سينقطع كل اتصال لمدة دقيقة تقريبًا أثناء إعادة تشغيله. · تفاصيل · Xray، OpenVPN، OpenConnect، SSTP وRADIUS لم تتأثر وتستمر في العمل. يظل L2TP وPPTP غير متصلين حتى تقوم بإعادة التشغيل. · لاحقًا · يتم التحميل بعد إعادة التشغيل · أعد التشغيل الآن · الحزمة المثبتة · يلزم إعادة التشغيل لإنهاء الإعداد · لا تقوم هذه النواة بشحن وحدات PPP/L2TP التي تحتاجها L2TP وPPTP. قام برنامج الإعداد بتثبيت نواة تقوم بذلك وتعيينها كتمهيد افتراضي. يقوم Linux فقط بتحميل الوحدات الجديدة تمامًا من تمهيد جديد، لذلك يلزم إعادة تشغيل واحدة للانتهاء. · جاري إعادة تشغيل الخادم · لن يكون من الممكن الوصول إلى اللوحة لمدة دقيقة تقريبًا، ثم تعود تلقائيًا. سيتم إعادة الاتصال بهذه الصفحة من تلقاء نفسها. · تحديث · إعادة تشغيل · قم بتشغيل برنامج الإعداد · اكتمل الإعداد · انتهى الإعداد مع وجود أخطاء؛ مراجعة الخطوات الفاشلة · قبل أن تتمكن مراكز VPN من التشغيل، يحتاج المضيف إلى إعداد لمرة واحدة. إنه آمن للتشغيل على أي توزيعة Linux ويمكن تكراره في أي وقت. · لم يتم إعداد الواجهة الخلفية لـ VPN بعد · إعداد الواجهة الخلفية لـ VPN... · يشارك متطلبات المضيف مع · عرض سجل الخطوات · فيها غلطة · خامل (بدون واردات) · غير مثبت · شغالة · متوقف · استخراج الشياطين المجمعة · تمكين إعادة توجيه IP · إعداد IPsec (شارون) · تحميل وحدات kernel · إيقاف · الحالة والتحكم في كل نواة الواجهة الخلفية · النظام / التزويد · إعدادات الأنوية · قم بإلغاء تحديد الكل · إلغاء تثبيت وحدة التحكم · إلغاء تثبيت Core · تمت إزالة النوى · يتم تقديم الخدمات الواردة من خلال النوى التي تقوم بإزالتها. اختر ما يجب فعله معهم: · احذف الوارد أيضًا · تتم إزالة العناصر الداخلية وعملائها جنبًا إلى جنب مع النواة. · احتفظ بالداخل · يظلون في القائمة ولكنهم يتوقفون عن العمل حتى يتم تثبيت النواة مرة أخرى. · لا تزال هذه النوى تحتوي على وحدات داخلية · تم الاحتفاظ به، لأن النواة لا تزال بحاجة إليه · إزالة النوى... · النسخة · مغلق · سجل مباشر · تشحن هذه اللوحة نواة Xray المثبتة والمصححة المجمعة في الملف الثنائي. غير مسموح بتغيير أو تحديث الإصدار الأساسي. · إعادة تشغيل كافة النوى

</details>

<a id="panel-template-18"></a>
<details>
<summary>form/client.html</summary>

[web/html/form/client.html](web/html/form/client.html)

تعليق · المستضيف · ابدأ بعد أول استخدام · المدة · تجديد تلقائي · تجديد تلقائي بعد انتهاء الصلاحية. (0 = تعطيل)(الوحدة: يوم) · سر · الوكيل الخارجي · تحديد IP · بيعطل الإدخال لو العدد زاد عن القيمة المحددة. (0 = تعطيل) · سجل IP · سجل تاريخ الـ IPs. (عشان تفعل الإدخال بعد التعطيل، امسح السجل) · امسح السجل · الإيميل · ادخل إيميل فريد. · مفعل · سيبها فاضية عشان ماتنتهيش · = غير محدود. (الوحدة: جيجابايت) · بورت · إعادة ضبط الترافيك · عشان تلاقي رابط الاشتراك، ادخل على 'التفاصيل'. وكمان ممكن تستخدم نفس الاسم لعدة عملاء. · ادخل ID شات Telegram. (استخدم '/id' في البوت) أو (@userinfobot) · إجمالي التدفق · كلمة المرور المصادقة · فارغ = عنوان ديناميكي · انقر للحصول على عناوين IP · استخدم عنوان ترحيل أو CDN في الروابط المصدرة لهذا الحساب. يؤدي هذا إلى تغيير الروابط، وليس مستمع الخادم. اترك معطلاً لاستخدام عنوان الخادم. · التسمية (اختياري)، على سبيل المثال. مكتب فرعي · الوكيل MTProto · يؤدي تغيير اسم المستخدم إلى تغيير بيانات اعتماد المصادقة. · معرف الدردشة Telegram · قم بتحديث التكوين على كل جهاز بعد تغيير اسم المستخدم هذا. · عنوان IPv4 العام لجهاز توجيه العميل. اتركه فارغًا للحصول على عنوان ديناميكي على النفق المشترك. · اسم مستخدم مصادقة NaiveProxy اختياري. اتركه فارغًا لاستخدام البريد الإلكتروني للحساب. يجب أن يكون اسم المستخدم فريدًا ضمن هذا الوارد. · أيام لكل جيجابايت · أصغر حساب الموزع ده يقدر ينشئه. · اختار التاريخ · منتهية الصلاحية · الاشتراك · الباسورد · ملاحظة · إعادة ضبط · أمان · استخدام · اسم المستخدم

</details>

<a id="panel-template-19"></a>
<details>
<summary>form/inbound.html</summary>

[web/html/form/inbound.html](web/html/form/inbound.html)

مفعل · المسمع IP · قبول · حدود الوصول · الحسابات · الإعلان عن مضيف أو منفذ مختلف للعملاء عن ذلك الذي يستمع إليه هذا المنفذ. · معطل · الوكيل الخارجي · كم عدد الأجهزة أو العناوين التي قد يحملها حساب واحد هنا، وماذا يحدث عند الحد الأقصى. · كيفية تحرك البايتات، بالإضافة إلى خيارات المقبس والقناع النهائي الذي يرافقها. · الهوية · منفذ IKE (UDP)، قياسي 500. يمكن للعملاء المخصصين استخدام منفذ مختلف؛ يجوز لكل وارد استخدام خاصته. · تحديد IP · استراتيجية حدود IP · يتم الاستماع · الحد الأقصى لعناوين IP المتزامنة لكل حساب على هذا الوارد. 0 = لا يوجد حد. يتجاوز حد IP الخاص بالعميل هذا الإعداد الافتراضي. تشترك الأجهزة الموجودة خلف NAT واحد في عنوان IP واحد ويتم احتسابه كواحد، لذا فإن هذا يعني استخدام الأحرف الاستهلالية وليس الأجهزة. · يستخدم معظم العملاء المنفذ 1701 · يستخدم معظم العملاء المنفذ 1723 · منقول · منفذ NAT-T · منفذ NAT-Traversal (UDP)، قياسي 4500. يُستخدم بمجرد اكتشاف NAT بين العميل والخادم. · الشبكة · الوارد الجديد · لم يتم إنشاؤه بعد. هذا هو ما تكتبه. · بورت · بروتوكول · خيارات خاصة بـ · الحصة والفواتير · رفض · أمان · منافذ منفصلة · إعدادات · استنشاق · SSTP أنفاق PPP عبر TLS؛ يتصل العميل عبر TLS على منفذ TCP هذا. يستخدم معظم العملاء المنفذ 443 (منفذ HTTPS). · يتم تخزينه في الصف الوارد، ونفس الشيء في كل بروتوكول. · TCP وUDP هما وسيلة نقل مختلفة، لذا يمكن لكليهما ربط رقم المنفذ نفسه. إيقاف (افتراضي): يتشاركون في منفذ واحد. On: امنح TCP منفذًا خاصًا بها. · يتم تسليم العناوين والمحللات الواردة إلى عملائها. · الشهادة والأسرار التي يتم المصادقة عليها من خلال هذا البروتوكول. · TLS وREALITY والشهادة التي يقدمها هذا البريد الوارد. · نقل · منفذ UDP الذي تستمع إليه واجهة AmneziaWG. 51821 هو التقليد، ولكن كل عدد وارد هو واجهة خاصة به ويحتاج إلى منفذ خاص به، لذا يجب أن تختلف الواردات الإضافية. · منفذ UDP الذي تستمع إليه واجهة WireGuard. 51820 هو التقليد، ولكن كل wg-c وارد له واجهة خاصة به ويحتاج إلى منفذ خاص به، لذلك يجب أن تختلف الواردات الإضافية. · ما يقرأه المركز من الاتصال لتوجيهه. · ما يسمى هذا الوارد وأين يستمع. · عندما يكون الحساب بالفعل عند حد IP الخاص به ويتصل عنوان IP الجديد للعميل: ارفض الحساب الجديد، أو اقبله وافصل عنوان IP الأقدم لهذا الحساب (جميع اتصالاته). ينطبق على كل حساب على هذا الوارد. · المدة · آخر إعادة تعيين · سيبها فاضية عشان ماتنتهيش · = غير محدود. (الوحدة: جيجابايت) · سيبها فاضية لو عايز تستمع على كل الـ IPs · يومياً · كل ساعة · شهرياً · أبداً · أسبوعياً · إعادة تعيين عداد حركة المرور تلقائيًا في فترات محددة · إعادة تعيين حركة المرور · طبّق بعد · حدّد سرعة ثابتة لكل حساب على الـ inbound ده. الحد بيتطبق لكل حساب لوحده: كل عميل بياخد نصيبه بالسرعة دي، مش حصة مشتركة بينهم. · التنزيل · سرعة التنزيل لكل حساب، بالـ KB/s. 0 = بلا حدود. · = حدّد من البداية. (الوحدة: GB) · اضبط سرعة التنزيل والرفع كل واحدة لوحدها. لما يبقى مقفول، نفس السرعة بتحدّ كل اتجاه لوحده (مش المجموع). · فصل الاتجاهين · حد السرعة · الرفع · سرعة الرفع لكل حساب، بالـ KB/s. 0 = بلا حدود. · السرعة · السرعة لكل حساب، بالـ KB/s. بتحدّ التنزيل والرفع كل واحد لوحده بنفس السرعة. 0 = بلا حدود. · إجمالي التدفق · احسب الترافيك بمعدل أعلى بعد ما العميل يعدي حد معين. الترافيك اللي تحت الحد بيتحسب عادي. · = طبّق على كل الترافيك. (الوحدة: GB) · مضاعف الترافيك · المضاعف · كام مرة يتحسب الترافيك اللي بعد الحد من حصة العميل. مثلاً، 2 بيحسب 10 MB استهلاك على أنها 20 MB. · منفذ TCP · منفذ يو دي بي · هذا الخادم · الخادم / الموقع · اختار التاريخ · ملاحظة

</details>

<a id="panel-template-20"></a>
<details>
<summary>form/inbound_legacy.html</summary>

[web/html/form/inbound_legacy.html](web/html/form/inbound_legacy.html)

مفعل · المسمع IP · قبول · معطل · منفذ IKE (UDP)، قياسي 500. يمكن للعملاء المخصصين استخدام منفذ مختلف؛ يجوز لكل وارد استخدام خاصته. · تحديد IP · استراتيجية حدود IP · الحد الأقصى لعناوين IP المتزامنة لكل حساب على هذا الوارد. 0 = لا يوجد حد. يتجاوز حد IP الخاص بالعميل هذا الإعداد الافتراضي. تشترك الأجهزة الموجودة خلف NAT واحد في عنوان IP واحد ويتم احتسابه كواحد، لذا فإن هذا يعني استخدام الأحرف الاستهلالية وليس الأجهزة. · يستخدم معظم العملاء المنفذ 1701 · يستخدم معظم العملاء المنفذ 1723 · منفذ NAT-T · منفذ NAT-Traversal (UDP)، قياسي 4500. يُستخدم بمجرد اكتشاف NAT بين العميل والخادم. · بورت · رفض · منافذ منفصلة · SSTP أنفاق PPP عبر TLS؛ يتصل العميل عبر TLS على منفذ TCP هذا. يستخدم معظم العملاء المنفذ 443 (منفذ HTTPS). · TCP وUDP هما وسيلة نقل مختلفة، لذا يمكن لكليهما ربط رقم المنفذ نفسه. إيقاف (افتراضي): يتشاركون في منفذ واحد. On: امنح TCP منفذًا خاصًا بها. · منفذ UDP الذي تستمع إليه واجهة AmneziaWG. 51821 هو التقليد، ولكن كل عدد وارد هو واجهة خاصة به ويحتاج إلى منفذ خاص به، لذا يجب أن تختلف الواردات الإضافية. · منفذ UDP الذي تستمع إليه واجهة WireGuard. 51820 هو التقليد، ولكن كل wg-c وارد له واجهة خاصة به ويحتاج إلى منفذ خاص به، لذلك يجب أن تختلف الواردات الإضافية. · عندما يكون الحساب بالفعل عند حد IP الخاص به ويتصل عنوان IP الجديد للعميل: ارفض الحساب الجديد، أو اقبله وافصل عنوان IP الأقدم لهذا الحساب (جميع اتصالاته). ينطبق على كل حساب على هذا الوارد. · المدة · آخر إعادة تعيين · سيبها فاضية عشان ماتنتهيش · = غير محدود. (الوحدة: جيجابايت) · سيبها فاضية لو عايز تستمع على كل الـ IPs · يومياً · كل ساعة · شهرياً · أبداً · أسبوعياً · إعادة تعيين عداد حركة المرور تلقائيًا في فترات محددة · إعادة تعيين حركة المرور · طبّق بعد · حدّد سرعة ثابتة لكل حساب على الـ inbound ده. الحد بيتطبق لكل حساب لوحده: كل عميل بياخد نصيبه بالسرعة دي، مش حصة مشتركة بينهم. · التنزيل · سرعة التنزيل لكل حساب، بالـ KB/s. 0 = بلا حدود. · = حدّد من البداية. (الوحدة: GB) · اضبط سرعة التنزيل والرفع كل واحدة لوحدها. لما يبقى مقفول، نفس السرعة بتحدّ كل اتجاه لوحده (مش المجموع). · فصل الاتجاهين · حد السرعة · الرفع · سرعة الرفع لكل حساب، بالـ KB/s. 0 = بلا حدود. · السرعة · السرعة لكل حساب، بالـ KB/s. بتحدّ التنزيل والرفع كل واحد لوحده بنفس السرعة. 0 = بلا حدود. · إجمالي التدفق · احسب الترافيك بمعدل أعلى بعد ما العميل يعدي حد معين. الترافيك اللي تحت الحد بيتحسب عادي. · = طبّق على كل الترافيك. (الوحدة: GB) · مضاعف الترافيك · المضاعف · كام مرة يتحسب الترافيك اللي بعد الحد من حصة العميل. مثلاً، 2 بيحسب 10 MB استهلاك على أنها 20 MB. · منفذ TCP · منفذ يو دي بي · هذا الخادم · الخادم / الموقع · اختار التاريخ · بروتوكول · ملاحظة

</details>

<a id="panel-template-21"></a>
<details>
<summary>form/outbound.html</summary>

[web/html/form/outbound.html](web/html/form/outbound.html)

تمويه · عملاء · تشفير · المستضيف · مفيش · الإيميل · UUID · النسخة · التدفق · نبضات القلب · اسم الواجهة · عشوائي · TCP البقاء في وضع الخمول (بالثواني) · الفاصل الزمني للبقاء على قيد الحياة TCP (بالثواني) · TCP مهلة البيانات غير المعترف بها (ملي ثانية) · النوع · العنوان · الفاصل · عميل · الشبكة · بورت · المفتاح العام · بدون ترويسة gRPC · أقصى تزامن · أقصى عدد اتصالات · العمل · استراتيجية ميناء العنوان · يتطلب TUIC ALPN غير فارغ. استخدم h3. · تنطبق على · صفيف · كلمة المرور المصادقة · السلطة · BBR (تلقائي) · البيانات الثنائية · سرعة تنزيل Brutal · سرعة رفع Brutal · قواعد المجال المفصولة بفواصل، على سبيل المثال. المجال: example.com، كامل: example.com · التزامن · الازدحام · جدول مخصص · الجداول المخصصة · CWND المضاعف · تصحيح · تأخير · تأخير (مللي ثانية) · وكيل المسجل · تعطيل المسار MTU Dis · الوصلة الهابطة (MB/s) · سرعة التحميل · قائمة التكوين ECH · أدخل بصمات الأصابع SHA256 (base64) · فرض خوارزمية Brutal · جزء · رأس مخصص · رأس DNS · رأس DTLS 1.2 · رأس SRTP · رأس uTP · رأس فيديو WeChat · رأس WireGuard · فترة نبضات القلب · الفاصل الزمني للقفز (ق) · منافذ هوب · مهلة الجلسة الخاملة، بالثواني. اتركه فارغًا لمدة 30. يجب أن تتجاوز القيمة 5؛ تستبدل مكتبة الجلسة القيم الأصغر بـ 30. · الحد الأدنى لعدد جلسات الخمول لتكون جاهزة لإعادة الاستخدام. كل يستهلك الذاكرة والاتصال. اتركه فارغًا للافتراضي. · الفاصل الزمني للتحقق من جلسات الخمول، في ثوان. اتركه فارغًا لمدة 30. يجب أن تتجاوز القيمة 5. لا يلزم أن يتطابق إعداد العميل هذا مع الخادم. · فحص الخمول · مهلة الخمول · نافذة init Conn · استقبال الاتصال الأولي · تلقي تدفق التهيئة · نافذة التدفق الأولية · عناوين IP المحظورة · ابق على قيد الحياة · فترة البقاء على قيد الحياة · الحفاظ على الفترة (الفترات) · الفاصل الزمني Keepalive، بالثواني. اتركه فارغًا للإعداد الافتراضي الأساسي وهو 10. · الطول · نافذة ماكس كون · تلقي ماكس اتصال · الحد الأقصى لكل بايت مشاركة · الحد الأقصى لمهلة (فترات) الخمول · ماكس التدفقات الواردة · الحد الأقصى لأوقات الطلب · الحد الأقصى للثواني القابلة لإعادة الاستخدام · ماكس مرات إعادة الاستخدام · ماكس نافذة الإرسال · ماكس سبليت · تلقي ماكس ستريم · نافذة ماكس ستريم · الحد الأدنى من الخمول · الحد الأدنى للفاصل الزمني للتحميل (مللي ثانية) · mKCP الأصلي · التحقق من mldsa65 · الوضع · وضع متعدد · يجب أن يتطابق ALPN مع الخادم. استخدم h3 ما لم يتم تكوين الخادم بطريقة أخرى. يؤدي عدم التطابق إلى فشل مصافحة TLS. · يستخدم الوضع الأصلي مخططات بيانات QUIC لـ UDP. يحمل الوضع السريع UDP عبر تدفقات QUIC الموثوقة؛ قد يؤدي فقدان الحزمة إلى تأخير الحزم اللاحقة. · لا نواة تون · لا إعادة الاستخدام · الضوضاء · ضوضاء · كلمة مرور التشويش · اسم مستخدم NaiveProxy منفصل اختياري. اتركه فارغًا لاستخدام البريد الإلكتروني للحساب كاسم مستخدم HTTP Basic. · افتح جلسة عمل جديدة لكل اتصال بدلاً من إعادة استخدام جلسة خاملة. يؤدي هذا إلى إضافة مصافحة ويمكن أن يساعد عندما يتعامل الخادم أو جهاز الشبكة مع إعادة استخدام الجلسة بشكل غير صحيح. · الحزمة · الحزم · الحشو ماكس · الحشو دقيقة · أقرانهم · اختراق · قم بتثبيت مفتاح مضيف خادم SSH باستخدام بصمة SHA256 أو MD5 القديمة. اتركه فارغًا للوثوق بالمفتاح الأول الذي تمت ملاحظته، والذي تم تسجيله لتثبيته لاحقًا. المفتاح المثبت غير المتطابق يرفض الاتصال. · تم تثبيت سيرت النظير Sha256 · خوارزمية التحكم في الازدحام QUIC. يجب أن يدعمه الخادم؛ قد تختلف الخوارزميات المحددة حسب الاتجاه. · QUIC المعلمات · نطاق الراند · إعادة التوجيه · محفوظة · الحلول · نوع الاستجابة · علامة الطريق · القواعد · أرسل الطلب الأول مع مصافحة TLS لحفظ رحلة واحدة ذهابًا وإيابًا. هذا الطلب الأول قابل للإعادة. يتم التمكين فقط عندما يدعمه الخادم. · إشارة اسم الخادم · الخوادم · قصير ID · نوع q مفرد (على سبيل المثال 28) أو قائمة/range (على سبيل المثال 1,3,23-24) · سلسلة · أقنعة TCP · البريد الإلكتروني للحساب على الخادم، يستخدم لحساب حركة المرور. وهو أيضًا اسم مستخدم HTTP الأساسي الافتراضي. · UDP هوب · UDP الفاصل الزمني الأقصى (s) · UDP الفاصل الزمني للقفز (الدقائق) · منفذ UDP هوب · أقنعة UDP · UDP على TCP · تتابع UDP · الإرسال (MB/s) · 0 (وضع BBR)، على سبيل المثال، 100 ميجابت في الثانية · 0 = الافتراضي · التحقق من شهادة النظير بالاسم · Vision الاتصال المسبق · Vision البذور · نقل HTTP للعميل: يستخدم TCP HTTP/2 عبر TLS؛ يستخدم UDP HTTP/3 عبر QUIC ويتطلب UDP عاملاً. يجب أن يدعم الخادم وسائل النقل المحددة. يؤدي هذا أيضًا إلى تحديث إعدادات النقل وALPN. · العمال · X- بايتات الحشو · كائن XHTTP · التزامن xudp · احتفظ بالمخزون · MUX · اسم الخدمة · استراتيجية الموازن · دومين · تم التجاهل أثناء تعيين وكيل المتصل: يأخذ وكيل المتصل الأسبقية ولا يتم ربط الواجهة أبدًا. · رابط · أرسل من خلال · الخادم · عنوان خادم SSH · المصادقة · المفتاح الخاص · دبوس مفتاح المضيف · عبارة المرور الرئيسية · الباسورد · منفذ SSH · الحالة · اسم المستخدم · تاج · تاج فريد · قم بإزالة السر المخزن · استيراد من ملف · اختر ملفًا · يؤدي تغيير نوع النفق إلى استبدال هذا النفق. يجب إدخال كل حقل مرة أخرى، بما في ذلك المفاتيح وكلمات المرور، لأن تلك المخزنة تنتمي إلى البروتوكول السابق. · افتح الإعدادات الأساسية · هذا الصادر مثبت بالفعل على جهاز النفق، لذا اتركه فارغًا إلا إذا كنت بحاجة إلى عنوان مصدر محدد. يجب أن يكون بعد ذلك عنوانًا يحمله النفق نفسه؛ يتم تجاهل أي شيء آخر، بما في ذلك اسم المضيف، ويتم استخدام النفق كما هو. · حالة النفق · عناصر مفصولة بفواصل · عناوين IP المسموح بها · استراتيجية الدومين · النهاية · المفتاح المشترك · المفتاح السري · مسار · بروتوكول · إعادة ضبط · أمان · نقل

</details>

<a id="panel-template-22"></a>
<details>
<summary>form/protocol/anytls.html</summary>

[web/html/form/protocol/anytls.html](web/html/form/protocol/anytls.html)

عدد العملاء · تمويه لأحجام تسجيل TLS للسجلات القليلة الأولى للجلسة، وهو الجزء الذي يمكن للرقيب قياسه دون فك تشفير أي شيء. كل سطر عبارة عن قاعدة واحدة: "stop=N" ينهي الحشو بعد السجل Nth، ويعطي "N=min-max" نطاق الحجم الذي تم إدخال N فيه (تقسم الفواصل سجلًا واحدًا إلى عدة). نظام الخادم هو النظام المعتمد، لذلك يتم تسليم هذا العميل الذي يتصل بنظام مختلف أثناء المصافحة. اتركه فارغًا ما لم يكن لديك سبب: الإعداد الافتراضي المدمج هو النظام الذي يستخدمه الجميع، والنظام الفريد هو في حد ذاته بصمة. · قاعدة واحدة لكل سطر. الفراغ ليس "بدون حشوة": فهو يعني المخطط الافتراضي المدمج، وهو ما يجب أن تظل عليه معظم عمليات النشر. · مخطط الحشو · الباسورد · عميل · الإيميل · يتطلب AnyTLS تشفير TLS. يعتبر مستمع النص العادي A مناسبًا فقط خلف فاصل TLS الموثوق به. يؤدي تعريضه مباشرة إلى الإنترنت إلى إزالة التشفير والتمويه. · لا يقوم Clash وmihomo بتصدير مجموعة AnyTLS غير المدعومة. استخدم TCP مع TLS لهؤلاء العملاء. تظل الاشتراكات الأولية متاحة للعملاء المتوافقين. · هذا الوارد لا يفعل TLS

</details>

<a id="panel-template-23"></a>
<details>
<summary>form/protocol/awg.html</summary>

[web/html/form/protocol/awg.html](web/html/form/protocol/awg.html)

المستضيف · قبول · السماح للعملاء المتصلين بالوصول إلى بعضهم البعض · الوصول أيضًا إلى عملاء الواردين الآخرين (يجب على كلا الواردين تمكين هذا) · نقطة (نقاط) النهاية البديلة (مضيف الترحيل/CDN: المنفذ) مكتوبة في تكوين العميل الذي تم إنشاؤه وQR بدلاً من عنوان هذا الخادم. العملاء يطلبون أول من يعمل. اتركه لاستخدام مضيف اللوحة. · يتم تعيينه تلقائيًا عند الحفظ · كتلة متجاورة تتم إدارتها تلقائيًا. ينمو تلقائيًا عند إضافة العملاء. · عميل لعميل · عبور للداخل · معلمات تشويش DPI. يجب أن تتطابق هذه العناصر مع العميل، حيث يتم تضمين التكوين الذي تم إنشاؤه وQR تلقائيًا، لذلك نادرًا ما تحتاج إلى لمسها. يتم سك الرؤوس السحرية (H1-H4) بواسطة الخادم. · الوكيل الخارجي · نطاق IP · المفتاح المشترك مسبقًا · رفض · المفتاح العام للخادم · حد المستخدم · استراتيجية حدود المستخدم · عندما يكون الحساب قد وصل بالفعل إلى حد الجهاز الخاص به ويتصل جهاز آخر: ارفض الجهاز الجديد، أو اقبله وافصل أقدم جهاز لذلك الحساب. · بورت · حماية إضافية متماثلة اختيارية. يقوم الخادم بإنشاء مفتاح مشترك مسبقًا لكل حساب؛ لا يوجد مفتاح يدوي مطلوب. · فتحات الجهاز لكل حساب. تحصل كل فتحة على مفاتيحها وتكوينها ونفق IP الخاص بها. استخدم تكوينًا منفصلاً على كل جهاز؛ إعادة استخدام تكوين واحد يشترك في فتحة واحدة. · عدد الحزم غير المرغوب فيها التي تم إرسالها قبل تأكيد اتصال AmneziaWG. · تم إضافة البيانات غير المرغوب فيها مسبقًا إلى حزمة المصافحة الأولية. · تم إضافة البيانات غير المرغوب فيها إلى استجابة المصافحة. · الرأس الذي أنشأه الخادم لحزمة ملفات تعريف الارتباط. · الرأس الذي أنشأه الخادم للمصافحة الأولية. · الرأس الذي أنشأه الخادم للاستجابة للمصافحة. · الرأس الذي أنشأه الخادم لحزم النقل. · الحد الأقصى لحجم الحزمة غير المرغوب فيها، بالبايت. · الحد الأدنى لحجم الحزمة غير المرغوب فيها، بالبايت. · يتم إنشاء المفتاح العام للخادم تلقائيًا عند حفظ الوارد. · ملاحظة

</details>

<a id="panel-template-24"></a>
<details>
<summary>form/protocol/dokodemo.html</summary>

[web/html/form/protocol/dokodemo.html](web/html/form/protocol/dokodemo.html)

بورت الوجهة · الشبكة · بورت · خريطة البورت · عنوان الهدف · اتبع إعادة التوجيه

</details>

<a id="panel-template-25"></a>
<details>
<summary>form/protocol/gre.html</summary>

[web/html/form/protocol/gre.html](web/html/form/protocol/gre.html)

0 = النواة الافتراضية · السماح للعملاء المتصلين بالوصول إلى بعضهم البعض · السماح بالملفات غير المشفرة · اقبل أيضًا GRE ملفوفًا في UDP (FOU)، للأقران الذين يقفون خلف NAT الذين لا يمكنهم تمرير البروتوكول 47. LINUX وOPENWRT فقط: لا تقوم MikroTik وCisco وKeenetic بتنفيذ FOU، ولهذا السبب يكون هذا منفصلاً عن محول IPsec بدلاً من تجميعه معه. الأقران الذين لا يستخدمونه لا يتأثرون. يتطلب ملء عنوان IP العام للنظير في الحساب: يتم دائمًا تقديم النظير الذي يُترك فارغًا (ديناميكي) عبر GRE العادي، لأن حركة المرور المغلفة بـ UDP لا تحمل أي شيء يمكن للخادم تعلم عنوان متغير منه. · الوصول أيضًا إلى عملاء الواردين الآخرين (يجب على كلا الواردين تمكين هذا) · يتم تعيينه تلقائيًا عند الحفظ · كتلة متجاورة تتم إدارتها تلقائيًا. ينمو تلقائيًا عند إضافة العملاء. · عميل لعميل · عبور للداخل · منفذ FOU · نطاق IP · IPsec PSK · استمر في قبول الأنفاق التي تصل بدون IPsec. قم بإيقاف تشغيل هذا للمطالبة بالتشفير: يتم بعد ذلك إسقاط حزم البروتوكول 47 العارية، لذلك يتوقف أي جهاز توجيه لا يزال مكونًا لـ GRE العادي عن العمل. اتركه قيد التشغيل أثناء ترحيل العملاء الحاليين. · اترك عند 0 للسماح للنواة بالاختيار، وهو ما يكون صحيحًا دائمًا تقريبًا: تختلف القيمة الصحيحة لكل وضع (1476 لـ GRE العادي، أقل تحت FOU أو IPsec) وتعرف kernel بالفعل أي واحد ينطبق. لا يتفاوض GRE مع MTU، لذا قم بتعيينه على جهاز التوجيه أيضًا إذا قمت بتجاوزه. · TTL الخارجي للحزم المغلفة. · أجهزة التوجيه النظيرة · تغليف UDP · منفذ UDP الذي يربطه مستمع FOU. يجب أن يتطابق مع encap-dport على النظير. · حد المستخدم · لف النفق في IPsec (وضع النقل ESP) على البرنامج الخفي strongSwan الخاص باللوحة. يوجد على جهاز التوجيه نظير IPsec بالإضافة إلى سياسة بروتوكول GRE مع النفق = لا. · يُسمح بأجهزة التوجيه النظيرة لكل حساب. يستخدم كل عنوان نفق واحد. قم بتكوين عنوان IP العام لكل نظير على حساب العميل. الصفر يحتفظ بـ 16 مكانًا؛ الحد الأقصى 64. · المفتاح المشترك مسبقًا لمصادقة جهاز التوجيه. يتم إنشاء المفتاح تلقائيًا؛ استبدله إذا كنت بحاجة إلى مفتاح مختلف. · FOU (تغليف UDP) · مفتاح IPsec المشترك مسبقًا · IPsec

</details>

<a id="panel-template-26"></a>
<details>
<summary>form/protocol/http.html</summary>

[web/html/form/protocol/http.html](web/html/form/protocol/http.html)

السماح بالشفافية · الباسورد · اسم المستخدم

</details>

<a id="panel-template-27"></a>
<details>
<summary>form/protocol/hysteria.html</summary>

[web/html/form/protocol/hysteria.html](web/html/form/protocol/hysteria.html)

عدد العملاء · المصادقة · عميل · الإيميل · نسخة

</details>

<a id="panel-template-28"></a>
<details>
<summary>form/protocol/ikev2.html</summary>

[web/html/form/protocol/ikev2.html](web/html/form/protocol/ikev2.html)

المستضيف · مفيش · قبول · أعلن عن عنوان خادم بديل (مضيف ترحيل / إعادة توجيه المنفذ) في بيانات الاعتماد المصدرة ومعلومات الحساب بدلاً من مضيف اللوحة. أضف إدخالاً واحدًا لكل نقطة نهاية. · السماح للعملاء المتصلين بالوصول إلى بعضهم البعض · الوصول أيضًا إلى عملاء الواردين الآخرين (يجب على كلا الواردين تمكين هذا) · يتم تعيينه تلقائيًا عند الحفظ · وضع المصادقة · كتلة متجاورة تتم إدارتها تلقائيًا (10.6.x). ينمو تلقائيًا عند إضافة العملاء. · مصدر الشهادة · عميل لعميل · المحتوى · عبور للداخل · EAP-MSCHAPv2 (اسم المستخدم/كلمة المرور) · الوكيل الخارجي · إنشاء · إنشاء شهادة موقعة ذاتيًا · كيفية مصادقة العملاء. يستخدم EAP-MSCHAPv2 اسم المستخدم/كلمة المرور الخاصة بكل حساب. يستخدم PSK سرًا واحدًا مشتركًا للجميع. يتطلب EAP-TLS شهادة عميل لكل جهاز. · نطاق IP · الشهادة المتبادلة (EAP-TLS) · مسار · PSK (سر مشترك) · رفض · شهادة TLS · حد المستخدم · استراتيجية حدود المستخدم · عندما يكون الحساب قد وصل بالفعل إلى حد الجهاز الخاص به ويتصل جهاز آخر: ارفض الجهاز الجديد، أو اقبله وافصل أقدم جهاز لذلك الحساب. · بورت · الشهادة · الكشف التلقائي عن خادم IP · مسار الشهادة · المسار الرئيسي · عنوان الخادم (SAN) · شهادة الخادم · مفتاح الخادم · سر مشترك لجميع العملاء · الحد الأقصى من الأجهزة المتزامنة لكل حساب، ولكل منها عنوان IP الخاص بها. الافتراضي 10، والحد الأقصى 64. الصفر يحتفظ بـ 16 عنوان IP لكل حساب ولا يعني أنه غير محدود. · استخدم مسارات شهادة TLS الخاصة باللوحة · تستخدم جميع الأجهزة نفس المفتاح المشترك مسبقًا. يحتوي هذا الوارد على حساب واحد يمتلك التوجيه وحصة حركة المرور وحدود الأجهزة. قم بتحرير هذا الحساب بشكل طبيعي؛ لا تدخل الأجهزة أسماء مستخدمين أو كلمات مرور منفصلة. · يستخدم PSK مفتاحًا مشتركًا واحدًا لكل جهاز · منتهية الصلاحية · موقّعة ذاتياً · المفتاح المشترك مسبقًا · ملاحظة

</details>

<a id="panel-template-29"></a>
<details>
<summary>form/protocol/l2tp.html</summary>

[web/html/form/protocol/l2tp.html](web/html/form/protocol/l2tp.html)

المستضيف · قبول · أعلن عن عنوان خادم بديل (مضيف ترحيل / إعادة توجيه المنفذ) في بيانات الاعتماد المصدرة ومعلومات الحساب بدلاً من مضيف اللوحة. أضف إدخالاً واحدًا لكل نقطة نهاية. · السماح للعملاء بالاتصال بدون تشفير IPsec (L2TP الخام على المنفذ 1701) · السماح للعملاء المتصلين بالوصول إلى بعضهم البعض · السماح بالخام (بدون PSK) · الوصول أيضًا إلى عملاء الواردين الآخرين (يجب على كلا الواردين تمكين هذا) · عميل لعميل · عبور للداخل · الوكيل الخارجي · نطاق IP · IPsec PSK · رفض · حد المستخدم · استراتيجية حدود المستخدم · عندما يكون الحساب قد وصل بالفعل إلى حد الجهاز الخاص به ويتصل جهاز آخر: ارفض الجهاز الجديد، أو اقبله وافصل أقدم جهاز لذلك الحساب. · بورت · اتركه فارغًا لتعيين نطاق تلقائيًا. تتم إضافة نطاق جديد عندما يكون النطاق الحالي ممتلئًا. · الحد الأقصى من الأجهزة المتزامنة لكل حساب، ولكل منها عنوان IP الخاص بها. الافتراضي 10، والحد الأقصى 64. الصفر يحتفظ بـ 16 عنوان IP لكل حساب ولا يعني أنه غير محدود. · IPsec · المفتاح المشترك مسبقًا · ملاحظة

</details>

<a id="panel-template-30"></a>
<details>
<summary>form/protocol/mtproto.html</summary>

[web/html/form/protocol/mtproto.html](web/html/form/protocol/mtproto.html)

المستضيف · نقطة (نقاط) النهاية البديلة (مضيف تتابع/CDN: منفذ) مكتوبة في روابط tg:// الخاصة بكل حساب بدلاً من عنوان هذا الخادم. يستخدم الحساب الذي لديه مجموعة الوكيل الخارجي الخاصة به ذلك بدلاً من ذلك. اتركه لاستخدام مضيف اللوحة. · الوكيل الخارجي · بورت · لا يحتسب وسم الإعلان إلا إذا مرت حركة البيانات عبر مرحلات تليجرام الوسيطة، وهذا المسار خاصية لعملية الوكيل نفسها. وطالما كان الوسم مضبوطا فإن كل الحسابات على هذا الاتصال الوارد تخرج مباشرة من هذا الخادم ولا تنطبق عليها أي من قواعد التوجيه الصادرة لديك. يشتق تليجرام مفتاح جلسة الوكيل الوسيط من عنوان ومنفذ الخروج لهذا الخادم، لذا فإن إرسال تلك الحركة عبر Xray يغير المنفذ ويكسر المصافحة. امسح وسم الإعلان لتوجيه هذا الاتصال الوارد عبر Xray. · وسم الإعلان يوقف توجيه Xray لهذا الاتصال الوارد · الوضع الكلاسيكي · النقل المموه الأصلي (بدون بادئة في السر). مدعوم على نطاق واسع لكنه الأسهل على أنظمة الفحص العميق في التعرف عليه. إيقافه يعني أن الوكيل يرفض السر العادي. · الوضع الآمن (dd) · وضع الحشو العشوائي (بادئة dd في السر). يخفي أنماط أطوال الحزم عن أنظمة الفحص العميق. · وضع FakeTLS (ee) · FakeTLS (بادئة ee في السر): تبدو حركة البيانات كجلسة HTTPS عادية إلى النطاق أدناه. وهو الوضع الأكثر مقاومة للحجب. · نطاق FakeTLS · النطاق الذي تنتحله روابط FakeTLS، وهو مشفر داخل كل سر ee في هذا الاتصال الوارد. اختر موقع HTTPS حقيقيا ويمكن الوصول إليه ومقنعا وغير محجوب. تغييره يبطل روابط ee التي وزعتها بالفعل. · حد المستخدم · أقصى عدد لعناوين العملاء المتزامنة لكل حساب، ويطبقه الوكيل نفسه (يرفض الاتصال الزائد). القيمة الافتراضية هي 10، والقيمة 0 ليست بلا حد بل تسمح بـ 16. الأجهزة التي تتشارك عنوانا واحدا خلف NAT تحسب جهازا واحدا. · ملاحظة

</details>

<a id="panel-template-31"></a>
<details>
<summary>form/protocol/naive.html</summary>

[web/html/form/protocol/naive.html](web/html/form/protocol/naive.html)

عدد العملاء · 404 غير موجود · دليل على هذا الخادم، يعمل كموقع ثابت. فهو يحتاج إلى ملف Index.html أو يقوم المسار الجذري بإرجاع قائمة الدليل، وهو ما لا يفعله أي موقع ويب حقيقي. كل شيء في الدليل قابل للقراءة بشكل عام، لذا لا تشير إلى أي شيء لن تنشره. · الدليل · سلسلة ثابتة · حفلة تنكرية · الشبكة · الباسورد · نص الاستجابة · يتم إرجاعه حرفيًا لكل مسار، وبالتالي فإن الموقع بأكمله عبارة عن صفحة واحدة. جيد كعنصر نائب سريع، وضعيف مثل التمويه: من السهل اكتشاف المضيف الذي يجيب على كل عنوان URL بوحدات بايت متطابقة. · الوكيل العكسي · الملفات الثابتة · TCP، UDP (كلاهما) · الموقع المراد ترحيله. اختر اسمًا مناسبًا لاسم مضيف هذا الخادم، ويتم تحميله بسرعة ولا يتم حظره في حد ذاته حيثما يكون المستخدمون لديك: يتم جلب كل طلب غير مصادق عليه، بما في ذلك طلب الرقيب، مباشرة منه. يتم إجراء الطلبات من هذا الخادم، لذا فإن عنوانه هو ما يراه الموقع الرئيسي. · النوع · عنوان URL الرئيسي · اسم المستخدم · ما يحصل عليه الزوار غير المصادقين. 404 يُرجع عادي "لم يتم العثور عليه". تقدم الملفات الثابتة دليلاً من قرص هذا الخادم. يقوم Reverse Proxy بإحضار موقع حقيقي ونقله، وهو الخيار الأكثر إقناعًا والخيار الذي يمكنك اختياره إذا كان لديك موقع للإشارة إليه. تقوم السلسلة الثابتة بإرجاع نص معلب واحد لكل مسار. · إصدار HTTP الذي يتحدث به المستمع. يخدم TCP HTTP/2 عبر TLS، وهو ما يستخدمه العميل الساذج افتراضيًا وما يمتزج في كل مكان. يخدم UDP HTTP/3 عبر QUIC: أسرع على المسار مع فقدان البيانات، ولكن بعض الشبكات تخنق أو تحظر UDP/443 تمامًا. إن خدمة كليهما تتيح للعميل الاختيار والرجوع من تلقاء نفسه. · عميل · الإيميل · يستخدم NaiveProxy المصادقة الأساسية HTTP. ترميز Base64 ليس تشفيرًا. ينتمي مستمع النص العادي A فقط إلى فاصل TLS الموثوق به؛ يؤدي تعريضه للإنترنت إلى كشف كلمات مرور الحساب. · بدون TLS، يتم إرسال كل كلمة مرور للحساب بشكل واضح

</details>

<a id="panel-template-32"></a>
<details>
<summary>form/protocol/openconnect.html</summary>

[web/html/form/protocol/openconnect.html](web/html/form/protocol/openconnect.html)

المستضيف · مفيش · قبول · أعلن عن عنوان خادم بديل (مضيف ترحيل / إعادة توجيه المنفذ) في بيانات الاعتماد المصدرة ومعلومات الحساب بدلاً من مضيف اللوحة. أضف إدخالاً واحدًا لكل نقطة نهاية. · السماح للعملاء المتصلين بالوصول إلى بعضهم البعض · الوصول أيضًا إلى عملاء الواردين الآخرين (يجب على كلا الواردين تمكين هذا) · يتم تعيينه تلقائيًا عند الحفظ · كتلة متجاورة تتم إدارتها تلقائيًا (10.4.x). ينمو تلقائيًا عند إضافة العملاء. · مصدر الشهادة · عميل لعميل · المحتوى · عبور للداخل · الوكيل الخارجي · إنشاء شهادة موقعة ذاتيًا · نطاق IP · مسار · رفض · شهادة TLS · حد المستخدم · استراتيجية حدود المستخدم · عندما يكون الحساب قد وصل بالفعل إلى حد الجهاز الخاص به ويتصل جهاز آخر: ارفض الجهاز الجديد، أو اقبله وافصل أقدم جهاز لذلك الحساب. · بورت · الشهادة · مسار الشهادة · المسار الرئيسي · شهادة الخادم · مفتاح الخادم · الحد الأقصى من الأجهزة المتزامنة لكل حساب، ولكل منها عنوان IP الخاص بها. الافتراضي 10، والحد الأقصى 64. الصفر يحتفظ بـ 16 عنوان IP لكل حساب ولا يعني أنه غير محدود. · استخدم مسارات شهادة TLS الخاصة باللوحة · منتهية الصلاحية · موقّعة ذاتياً · ملاحظة

</details>

<a id="panel-template-33"></a>
<details>
<summary>form/protocol/openvpn.html</summary>

[web/html/form/protocol/openvpn.html](web/html/form/protocol/openvpn.html)

المستضيف · قبول · AEAD، حديث · جميع الأجهزة · السماح للعملاء المتصلين بالوصول إلى بعضهم البعض · الوصول أيضًا إلى عملاء الواردين الآخرين (يجب على كلا الواردين تمكين هذا) · يتم تعيينه تلقائيًا عند الحفظ · CBC، تراث · مصدر الشهادة · الشهادات · تكوين العميل · عميل لعميل · المحتوى · المحتوى: قم بلصق أو إنشاء PEM المخزن في اللوحة. مسارات الملفات: قم بتوجيه OpenVPN إلى ملفات الشهادات الموجودة بالفعل على الخادم - لا يتم إنشاء أو كتابة أي شيء. · عبور للداخل · مخصص · الوكيل الخارجي · مسارات الملفات · الاسم المألوف · إنشاء CA موقع ذاتيًا · نطاق IP · الاسم الموضح لملف التعريف المستورد في OpenVPN Connect، ومكتوب في .ovpn كـ `setenv FRIENDLY_NAME`. اتركه فارغًا لحذفه، وسيعود التطبيق إلى اسم الملف. · أجهزة جديدة · الأجهزة القديمة · رفض · تكوين TCP (.ovpn) · تكوين UDP (.ovpn) · حد المستخدم · استراتيجية حدود المستخدم · عندما يكون الحساب قد وصل بالفعل إلى حد الجهاز الخاص به ويتصل جهاز آخر: ارفض الجهاز الجديد، أو اقبله وافصل أقدم جهاز لذلك الحساب. · قم بتغليف قناة التحكم TLS في مفتاح مشترك مسبقًا، مما يخفي المصافحة عن المجسات. اختياري: قم بإيقاف تشغيله ولا حاجة إلى مفتاح. تغيير هذا في البث المباشر يعني أنه يجب على كل عميل إعادة استيراد ملفه الشخصي. · بورت · تم إنشاؤها تلقائيًا · تم إنشاؤه تلقائيًا من CA · كتلة العناوين المُدارة تلقائيًا. يستخدم UDP 10.2.x ويستخدم TCP النطاق 10.3.x المقابل. تنمو الكتلة مع إضافة العملاء. · ملف الشهادة CA · مفتاح CA · الوضع · شهادة الخادم · ملف شهادة الخادم · مفتاح الخادم · ملف مفتاح الخادم · الحد الأقصى من الأجهزة المتزامنة لكل حساب، ولكل منها عنوان IP الخاص بها. الافتراضي 10، والحد الأقصى 64. الصفر يحتفظ بـ 16 عنوان IP لكل حساب ولا يعني أنه غير محدود. · TLS-ملف مفتاح التشفير · شهادة CA · مفتاح tls-crypt · ملاحظة

</details>

<a id="panel-template-34"></a>
<details>
<summary>form/protocol/pptp.html</summary>

[web/html/form/protocol/pptp.html](web/html/form/protocol/pptp.html)

المستضيف · قبول · أعلن عن عنوان خادم بديل (مضيف ترحيل / إعادة توجيه المنفذ) في بيانات الاعتماد المصدرة ومعلومات الحساب بدلاً من مضيف اللوحة. أضف إدخالاً واحدًا لكل نقطة نهاية. · السماح للعملاء المتصلين بالوصول إلى بعضهم البعض · الوصول أيضًا إلى عملاء الواردين الآخرين (يجب على كلا الواردين تمكين هذا) · عميل لعميل · عبور للداخل · الوكيل الخارجي · نطاق IP · رفض · حد المستخدم · استراتيجية حدود المستخدم · عندما يكون الحساب قد وصل بالفعل إلى حد الجهاز الخاص به ويتصل جهاز آخر: ارفض الجهاز الجديد، أو اقبله وافصل أقدم جهاز لذلك الحساب. · بورت · اتركه فارغًا لتعيين نطاق تلقائيًا. تتم إضافة نطاق جديد عندما يكون النطاق الحالي ممتلئًا. · الحد الأقصى من الأجهزة المتزامنة لكل حساب، ولكل منها عنوان IP الخاص بها. الافتراضي 10، والحد الأقصى 64. الصفر يحتفظ بـ 16 عنوان IP لكل حساب ولا يعني أنه غير محدود. · ملاحظة

</details>

<a id="panel-template-35"></a>
<details>
<summary>form/protocol/shadowsocks.html</summary>

[web/html/form/protocol/shadowsocks.html](web/html/form/protocol/shadowsocks.html)

تشفير · عدد العملاء · الباسورد · عميل · الإيميل · الشبكة · إعادة ضبط

</details>

<a id="panel-template-36"></a>
<details>
<summary>form/protocol/socks.html</summary>

[web/html/form/protocol/socks.html](web/html/form/protocol/socks.html)

مفعل · الباسورد · اسم المستخدم

</details>

<a id="panel-template-37"></a>
<details>
<summary>form/protocol/ssh.html</summary>

[web/html/form/protocol/ssh.html](web/html/form/protocol/ssh.html)

المستضيف · قبول · نقطة (نقاط) النهاية البديلة (مضيف التتابع/CDN: المنفذ) المكتوبة في تكوين العميل الذي تم إنشاؤه بدلاً من عنوان هذا الخادم. اتركه لاستخدام مضيف اللوحة. · الوكيل الخارجي · تحديد IP · استراتيجية حدود IP · رفض · عندما يصل الحساب بالفعل إلى حد IP الخاص به ويتصل عنوان IP للعميل الجديد: ارفض الحساب الجديد، أو اقبله وافصل عنوان IP الأقدم لذلك الحساب (جميع جلساته). · بورت · الحد الأقصى لعناوين IP المصدر المتزامنة لكل حساب: افتراضي 10، بحد أقصى 64، صفر غير محدود. يتم احتساب الأجهزة الموجودة خلف NAT كعنوان IP واحد. عند الحد الأقصى، ارفض عنوان IP الجديد أو اطرد عنوان IP الأقدم. · ملاحظة

</details>

<a id="panel-template-38"></a>
<details>
<summary>form/protocol/sstp.html</summary>

[web/html/form/protocol/sstp.html](web/html/form/protocol/sstp.html)

المستضيف · مفيش · قبول · أعلن عن عنوان خادم بديل (مضيف ترحيل / إعادة توجيه المنفذ) في بيانات الاعتماد المصدرة ومعلومات الحساب بدلاً من مضيف اللوحة. أضف إدخالاً واحدًا لكل نقطة نهاية. · السماح للعملاء المتصلين بالوصول إلى بعضهم البعض · الوصول أيضًا إلى عملاء الواردين الآخرين (يجب على كلا الواردين تمكين هذا) · يتم تعيينه تلقائيًا عند الحفظ · كتلة متجاورة تتم إدارتها تلقائيًا (10.5.x). ينمو تلقائيًا عند إضافة العملاء. · مصدر الشهادة · عميل لعميل · المحتوى · عبور للداخل · الوكيل الخارجي · إنشاء شهادة موقعة ذاتيًا · نطاق IP · مسار · رفض · شهادة TLS · حد المستخدم · استراتيجية حدود المستخدم · عندما يكون الحساب قد وصل بالفعل إلى حد الجهاز الخاص به ويتصل جهاز آخر: ارفض الجهاز الجديد، أو اقبله وافصل أقدم جهاز لذلك الحساب. · بورت · الشهادة · مسار الشهادة · المسار الرئيسي · شهادة الخادم · مفتاح الخادم · الحد الأقصى من الأجهزة المتزامنة لكل حساب، ولكل منها عنوان IP الخاص بها. الافتراضي 10، والحد الأقصى 64. الصفر يحتفظ بـ 16 عنوان IP لكل حساب ولا يعني أنه غير محدود. · استخدم مسارات شهادة TLS الخاصة باللوحة · منتهية الصلاحية · موقّعة ذاتياً · ملاحظة

</details>

<a id="panel-template-39"></a>
<details>
<summary>form/protocol/trojan.html</summary>

[web/html/form/protocol/trojan.html](web/html/form/protocol/trojan.html)

عدد العملاء · الباسورد · عميل · الإيميل · احتياطيات · مسار

</details>

<a id="panel-template-40"></a>
<details>
<summary>form/protocol/tuic.html</summary>

[web/html/form/protocol/tuic.html](web/html/form/protocol/tuic.html)

عدد العملاء · UUID · مصافحة 0-RTT · مهلة المصادقة · التحكم في الازدحام · نبضات القلب · المدة التي قد يظل فيها الاتصال المفتوح حديثًا غير مصادق عليه قبل أن يقوم الخادم بإسقاطه. البيع القصير أمر جيد: فهو ما يمنع النظير غير المصادق من إبقاء حالة QUIC مفتوحة. ارفعها فقط إذا تم قطع اتصال العملاء الذين يسيرون بمسار بطيء جدًا قبل الانتهاء من المصادقة. · الفاصل الزمني بين حزم البقاء على قيد الحياة على اتصال خامل. هذه هي العناصر التي تحافظ على رسم خرائط NAT أو جدار الحماية حتى لا يختفي النفق الخامل بصمت. يعد Low أكثر قوة خلف NAT العدوانية ويكلف المزيد من البطارية وحركة المرور. · الباسورد · وحدة التحكم في الازدحام QUIC لهذا المستمع. عادةً ما يفوز BBR على مسار خاسر أو طويل المدى لأنه يسير على النطاق الترددي المقاس بدلاً من التراجع عن كل حزمة مفقودة، وهو ما يجعل TUIC يستحق الاستخدام في المقام الأول. Cubic هو الإعداد الافتراضي الآمن والمفهوم جيدًا ويطابق ما تفعله تدفقات TCP الخاصة بالشبكة. يعد New Reno أقدم وألطف، وهو مفيد بشكل أساسي عندما يزاحم BBR حركة المرور الأخرى على رابط صغير. · ثانية · مهلة UDP · عميل · الإيميل · مهلة الخمول من جانب الخادم لاقتران UDP. امنح وقتًا كافيًا للعبة الخاملة أو الجلسات الصوتية. · السماح للعميل العائد بإرسال طلبه الأول مع الحزمة الافتتاحية. يؤدي هذا إلى توفير رحلة واحدة ذهابًا وإيابًا، ولكن يمكن إعادة تشغيل الطلب الأول. تمكين فقط إذا كان العميل يدعم ذلك. · يجب على العملاء ضبط ALPN على h3 · يتطلب TUIC وجود h3 في ALPN. الروابط التي تم إنشاؤها تتضمن ذلك بالفعل. عند إدخال ملف تعريف يدويًا، قم بتعيين هذه القيمة لتجنب فشل المصافحة TLS.

</details>

<a id="panel-template-41"></a>
<details>
<summary>form/protocol/tun.html</summary>

[web/html/form/protocol/tun.html](web/html/form/protocol/tun.html)

اسم الواجهة · MTU IPv4 · تلقائي · الصادرة التلقائية · جدول التوجيه التلقائي · خوادم DNS · بوابة · وحدة النقل الأقصى. الحد الأقصى لحجم حزم البيانات. القيمة الافتراضية هي 1500 · اسم واجهة TUN. القيمة الافتراضية هي 'xray0' · مستوى المستخدم · ستستخدم جميع الاتصالات المُرسلة عبر هذا الإدخال مستوى المستخدم هذا. القيمة الافتراضية هي 0

</details>

<a id="panel-template-42"></a>
<details>
<summary>form/protocol/vless.html</summary>

[web/html/form/protocol/vless.html](web/html/form/protocol/vless.html)

تشفير · مفيش · عدد العملاء · واضح · التدفق · احصل على مفاتيح جديدة · ML-KEM-768 (ما بعد الكم) · عشوائي · إعادة ضبط · VLESS عبر TLS أو REALITY على وسيلة نقل TCP يريد xtls-rprx-vision. اتركه على لا شيء لأي وسيلة نقل أخرى. · X25519 (ليس ما بعد الكم) · عميل · إعدادات العميل · إعدادات البروتوكول التي تنطبق على كل حساب يعمل على هذا الإدخال. · الإيميل · احتياطيات · Vision البذور · المصادقة · مسار

</details>

<a id="panel-template-43"></a>
<details>
<summary>form/protocol/vmess.html</summary>

[web/html/form/protocol/vmess.html](web/html/form/protocol/vmess.html)

عدد العملاء · عميل · الإيميل · أمان

</details>

<a id="panel-template-44"></a>
<details>
<summary>form/protocol/wgc.html</summary>

[web/html/form/protocol/wgc.html](web/html/form/protocol/wgc.html)

المستضيف · قبول · السماح للعملاء المتصلين بالوصول إلى بعضهم البعض · الوصول أيضًا إلى عملاء الواردين الآخرين (يجب على كلا الواردين تمكين هذا) · نقطة (نقاط) النهاية البديلة (مضيف الترحيل/CDN: المنفذ) مكتوبة في تكوين العميل الذي تم إنشاؤه وQR بدلاً من عنوان هذا الخادم. العملاء يطلبون أول من يعمل. اتركه لاستخدام مضيف اللوحة. · يتم تعيينه تلقائيًا عند الحفظ · كتلة متجاورة تتم إدارتها تلقائيًا (10.7.x). ينمو تلقائيًا عند إضافة العملاء. · عميل لعميل · عبور للداخل · الوكيل الخارجي · نطاق IP · المفتاح المشترك مسبقًا · رفض · المفتاح العام للخادم · حد المستخدم · استراتيجية حدود المستخدم · عندما يكون الحساب قد وصل بالفعل إلى حد الجهاز الخاص به ويتصل جهاز آخر: ارفض الجهاز الجديد، أو اقبله وافصل أقدم جهاز لذلك الحساب. · بورت · حماية إضافية متماثلة اختيارية. يقوم الخادم بإنشاء مفتاح مشترك مسبقًا لكل حساب؛ لا يوجد مفتاح يدوي مطلوب. · فتحات الجهاز لكل حساب. تحصل كل فتحة على مفاتيحها وتكوينها ونفق IP الخاص بها. استخدم تكوينًا منفصلاً على كل جهاز؛ إعادة استخدام تكوين واحد يشترك في فتحة واحدة. · يتم إنشاء المفتاح العام للخادم تلقائيًا عند حفظ الوارد. · ملاحظة

</details>

<a id="panel-template-45"></a>
<details>
<summary>form/protocol/wireguard.html</summary>

[web/html/form/protocol/wireguard.html](web/html/form/protocol/wireguard.html)

ابق على قيد الحياة · لا نواة تون · أقرانهم · عناوين IP المسموح بها · شبكة العملاء · المجمع الذي تُؤخذ منه عناوين نفق العملاء. أول عنوان فيه يخص هذا المدخل نفسه، لذا فإن /24 يخدم 253 جهازًا. · الأجهزة لكل عميل · كم زوج مفاتيح يحصل عليه كل حساب. لا يمكن لجهازي WireGuard مشاركة زوج واحد. · لا يبلّغ Xray عن حركة مرور لكل peer في WireGuard، لذا لا يسجل عميل هذا المدخل أي استهلاك: لن تنفد حصته أبدًا ولن يظهر متصلًا. أما الانتهاء والتفعيل والحذف فتعمل جميعها. · المفتاح المشترك · المفتاح العام · المفتاح السري · إعادة ضبط

</details>

<a id="panel-template-46"></a>
<details>
<summary>form/protocol_legacy/awg.html</summary>

[web/html/form/protocol_legacy/awg.html](web/html/form/protocol_legacy/awg.html)

المستضيف · قبول · السماح للعملاء المتصلين بالوصول إلى بعضهم البعض · الوصول أيضًا إلى عملاء الواردين الآخرين (يجب على كلا الواردين تمكين هذا) · نقطة (نقاط) النهاية البديلة (مضيف الترحيل/CDN: المنفذ) مكتوبة في تكوين العميل الذي تم إنشاؤه وQR بدلاً من عنوان هذا الخادم. العملاء يطلبون أول من يعمل. اتركه لاستخدام مضيف اللوحة. · يتم تعيينه تلقائيًا عند الحفظ · كتلة متجاورة تتم إدارتها تلقائيًا. ينمو تلقائيًا عند إضافة العملاء. · عميل لعميل · عبور للداخل · معلمات تشويش DPI. يجب أن تتطابق هذه العناصر مع العميل، حيث يتم تضمين التكوين الذي تم إنشاؤه وQR تلقائيًا، لذلك نادرًا ما تحتاج إلى لمسها. يتم سك الرؤوس السحرية (H1-H4) بواسطة الخادم. · الوكيل الخارجي · نطاق IP · المفتاح المشترك مسبقًا · رفض · المفتاح العام للخادم · حد المستخدم · استراتيجية حدود المستخدم · عندما يكون الحساب قد وصل بالفعل إلى حد الجهاز الخاص به ويتصل جهاز آخر: ارفض الجهاز الجديد، أو اقبله وافصل أقدم جهاز لذلك الحساب. · بورت · حماية إضافية متماثلة اختيارية. يقوم الخادم بإنشاء مفتاح مشترك مسبقًا لكل حساب؛ لا يوجد مفتاح يدوي مطلوب. · فتحات الجهاز لكل حساب. تحصل كل فتحة على مفاتيحها وتكوينها ونفق IP الخاص بها. استخدم تكوينًا منفصلاً على كل جهاز؛ إعادة استخدام تكوين واحد يشترك في فتحة واحدة. · عدد الحزم غير المرغوب فيها التي تم إرسالها قبل تأكيد اتصال AmneziaWG. · تم إضافة البيانات غير المرغوب فيها مسبقًا إلى حزمة المصافحة الأولية. · تم إضافة البيانات غير المرغوب فيها إلى استجابة المصافحة. · الرأس الذي أنشأه الخادم لحزمة ملفات تعريف الارتباط. · الرأس الذي أنشأه الخادم للمصافحة الأولية. · الرأس الذي أنشأه الخادم للاستجابة للمصافحة. · الرأس الذي أنشأه الخادم لحزم النقل. · الحد الأقصى لحجم الحزمة غير المرغوب فيها، بالبايت. · الحد الأدنى لحجم الحزمة غير المرغوب فيها، بالبايت. · يتم إنشاء المفتاح العام للخادم تلقائيًا عند حفظ الوارد. · ملاحظة

</details>

<a id="panel-template-47"></a>
<details>
<summary>form/protocol_legacy/gre.html</summary>

[web/html/form/protocol_legacy/gre.html](web/html/form/protocol_legacy/gre.html)

0 = النواة الافتراضية · السماح للعملاء المتصلين بالوصول إلى بعضهم البعض · السماح بالملفات غير المشفرة · اقبل أيضًا GRE ملفوفًا في UDP (FOU)، للأقران الذين يقفون خلف NAT الذين لا يمكنهم تمرير البروتوكول 47. LINUX وOPENWRT فقط: لا تقوم MikroTik وCisco وKeenetic بتنفيذ FOU، ولهذا السبب يكون هذا منفصلاً عن محول IPsec بدلاً من تجميعه معه. الأقران الذين لا يستخدمونه لا يتأثرون. يتطلب ملء عنوان IP العام للنظير في الحساب: يتم دائمًا تقديم النظير الذي يُترك فارغًا (ديناميكي) عبر GRE العادي، لأن حركة المرور المغلفة بـ UDP لا تحمل أي شيء يمكن للخادم تعلم عنوان متغير منه. · الوصول أيضًا إلى عملاء الواردين الآخرين (يجب على كلا الواردين تمكين هذا) · يتم تعيينه تلقائيًا عند الحفظ · كتلة متجاورة تتم إدارتها تلقائيًا. ينمو تلقائيًا عند إضافة العملاء. · عميل لعميل · عبور للداخل · منفذ FOU · نطاق IP · IPsec PSK · استمر في قبول الأنفاق التي تصل بدون IPsec. قم بإيقاف تشغيل هذا للمطالبة بالتشفير: يتم بعد ذلك إسقاط حزم البروتوكول 47 العارية، لذلك يتوقف أي جهاز توجيه لا يزال مكونًا لـ GRE العادي عن العمل. اتركه قيد التشغيل أثناء ترحيل العملاء الحاليين. · اترك عند 0 للسماح للنواة بالاختيار، وهو ما يكون صحيحًا دائمًا تقريبًا: تختلف القيمة الصحيحة لكل وضع (1476 لـ GRE العادي، أقل تحت FOU أو IPsec) وتعرف kernel بالفعل أي واحد ينطبق. لا يتفاوض GRE مع MTU، لذا قم بتعيينه على جهاز التوجيه أيضًا إذا قمت بتجاوزه. · TTL الخارجي للحزم المغلفة. · أجهزة التوجيه النظيرة · تغليف UDP · منفذ UDP الذي يربطه مستمع FOU. يجب أن يتطابق مع encap-dport على النظير. · حد المستخدم · لف النفق في IPsec (وضع النقل ESP) على البرنامج الخفي strongSwan الخاص باللوحة. يوجد على جهاز التوجيه نظير IPsec بالإضافة إلى سياسة بروتوكول GRE مع النفق = لا. · يُسمح بأجهزة التوجيه النظيرة لكل حساب. يستخدم كل عنوان نفق واحد. قم بتكوين عنوان IP العام لكل نظير على حساب العميل. الصفر يحتفظ بـ 16 مكانًا؛ الحد الأقصى 64. · المفتاح المشترك مسبقًا لمصادقة جهاز التوجيه. يتم إنشاء المفتاح تلقائيًا؛ استبدله إذا كنت بحاجة إلى مفتاح مختلف. · FOU (تغليف UDP) · مفتاح IPsec المشترك مسبقًا · IPsec

</details>

<a id="panel-template-48"></a>
<details>
<summary>form/protocol_legacy/ikev2.html</summary>

[web/html/form/protocol_legacy/ikev2.html](web/html/form/protocol_legacy/ikev2.html)

المستضيف · مفيش · قبول · أعلن عن عنوان خادم بديل (مضيف ترحيل / إعادة توجيه المنفذ) في بيانات الاعتماد المصدرة ومعلومات الحساب بدلاً من مضيف اللوحة. أضف إدخالاً واحدًا لكل نقطة نهاية. · السماح للعملاء المتصلين بالوصول إلى بعضهم البعض · الوصول أيضًا إلى عملاء الواردين الآخرين (يجب على كلا الواردين تمكين هذا) · يتم تعيينه تلقائيًا عند الحفظ · وضع المصادقة · كتلة متجاورة تتم إدارتها تلقائيًا (10.6.x). ينمو تلقائيًا عند إضافة العملاء. · مصدر الشهادة · عميل لعميل · المحتوى · عبور للداخل · EAP-MSCHAPv2 (اسم المستخدم/كلمة المرور) · الوكيل الخارجي · إنشاء · إنشاء شهادة موقعة ذاتيًا · كيفية مصادقة العملاء. يستخدم EAP-MSCHAPv2 اسم المستخدم/كلمة المرور الخاصة بكل حساب. يستخدم PSK سرًا واحدًا مشتركًا للجميع. يتطلب EAP-TLS شهادة عميل لكل جهاز. · نطاق IP · الشهادة المتبادلة (EAP-TLS) · مسار · PSK (سر مشترك) · رفض · شهادة TLS · حد المستخدم · استراتيجية حدود المستخدم · عندما يكون الحساب قد وصل بالفعل إلى حد الجهاز الخاص به ويتصل جهاز آخر: ارفض الجهاز الجديد، أو اقبله وافصل أقدم جهاز لذلك الحساب. · بورت · الشهادة · الكشف التلقائي عن خادم IP · مسار الشهادة · المسار الرئيسي · عنوان الخادم (SAN) · شهادة الخادم · مفتاح الخادم · سر مشترك لجميع العملاء · الحد الأقصى من الأجهزة المتزامنة لكل حساب، ولكل منها عنوان IP الخاص بها. الافتراضي 10، والحد الأقصى 64. الصفر يحتفظ بـ 16 عنوان IP لكل حساب ولا يعني أنه غير محدود. · استخدم مسارات شهادة TLS الخاصة باللوحة · تستخدم جميع الأجهزة نفس المفتاح المشترك مسبقًا. يحتوي هذا الوارد على حساب واحد يمتلك التوجيه وحصة حركة المرور وحدود الأجهزة. قم بتحرير هذا الحساب بشكل طبيعي؛ لا تدخل الأجهزة أسماء مستخدمين أو كلمات مرور منفصلة. · يستخدم PSK مفتاحًا مشتركًا واحدًا لكل جهاز · منتهية الصلاحية · موقّعة ذاتياً · المفتاح المشترك مسبقًا · ملاحظة

</details>

<a id="panel-template-49"></a>
<details>
<summary>form/protocol_legacy/l2tp.html</summary>

[web/html/form/protocol_legacy/l2tp.html](web/html/form/protocol_legacy/l2tp.html)

المستضيف · قبول · أعلن عن عنوان خادم بديل (مضيف ترحيل / إعادة توجيه المنفذ) في بيانات الاعتماد المصدرة ومعلومات الحساب بدلاً من مضيف اللوحة. أضف إدخالاً واحدًا لكل نقطة نهاية. · السماح للعملاء بالاتصال بدون تشفير IPsec (L2TP الخام على المنفذ 1701) · السماح للعملاء المتصلين بالوصول إلى بعضهم البعض · السماح بالخام (بدون PSK) · الوصول أيضًا إلى عملاء الواردين الآخرين (يجب على كلا الواردين تمكين هذا) · عميل لعميل · عبور للداخل · الوكيل الخارجي · نطاق IP · IPsec PSK · رفض · حد المستخدم · استراتيجية حدود المستخدم · عندما يكون الحساب قد وصل بالفعل إلى حد الجهاز الخاص به ويتصل جهاز آخر: ارفض الجهاز الجديد، أو اقبله وافصل أقدم جهاز لذلك الحساب. · بورت · اتركه فارغًا لتعيين نطاق تلقائيًا. تتم إضافة نطاق جديد عندما يكون النطاق الحالي ممتلئًا. · الحد الأقصى من الأجهزة المتزامنة لكل حساب، ولكل منها عنوان IP الخاص بها. الافتراضي 10، والحد الأقصى 64. الصفر يحتفظ بـ 16 عنوان IP لكل حساب ولا يعني أنه غير محدود. · IPsec · المفتاح المشترك مسبقًا · ملاحظة

</details>

<a id="panel-template-50"></a>
<details>
<summary>form/protocol_legacy/mtproto.html</summary>

[web/html/form/protocol_legacy/mtproto.html](web/html/form/protocol_legacy/mtproto.html)

المستضيف · نقطة (نقاط) النهاية البديلة (مضيف تتابع/CDN: منفذ) مكتوبة في روابط tg:// الخاصة بكل حساب بدلاً من عنوان هذا الخادم. يستخدم الحساب الذي لديه مجموعة الوكيل الخارجي الخاصة به ذلك بدلاً من ذلك. اتركه لاستخدام مضيف اللوحة. · الوكيل الخارجي · بورت · لا يحتسب وسم الإعلان إلا إذا مرت حركة البيانات عبر مرحلات تليجرام الوسيطة، وهذا المسار خاصية لعملية الوكيل نفسها. وطالما كان الوسم مضبوطا فإن كل الحسابات على هذا الاتصال الوارد تخرج مباشرة من هذا الخادم ولا تنطبق عليها أي من قواعد التوجيه الصادرة لديك. يشتق تليجرام مفتاح جلسة الوكيل الوسيط من عنوان ومنفذ الخروج لهذا الخادم، لذا فإن إرسال تلك الحركة عبر Xray يغير المنفذ ويكسر المصافحة. امسح وسم الإعلان لتوجيه هذا الاتصال الوارد عبر Xray. · وسم الإعلان يوقف توجيه Xray لهذا الاتصال الوارد · الوضع الكلاسيكي · النقل المموه الأصلي (بدون بادئة في السر). مدعوم على نطاق واسع لكنه الأسهل على أنظمة الفحص العميق في التعرف عليه. إيقافه يعني أن الوكيل يرفض السر العادي. · الوضع الآمن (dd) · وضع الحشو العشوائي (بادئة dd في السر). يخفي أنماط أطوال الحزم عن أنظمة الفحص العميق. · وضع FakeTLS (ee) · FakeTLS (بادئة ee في السر): تبدو حركة البيانات كجلسة HTTPS عادية إلى النطاق أدناه. وهو الوضع الأكثر مقاومة للحجب. · نطاق FakeTLS · النطاق الذي تنتحله روابط FakeTLS، وهو مشفر داخل كل سر ee في هذا الاتصال الوارد. اختر موقع HTTPS حقيقيا ويمكن الوصول إليه ومقنعا وغير محجوب. تغييره يبطل روابط ee التي وزعتها بالفعل. · حد المستخدم · أقصى عدد لعناوين العملاء المتزامنة لكل حساب، ويطبقه الوكيل نفسه (يرفض الاتصال الزائد). القيمة الافتراضية هي 10، والقيمة 0 ليست بلا حد بل تسمح بـ 16. الأجهزة التي تتشارك عنوانا واحدا خلف NAT تحسب جهازا واحدا. · ملاحظة

</details>

<a id="panel-template-51"></a>
<details>
<summary>form/protocol_legacy/openconnect.html</summary>

[web/html/form/protocol_legacy/openconnect.html](web/html/form/protocol_legacy/openconnect.html)

المستضيف · مفيش · قبول · أعلن عن عنوان خادم بديل (مضيف ترحيل / إعادة توجيه المنفذ) في بيانات الاعتماد المصدرة ومعلومات الحساب بدلاً من مضيف اللوحة. أضف إدخالاً واحدًا لكل نقطة نهاية. · السماح للعملاء المتصلين بالوصول إلى بعضهم البعض · الوصول أيضًا إلى عملاء الواردين الآخرين (يجب على كلا الواردين تمكين هذا) · يتم تعيينه تلقائيًا عند الحفظ · كتلة متجاورة تتم إدارتها تلقائيًا (10.4.x). ينمو تلقائيًا عند إضافة العملاء. · مصدر الشهادة · عميل لعميل · المحتوى · عبور للداخل · الوكيل الخارجي · إنشاء شهادة موقعة ذاتيًا · نطاق IP · مسار · رفض · شهادة TLS · حد المستخدم · استراتيجية حدود المستخدم · عندما يكون الحساب قد وصل بالفعل إلى حد الجهاز الخاص به ويتصل جهاز آخر: ارفض الجهاز الجديد، أو اقبله وافصل أقدم جهاز لذلك الحساب. · بورت · الشهادة · مسار الشهادة · المسار الرئيسي · شهادة الخادم · مفتاح الخادم · الحد الأقصى من الأجهزة المتزامنة لكل حساب، ولكل منها عنوان IP الخاص بها. الافتراضي 10، والحد الأقصى 64. الصفر يحتفظ بـ 16 عنوان IP لكل حساب ولا يعني أنه غير محدود. · استخدم مسارات شهادة TLS الخاصة باللوحة · منتهية الصلاحية · موقّعة ذاتياً · ملاحظة

</details>

<a id="panel-template-52"></a>
<details>
<summary>form/protocol_legacy/openvpn.html</summary>

[web/html/form/protocol_legacy/openvpn.html](web/html/form/protocol_legacy/openvpn.html)

المستضيف · قبول · جميع الأجهزة · السماح للعملاء المتصلين بالوصول إلى بعضهم البعض · الوصول أيضًا إلى عملاء الواردين الآخرين (يجب على كلا الواردين تمكين هذا) · يتم تعيينه تلقائيًا عند الحفظ · مصدر الشهادة · الشهادات · تكوين العميل · عميل لعميل · المحتوى · المحتوى: قم بلصق أو إنشاء PEM المخزن في اللوحة. مسارات الملفات: قم بتوجيه OpenVPN إلى ملفات الشهادات الموجودة بالفعل على الخادم - لا يتم إنشاء أو كتابة أي شيء. · عبور للداخل · مخصص · الوكيل الخارجي · مسارات الملفات · الاسم المألوف · إنشاء CA موقع ذاتيًا · نطاق IP · الاسم الموضح لملف التعريف المستورد في OpenVPN Connect، ومكتوب في .ovpn كـ `setenv FRIENDLY_NAME`. اتركه فارغًا لحذفه، وسيعود التطبيق إلى اسم الملف. · أجهزة جديدة · الأجهزة القديمة · رفض · تكوين TCP (.ovpn) · تكوين UDP (.ovpn) · حد المستخدم · استراتيجية حدود المستخدم · عندما يكون الحساب قد وصل بالفعل إلى حد الجهاز الخاص به ويتصل جهاز آخر: ارفض الجهاز الجديد، أو اقبله وافصل أقدم جهاز لذلك الحساب. · قم بتغليف قناة التحكم TLS في مفتاح مشترك مسبقًا، مما يخفي المصافحة عن المجسات. اختياري: قم بإيقاف تشغيله ولا حاجة إلى مفتاح. تغيير هذا في البث المباشر يعني أنه يجب على كل عميل إعادة استيراد ملفه الشخصي. · بورت · AEAD – حديث · تم إنشاؤها تلقائيًا · تم إنشاؤه تلقائيًا من CA · كتلة العناوين المُدارة تلقائيًا. يستخدم UDP 10.2.x ويستخدم TCP النطاق 10.3.x المقابل. تنمو الكتلة مع إضافة العملاء. · ملف الشهادة CA · مفتاح CA · CBC — تراث · الوضع · شهادة الخادم · ملف شهادة الخادم · مفتاح الخادم · ملف مفتاح الخادم · الحد الأقصى من الأجهزة المتزامنة لكل حساب، ولكل منها عنوان IP الخاص بها. الافتراضي 10، والحد الأقصى 64. الصفر يحتفظ بـ 16 عنوان IP لكل حساب ولا يعني أنه غير محدود. · TLS-ملف مفتاح التشفير · شهادة CA · مفتاح tls-crypt · ملاحظة

</details>

<a id="panel-template-53"></a>
<details>
<summary>form/protocol_legacy/pptp.html</summary>

[web/html/form/protocol_legacy/pptp.html](web/html/form/protocol_legacy/pptp.html)

المستضيف · قبول · أعلن عن عنوان خادم بديل (مضيف ترحيل / إعادة توجيه المنفذ) في بيانات الاعتماد المصدرة ومعلومات الحساب بدلاً من مضيف اللوحة. أضف إدخالاً واحدًا لكل نقطة نهاية. · السماح للعملاء المتصلين بالوصول إلى بعضهم البعض · الوصول أيضًا إلى عملاء الواردين الآخرين (يجب على كلا الواردين تمكين هذا) · عميل لعميل · عبور للداخل · الوكيل الخارجي · نطاق IP · رفض · حد المستخدم · استراتيجية حدود المستخدم · عندما يكون الحساب قد وصل بالفعل إلى حد الجهاز الخاص به ويتصل جهاز آخر: ارفض الجهاز الجديد، أو اقبله وافصل أقدم جهاز لذلك الحساب. · بورت · اتركه فارغًا لتعيين نطاق تلقائيًا. تتم إضافة نطاق جديد عندما يكون النطاق الحالي ممتلئًا. · الحد الأقصى من الأجهزة المتزامنة لكل حساب، ولكل منها عنوان IP الخاص بها. الافتراضي 10، والحد الأقصى 64. الصفر يحتفظ بـ 16 عنوان IP لكل حساب ولا يعني أنه غير محدود. · ملاحظة

</details>

<a id="panel-template-54"></a>
<details>
<summary>form/protocol_legacy/ssh.html</summary>

[web/html/form/protocol_legacy/ssh.html](web/html/form/protocol_legacy/ssh.html)

المستضيف · قبول · نقطة (نقاط) النهاية البديلة (مضيف التتابع/CDN: المنفذ) المكتوبة في تكوين العميل الذي تم إنشاؤه بدلاً من عنوان هذا الخادم. اتركه لاستخدام مضيف اللوحة. · الوكيل الخارجي · تحديد IP · استراتيجية حدود IP · رفض · عندما يصل الحساب بالفعل إلى حد IP الخاص به ويتصل عنوان IP للعميل الجديد: ارفض الحساب الجديد، أو اقبله وافصل عنوان IP الأقدم لذلك الحساب (جميع جلساته). · بورت · الحد الأقصى لعناوين IP المصدر المتزامنة لكل حساب: افتراضي 10، بحد أقصى 64، صفر غير محدود. يتم احتساب الأجهزة الموجودة خلف NAT كعنوان IP واحد. عند الحد الأقصى، ارفض عنوان IP الجديد أو اطرد عنوان IP الأقدم. · ملاحظة

</details>

<a id="panel-template-55"></a>
<details>
<summary>form/protocol_legacy/sstp.html</summary>

[web/html/form/protocol_legacy/sstp.html](web/html/form/protocol_legacy/sstp.html)

المستضيف · مفيش · قبول · أعلن عن عنوان خادم بديل (مضيف ترحيل / إعادة توجيه المنفذ) في بيانات الاعتماد المصدرة ومعلومات الحساب بدلاً من مضيف اللوحة. أضف إدخالاً واحدًا لكل نقطة نهاية. · السماح للعملاء المتصلين بالوصول إلى بعضهم البعض · الوصول أيضًا إلى عملاء الواردين الآخرين (يجب على كلا الواردين تمكين هذا) · يتم تعيينه تلقائيًا عند الحفظ · كتلة متجاورة تتم إدارتها تلقائيًا (10.5.x). ينمو تلقائيًا عند إضافة العملاء. · مصدر الشهادة · عميل لعميل · المحتوى · عبور للداخل · الوكيل الخارجي · إنشاء شهادة موقعة ذاتيًا · نطاق IP · مسار · رفض · شهادة TLS · حد المستخدم · استراتيجية حدود المستخدم · عندما يكون الحساب قد وصل بالفعل إلى حد الجهاز الخاص به ويتصل جهاز آخر: ارفض الجهاز الجديد، أو اقبله وافصل أقدم جهاز لذلك الحساب. · بورت · الشهادة · مسار الشهادة · المسار الرئيسي · شهادة الخادم · مفتاح الخادم · الحد الأقصى من الأجهزة المتزامنة لكل حساب، ولكل منها عنوان IP الخاص بها. الافتراضي 10، والحد الأقصى 64. الصفر يحتفظ بـ 16 عنوان IP لكل حساب ولا يعني أنه غير محدود. · استخدم مسارات شهادة TLS الخاصة باللوحة · منتهية الصلاحية · موقّعة ذاتياً · ملاحظة

</details>

<a id="panel-template-56"></a>
<details>
<summary>form/protocol_legacy/vless.html</summary>

[web/html/form/protocol_legacy/vless.html](web/html/form/protocol_legacy/vless.html)

تشفير · مفيش · عدد العملاء · واضح · التدفق · احصل على مفاتيح جديدة · ML-KEM-768 (ما بعد الكم) · عشوائي · إعادة ضبط · VLESS عبر TLS أو REALITY على وسيلة نقل TCP يريد xtls-rprx-vision. اتركه على لا شيء لأي وسيلة نقل أخرى. · X25519 (ليس ما بعد الكم) · عميل · إعدادات العميل · إعدادات البروتوكول التي تنطبق على كل حساب يعمل على هذا الإدخال. · الإيميل · احتياطيات · Vision البذور · المصادقة · مسار

</details>

<a id="panel-template-57"></a>
<details>
<summary>form/protocol_legacy/wgc.html</summary>

[web/html/form/protocol_legacy/wgc.html](web/html/form/protocol_legacy/wgc.html)

المستضيف · قبول · السماح للعملاء المتصلين بالوصول إلى بعضهم البعض · الوصول أيضًا إلى عملاء الواردين الآخرين (يجب على كلا الواردين تمكين هذا) · نقطة (نقاط) النهاية البديلة (مضيف الترحيل/CDN: المنفذ) مكتوبة في تكوين العميل الذي تم إنشاؤه وQR بدلاً من عنوان هذا الخادم. العملاء يطلبون أول من يعمل. اتركه لاستخدام مضيف اللوحة. · يتم تعيينه تلقائيًا عند الحفظ · كتلة متجاورة تتم إدارتها تلقائيًا (10.7.x). ينمو تلقائيًا عند إضافة العملاء. · عميل لعميل · عبور للداخل · الوكيل الخارجي · نطاق IP · المفتاح المشترك مسبقًا · رفض · المفتاح العام للخادم · حد المستخدم · استراتيجية حدود المستخدم · عندما يكون الحساب قد وصل بالفعل إلى حد الجهاز الخاص به ويتصل جهاز آخر: ارفض الجهاز الجديد، أو اقبله وافصل أقدم جهاز لذلك الحساب. · بورت · حماية إضافية متماثلة اختيارية. يقوم الخادم بإنشاء مفتاح مشترك مسبقًا لكل حساب؛ لا يوجد مفتاح يدوي مطلوب. · فتحات الجهاز لكل حساب. تحصل كل فتحة على مفاتيحها وتكوينها ونفق IP الخاص بها. استخدم تكوينًا منفصلاً على كل جهاز؛ إعادة استخدام تكوين واحد يشترك في فتحة واحدة. · يتم إنشاء المفتاح العام للخادم تلقائيًا عند حفظ الوارد. · ملاحظة

</details>

<a id="panel-template-58"></a>
<details>
<summary>form/reality_settings.html</summary>

[web/html/form/reality_settings.html](web/html/form/reality_settings.html)

واضح · المفتاح الخاص · المفتاح العام · احصل على شهادة جديدة · الحصول على بذور جديدة · ماكس العميل الإصدار · أقصى فرق الوقت (مللي ثانية) · الحد الأدنى لإصدار العميل · التحقق من mldsa65 · معرفات قصيرة · عرض · الهدف · إعادة ضبط

</details>

<a id="panel-template-59"></a>
<details>
<summary>form/sniffing.html</summary>

[web/html/form/sniffing.html](web/html/form/sniffing.html)

مفعل · ننصح باستخدام الافتراضي · المجالات مستبعدة · تم استبعاد عناوين IP · البيانات الوصفية فقط · الطريق فقط

</details>

<a id="panel-template-60"></a>
<details>
<summary>form/stream/external_proxy.html</summary>

[web/html/form/stream/external_proxy.html](web/html/form/stream/external_proxy.html)

المستضيف · مفيش · الوكيل الخارجي · بورت · نفسه · قوة TLS · ملاحظة

</details>

<a id="panel-template-61"></a>
<details>
<summary>form/stream/stream_finalmask.html</summary>

[web/html/form/stream/stream_finalmask.html](web/html/form/stream/stream_finalmask.html)

عملاء · عشوائي · عميل · صفيف · البيانات الثنائية · سرعة تنزيل Brutal · سرعة رفع Brutal · الازدحام · جدول مخصص · الجداول المخصصة · تصحيح · تأخير · تأخير (مللي ثانية) · تعطيل المسار MTU Dis · فرض خوارزمية Brutal · جزء · رأس مخصص · رأس DNS · رأس DTLS 1.2 · رأس SRTP · رأس uTP · رأس فيديو WeChat · رأس WireGuard · الفاصل الزمني للقفز (ق) · منافذ هوب · نافذة init Conn · نافذة التدفق الأولية · الحفاظ على الفترة (الفترات) · الطول · نافذة ماكس كون · الحد الأقصى لمهلة (فترات) الخمول · ماكس التدفقات الواردة · ماكس سبليت · نافذة ماكس ستريم · mKCP الأصلي · الضوضاء · كلمة مرور التشويش · الحزمة · الحزم · الحشو ماكس · الحشو دقيقة · QUIC المعلمات · نطاق الراند · الخوادم · سلسلة · أقنعة TCP · UDP هوب · أقنعة UDP · 0 = الافتراضي · الدومينات · دومين · الخادم · النوع · الباسورد · إعادة ضبط

</details>

<a id="panel-template-62"></a>
<details>
<summary>form/stream/stream_grpc.html</summary>

[web/html/form/stream/stream_grpc.html](web/html/form/stream/stream_grpc.html)

السلطة · وضع متعدد · اسم الخدمة

</details>

<a id="panel-template-63"></a>
<details>
<summary>form/stream/stream_httpupgrade.html</summary>

[web/html/form/stream/stream_httpupgrade.html](web/html/form/stream/stream_httpupgrade.html)

المستضيف · اسم · قيمة · رأس الطلب · مسار

</details>

<a id="panel-template-64"></a>
<details>
<summary>form/stream/stream_hysteria.html</summary>

[web/html/form/stream/stream_hysteria.html](web/html/form/stream/stream_hysteria.html)

الدليل · سلسلة ثابتة · كلمة مرور Salamander اختيارية. اتركها فارغة لتعطيل التمويه. · السماح بـ TLS غير آمن · حفلة تنكرية · نص الاستجابة · الوكيل العكسي · إعادة كتابة المضيف · الملفات الثابتة · رمز حالة HTTP · النوع · مهلة خمول UDP (ثوانٍ) · عنوان URL الرئيسي · اسم · قيمة · رأس الطلب · الباسورد

</details>

<a id="panel-template-65"></a>
<details>
<summary>form/stream/stream_kcp.html</summary>

[web/html/form/stream/stream_kcp.html](web/html/form/stream/stream_kcp.html)

CWND المضاعف · الوصلة الهابطة (MB/s) · ماكس نافذة الإرسال · الإرسال (MB/s)

</details>

<a id="panel-template-66"></a>
<details>
<summary>form/stream/stream_settings.html</summary>

[web/html/form/stream/stream_settings.html](web/html/form/stream/stream_settings.html)

هذا النقل غير مدعوم من قبل البروتوكول المحدد. اختر وسيلة نقل متوافقة لتغيير التكوين الجاري تشغيله. · نقل

</details>

<a id="panel-template-67"></a>
<details>
<summary>form/stream/stream_sockopt.html</summary>

[web/html/form/stream/stream_sockopt.html](web/html/form/stream/stream_sockopt.html)

اسم الواجهة · TCP البقاء في وضع الخمول (بالثواني) · الفاصل الزمني للبقاء على قيد الحياة TCP (بالثواني) · TCP مهلة البيانات غير المعترف بها (ملي ثانية) · وكيل المسجل · إيقاف · اختراق · إعادة التوجيه · علامة الطريق · TCP الازدحام · TCP ماكس سيج · V6 فقط · استراتيجية الدومين

</details>

<a id="panel-template-68"></a>
<details>
<summary>form/stream/stream_tcp.html</summary>

[web/html/form/stream/stream_tcp.html](web/html/form/stream/stream_tcp.html)

تمويه · اسم · طلب · رد · قيمة · طريقة · مسار · رأس الطلب · رأس الرد · الحالة · وصف الحالة · نسخة

</details>

<a id="panel-template-69"></a>
<details>
<summary>form/stream/stream_ws.html</summary>

[web/html/form/stream/stream_ws.html](web/html/form/stream/stream_ws.html)

المستضيف · اسم · قيمة · رأس الطلب · فترة نبضات القلب · مسار

</details>

<a id="panel-template-70"></a>
<details>
<summary>form/stream/stream_xhttp.html</summary>

[web/html/form/stream/stream_xhttp.html](web/html/form/stream/stream_xhttp.html)

المستضيف · اسم · قيمة · رأس الطلب · إعدادات التنزيل · إعدادات نقل اختيارية بصيغة JSON لجلب اتجاه التنزيل عبر ناقل منفصل. اتركه فارغًا ليستخدم الاتجاهان هذا الناقل. · صيغة JSON غير صحيحة، لذا لا يمكن حفظ الاتصال الوارد: · وضع stream-one لا يسمح بإعدادات التنزيل. امسحها أو اختر وضعًا آخر. · لا يُسمح هنا بترويسة اسمها host. استخدم حقل Host بالأعلى. · بدون ترويسة gRPC · لا يمكن تعطيل الحشو جزئيًا. يجب أن يكون طرفا المدى أكبر من 0، أو اترك الحقل فارغًا. · أقل فاصل بين الطلبات (مللي ثانية) · أقصى حجم للترويسة (بايت) · لا يمكن أن تكون هذه القيمة سالبة. اترك 0 ليقرر النواة. · هذا الموضع يعمل في وضع packet-up فقط، وقد تغيّر الوضع. امسحه حتى تتمكن من الحفظ. · المدعوم هنا هو body و header و cookie فقط. · ‏GET يعمل في وضع packet-up فقط. اختر طريقة أخرى أو غيّر الوضع. · XMUX · أقصى إعادة استخدام · أقصى عدد اتصالات وأقصى تزامن خياران بديلان. اضبط أحدهما واترك الآخر على 0. · فترة Keep-Alive (ث) · أقصى طلبات لكل اتصال · أقصى عمر اتصال (ث) · أقصى تزامن · أقصى عدد اتصالات · الجسم · الافتراضي (body) · الافتراضي (POST) · الافتراضي (path) · الافتراضي (queryInHeader) · الافتراضي (repeat-x) · GET (packet-up فقط) · الحد الأقصى للتحميل المخزن مؤقتًا · الحد الأقصى لحجم التحميل (بايت) · الوضع · لا يوجد رأس SSE · بايت الحشو · رأس الحشو · مفتاح الحشو · طريقة الحشو · وضع الحشو Obfs · وضع الحشو · مفتاح التسلسل · وضع التسلسل · مفتاح الجلسة · موضع الجلسة · خادم البث · حجم قطعة الوصلة الصاعدة · مفتاح بيانات الوصلة الصاعدة · وضع بيانات الوصلة الصاعدة · طريقة الإرسال HTTP · 0 (غير محدود) · x_data · x_session · قيمة سالبة غير صالحة لـ maxHeaderBytes · مسار · إعادة ضبط

</details>

<a id="panel-template-71"></a>
<details>
<summary>form/tls_settings.html</summary>

[web/html/form/tls_settings.html](web/html/form/tls_settings.html)

شهادة رقمية · مفيش · واضح · محتوى الملف · مسار الملف · المفتاح الخاص · المفتاح العام · استخدم شهادة البانل · الشهادة · تلقائي · بناء سلسلة · أجنحة التشفير · تعطيل جذر النظام · استعلام القوة ECH · احصل على شهادة ECH الجديدة · الإصدار Min/Max · التحميل مرة واحدة · رفض SNI غير معروف · إشارة اسم الخادم · استئناف الجلسة · خيار الاستخدام · منتهية الصلاحية · موقّعة ذاتياً · أمان

</details>

<a id="panel-template-72"></a>
<details>
<summary>groups.html</summary>

[web/html/groups.html](web/html/groups.html)

مسح · معطل · تعديل · الإدخالات · إضافة مجموعة · تُطبّق تغييرات المجموعة على جميع مستخدميها. أضف الاتصالات الواردة الجديدة إلى مجموعة قبل استخدامها. · المستخدمون · لا توجد مجموعات متاحة. أضف الاتصالات الواردة إلى مجموعة أولاً. · المجموعات · اسم · حدث خطأ ما

</details>

<a id="panel-template-73"></a>
<details>
<summary>inbounds.html</summary>

[web/html/inbounds.html](web/html/inbounds.html)

إلغاء · عملاء · إغلاق · تأكيد · اتنسخ · نسخ · إنشاء · مسح · خلص · هينتهي قريب · معطل · تعديل · معلومات أكتر · جاري التحميل... · الإدخالات · لا توجد بيانات. · مفيش · أونلاين · منتهي · أضف إدخال · إجمالي · إجمالي الاستخدام طوال الوقت · تحديث تلقائي · الفاصل · واضح · استنساخ · استنساخ الإدخال · كل إعدادات الإدخال ده، غير البورت، IP الاستماع، والعملاء، هتتطبق على الاستنساخ. · حذف الإدخال · متأكد إنك عايز تحذف الإدخال؟ · مفعل · نقطة الاتصال · المدة · تصدير كل الروابط · تصدير الإدخال · إجراءات عامة · سليم · استيراد · استيراد إدخال · اتصال وارد · عدد الإدخالات · بيانات الإدخال · تعديل الإدخال · بدون حد · القائمة · إعادة تعيين حركة المرور · إعادة ضبط ترافيك كل الإدخالات · متأكد إنك عايز تعيد ضبط الترافيك لكل الإدخالات؟ · إعادة ضبط الترافيك · متأكد إنك عايز تعيد ضبط الترافيك؟ · تم تحديد الوارد (الواردات). · يحتاج هذا البروتوكول إلى إعداد الواجهة الخلفية لـ VPN أولاً. افتح الإعدادات الأساسية وقم بتشغيل تهيئة الإعداد، ثم قم بإنشاء الوارد مرة أخرى. · لم يتم تثبيت جوهر هذا البروتوكول على هذا الخادم، إما أنه لم يتم إعداده مطلقًا أو تم إلغاء تثبيته منذ ذلك الحين. افتح الإعدادات الأساسية وقم بتثبيتها، ثم قم بإنشاء الوارد مرة أخرى. لا يزال من الممكن إيقاف تشغيل الوارد الحالي لهذا البروتوكول أو حذفه. · افتح الإعدادات الأساسية · لم يتم إعداد الواجهة الخلفية لـ VPN · إجمالي المرسل/المستقبل · إجمالي الاستخدام · الترافيك · GRE هو بروتوكول IP 47 ولا يحتوي على منافذ · تعديل الوارد القديم UI · تكوين العميل OpenVPN (.ovpn) · استخدم مربع حوار الإضافة/التحرير الوارد القديم لجميع المسؤولين. يؤدي تغيير هذا التفضيل إلى إعادة تحميل الصفحة. · منفذ غير صالح (يجب أن يكون 1-65535) · منفذ TCP غير صالح (يجب أن يكون 1-65535) · منفذ UDP غير صالح (يجب أن يكون 1-65535) · شهادة OpenVPN مطلوبة — أنشئ شهادة قبل الحفظ · يتطلب OpenVPN تمكين واحد على الأقل من TCP/UDP · المتاح · غير محدود · منتهية الصلاحية · الاشتراك · تحت · أول · فوق · كود QR · المتبقي · إعادة ضبط · بحث · ماتظهرش تاني · الاتصال ده مش آمن. ابعد عن إدخال معلومات حساسة لغاية ما تشغل TLS لحماية البيانات. · تنبيه أمني · تحديث

</details>

<a id="panel-template-74"></a>
<details>
<summary>index.html</summary>

[web/html/index.html](web/html/index.html)

الكل · إلغاء · عملاء · إغلاق · تأكيد · معطل · تعديل · جاري التحميل... · نظرة عامة · إدارة · أونلاين · حدد الكل · الأنوية · فيها غلطة · خامل (بدون واردات) · غير مثبت · شغالة · متوقف · قم بإلغاء تحديد الكل · معلومات · إجمالي المستخدمين · نسخة احتياطية · التاريخ · اختر مكونات اسم ملف النسخة الاحتياطية. يظهر الاسم النهائي في المعاينة. · النطاق · اسم اللوحة · اسم الملف · الوقت · اسم ملف النسخة الاحتياطية · نسخة احتياطية واسترجاع قاعدة البيانات · التحقق من التحديث · الإعدادات · إحصائيات الاتصال · المعالج · إجراءات · إضافة · الاسم المستعار · a-z 0-9 _ - · حذف · حذف مصدر geo المخصص هذا؟ · تحديث الآن · التوجيه (ext:…) · آخر تحديث · إضافة geo مخصص · تعديل geo مخصص · حفظ · في قواعد التوجيه استخدم العمود كـ ext:file.dat:tag (استبدل tag). · GeoSite / GeoIP مخصص · النوع · URL · الاسم المستعار: أحرف صغيرة وأرقام و - و _ فقط · يجب أن يبدأ الرابط بـ http:// أو https:// · التثبيت شغال، متعملش Refresh للصفحة · تنزيل · تم تأسيس TCP · اخزن نسخة · تنزيل نسخة احتياطية من اللوحة بصيغة .zip. · التحديث تلقائيًا · قم بتحديث هذه الملفات مرة واحدة يوميًا. إذا تركت، فإنها تستمر في العمل، ولكن الفئات التي تحددها قواعد التوجيه الخاصة بك تتوقف ببطء عن مطابقة ما تتوقعه. · تعتمد قواعد التوجيه على قواعد البيانات هذه. حدِّثها من هنا للحصول على أحدث البيانات. وما ليس مثبّتًا منها يُنزَّل تلقائيًا أول مرة تحتاجه فيها قاعدة توجيه. · مثبت · إعادة تشغيل Xray · محدث · لم ينته التحديث · جارٍ البدء · هل تريد حقًا تحديث ملف الجغرافيا؟ · سيؤدي هذا إلى تحديث ملف #filename#. · الملفات الجغرافية · تحديث الكل · سيؤدي هذا إلى تحديث كافة الملفات. · استرجاع · اختر ملف نسخة احتياطية من اللوحة بصيغة .zip لاستعادته. · تم استيراد قاعدة البيانات بنجاح · يؤدي هذا إلى استبدال البيانات الحالية بالنسخة الاحتياطية 3x-ui التي تم تحميلها. يظل عنوان هذه اللوحة وشهادتها كما هما، ولكن يتم استبدال حساباتها ووارداتها، وستقوم بتسجيل الدخول باستخدام اسم المستخدم وكلمة المرور الخاصين باللوحة المستوردة. يكمل؟ · جلب الوارد والعملاء وحركة المرور من قاعدة بيانات النسخ الاحتياطي 3x-ui. يتم الاحتفاظ بمنفذ هذه اللوحة ومسارها وشهادتها؛ قمت بتسجيل الدخول باستخدام معلومات تسجيل الدخول الخاصة باللوحة المستوردة. · استيراد من 3x-ui · عناوين IP · سجل مباشر · السجلات · التحديث اليدوي · قم بتثبيت الإصدار الذي توفره بنفسك بدلاً من الإصدار الذي وجدته اللوحة. وفي كلتا الحالتين، ترى كلا الإصدارين وتتأكد قبل استبدال أي شيء. · رام · مدة التشغيل · السرعة الكلية · موقع اللوحة · خطأ في الحصول على معلومات الموقع · مدة تشغيل اللوحة · مستقبل · إعادة تشغيل · استعادة · مرسل · مدة تشغيل الخادم · إيقاف · تخزين · مبادلة · حالة النظام · بدل إظهار IP · مآخذ UDP · الإصدار الجديد متاح: · إلغاء التحديث · جارٍ الإلغاء... · التحقق من الثنائي · نسخة من قاعدة البيانات للإصدار · أُعيد تشغيل اللوحة وهي تعمل الآن على · جرى التحديث من · اكتمل التحديث · يمكن أن يؤدي الرجوع إلى إصدار أقدم إلى حدوث مشكلات: ربما تم بالفعل ترحيل الإعدادات وقاعدة البيانات بواسطة الإصدار الأحدث، ولا تعرف اللوحة الأقدم كيفية قراءتها. يتم أخذ نسخة احتياطية من قاعدة البيانات قبل المبادلة. · للمتابعة، اكتب الإصدار الذي تقوم بتثبيته: · استبدال %FROM% بـ %TO% الأقدم؟ · الرجوع إلى إصدار سابق على أية حال · هذا هو الرجوع إلى إصدار سابق · جارٍ التنزيل · تحميل · التحديث من الملف · اختر ثنائيًا على هذا الكمبيوتر. يقوم متصفحك بتحميله إلى اللوحة. · التحديث من URL · قم بإعطاء عنوان وستقوم اللوحة بتنزيله بنفسها من الخادم. استخدم هذا عندما يتمكن الخادم من الوصول إلى الملف ولكن لا يمكنك تحميله. · تقوم اللوحة بتنزيل هذا بنفسها، لذا يجب أن يكون العنوان قابلاً للوصول من الخادم. قم بإعطاء الرابط المباشر للملف الثنائي vpn-ui، وليس لصفحة عنه. · التثبيت · يستبدل الثنائي قيد التشغيل ويعيد تشغيل اللوحة. · التحديث متاح · لا يأتي هذا الإصدار بأي ملاحظات. · التحديث الآن · ملاحظات الإصدار · إعادة التشغيل · هذا الثنائي هو نفس الإصدار الذي تعمل عليه اللوحة بالفعل. · تم الرفع، في انتظار التأكيد · التحديث. تتم إعادة تشغيل اللوحة، لذا أعد تحميل هذه الصفحة بعد قليل. · لا يمكن مقارنة إصدار هذا الثنائي بالإصدار قيد التشغيل. · جاري التحميل · رفع · حاوية · لا · نعم · افتراضية · خدمات VPN · تشحن هذه اللوحة نواة Xray المثبتة والمصححة المجمعة في الملف الثنائي. غير مسموح بتغيير أو تحديث الإصدار الأساسي. · Xray مغلق الأساسية · حصل خطأ أثناء تشغيل Xray · Xray · متوقفة · مش معروف · النسخة · اختار بحذر، النسخ القديمة ممكن ما تتوافقش مع الإعدادات الحالية. · هل تريد حقًا تغيير إصدار Xray؟ · سيؤدي هذا إلى تغيير إصدار Xray إلى #version#. · محظور · أغلق ولا تظهر مرة أخرى · تاريخ CPU · الفاصل الزمني لأخذ العينات: {{ .Seconds }} ثانية؛ {{ .Points }} نقاط البيانات. · تصحيح · مباشر · هذا التوزيع خارج أهداف النشر الموصى بها. قد لا تكون حزم المضيف أو وحدات kernel التي تتطلبها بعض البروتوكولات غير متوفرة. · عامل التصفية: · نواة · إشعار · وكيل · التوزيعات المستهدفة · توزيع غير معتمد · تحذير · المتاح · رصيد الترافيك · غير محدود · المستهلك · سجل الوصول · ماتظهرش تاني · الاتصال ده مش آمن. ابعد عن إدخال معلومات حساسة لغاية ما تشغل TLS لحماية البيانات. · تنبيه أمني

</details>

<a id="panel-template-75"></a>
<details>
<summary>login.html</summary>

[web/html/login.html](web/html/login.html)

تسجيل الدخول · إعدادات البانل · أهلا · إخفاء الباسورد · إظهار الباسورد · أهلاً وسهلاً · اكتب الكود من تطبيق المصادقة بتاعك عشان تكمل تسجيل الدخول. · اللغة · الباسورد · الكود · اسم المستخدم

</details>

<a id="panel-template-76"></a>
<details>
<summary>modals/account_info_modal.html</summary>

[web/html/modals/account_info_modal.html](web/html/modals/account_info_modal.html)

نسخ · معطل · تحميل · مفعل · معلومات أكتر · الإدخالات · أونلاين · نفّذ التغيير · مجمد · معلومات الحساب · استهلاك الوارد المحدد · التجديد التلقائي · الأحداث الأقدم · لا توجد أحداث مسجلة. التغييرات قبل بدء التسجيل غير متاحة. · تم تحديث الحساب · تحديد IP · آخر تجديد · سرعة التنزيل والرفع (نحو 10 ثوانٍ) · بدون إدخالات · مفيش حاجة للتسليم في البروتوكول ده. · إجمالي التدفق · تم تجديد العميل. · GRE مش متغطي بالاشتراك. · أيام · انتهاء الصلاحية · الداخل · أبداً · غير محدود · معرف دردشة Telegram · استهلاك بوارد غير معروف · هذا الاستهلاك محسوب ضمن إجمالي الحساب. الوارد غير معروف؛ أضفه مرة واحدة فقط إلى الاستهلاك المحدد لكل وارد. · تاريخ الإنشاء · تصدير PDF · تصدير TXT · بروتوكول · السجلات · جهاز التحكم عن بعد ID · مزيد من المعلومات · منتهية الصلاحية · الاشتراك · العنوان · الباسورد · نقل · اسم المستخدم

</details>

<a id="panel-template-77"></a>
<details>
<summary>modals/admin_modal.html</summary>

[web/html/modals/admin_modal.html](web/html/modals/admin_modal.html)

إغلاق · معطل · مفعل · نشاط العملاء · الوصول لإعدادات النواة · الوصول للإدخالات · السماح بصفحة نظرة عامة · الوصول لإعدادات البانل · الوصول لإعدادات Xray · العمليات المجمعة · إنشاء عميل · إنشاء إدخال · أذونات مخصصة · مسح عميل · مسح إدخال · تعديل عميل · تعديل إدخال · السماح بتجميد حسابات العملاء · احتفظ بمالك لوحة نشط أو عيّن مسؤولاً أعلى آخر أولاً. · إدارة العقد والمواقع · إدارة النظرة العامة · إدارة الموزعين · الاسم المستعار · يحتفظ مالك اللوحة بإدارة المسؤولين والأدوار دون صلاحيات المسؤول الأعلى. · الباسورد · سيبها فاضية عشان تحتفظ بالباسورد الحالي · الصلاحيات · تُورث الأذونات من هذا الدور وتتحدث عند تغييره. · اسم الدور · تحديد الكل · سوبر أدمن · كل الأذونات مفعلة. العمليات المحمية للملكية متاحة فقط لمالك اللوحة. · اسم المستخدم · عرض المجموعات · اختر مجموعات المسؤول. يُحدَّد الوصول إلى المداخل تلقائيًا من هذه المجموعات، وتحدِّد الأذونات العمليات المسموح بها. · إنشاء مجموعات · حذف المجموعات · تعديل المجموعات · لا توجد مجموعات متاحة. أضف الاتصالات الواردة إلى مجموعة أولاً. · المجموعات · متأكد؟

</details>

<a id="panel-template-78"></a>
<details>
<summary>modals/awg_config_modal.html</summary>

[web/html/modals/awg_config_modal.html](web/html/modals/awg_config_modal.html)

اتنسخ · نسخ · تحميل · التكوين AmneziaWG · لا يتوفر تكوين AmneziaWG لهذا الحساب حتى الآن. · تكوين فقدان الذاكرة WG

</details>

<a id="panel-template-79"></a>
<details>
<summary>modals/client_bulk_modal.html</summary>

[web/html/modals/client_bulk_modal.html](web/html/modals/client_bulk_modal.html)

عملاء · إغلاق · تعليق · عدد العملاء · ابدأ بعد أول استخدام · المدة · أول واحد · آخر واحد · طريقة · لاحقة · بادئة · تتم إضافته إلى كل حساب في الدفعة. · يقوم الخادم بإصدار بيانات الاعتماد الخاصة بكل حساب. قم بتغييرها واحدة تلو الأخرى من قائمة العملاء. · اختر إدخالا واحدا على الأقل من تبويب الإدخالات. · تبدأ الساعة عند الاتصال لأول مرة، وليس عند الحفظ. · الإدخالات · مأخوذة · من هذه الأسماء تنتمي بالفعل إلى حساب. يجب أن يكون البريد الإلكتروني فريدًا في كل رسالة واردة، لذا سيرفض الخادم الدفعة بأكملها. · لن تؤدي هذه الدفعة إلى إنشاء أي شيء. التحقق من العد، أو الأرقام الأولى والأخيرة. · المزيد · إجمالي التدفق · تشير الأحرف x الثمانية إلى الاسم العشوائي الذي يُعطى لكل حساب عند إنشائه. · تتم إعادة ضبط حركة المرور في هذه الدورة. 0 إيقاف تشغيله. · تجديد كل · لا يمكن أن يكون العميل على إدخالين من نوع l2tp أو pptp أو ikev2 في نفس الوقت. هذه البروتوكولات تشترك في خدمة واحدة لا تحدد الإدخال الذي ينتمي إليه تسجيل الدخول، لذلك سيتم خدمة العميل دائما من الإدخال ذي المعرف الأصغر. · تحديد الكل · أيام · انتهاء الصلاحية · أبداً · غير محدود · الهوية · معاينة · معرف دردشة Telegram · غير مرتبط · استخدم المدة · اختر تاريخًا · 0 = بدون انتهاء · 0 = غير محدود (الوحدة: جيجابايت) · تُطبّق تغييرات المجموعة على جميع مستخدميها. أضف الاتصالات الواردة الجديدة إلى مجموعة قبل استخدامها. · لا توجد مجموعات متاحة. أضف الاتصالات الواردة إلى مجموعة أولاً. · المجموعات · البادئة+الرقم+Postfix · عشوائي · عشوائي + بادئة · عشوائي+بادئة+رقم · عشوائي + بادئة + رقم + Postfix · أيام لكل جيجابايت · متأكد؟

</details>

<a id="panel-template-80"></a>
<details>
<summary>modals/client_membership_modal.html</summary>

[web/html/modals/client_membership_modal.html](web/html/modals/client_membership_modal.html)

إلغاء · إغلاق · تعليق · التنزيل بعد الحد · يتطلب الاستخدام العادل باقة غير محدودة وحد استهلاك موجبًا وسرعتي تنزيل ورفع. · عرض الاستخدام العادل في صفحة الاشتراك · تُطبّق السرعات العادية حتى بلوغ حد الاستهلاك للدورة الحالية. بعد ذلك يُطبّق الحد الأقل في كل اتجاه. · حد استهلاك البيانات · الاستخدام العادل · بيانات غير محدودة · الرفع بعد الحد · تسجيل نشاط الاتصال · تسجيل عناوين IP المصدر والنطاقات المرئية لهذا العميل عند استخدام Xray المحلي. · ابدأ بعد أول استخدام · المدة · أضف عميل · إضافة عميل · انتهت صلاحية هذا الحساب بالفعل. أدخل عدد أيام جديدا لتحديد مهلة جديدة؛ وترك الحقل كما هو يبقي المهلة السابقة. · المصادقة · التجديد التلقائي · بعد حفظ الإعداد، يتجدد الاشتراك تلقائيًا عند نفاد حصة البيانات أو انتهاء الصلاحية. · حد التجديد التلقائي · ٠ يعني تجديدات تلقائية غير محدودة · اترك الحقل فارغًا لاستخدام حصة الباقة الحالية أو مدتها. القيمة 0 تعني بلا حد. · مرات التجديد المتبقية · تصفير عدّاد التجديدات الناجحة · التجديدات المستخدمة · يؤدي تغيير أحد هذه العناصر إلى تسجيل خروج الحساب من كل وارد يستخدمه، حتى يقوم المشترك بتحديث التكوين الخاص به. · بيانات الاعتماد · مجموعة واحدة لكل حساب، تتم مشاركتها بواسطة كل وافد يخدمها. يتم استخدام الحقل فقط بواسطة البروتوكولات المدرجة بجانبه. · تبدأ الساعة عند الاتصال لأول مرة، وليس عند الحفظ. · تعديل عميل · إيقاف يوقف الحساب عند كل وارد مرة واحدة. · الإدخالات · حد الأجهزة · حد الأجهزة يمكن أن يكون أقل من حد الإدخال فقط. أي رقم أكبر يخفض إلى قيمة الإدخال، لأن عناوين كل حساب توزع في كتلة بهذا الحجم. · عدد الأجهزة المتزامنة لهذا الحساب. اتركه فارغا ليتبع الإدخال. · حد التنزيل · يتبع الإدخال · حد الـ IP · عدد العناوين المصدر المتزامنة. القيمة 0 تتبع الإدخال. · 0 = بلا حدود، وعلى إدخال محدود السرعة يعفي هذا الحساب من التقييد. اتركه فارغا ليتبع الإدخال. وإذا كان الحساب على أكثر من إدخال، يطبق الحد الأشد. وحدات السرعة: KB/s وMB/s بايتات في الثانية بأساس 1024؛ Mbps ميغابت في الثانية. · تُطبق الحدود فقط على البروتوكولات المحددة التي تدعمها. حد IP يحسب عناوين المصدر المتزامنة، وليس الأجهزة خلف NAT نفسه. · حد الرفع · كل خانة هنا فارغة افتراضيا، ما يعني أن هذا الحساب يتبع ما تحدده الإدخالات التي يعمل عليها. املأ خانة واحدة لتجاوز الإدخال لهذا الحساب وحده. · اسم المستخدم Naive · بدون إدخالات · الحساب موجود ويحتفظ ببياناته وحصته وسجل استهلاكه، لكن مفيش أي إدخال بيخدمه، يعني مش هيقدر يوصل لحد ما تختار واحد. · تجديد · مدة الباقة (أيام) · تتم إعادة ضبط حركة المرور في هذه الدورة. 0 إيقاف تشغيله. · تجديد كل · لا يمكن أن يكون العميل على إدخالين من نوع l2tp أو pptp أو ikev2 في نفس الوقت. هذه البروتوكولات تشترك في خدمة واحدة لا تحدد الإدخال الذي ينتمي إليه تسجيل الدخول، لذلك سيتم خدمة العميل دائما من الإدخال ذي المعرف الأصغر. · سر · تحديد الكل · مدخل 2022-blake3 له مفتاحه الخاص المولَّد لكل عضوية، ولا يستخدم كلمة المرور أعلاه. افتح إعداداته أو رمز QR لإعطاء العميل القيمة الصحيحة. · كلمة المرور هي base64 من طول المفتاح الذي يتطلبه Shadowsocks-2022 الوارد. يقبلها كل بروتوكول آخر كسلسلة عادية. · أيام · منتهي · انتهاء الصلاحية · الداخل · اليسار · أشهر · أبداً · عميل جديد · قم بالتعبئة أثناء الكتابة. · غير محدود · المستهلك · سنوات · الهوية · الحدود · متصل · الاتصال بتلغرام · تم نسخ رابط الاتصال · نسخ رابط الاتصال · حدّد رابط الاتصال في الحقل وانسخه · قطع الاتصال بتلغرام · غير متصل · إنشاء رابط جديد · معرف دردشة Telegram · انتهاء صلاحية الرابط · غير مرتبط · تحديث حالة تلغرام · غير مستخدم من قبل أي وارد محدد · استخدم المدة · اختر تاريخًا · UUID · اسم مستخدم VPN · 0 = بدون انتهاء · 0 = غير محدود (الوحدة: جيجابايت) · تُطبّق تغييرات المجموعة على جميع مستخدميها. أضف الاتصالات الواردة الجديدة إلى مجموعة قبل استخدامها. · لا توجد مجموعات متاحة. أضف الاتصالات الواردة إلى مجموعة أولاً. · المجموعات · الإيميل · مفعل · إعادة ضبط الترافيك · متأكد إنك عايز تعيد ضبط الترافيك؟ · إجمالي التدفق · أيام لكل جيجابايت · وسم الإعلان · ضبط وسم لهذا الحساب وحده ينقل الاتصال الوارد كله إلى مرحلات تليجرام الوسيطة. وكل حساب آخر على هذا الاتصال الوارد يخرج هو أيضا مباشرة من هذا الخادم، ولا تنطبق قواعد توجيه Xray لديك على أي منها. امسح الوسم عن كل الحسابات هنا لاستعادة التوجيه. · روج لقناة راعية بوسم من @MTProxybot. اقرأ التحذير قبل التفعيل: فهو يوقف توجيه Xray لكل الحسابات على هذا الاتصال الوارد. · 32 حرفا ست عشريا من @MTProxybot · الباسورد · حفظ · معرّف الاشتراك · متأكد؟

</details>

<a id="panel-template-81"></a>
<details>
<summary>modals/dns_presets_modal.html</summary>

[web/html/modals/dns_presets_modal.html](web/html/modals/dns_presets_modal.html)

تثبيت · العائلي

</details>

<a id="panel-template-82"></a>
<details>
<summary>modals/gre_config_modal.html</summary>

[web/html/modals/gre_config_modal.html](web/html/modals/gre_config_modal.html)

اتنسخ · معطل · عنوان IPv4 العام لراوتر العميل · أدخل عنوان IPv4 العام لراوتر هذا العميل. اتركه فارغًا لعنوان متغير. احفظ لإعادة إنشاء الإعدادات. · تحميل .txt · البوابة (مسارها الافتراضي) · شكله الصادر، صندوقًا تلو الآخر · إعداد Linux (انقر للنسخ) · إعداد MikroTik RouterOS (انقر للنسخ) · عنوان الخادم ("البعيد") · عنوان النفق الخاص بهم · لا توجد فتحات نظير GRE حتى الآن. قم بتحرير حساب العميل، وأدخل عنوان IP العام لجهاز التوجيه أو اتركه فارغًا للحصول على عنوان ديناميكي، ثم احفظه. · استخدم هذا الوارد باعتباره الصادر · /32 من كتلة هذا الحساب، وليس زوجًا/30 · تغليف FOU · ميناء فو · إعداد جري · نسخة آيك · معرّف IPsec المحلي · IPsec اختياري: يتم قبول كل من GRE المشفر والعاري. · مفتاح IPsec المشترك مسبقًا · معرّف IPsec البعيد · مطلوب IPsec: سيتم إسقاط GRE العاري من هذا العميل. · اتركه فارغا · إذا تركت فارغة، فإن كلا الجانبين يستمدان نفس القيمة · اتركه فارغًا على مضيف ذو منزل واحد · العنوان المحلي · TTL الخارجي لكل جانب وليس من الضروري أن يتطابق · عنوان نفق النظير · عنوان الخادم · الهوية التي تقدمها هذه اللوحة · ينتمي العنوان العام للخادم البعيد إلى حقل Peer IP لهذا الحساب. اترك كلا العنوانين فارغين فقط لـ GRE الخام الديناميكي؛ يتطلب FOU نظيرًا مثبتًا. · يقبل هذا الوارد أي هوية من النظير · يقبل هذا الوارد أيًا منهما، وبالتالي تشغيل أو إيقاف كلا العملين · هذا الوارد يتوقع GRE العاري · هذا الوارد لا يستخدم FOU لهذا النظير · يتطلب هذا الوارد IKEv2 · MTU الفعالة لهذا الوارد · هذه اللوحة، حيث يصل إليها الجانب البعيد · يتم تثبيت فتحة النظير هذه وملفوفة في UDP · عنوان النفق · غير مشفر: يحمل هذا النفق نصًا واضحًا. · IPsec المفتاح المشترك مسبقًا · حفظ

</details>

<a id="panel-template-83"></a>
<details>
<summary>modals/inbound_info_modal.html</summary>

[web/html/modals/inbound_info_modal.html](web/html/modals/inbound_info_modal.html)

تعليق · اتنسخ · نسخ · خلص · معطل · اسم الدومين · تحميل · مفعل · تشفير · المستضيف · آخر متصل · مفيش · يوم/أيام · مجمد · الوكيل الخارجي · التدفق · تحديد IP · سجل IP · امسح السجل · العنوان · عميل · تاريخ الإنشاء · بورت الوجهة · تفاصيل · الإيميل · المدة · الشبكة · بورت · عنوان الهدف · إجمالي التدفق · تاريخ التحديث · الإعدادات · URL · رابط جيسون · ابق على قيد الحياة · الوضع · لا نواة تون · رابط الاشتراك · الاشتراك URL · معرف الدردشة Telegram · حدث خطأ أثناء تحميل عناوين IP · رابط · المصادقة · عناوين IP المسموح بها · المفتاح المشترك · المفتاح العام · المفتاح السري · الباسورد · مسار · بروتوكول · المتبقي · أمان · الحالة · نقل · استخدام · اسم المستخدم

</details>

<a id="panel-template-84"></a>
<details>
<summary>modals/inbound_modal.html</summary>

[web/html/modals/inbound_modal.html](web/html/modals/inbound_modal.html)

إلغاء · إغلاق · المدة · حدود الوصول · كل من CA وشهادة الخادم ومسارات مفتاح الخادم كلها مطلوبة · مطلوبة شهادة CA وشهادة الخادم · تمكين TCP أو UDP أو كليهما · الوكيل الخارجي · الهوية · المستمع · الشبكة · السياسة · يجب أن يكون المنفذ من 1 إلى 65535 · يحتاج وضع PSK إلى مفتاح مشترك مسبقًا · إجمالي التدفق · أمان · لن يبدأ هذا البروتوكول بدون شهادة الخادم ومفتاحه · إعدادات · استنشاق · يجب أن يكون منفذ TCP من 1 إلى 65535 · TLS-Crypt قيد التشغيل، لذا مفتاحه مطلوب · TLS-Crypt قيد التشغيل، لذا فإن المسار الرئيسي الخاص به مطلوب · نقل · يجب أن يكون منفذ UDP من 1 إلى 65535 · مجموعة XHTTP هذه هي المجموعة التي يرفضها القلب تمامًا · لا شيء يمنع هذا. · يجب تحديد تشفير واحد على الأقل · لن يتلقى عملاء Clash وmihomo هذا الوارد · توليد على أي حال · يجب أن يكون المنفذ رقمًا صحيحًا بين 1 و65535 · شهادة موقعة ذاتيًا — تحذير عميل IKEv2 · شهادة موقعة ذاتيًا — تحذير Windows SSTP · يرفض عميل Windows SSTP المدمج الشهادات الموقعة ذاتيًا ما لم تقم باستيراد المرجع المصدق (CA) إلى مخزن مراجع شهادات الجذر الموثوقة بالجهاز وتعيين NoCertRevocationCheck=1 في السجل. لا يوجد خيار "تجاهل الشهادة" في عميل Windows الأصلي. بالنسبة للمستخدمين الحقيقيين، يفضلون شهادة موقعة من CA مرتبطة باسم مضيف. هل ترغب في إنشاء شهادة موقعة ذاتيًا على أي حال؟ · يرفض عملاء Windows/iOS/Android IKEv2 الأصليون الشهادات الموقعة ذاتيًا ما لم تقم باستيراد المرجع المصدق (CA) الذي تم إنشاؤه إلى الجذور الموثوقة للجهاز. تفضل شهادة موقعة من CA مرتبطة باسم مضيف للمستخدمين الحقيقيين. هل تريد إنشاء شهادة خادم CA + موقعة ذاتيًا على أي حال؟ · متأكد؟

</details>

<a id="panel-template-85"></a>
<details>
<summary>modals/membership_info_modal.html</summary>

[web/html/modals/membership_info_modal.html](web/html/modals/membership_info_modal.html)

نسخ · معطل · تحميل · مفعل · معلومات أكتر · أوفلاين · استهلاك الوارد المحدد · مفيش حاجة للتسليم في البروتوكول ده. · انتهاء الصلاحية · استهلاك بوارد غير معروف · هذا الاستهلاك محسوب ضمن إجمالي الحساب. الوارد غير معروف؛ أضفه مرة واحدة فقط إلى الاستهلاك المحدد لكل وارد. · تصدير PDF · تصدير TXT · بروتوكول · جهاز التحكم عن بعد ID · العنوان · الباسورد · نقل · اسم المستخدم

</details>

<a id="panel-template-86"></a>
<details>
<summary>modals/nord_modal.html</summary>

[web/html/modals/nord_modal.html](web/html/modals/nord_modal.html)

معطل · مفعل · تسجيل الدخول · تسجيل خروج · لم يتم العثور على خوادم للبلد المحدد · تمت إضافة NordVPN للخارج · تم تحديث NordVPN للخارج · رمز الوصول · أضف مخرج · كل المدن · المدينة · الدولة · الحمل · حالة المخرج · المفتاح الخاص · الخادم · إعدادات · إعادة ضبط · حفظ

</details>

<a id="panel-template-87"></a>
<details>
<summary>modals/prompt_modal.html</summary>

[web/html/modals/prompt_modal.html](web/html/modals/prompt_modal.html)

إلغاء · متأكد؟

</details>

<a id="panel-template-88"></a>
<details>
<summary>modals/qrcode_modal.html</summary>

[web/html/modals/qrcode_modal.html](web/html/modals/qrcode_modal.html)

اتنسخ · الاشتراك · استخدم IPv4 للمضيف

</details>

<a id="panel-template-89"></a>
<details>
<summary>modals/representative_role_modal.html</summary>

[web/html/modals/representative_role_modal.html](web/html/modals/representative_role_modal.html)

السماح بجميع المجموعات · المجموعات المسموحة · الدور التمثيلي · كافة المستخدمين · إنشاء · مسح · تعطيل صلاحية العرض عند نفاد الحصة · قطع اتصال المستخدمين عند تعطيل الموزع · قطع اتصال المستخدمين عند نفاد حصة الموزع · الحد الأقصى لحصة بيانات كل مستخدم (GB) · الحد الأقصى لعدد المستخدمين · الحد الأدنى لحصة بيانات كل مستخدم (GB) · اسم · المستخدمون الخاصون · عرض · إعادة ضبط الاستخدام · إلغاء الاشتراك · تعديل · صلاحيات إدارة المستخدمين

</details>

<a id="panel-template-90"></a>
<details>
<summary>modals/reseller_modal.html</summary>

[web/html/modals/reseller_modal.html](web/html/modals/reseller_modal.html)

إغلاق · تعديل · المندوب لازم يجهّز تطبيق المصادقة الخاص به قبل استخدام اللوحة. إلغاء الشرط لا يعطّل المصادقة الثنائية المفعّلة. · إلزام المصادقة الثنائية · نشاط العملاء · السماح بتجميد حسابات العملاء · لا توجد مجموعات متاحة. أضف الاتصالات الواردة إلى مجموعة أولاً. · اختر مجموعات الممثل. تُطبّق تغييرات مداخل المجموعة تلقائيًا. يحدّد دور الممثل المجموعات التي يمكن إسنادها. · المجموعات · الحد الأدنى للتعبئة (جيجابايت) · السماح بصفحة نظرة عامة · صفحة نظرة عامة بتوصف السيرفر نفسه: الكيرنل، المعالج، الديسك، الآي بي العام، وتحديثات البانل. مفيش حاجة فيها تخص الموزع، فهي مخفية عنه افتراضيًا. فعّل ده عشان الموزع ده يقدر يفتح صفحة نظرة عامة وتظهرله في القائمة الجانبية. · إدارة النظرة العامة · ما إذا كانت النظرة العامة مخصصة لهم للقراءة فقط، أو يمكن استخدامها أيضًا. يحتاج إلى السماح بنظرة عامة، وهي الصفحة التي تظهر عليها عناصر التحكم هذه. لاحظ أن كل واحدة منها (إعادة تسمية اللوحة، وأزرار Xray، والملفات الجغرافية) تحتاج أيضًا إلى إذن لا يحمله دور البائع، لذلك لا يكشف مفتاح التبديل هذا بمفرده عن أي شيء يمكن للبائع استخدامه حاليًا. ومن هنا تكون المنحة موجودة بالفعل في اليوم الذي تصبح فيه إحدى هذه الإجراءات ملكًا لهم. · مفعل · الاسم المستعار · الباسورد · سيبها فاضية عشان تحتفظ بالباسورد الحالي · ضيف جيجابايت لرصيد الموزع ده. الكمية بتروح على طول للترافيك المتاح عنده للبيع. · الدور التمثيلي · تحديد الكل · رصيد الترافيك · الرصيد بالجيجابايت اللي الموزع ده بينشئ منه الحسابات. لما يعمل حساب 10 جيجا بيتخصم 10 جيجا من الرصيد. لما تمسح حساب أو تخصم من ترافيكه، بيترد بس الجزء اللي العميل معملوش استهلاك. · غير محدود · بيتخطى فحص الرصيد. الاستهلاك لسه بيتحسب، فلو حطيت حد بعد كده هيتحسب عليه كل اللي باعه قبل كده. · اسم المستخدم · إضافة دور · لا توجد أدوار بعد. أضف دورًا أولاً. · حدد دورًا · حدث خطأ ما · متأكد؟

</details>

<a id="panel-template-91"></a>
<details>
<summary>modals/ssh_config_modal.html</summary>

[web/html/modals/ssh_config_modal.html](web/html/modals/ssh_config_modal.html)

اتنسخ · نسخ · تحميل · تفاصيل الاتصال · لا يتوفر تكوين SSH لهذا الحساب حتى الآن. · مشاركة الرابط (المسح أو الاستيراد) · sing-box الصادرة · التكوين SSH · تكوين سش

</details>

<a id="panel-template-92"></a>
<details>
<summary>modals/text_modal.html</summary>

[web/html/modals/text_modal.html](web/html/modals/text_modal.html)

اتنسخ · نسخ

</details>

<a id="panel-template-93"></a>
<details>
<summary>modals/two_factor_modal.html</summary>

[web/html/modals/two_factor_modal.html](web/html/modals/two_factor_modal.html)

إلغاء · تأكيد · اتنسخ · الباسورد الحالي · 1. امسح رمز QR هذا في تطبيق المصادقة أو انسخ الرمز الموجود بجانب رمز QR والصقه في التطبيق · 2. أدخل الرمز من التطبيق · لإعداد المصادقة الثنائية، قم ببعض الخطوات:

</details>

<a id="panel-template-94"></a>
<details>
<summary>modals/warp_modal.html</summary>

[web/html/modals/warp_modal.html](web/html/modals/warp_modal.html)

إنشاء · مسح · معطل · مفعل · معلومات أكتر · إجمالي التدفق · المفتاح الخاص · نوع الحساب · تم تمكين الجهاز · الجهاز ID · طراز الجهاز · اسم الجهاز · مفتاح · مفتاح الترخيص · الدور · بيانات WARP+ · WARP/WARP+ مفتاح الترخيص · رمز الوصول · معلومات الحساب · أضف مخرج · حالة المخرج · إعدادات · إعادة ضبط · تحديث · استخدام

</details>

<a id="panel-template-95"></a>
<details>
<summary>modals/warp_socks_modal.html</summary>

[web/html/modals/warp_socks_modal.html](web/html/modals/warp_socks_modal.html)

إغلاق · اختر كيفية التوجيه عبر Cloudflare WARP: · جوارب WARP (WARP-CLI الرسمية) · أضف SOCKS للخارج · SOCKS outbound added — Xray now routes through the local WARP proxy. · يقوم بتثبيت Cloudflare warp-cli الرسمي على الخادم وتشغيله في وضع الوكيل SOCKS5 على المنفذ المختار. ثم أضف الاتجاه الصادر لتوجيه Xray عبر 127.0.0.1:&lt;port&gt;. · التثبيت والاتصال · منفذ SOCKS5 · أعد التثبيت · إلغاء التثبيت · WARP WireGuard · تم بنجاح

</details>

<a id="panel-template-96"></a>
<details>
<summary>modals/wgc_config_modal.html</summary>

[web/html/modals/wgc_config_modal.html](web/html/modals/wgc_config_modal.html)

اتنسخ · نسخ · تحميل · لا يتوفر تكوين WireGuard لهذا الحساب حتى الآن. · التكوين WireGuard · تكوين WireGuard

</details>

<a id="panel-template-97"></a>
<details>
<summary>modals/xray_balancer_modal.html</summary>

[web/html/modals/xray_balancer_modal.html](web/html/modals/xray_balancer_modal.html)

إغلاق · احتياطي · أقل تحميل · الأقل بينغ · عشوائي · جولة روبن · المحددات · استراتيجية الموازن · التبديل عند الفشل · المسارات الصادرة الاحتياطية · يُستخدم المسار الأساسي ما دام سليماً. عند تعطله يُختار المسار الاحتياطي السليم الأقل زمناً للاستجابة. · المسار الصادر الأساسي · تبديل البوابة · عدد الاختبارات العادية في الجولة · مسارات الطوارئ · عدد اختبارات الطوارئ في الجولة · الفاصل بين اختبارات الطوارئ · الفاصل بين الاختبارات العادية · حد التأخير (مللي ثانية) · المسار الصادر الرئيسي · دقائق · ثوانٍ · المسارات الاحتياطية بالترتيب · تاج · تاج فريد · متأكد؟

</details>

<a id="panel-template-98"></a>
<details>
<summary>modals/xray_dns_modal.html</summary>

[web/html/modals/xray_dns_modal.html](web/html/modals/xray_dns_modal.html)

إغلاق · تأكيد · بورت · الاستعلام النهائي · تخطي التراجع · تعطيل الكاش · الدومينات · العناوين المتوقعة · استراتيجية الاستعلام · عناوين IP غير متوقعة · العنوان

</details>

<a id="panel-template-99"></a>
<details>
<summary>modals/xray_fakedns_modal.html</summary>

[web/html/modals/xray_fakedns_modal.html](web/html/modals/xray_fakedns_modal.html)

إغلاق · تأكيد · نطاق IP Pool · حجم المجموعة

</details>

<a id="panel-template-100"></a>
<details>
<summary>modals/xray_outbound_modal.html</summary>

[web/html/modals/xray_outbound_modal.html](web/html/modals/xray_outbound_modal.html)

إغلاق · مفتاح IPsec المشترك مسبقًا · تم استيراد الرابط بنجاح... · رابط خاطئ! · يجب أن يكون كائن XHTTP كائن JSON · إعادة الاتصال · متصل · مجموعة المصادقة · وضع المصادقة · مصادقة PPP · قم بتعيين جميع الرؤوس الأربعة أو لا شيء: فهي تحل محل أنواع الحزم الأربعة معًا، لذا فإن المجموعة الجزئية تكسر نصفها. · شهادة CA · مسار شهادة CA · شهادة العميل · مسار شهادة العميل · تحت · نقطة الاتصال · توجيهات إضافية · تم إلحاق التوجيهات حرفيًا. لا تلصق أبدًا مفتاحًا مضمّنًا أو كتلة tls-auth أو tls-crypt هنا: لا يتم التعامل مع هذا الحقل باعتباره سرًا، لذا يمكن لأي شخص قراءته من خلال إدراج الرسائل الصادرة. استخدم الحقول أعلاه. · تغليف FOU · منفذ FOU · إصدار IKE · تم استيراده إلى النموذج. لا يتم حفظ أي شيء حتى يتم التأكيد. · هذا الملف فارغ. · المفاتيح التي لا يحتوي نموذج النفق على حقل لها، تم استبعادها: · غير موجود في الملف، لذلك يتم الاحتفاظ بالقيمة المخزنة: · ليس تكوين WireGuard: من المتوقع قسم أو مفتاح = زوج القيمة على السطر · ليس تكوين WireGuard: فهو لا يحمل مفتاحًا خاصًا [واجهة] ولا مفتاحًا عامًا [نظيرًا]. · لا يمكن قراءة هذا الملف. · تخطي التحقق من الشهادة · IPsec · معرف محلي IPsec · IPsec المفتاح المشترك مسبقًا · المفتاح هو المفتاح: اتركه فارغًا لنفق عادي بدون IPsec. · معرف بعيد IPsec · اتركه فارغًا للحفاظ على السر المخزن · البقاء على قيد الحياة (بالثواني) · مفتاح العميل · مسار مفتاح العميل · كلمة مرور مفتاح العميل · العنوان المحلي · المعرف المحلي · تشفير MPPE · PPTP بدون MPPE عبارة عن نفق نص واضح. وهو أيضًا الإعداد الوحيد الذي يعمل فيه PAP أو CHAP، لأن مفاتيح MPPE تأتي من تبادل MS-CHAP. · لا يحتوي هذا الإصدار على برنامج تشغيل له. · تعطيل DTLS (TLS فقط) · بروتوكول العميل · الباسورد · عنوان نفق النظير · المفتاح العام النظير · بورت · المفتاح المشترك مسبقًا · المفتاح الخاص · ملف تعريف OpenVPN (.ovpn) · نقل · وكيل HTTP · يتطلب شهادة الخادم EKU · محدد حركة المرور عن بعد · عنوان الخادم · رقم التعريف الشخصي لشهادة الخادم · معرف الخادم المتوقع · وكيل SOCKS5 · اطلب خادم VPN من خلال هذا الوكيل. يتم وكيل الاتصال الخارجي فقط؛ يبقى عنوان الخروج هو VPN. يحتاج ملف تعريف UDP إلى الوكيل للسماح بـ UDP ASSOCIATE - إذا لم يكن كذلك، فاستخدم ملف تعريف TCP الخاص بالموفر. · كلمة مرور الوكيل · منفذ الوكيل · اسم مستخدم الوكيل · مفتاح مصادقة tls · مفتاح tls-crypt · شهادات من الملفات · سر TOTP · عنوان النفق · فوق · اسم المستخدم · ستتم إزالته عند الحفظ · متأكد؟

</details>

<a id="panel-template-101"></a>
<details>
<summary>modals/xray_reverse_modal.html</summary>

[web/html/modals/xray_reverse_modal.html](web/html/modals/xray_reverse_modal.html)

إغلاق · جسر · دومين · تواصل · بوابة · تاج · النوع · إدخال · مخرج · متأكد؟

</details>

<a id="panel-template-102"></a>
<details>
<summary>modals/xray_rule_modal.html</summary>

[web/html/modals/xray_rule_modal.html](web/html/modals/xray_rule_modal.html)

إغلاق · مستخدم · الشبكة · بورت · اسم · قيمة · السمات · علامة الموازن · على سبيل المثال عنوان البريد الإلكتروني · العلامات الواردة · العلامة الصادرة · عناوين IP المصدر · منفذ المصدر · طريق VLESS · ماينفعش تستخدم balancerTag و outboundTag مع بعض. لو اتستخدموا مع بعض، outboundTag هو اللي هيشتغل. · دومين · عناصر مفصولة بفواصل · بروتوكول · متأكد؟

</details>

<a id="panel-template-103"></a>
<details>
<summary>nodes.html</summary>

[web/html/nodes.html](web/html/nodes.html)

إلغاء · تأكيد · مسح · تعديل · مفعل · متجاوَز · حفظ هذا التجاوز وإعادة كتابة الملف وإعادة تشغيل النواة الآن؟ · يلزم إعادة التشغيل لإنهاء الإعداد · لا تقوم هذه النواة بشحن وحدات PPP/L2TP التي تحتاجها L2TP وPPTP. قام برنامج الإعداد بتثبيت نواة تقوم بذلك وتعيينها كتمهيد افتراضي. يقوم Linux فقط بتحميل الوحدات الجديدة تمامًا من تمهيد جديد، لذلك يلزم إعادة تشغيل واحدة للانتهاء. · عرض سجل الخطوات · إضافة العقدة · المجال العام أو IP الخاص بالعقدة · قم بتحديث وكيل العقدة لتمكين عناصر التحكم في وقت التشغيل وتحرير التكوين. · تُطبَّق التغييرات على العقدة المحددة. استبدال الملف بالكامل يحل محل الإعدادات التي ينشئها النظام؛ عند إضافة مستخدمين جدد قد يلزم إلغاء الاستبدال والعودة للإعدادات المُولَّدة. إيقاف خدمات VPN يُبقي وكيل الإدارة متصلًا. · إعدادات النواة · تم نسخ الأمر · أمر النسخ · حدد النوى المطلوبة في هذه العقدة فقط. يتم تثبيت Xray باعتباره تبعية للتوجيه/المحاسبة عندما يحتاجها مركز VPN الأساسي. قد تحتاج حزم kernel المطلوبة إلى الوصول إلى الشبكة. · إدارة الأنوية · هل تريد حذف هذه العقدة؟ قم بإزالة وارداته أولاً. · لا توجد عقد متصلة · فيها غلطة · أضف عقدة، وقم بتشغيل أمر التثبيت الخاص بها على الخادم البعيد، ثم قم بتثبيت النوى المطلوبة هنا. قم بتعيين الوارد إلى تلك العقدة وإضافتها إلى حساب العميل نفسه. · افتح اللوحة المركزية باستخدام HTTPS قبل توصيل العقد. للحصول على شهادة خاصة، استخدم خيار ملف CA المثبت. · تم التثبيت، لا يوجد نشاط وارد · أمر تثبيت العقدة · فشل التثبيت · تثبيت النوى المحددة · النوى المثبتة · التثبيت · اسم الموقع · ألمانيا / فرانكفورت · لا يوجد ملف وارد أو ملف تكوين لهذا المركز حتى الآن. قم بإنشاء الوارد أولاً. · غير مثبت · غير متصل / معطل · متصل · قم بتشغيل هذا الأمر كجذر على الخادم البعيد. تنتهي صلاحية رمز الاقتران أحادي الاستخدام خلال 15 دقيقة. لم يتم تثبيت أي شبكة VPN أساسية حتى تطلب واحدًا هنا. · في انتظار العقدة لتلقي الطلب · تتطلب تبعية kernel إعادة التشغيل يدويًا على هذه العقدة. · إعادة الاتصال · إعادة تشغيل · شغالة · حفظ وتطبيق · تحديد الكل · حدد الأمر وانسخه · قد تخدم التبعيات المشتركة أنوية أخرى. إيقاف النوى التابعة قبل إيقاف التبعية المشتركة؛ قم بإزالة النوى التابعة قبل إزالة Xray. تم تضمين RADIUS وSSH في الوكيل: تؤدي الإزالة إلى تعطيل الميزة الخاصة بهما. · ابدأ · إيقاف · متوقف · العقد والمواقع · إزالة النواة · هل تريد إزالة هذا النواة؟ سيتم الاحتفاظ بوارداتها ومستخدميها وعداداتها؛ ستتوقف اتصالات VPN المتأثرة. · إعادة ضبط

</details>

<a id="panel-template-104"></a>
<details>
<summary>resellers.html</summary>

[web/html/resellers.html](web/html/resellers.html)

إلغاء · إغلاق · تأكيد · مسح · معطل · تعديل · مفعل · جاري التحميل... · لا توجد بيانات. · في انتظار الإعداد · إلزام المصادقة الثنائية · هل تريد نقل هذا الحساب وعملائه إلى سلة المحذوفات؟ ستُحفظ إعداداتهم وحصصهم وصلاحيتهم. · المصادقة الثنائية · المجموعات · الحسابات · إضافة موزع · السماح بصفحة نظرة عامة · إدارة النظرة العامة · المتاح · مسح موزع · إزالة البائع وحذف حساباته · تمسح الموزع ده؟ مش هينفع ترجع فيها. · سوف يتأثر الحساب (الحسابات). اختر ما يجب فعله معهم: · قم بإزالة البائع، واحتفظ بالحسابات · تستمر الحسابات في العمل وتنتقل إلى المسؤول. يتوقفون عن الاعتماد على أي رصيد من الموزعين. · تعديل موزع · شحن رصيد · الكمية (جيجابايت) · ضيف جيجابايت لرصيد الموزع ده. الكمية بتروح على طول للترافيك المتاح عنده للبيع. · شحن رصيد الترافيك · الموزعين · غير محدود · المستهلك · اسم المستخدم · إضافة دور · هل تريد حذف هذا الدور غير المستخدم؟ · لا توجد أدوار بعد. أضف دورًا أولاً. · أدوار الموزعين

</details>

<a id="panel-template-105"></a>
<details>
<summary>security.html</summary>

[web/html/security.html](web/html/security.html)

معطل · تعديل · مفعل · إلزام المصادقة الثنائية · المسؤول يطلب المصادقة الثنائية. فعّلها قبل استخدام اللوحة. لا يمكن تعطيلها طالما الشرط مفعّل. · افتح تيليجرام وأكّد الربط · قطع الاتصال · إنشاء رابط تيليجرام · غير متصل · تيليجرام · أمان الحساب · نسخ رابط الاتصال · تم حفظ الإعداد · بوت Telegram · الباسورد الحالي · الباسورد الجديد · المصادقة الثنائية · يضيف طبقة إضافية من المصادقة لتعزيز الأمان. · تعطيل المصادقة الثنائية · أدخل الرمز من التطبيق لإزالة المصادقة الثنائية. · تفعيل المصادقة الثنائية · إعلان العلامة التجارية · اسم العلامة التجارية · التواصل مع الدعم · حفظ · 🔄 تجديد · الكود

</details>

<a id="panel-template-106"></a>
<details>
<summary>settings/panel/general.html</summary>

[web/html/settings/panel/general.html](web/html/settings/panel/general.html)

إنشاء العملاء تلقائيًا · حذف العملاء تلقائيًا · مفصولة بفواصل؛ الافتراضي: صحيح، 1، نعم، تشغيل · سلسلة تشبه كرون، على سبيل المثال. @every 1m · انتهاء الصلاحية الافتراضي (أيام) · الحد الافتراضي IP · الإجمالي الافتراضي (GB) · تمكين مزامنة LDAP · تمكين عندما تكون السمة معطلة (على سبيل المثال، shadowInactive) · سمة العلم العامة (اختياري) · إذا تم تعيينه، فسيتجاوز علامة VLESS؛ على سبيل المثال shadowInactive · العلامات الواردة · عكس العلم · المضيف LDAP · منفذ LDAP · لم يتم العثور على واردات. الرجاء إنشاء واحد في Inbounds. · حدد الواردات لإدارتها (إنشاء تلقائي/delete) · جدول المزامنة · القيم الصادقة · استخدم TLS (LDAPS) · سمة المستخدم (اسم المستخدم/email) · مرشح المستخدم · سمة العلامة VLESS · اسم العلامة التجارية · يظهر في صفحة تسجيل الدخول وصفحات اللوحة وعنوان المتصفح. اتركه فارغًا للاسم الافتراضي. · الشهادات · التاريخ والوقت · نوع التقويم · المهام المجدولة هتشتغل بناءً على التقويم ده. · تنبيه بتاريخ الانتهاء · استقبل تنبيه قبل ما توصل لتاريخ الانتهاء بالمدة المحددة. (الوحدة: يوم) · الترافيك الخارجي · تنبيه الترافيك الخارجي · يبعت تنبيه لـ API خارجي مع كل تحديث للترافيك. · مسار تنبيه الترافيك الخارجي · تحديثات الترافيك هتتبعت للمسار ده. · اللغة · الإشعارات · حجم الصفحة · حدد حجم الصفحة لجدول الإدخالات. (0 = تعطيل) · دومين الاستماع · اسم الدومين للبانل. (سيبه فاضي عشان يستمع على كل الدومينات والـ IPs) · IP الاستماع · عنوان IP للبانل. (سيبه فاضي عشان يستمع على كل الـ IPs) · بورت الاستماع · رقم البورت للبانل. (لازم يكون بورت فاضي) · مسار URI · مسار URI للبانل. (يبدأ بـ '/' وبينتهي بـ '/') · مسار المفتاح الخاص · مسار ملف المفتاح الخاص للبانل. (يبدأ بـ '/') · مسار المفتاح العام · مسار ملف المفتاح العام للبانل. (يبدأ بـ '/') · نموذج الملاحظة وحرف الفصل · مثال للملاحظة · مدة الجلسة · المدة اللي تفضل فيها مسجل دخول. (الوحدة: دقيقة) · المنطقة الزمنية · المهام المجدولة هتشتغل بناءً على المنطقة الزمنية دي. · تنبيه حد الترافيك · استقبل تنبيه عند وصول الترافيك للحد المحدد. (الوحدة: جيجابايت) · إعدادات عامة · الباسورد

</details>

<a id="panel-template-107"></a>
<details>
<summary>settings/panel/security.html</summary>

[web/html/settings/panel/security.html](web/html/settings/panel/security.html)

تأكيد · الباسورد الحالي · الباسورد الجديد · اسم المستخدم الجديد · اسم المستخدم الحالي · بيانات الأدمن · المصادقة الثنائية · تفعيل المصادقة الثنائية · يضيف طبقة إضافية من المصادقة لتعزيز الأمان.

</details>

<a id="panel-template-108"></a>
<details>
<summary>settings/panel/service.html</summary>

[web/html/settings/panel/service.html](web/html/settings/panel/service.html)

شغالة · متوقف · تطبيق · تحديث تلقائي · البدء عند التمهيد · قم بتمكين الخدمة بحيث تبدأ اللوحة تلقائيًا بعد إعادة التشغيل. · مثبت · حالة الخدمة · الإخراج المباشر لحالة systemctl ومجلة الوحدة. · التحميل الافتراضي · اسم الخدمة · اسم الوحدة systemd للوحة (بدون .service). الافتراضي: vpn-ui. · لا توجد حالة حتى الآن. · هذا المضيف ليس لديه نظام systemctl (وليس نظام systemd)، لذلك لا يمكن إدارة الخدمة هنا. · عند التمهيد · قم بالتشغيل الآن · ابدأ الخدمة على الفور. إذا كانت اللوحة تعمل حاليًا يدويًا على نفس المنفذ، فأوقف هذا المثيل أولاً (أو أعد التشغيل) حتى تتمكن الخدمة من تولي المهمة. · الحالة · الحالة الحالية للوحدة. · ملف وحدة الخدمة · وحدة systemd مكتوبة على خدمة /etc/systemd/system/&lt;name&gt;. قم بالتحرير إذا كنت بحاجة إلى خيارات مخصصة، ثم قم بالتطبيق. · خدمة Systemd

</details>

<a id="panel-template-109"></a>
<details>
<summary>settings/panel/ssl.html</summary>

[web/html/settings/panel/ssl.html](web/html/settings/panel/ssl.html)

إلغاء · تقرأ هذه الخدمات الشهادة عند بدء التشغيل فقط، فلا تلتقط شهادة جديدة إلا بإعادة التشغيل. وإن تُرك الخيار مغلقاً فستظل تقدّم الشهادة السابقة حتى تُعاد تشغيلها من تلقاء نفسها. · قبل إنفاق محاولة · رمز واجهة Cloudflare · يحتاج إلى صلاحية Zone:DNS:Edit على هذه المنطقة إضافة إلى Zone:Zone:Read. يُمرَّر الرمز إلى acme.sh عبر متغيرات البيئة، ولا يُحفظ في أي إعداد، ولا يُعاد إرساله إلى هذه الصفحة أبداً. · (الشهادة النهائية فقط، بدون جهة الإصدار) · التجديد التلقائي · جهة الإصدار · المدة المتبقية · الاسم · اللقب · نسخ · حذف هذه الشهادة · تُدار خارج هذه اللوحة · احصل على SSL · اكتب العنوان الذي يستخدمه الناس للوصول إلى هذا الخادم. سنحدد بأنفسنا طريقة إثبات ملكيته ونخبرك بها قبل الاتصال بـ Let's Encrypt. · الافتراضي · نوع المفتاح الذي تحمله الشهادة التالية. يُثبَّت عند إصدار الشهادة ولا يمكن تغييره بعد ذلك إلا بالحصول على شهادة جديدة. · المفتاح الخاص لا يطابق هذه الشهادة · يحتفظ التجديد بما صدرت به الشهادة، لذلك لا يؤثر هذا إلا على الشهادات الجديدة. · تسميتك الخاصة لهذه الشهادة. تظهر بجانب الأسماء التي تغطيها الشهادة، ولا تحل محلها أبداً. · يُوصل إلى هذا الخادم عبر HTTP عادي، لذلك تحذّر المتصفحات منه. اكتب العنوان الذي يُستخدم للوصول إليه وسنحصل على شهادة مجانية من Let's Encrypt. · لا توجد شهادة بعد · تجديد · موقّعة ذاتياً · شهادة بيئة اختبار لا يثق بها أي عميل · لوحة التحكم · الاشتراك · تغطي مستوى واحداً فقط: app.example.com مشمول، أما api.app.example.com فلا. · لا يمكن إثبات ملكية شهادة wildcard إلا عبر سجل DNS، لذلك تحتاج إلى رمز واجهة Cloudflare. ولا توجد طريقة لفعل ذلك عبر المنفذ 80. · عن شهادات wildcard · يحتاج الرمز إلى صلاحية Zone:DNS:Edit على هذه المنطقة إضافة إلى Zone:Zone:Read، ويجب أن تكون المنطقة نشطة في Cloudflare، أي أن خوادم أسمائها تشير إليه.

</details>

<a id="panel-template-110"></a>
<details>
<summary>settings/panel/subscription/general.html</summary>

[web/html/settings/panel/subscription/general.html](web/html/settings/panel/subscription/general.html)

اشتراك Clash / Mihomo · تمكين الاشتراكات المباشرة في Clash وMihomo YAML. · اشتراك JSON · الشهادات · المعلومات · الفترات · إعلان · نص الإعلان المعروض في عميل VPN · مسار المفتاح العام · مسار ملف المفتاح العام لخدمة الاشتراك. (يبدأ بـ '/') · دومين الاستماع · اسم الدومين لخدمة الاشتراك. (سيبه فاضي عشان يستمع على كل الدومينات والـ IPs) · تفعيل خدمة الاشتراك · يفعل خدمة الاشتراك. · تفعيل التوجيه · إعداد عام لتمكين التوجيه (Routing) في عميل VPN. (فقط لـ Happ) · تشفير · المحتوى اللي هيترجع من خدمة الاشتراك هيكون مشفر بـ Base64. · تمكين/تعطيل نقطة نهاية اشتراك JSON بشكل مستقل. · مسار المفتاح الخاص · مسار ملف المفتاح الخاص لخدمة الاشتراك. (يبدأ بـ '/') · IP الاستماع · عنوان IP لخدمة الاشتراك. (سيبه فاضي عشان يستمع على كل الـ IPs) · مسار URI · مسار URI لخدمة الاشتراك. (يبدأ بـ '/' وبينتهي بـ '/') · بورت الاستماع · رقم البورت لخدمة الاشتراك. (لازم يكون بورت فاضي) · رابط الملف الشخصي · رابط لموقعك الإلكتروني يظهر في عميل VPN · قواعد التوجيه · قواعد التوجيه العامة لعميل VPN. (فقط لـ Happ) · اظهر معلومات الاستخدام · هيظهر الترافيك المتبقي والتاريخ في تطبيقات العملاء. · رابط الدعم · رابط الدعم الفني المعروض في عميل VPN · عنوان الاشتراك · العنوان اللي هيظهر في عميل VPN · مسار البروكسي العكسي · مسار URI لرابط الاشتراك عشان تستخدمه ورا البروكسي. · فترات التحديث · فترات تحديث رابط الاشتراك في تطبيقات العملاء. (الوحدة: ساعة) · متقدم · أساسي · إعدادات عامة

</details>

<a id="panel-template-111"></a>
<details>
<summary>settings/panel/subscription/json.html</summary>

[web/html/settings/panel/subscription/json.html](web/html/settings/panel/subscription/json.html)

النوع · الفاصل · أضف الضوضاء · التزامن · تأخير (مللي ثانية) · الطول · ضوضاء · الحزمة · الحزم · إزالة · التزامن xudp · اتصال مباشر · ينشئ اتصال مباشر مع الدومينات أو نطاقات IP لدولة معينة. · تجزئة · يفعل تجزئة لحزمة TLS hello. · إعدادات التجزئة · MUX · ينقل أكثر من تيار بيانات مستقل خلال تيار بيانات واحد قائم. · إعدادات MUX · يفعل التشويش. · مسار URI · مسار URI لخدمة الاشتراك. (يبدأ بـ '/' وبينتهي بـ '/') · مسار البروكسي العكسي · مسار URI لرابط الاشتراك عشان تستخدمه ورا البروكسي. · اتصالات مباشرة للدومينات · اتصالات مباشرة لـ IPs · إعدادات عامة

</details>

<a id="panel-template-112"></a>
<details>
<summary>settings/panel/subscription/subpage.html</summary>

[web/html/settings/panel/subscription/subpage.html](web/html/settings/panel/subscription/subpage.html)

نسخ · السرعة المخفّضة مفعلة · التنزيل بعد الحد · لم يُبلَغ حد الاستهلاك · حد استهلاك البيانات · الاستخدام العادل · الرفع بعد الحد · المستضيف · آخر متصل · إعدادات البانل · تنزيل تطبيقات الاشتراك · بيانات الاعتماد · بيانات الاتصال ببروتوكولات VPN الأصلية · التجديد التلقائي · حد التجديد التلقائي · التجديدات المستخدمة · مدة الباقة (أيام) · بورت · اللغة · الاشتراك · الباسورد · المتبقي · نشط · ملفات الإعداد · التنزيل · تاريخ الانتهاء · غير نشط · بدون انتهاء · الحالة · معرّف الاشتراك · معلومات الاشتراك · الحصة الإجمالية · غير محدود · الرفع · استخدام · اسم المستخدم

</details>

<a id="panel-template-113"></a>
<details>
<summary>settings/panel/telegram.html</summary>

[web/html/settings/panel/telegram.html](web/html/settings/panel/telegram.html)

تقارير تسليم الرسائل · إنشاء رابط تيليجرام · إرسال رسالة جماعية · إرسال رسالة فردية · الصلاحيات · الإشعارات · البروكسي والسيرفر · سيرفر Telegram API · سيرفر Telegram API المستخدم. سيبه فاضي لاستخدام الافتراضي. · تفعيل بوت Telegram · يفعل بوت Telegram. · لغة بوت Telegram · ID شات الأدمن · ID شات الأدمن في Telegram. (مفصول بفواصل)(تقدر تجيبه من @userinfobot) أو (استخدم '/id' في البوت) · وقت الإشعار · وقت إشعار البوت للتقارير الدورية. (استخدم صيغة وقت crontab) · مسار Xray الصادر · بروكسي SOCKS · اتصل بتيليجرام عبر وكيل SOCKS5 أو مسار Xray الصادر المحدد. أعد تشغيل اللوحة بعد الحفظ. · إعدادات crontab المتقدمة · يوميًا عند منتصف الليل · تحديد وقت يومي (بتوقيت اللوحة) · كل ساعة · منتصف ليل اليوم الأول من كل شهر · كل 6 ساعات · كل 12 ساعة · كل أحد عند منتصف الليل · توكن Telegram · توكن البوت اللي جبت من '@BotFather'. · إعلان العلامة التجارية · اسم العلامة التجارية · تنبيه الصلاحية المتبقية (أيام) · نسخة احتياطية لقاعدة البيانات · ابعت ملف النسخة الاحتياطية لقاعدة البيانات مع التقرير. · تنبيه حمل المعالج · استقبل تنبيه لو حمل المعالج عدى الحد المحدد. (الوحدة: %) · إشعار بتسجيل الدخول · استقبل إشعار بكل محاولة تسجيل دخول للبانل مع اسم المستخدم، الـ IP، والوقت. · تنبيه الحجم المتبقي (غيغابايت) · التواصل مع الدعم · اسم مستخدم تلغرام الذي يتواصل معه العملاء. اترك الحقل فارغًا لإخفائه من الرسائل. · إعدادات عامة

</details>

<a id="panel-template-114"></a>
<details>
<summary>settings/xray/advanced.html</summary>

[web/html/settings/xray/advanced.html](web/html/settings/xray/advanced.html)

الإدخالات · المخرجات · قواعد التوجيه · قالب إعدادات Xray المتقدم · ملف إعدادات Xray النهائي هيتولد بناءً على القالب ده. · الكل · إعدادات العقدة النهائية · إعدادات التشغيل، بما فيها مداخل العقدة، للقراءة فقط. عدّل الإعدادات من القالب ونماذج المداخل. · ملف التشغيل غير متاح أو يتجاوز حد العرض. حدّث وكيل العقدة وأعد التحميل بعد تشغيل Xray.

</details>

<a id="panel-template-115"></a>
<details>
<summary>settings/xray/balancers.html</summary>

[web/html/settings/xray/balancers.html](web/html/settings/xray/balancers.html)

تأكيد · مسح · تعديل · مفيش موازن تحميل مضاف. · مرصد الانفجار · أقل تحميل · الأقل بينغ · المرصد · عشوائي · جولة روبن · أضف موازن تحميل · التبديل عند الفشل · تبديل البوابة · إعادة ضبط

</details>

<a id="panel-template-116"></a>
<details>
<summary>settings/xray/basics.html</summary>

[web/html/settings/xray/basics.html](web/html/settings/xray/basics.html)

فارغ · استرجاع الافتراضي · استراتيجية بروتوكول الحرية · اختار استراتيجية المخرجات للشبكة في بروتوكول الحرية. · استراتيجية التوجيه العامة · حدد استراتيجية التوجيه الإجمالية لحل كل الطلبات. · حظر بروتوكول التورنت · سجل الوصول · مسار ملف سجل الوصول. القيمة الخاصة 'none' بتعطل سجل الوصول. · توجيه أساسي · الخيارات دي هتحجب الترافيك بناءً على بروتوكولات ومواقع محددة. · الخيارات دي هتحجب الترافيك بناءً على الدولة المطلوبة. · حظر دومينات · حظر IPs · الاتصال المباشر بيضمن إن الترافيك المعين مايمرش من سيرفر تاني. · اتصالات مباشرة للدومينات · اتصالات مباشرة لـ IPs · سجل DNS · لو هتسجل استعلامات DNS. · سجل الأخطاء · مسار ملف سجل الأخطاء. القيمة الخاصة 'none' بتعطل سجل الأخطاء. · إعدادات عامة · الخيارات دي هتحدد التعديلات العامة. · توجيه IPv4 · الخيارات دي هتوجه الترافيك بناءً على وجهة معينة عبر IPv4. · السجلات · السجلات ممكن تأثر على كفاءة السيرفر. ننصح بتفعيلها بحكمة لما تكون محتاجها. · مستوى السجلات · مستوى السجل الخاص بالأخطاء، اللي بيوضح المعلومات المطلوبة للتسجيل. · إخفاء العنوان · إخفاء عنوان الـ IP؛ لو مفعل، هيستبدل تلقائياً عنوان IP اللي بيظهر في السجل. · توجيه NordVPN · NordVPN · رابط اختبار المخرج · الرابط المستخدم عند اختبار اتصال المخرج · إحصائيات · إحصائيات تنزيل الإدخال · تفعيل جمع الإحصائيات لترافيك التنزيل لكل بروكسي من الإدخالات. · إحصائيات رفع الإدخال · تفعيل جمع الإحصائيات لترافيك الرفع لكل بروكسي من الإدخالات. · إحصائيات تنزيل المخرجات · تفعيل جمع الإحصائيات لترافيك التنزيل لكل بروكسي من المخرجات. · مقفل لأن نفق VPN متجه للخارج: تحتاج الأنفاق إلى هذه العدادات، لذا تقوم اللوحة بتمكين كليهما في التكوين الذي تنشئه. العدادات عالمية، لذلك "مباشرة" ويتم احتساب كل صادر مكتوب بخط اليد أيضًا. احذف الأنفاق لاستعادة هذا الإعداد. · إحصائيات رفع المخرجات · تفعيل جمع الإحصائيات لترافيك الرفع لكل بروكسي من المخرجات. · توجيه WARP · الخيارات دي هتوجه الترافيك بناءً على وجهة معينة عبر WARP.

</details>

<a id="panel-template-117"></a>
<details>
<summary>settings/xray/dns.html</summary>

[web/html/settings/xray/dns.html](web/html/settings/xray/dns.html)

تأكيد · مسح · تعديل · مفيش سيرفر DNS مضاف. · مفيش سيرفر Fake DNS مضاف. · أضف سيرفر · IP العميل · بيحدد موقع العميل خلال استعلامات DNS · تعطيل الكاش · بيعطل تخزين نتائج DNS مؤقتاً · تعطيل النسخ الاحتياطي · بيعطل استعلامات DNS الاحتياطية · تعطيل النسخ الاحتياطي عند التطابق · بيعطل استعلامات DNS الاحتياطية لما يتحقق تطابق مع قائمة الدومينات · فعل DNS · فعل سيرفر DNS المدمج · تفعيل الاستعلام المتوازي · تفعيل استعلامات DNS المتوازية لعدة خوادم لحل أسرع · استراتيجية الاستعلام · الاستراتيجية العامة لحل أسماء الدومين · تاج إدخال DNS · التاج ده هيبقى متاح كإدخال في قواعد التوجيه. · استخدام ملف Hosts الخاص بالنظام · استخدام ملف hosts من نظام مثبت · أضف Fake DNS · إعدادات عامة · إعادة ضبط

</details>

<a id="panel-template-118"></a>
<details>
<summary>settings/xray/outbounds.html</summary>

[web/html/settings/xray/outbounds.html](web/html/settings/xray/outbounds.html)

إلغاء · تأكيد · مسح · تعديل · فشل · إعادة ضبط الترافيك · متأكد إنك عايز تعيد ضبط الترافيك؟ · المخرجات · أضف مخرج · NordVPN · اختبار · لا يوجد رقم لحركة المرور لهذا الصادر: إن مفاتيح إحصائيات التحميل والتنزيل الصادرة في علامة التبويب "الأساسيات" كلاهما في وضع إيقاف التشغيل، وبالتالي لا يقوم المركز بحساب وحدات البايت الصادرة على الإطلاق. وهذا ليس قياسا للصفر. · تحت · فوق · أول · إعادة ضبط

</details>

<a id="panel-template-119"></a>
<details>
<summary>settings/xray/reverse.html</summary>

[web/html/settings/xray/reverse.html](web/html/settings/xray/reverse.html)

تأكيد · مسح · تعديل · مفيش بروكسي عكسي مضاف. · أضف عكسي · إعادة ضبط

</details>

<a id="panel-template-120"></a>
<details>
<summary>settings/xray/routing.html</summary>

[web/html/settings/xray/routing.html](web/html/settings/xray/routing.html)

مسح · تعديل · الشبكة · بورت · علامة الموازن · المصدر IP · منفذ المصدر · طريق VLESS · دومين · أضف قاعدة · تحت · أول · آخر · فوق · بروتوكول

</details>

<a id="panel-template-121"></a>
<details>
<summary>settings.html</summary>

[web/html/settings.html](web/html/settings.html)

إلغاء · اتنسخ · جاري التحميل... · إعدادات البانل · إخفاء سجل الخطوات · عرض سجل الخطوات · بوت Telegram · كل تغيير هتعمله هنا لازم يتخزن. ياريت تعيد تشغيل البانل عشان التعديلات تتفعل. · عام · إعادة تشغيل البانل · متأكد إنك عايز تعيد تشغيل البانل؟ لو ماقدرتش تدخل بعد إعادة التشغيل، شوف سجل البانل على السيرفر. · حفظ · أدخل الرمز من التطبيق لتغيير بيانات اعتماد المسؤول. · تغيير بيانات الاعتماد · تعطيل المصادقة الثنائية · أدخل الرمز من التطبيق لإزالة المصادقة الثنائية. · تفعيل المصادقة الثنائية · المصادقة · خدمة Systemd · أعد تشغيل هذه الخدمات أيضاً، وسيُقطع كل من يستخدمها: · +{n} أسماء أخرى · التقدّم · حذف الشهادة {name} وكل إصدار مخزّن تحتها؟ لا يمكن التراجع عن ذلك. · يحذفها مع كل نسخة مخزّنة. يُرفض ما دام أي شيء يستخدمها. · منتهية الصلاحية · احصل على SSL · تنتهي خلال {days} يوماً · تنتهي اليوم · تنتهي غداً · صالحة لمدة {days} يوماً أخرى · تسمح Let's Encrypt بخمس شهادات كل سبعة أيام لنفس مجموعة الأسماء بالضبط، والمحاولة الفاشلة تُحتسب أيضًا. · أصغر وأسرع من RSA. تتعامل معه كل العملاء الحالية، أما القديمة جداً فقد لا تدعمه. · منحنى أكبر من P-256. أبطأ، ويدعمه عدد أقل من العملاء. · يعمل مع كل شيء، بما في ذلك عملاء Windows القديمة التي تستخدم SSTP و IKEv2. اختره ما لم يكن لديك سبب لغير ذلك. · نفس توافق RSA 2048، مع مصافحات أبطأ ودون مكسب أمني عملي اليوم. · خوارزمية المفتاح · ما الذي حدث · اسم المضيف أو عنوان IP · أضف لقباً · غيّر اللقب · أي شيء يساعدك على تمييزها · اللقب · تجديد · التجديد منسَّق مع Let's Encrypt ومُعفى من كل الحدود، لذلك لا يكلّف شيئًا. · جدِّد الآن · يستبدل الشهادة بالطريقة نفسها التي صدرت بها أول مرة، فليس هناك ما يُختار من جديد. · تم · لم تنجح العملية · جارٍ الحصول على شهادتك · جارٍ تجديد شهادتك · عرض السجل · لم يُسجَّل شيء بعد · تجهيز عميل الشهادات · فحص عدد الشهادات المتبقية هذا الأسبوع · فحص رمز Cloudflare · فحص ساعة هذا الخادم · طلب الشهادة من Let's Encrypt · فحص متطلبات هذا الخادم · فحص الشهادة الموجودة لديك · فحص المحاولات الأخيرة · كتابة الشهادة على القرص · التأكد من أن المنفذ 80 غير مستخدم · التأكد من أن {name} يشير إلى هذا الخادم · فحص الأسماء التي طلبتها · لوحة التحكم · الاشتراك · الشهادة الجديدة قيد التقديم الآن. · إيقاف تقديم هذه الشهادة على {target}؟ · سيعود ذلك المستمع إلى HTTP عادي بعد إعادة التشغيل التالية وستحذّر المتصفحات من ذلك. لا يُقطع شيء الآن. · أضف {apex} أيضاً · الاسم {apex} نفسه ليس مشمولاً. تطابق شهادة wildcard مستوى واحداً فقط، فهي تغطي app.{apex} لكنها لا تغطي {apex}. · الاسم {apex} موجود في القائمة أيضاً، فالاسم المجرّد ونطاقاته الفرعية كلاهما مشمول. · مدير SSL · بعض الإعدادات معرضة لهجمات. ينصح بتعزيز بروتوكولات الأمان عشان تمنع الاختراقات المحتملة. · بورت البانل الافتراضي معرض للخطر. ياريت تغير لبورت عشوائي أو محدد. · مسار URI الافتراضي للبانل مش آمن. ياريت تضبط مسار URI معقد. · البانل مش مؤمن. حمّل شهادة TLS لحماية البيانات. · مسار URI الافتراضي لاشتراك JSON مش آمن. ياريت تضبط مسار URI معقد. · مسار URI الافتراضي للاشتراك مش آمن. ياريت تضبط مسار URI معقد. · تنبيه أمني · متأكد؟ · الأجهزة الموثوقة

</details>

<a id="panel-template-122"></a>
<details>
<summary>xray.html</summary>

[web/html/xray.html](web/html/xray.html)

جاري التحميل... · إعدادات Xray · تحديث · عميل · الشبكة · بورت · الترافيك · (مخصص) · حصل خطأ أثناء تشغيل Xray · جميع الإعلانات · عناوين IP الخاصة · طريق VLESS · إعدادات النواة · لا يوجد ملف وارد أو ملف تكوين لهذا المركز حتى الآن. قم بإنشاء الوارد أولاً. · غير متصل / معطل · في انتظار العقدة لتلقي الطلب · العقد والمواقع · كل تغيير هتعمله هنا لازم يتخزن. ياريت تعيد تشغيل البانل عشان التعديلات تتفعل. · موازنات التحميل · المخرجات · قواعد التوجيه · متقدم · أضف موازن تحميل · المحددات · استراتيجية الموازن · عدل موازن التحميل · أزل هذا المسار من البوابة قبل حذفه. · تاج · أساسي · أضف سيرفر · قوالب DNS · الدومينات · عدل السيرفر · العناوين المتوقعة · أضف Fake DNS · عدل Fake DNS · نطاق IP Pool · حجم المجموعة · أضف مخرج · أضف عكسي · العنوان · دومين · عدل المخرج · عدل العكسي · عكسي · اختبار · فشل اختبار المخرج · فشل الاختبار · نتيجة الاختبار · الاختبار ناجح · غير محسوب · النوع · أعد تشغيل Xray · أضف قاعدة · موازن · الوجهة · عدل القاعدة · إدخال · معلومات · مخرج · المصدر · احفظ · بروتوكول · ماتظهرش تاني · الاتصال ده مش آمن. ابعد عن إدخال معلومات حساسة لغاية ما تشغل TLS لحماية البيانات. · تنبيه أمني · حدث خطأ ما · متأكد؟

</details>

</details>
